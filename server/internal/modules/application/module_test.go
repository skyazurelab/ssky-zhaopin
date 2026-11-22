package application_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/applications"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "application-module-test-secret"

// ---------------------------------------------------------------------------
// 测试环境
// ---------------------------------------------------------------------------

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

type fieldErrors struct {
	Errors []applications.FieldError `json:"errors"`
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

	path := filepath.Join(t.TempDir(), "application.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedSchema(t, db)
	testkit.SeedAdminPermission(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("application-test-" + trace.New())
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
	if err = s.Start(); err != nil {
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
	return &testEnv{
		t:    t,
		base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()),
		db:   db,
	}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			nickname TEXT NOT NULL DEFAULT '',
			avatar TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT 'undisclosed',
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			owner_user_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			short_name TEXT NOT NULL DEFAULT '',
			logo TEXT NOT NULL DEFAULT '',
			industry_id INTEGER NOT NULL DEFAULT 0,
			scale TEXT NOT NULL DEFAULT '',
			province_code TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE user_notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			receiver_type TEXT NOT NULL DEFAULT '',
			receiver_id INTEGER NOT NULL DEFAULT 0,
			biz_type TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			content TEXT,
			is_read INTEGER NOT NULL DEFAULT 0,
			read_at TEXT,
			link_type TEXT NOT NULL DEFAULT '',
			link_value TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			company_id INTEGER NOT NULL DEFAULT 0,
			publisher_company_user_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			category_id INTEGER NOT NULL DEFAULT 0,
			employment_type TEXT NOT NULL DEFAULT 'full_time',
			experience_level TEXT NOT NULL DEFAULT 'none',
			education_level TEXT NOT NULL DEFAULT 'none',
			salary_min_cent INTEGER NOT NULL DEFAULT 0,
			salary_max_cent INTEGER NOT NULL DEFAULT 0,
			salary_months INTEGER NOT NULL DEFAULT 12,
			headcount INTEGER NOT NULL DEFAULT 1,
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT '',
			address TEXT NOT NULL DEFAULT '',
			longitude REAL NOT NULL DEFAULT 0,
			latitude REAL NOT NULL DEFAULT 0,
			description TEXT,
			requirement TEXT,
			benefit_tags TEXT,
			is_top INTEGER NOT NULL DEFAULT 0,
			refreshed_at TEXT,
			view_count INTEGER NOT NULL DEFAULT 0,
			apply_count INTEGER NOT NULL DEFAULT 0,
			topped_until TEXT,
			published_at TEXT,
			expires_at TEXT,
			offline_reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT 'undisclosed',
			birth_date TEXT,
			mobile TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			education_level TEXT NOT NULL DEFAULT 'none',
			work_years INTEGER NOT NULL DEFAULT 0,
			current_city_code TEXT NOT NULL DEFAULT '',
			job_status TEXT NOT NULL DEFAULT 'looking',
			self_intro TEXT,
			expect_city_code TEXT NOT NULL DEFAULT '',
			expect_category_id INTEGER NOT NULL DEFAULT 0,
			expect_salary_min_cent INTEGER NOT NULL DEFAULT 0,
			expect_salary_max_cent INTEGER NOT NULL DEFAULT 0,
			is_default INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			is_public INTEGER NOT NULL DEFAULT 1,
			top_expire_at TEXT,
			top_updated_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume_attachment (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			url TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			size INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			file_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume_education (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			school TEXT NOT NULL DEFAULT '',
			major TEXT,
			degree TEXT NOT NULL DEFAULT 'none',
			start_on TEXT,
			end_on TEXT,
			experience TEXT,
			is_full_time INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume_work (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			company_name TEXT NOT NULL DEFAULT '',
			position TEXT NOT NULL DEFAULT '',
			start_on TEXT,
			end_on TEXT,
			description TEXT,
			is_current INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume_project (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			role TEXT,
			start_on TEXT,
			end_on TEXT,
			description TEXT,
			link_url TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE job_apply (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'miniapp',
			status TEXT NOT NULL DEFAULT 'submitted',
			last_action_at TEXT,
			company_remark TEXT NOT NULL DEFAULT '',
			user_remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX uk_job_apply ON job_apply (tenant_id, job_id, user_id, resume_id)`,
		`CREATE TABLE company_resume_view (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX uk_company_resume_view ON company_resume_view (tenant_id, company_id, resume_id)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			end_at TEXT,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_used INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE job_apply_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_apply_id INTEGER NOT NULL DEFAULT 0,
			from_status TEXT NOT NULL DEFAULT '',
			to_status TEXT NOT NULL DEFAULT '',
			operator_type TEXT NOT NULL DEFAULT '',
			operator_id INTEGER NOT NULL DEFAULT 0,
			remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
	}
	ctx := context.Background()
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create table: %v\n%s", err, statement)
		}
	}
}

// ---------------------------------------------------------------------------
// HTTP 辅助
// ---------------------------------------------------------------------------

func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), 1, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

func (e *testEnv) request(headers map[string]string, method, path, tenant, token string, body io.Reader) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, body)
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
	for key, value := range headers {
		req.Header.Set(key, value)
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
	return response, payload
}

func (e *testEnv) doJSON(method, path, tenant, token string, payload any) (*http.Response, envelope) {
	e.t.Helper()
	return e.doJSONHeaders(method, path, tenant, token, payload, nil)
}

func (e *testEnv) doJSONHeaders(method, path, tenant, token string, payload any, headers map[string]string) (*http.Response, envelope) {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	response, raw := e.request(headers, method, path, tenant, token, body)
	return response, parseEnvelope(e.t, raw)
}

func parseEnvelope(t *testing.T, payload []byte) envelope {
	t.Helper()
	var env envelope
	if len(bytes.TrimSpace(payload)) == 0 {
		return env
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatalf("decode envelope %q: %v", payload, err)
	}
	return env
}

func decode[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data %s: %v", env.Data, err)
	}
	return value
}

// ---------------------------------------------------------------------------
// 数据库辅助
// ---------------------------------------------------------------------------

func nowString() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

func (e *testEnv) insert(table string, data g.Map) int64 {
	e.t.Helper()
	id, err := e.db.Model(table).Unscoped().Ctx(context.Background()).Data(data).InsertAndGetId()
	if err != nil {
		e.t.Fatalf("insert %s: %v", table, err)
	}
	return id
}

func (e *testEnv) count(table, where string, args ...any) int {
	e.t.Helper()
	model := e.db.Model(table).Unscoped().Ctx(context.Background())
	if where != "" {
		model = model.Where(where, args...)
	}
	count, err := model.Count()
	if err != nil {
		e.t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func (e *testEnv) insertUser(tenantID, id int64, nickname string) {
	e.t.Helper()
	now := nowString()
	e.insert("user", g.Map{
		"id":         id,
		"tenant_id":  tenantID,
		"mobile":     fmt.Sprintf("138%08d", id),
		"nickname":   nickname,
		"avatar":     "",
		"gender":     "male",
		"status":     "active",
		"created_at": now,
		"updated_at": now,
	})
}

func (e *testEnv) insertCompany(tenantID int64, name string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("company", g.Map{
		"tenant_id":  tenantID,
		"status":     "active",
		"name":       name,
		"short_name": name,
		"logo":       "",
		"scale":      "100-499 人",
		"created_at": now,
		"updated_at": now,
	})
}

type noticeRow struct {
	ReceiverType string `orm:"receiver_type"`
	ReceiverID   int64  `orm:"receiver_id"`
	BizType      string `orm:"biz_type"`
	Title        string `orm:"title"`
	Content      string `orm:"content"`
	LinkType     string `orm:"link_type"`
	LinkValue    string `orm:"link_value"`
}

func (e *testEnv) insertCompanyUser(tenantID, companyID, id int64, isOwner int) int64 {
	e.t.Helper()
	now := nowString()
	e.insert("company_user", g.Map{
		"id":         id,
		"tenant_id":  tenantID,
		"company_id": companyID,
		"username":   fmt.Sprintf("company-user-%d", id),
		"realname":   "企业主账号",
		"is_owner":   isOwner,
		"status":     "active",
		"created_at": now,
		"updated_at": now,
	})
	return id
}

func (e *testEnv) noticeRows(where string, args ...any) []noticeRow {
	e.t.Helper()
	model := e.db.Model("user_notice").Unscoped().Ctx(context.Background())
	if where != "" {
		model = model.Where(where, args...)
	}
	var rows []noticeRow
	if err := model.Order("id ASC").Scan(&rows); err != nil {
		e.t.Fatalf("read user_notice: %v", err)
	}
	return rows
}

func (e *testEnv) insertJob(tenantID, companyID int64, title, status string) int64 {
	e.t.Helper()
	return e.insertJobWithExpiry(tenantID, companyID, title, status, nil)
}

func (e *testEnv) insertJobWithExpiry(tenantID, companyID int64, title, status string, expiresAt any) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("job", g.Map{
		"tenant_id":        tenantID,
		"status":           status,
		"company_id":       companyID,
		"title":            title,
		"category_id":      int64(0),
		"employment_type":  "full_time",
		"experience_level": "none",
		"education_level":  "none",
		"city_code":        "",
		"expires_at":       expiresAt,
		"created_at":       now,
		"updated_at":       now,
	})
}

func (e *testEnv) insertResume(tenantID, userID int64, data g.Map) int64 {
	e.t.Helper()
	now := nowString()
	defaults := g.Map{
		"tenant_id":       tenantID,
		"user_id":         userID,
		"title":           "后端工程师-张三",
		"name":            "张三",
		"gender":          "male",
		"birth_date":      "1997-01-01",
		"mobile":          "13800000000",
		"email":           "zhangsan@example.com",
		"education_level": "bachelor",
		"work_years":      6,
		"status":          "active",
		"is_public":       1,
		"created_at":      now,
		"updated_at":      now,
	}
	for key, value := range data {
		defaults[key] = value
	}
	return e.insert("resume", defaults)
}

func (e *testEnv) createApplication(tenant, token string, jobID, resumeID int64, key string) (*http.Response, envelope) {
	e.t.Helper()
	return e.doJSONHeaders(http.MethodPost, "/api/v1/applications", tenant, token, map[string]any{
		"job_id":    jobID,
		"resume_id": resumeID,
		"remark":    "可随时到岗",
	}, map[string]string{"Idempotency-Key": key})
}

func (e *testEnv) mustCreate(tenant, token string, jobID, resumeID int64, key string) applications.ApplicationDetail {
	e.t.Helper()
	response, body := e.createApplication(tenant, token, jobID, resumeID, key)
	if response.StatusCode != http.StatusCreated {
		e.t.Fatalf("create application status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	detail := decode[applications.ApplicationDetail](e.t, body)
	if detail.ID <= 0 {
		e.t.Fatalf("create application returned id=%d", detail.ID)
	}
	return detail
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestApplyCreateDuplicate409(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)

	// 缺少 Idempotency-Key 必须 422。
	response, body := env.doJSON(http.MethodPost, "/api/v1/applications", "tenant-a", token, map[string]any{
		"job_id": jobID, "resume_id": resumeID,
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("missing idempotency key status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	if fields := decode[fieldErrors](t, body); len(fields.Errors) == 0 || fields.Errors[0].Field != "Idempotency-Key" {
		t.Fatalf("missing idempotency key fields = %+v, want Idempotency-Key", fields)
	}

	// 长度越界同样 422。
	response, _ = env.createApplication("tenant-a", token, jobID, resumeID, "short-7")
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short idempotency key status = %d, want 422", response.StatusCode)
	}

	key := "idem-key-0001"
	response, body = env.createApplication("tenant-a", token, jobID, resumeID, key)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	created := decode[applications.ApplicationDetail](t, body)
	if location := response.Header.Get("Location"); location != fmt.Sprintf("/api/v1/applications/%d", created.ID) {
		t.Fatalf("Location = %q, want application location", location)
	}
	if created.Status != "submitted" || len(created.Events) != 1 {
		t.Fatalf("created detail = %+v", created)
	}
	if created.Events[0].ToStatus != "submitted" || created.Events[0].OperatorType != "user" {
		t.Fatalf("first event = %+v", created.Events[0])
	}
	if env.count("job_apply", "tenant_id = ? AND job_id = ?", 1, jobID) != 1 {
		t.Fatal("job_apply rows != 1")
	}
	if env.count("job_apply_log", "job_apply_id = ?", created.ID) != 1 {
		t.Fatal("job_apply_log rows != 1")
	}

	// 同 key 重放返回同一 id，且不新增记录。
	response, body = env.createApplication("tenant-a", token, jobID, resumeID, key)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("replay status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	replayed := decode[applications.ApplicationDetail](t, body)
	if replayed.ID != created.ID {
		t.Fatalf("replay id = %d, want %d", replayed.ID, created.ID)
	}
	if env.count("job_apply", "") != 1 || env.count("job_apply_log", "") != 1 {
		t.Fatal("replay wrote extra rows")
	}

	// 换 key 重复投递同一职位 → 409（含换简历）。
	response, body = env.createApplication("tenant-a", token, jobID, resumeID, "idem-key-0002")
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409, body=%+v", response.StatusCode, body)
	}
	if body.Msg != "已投递过该职位" {
		t.Fatalf("duplicate msg = %q", body.Msg)
	}
	otherResume := env.insertResume(1, 1001, g.Map{"title": "第二份简历"})
	response, _ = env.createApplication("tenant-a", token, jobID, otherResume, "idem-key-0003")
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate with other resume status = %d, want 409", response.StatusCode)
	}
}

func TestApplyJobNotPublished(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	resumeID := env.insertResume(1, 1001, nil)

	cases := []struct {
		name string
		job  int64
	}{
		{name: "draft", job: env.insertJob(1, companyID, "草稿职位", "draft")},
		{name: "offline", job: env.insertJob(1, companyID, "下线职位", "offline")},
		{name: "expired", job: env.insertJobWithExpiry(1, companyID, "过期职位", "published", "2020-01-01 00:00:00")},
	}
	for index, item := range cases {
		response, body := env.createApplication("tenant-a", token, item.job, resumeID, fmt.Sprintf("idem-job-%04d", index))
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("%s job status = %d, want 422, body=%+v", item.name, response.StatusCode, body)
		}
		fields := decode[fieldErrors](t, body)
		if len(fields.Errors) == 0 || fields.Errors[0].Field != "job_id" {
			t.Fatalf("%s job fields = %+v, want job_id", item.name, fields)
		}
	}
	if count := env.count("job_apply", ""); count != 0 {
		t.Fatalf("job_apply rows = %d, want 0", count)
	}
}

func TestApplyResumeNotOwned(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	otherResume := env.insertResume(1, 1002, g.Map{"name": "李四"})
	blockedResume := env.insertResume(1, 1001, g.Map{"status": "blocked"})

	response, body := env.createApplication("tenant-a", token, jobID, otherResume, "idem-resume-01")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("other owner's resume status = %d, want 404, body=%+v", response.StatusCode, body)
	}

	response, body = env.createApplication("tenant-a", token, jobID, blockedResume, "idem-resume-02")
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("blocked resume status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	if fields := decode[fieldErrors](t, body); len(fields.Errors) == 0 || fields.Errors[0].Field != "resume_id" {
		t.Fatalf("blocked resume fields = %+v, want resume_id", fields)
	}

	tenantBResume := env.insertResume(2, 2001, nil)
	response, _ = env.createApplication("tenant-a", token, jobID, tenantBResume, "idem-resume-03")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant resume status = %d, want 404", response.StatusCode)
	}
}

func TestApplyWithdrawThenReapply409(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-withdraw-1")

	path := fmt.Sprintf("/api/v1/applications/%d/withdraw", created.ID)
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", token, map[string]any{"reason": "已接受其他 offer"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("withdraw status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	action := decode[applications.ApplicationActionResult](t, body)
	if action.Status != "withdrawn" || action.LastActionAt == "" {
		t.Fatalf("withdraw action = %+v", action)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after withdraw = %d, want 2", count)
	}
	if count := env.count("job_apply_log", "job_apply_id = ? AND to_status = ? AND operator_type = ? AND remark = ?",
		created.ID, "withdrawn", "user", "已接受其他 offer"); count != 1 {
		t.Fatal("withdraw log missing or duplicated")
	}

	// 重复撤回 → 409，不新增日志。
	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", token, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("second withdraw status = %d, want 409", response.StatusCode)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after second withdraw = %d, want 2", count)
	}

	// withdrawn 后再次投递同一职位 → 409。
	response, body = env.createApplication("tenant-a", token, jobID, resumeID, "idem-withdraw-2")
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("reapply after withdraw status = %d, want 409, body=%+v", response.StatusCode, body)
	}
}

func TestCompanyAppListScopedByCompany(t *testing.T) {
	env := newEnv(t)
	tokenA := env.token(1, "1001", consts.ScopeApp)
	tokenB := env.token(1, "1002", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")

	companyA := env.insertCompany(1, "Acme 科技")
	companyB := env.insertCompany(1, "Globex 科技")
	jobA := env.insertJob(1, companyA, "Go 后端工程师", "published")
	jobB := env.insertJob(1, companyB, "Java 后端工程师", "published")
	resumeA := env.insertResume(1, 1001, nil)
	resumeB := env.insertResume(1, 1002, g.Map{"name": "李四", "mobile": "13900000000"})
	applyA := env.mustCreate("tenant-a", tokenA, jobA, resumeA, "idem-company-01")
	applyB := env.mustCreate("tenant-a", tokenB, jobB, resumeB, "idem-company-02")

	companyTokenA := env.token(1, fmt.Sprintf("company:%d", companyA), consts.ScopeCompany)
	companyTokenB := env.token(1, fmt.Sprintf("company:%d", companyB), consts.ScopeCompany)

	response, body := env.doJSON(http.MethodGet, "/company/v1/applications", "tenant-a", companyTokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[applications.ApplicationListResult](t, body)
	if result.Total != 1 || len(result.List) != 1 || result.List[0].ID != applyA.ID {
		t.Fatalf("company A list = %+v, want only own application", result)
	}
	if result.List[0].Company.ID != companyA || result.List[0].Job.ID != jobA {
		t.Fatalf("company A list item = %+v", result.List[0])
	}
	if result.Stats == nil || result.Stats.Submitted != 1 || result.Stats.Viewed != 0 {
		t.Fatalf("company A stats = %+v, want submitted=1", result.Stats)
	}
	if result.List[0].Candidate.Realname == nil || *result.List[0].Candidate.Realname != "张三" {
		t.Fatalf("candidate = %+v, want realname", result.List[0].Candidate)
	}
	if result.List[0].Candidate.MobileMasked == nil || *result.List[0].Candidate.MobileMasked != "138****0000" {
		t.Fatalf("mobile masked = %+v", result.List[0].Candidate.MobileMasked)
	}

	response, body = env.doJSON(http.MethodGet, "/company/v1/applications", "tenant-a", companyTokenB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company B list status = %d, want 200", response.StatusCode)
	}
	result = decode[applications.ApplicationListResult](t, body)
	if result.Total != 1 || result.List[0].ID != applyB.ID {
		t.Fatalf("company B list = %+v, want only own application", result)
	}

	// 跨企业详情一律 404。
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", applyB.ID), "tenant-a", companyTokenA, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross company detail status = %d, want 404", response.StatusCode)
	}

	// 按职位、关键词、未读筛选。
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications?job_id=%d", jobA), "tenant-a", companyTokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("job filter status = %d, want 200", response.StatusCode)
	}
	if result = decode[applications.ApplicationListResult](t, body); result.Total != 1 {
		t.Fatalf("job filter total = %d, want 1", result.Total)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/applications?unread_only=true", "tenant-a", companyTokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unread filter status = %d, want 200", response.StatusCode)
	}
	if result = decode[applications.ApplicationListResult](t, body); result.Total != 1 {
		t.Fatalf("unread filter total = %d, want 1", result.Total)
	}
}

func TestStatusIllegalTransition409(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-status-01")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	path := fmt.Sprintf("/company/v1/applications/%d", created.ID)

	// submitted 不能直接 offered。
	response, body := env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "offered"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("submitted->offered status = %d, want 409, body=%+v", response.StatusCode, body)
	}

	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "viewed"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("submitted->viewed status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if action := decode[applications.ApplicationActionResult](t, body); action.Status != "viewed" {
		t.Fatalf("action = %+v, want viewed", action)
	}

	// 同状态重复推进与回退式迁移都 409。
	for _, target := range []string{"viewed", "interviewing"} {
		response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": target})
		if response.StatusCode != http.StatusConflict {
			t.Fatalf("viewed->%s status = %d, want 409", target, response.StatusCode)
		}
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after illegal transitions = %d, want 2", count)
	}

	response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "communicating"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("viewed->communicating status = %d, want 200", response.StatusCode)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 3 {
		t.Fatalf("log rows after communicating = %d, want 3", count)
	}
}

func TestRejectRequiresRemark(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-reject-01")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	path := fmt.Sprintf("/company/v1/applications/%d", created.ID)

	response, body := env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "rejected"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reject without remark status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	if fields := decode[fieldErrors](t, body); len(fields.Errors) == 0 || fields.Errors[0].Field != "remark" {
		t.Fatalf("reject fields = %+v, want remark", fields)
	}

	if response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "viewed"}); response.StatusCode != http.StatusOK {
		t.Fatalf("view status = %d, want 200", response.StatusCode)
	}
	for _, remark := range []string{"   ", strings.Repeat("淘", 501)} {
		response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "rejected", "remark": remark})
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("reject with invalid remark status = %d, want 422", response.StatusCode)
		}
	}

	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "rejected", "remark": "经验不匹配"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("reject status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if action := decode[applications.ApplicationActionResult](t, body); action.Status != "rejected" {
		t.Fatalf("reject action = %+v", action)
	}
	if count := env.count("job_apply_log", "job_apply_id = ? AND from_status = ? AND to_status = ? AND remark = ?",
		created.ID, "viewed", "rejected", "经验不匹配"); count != 1 {
		t.Fatal("reject log missing")
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 3 {
		t.Fatalf("log rows after reject = %d, want 3", count)
	}

	// 终态不可再改。
	response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "offered", "remark": "改判"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("rejected->offered status = %d, want 409", response.StatusCode)
	}
}

func TestApplyLogWrittenPerTransition(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-log-0001")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	path := fmt.Sprintf("/company/v1/applications/%d", created.ID)

	response, _ := env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company get status = %d, want 200", response.StatusCode)
	}
	for _, target := range []string{"communicating", "interviewing", "offered"} {
		response, body := env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": target})
		if response.StatusCode != http.StatusOK {
			t.Fatalf("transition to %s status = %d, want 200, body=%+v", target, response.StatusCode, body)
		}
	}

	type logRow struct {
		FromStatus   string `orm:"from_status"`
		ToStatus     string `orm:"to_status"`
		OperatorType string `orm:"operator_type"`
		OperatorID   int64  `orm:"operator_id"`
		Remark       string `orm:"remark"`
	}
	var rows []logRow
	if err := env.db.Model("job_apply_log").Unscoped().Ctx(context.Background()).
		Where("job_apply_id", created.ID).Order("created_at ASC, id ASC").Scan(&rows); err != nil {
		t.Fatalf("read logs: %v", err)
	}
	want := []logRow{
		{FromStatus: "", ToStatus: "submitted", OperatorType: "user", OperatorID: 1001, Remark: "提交投递"},
		{FromStatus: "submitted", ToStatus: "viewed", OperatorType: "company", Remark: "已查看"},
		{FromStatus: "viewed", ToStatus: "communicating", OperatorType: "company"},
		{FromStatus: "communicating", ToStatus: "interviewing", OperatorType: "company"},
		{FromStatus: "interviewing", ToStatus: "offered", OperatorType: "company"},
	}
	if len(rows) != len(want) {
		t.Fatalf("log rows = %d, want %d: %+v", len(rows), len(want), rows)
	}
	for i := range want {
		if rows[i].FromStatus != want[i].FromStatus || rows[i].ToStatus != want[i].ToStatus ||
			rows[i].OperatorType != want[i].OperatorType || rows[i].Remark != want[i].Remark {
			t.Fatalf("log[%d] = %+v, want %+v", i, rows[i], want[i])
		}
	}
	if rows[0].OperatorID != 1001 {
		t.Fatalf("create log operator = %d, want 1001", rows[0].OperatorID)
	}

	// 终态后非法迁移不得新增日志。
	response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", companyToken, map[string]any{"status": "rejected", "remark": "改判"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("offered->rejected status = %d, want 409", response.StatusCode)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != len(want) {
		t.Fatalf("log rows after illegal transition = %d, want %d", count, len(want))
	}
}

func TestCrossTenantApplyInvisible(t *testing.T) {
	env := newEnv(t)
	tokenA := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyA := env.insertCompany(1, "Acme 科技")
	otherCompany := env.insertCompany(1, "Globex 科技")
	jobID := env.insertJob(1, companyA, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", tokenA, jobID, resumeID, "idem-cross-0001")

	path := fmt.Sprintf("/api/v1/applications/%d", created.ID)
	tenantBApp := env.token(2, "2001", consts.ScopeApp)
	response, _ := env.doJSON(http.MethodGet, path, "tenant-b", tenantBApp, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant get status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, path+"/withdraw", "tenant-b", tenantBApp, map[string]any{"reason": "越权"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant withdraw status = %d, want 404", response.StatusCode)
	}
	response, body := env.doJSON(http.MethodGet, "/api/v1/applications", "tenant-b", tenantBApp, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant list status = %d, want 200", response.StatusCode)
	}
	if result := decode[applications.ApplicationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant list total = %d, want 0", result.Total)
	}

	// 同租户其他企业不可见。
	otherCompanyToken := env.token(1, fmt.Sprintf("company:%d", otherCompany), consts.ScopeCompany)
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", created.ID), "tenant-a", otherCompanyToken, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross company get status = %d, want 404", response.StatusCode)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/applications", "tenant-a", otherCompanyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross company list status = %d, want 200", response.StatusCode)
	}
	if result := decode[applications.ApplicationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross company list total = %d, want 0", result.Total)
	}

	// 跨租户后台同样 404。
	adminB := env.token(2, "2", consts.ScopeAdmin)
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/admin/v1/applications/%d", created.ID), "tenant-b", adminB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant admin get status = %d, want 404", response.StatusCode)
	}
	adminA := env.token(1, "1", consts.ScopeAdmin)
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/admin/v1/applications/%d", created.ID), "tenant-a", adminA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin get status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if detail := decode[applications.ApplicationDetail](t, body); detail.ID != created.ID || detail.Resume == nil {
		t.Fatalf("admin detail = %+v", detail)
	}
}

func TestCompanyGetChargesResumeViewQuota(t *testing.T) {
	env := newEnv(t)
	appToken := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobA := env.insertJob(1, companyID, "Go 后端工程师", "published")
	jobB := env.insertJob(1, companyID, "Go 高级工程师", "published")
	jobC := env.insertJob(1, companyID, "Go 架构师", "published")
	resumeA := env.insertResume(1, 1001, g.Map{"title": "简历 A"})
	resumeB := env.insertResume(1, 1001, g.Map{"title": "简历 B"})
	applyA := env.mustCreate("tenant-a", appToken, jobA, resumeA, "idem-quota-01")
	applyB := env.mustCreate("tenant-a", appToken, jobB, resumeA, "idem-quota-02")
	applyC := env.mustCreate("tenant-a", appToken, jobC, resumeB, "idem-quota-03")

	now := nowString()
	env.insert("company_package_order", g.Map{
		"tenant_id": 1, "company_id": companyID, "package_id": 1,
		"status": "active", "resume_view_limit": 1, "resume_view_used": 0,
		"created_at": now, "updated_at": now,
	})
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	// 首次查看简历 A：扣 1 次并推进 submitted -> viewed。
	response, body := env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", applyA.ID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first company get status = %d, body=%+v", response.StatusCode, body)
	}
	if detail := decode[applications.ApplicationDetail](t, body); detail.Status != "viewed" {
		t.Fatalf("first detail status = %q, want viewed", detail.Status)
	}
	if count := env.count("company_resume_view", "company_id = ? AND resume_id = ?", companyID, resumeA); count != 1 {
		t.Fatalf("resume view log = %d, want 1", count)
	}

	// 同一简历换职位再查看：不重复扣减。
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", applyB.ID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second company get status = %d, body=%+v", response.StatusCode, body)
	}
	if count := env.count("company_resume_view", "company_id = ?", companyID); count != 1 {
		t.Fatalf("resume view log after second job = %d, want 1", count)
	}

	// 新简历额度耗尽：422 quota_exceeded，不写查看记录，也不推进状态。
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", applyC.ID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("exhausted company get status = %d code=%d, body=%s", response.StatusCode, body.Code, body.Data)
	}
	var failure struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &failure); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(failure.Errors) == 0 || failure.Errors[0].Code != "quota_exceeded" {
		t.Fatalf("errors = %+v, want quota_exceeded", failure.Errors)
	}
	if count := env.count("company_resume_view", "company_id = ? AND resume_id = ?", companyID, resumeB); count != 0 {
		t.Fatalf("exhausted view log = %d, want 0", count)
	}
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/applications/%d", applyC.ID), "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("applicant get status = %d, body=%+v", response.StatusCode, body)
	}
	if detail := decode[applications.ApplicationDetail](t, body); detail.Status != "submitted" {
		t.Fatalf("exhausted application status = %q, want submitted", detail.Status)
	}

	row, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).
		Where("tenant_id", 1).Where("company_id", companyID).One()
	if err != nil {
		t.Fatalf("read package: %v", err)
	}
	if row["resume_view_used"].Int() != 1 {
		t.Fatalf("resume_view_used = %d, want 1", row["resume_view_used"].Int())
	}
}
func TestCompanyGetWithoutPackageAllowsView(t *testing.T) {
	env := newEnv(t)
	appToken := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, g.Map{"title": "简历 A"})
	apply := env.mustCreate("tenant-a", appToken, jobID, resumeID, "idem-no-package-01")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	response, body := env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/applications/%d", apply.ID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company get without package status = %d, body=%+v", response.StatusCode, body)
	}
	if detail := decode[applications.ApplicationDetail](t, body); detail.Status != "viewed" {
		t.Fatalf("detail status = %q, want viewed", detail.Status)
	}
	if count := env.count("company_resume_view", "company_id = ? AND resume_id = ?", companyID, resumeID); count != 1 {
		t.Fatalf("resume view log = %d, want 1", count)
	}
	if count := env.count("company_package_order", "company_id = ?", companyID); count != 0 {
		t.Fatalf("package rows = %d, want 0", count)
	}
}
func TestImplicitViewedIdempotent(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-viewed-01")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	response, body := env.doJSON(http.MethodGet, "/company/v1/applications", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company list status = %d, want 200", response.StatusCode)
	}
	if result := decode[applications.ApplicationListResult](t, body); len(result.List) != 1 || !result.List[0].IsUnread {
		t.Fatalf("company list = %+v, want unread item", result)
	}

	path := fmt.Sprintf("/company/v1/applications/%d", created.ID)
	response, body = env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company get status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	first := decode[applications.ApplicationDetail](t, body)
	if first.Status != "viewed" || first.IsUnread {
		t.Fatalf("first detail status = %q unread=%v, want viewed", first.Status, first.IsUnread)
	}
	if len(first.Events) != 2 || first.Events[1].ToStatus != "viewed" || first.Events[1].OperatorType != "company" {
		t.Fatalf("first events = %+v", first.Events)
	}
	if first.Resume == nil || first.Resume.Name == nil || *first.Resume.Name != "张三" {
		t.Fatalf("resume snapshot = %+v, want full after view", first.Resume)
	}
	if first.Candidate.MobileMasked == nil || *first.Candidate.MobileMasked != "138****0000" {
		t.Fatalf("mobile masked = %+v", first.Candidate.MobileMasked)
	}
	if first.Candidate.Realname == nil || *first.Candidate.Realname != "张三" {
		t.Fatalf("realname = %+v, want visible to company", first.Candidate.Realname)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after first view = %d, want 2", count)
	}

	response, body = env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second company get status = %d, want 200", response.StatusCode)
	}
	second := decode[applications.ApplicationDetail](t, body)
	if len(second.Events) != 2 {
		t.Fatalf("second events = %d, want 2", len(second.Events))
	}
	if second.LastActionAt == nil || first.LastActionAt == nil || *second.LastActionAt != *first.LastActionAt {
		t.Fatalf("last_action_at changed: first=%+v second=%+v", first.LastActionAt, second.LastActionAt)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after second view = %d, want 2", count)
	}

	// 后台详情只读：不改状态、不写日志。
	adminToken := env.token(1, "1", consts.ScopeAdmin)
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/admin/v1/applications/%d", created.ID), "tenant-a", adminToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin get status = %d, want 200", response.StatusCode)
	}
	adminDetail := decode[applications.ApplicationDetail](t, body)
	if adminDetail.Status != "viewed" || adminDetail.CompanyRemark != nil {
		t.Fatalf("admin detail = %+v", adminDetail)
	}
	if count := env.count("job_apply_log", "job_apply_id = ?", created.ID); count != 2 {
		t.Fatalf("log rows after admin get = %d, want 2", count)
	}
	if count := env.count("job_apply", "id = ? AND status = ?", created.ID, "viewed"); count != 1 {
		t.Fatal("admin get changed application status")
	}
}

func TestApplyCreateNotifiesCompany(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	// 企业主账号与非主账号各一个，事件只应发给主账号。
	env.insertCompanyUser(1, companyID, 5001, 1)
	env.insertCompanyUser(1, companyID, 5002, 0)
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)

	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-notice-01")

	rows := env.noticeRows("receiver_type = ?", "company_user")
	if len(rows) != 1 {
		t.Fatalf("company_user notices = %d, want 1: %+v", len(rows), rows)
	}
	row := rows[0]
	if row.ReceiverID != 5001 {
		t.Fatalf("notice receiver_id = %d, want owner 5001", row.ReceiverID)
	}
	if row.BizType != "application" {
		t.Fatalf("notice biz_type = %q, want application", row.BizType)
	}
	if row.Title != "收到新的投递" {
		t.Fatalf("notice title = %q, want 收到新的投递", row.Title)
	}
	if row.LinkType != "application" || row.LinkValue != fmt.Sprintf("%d", created.ID) {
		t.Fatalf("notice link = %s/%s, want application/%d", row.LinkType, row.LinkValue, created.ID)
	}
	if !strings.Contains(row.Content, "Go 后端工程师") {
		t.Fatalf("notice content = %q, want job title", row.Content)
	}
	if userRows := env.noticeRows("receiver_type = ?", "user"); len(userRows) != 0 {
		t.Fatalf("user notices = %d, want 0 on create", len(userRows))
	}
}

func TestApplyStatusNotifiesUser(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-notice-02")

	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	response, body := env.doJSON(http.MethodPatch, fmt.Sprintf("/company/v1/applications/%d", created.ID),
		"tenant-a", companyToken, map[string]any{"status": "viewed"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, want 200, body=%+v", response.StatusCode, body)
	}

	rows := env.noticeRows("receiver_type = ? AND receiver_id = ?", "user", 1001)
	if len(rows) != 1 {
		t.Fatalf("user notices = %d, want 1: %+v", len(rows), rows)
	}
	row := rows[0]
	if row.BizType != "application" {
		t.Fatalf("notice biz_type = %q, want application", row.BizType)
	}
	if row.Title != "投递状态更新" {
		t.Fatalf("notice title = %q, want 投递状态更新", row.Title)
	}
	if !strings.Contains(row.Content, "viewed") {
		t.Fatalf("notice content = %q, want new status viewed", row.Content)
	}
	if row.LinkType != "application" || row.LinkValue != fmt.Sprintf("%d", created.ID) {
		t.Fatalf("notice link = %s/%s, want application/%d", row.LinkType, row.LinkValue, created.ID)
	}
}

func TestNotifyFailureDoesNotRollback(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师", "published")
	resumeID := env.insertResume(1, 1001, nil)
	created := env.mustCreate("tenant-a", token, jobID, resumeID, "idem-notice-03")

	// 通知表不可写：主业务必须仍然成功，且状态已提交。
	if _, err := env.db.Exec(context.Background(), "DROP TABLE user_notice"); err != nil {
		t.Fatalf("drop user_notice: %v", err)
	}
	response, body := env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/applications/%d/withdraw", created.ID),
		"tenant-a", token, map[string]any{"reason": "已接受其他 offer"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("withdraw status = %d, want 200 despite notice failure, body=%+v", response.StatusCode, body)
	}
	if action := decode[applications.ApplicationActionResult](t, body); action.Status != "withdrawn" {
		t.Fatalf("withdraw action = %+v, want withdrawn", action)
	}
	if count := env.count("job_apply", "id = ? AND status = ?", created.ID, "withdrawn"); count != 1 {
		t.Fatal("main transaction was rolled back by notice failure")
	}
}
