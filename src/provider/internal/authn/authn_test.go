package authn

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// fastBackoff 把重试间隔压到 1ms，避免测试等待。
func fastBackoff(t *testing.T) {
	t.Helper()
	old := backoff
	backoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { backoff = old })
}

func testClient(t *testing.T, handler http.HandlerFunc) *identity.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return identity.New(srv.URL)
}

func TestUserInfoRetriesTransientUpstream(t *testing.T) {
	fastBackoff(t)
	var calls int32
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sub":"u_1","username":"demo"}`))
	})

	user, err := UserInfo(context.Background(), client, "Bearer qtpat_demo")
	if err != nil {
		t.Fatalf("UserInfo err = %v, want nil", err)
	}
	if user.Sub != "u_1" {
		t.Fatalf("user.Sub = %q, want u_1", user.Sub)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("身份云调用次数 = %d, want 3", got)
	}
}

func TestUserInfoDoesNotRetryUnauthorized(t *testing.T) {
	fastBackoff(t)
	var calls int32
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
	})

	_, err := UserInfo(context.Background(), client, "Bearer qtpat_demo")
	if !errors.Is(err, identity.ErrUnauthorized) {
		t.Fatalf("err = %v, want ErrUnauthorized", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("身份云调用次数 = %d, want 1（凭据类错误不重试）", got)
	}
}

func TestUserInfoGivesUpAfterBackoff(t *testing.T) {
	fastBackoff(t)
	var calls int32
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := UserInfo(context.Background(), client, "Bearer qtpat_demo")
	if !errors.Is(err, identity.ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("身份云调用次数 = %d, want 3（1 次 + 2 次退避重试）", got)
	}
}

func TestUserInfoStopsOnCanceledContext(t *testing.T) {
	fastBackoff(t)
	var calls int32
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			cancel()
		}
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := UserInfo(ctx, client, "Bearer qtpat_demo")
	if !errors.Is(err, identity.ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("身份云调用次数 = %d, want 1（取消后不再重试）", got)
	}
}
