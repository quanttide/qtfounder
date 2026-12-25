// qtfounder provider：量潮创始人工作台服务端。
//
// 对外：GET /healthz（探活）、GET /version（发版验收）、GET /me（账号）
// 与 /family/* 家庭记忆、/weather/today（需身份，回查身份云）。
// 持久化走 quanttide-core-toolkit storage：QTFOUNDER_STORE=oss 时落对象存储
// （生产 FC 容器可读写、容器回收数据仍在），缺省纯内存。
package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/quanttide-founder/qtfounder-provider/internal/config"
	"github.com/quanttide-founder/qtfounder-provider/internal/family"
	"github.com/quanttide-founder/qtfounder-provider/internal/handler"
	"github.com/quanttide-founder/qtfounder-provider/internal/middleware"
	"github.com/quanttide-founder/qtfounder-provider/internal/version"
	"github.com/quanttide-founder/qtfounder-provider/internal/weather"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
	_ "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage/oss"
)

func main() {
	cfg := config.Load()
	log.Printf("qtfounder-provider listening on %s (auth=%s, store=%s, version=%s)",
		cfg.Addr, cfg.AuthBase(), cfg.StoreDriver, version.Version)
	router, err := newRouter(cfg)
	if err != nil {
		log.Fatalf("server: %v", err)
	}
	if err := http.ListenAndServe(cfg.Addr, middleware.Preflight(router)); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// newRouter 建路由。持久层初始化失败当场报错，不静默降级成内存。
func newRouter(cfg *config.Config) (http.Handler, error) {
	st, err := newStorage(cfg)
	if err != nil {
		return nil, err
	}
	return buildRouter(cfg, st), nil
}

// newStorage 按 QTFOUNDER_STORE 建持久层：memory（或空）返回 nil（纯内存）；
// file / oss 走 quanttide-core storage 驱动（oss 由 blank import 注册）。
// oss 的桶名取 QTFOUNDER_OSS_BUCKET，file 的目录取 QTFOUNDER_STORE_PATH。
func newStorage(cfg *config.Config) (corestorage.Storage, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.StoreDriver))
	if driver == "" || driver == "memory" {
		return nil, nil
	}
	sc := corestorage.Config{
		Driver:          driver,
		Endpoint:        cfg.OSSEndpoint,
		AccessKeyID:     cfg.OSSAccessKeyID,
		AccessKeySecret: cfg.OSSAccessKeySecret,
	}
	if driver == "oss" {
		sc.Path = cfg.OSSBucket
	} else {
		sc.Path = cfg.StorePath
	}
	return corestorage.New(sc)
}

// buildRouter 组装路由。st 为 nil 时家庭记忆与天气快照走纯内存。
// 身份只有一个上游：qtcloud-auth（<API_BASE_URL>/qtcloud-auth）。
func buildRouter(cfg *config.Config, st corestorage.Storage) http.Handler {
	mux := http.NewServeMux()

	// 探活：FC 健康检查探它，必须 2xx 且不依赖任何上游
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", []byte(`{"status":"ok"}`))
	})

	// 发版验收：取值来自 internal/version，与 provider/v* tag、CHANGELOG 小节号逐字对齐
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"version": version.Version})
	})

	// 账号与家庭记忆共用一个身份判定：一律回查身份云，本服务不判身份
	auth := identity.New(cfg.AuthBase())
	mux.HandleFunc("GET /me", handler.NewMeHandler(auth).ServeHTTP)

	var familyBackend family.SnapshotBackend
	var weatherBackend weather.SnapshotBackend
	if st != nil {
		familyBackend = st
		weatherBackend = st
	}

	// 家庭记忆：/family 下的家庭与事件，全部要求身份；
	// 快照落持久层（families.json 一个对象），未配持久层时纯内存。
	// 子 mux 保留路径，由 RequireAuth 统一挡在进入 family 前。
	familyMux := http.NewServeMux()
	family.NewHandler(family.NewStore(familyBackend)).Register(familyMux)
	mux.Handle("/family/", middleware.RequireAuth(auth)(familyMux))

	// 每日天气与穿衣建议：/weather 下全部接口要求身份；数据取 Open-Meteo（免密钥），
	// 同一天命中快照（weather.json），上游失败有旧快照回旧值并标 stale。
	weatherSvc := weather.NewService(
		weather.NewClient(cfg.WeatherAPIBaseURL),
		weather.NewStore(weatherBackend),
		cfg.WeatherLocation,
		cfg.WeatherLat,
		cfg.WeatherLon,
	)
	weatherMux := http.NewServeMux()
	weather.NewHandler(weatherSvc).Register(weatherMux)
	mux.Handle("/weather/", middleware.RequireAuth(auth)(weatherMux))

	// FC timer 触发：事件 payload 为 weather-refresh 时调一次 Weather.Today（按天缓存，
	// 同一天只真正取一次上游）；无事件时不影响正常路由。
	refresh := func(ctx context.Context) error {
		_, err := weatherSvc.Today(ctx)
		return err
	}
	return middleware.TimerRefresh("weather-refresh", refresh)(mux)
}
