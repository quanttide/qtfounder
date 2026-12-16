// qtfounder provider：量潮创始人工作台服务端（创作数据 API）
// 数据源：fiction + memory（环境变量 QTFOUNDER_FICTION_PATH / QTFOUNDER_MEMORY_PATH，与 Studio 一致）
// 鉴权：Authorization: Bearer <JWT>（RS256，公钥 QTFOUNDER_JWT_PUBLIC_KEY 注入，/healthz 免验）
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/quanttide-founder/qtfounder-provider/internal/creative"
	"github.com/quanttide-founder/qtfounder-provider/internal/version"
)

func main() {
	fictionPath := os.Getenv("QTFOUNDER_FICTION_PATH")
	memoryPath := os.Getenv("QTFOUNDER_MEMORY_PATH")
	if fictionPath == "" || memoryPath == "" {
		log.Fatal("请设置 QTFOUNDER_FICTION_PATH 和 QTFOUNDER_MEMORY_PATH（见 README）")
	}

	repo := creative.NewRepository(fictionPath, memoryPath)
	h := creative.NewHandler(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /chapters", h.ListChapters)
	mux.HandleFunc("GET /chapters/{id}", h.GetChapter)
	mux.HandleFunc("GET /memory", h.ListMemoryDocs)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	// /version 免鉴权：发版验收靠它比对线上版本与 tag，线上回读不该先发一枚令牌。
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"version":%q}`, version.Version)
	})

	pub, err := creative.PublicKeyFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if pub == nil {
		log.Print("QTFOUNDER_JWT_PUBLIC_KEY 未设置：鉴权未启用（仅限本地开发）")
	}

	addr := os.Getenv("QTFOUNDER_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("qtfounder provider listening on %s (fiction=%s, memory=%s)", addr, fictionPath, memoryPath)
	if err := http.ListenAndServe(addr, creative.Preflight(creative.JWTAuth(mux, pub))); err != nil {
		log.Fatal(err)
	}
}
