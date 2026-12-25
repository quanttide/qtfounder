package weather

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

const sampleForecast = `{
  "latitude": 31.247803,
  "longitude": 121.5,
  "timezone": "Asia/Shanghai",
  "daily": {
    "time": ["2026-12-25"],
    "temperature_2m_max": [7.9],
    "temperature_2m_min": [1.5],
    "precipitation_probability_max": [100],
    "wind_speed_10m_max": [19.6],
    "uv_index_max": [4.00],
    "weather_code": [55]
  }
}`

func TestClientForecast(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			t.Errorf("path = %s, want /v1/forecast", r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	f, err := NewClient(srv.URL).Forecast(context.Background(), "31.2304", "121.4737")
	if err != nil {
		t.Fatalf("Forecast: %v", err)
	}
	if f.Date != "2026-12-25" {
		t.Fatalf("date = %q", f.Date)
	}
	if f.Daily.TempMax != 7.9 || f.Daily.TempMin != 1.5 || f.Daily.PrecipitationProbability != 100 {
		t.Fatalf("daily = %+v", f.Daily)
	}
	if f.Daily.WindSpeedMax != 19.6 || f.Daily.UVIndexMax != 4 || f.Daily.WeatherCode != 55 {
		t.Fatalf("daily = %+v", f.Daily)
	}
	if f.Daily.Description != "毛毛雨" {
		t.Fatalf("description = %q, want 毛毛雨", f.Daily.Description)
	}
	for _, want := range []string{
		"latitude=31.2304",
		"longitude=121.4737",
		"daily=temperature_2m_max",
		"timezone=Asia%2FShanghai",
		"forecast_days=1",
	} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query 缺 %s: %s", want, gotQuery)
		}
	}
}

func TestClientRejectsMissingField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"daily":{"time":["2026-12-25"],"temperature_2m_max":[null]}}`))
	}))
	defer srv.Close()

	if _, err := NewClient(srv.URL).Forecast(context.Background(), "31.2304", "121.4737"); err == nil {
		t.Fatal("上游缺字段应报错")
	}
}

func TestAdviseRules(t *testing.T) {
	cases := []struct {
		name      string
		daily     Daily
		wantLevel string
		wantItems []string
	}{
		{
			name:      "寒冷下雨",
			daily:     Daily{TempMin: -2, TempMax: 6, PrecipitationProbability: 80, Description: "雨"},
			wantLevel: "寒冷",
			wantItems: []string{"厚外套", "早晚添衣", "带伞"},
		},
		{
			name:      "舒适",
			daily:     Daily{TempMin: 18, TempMax: 25, PrecipitationProbability: 10, Description: "晴"},
			wantLevel: "舒适",
			wantItems: []string{"长袖"},
		},
		{
			name:      "炎热防晒",
			daily:     Daily{TempMin: 28, TempMax: 35, UVIndexMax: 8, Description: "晴"},
			wantLevel: "炎热",
			wantItems: []string{"短袖", "防晒"},
		},
		{
			name:      "风大降温",
			daily:     Daily{TempMin: 10, TempMax: 18, WindSpeedMax: 35, Description: "多云"},
			wantLevel: "凉爽",
			wantItems: []string{"薄外套", "早晚添衣", "防风"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Advise(c.daily)
			if got.Level != c.wantLevel {
				t.Fatalf("level = %q, want %q", got.Level, c.wantLevel)
			}
			for _, want := range c.wantItems {
				if !contains(got.Items, want) {
					t.Errorf("items = %v, want 含 %s", got.Items, want)
				}
			}
			if got.Text == "" || got.Reason == "" {
				t.Fatalf("text/reason 不能为空: %+v", got)
			}
		})
	}
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func TestServiceCachesSameDay(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	svc := NewService(NewClient(srv.URL), NewStore(nil), "上海", "31.2304", "121.4737")
	svc.now = func() time.Time { return time.Date(2026, 12, 25, 8, 0, 0, 0, shanghai) }

	first, err := svc.Today(context.Background())
	if err != nil {
		t.Fatalf("Today: %v", err)
	}
	if first.Stale || first.Date != "2026-12-25" || first.Location != "上海" {
		t.Fatalf("snapshot = %+v", first)
	}
	if first.Advice.Level != "寒冷" || !contains(first.Advice.Items, "带伞") {
		t.Fatalf("advice = %+v", first.Advice)
	}

	svc.now = func() time.Time { return time.Date(2026, 12, 25, 20, 0, 0, 0, shanghai) }
	second, err := svc.Today(context.Background())
	if err != nil {
		t.Fatalf("Today again: %v", err)
	}
	if second.FetchedAt != first.FetchedAt {
		t.Fatalf("同一天应命中缓存: first=%s second=%s", first.FetchedAt, second.FetchedAt)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("上游请求次数 = %d, want 1", hits)
	}
}

func TestServiceStaleFallback(t *testing.T) {
	var fail int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.LoadInt32(&fail) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	svc := NewService(NewClient(srv.URL), NewStore(nil), "上海", "31.2304", "121.4737")
	svc.now = func() time.Time { return time.Date(2026, 12, 25, 8, 0, 0, 0, shanghai) }
	if _, err := svc.Today(context.Background()); err != nil {
		t.Fatalf("first Today: %v", err)
	}

	atomic.StoreInt32(&fail, 1)
	svc.now = func() time.Time { return time.Date(2026, 12, 26, 8, 0, 0, 0, shanghai) }
	stale, err := svc.Today(context.Background())
	if err != nil {
		t.Fatalf("stale Today 应回退旧快照: %v", err)
	}
	if !stale.Stale || stale.Date != "2026-12-25" {
		t.Fatalf("stale snapshot = %+v", stale)
	}

	fresh := NewService(NewClient(srv.URL), NewStore(nil), "上海", "31.2304", "121.4737")
	fresh.now = svc.now
	if _, err := fresh.Today(context.Background()); err == nil {
		t.Fatal("没有旧快照且上游失败应报错")
	}
}

// 换了地点不拿旧城市快照冒充：同一天也会重新取上游，返回新地点。
func TestServiceLocationChangeRefetches(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	st := NewStore(nil)
	now := func() time.Time { return time.Date(2026, 12, 25, 8, 0, 0, 0, shanghai) }
	shanghaiSvc := NewService(NewClient(srv.URL), st, "上海", "31.2304", "121.4737")
	shanghaiSvc.now = now
	if _, err := shanghaiSvc.Today(context.Background()); err != nil {
		t.Fatalf("上海 Today: %v", err)
	}

	chuzhouSvc := NewService(NewClient(srv.URL), st, "滁州", "32.3219", "118.2978")
	chuzhouSvc.now = now
	got, err := chuzhouSvc.Today(context.Background())
	if err != nil {
		t.Fatalf("滁州 Today: %v", err)
	}
	if got.Location != "滁州" {
		t.Fatalf("location = %q, want 滁州", got.Location)
	}
	if atomic.LoadInt32(&hits) != 2 {
		t.Fatalf("上游请求次数 = %d, want 2", hits)
	}
}

// 换了地点且上游失败：不回旧城市的 stale 快照，直接报错。
func TestServiceStaleFallbackRequiresSameLocation(t *testing.T) {
	var fail int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.LoadInt32(&fail) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	st := NewStore(nil)
	shanghaiSvc := NewService(NewClient(srv.URL), st, "上海", "31.2304", "121.4737")
	shanghaiSvc.now = func() time.Time { return time.Date(2026, 12, 25, 8, 0, 0, 0, shanghai) }
	if _, err := shanghaiSvc.Today(context.Background()); err != nil {
		t.Fatalf("上海 Today: %v", err)
	}

	atomic.StoreInt32(&fail, 1)
	chuzhouSvc := NewService(NewClient(srv.URL), st, "滁州", "32.3219", "118.2978")
	chuzhouSvc.now = func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, shanghai) }
	if _, err := chuzhouSvc.Today(context.Background()); err == nil {
		t.Fatal("换了地点且上游失败不回旧城市快照，应报错")
	}
}

func TestStorePersistence(t *testing.T) {
	dir := t.TempDir()
	st, err := corestorage.New(corestorage.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("storage file: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s := NewStore(st)
	s.Set(&Snapshot{
		Date:     "2026-12-25",
		Location: "上海",
		Weather:  Daily{TempMax: 7.9},
		Advice:   Advice{Items: []string{"带伞"}},
	})

	st2, err := corestorage.New(corestorage.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("storage file reopen: %v", err)
	}
	t.Cleanup(func() { _ = st2.Close() })
	reloaded := NewStore(st2)
	got, ok := reloaded.Get()
	if !ok || got.Date != "2026-12-25" || len(got.Advice.Items) != 1 || got.Advice.Items[0] != "带伞" {
		t.Fatalf("重启后快照 = %+v, ok=%v", got, ok)
	}
}

func TestHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(sampleForecast))
	}))
	defer srv.Close()

	handlerSrv := httptest.NewServer(
		NewHandler(NewService(NewClient(srv.URL), NewStore(nil), "上海", "31.2304", "121.4737")).Routes(),
	)
	defer handlerSrv.Close()

	resp, err := http.Get(handlerSrv.URL + "/weather/today")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%.200s)", resp.StatusCode, body)
	}
	var snap Snapshot
	if err := json.Unmarshal(body, &snap); err != nil {
		t.Fatalf("响应不是合法 JSON: %v (%.200s)", err, body)
	}
	if snap.Weather.TempMax != 7.9 || len(snap.Advice.Items) == 0 {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestHandlerUpstreamError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	handlerSrv := httptest.NewServer(
		NewHandler(NewService(NewClient(srv.URL), NewStore(nil), "上海", "31.2304", "121.4737")).Routes(),
	)
	defer handlerSrv.Close()

	resp, err := http.Get(handlerSrv.URL + "/weather/today")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (%.200s)", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), `"code":"weather_upstream_unavailable"`) {
		t.Fatalf("body = %s", body)
	}
}
