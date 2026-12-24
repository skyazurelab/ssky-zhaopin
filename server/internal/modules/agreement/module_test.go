package agreement_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"recruit/server/internal/testkit/dbtest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	apiag "recruit/server/api/v1/agreement"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "agreement-test-secret"

type testEnv struct {
	t    *testing.T
	base string
	db   gdb.DB
}

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

type fakeResolver struct{}

func (fakeResolver) ResolveHost(context.Context, string) (tenantctx.Info, bool, error) {
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveCode(_ context.Context, code string) (tenantctx.Info, bool, error) {
	switch code {
	case "tenant-a":
		return tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive}, true, nil
	case "tenant-b":
		return tenantctx.Info{ID: 2, Code: "tenant-b", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)

	db := dbtest.Open(t)
	seedSchema(t, db)
	seedFixtures(t, db)
	testkit.SeedAdminPermission(t, db)
	dbtest.SyncIdentity(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("agreement-test-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Permission,
		)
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
	if s.GetListenedPort() <= 0 {
		t.Fatal("server did not listen")
	}
	return &testEnv{t: t, base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()), db: db}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	ddl := `CREATE TABLE agreement (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		code TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL DEFAULT '',
		summary TEXT NULL,
		content TEXT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		version INTEGER NOT NULL DEFAULT 1,
		requires_consent INTEGER NOT NULL DEFAULT 0,
		change_note TEXT NULL,
		effective_at DATETIME NULL,
		published_at DATETIME NULL,
		published_by INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`
	dbtest.ApplySchema(t, db, ddl)
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(row g.Map) {
		if _, err := db.Model("agreement").Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed agreement: %v", err)
		}
	}
	insert(g.Map{"id": 1, "tenant_id": 1, "code": "user_agreement", "title": "用户服务协议", "summary": "旧版", "content": "旧版正文", "status": "published", "version": 1, "requires_consent": 1, "effective_at": "2026-01-01 00:00:00", "published_at": "2025-12-20 02:00:00", "published_by": 1, "created_at": "2025-12-19 02:00:00", "updated_at": "2025-12-20 02:00:00"})
	insert(g.Map{"id": 2, "tenant_id": 1, "code": "user_agreement", "title": "用户服务协议", "summary": "现行版", "content": "现行正文", "status": "published", "version": 2, "requires_consent": 1, "change_note": "补充注销流程", "effective_at": "2026-10-01 00:00:00", "published_at": "2026-09-25 02:00:00", "published_by": 1, "created_at": "2026-09-20 02:00:00", "updated_at": "2026-09-25 02:00:00"})
	insert(g.Map{"id": 3, "tenant_id": 1, "code": "privacy_policy", "title": "隐私政策", "content": "隐私正文", "status": "published", "version": 1, "requires_consent": 0, "effective_at": "2026-09-01 00:00:00", "published_at": "2026-08-25 02:00:00", "published_by": 1, "created_at": "2026-08-20 02:00:00", "updated_at": "2026-08-25 02:00:00"})
	insert(g.Map{"id": 4, "tenant_id": 1, "code": "privacy_policy", "title": "隐私政策", "content": "草稿正文", "status": "draft", "version": 2, "requires_consent": 1, "created_at": "2026-11-19 02:00:00", "updated_at": "2026-11-19 02:00:00"})
	insert(g.Map{"id": 5, "tenant_id": 1, "code": "privacy_policy", "title": "隐私政策", "content": "预约正文", "status": "published", "version": 3, "requires_consent": 1, "effective_at": "2027-06-01 00:00:00", "published_at": "2026-11-01 02:00:00", "published_by": 1, "created_at": "2026-10-30 02:00:00", "updated_at": "2026-11-01 02:00:00"})
	insert(g.Map{"id": 6, "tenant_id": 1, "code": "company_agreement", "title": "企业入驻协议", "content": "归档正文", "status": "archived", "version": 1, "requires_consent": 0, "effective_at": "2025-01-01 00:00:00", "created_at": "2024-12-01 02:00:00", "updated_at": "2025-01-02 02:00:00"})
	insert(g.Map{"id": 7, "tenant_id": 2, "code": "user_agreement", "title": "B 租户协议", "content": "B 正文", "status": "published", "version": 1, "requires_consent": 1, "effective_at": "2026-01-01 00:00:00", "created_at": "2025-12-01 02:00:00", "updated_at": "2025-12-02 02:00:00"})
	insert(g.Map{"id": 8, "tenant_id": 1, "code": "refund_policy", "title": "退款规则", "content": "退款正文", "status": "published", "version": 1, "requires_consent": 0, "effective_at": "2026-05-01 00:00:00", "published_at": "2026-04-25 02:00:00", "published_by": 1, "created_at": "2026-04-20 02:00:00", "updated_at": "2026-04-25 02:00:00"})
}

func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), 0, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

func (e *testEnv) do(method, path, tenant, token string, body any) (*http.Response, envelope) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, e.base+path, reader)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(bytes.TrimSpace(payload)) > 0 {
		if err = json.Unmarshal(payload, &env); err != nil {
			e.t.Fatalf("decode envelope %q: %v", payload, err)
		}
	}
	return response, env
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data %s: %v", string(env.Data), err)
	}
	return value
}

func fieldSet(t *testing.T, env envelope) map[string]bool {
	t.Helper()
	var payload struct {
		Errors []apiag.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(env.Data, &payload); err != nil {
		t.Fatalf("decode errors %s: %v", string(env.Data), err)
	}
	fields := map[string]bool{}
	for _, item := range payload.Errors {
		fields[item.Field] = true
	}
	return fields
}

func TestListEffectiveDedupesAndFilters(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/agreements", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("anonymous list: %d %+v", res.StatusCode, body)
	}
	list := decodeData[apiag.ListResult](t, body)
	if len(list.List) != 3 {
		t.Fatalf("expected 3 effective codes, got %+v", list.List)
	}
	byCode := map[string]apiag.Brief{}
	for _, item := range list.List {
		byCode[item.Code] = item
	}
	if got := byCode["user_agreement"]; got.Version != 2 || !got.RequiresConsent {
		t.Fatalf("user_agreement should resolve to v2: %+v", got)
	}
	if got := byCode["privacy_policy"]; got.Version != 1 {
		t.Fatalf("privacy_policy should stay on v1 until 2027-06: %+v", got)
	}
	if _, ok := byCode["company_agreement"]; ok {
		t.Fatalf("archived agreement should not be listed")
	}

	_, body = env.do("GET", "/api/v1/agreements?requires_consent=true", "tenant-a", "", nil)
	list = decodeData[apiag.ListResult](t, body)
	if len(list.List) != 1 || list.List[0].Code != "user_agreement" {
		t.Fatalf("requires_consent filter failed: %+v", list.List)
	}

	_, body = env.do("GET", "/api/v1/agreements", "tenant-b", "", nil)
	list = decodeData[apiag.ListResult](t, body)
	if len(list.List) != 1 || list.List[0].ID != 7 {
		t.Fatalf("tenant isolation failed: %+v", list.List)
	}
}

func TestGetContentByCodeAndVersion(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/agreements/user_agreement", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("detail: %d %+v", res.StatusCode, body)
	}
	item := decodeData[apiag.Agreement](t, body)
	if item.Version != 2 || item.Content != "现行正文" || item.Status != "published" {
		t.Fatalf("should return current version: %+v", item)
	}
	if item.EffectiveAt != "2026-10-01T08:00:00+08:00" {
		t.Fatalf("effective_at not formatted: %q", item.EffectiveAt)
	}
	if item.PublishedBy == nil || item.PublishedBy.Nickname != "管理员" || item.PublishedBy.MobileMasked == nil || *item.PublishedBy.MobileMasked != "138****0001" {
		t.Fatalf("published_by missing: %+v", item.PublishedBy)
	}

	_, body = env.do("GET", "/api/v1/agreements/USER_AGREEMENT?version=1", "tenant-a", "", nil)
	if history := decodeData[apiag.Agreement](t, body); history.Version != 1 || history.Content != "旧版正文" {
		t.Fatalf("uppercase code lookup failed: %+v", history)
	}

	_, body = env.do("GET", "/api/v1/agreements/user_agreement?version=1", "tenant-a", "", nil)
	if history := decodeData[apiag.Agreement](t, body); history.Version != 1 || history.Content != "旧版正文" {
		t.Fatalf("history version failed: %+v", history)
	}

	res, _ = env.do("GET", "/api/v1/agreements/privacy_policy?version=3", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("future version should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/api/v1/agreements/privacy_policy?version=2", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("draft version should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/api/v1/agreements/company_agreement", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("archived should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/api/v1/agreements/user_agreement", "tenant-b", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("tenant-b should read its own agreement, got %d", res.StatusCode)
	}
	_, body = env.do("GET", "/api/v1/agreements/user_agreement", "tenant-b", "", nil)
	if item = decodeData[apiag.Agreement](t, body); item.ID != 7 {
		t.Fatalf("tenant isolation failed: %+v", item)
	}
}

func TestAgreementCodeCaseInsensitiveLegacyRows(t *testing.T) {
	env := newEnv(t)
	if _, err := env.db.Model("agreement").Ctx(context.Background()).Unscoped().Data(g.Map{
		"id": 9, "tenant_id": 1, "code": "Legacy_Terms", "title": "历史大写协议",
		"content": "历史正文", "status": "published", "version": 1, "requires_consent": 0,
		"effective_at": "2026-01-01 00:00:00", "published_at": "2025-12-20 02:00:00",
		"published_by": 1, "created_at": "2025-12-19 02:00:00", "updated_at": "2025-12-20 02:00:00",
	}).Insert(); err != nil {
		t.Fatalf("seed legacy uppercase agreement: %v", err)
	}

	// 历史混合大小写 code 在小写查询下仍可命中（跨库 LOWER 比较）。
	res, body := env.do("GET", "/api/v1/agreements/legacy_terms", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("legacy uppercase code lookup: %d %+v", res.StatusCode, body)
	}
	if item := decodeData[apiag.Agreement](t, body); item.Code != "Legacy_Terms" || item.Content != "历史正文" {
		t.Fatalf("legacy uppercase code lookup returned %+v", item)
	}

	admin := env.token(1, "1", consts.ScopeAdmin)
	_, body = env.do("GET", "/admin/v1/agreements?code=LEGACY_TERMS", "tenant-a", admin, nil)
	if page := decodeData[apiag.Page](t, body); page.Total != 1 || page.List[0].Code != "Legacy_Terms" {
		t.Fatalf("legacy uppercase admin filter returned %+v", page)
	}
}

func TestAdminListAndCreate(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("GET", "/admin/v1/agreements", "tenant-a", admin, nil)
	if page := decodeData[apiag.Page](t, body); page.Total != 7 || page.List[0].Code != "company_agreement" {
		t.Fatalf("admin list failed: %+v", page)
	}
	_, body = env.do("GET", "/admin/v1/agreements?code=PRIVACY_POLICY", "tenant-a", admin, nil)
	if page := decodeData[apiag.Page](t, body); page.Total != 3 || page.List[0].Version != 3 {
		t.Fatalf("code filter should order version desc: %+v", page)
	}
	res, body := env.do("GET", "/admin/v1/agreements?status=bogus", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("bogus status should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/agreements", "tenant-a", admin, map[string]any{"code": "Bad Code", "title": "x", "content": ""})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid create should be 422, got %d %+v", res.StatusCode, body)
	}
	if fields := fieldSet(t, body); !fields["code"] || !fields["title"] || !fields["content"] {
		t.Fatalf("invalid create should report all fields: %+v", fields)
	}

	res, body = env.do("POST", "/admin/v1/agreements", "tenant-a", admin, map[string]any{
		"code": "Refund_Policy", "title": "退款规则新版", "content": "新版正文", "requires_consent": true, "summary": "2026 版",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiag.Agreement](t, body)
	if created.Code != "refund_policy" || created.Version != 2 || created.Status != "draft" || !created.RequiresConsent {
		t.Fatalf("default version should be max+1: %+v", created)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/agreements/%d", created.ID) {
		t.Fatalf("location wrong: %q", loc)
	}

	res, _ = env.do("POST", "/admin/v1/agreements", "tenant-a", admin, map[string]any{
		"code": "refund_policy", "title": "重复版本", "content": "正文", "version": 1,
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate version should be 409, got %d", res.StatusCode)
	}

	app := env.token(1, "501", consts.ScopeApp)
	res, _ = env.do("GET", "/admin/v1/agreements", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/agreements", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}

func TestUpdateAndDeleteDraftOnly(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("PATCH", "/admin/v1/agreements/4", "tenant-a", admin, map[string]any{"title": "隐私政策 2026 版", "requires_consent": false})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch draft: %d %+v", res.StatusCode, body)
	}
	updated := decodeData[apiag.Agreement](t, body)
	if updated.Title != "隐私政策 2026 版" || updated.RequiresConsent || updated.Content != "草稿正文" {
		t.Fatalf("partial update failed: %+v", updated)
	}

	res, _ = env.do("PATCH", "/admin/v1/agreements/4", "tenant-a", admin, map[string]any{"title": "x"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short title should be 422, got %d", res.StatusCode)
	}
	res, _ = env.do("PATCH", "/admin/v1/agreements/3", "tenant-a", admin, map[string]any{"title": "改动已发布版本"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("published version should be 409, got %d", res.StatusCode)
	}

	res, _ = env.do("DELETE", "/admin/v1/agreements/3", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("delete published should be 409, got %d", res.StatusCode)
	}
	res, _ = env.do("DELETE", "/admin/v1/agreements/4", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete draft should be 204, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/agreements/4", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted draft should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("DELETE", "/admin/v1/agreements/9999", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing draft should be 404, got %d", res.StatusCode)
	}
}

func TestPublishScheduledAndIdempotency(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	// 必须用未来时间：写死日期会随真实时间推移变成“已生效”，用例随之失效。
	effectiveAt := time.Now().In(time.FixedZone("CST", 8*3600)).AddDate(0, 0, 3).Format(time.RFC3339)

	res, body := env.do("POST", "/admin/v1/agreements/4/publish", "tenant-a", admin, map[string]any{"effective_at": effectiveAt})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("publish: %d %+v", res.StatusCode, body)
	}
	action := decodeData[apiag.ActionResult](t, body)
	if action.ID != 4 || action.Status != "published" || action.EffectiveAt != effectiveAt {
		t.Fatalf("unexpected publish result: %+v", action)
	}

	_, body = env.do("GET", "/api/v1/agreements/privacy_policy", "tenant-a", "", nil)
	if item := decodeData[apiag.Agreement](t, body); item.Version != 1 {
		t.Fatalf("scheduled version must not take effect early: %+v", item)
	}

	_, body = env.do("GET", "/admin/v1/agreements/4", "tenant-a", admin, nil)
	published := decodeData[apiag.Agreement](t, body)
	if published.Status != "published" || published.PublishedAt == nil || published.PublishedBy == nil {
		t.Fatalf("published metadata missing: %+v", published)
	}

	res, _ = env.do("POST", "/admin/v1/agreements/4/publish", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("republish should be 409, got %d", res.StatusCode)
	}
	res, _ = env.do("POST", "/admin/v1/agreements/9999/publish", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing id publish should be 404, got %d", res.StatusCode)
	}
}

func TestPublishDefaultNow(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/agreements", "tenant-a", admin, map[string]any{
		"code": "job_posting_rules", "title": "职位发布规范", "content": "规范正文",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiag.Agreement](t, body)
	res, body = env.do("POST", fmt.Sprintf("/admin/v1/agreements/%d/publish", created.ID), "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("publish without body: %d %+v", res.StatusCode, body)
	}
	action := decodeData[apiag.ActionResult](t, body)
	if action.Status != "published" || action.EffectiveAt == "" {
		t.Fatalf("default effective_at missing: %+v", action)
	}

	_, body = env.do("GET", "/api/v1/agreements/job_posting_rules", "tenant-a", "", nil)
	if item := decodeData[apiag.Agreement](t, body); item.ID != created.ID {
		t.Fatalf("published agreement should be readable: %+v", item)
	}
}
