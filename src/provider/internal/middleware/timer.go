package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

// TimerRefresh 识别 FC timer 触发事件并触发每日刷新。
// 自定义运行时把事件以 POST 送达（路径不固定），请求体包含 payload 即视为定时事件；
// 其余请求读取后恢复 body 交给 next，不影响正常接口。
func TimerRefresh(payload string, refresh func(context.Context) error) func(http.Handler) http.Handler {
	needle := []byte(payload)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || payload == "" {
				next.ServeHTTP(w, r)
				return
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			if !bytes.Contains(body, needle) {
				next.ServeHTTP(w, r)
				return
			}
			if err := refresh(r.Context()); err != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte(`{"error":{"code":"timer_refresh_failed","message":"定时刷新失败"}}`))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
}
