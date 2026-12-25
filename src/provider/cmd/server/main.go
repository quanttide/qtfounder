// qtfounder provider：量潮创始人工作台服务端。
//
// 对外：GET /healthz（探活）、GET /version（发版验收）、GET /me（账号）
// 与 /family/* 家庭记忆（需身份，回查身份云）。
// 创作数据接口（/chapters、/chapters/{id}、/memory）与自签 JWT 鉴权已删除：
// fiction/memory 数据源架构作废，账号改由身份云 qtcloud-auth 担当。
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/quanttide-founder/qtfounder-provider/internal/config"
	"github.com/quanttide-founder/qtfounder-provider/internal/family"
	"github.com/quanttide-founder/qtfounder-provider/internal/handler"
	"github.com/quanttide-founder/qtfounder-provider/internal/middleware"
	"github.com/quanttide-founder/qtfounder-provider/internal/version"
	"github.com/quanttide-founder/qtfounder-provider/internal/weather"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

func main() {
	cfg := config.Load()
	log.Printf("qtfounder-provider listening on %s (auth=%s, version=%s)", cfg.Addr, cfg.AuthBase(), version.Version)
	if err := http.ListenAndServe(cfg.Addr, middleware.Preflight(buildRouter(cfg))); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// buildRouter 组装路由。身份只有一个上游：qtcloud-auth（<API_BASE_URL>/qtcloud-auth）。
func buildRouter(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// 探活：FC 健康检查探它，必须 2xx 且不依赖任何上游
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// 发版验收：取值来自 internal/version，与 provider/v* tag、CHANGELOG 小节号逐字对齐
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"version":%q}`, version.Version)
	})

	// 账号与家庭记忆共用一个身份判定：一律回查身份云，本服务不判身份
	auth := identity.New(cfg.AuthBase())
	mux.HandleFunc("GET /me", handler.NewMeHandler(auth).ServeHTTP)

	// 家庭记忆：/family 下的家庭与事件，全部要求身份；
	// 缺省纯内存，配了 QTFOUNDER_FAMILY_STORE 才落盘。
	// 子 mux 保留路径，由 RequireAuth 统一挡在进入 family 前。
	familyMux := http.NewServeMux()
	family.NewHandler(family.NewStore(cfg.FamilyStore)).Register(familyMux)
	mux.Handle("/family/", middleware.RequireAuth(auth)(familyMux))

	// 每日天气与穿衣建议：/weather 下全部接口要求身份；数据取 Open-Meteo（免密钥），
	// 同一天命中快照，上游失败有旧快照回旧值并标 stale。
	weatherSvc := weather.NewService(
		weather.NewClient(cfg.WeatherAPIBaseURL),
		weather.NewStore(cfg.WeatherStore),
		cfg.WeatherLocation,
		cfg.WeatherLat,
		cfg.WeatherLon,
	)
	weatherMux := http.NewServeMux()
	weather.NewHandler(weatherSvc).Register(weatherMux)
	mux.Handle("/weather/", middleware.RequireAuth(auth)(weatherMux))

	// 临时依赖探测：只吐上游状态/错误，不含任何凭据（排查 FC 出网用，修复后删）。
	mux.HandleFunc("GET /healthz/deps", func(w http.ResponseWriter, r *http.Request) {
		client := &http.Client{Timeout: 5 * time.Second}
		out := map[string]any{}
		probe := func(name, url, authorization string) {
			req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
			if err != nil {
				out[name] = map[string]any{"error": err.Error()}
				return
			}
			if authorization != "" {
				req.Header.Set("Authorization", authorization)
			}
			resp, err := client.Do(req)
			if err != nil {
				out[name] = map[string]any{"error": err.Error()}
				return
			}
			defer resp.Body.Close() //nolint:errcheck
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
			out[name] = map[string]any{"status": resp.StatusCode, "body": string(body)}
		}
		probe("identity", cfg.AuthBase()+"/userinfo", "Bearer probe")
		probe("weather", weather.NewClient(cfg.WeatherAPIBaseURL).BaseURL+"/v1/forecast?latitude="+cfg.WeatherLat+"&longitude="+cfg.WeatherLon+"&daily=temperature_2m_max&timezone=Asia%2FShanghai&forecast_days=1", "")
		payload := map[string]any{"deps": out}
		handler.WriteJSON(w, http.StatusOK, payload)
	})

	// FC timer 触发：事件 payload 为 weather-refresh 时调一次 Weather.Today（按天缓存，
	// 同一天只真正取一次上游）；无事件时不影响正常路由。
	refresh := func(ctx context.Context) error {
		_, err := weatherSvc.Today(ctx)
		return err
	}
	return middleware.TimerRefresh("weather-refresh", refresh)(mux)
}
