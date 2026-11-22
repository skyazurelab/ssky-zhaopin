package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	resp "recruit/server/internal/response"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"

	_ "recruit/server/internal/modules/auth"
	_ "recruit/server/internal/modules/jobpost"
)

type resolver struct{}

func (resolver) info() tenantctx.Info {
	return tenantctx.Info{ID: 1, Code: "a", Name: "租户A", Status: consts.TenantStatusActive}
}
func (resolver) ResolveHost(context.Context, string) (tenantctx.Info, bool, error) {
	return resolver{}.info(), true, nil
}
func (resolver) ResolveCode(context.Context, string) (tenantctx.Info, bool, error) {
	return resolver{}.info(), true, nil
}
func (resolver) ResolveID(context.Context, int64) (tenantctx.Info, bool, error) {
	return resolver{}.info(), true, nil
}

// TestSessionGuardCoversRoutesRegisteredBeforeAuthModule 复现并锁定 M8 遗留：
// auth 模块自己的 guard 只对注册在其后的路由生效，先于 auth 注册的业务域不会被吊销检查覆盖。
// 全局 middleware.Session 不依赖注册顺序。
func TestSessionGuardCoversRoutesRegisteredBeforeAuthModule(t *testing.T) {
	t.Setenv("RECRUIT_JWT_SECRET", "{{SECRET_i7k2m4p9}}integration")
	middleware.SetTenantResolver(resolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })
	_ = session.Default().Clear(context.Background())

	s := g.Server("session-guard-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.CORS,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Session,
			middleware.Permission,
			middleware.Audit,
		)
		// 先于任何模块注册：旧实现中 auth 模块内部的 guard 覆盖不到这里。
		group.GET("/api/v1/pre-auth-route", func(r *ghttp.Request) {
			resp.Success(r, g.Map{"ok": true})
		})
		bootstrap.Build(group)
	})
	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })

	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())

	secret := []byte("{{SECRET_i7k2m4p9}}integration")
	jti := "jti-global"
	exp := time.Now().Add(time.Hour)
	token, err := authn.Issue(authn.NewClaims(1, "1", consts.ScopeApp, jti, 0, exp), secret)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	call := func() *http.Response {
		req, err := http.NewRequest(http.MethodGet, base+"/api/v1/pre-auth-route", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		_ = res.Body.Close()
		return res
	}

	if res := call(); res.StatusCode != http.StatusOK {
		t.Fatalf("before revoke status = %d, want 200", res.StatusCode)
	}

	ctx := tenantctx.With(context.Background(), resolver{}.info())
	session.Default().RevokeAccess(ctx, jti, exp)
	if res := call(); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("after revoke status = %d, want 401", res.StatusCode)
	}

	// 版本变更同样全局生效。
	_ = session.Default().Clear(context.Background())
	token2, err := authn.Issue(authn.NewClaims(1, "1", consts.ScopeApp, "jti-version", 0, exp), secret)
	if err != nil {
		t.Fatalf("issue token2: %v", err)
	}
	token = token2
	if res := call(); res.StatusCode != http.StatusOK {
		t.Fatalf("before version bump status = %d, want 200", res.StatusCode)
	}
	session.Default().BumpVersion(ctx, consts.ScopeApp, 1)
	if res := call(); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("after version bump status = %d, want 401", res.StatusCode)
	}
}
