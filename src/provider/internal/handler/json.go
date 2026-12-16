package handler

import (
	"encoding/json"
	"net/http"
)

// WriteJSON 成功响应的统一出口：Content-Type 固定，编码错误无处可报（头已发出）。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
