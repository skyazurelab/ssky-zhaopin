package system_test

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

	apisys "recruit/server/api/v1/system"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "catalog-test-secret"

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

	s := g.Server("system-test-" + trace.New())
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
	statements := []string{
		`CREATE TABLE setting (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			group_key TEXT NOT NULL DEFAULT 'site',
			item_key TEXT NOT NULL DEFAULT '',
			item_value TEXT,
			value_type TEXT NOT NULL DEFAULT 'string',
			title TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			is_public INTEGER NOT NULL DEFAULT 0,
			sort INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE admin_operation_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			admin_id INTEGER NOT NULL DEFAULT 0,
			admin_name TEXT NOT NULL DEFAULT '',
			permission_code TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL DEFAULT '',
			path TEXT NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			summary TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL DEFAULT 'success',
			http_code INTEGER NOT NULL DEFAULT 0,
			ip TEXT NOT NULL DEFAULT '',
			duration_ms INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE async_task (
			id TEXT PRIMARY KEY,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			progress INTEGER NOT NULL DEFAULT 0,
			result_url TEXT NOT NULL DEFAULT '',
			error TEXT NOT NULL DEFAULT '',
			retryable INTEGER NOT NULL DEFAULT 0,
			created_by INTEGER NOT NULL DEFAULT 0,
			started_at TEXT,
			finished_at TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			deleted_at TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_review',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE report (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE feedback (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE job_apply (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'submitted',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	const old = "2026-11-20 10:00:00"
	// created_at 按全库约定存 UTC 墙钟时间；仪表盘「今日」再按 CST 自然日换算边界。
	today := time.Now().UTC().Format("2006-01-02 15:04:05")

	insert("setting", g.Map{"id": 1, "tenant_id": 1, "group_key": "app", "item_key": "app_name", "item_value": "好工作招聘", "value_type": "string", "is_public": 1, "created_at": old, "updated_at": old})
	insert("setting", g.Map{"id": 2, "tenant_id": 1, "group_key": "app", "item_key": "wechat_secret", "item_value": "super-secret-value", "value_type": "string", "is_public": 0, "created_at": old, "updated_at": old})
	insert("setting", g.Map{"id": 3, "tenant_id": 1, "group_key": "site", "item_key": "name", "item_value": "星辰招聘", "value_type": "string", "is_public": 0, "created_at": old, "updated_at": old})
	insert("setting", g.Map{"id": 4, "tenant_id": 1, "group_key": "recruit", "item_key": "job_expire_days", "item_value": "30", "value_type": "number", "is_public": 0, "created_at": old, "updated_at": old})
	insert("setting", g.Map{"id": 5, "tenant_id": 2, "group_key": "app", "item_key": "app_name", "item_value": "B 租户招聘", "value_type": "string", "is_public": 1, "created_at": old, "updated_at": old})

	insert("admin_operation_log", g.Map{"id": 1, "tenant_id": 1, "admin_id": 1, "admin_name": "管理员", "permission_code": "job_post.approve", "method": "POST", "path": "/admin/v1/job-posts/9001/approve", "target_id": 9001, "summary": "{\"before\":{\"status\":\"pending_review\"},\"after\":{\"status\":\"published\"}}", "result": "success", "http_code": 200, "ip": "203.0.113.10", "duration_ms": 32, "created_at": old, "updated_at": old})
	insert("admin_operation_log", g.Map{"id": 2, "tenant_id": 1, "admin_id": 1, "admin_name": "管理员", "permission_code": "company.update", "method": "PATCH", "path": "/admin/v1/companies/2001", "target_id": 2001, "summary": "", "result": "success", "http_code": 200, "ip": "", "duration_ms": 12, "created_at": "2026-11-21 09:00:00", "updated_at": "2026-11-21 09:00:00"})
	insert("admin_operation_log", g.Map{"id": 3, "tenant_id": 2, "admin_id": 2, "admin_name": "B 管理员", "permission_code": "job_post.approve", "method": "POST", "path": "/admin/v1/job-posts/4001/approve", "target_id": 4001, "summary": "", "result": "success", "http_code": 200, "ip": "203.0.113.20", "duration_ms": 10, "created_at": old, "updated_at": old})

	insert("async_task", g.Map{"id": "01J8X7A2K4M6P8R0S2T4V6W8", "tenant_id": 1, "type": "export_job_posts", "status": "succeeded", "progress": 100, "result_url": "https://cdn.example.com/export/20261120/job-posts.xlsx", "retryable": 0, "created_at": old, "started_at": old, "finished_at": "2026-11-20 10:00:18", "updated_at": old})
	insert("async_task", g.Map{"id": "01J8X7A2K4M6P8R0S2T4V6W9", "tenant_id": 2, "type": "export_signups", "status": "running", "progress": 40, "created_at": old, "updated_at": old})

	insert("job", g.Map{"id": 1, "tenant_id": 1, "company_id": 1, "title": "职位 1", "status": "pending_review", "created_at": old, "updated_at": old})
	insert("job", g.Map{"id": 2, "tenant_id": 1, "company_id": 1, "title": "职位 2", "status": "published", "created_at": old, "updated_at": old})
	insert("job", g.Map{"id": 3, "tenant_id": 1, "company_id": 1, "title": "职位 3", "status": "published", "deleted_at": "2026-11-01 00:00:00", "created_at": old, "updated_at": old})
	insert("job", g.Map{"id": 4, "tenant_id": 2, "company_id": 1, "title": "职位 4", "status": "pending_review", "created_at": old, "updated_at": old})

	insert("company", g.Map{"id": 1, "tenant_id": 1, "name": "企业 1", "status": "pending_review", "created_at": old, "updated_at": old})
	insert("company", g.Map{"id": 2, "tenant_id": 1, "name": "企业 2", "status": "active", "created_at": today, "updated_at": today})
	insert("company", g.Map{"id": 3, "tenant_id": 2, "name": "企业 3", "status": "active", "created_at": today, "updated_at": today})

	insert("report", g.Map{"id": 1, "tenant_id": 1, "reporter_user_id": 1001, "target_type": "job_post", "target_id": 1, "status": "pending", "created_at": old, "updated_at": old})
	insert("report", g.Map{"id": 2, "tenant_id": 1, "reporter_user_id": 1002, "target_type": "company", "target_id": 1, "status": "pending", "created_at": old, "updated_at": old})
	insert("report", g.Map{"id": 3, "tenant_id": 1, "reporter_user_id": 1003, "target_type": "job_post", "target_id": 2, "status": "upheld", "created_at": old, "updated_at": old})
	insert("report", g.Map{"id": 4, "tenant_id": 2, "reporter_user_id": 2001, "target_type": "job_post", "target_id": 4, "status": "pending", "created_at": old, "updated_at": old})

	insert("feedback", g.Map{"id": 1, "tenant_id": 1, "status": "pending", "created_at": old, "updated_at": old})
	insert("feedback", g.Map{"id": 2, "tenant_id": 1, "status": "processing", "created_at": old, "updated_at": old})
	insert("feedback", g.Map{"id": 3, "tenant_id": 1, "status": "resolved", "created_at": old, "updated_at": old})

	insert("job_apply", g.Map{"id": 1, "tenant_id": 1, "job_id": 1, "company_id": 1, "user_id": 1001, "resume_id": 1, "status": "submitted", "created_at": today, "updated_at": today})
	insert("job_apply", g.Map{"id": 2, "tenant_id": 2, "job_id": 4, "company_id": 3, "user_id": 2001, "resume_id": 2, "status": "submitted", "created_at": today, "updated_at": today})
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
		Errors []apisys.FieldError `json:"errors"`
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

func TestAppConfigPublicOnly(t *testing.T) {
	env := newEnv(t)

	response, body := env.do(http.MethodGet, "/api/v1/app-config", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	config := decodeData[apisys.AppConfig](t, body)
	if config.AppName != "好工作招聘" {
		t.Fatalf("app_name=%q, want 好工作招聘", config.AppName)
	}
	if !config.Features.Live || config.Features.Distribution {
		t.Fatalf("features=%+v", config.Features)
	}
	if len(config.Agreements) != 2 || config.Agreements[0].Code != "user_agreement" {
		t.Fatalf("agreements=%+v", config.Agreements)
	}
	if bytes.Contains(body.Data, []byte("super-secret-value")) {
		t.Fatalf("private setting leaked: %s", string(body.Data))
	}

	_, body = env.do(http.MethodGet, "/api/v1/app-config", "tenant-b", "", nil)
	if got := decodeData[apisys.AppConfig](t, body); got.AppName != "B 租户招聘" {
		t.Fatalf("tenant-b app_name=%q", got.AppName)
	}
}

func TestSettingsDefaultsAndOverrides(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodGet, "/admin/v1/settings", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	settings := decodeData[apisys.TenantSettings](t, body)
	if settings.Site.Name != "星辰招聘" {
		t.Fatalf("site.name=%q", settings.Site.Name)
	}
	if settings.Recruit.JobExpireDays != 30 || !settings.Recruit.JobReviewRequired {
		t.Fatalf("recruit=%+v", settings.Recruit)
	}
	if !settings.Notify.SMSEnabled || settings.Notify.DailySMSLimit != 3000 {
		t.Fatalf("notify defaults=%+v", settings.Notify)
	}
	if settings.UpdatedAt == nil {
		t.Fatal("updated_at is nil")
	}
}

func TestUpdateSettingsPartialAndValidation(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPatch, "/admin/v1/settings", "tenant-a", admin, g.Map{
		"site":    g.Map{"seo_title": "星辰招聘 - 本地好工作"},
		"recruit": g.Map{"job_review_required": false, "job_expire_days": 90},
		"notify":  g.Map{"daily_sms_limit": 500},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("patch status=%d env=%+v", response.StatusCode, body)
	}
	updated := decodeData[apisys.TenantSettings](t, body)
	if updated.Site.SEOTitle != "星辰招聘 - 本地好工作" || updated.Site.Name != "星辰招聘" {
		t.Fatalf("site=%+v, want merge", updated.Site)
	}
	if updated.Recruit.JobReviewRequired || updated.Recruit.JobExpireDays != 90 {
		t.Fatalf("recruit=%+v", updated.Recruit)
	}
	if updated.Notify.DailySMSLimit != 500 || !updated.Notify.SMSEnabled {
		t.Fatalf("notify=%+v", updated.Notify)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/settings", "tenant-a", admin, nil)
	reloaded := decodeData[apisys.TenantSettings](t, body)
	if reloaded.Site.SEOTitle != "星辰招聘 - 本地好工作" || reloaded.Recruit.JobExpireDays != 90 {
		t.Fatalf("reloaded=%+v", reloaded)
	}

	response, body = env.do(http.MethodPatch, "/admin/v1/settings", "tenant-a", admin, g.Map{
		"recruit": g.Map{"job_expire_days": 0, "resume_visibility_default": "secret"},
		"contact": g.Map{"longitude": 200},
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid patch status=%d env=%+v", response.StatusCode, body)
	}
	fields := fieldSet(t, body)
	for _, want := range []string{"job_expire_days", "resume_visibility_default", "longitude"} {
		if !fields[want] {
			t.Fatalf("missing field %q in %+v", want, fields)
		}
	}

	response, _ = env.do(http.MethodGet, "/admin/v1/settings", "tenant-a", env.token(1, "1", consts.ScopeApp), nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("app token on settings status=%d, want 403", response.StatusCode)
	}
}
func TestDashboardCountsAndTrends(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodGet, "/admin/v1/dashboard", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	data := decodeData[apisys.AdminDashboard](t, body)
	counts := data.Counts
	if counts.PendingJobPosts != 1 || counts.PendingCompanies != 1 {
		t.Fatalf("counts=%+v", counts)
	}
	if counts.PendingComplaints != 2 || counts.OpenFeedback != 2 {
		t.Fatalf("counts=%+v", counts)
	}
	if counts.ApplicationsToday != 1 || counts.ActiveJobPosts != 1 || counts.ActiveCompanies != 1 {
		t.Fatalf("counts=%+v", counts)
	}
	if data.Days != 7 {
		t.Fatalf("days=%d, want 7", data.Days)
	}
	if len(data.ApplicationsTrend) != 7 || len(data.NewCompaniesTrend) != 7 {
		t.Fatalf("trend len=%d/%d", len(data.ApplicationsTrend), len(data.NewCompaniesTrend))
	}
	if data.ApplicationsTrend[6].Count != 1 || data.NewCompaniesTrend[6].Count != 1 {
		t.Fatalf("today trend=%+v / %+v", data.ApplicationsTrend[6], data.NewCompaniesTrend[6])
	}
	found := map[string]bool{}
	for _, todo := range data.Todos {
		found[todo.Type] = true
	}
	for _, want := range []string{"job_review", "company_review", "complaint", "feedback"} {
		if !found[want] {
			t.Fatalf("missing todo %q in %+v", want, data.Todos)
		}
	}

	_, body = env.do(http.MethodGet, "/admin/v1/dashboard?days=30", "tenant-a", admin, nil)
	data = decodeData[apisys.AdminDashboard](t, body)
	if data.Days != 30 || len(data.ApplicationsTrend) != 30 || len(data.NewCompaniesTrend) != 30 {
		t.Fatalf("days=30 trend len=%d/%d", len(data.ApplicationsTrend), len(data.NewCompaniesTrend))
	}
	if data.ApplicationsTrend[29].Count != 1 {
		t.Fatalf("days=30 last point=%+v", data.ApplicationsTrend[29])
	}

	_, body = env.do(http.MethodGet, "/admin/v1/dashboard?days=90", "tenant-a", admin, nil)
	data = decodeData[apisys.AdminDashboard](t, body)
	if data.Days != 90 || len(data.ApplicationsTrend) != 90 {
		t.Fatalf("days=90 trend len=%d", len(data.ApplicationsTrend))
	}

	response, body = env.do(http.MethodGet, "/admin/v1/dashboard?days=14", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("days=14 status=%d env=%+v, want 422", response.StatusCode, body)
	}
}

func TestAuditLogsFiltersAndIsolation(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do(http.MethodGet, "/admin/v1/audit-logs", "tenant-a", admin, nil)
	page := decodeData[apisys.AuditLogPage](t, body)
	if page.Total != 2 {
		t.Fatalf("total=%d, want 2（B 租户不串数据）", page.Total)
	}
	first := page.List[0]
	if first.Action != "company.update" || first.TargetType != "company" {
		t.Fatalf("first=%+v", first)
	}
	if first.Operator == nil || first.Operator.Nickname != "管理员" || first.Operator.ID != 1 {
		t.Fatalf("operator=%+v", first.Operator)
	}
	if first.TargetID == nil || *first.TargetID != "2001" {
		t.Fatalf("target_id=%v", first.TargetID)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/audit-logs", "tenant-a", admin, nil)
	page = decodeData[apisys.AuditLogPage](t, body)
	var approve *apisys.TenantAuditLog
	for i := range page.List {
		if page.List[i].ID == 1 {
			approve = &page.List[i]
		}
	}
	if approve == nil || approve.Detail["after"] == nil {
		t.Fatalf("detail=%+v", approve)
	}
	if approve.IP == nil || *approve.IP != "203.0.113.10" {
		t.Fatalf("ip=%v", approve.IP)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/audit-logs?action=job_post.approve", "tenant-a", admin, nil)
	page = decodeData[apisys.AuditLogPage](t, body)
	if page.Total != 1 || page.List[0].ID != 1 {
		t.Fatalf("action filter=%+v", page.List)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/audit-logs?target_type=company", "tenant-a", admin, nil)
	page = decodeData[apisys.AuditLogPage](t, body)
	if page.Total != 1 || page.List[0].ID != 2 {
		t.Fatalf("target_type filter=%+v", page.List)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/audit-logs?operator_id=1", "tenant-a", admin, nil)
	page = decodeData[apisys.AuditLogPage](t, body)
	if page.Total != 2 {
		t.Fatalf("operator filter total=%d", page.Total)
	}

	response, body := env.do(http.MethodGet, "/admin/v1/audit-logs?target_id=abc", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["target_id"] {
		t.Fatalf("invalid target_id=%d env=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodGet, "/admin/v1/audit-logs?created_from=2026/11/20", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["created_from"] {
		t.Fatalf("invalid date=%d env=%+v", response.StatusCode, body)
	}
}

func TestTaskQuery(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	taskID := "01J8X7A2K4M6P8R0S2T4V6W8"

	response, body := env.do(http.MethodGet, "/admin/v1/tasks/"+taskID, "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	task := decodeData[apisys.AsyncTask](t, body)
	if task.Status != "succeeded" || task.Progress != 100 || task.ResultURL == nil {
		t.Fatalf("task=%+v", task)
	}
	if task.StartedAt == nil || task.FinishedAt == nil {
		t.Fatalf("times=%v/%v", task.StartedAt, task.FinishedAt)
	}

	response, _ = env.do(http.MethodGet, "/admin/v1/tasks/01J8X7A2K4M6P8R0S2T4V6W9", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant task status=%d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/admin/v1/tasks/not-exist", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing task status=%d, want 404", response.StatusCode)
	}
}
