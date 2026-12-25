package handler

import (
	"net/http"

	"github.com/quanttide-founder/qtfounder-provider/internal/authn"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// MeHandler GET /me：把请求头里的 Authorization 原样交给身份云，返回当前账号。
//
// 身份判定不本地化：不解析 JWT、不验签、不缓存（撤销要即时生效）。
// 四类失败由 toolkit 的 WriteHTTPError 换算：401 token_revoked / token_expired /
// authorization_required，其余（含上游不可用）502 auth_upstream_unavailable，绝不放行。
type MeHandler struct {
	Auth *identity.Client
}

func NewMeHandler(auth *identity.Client) *MeHandler { return &MeHandler{Auth: auth} }

func (h *MeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, err := authn.UserInfo(r.Context(), h.Auth, r.Header.Get("Authorization"))
	if err != nil {
		identity.WriteHTTPError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}
