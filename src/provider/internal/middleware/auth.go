package middleware

import (
	"net/http"

	"github.com/quanttide-founder/qtfounder-provider/internal/authn"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// RequireAuth 要求请求携带身份云认可的有效凭据：把 Authorization 交给身份云回查。
// 失败按 toolkit 口径写 401 / 502 并不放行；本服务不解析、不验签、不缓存。
func RequireAuth(auth *identity.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := authn.UserInfo(r.Context(), auth, r.Header.Get("Authorization")); err != nil {
				identity.WriteHTTPError(w, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
