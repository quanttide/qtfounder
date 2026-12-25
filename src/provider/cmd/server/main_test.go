package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/quanttide-founder/qtfounder-provider/internal/config"
	"github.com/quanttide-founder/qtfounder-provider/internal/middleware"
	"github.com/quanttide-founder/qtfounder-provider/internal/version"
)

// startMockUpstream 起一个身份云 mock：只实现 /qtcloud-auth/userinfo，
// 路径与生产形态（<API_BASE_URL>/qtcloud-auth/userinfo）一致。
// respond 决定该用例下身份云怎么答，nil 时按「有头就 200」的默认口径。
func startMockUpstream(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	auth := http.NewServeMux()
	auth.HandleFunc("GET /qtcloud-auth/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if respond != nil {
			respond(w, r)
			return
		}
		if r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			return
		}
		_, _ = w.Write([]byte(`{"sub":"sub-1","username":"zhangsan","nickname":"张三","role":"admin"}`))
	})
	srv := httptest.NewServer(auth)
	t.Cleanup(srv.Close)
	return srv
}

func newTestServer(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	up := startMockUpstream(t, respond)
	srv := httptest.NewServer(middleware.Preflight(buildRouter(&config.Config{Addr: ":0", APIBaseURL: up.URL}, nil)))
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url, authorization string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, body := get(t, srv.URL+"/healthz", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(body, `"ok"`) {
		t.Fatalf("body = %s", body)
	}
}

// /version 必须与 internal/version 逐字一致：发版验收靠它比对线上与 tag。
func TestVersion(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, body := get(t, srv.URL+"/version", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("payload 不是合法 JSON: %v (%.100s)", err, body)
	}
	if payload.Version != version.Version {
		t.Fatalf("version = %q, want %q", payload.Version, version.Version)
	}
}

// /me 整份透传身份云的账号字段：缺一个字段前端就得再补一次请求。
func TestMe(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, body := get(t, srv.URL+"/me", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%.200s)", resp.StatusCode, body)
	}
	var user struct {
		Sub      string `json:"sub"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
		Role     string `json:"role"`
	}
	if err := json.Unmarshal([]byte(body), &user); err != nil {
		t.Fatalf("payload 不是合法 JSON: %v (%.100s)", err, body)
	}
	if user.Sub != "sub-1" || user.Username != "zhangsan" || user.Role != "admin" {
		t.Fatalf("账号字段不对: %+v", user)
	}
}

// 四种失败口径：三类 401 各自带错误码，上游故障一律 502 绝不放行。
func TestMeFailureMapping(t *testing.T) {
	cases := []struct {
		name      string
		upstream  func(w http.ResponseWriter, r *http.Request)
		header    string
		wantCode  int
		wantErr   string
		challenge bool
	}{
		{
			name:      "没带凭据不上行",
			header:    "",
			wantCode:  http.StatusUnauthorized,
			wantErr:   `"code":"authorization_required"`,
			challenge: true,
		},
		{
			name: "令牌已撤销",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"token_revoked"}`))
			},
			header:    "Bearer qtpat_revoked",
			wantCode:  http.StatusUnauthorized,
			wantErr:   `"code":"token_revoked"`,
			challenge: true,
		},
		{
			name: "令牌已过期",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"token_expired"}`))
			},
			header:    "Bearer qtpat_expired",
			wantCode:  http.StatusUnauthorized,
			wantErr:   `"code":"token_expired"`,
			challenge: true,
		},
		{
			name: "凭据无效",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			},
			header:    "Bearer qtpat_bogus",
			wantCode:  http.StatusUnauthorized,
			wantErr:   `"code":"authorization_required"`,
			challenge: true,
		},
		{
			name: "上游 500 → 502 不放行",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			header:   "Bearer qtpat_demo",
			wantCode: http.StatusBadGateway,
			wantErr:  `"code":"auth_upstream_unavailable"`,
		},
		{
			name: "上游 200 但没有 sub → 502 不放行",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"username":"zhangsan"}`))
			},
			header:   "Bearer qtpat_demo",
			wantCode: http.StatusBadGateway,
			wantErr:  `"code":"auth_upstream_unavailable"`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newTestServer(t, c.upstream)
			resp, body := get(t, srv.URL+"/me", c.header)
			if resp.StatusCode != c.wantCode {
				t.Fatalf("status = %d, want %d (body=%.200s)", resp.StatusCode, c.wantCode, body)
			}
			if !strings.Contains(body, c.wantErr) {
				t.Fatalf("body = %s, want 含 %s", body, c.wantErr)
			}
			gotChallenge := resp.Header.Get("WWW-Authenticate") != ""
			if gotChallenge != c.challenge {
				t.Fatalf("WWW-Authenticate 存在 = %v, want %v", gotChallenge, c.challenge)
			}
		})
	}
}

// 上游连不上时同样是 502：身份判定失败不放行。
func TestMeUpstreamDown(t *testing.T) {
	up := httptest.NewServer(http.NotFoundHandler())
	up.Close()
	srv := httptest.NewServer(middleware.Preflight(buildRouter(&config.Config{APIBaseURL: up.URL}, nil)))
	t.Cleanup(srv.Close)

	resp, body := get(t, srv.URL+"/me", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"code":"auth_upstream_unavailable"`) {
		t.Fatalf("body = %s", body)
	}
}

// /family 全部接口都要求身份：无凭据 401、带有效令牌放行、上游故障 502 不放行。
func TestFamilyRequiresAuth(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, body := get(t, srv.URL+"/family/families", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无凭据 status = %d, want 401 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"code":"authorization_required"`) {
		t.Fatalf("body = %s", body)
	}
	if resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatal("401 缺 WWW-Authenticate 挑战头")
	}

	resp, body = get(t, srv.URL+"/family/families", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("带令牌 status = %d, want 200 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"families":[]`) {
		t.Fatalf("body = %s", body)
	}
}

func TestFamilyAuthUpstreamDown(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	resp, body := get(t, srv.URL+"/family/families", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("上游 500 status = %d, want 502 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"code":"auth_upstream_unavailable"`) {
		t.Fatalf("body = %s", body)
	}
}

func TestWeatherRequiresAuth(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, body := get(t, srv.URL+"/weather/today", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无凭据 status = %d, want 401 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"code":"authorization_required"`) {
		t.Fatalf("body = %s", body)
	}
}

func TestTimerRefresh(t *testing.T) {
	var hits int32
	today := time.Now().In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format("2006-01-02")
	weatherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"daily":{"time":[%q],"temperature_2m_max":[7.9],"temperature_2m_min":[1.5],"precipitation_probability_max":[100],"wind_speed_10m_max":[19.6],"uv_index_max":[4],"weather_code":[55]}}`, today)))
	}))
	defer weatherSrv.Close()
	up := startMockUpstream(t, nil)
	srv := httptest.NewServer(middleware.Preflight(buildRouter(&config.Config{
		APIBaseURL:        up.URL,
		WeatherAPIBaseURL: weatherSrv.URL,
	}, nil)))
	defer srv.Close()

	postTimer := func() int {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/", strings.NewReader(`{"triggerName":"weather-daily","payload":"weather-refresh"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck
		return resp.StatusCode
	}
	if code := postTimer(); code != http.StatusNoContent {
		t.Fatalf("timer status = %d, want 204", code)
	}
	// 同一天再次触发命中缓存，不应再打上游。
	if code := postTimer(); code != http.StatusNoContent {
		t.Fatalf("timer again status = %d, want 204", code)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("weather 上游请求次数 = %d, want 1", got)
	}

	// 普通 POST 不应被当 timer 事件：走原路由，未知路径仍 404。
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/unknown", strings.NewReader(`{"x":1}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("普通 POST 未知路径 status = %d, want 404", resp.StatusCode)
	}
}

// 上游一次 500 后立刻 401：ErrUpstream 重试一次，凭据类错误不重试。
func TestAuthUpstreamRetry(t *testing.T) {
	var calls int32
	srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
	})
	resp, body := get(t, srv.URL+"/me", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("重试后 status = %d, want 401 (body=%.200s)", resp.StatusCode, body)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("身份云调用次数 = %d, want 2", got)
	}
}

// 已删的创作数据接口必须真的不在（过时接口全部下线）。
func TestRemovedRoutes(t *testing.T) {
	srv := newTestServer(t, nil)
	for _, path := range []string{"/chapters", "/chapters/1_1", "/memory"} {
		resp, _ := get(t, srv.URL+path, "Bearer qtpat_demo")
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", path, resp.StatusCode)
		}
	}
}

// CORS 预检必须在鉴权之前短路 204，浏览器才不当网络错误。
func TestPreflight(t *testing.T) {
	srv := newTestServer(t, nil)
	req, err := http.NewRequest(http.MethodOptions, srv.URL+"/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
}

// 持久层装配：QTFOUNDER_STORE=oss 缺桶名/凭据当场报错，不静默降级成内存。
func TestNewStorageRejectsOssWithoutCredentials(t *testing.T) {
	if _, err := newStorage(&config.Config{StoreDriver: "oss"}); err == nil {
		t.Fatal("oss 缺桶名与凭据应报错")
	}
}

// 持久层装配：file 驱动（与生产 OSS 同一套 storage 接口）下家庭跨路由重启仍在。
func TestFileStoreSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	up := startMockUpstream(t, nil)
	cfg := &config.Config{APIBaseURL: up.URL, StoreDriver: "file", StorePath: dir}

	newServer := func() *httptest.Server {
		t.Helper()
		router, err := newRouter(cfg)
		if err != nil {
			t.Fatalf("newRouter: %v", err)
		}
		return httptest.NewServer(middleware.Preflight(router))
	}

	first := newServer()
	req, err := http.NewRequest(http.MethodPost, first.URL+"/family/families", strings.NewReader(`{"name":"晨光家"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer qtpat_demo")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建家庭 status = %d, want 201", resp.StatusCode)
	}
	first.Close()

	second := newServer()
	defer second.Close()
	resp, body := get(t, second.URL+"/family/families", "Bearer qtpat_demo")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("重启后列表 status = %d, want 200 (body=%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"name":"晨光家"`) {
		t.Fatalf("重启后应读回家庭: %.200s", body)
	}
}
