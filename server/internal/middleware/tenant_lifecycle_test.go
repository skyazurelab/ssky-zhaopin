package middleware_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

func TestTenantLifecycleGates(t *testing.T) {
	const secretValue = "{{SECRET_l9q3w8r2}}lifecycle"
	t.Setenv("RECRUIT_JWT_SECRET", secretValue)
	middleware.SetTenantResolver(fakeResolver{
		codes: map[string]tenantctx.Info{
			"provisioning": {ID: 3, Code: "provisioning", Status: consts.TenantStatusProvisioning},
			"grace":        {ID: 4, Code: "grace", Status: consts.TenantStatusGrace},
			"frozen":       {ID: 5, Code: "frozen", Status: consts.TenantStatusFrozen},
			"active":       {ID: 6, Code: "active", Status: consts.TenantStatusActive},
		},
		ids: map[int64]tenantctx.Info{
			1: {ID: 1, Code: "default", Status: consts.TenantStatusActive},
		},
	})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })
	middleware.AllowAnonymous("POST", "/payments/callback/:channel")

	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.TraceID,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.TenantLifecycle,
		)
		ok := func(r *ghttp.Request) { resp.Success(r, g.Map{"ok": true}) }
		group.GET("/api/v1/business", ok)
		group.POST("/api/v1/business", ok)
		group.POST("/api/v1/auth/logout", ok)
		group.GET("/platform/v1/tenants", ok)
		group.GET("/company/v1/orders", ok)
		group.POST("/company/v1/orders", ok)
		group.POST("/payments/callback/mock", ok)
	})

	token := func(tenantID int64, scope, jti string) string {
		raw, err := authn.Issue(authn.NewClaims(tenantID, "1", scope, jti, 0, time.Now().Add(time.Hour)), []byte(secretValue))
		if err != nil {
			t.Fatalf("issue token: %v", err)
		}
		return raw
	}
	call := func(code, method, path, raw string) (int, envelope) {
		response, payload := doRequest(t, method, base+path, nil, func(req *http.Request) {
			req.Header.Set("X-Tenant", code)
			if raw != "" {
				req.Header.Set("Authorization", "Bearer "+raw)
			}
		})
		return response.StatusCode, decodeEnvelope(t, payload)
	}

	// provisioning：平台端与认证会话可用，业务接口一律 403。
	if status, _ := call("provisioning", http.MethodGet, "/api/v1/business", token(3, consts.ScopeApp, "p1")); status != http.StatusForbidden {
		t.Fatalf("provisioning business status = %d, want 403", status)
	}
	if status, _ := call("provisioning", http.MethodGet, "/platform/v1/tenants", token(3, consts.ScopePlatform, "p2")); status != http.StatusOK {
		t.Fatalf("provisioning platform status = %d, want 200", status)
	}
	if status, _ := call("provisioning", http.MethodPost, "/api/v1/auth/logout", token(3, consts.ScopeApp, "p3")); status != http.StatusOK {
		t.Fatalf("provisioning auth status = %d, want 200", status)
	}

	// grace：读放行、写拒绝；续费下单与认证会话例外。
	if status, _ := call("grace", http.MethodGet, "/api/v1/business", token(4, consts.ScopeApp, "g1")); status != http.StatusOK {
		t.Fatalf("grace read status = %d, want 200", status)
	}
	if status, body := call("grace", http.MethodPost, "/api/v1/business", token(4, consts.ScopeApp, "g2")); status != http.StatusForbidden || body.Code != consts.CodeForbidden {
		t.Fatalf("grace write status = %d body=%+v, want 403", status, body)
	}
	if status, _ := call("grace", http.MethodPost, "/company/v1/orders", token(4, consts.ScopeCompany, "g3")); status != http.StatusOK {
		t.Fatalf("grace billing status = %d, want 200", status)
	}
	if status, _ := call("grace", http.MethodPost, "/api/v1/auth/logout", token(4, consts.ScopeApp, "g4")); status != http.StatusOK {
		t.Fatalf("grace auth status = %d, want 200", status)
	}

	// frozen：业务全禁，只读账单、平台端与支付回调可用。
	if status, _ := call("frozen", http.MethodGet, "/api/v1/business", token(5, consts.ScopeApp, "f1")); status != http.StatusForbidden {
		t.Fatalf("frozen business status = %d, want 403", status)
	}
	if status, _ := call("frozen", http.MethodGet, "/company/v1/orders", token(5, consts.ScopeCompany, "f2")); status != http.StatusOK {
		t.Fatalf("frozen billing read status = %d, want 200", status)
	}
	if status, _ := call("frozen", http.MethodPost, "/company/v1/orders", token(5, consts.ScopeCompany, "f3")); status != http.StatusForbidden {
		t.Fatalf("frozen billing write status = %d, want 403", status)
	}
	if status, _ := call("frozen", http.MethodPost, "/payments/callback/mock", ""); status != http.StatusOK {
		t.Fatalf("frozen payment callback status = %d, want 200", status)
	}

	// active：不受闸门影响。
	if status, _ := call("active", http.MethodPost, "/api/v1/business", token(6, consts.ScopeApp, "a1")); status != http.StatusOK {
		t.Fatalf("active write status = %d, want 200", status)
	}
}
