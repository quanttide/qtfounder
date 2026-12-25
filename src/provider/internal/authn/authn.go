// Package authn 统一身份回查：只在瞬时上游故障时重试一次，减少网络抖动导致的 502。
package authn

import (
	"context"
	"errors"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// UserInfo 调身份云 /userinfo；仅当错误是 ErrUpstream（网络/上游异常）时重试一次。
// 凭据类错误（401 等）不重试，重试也不会改变结果。
func UserInfo(ctx context.Context, auth *identity.Client, authorization string) (identity.User, error) {
	user, err := auth.UserInfo(ctx, authorization)
	if err == nil || !errors.Is(err, identity.ErrUpstream) {
		return user, err
	}
	select {
	case <-ctx.Done():
		return user, err
	case <-time.After(100 * time.Millisecond):
	}
	return auth.UserInfo(ctx, authorization)
}
