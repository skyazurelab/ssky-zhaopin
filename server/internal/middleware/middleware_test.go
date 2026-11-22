package middleware_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

func startServer(t *testing.T, configure func(group *ghttp.RouterGroup)) string {
	t.Helper()
	s := g.Server("mw-test-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.BindStatusHandler(http.StatusNotFound, func(r *ghttp.Request) {
		resp.Fail(r, consts.CodeNotFound, "not found")
	})
	s.Group("/", configure)
	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })

	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	port := s.GetListenedPort()
	if port <= 0 {
		t.Fatal("server did not listen on a port")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func doRequest(t *testing.T, method, url string, body io.Reader, mutate func(*http.Request)) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if mutate != nil {
		mutate(req)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return response, payload
}

func decodeEnvelope(t *testing.T, payload []byte) envelope {
	t.Helper()
	var body envelope
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("decode envelope %q: %v", payload, err)
	}
	return body
}

func TestResponseEnvelopeAndTraceID(t *testing.T) {
	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response)
		group.GET("/ok", func(r *ghttp.Request) {
			resp.Success(r, g.Map{"hello": "world"})
		})
		group.GET("/rule-error", func(r *ghttp.Request) {
			r.SetError(resp.NewError(consts.CodeUnprocessable, "business rule violated"))
		})
		group.GET("/panic", func(r *ghttp.Request) { panic("boom") })
		group.GET("/no-content", func(r *ghttp.Request) { resp.NoContent(r) })
	})

	response, payload := doRequest(t, http.MethodGet, base+"/ok", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	body := decodeEnvelope(t, payload)
	if body.Code != consts.CodeOK || body.Msg != "ok" {
		t.Fatalf("body = %+v, want code=0 msg=ok", body)
	}
	if body.TraceID == "" || !trace.Valid(body.TraceID) {
		t.Fatalf("trace_id = %q, want valid ULID", body.TraceID)
	}
	if header := response.Header.Get(trace.HeaderName); header != body.TraceID {
		t.Fatalf("header trace id = %q, body trace id = %q", header, body.TraceID)
	}
	if string(body.Data) != `{"hello":"world"}` {
		t.Fatalf("data = %s", body.Data)
	}

	response, payload = doRequest(t, http.MethodGet, base+"/rule-error", nil, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", response.StatusCode)
	}
	body = decodeEnvelope(t, payload)
	if body.Code != consts.CodeUnprocessable || body.TraceID == "" {
		t.Fatalf("body = %+v", body)
	}

	response, payload = doRequest(t, http.MethodGet, base+"/panic", nil, nil)
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.StatusCode)
	}
	body = decodeEnvelope(t, payload)
	if body.Code != consts.CodeInternal || body.TraceID == "" {
		t.Fatalf("panic body = %+v", body)
	}

	response, payload = doRequest(t, http.MethodGet, base+"/no-content", nil, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
	if len(payload) != 0 {
		t.Fatalf("204 body = %q, want empty", payload)
	}
}

func TestNotFoundUsesEnvelope(t *testing.T) {
	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response)
	})
	response, payload := doRequest(t, http.MethodGet, base+"/missing", nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.StatusCode)
	}
	body := decodeEnvelope(t, payload)
	if body.Code != consts.CodeNotFound || !trace.Valid(body.TraceID) {
		t.Fatalf("body = %+v", body)
	}
}

func TestTraceIDReusesUpstreamHeader(t *testing.T) {
	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response)
		group.GET("/ok", func(r *ghttp.Request) { resp.Success(r, nil) })
	})
	upstream := trace.New()
	response, payload := doRequest(t, http.MethodGet, base+"/ok", nil, func(req *http.Request) {
		req.Header.Set(trace.HeaderName, upstream)
	})
	body := decodeEnvelope(t, payload)
	if body.TraceID != upstream {
		t.Fatalf("trace_id = %q, want upstream %q", body.TraceID, upstream)
	}
	if response.Header.Get(trace.HeaderName) != upstream {
		t.Fatalf("response header trace id mismatch")
	}
}

type fakeResolver struct {
	hosts map[string]tenantctx.Info
	codes map[string]tenantctx.Info
	ids   map[int64]tenantctx.Info
	err   error
}

func (f fakeResolver) ResolveHost(_ context.Context, host string) (tenantctx.Info, bool, error) {
	if f.err != nil {
		return tenantctx.Info{}, false, f.err
	}
	info, ok := f.hosts[host]
	return info, ok, nil
}

func (f fakeResolver) ResolveCode(_ context.Context, code string) (tenantctx.Info, bool, error) {
	if f.err != nil {
		return tenantctx.Info{}, false, f.err
	}
	info, ok := f.codes[code]
	return info, ok, nil
}

func (f fakeResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	if f.err != nil {
		return tenantctx.Info{}, false, f.err
	}
	info, ok := f.ids[id]
	return info, ok, nil
}

func TestTenantResolutionPriority(t *testing.T) {
	middleware.SetTenantResolver(fakeResolver{
		hosts: map[string]tenantctx.Info{
			"a.example.com": {ID: 7, Code: "a", Status: consts.TenantStatusActive},
		},
		codes: map[string]tenantctx.Info{
			"b": {ID: 8, Code: "b", Status: consts.TenantStatusActive},
			"c": {ID: 9, Code: "c", Status: consts.TenantStatusActive},
		},
		ids: map[int64]tenantctx.Info{
			1: {ID: 1, Code: "default", Status: consts.TenantStatusActive},
		},
	})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response, middleware.Tenant)
		group.GET("/whoami", func(r *ghttp.Request) {
			info, _ := tenantctx.From(r.Context())
			resp.Success(r, g.Map{"id": info.ID, "code": info.Code})
		})
	})

	// Host 优先于 X-Tenant。
	_, payload := doRequest(t, http.MethodGet, base+"/whoami", nil, func(req *http.Request) {
		req.Host = "a.example.com"
		req.Header.Set("X-Tenant", "b")
	})
	if body := decodeEnvelope(t, payload); !strings.Contains(string(body.Data), `"id":7`) {
		t.Fatalf("host should win, data = %s", body.Data)
	}

	// 无 Host 命中时用 X-Tenant。
	_, payload = doRequest(t, http.MethodGet, base+"/whoami", nil, func(req *http.Request) {
		req.Header.Set("X-Tenant", "b")
	})
	if body := decodeEnvelope(t, payload); !strings.Contains(string(body.Data), `"id":8`) {
		t.Fatalf("header should resolve tenant, data = %s", body.Data)
	}

	// 都未命中回落默认租户 1。
	_, payload = doRequest(t, http.MethodGet, base+"/whoami", nil, nil)
	if body := decodeEnvelope(t, payload); !strings.Contains(string(body.Data), `"id":1`) {
		t.Fatalf("default tenant expected, data = %s", body.Data)
	}
}

func TestTenantDisabledRejected(t *testing.T) {
	middleware.SetTenantResolver(fakeResolver{
		ids: map[int64]tenantctx.Info{
			1: {ID: 1, Code: "default", Status: consts.TenantStatusDisabled},
		},
	})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response, middleware.Tenant)
		group.GET("/whoami", func(r *ghttp.Request) { resp.Success(r, nil) })
	})
	response, payload := doRequest(t, http.MethodGet, base+"/whoami", nil, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.StatusCode)
	}
	if body := decodeEnvelope(t, payload); body.Code != consts.CodeForbidden {
		t.Fatalf("body = %+v", body)
	}
}

func TestAuthRejectsTenantMismatch(t *testing.T) {
	t.Setenv("RECRUIT_JWT_SECRET", "test-secret-for-middleware")
	middleware.SetTenantResolver(fakeResolver{
		ids: map[int64]tenantctx.Info{
			1: {ID: 1, Code: "default", Status: consts.TenantStatusActive},
		},
	})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response, middleware.Tenant, middleware.Auth)
		group.GET("/secure", func(r *ghttp.Request) {
			principal, _ := authn.PrincipalFrom(r.Context())
			resp.Success(r, g.Map{"sub": principal.Subject, "scope": principal.Scope})
		})
	})

	secret := []byte("test-secret-for-middleware")
	valid, err := authn.Issue(authn.NewClaims(1, "u-1", consts.ScopeAdmin, "jti-1", 1, time.Now().Add(time.Hour)), secret)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	response, payload := doRequest(t, http.MethodGet, base+"/secure", nil, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+valid)
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("valid token status = %d, body=%s", response.StatusCode, payload)
	}

	mismatch, err := authn.Issue(authn.NewClaims(2, "u-1", consts.ScopeAdmin, "jti-2", 1, time.Now().Add(time.Hour)), secret)
	if err != nil {
		t.Fatalf("issue mismatch token: %v", err)
	}
	response, payload = doRequest(t, http.MethodGet, base+"/secure", nil, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+mismatch)
	})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("mismatch token status = %d, want 401", response.StatusCode)
	}
	if body := decodeEnvelope(t, payload); body.Code != consts.CodeUnauthorized {
		t.Fatalf("body = %+v", body)
	}

	response, payload = doRequest(t, http.MethodGet, base+"/secure", nil, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want 401", response.StatusCode)
	}
	if body := decodeEnvelope(t, payload); body.TraceID == "" {
		t.Fatal("401 envelope must include trace_id")
	}
}

func TestPermissionChecksRoleCodes(t *testing.T) {
	t.Setenv("RECRUIT_JWT_SECRET", "test-secret-for-permission")
	middleware.BindPermission("POST", "/admin/v1/job-posts/:id/approve", consts.PermJobPostApprove)
	middleware.SetTenantResolver(fakeResolver{
		ids: map[int64]tenantctx.Info{
			1: {ID: 1, Code: "default", Status: consts.TenantStatusActive},
		},
	})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })
	t.Cleanup(func() { middleware.SetPermissionResolver(nil) })

	base := startServer(t, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.TraceID, middleware.Response, middleware.Tenant, middleware.Auth, middleware.Permission)
		group.POST("/admin/v1/job-posts/:id/approve", func(r *ghttp.Request) {
			resp.Success(r, g.Map{"permission": middleware.PermissionCode(r.Context())})
		})
	})

	secret := []byte("test-secret-for-permission")
	adminToken, _ := authn.Issue(authn.NewClaims(1, "admin-1", consts.ScopeAdmin, "jti-admin", 1, time.Now().Add(time.Hour)), secret)
	appToken, _ := authn.Issue(authn.NewClaims(1, "app-1", consts.ScopeApp, "jti-app", 1, time.Now().Add(time.Hour)), secret)
	approve := func() (*http.Response, []byte) {
		return doRequest(t, http.MethodPost, base+"/admin/v1/job-posts/12/approve", nil, func(req *http.Request) {
			req.Header.Set("Authorization", "Bearer "+adminToken)
		})
	}

	// 1. 角色不含目标权限码：403。
	middleware.SetPermissionResolver(func(_ context.Context, _ authn.Principal) ([]string, bool, error) {
		return []string{consts.PermJobPostList}, true, nil
	})
	response, payload := approve()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("missing code status = %d, want 403, body=%s", response.StatusCode, payload)
	}
	if body := decodeEnvelope(t, payload); body.Code != consts.CodeForbidden || body.Msg != "permission denied" {
		t.Fatalf("missing code body = %+v, want 403 permission denied", body)
	}

	// 2. 角色含目标权限码：200。
	middleware.SetPermissionResolver(func(_ context.Context, _ authn.Principal) ([]string, bool, error) {
		return []string{consts.PermJobPostApprove}, true, nil
	})
	response, payload = approve()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("granted status = %d, want 200, body=%s", response.StatusCode, payload)
	}
	if !strings.Contains(string(payload), consts.PermJobPostApprove) {
		t.Fatalf("permission code missing: %s", payload)
	}

	// 3. 通配符授予全部权限：200。
	middleware.SetPermissionResolver(func(_ context.Context, _ authn.Principal) ([]string, bool, error) {
		return []string{"*"}, true, nil
	})
	response, payload = approve()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wildcard status = %d, want 200, body=%s", response.StatusCode, payload)
	}

	// 4. 解析出错：fail closed 403，而不是 500。
	middleware.SetPermissionResolver(func(_ context.Context, _ authn.Principal) ([]string, bool, error) {
		return nil, false, errors.New("resolver unavailable")
	})
	response, payload = approve()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("resolver error status = %d, want 403, body=%s", response.StatusCode, payload)
	}
	if body := decodeEnvelope(t, payload); body.Code != consts.CodeForbidden || body.Msg != "permission denied" {
		t.Fatalf("resolver error body = %+v, want 403 permission denied", body)
	}

	// 5. app token 访问 admin 权限码路由：保持 scope 比对 403。
	middleware.SetPermissionResolver(func(_ context.Context, _ authn.Principal) ([]string, bool, error) {
		return []string{consts.PermJobPostApprove}, true, nil
	})
	response, payload = doRequest(t, http.MethodPost, base+"/admin/v1/job-posts/12/approve", nil, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+appToken)
	})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("app token status = %d, want 403, body=%s", response.StatusCode, payload)
	}
	if body := decodeEnvelope(t, payload); body.Code != consts.CodeForbidden || body.Msg != "permission scope mismatch" {
		t.Fatalf("app token body = %+v, want permission scope mismatch", body)
	}

	// 6. 复原默认实现。
	middleware.SetPermissionResolver(nil)
}
