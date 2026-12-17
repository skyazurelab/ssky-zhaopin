package jobfair_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"recruit/server/internal/testkit/dbtest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	apijf "recruit/server/api/v1/jobfair"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "jobfair-test-secret"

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

	s := g.Server("jobfair-test-" + trace.New())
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
	ddls := []string{
		`CREATE TABLE job_fair (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			cover_image TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			content TEXT NULL,
			city_code TEXT NOT NULL DEFAULT '',
			venue TEXT NOT NULL DEFAULT '',
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			organizer_name TEXT NOT NULL DEFAULT '',
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			signup_url TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			view_count INTEGER NOT NULL DEFAULT 0,
			signup_enabled INTEGER NOT NULL DEFAULT 1,
			capacity INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL DEFAULT 'offline',
			signup_deadline DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE event_signup (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			target_type TEXT NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			phone TEXT NOT NULL DEFAULT '',
			identity INTEGER NOT NULL DEFAULT 10,
			company_name TEXT NOT NULL DEFAULT '',
			position_intent TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			audit_remark TEXT NOT NULL DEFAULT '',
			audited_at DATETIME NULL,
			audited_by INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'app',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			nickname TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE resume (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT ''
		)`,
	}
	dbtest.ApplySchema(t, db, ddls...)
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	fair := func(id, tenantID int64, title, status, fairType, start, end, deadline string, capacity, signupEnabled int) {
		insert("job_fair", g.Map{
			"id": id, "tenant_id": tenantID, "title": title, "status": status, "type": fairType,
			"start_at": start, "end_at": end, "signup_deadline": deadline,
			"capacity": capacity, "signup_enabled": signupEnabled, "city_code": "330100",
			"venue": "杭州国际博览中心", "content": "参会说明", "cover_image": "https://cdn.example.com/fair.jpg",
			"created_at": "2026-11-01 02:00:00", "updated_at": "2026-11-01 02:00:00",
		})
	}
	fair(1, 1, "2027 春季招聘会", "published", "offline", "2027-03-01 01:00:00", "2027-03-01 10:00:00", "2027-02-28 10:00:00", 2, 1)
	fair(2, 1, "2026 冬季已结束场次", "ended", "online", "2026-11-01 01:00:00", "2026-11-01 10:00:00", "2026-10-31 10:00:00", 0, 1)
	fair(3, 1, "草稿场次", "draft", "offline", "2027-04-01 01:00:00", "2027-04-01 10:00:00", "2027-03-31 10:00:00", 0, 1)
	fair(4, 1, "已取消场次", "cancelled", "offline", "2027-04-02 01:00:00", "2027-04-02 10:00:00", "2027-03-31 10:00:00", 0, 1)
	fair(5, 2, "B 租户招聘会", "published", "offline", "2027-03-05 01:00:00", "2027-03-05 10:00:00", "2027-03-04 10:00:00", 0, 1)
	fair(6, 1, "仅剩一个名额", "published", "offline", "2027-05-01 01:00:00", "2027-05-01 10:00:00", "2027-04-30 10:00:00", 1, 1)
	fair(7, 1, "未开放报名", "published", "offline", "2027-06-01 01:00:00", "2027-06-01 10:00:00", "2027-05-31 10:00:00", 0, 0)
	fair(8, 1, "报名已截止", "published", "offline", "2027-07-01 01:00:00", "2027-07-01 10:00:00", "2026-11-01 10:00:00", 0, 1)

	insert("event_signup", g.Map{"id": 1, "tenant_id": 1, "target_type": "job_fair", "target_id": 1, "user_id": 501, "name": "王五", "phone": "13800138000", "status": "confirmed", "source": "app", "created_at": "2026-11-10 02:00:00", "updated_at": "2026-11-10 02:00:00"})
	insert("event_signup", g.Map{"id": 2, "tenant_id": 1, "target_type": "job_fair", "target_id": 6, "user_id": 999, "name": "占位者", "phone": "13900139000", "status": "confirmed", "source": "admin", "created_at": "2026-11-11 02:00:00", "updated_at": "2026-11-11 02:00:00"})
	insert("user", g.Map{"id": 501, "tenant_id": 1, "nickname": "王五", "mobile": "13800138000"})
	insert("user", g.Map{"id": 502, "tenant_id": 1, "nickname": "赵六", "mobile": "13700137000"})
	insert("resume", g.Map{"id": 501, "tenant_id": 1, "user_id": 501, "title": "王五的简历"})
	insert("resume", g.Map{"id": 502, "tenant_id": 1, "user_id": 999, "title": "别人的简历"})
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

func (e *testEnv) raw(method, path, tenant, token string) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, nil)
	if err != nil {
		e.t.Fatalf("new raw request: %v", err)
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
		e.t.Fatalf("do raw request: %v", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read raw body: %v", err)
	}
	return response, payload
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
		Errors []apijf.FieldError `json:"errors"`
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

func TestListPublishedFilters(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/job-fairs", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("anonymous list: %d %+v", res.StatusCode, body)
	}
	page := decodeData[apijf.Page](t, body)
	if page.Total != 5 || len(page.List) != 5 {
		t.Fatalf("expected 5 visible fairs, got %+v", page)
	}
	for _, item := range page.List {
		if item.ID == 3 || item.ID == 4 || item.ID == 5 {
			t.Fatalf("draft/cancelled/foreign fair leaked: %+v", item)
		}
	}

	_, body = env.do("GET", "/api/v1/job-fairs?upcoming=true", "tenant-a", "", nil)
	page = decodeData[apijf.Page](t, body)
	if page.Total != 4 || page.List[0].ID != 1 {
		t.Fatalf("upcoming should order by start asc: %+v", page)
	}

	_, body = env.do("GET", "/api/v1/job-fairs?type=online", "tenant-a", "", nil)
	page = decodeData[apijf.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 2 {
		t.Fatalf("type filter failed: %+v", page)
	}

	res, body = env.do("GET", "/api/v1/job-fairs?type=bogus", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["type"] {
		t.Fatalf("bogus type should be 422, got %d %+v", res.StatusCode, body)
	}

	_, body = env.do("GET", "/api/v1/job-fairs", "tenant-b", "", nil)
	page = decodeData[apijf.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 5 {
		t.Fatalf("tenant isolation failed: %+v", page)
	}
}

func TestDetailAndMySignup(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/job-fairs/1", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("detail: %d %+v", res.StatusCode, body)
	}
	detail := decodeData[apijf.Detail](t, body)
	if detail.Title != "2027 春季招聘会" || detail.SignupCount != 1 || detail.MySignup != nil {
		t.Fatalf("unexpected anonymous detail: %+v", detail)
	}
	if detail.StartAt == nil || *detail.StartAt != "2027-03-01T09:00:00+08:00" {
		t.Fatalf("start_at not formatted: %+v", detail.StartAt)
	}

	app := env.token(1, "501", consts.ScopeApp)
	_, body = env.do("GET", "/api/v1/job-fairs/1", "tenant-a", app, nil)
	detail = decodeData[apijf.Detail](t, body)
	if detail.MySignup == nil || detail.MySignup.Status != "confirmed" || detail.MySignup.FairID != 1 {
		t.Fatalf("my_signup missing: %+v", detail)
	}

	res, _ = env.do("GET", "/api/v1/job-fairs/3", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("draft detail should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/api/v1/job-fairs/5", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("foreign fair should be 404, got %d", res.StatusCode)
	}
}

func TestSignupValidationAndIdempotency(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "502", consts.ScopeApp)

	res, body := env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", "", map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous signup should be 401, got %d", res.StatusCode)
	}

	company := env.token(1, "1", consts.ScopeCompany)
	res, _ = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", company, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company scope should be 403, got %d", res.StatusCode)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "123"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["phone"] {
		t.Fatalf("bad phone should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000", "resume_id": 502})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["resume_id"] {
		t.Fatalf("foreign resume should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000", "resume_id": 501})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["resume_id"] {
		t.Fatalf("resume owned by another user should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first signup should be 201, got %d %+v", res.StatusCode, body)
	}
	created := decodeData[apijf.Signup](t, body)
	if created.FairID != 1 || created.Name != "赵六" || created.Source != "user" {
		t.Fatalf("unexpected signup: %+v", created)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/1/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("repeat signup should be 200, got %d %+v", res.StatusCode, body)
	}
	repeat := decodeData[apijf.Signup](t, body)
	if repeat.ID != created.ID {
		t.Fatalf("repeat signup should reuse record: %+v vs %+v", created, repeat)
	}

	res, body = env.do("POST", "/api/v1/job-fairs/6/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["capacity"] {
		t.Fatalf("full fair should be 422, got %d %+v", res.StatusCode, body)
	}
	res, body = env.do("POST", "/api/v1/job-fairs/7/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["signup_enabled"] {
		t.Fatalf("disabled signup should be 422, got %d %+v", res.StatusCode, body)
	}
	res, body = env.do("POST", "/api/v1/job-fairs/8/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["signup_deadline"] {
		t.Fatalf("expired signup should be 422, got %d %+v", res.StatusCode, body)
	}
	res, _ = env.do("POST", "/api/v1/job-fairs/9999/signup", "tenant-a", app, map[string]any{"name": "赵六", "phone": "13700137000"})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing fair should be 404, got %d", res.StatusCode)
	}
}

func TestCancelSignupIdempotent(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "501", consts.ScopeApp)

	res, body := env.do("DELETE", "/api/v1/job-fairs/1/signup", "tenant-a", app, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("cancel should be 204, got %d %+v", res.StatusCode, body)
	}
	res, _ = env.do("DELETE", "/api/v1/job-fairs/1/signup", "tenant-a", app, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("repeat cancel should be 204, got %d", res.StatusCode)
	}

	_, body = env.do("GET", "/api/v1/job-fairs/1", "tenant-a", app, nil)
	if detail := decodeData[apijf.Detail](t, body); detail.MySignup != nil || detail.SignupCount != 0 {
		t.Fatalf("cancelled signup should disappear: %+v", detail)
	}

	res, _ = env.do("DELETE", "/api/v1/job-fairs/9999/signup", "tenant-a", app, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cancel missing fair should be 404, got %d", res.StatusCode)
	}
}

func TestAdminCRUDAndSignups(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/job-fairs", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("admin list: %d %+v", res.StatusCode, body)
	}
	if page := decodeData[apijf.Page](t, body); page.Total != 7 {
		t.Fatalf("admin list should include drafts: %+v", page)
	}

	_, body = env.do("GET", "/admin/v1/job-fairs?keyword=春季", "tenant-a", admin, nil)
	if page := decodeData[apijf.Page](t, body); page.Total != 1 || page.List[0].ID != 1 {
		t.Fatalf("keyword filter failed: %+v", page)
	}

	res, body = env.do("POST", "/admin/v1/job-fairs", "tenant-a", admin, map[string]any{"start_at": "2027-08-01 09:00:00", "end_at": "2027-08-01 18:00:00"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["title"] {
		t.Fatalf("missing title should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/job-fairs", "tenant-a", admin, map[string]any{
		"title": "2027 秋招专场", "start_at": "2027-08-01 09:00:00", "end_at": "2027-08-01 18:00:00",
		"signup_deadline": "2027-07-31 18:00:00", "capacity": 100, "city": "330100",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apijf.Fair](t, body)
	if created.Status != "draft" || created.Title != "2027 秋招专场" {
		t.Fatalf("unexpected created fair: %+v", created)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/job-fairs/%d", created.ID) {
		t.Fatalf("location wrong: %q", loc)
	}

	res, body = env.do("PATCH", fmt.Sprintf("/admin/v1/job-fairs/%d", created.ID), "tenant-a", admin, map[string]any{"status": "published"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch: %d %+v", res.StatusCode, body)
	}
	if updated := decodeData[apijf.Fair](t, body); updated.Status != "published" || updated.Title != "2027 秋招专场" {
		t.Fatalf("partial update failed: %+v", updated)
	}

	res, body = env.do("PATCH", "/admin/v1/job-fairs/1", "tenant-a", admin, map[string]any{"end_at": "2027-02-01 09:00:00"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["end_at"] {
		t.Fatalf("end before start should be 422, got %d %+v", res.StatusCode, body)
	}

	_, body = env.do("GET", "/admin/v1/job-fairs/1/signups", "tenant-a", admin, nil)
	if page := decodeData[apijf.SignupPage](t, body); page.Total != 1 || page.List[0].User == nil {
		t.Fatalf("signup list failed: %+v", page)
	}
	_, body = env.do("GET", "/admin/v1/job-fairs/6/signups?source=admin", "tenant-a", admin, nil)
	if page := decodeData[apijf.SignupPage](t, body); page.Total != 1 || page.List[0].Source != "admin" {
		t.Fatalf("source filter failed: %+v", page)
	}
	_, body = env.do("GET", "/admin/v1/job-fairs/6/signups?source=user", "tenant-a", admin, nil)
	if page := decodeData[apijf.SignupPage](t, body); page.Total != 0 {
		t.Fatalf("source=user should be empty: %+v", page)
	}
	res, _ = env.do("GET", "/admin/v1/job-fairs/9999/signups", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing fair signups should be 404, got %d", res.StatusCode)
	}

	app := env.token(1, "501", consts.ScopeApp)
	res, _ = env.do("GET", "/admin/v1/job-fairs", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/job-fairs", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}

func TestExportSignupsCSVMatchesList(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	ctx := context.Background()
	for _, row := range []g.Map{
		// 真实 DDL 有 uk_tenant_id_target_type_target_id_user_id，同一场次内 user_id 必须不同。
		{"id": 20, "tenant_id": 1, "target_type": "job_fair", "target_id": 1, "user_id": 1001, "name": "李雷", "phone": "13600136000", "status": "pending", "source": "app", "created_at": "2026-11-12 02:00:00", "updated_at": "2026-11-12 02:00:00"},
		{"id": 21, "tenant_id": 1, "target_type": "job_fair", "target_id": 1, "user_id": 1002, "name": "韩梅梅", "phone": "13500135000", "status": "checked_in", "source": "app", "created_at": "2026-11-12 03:00:00", "updated_at": "2026-11-12 03:00:00"},
	} {
		if _, err := env.db.Model("event_signup").Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed export signup: %v", err)
		}
	}

	_, body := env.do("GET", "/admin/v1/job-fairs/1/signups", "tenant-a", admin, nil)
	page := decodeData[apijf.SignupPage](t, body)
	if page.Total != 3 {
		t.Fatalf("list total before export = %d, want 3", page.Total)
	}

	res, payload := env.raw("GET", "/admin/v1/job-fairs/1/signups/export", "tenant-a", admin)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("export status = %d, body = %s", res.StatusCode, payload)
	}
	if contentType := res.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/csv") {
		t.Fatalf("export content type = %q, want text/csv", contentType)
	}
	disposition := res.Header.Get("Content-Disposition")
	if !strings.Contains(disposition, "attachment;") || !strings.Contains(disposition, ".csv") {
		t.Fatalf("export content disposition = %q", disposition)
	}

	trimmed := bytes.TrimPrefix(payload, []byte("\xEF\xBB\xBF"))
	records, err := csv.NewReader(bytes.NewReader(trimmed)).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v\n%s", err, payload)
	}
	wantHeader := []string{"报名ID", "姓名", "手机号", "状态", "来源", "简历ID", "公司", "意向岗位", "备注", "报名时间"}
	if len(records) == 0 || strings.Join(records[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("csv header = %v, want %v", records[0], wantHeader)
	}
	if got := len(records) - 1; got != page.Total {
		t.Fatalf("csv rows = %d, list total = %d", got, page.Total)
	}
	if records[1][1] != "韩梅梅" || records[1][3] != "checked_in" || records[1][4] != "user" {
		t.Fatalf("csv first row = %v, want newest signup", records[1])
	}
	if records[1][9] != "2026-11-12 11:00:00" {
		t.Fatalf("csv created_at = %q, want CST formatted", records[1][9])
	}

	_, body = env.do("GET", "/admin/v1/job-fairs/6/signups?source=admin", "tenant-a", admin, nil)
	sourcePage := decodeData[apijf.SignupPage](t, body)
	_, payload = env.raw("GET", "/admin/v1/job-fairs/6/signups/export?source=admin", "tenant-a", admin)
	records, err = csv.NewReader(bytes.NewReader(bytes.TrimPrefix(payload, []byte("\xEF\xBB\xBF")))).ReadAll()
	if err != nil {
		t.Fatalf("parse filtered csv: %v", err)
	}
	if got := len(records) - 1; got != sourcePage.Total || got != 1 {
		t.Fatalf("filtered csv rows = %d, list total = %d", got, sourcePage.Total)
	}
	if records[1][4] != "admin" || records[1][1] != "占位者" {
		t.Fatalf("filtered csv row = %v", records[1])
	}

	res, payload = env.raw("GET", "/admin/v1/job-fairs/2/signups/export", "tenant-a", admin)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("empty export status = %d", res.StatusCode)
	}
	records, err = csv.NewReader(bytes.NewReader(bytes.TrimPrefix(payload, []byte("\xEF\xBB\xBF")))).ReadAll()
	if err != nil {
		t.Fatalf("parse empty csv: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("empty export should only have header, got %v", records)
	}

	res, body = env.do("GET", "/admin/v1/job-fairs/1/signups/export?status=bogus", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("invalid status export = %d %+v, want 422 status", res.StatusCode, body)
	}
	res, _ = env.raw("GET", "/admin/v1/job-fairs/9999/signups/export", "tenant-a", admin)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing fair export = %d, want 404", res.StatusCode)
	}
	app := env.token(1, "501", consts.ScopeApp)
	res, _ = env.raw("GET", "/admin/v1/job-fairs/1/signups/export", "tenant-a", app)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope export = %d, want 403", res.StatusCode)
	}
}
