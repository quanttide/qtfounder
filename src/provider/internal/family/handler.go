package family

import (
	"encoding/json"
	"errors"
	"net/http"

	apihandler "github.com/quanttide-founder/qtfounder-provider/internal/handler"
)

// Handler 提供 /family 下的家庭与事件 REST 接口。
//
// 路径：
//
//	GET/POST   /family/families
//	GET/PUT/DELETE /family/families/{id}
//	GET/POST   /family/families/{id}/events
type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler { return &Handler{store: store} }

// Register 把接口挂到 mux 上：Go 1.22 起用 "METHOD /path" 注册，{id} 只匹配单段。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /family/families", h.listFamilies)
	mux.HandleFunc("POST /family/families", h.createFamily)
	mux.HandleFunc("GET /family/families/{id}", h.getFamily)
	mux.HandleFunc("PUT /family/families/{id}", h.updateFamily)
	mux.HandleFunc("DELETE /family/families/{id}", h.deleteFamily)
	mux.HandleFunc("GET /family/families/{id}/events", h.listEvents)
	mux.HandleFunc("POST /family/families/{id}/events", h.createEvent)
}

// Routes 返回只含本服务的 mux，测试与独立挂载都用它。
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}

func (h *Handler) listFamilies(w http.ResponseWriter, _ *http.Request) {
	families := h.store.ListFamilies()
	apihandler.WriteJSON(w, http.StatusOK, map[string]any{
		"families": families,
		"count":    len(families),
	})
}

func (h *Handler) createFamily(w http.ResponseWriter, r *http.Request) {
	var in Family
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	f, err := h.store.CreateFamily(&in)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/family/families/"+f.ID)
	apihandler.WriteJSON(w, http.StatusCreated, f)
}

func (h *Handler) getFamily(w http.ResponseWriter, r *http.Request) {
	f, ok := h.store.GetFamily(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "家庭不存在")
		return
	}
	apihandler.WriteJSON(w, http.StatusOK, f)
}

func (h *Handler) updateFamily(w http.ResponseWriter, r *http.Request) {
	var patch FamilyPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	f, err := h.store.UpdateFamily(r.PathValue("id"), patch)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	apihandler.WriteJSON(w, http.StatusOK, f)
}

func (h *Handler) deleteFamily(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteFamily(r.PathValue("id")); err != nil {
		h.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	events, err := h.store.ListEvents(id)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	apihandler.WriteJSON(w, http.StatusOK, map[string]any{
		"familyId": id,
		"events":   events,
		"count":    len(events),
	})
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	created, err := h.store.AddEvent(r.PathValue("id"), e)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	apihandler.WriteJSON(w, http.StatusCreated, created)
}

// writeStoreError 把存储层的三类语义换算成 HTTP：非法 400、不存在 404、冲突 409。
func (h *Handler) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, "conflict", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "服务端处理失败")
	}
}

// writeError 与身份云一致：{"error":{"code":"...","message":"..."}}，
// 成功响应走 internal/handler 的 WriteJSON（Content-Type 口径统一）。
func writeError(w http.ResponseWriter, status int, code, message string) {
	apihandler.WriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}
