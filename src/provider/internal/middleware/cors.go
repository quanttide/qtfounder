package middleware

import "net/http"

// Preflight 让 CORS 预检拿到 204：按规范预检不携带任何凭据、且必须以 2xx 返回，
// 否则浏览器直接判网络错误。Access-Control-* 响应头由 FC 网关补齐。
func Preflight(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
