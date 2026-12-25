// Package authn 统一身份回查：只在瞬时上游故障时重试几次，减少网络抖动导致的 502。
package authn

import (
	"context"
	"errors"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// backoff 是 ErrUpstream 时的重试间隔：最多 1 + len(backoff) 次尝试。
// 短暂抖动跨过一次重试仍会连撞，留两次退避把偶发 502 收住。
var backoff = []time.Duration{100 * time.Millisecond, 300 * time.Millisecond}

// UserInfo 调身份云 /userinfo；仅当错误是 ErrUpstream（网络/上游异常）时按 backoff 重试。
// 凭据类错误（401 等）不重试，重试也不会改变结果。
func UserInfo(ctx context.Context, auth *identity.Client, authorization string) (identity.User, error) {
	user, err := auth.UserInfo(ctx, authorization)
	for _, wait := range backoff {
		if err == nil || !errors.Is(err, identity.ErrUpstream) {
			return user, err
		}
		select {
		case <-ctx.Done():
			return user, err
		case <-time.After(wait):
		}
		user, err = auth.UserInfo(ctx, authorization)
	}
	return user, err
}
