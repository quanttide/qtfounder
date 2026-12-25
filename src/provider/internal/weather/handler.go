package weather

import (
	"net/http"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// Handler 提供 GET /weather/today。
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /weather/today", h.today)
}

// Routes 返回只含本服务的 mux，测试与独立挂载都用它。
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}

func (h *Handler) today(w http.ResponseWriter, r *http.Request) {
	snap, err := h.service.Today(r.Context())
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadGateway, "weather_upstream_unavailable", "天气服务暂时不可用，请稍后重试")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, snap)
}
