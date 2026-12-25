package resume_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"recruit/server/internal/testkit/dbtest"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	apiresumes "recruit/server/api/v1/resumes"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "resume-module-test-secret"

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
	// 共享缓存会跨测试保留限流计数，每个用例启动时清一次，避免互相影响。
	_ = cachex.Clear(context.Background(), cachex.Shared(context.Background()))

	db := dbtest.Open(t)
	seedSchema(t, db)
	testkit.SeedAdminPermission(t, db)
	dbtest.SyncIdentity(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("resume-test-" + trace.New())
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
			nickname TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active'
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
			start_at TEXT,
			end_at TEXT,
			job_post_limit INTEGER NOT NULL DEFAULT 0,
			job_post_used INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			job_refresh_used INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_used INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE sensitive_word (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			keyword TEXT NOT NULL,
			category TEXT NOT NULL DEFAULT 'other',
			level TEXT NOT NULL DEFAULT 'block',
			enabled INTEGER NOT NULL DEFAULT 1,
			remark TEXT NOT NULL DEFAULT '',
			hit_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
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
		`CREATE TABLE file (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			purpose TEXT NOT NULL DEFAULT '',
			storage TEXT NOT NULL DEFAULT 'oss',
			object_key TEXT NOT NULL,
			url TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			mime TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			checksum TEXT NOT NULL DEFAULT '',
			scan_status TEXT NOT NULL DEFAULT 'pending',
			owner_type TEXT NOT NULL DEFAULT 'user',
			owner_id INTEGER NOT NULL DEFAULT 0,
			expires_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
	// 人才库按账号状态过滤，这里补齐被引用的账号：1003 用于验证被封禁账号的简历不可见。
	for _, row := range []g.Map{
		{"id": 1001, "tenant_id": 1, "mobile": "13800000000", "nickname": "张三", "status": "active"},
		{"id": 1002, "tenant_id": 1, "mobile": "13800000001", "nickname": "李四", "status": "active"},
		{"id": 1003, "tenant_id": 1, "mobile": "13800000002", "nickname": "王五", "status": "disabled"},
	} {
		if _, err := db.Model("user").Unscoped().
			Ctx(context.Background()).
			Data(row).
			Insert(); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	dbtest.SyncIdentity(t, db)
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

func (e *testEnv) request(method, path, tenant, token string, body io.Reader, contentType string) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, body)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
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
	return response, payload
}

func (e *testEnv) doJSON(method, path, tenant, token string, payload any) (*http.Response, envelope) {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	response, raw := e.request(method, path, tenant, token, body, "application/json")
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
func assertQuotaExceeded(t *testing.T, response *http.Response, body envelope) {
	t.Helper()
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("status=%d code=%d, want 422/42201 body=%s", response.StatusCode, body.Code, body.Data)
	}
	var data struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &data); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(data.Errors) == 0 || data.Errors[0].Code != "quota_exceeded" {
		t.Fatalf("errors = %+v, want quota_exceeded", data.Errors)
	}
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
		model = model.Where(dbtest.QuoteCondition(e.db, where), args...)
	}
	count, err := model.Count()
	if err != nil {
		e.t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func (e *testEnv) update(table string, data g.Map, where string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Model(table).Unscoped().Ctx(context.Background()).
		Data(data).Where(dbtest.QuoteCondition(e.db, where), args...).Update(); err != nil {
		e.t.Fatalf("update %s: %v", table, err)
	}
}

func (e *testEnv) insertResume(data g.Map) int64 {
	e.t.Helper()
	now := nowString()
	defaults := g.Map{
		"tenant_id":              int64(1),
		"user_id":                int64(1001),
		"title":                  "后端工程师-张三",
		"name":                   "张三",
		"gender":                 "male",
		"birth_date":             "1997-01-01",
		"mobile":                 "13800000000",
		"email":                  "zhangsan@example.com",
		"education_level":        "bachelor",
		"work_years":             6,
		"current_city_code":      "310100",
		"job_status":             "looking",
		"self_intro":             nil,
		"expect_city_code":       "",
		"expect_category_id":     int64(0),
		"expect_salary_min_cent": int64(0),
		"expect_salary_max_cent": int64(0),
		"is_default":             0,
		"status":                 "active",
		"is_public":              1,
		"top_expire_at":          nil,
		"top_updated_at":         nil,
		"created_at":             now,
		"updated_at":             now,
	}
	for key, value := range data {
		defaults[key] = value
	}
	return e.insert("resume", defaults)
}

func (e *testEnv) insertFile(tenantID, ownerID int64, purpose string) int64 {
	e.t.Helper()
	now := nowString()
	key := trace.New()
	return e.insert("file", g.Map{
		"tenant_id":   tenantID,
		"purpose":     purpose,
		"storage":     "local",
		"object_key":  fmt.Sprintf("%d/%s.pdf", tenantID, key),
		"url":         "/files/v1/content/" + key,
		"name":        "张三-后端.pdf",
		"mime":        "application/pdf",
		"size_bytes":  int64(1024),
		"checksum":    key,
		"scan_status": "pending",
		"owner_type":  "user",
		"owner_id":    ownerID,
		"created_at":  now,
		"updated_at":  now,
	})
}

func (e *testEnv) createResume(tenant, token string, payload map[string]any) apiresumes.Resume {
	e.t.Helper()
	response, body := e.doJSON(http.MethodPost, "/api/v1/resumes", tenant, token, payload)
	if response.StatusCode != http.StatusCreated {
		e.t.Fatalf("create resume status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	object := decode[apiresumes.Resume](e.t, body)
	if object.ID <= 0 {
		e.t.Fatalf("create resume returned id=%d", object.ID)
	}
	return object
}

func resumePayload(title string) map[string]any {
	return map[string]any{
		"title":             title,
		"name":              "张三",
		"gender":            "male",
		"birth_year":        1997,
		"mobile":            "13800000000",
		"email":             "zhangsan@example.com",
		"current_city_code": "310100",
		"work_years":        6,
		"education_level":   "bachelor",
		"job_status":        "looking",
		"self_intro":        "6 年 Go 服务端经验。",
		"is_public":         true,
	}
}

func study(school string) map[string]any {
	return map[string]any{
		"school":       school,
		"major":        "软件工程",
		"degree":       "bachelor",
		"start_on":     "2015-09-01",
		"end_on":       "2019-06-30",
		"is_full_time": true,
	}
}

func job(company, position string) map[string]any {
	return map[string]any{
		"company_name": company,
		"position":     position,
		"start_on":     "2021-07-01",
		"end_on":       nil,
		"is_current":   true,
		"description":  "负责招聘核心服务。",
	}
}

func project(name string) map[string]any {
	return map[string]any{
		"name":        name,
		"role":        "后端负责人",
		"description": "单库多租户改造。",
	}
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestResumeCRUDTenantScoped(t *testing.T) {
	env := newEnv(t)
	tokenA := env.token(1, "1001", consts.ScopeApp)

	created := env.createResume("tenant-a", tokenA, resumePayload("后端工程师-张三"))
	if !created.IsDefault {
		t.Fatal("first resume should be default")
	}
	if created.Mobile == nil || *created.Mobile != "13800000000" {
		t.Fatalf("mobile = %+v, want plaintext", created.Mobile)
	}
	if created.BirthYear == nil || *created.BirthYear != 1997 {
		t.Fatalf("birth_year = %+v, want 1997", created.BirthYear)
	}
	if created.Age == nil || *created.Age != time.Now().Year()-1997 {
		t.Fatalf("age = %+v, want %d", created.Age, time.Now().Year()-1997)
	}
	if created.CurrentCity != nil {
		t.Fatalf("current_city = %+v, want null before city dictionary", created.CurrentCity)
	}
	if created.Expect != nil {
		t.Fatalf("expect = %+v, want null when no expectation", created.Expect)
	}

	path := fmt.Sprintf("/api/v1/resumes/%d", created.ID)
	response, _ := env.doJSON(http.MethodGet, path, "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("owner get status = %d, want 200", response.StatusCode)
	}

	otherUser := env.token(1, "1002", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodGet, path, "tenant-a", otherUser, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("other user get status = %d, want 404", response.StatusCode)
	}

	tenantB := env.token(2, "2001", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodGet, path, "tenant-b", tenantB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant get status = %d, want 404", response.StatusCode)
	}

	response, listBody := env.doJSON(http.MethodGet, "/api/v1/resumes?keyword="+url.QueryEscape("后端"), "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200", response.StatusCode)
	}
	list := decode[apiresumes.ResumeListResult](t, listBody)
	if list.Total != 1 || len(list.List) != 1 || list.List[0].ID != created.ID {
		t.Fatalf("list = %+v, want one own resume", list)
	}

	update := resumePayload("高级后端工程师-张三")
	update["educations"] = []map[string]any{study("同济大学")}
	response, updateBody := env.doJSON(http.MethodPut, path, "tenant-a", tokenA, update)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, want 200, body=%+v", response.StatusCode, updateBody)
	}
	updated := decode[apiresumes.Resume](t, updateBody)
	if updated.Title != "高级后端工程师-张三" || len(updated.Educations) != 1 {
		t.Fatalf("updated = %+v", updated)
	}

	response, _ = env.doJSON(http.MethodDelete, path, "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodGet, path, "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want 404", response.StatusCode)
	}
}

func TestResumeDefaultUniqueUnderConcurrency(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)

	first := env.createResume("tenant-a", token, resumePayload("第一份"))
	second := env.createResume("tenant-a", token, resumePayload("第二份"))
	third := env.createResume("tenant-a", token, resumePayload("第三份"))
	if !first.IsDefault || second.IsDefault || third.IsDefault {
		t.Fatalf("default flags = %v/%v/%v, want first only", first.IsDefault, second.IsDefault, third.IsDefault)
	}

	var wait sync.WaitGroup
	failures := make(chan string, 2)
	for _, id := range []int64{second.ID, third.ID} {
		wait.Add(1)
		go func(resumeID int64) {
			defer wait.Done()
			client := &http.Client{Timeout: 15 * time.Second}
			var lastErr string
			for attempt := 0; attempt < 10; attempt++ {
				request, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/v1/resumes/%d/default", env.base, resumeID), nil)
				if err != nil {
					lastErr = err.Error()
					break
				}
				request.Header.Set("X-Tenant", "tenant-a")
				request.Header.Set("Authorization", "Bearer "+token)
				response, err := client.Do(request)
				if err != nil {
					lastErr = err.Error()
					time.Sleep(50 * time.Millisecond)
					continue
				}
				_ = response.Body.Close()
				if response.StatusCode == http.StatusOK {
					return
				}
				lastErr = fmt.Sprintf("set default %d status = %d", resumeID, response.StatusCode)
				time.Sleep(50 * time.Millisecond)
			}
			failures <- lastErr
		}(id)
	}
	wait.Wait()
	close(failures)
	for message := range failures {
		t.Fatalf("concurrent set default failed: %s", message)
	}

	if count := env.count("resume", "tenant_id = ? AND user_id = ? AND is_default = 1", 1, 1001); count != 1 {
		t.Fatalf("default resume count = %d, want 1", count)
	}
	response, body := env.doJSON(http.MethodGet, "/api/v1/resumes", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200", response.StatusCode)
	}
	list := decode[apiresumes.ResumeListResult](t, body)
	defaults := 0
	for _, item := range list.List {
		if item.IsDefault {
			defaults++
		}
	}
	if defaults != 1 {
		t.Fatalf("default items in list = %d, want 1", defaults)
	}
}

func TestResumeVisibilityToggle(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	created := env.createResume("tenant-a", token, resumePayload("可见性测试"))

	response, body := env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list status = %d, want 200", response.StatusCode)
	}
	if result := decode[apiresumes.TalentListResult](t, body); result.Total != 1 {
		t.Fatalf("talent total = %d, want 1", result.Total)
	}

	path := fmt.Sprintf("/api/v1/resumes/%d/visibility", created.ID)
	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", token, map[string]any{"is_public": false})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("visibility off status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if updated := decode[apiresumes.Resume](t, body); updated.IsPublic {
		t.Fatal("is_public = true, want false")
	}
	if count := env.count("resume", "id = ? AND is_public = 0", created.ID); count != 1 {
		t.Fatalf("is_public column not updated, count=%d", count)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list status = %d, want 200", response.StatusCode)
	}
	if result := decode[apiresumes.TalentListResult](t, body); result.Total != 0 {
		t.Fatalf("talent total = %d, want 0 after hiding", result.Total)
	}

	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", token, map[string]any{"is_public": true})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("visibility on status = %d, want 200", response.StatusCode)
	}
	if updated := decode[apiresumes.Resume](t, body); !updated.IsPublic {
		t.Fatal("is_public = false, want true")
	}
}

func TestTalentListOnlyPublicActive(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	publicID := env.insertResume(g.Map{"name": "张三", "title": "公开简历", "is_public": 1, "status": "active"})
	env.insertResume(g.Map{"name": "李四", "title": "私有简历", "is_public": 0, "status": "active", "user_id": 1002})
	env.insertResume(g.Map{"name": "王五", "title": "封禁简历", "is_public": 1, "status": "blocked", "user_id": 1003})

	response, body := env.doJSON(http.MethodGet, "/company/v1/talents?page=1&page_size=10", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[apiresumes.TalentListResult](t, body)
	if result.Total != 1 || len(result.List) != 1 {
		t.Fatalf("talent result = %+v, want only public active", result)
	}
	if result.List[0].ID != publicID || result.List[0].NameMasked != "张*" {
		t.Fatalf("talent item = %+v, want id %d masked 张*", result.List[0], publicID)
	}
	if result.Page != 1 || result.PageSize != 10 {
		t.Fatalf("pagination = %d/%d, want 1/10", result.Page, result.PageSize)
	}

	cases := []struct {
		query string
		total int
	}{
		{query: "?gender=female", total: 0},
		{query: "?education_level=bachelor", total: 1},
		{query: "?work_years_min=7", total: 0},
		{query: "?job_status=looking", total: 1},
		{query: "?city_code=310100", total: 1},
	}
	for _, item := range cases {
		response, body = env.doJSON(http.MethodGet, "/company/v1/talents"+item.query, "tenant-a", companyToken, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("talent filter %s status = %d, want 200", item.query, response.StatusCode)
		}
		if got := decode[apiresumes.TalentListResult](t, body); got.Total != item.total {
			t.Fatalf("talent filter %s total = %d, want %d", item.query, got.Total, item.total)
		}
	}
}

func TestTalentListHidesBannedAccountResumes(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	env.insertResume(g.Map{"name": "张三", "title": "公开简历", "is_public": 1, "status": "active", "user_id": 1001})
	bannedID := env.insertResume(g.Map{"name": "王五", "title": "封禁账号的公开简历", "is_public": 1, "status": "active", "user_id": 1003})

	response, body := env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if result := decode[apiresumes.TalentListResult](t, body); result.Total != 1 {
		t.Fatalf("talent total = %d, want 1 (banned account hidden)", result.Total)
	}

	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/talents/%d", bannedID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("banned account talent detail status = %d, want 404", response.StatusCode)
	}

	if _, err := env.db.Model("user").Unscoped().Ctx(context.Background()).
		Data(g.Map{"status": "active"}).
		Where("id", 1003).
		Update(); err != nil {
		t.Fatalf("enable user: %v", err)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list after enable status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if result := decode[apiresumes.TalentListResult](t, body); result.Total != 2 {
		t.Fatalf("talent total after enable = %d, want 2", result.Total)
	}
}

func TestTalentDetailWritesViewLog(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	id := env.insertResume(g.Map{"name": "张三", "title": "公开简历", "is_public": 1, "status": "active"})

	path := fmt.Sprintf("/company/v1/talents/%d", id)
	response, body := env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent detail status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	talent := decode[apiresumes.Talent](t, body)
	if talent.Name != "张三" {
		t.Fatalf("name = %q, want plaintext 张三", talent.Name)
	}
	if talent.Mobile == nil || *talent.Mobile != "13800000000" {
		t.Fatalf("mobile = %+v, want plaintext", talent.Mobile)
	}
	if talent.Quota.Charged || talent.Quota.Remain != nil {
		t.Fatalf("quota = %+v, want charged=false remain=null", talent.Quota)
	}
	if count := env.count("company_resume_view", "tenant_id = ? AND company_id = ? AND resume_id = ?", 1, 20, id); count != 1 {
		t.Fatalf("view log count = %d, want 1", count)
	}

	response, _ = env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second talent detail status = %d, want 200", response.StatusCode)
	}
	if count := env.count("company_resume_view", "resume_id = ?", id); count != 1 {
		t.Fatalf("view log count after second open = %d, want 1", count)
	}

	privateID := env.insertResume(g.Map{"name": "李四", "is_public": 0, "user_id": 1002})
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/talents/%d", privateID), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("private talent status = %d, want 404", response.StatusCode)
	}
}

func TestTalentDetailChargesResumeViewQuotaOnce(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	if _, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":         1,
		"company_id":        20,
		"package_id":        1,
		"status":            "active",
		"resume_view_limit": 1,
		"resume_view_used":  0,
	}).Insert(); err != nil {
		t.Fatalf("seed package: %v", err)
	}
	first := env.insertResume(g.Map{"name": "张三", "title": "公开简历", "is_public": 1, "status": "active"})
	second := env.insertResume(g.Map{"name": "李四", "title": "公开简历", "is_public": 1, "status": "active"})

	path := fmt.Sprintf("/company/v1/talents/%d", first)
	response, body := env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first talent detail status = %d, body=%+v", response.StatusCode, body)
	}
	talent := decode[apiresumes.Talent](t, body)
	if !talent.Quota.Charged || talent.Quota.Remain == nil || *talent.Quota.Remain != 0 {
		t.Fatalf("first quota = %+v, want charged with remain 0", talent.Quota)
	}

	response, body = env.doJSON(http.MethodGet, path, "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("repeat talent detail status = %d, body=%+v", response.StatusCode, body)
	}
	talent = decode[apiresumes.Talent](t, body)
	if talent.Quota.Charged {
		t.Fatalf("repeat quota = %+v, want not charged", talent.Quota)
	}

	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/talents/%d", second), "tenant-a", companyToken, nil)
	assertQuotaExceeded(t, response, body)

	row, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 20).One()
	if err != nil {
		t.Fatalf("read package: %v", err)
	}
	if row["resume_view_used"].Int() != 1 {
		t.Fatalf("resume_view_used = %d, want 1", row["resume_view_used"].Int())
	}
	if count := env.count("company_resume_view", "tenant_id = ? AND company_id = ?", 1, 20); count != 1 {
		t.Fatalf("view log count = %d, want 1", count)
	}
}

func TestTalentListSupportsMultiFieldSort(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	ids := make([]int64, 0, 3)
	for i, years := range []int{9, 1, 5} {
		education := []string{"doctor", "none", "bachelor"}[i]
		ids = append(ids, env.insertResume(g.Map{
			"name":            fmt.Sprintf("候选人%d", i),
			"title":           "公开简历",
			"is_public":       1,
			"status":          "active",
			"work_years":      years,
			"updated_at":      fmt.Sprintf("2026-12-0%d 00:00:00", i+1),
			"education_level": education,
		}))
	}

	cases := []struct {
		sort string
		want []int64
	}{
		{"work_years", []int64{ids[1], ids[2], ids[0]}},
		{"-work_years", []int64{ids[0], ids[2], ids[1]}},
	}
	for _, item := range cases {
		response, body := env.doJSON(http.MethodGet, "/company/v1/talents?sort="+url.QueryEscape(item.sort), "tenant-a", companyToken, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("sort %q status = %d, body=%+v", item.sort, response.StatusCode, body)
		}
		result := decode[apiresumes.TalentListResult](t, body)
		if len(result.List) != len(item.want) {
			t.Fatalf("sort %q len = %d, want %d", item.sort, len(result.List), len(item.want))
		}
		for i, want := range item.want {
			if result.List[i].ID != want {
				t.Fatalf("sort %q order = %+v, want %+v", item.sort, result.List, item.want)
			}
		}
	}

	// 同 work_years 时按第二字段 -id 决定顺序。
	tie := env.insertResume(g.Map{
		"name":            "候选人3",
		"title":           "公开简历",
		"is_public":       1,
		"status":          "active",
		"work_years":      5,
		"updated_at":      "2026-12-04 00:00:00",
		"education_level": "master",
	})
	response, body := env.doJSON(http.MethodGet, "/company/v1/talents?sort="+url.QueryEscape("work_years,-id"), "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("multi sort status = %d, body=%+v", response.StatusCode, body)
	}
	multi := decode[apiresumes.TalentListResult](t, body)
	wantMulti := []int64{ids[1], tie, ids[2], ids[0]}
	if len(multi.List) != len(wantMulti) {
		t.Fatalf("multi sort len = %d, want %d", len(multi.List), len(wantMulti))
	}
	for i, want := range wantMulti {
		if multi.List[i].ID != want {
			t.Fatalf("multi sort order = %+v, want %+v", multi.List, wantMulti)
		}
	}

	// 学历按高低排序，而不是按字典序。
	response, body = env.doJSON(http.MethodGet, "/company/v1/talents?sort=-education_level", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("education sort status = %d, body=%+v", response.StatusCode, body)
	}
	edu := decode[apiresumes.TalentListResult](t, body)
	wantEdu := []int64{ids[0], tie, ids[2], ids[1]}
	if len(edu.List) != len(wantEdu) {
		t.Fatalf("education sort len = %d, want %d", len(edu.List), len(wantEdu))
	}
	for i, want := range wantEdu {
		if edu.List[i].ID != want {
			t.Fatalf("education sort order = %+v, want %+v", edu.List, wantEdu)
		}
	}

	// 非白名单字段忽略，回退默认排序且不影响请求。
	response, body = env.doJSON(http.MethodGet, "/company/v1/talents?sort=password", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("invalid sort status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if result := decode[apiresumes.TalentListResult](t, body); len(result.List) != 4 {
		t.Fatalf("invalid sort list len = %d, want 4", len(result.List))
	}
}

func TestTalentListRateLimit(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	env.insertResume(g.Map{"name": "张三", "title": "公开简历", "is_public": 1, "status": "active"})

	const listLimit = 30
	var response *http.Response
	var body envelope
	for i := 0; i < 2*listLimit+5; i++ {
		response, body = env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
		if response.StatusCode == http.StatusTooManyRequests {
			break
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("request %d status = %d, body=%+v", i+1, response.StatusCode, body)
		}
	}
	if response.StatusCode != http.StatusTooManyRequests || body.Code != consts.CodeTooMany {
		t.Fatalf("rate limit status=%d code=%d, want 429/42901 body=%s", response.StatusCode, body.Code, body.Data)
	}
	if response.Header.Get("Retry-After") == "" {
		t.Fatal("429 must carry Retry-After")
	}
	var data struct {
		RetryAfter int `json:"retry_after"`
	}
	if err := json.Unmarshal(body.Data, &data); err != nil {
		t.Fatalf("decode retry_after: %v", err)
	}
	if data.RetryAfter <= 0 || data.RetryAfter > 60 {
		t.Fatalf("retry_after = %d, want 1..60", data.RetryAfter)
	}
}

func TestResumeUpsertRejectsBlockedSensitiveWord(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	now := nowString()
	env.insert("sensitive_word", g.Map{
		"tenant_id": 1, "keyword": "代考", "category": "illegal",
		"level": "block", "enabled": 1, "created_at": now, "updated_at": now,
	})

	payload := resumePayload("敏感词简历")
	payload["self_intro"] = "本人提供代考服务，价格面议。"
	response, body := env.doJSON(http.MethodPost, "/api/v1/resumes", "tenant-a", token, payload)
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("blocked create status=%d code=%d, want 422/42201 body=%s", response.StatusCode, body.Code, body.Data)
	}
	var data struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &data); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(data.Errors) == 0 || data.Errors[0].Code != "sensitive_word" {
		t.Fatalf("errors = %+v, want sensitive_word", data.Errors)
	}
	if count := env.count("resume", "tenant_id = ? AND user_id = ?", 1, 1001); count != 0 {
		t.Fatalf("blocked resume persisted: count=%d", count)
	}

	// 未命中的 review 级词不拦截；清理后的内容正常落库。
	env.insert("sensitive_word", g.Map{
		"tenant_id": 1, "keyword": "加班", "category": "other",
		"level": "review", "enabled": 1, "created_at": now, "updated_at": now,
	})
	clean := resumePayload("正常简历")
	clean["self_intro"] = "6 年 Go 服务端经验，能接受加班。"
	response, body = env.doJSON(http.MethodPost, "/api/v1/resumes", "tenant-a", token, clean)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("clean create status=%d body=%+v", response.StatusCode, body)
	}
	created := decode[apiresumes.Resume](t, body)

	blocked := clean
	blocked["title"] = "代考简历"
	response, body = env.doJSON(http.MethodPut, fmt.Sprintf("/api/v1/resumes/%d", created.ID), "tenant-a", token, blocked)
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("blocked update status=%d code=%d, want 422/42201 body=%s", response.StatusCode, body.Code, body.Data)
	}
	var after apiresumes.Resume
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/resumes/%d", created.ID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("reload status=%d body=%+v", response.StatusCode, body)
	}
	after = decode[apiresumes.Resume](t, body)
	if after.Title == "代考简历" {
		t.Fatalf("blocked update persisted: title=%q", after.Title)
	}
}
func TestResumeDeleteBlockedByActiveApplication(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	created := env.createResume("tenant-a", token, resumePayload("删除保护"))
	now := nowString()
	env.insert("job_apply", g.Map{
		"tenant_id":  1,
		"job_id":     101,
		"company_id": 20,
		"user_id":    1001,
		"resume_id":  created.ID,
		"status":     "submitted",
		"created_at": now,
		"updated_at": now,
	})
	env.insert("resume_education", g.Map{
		"tenant_id":  1,
		"resume_id":  created.ID,
		"school":     "同济大学",
		"degree":     "bachelor",
		"created_at": now,
		"updated_at": now,
	})
	fileID := env.insertFile(1, 1001, "resume_attachment")
	env.insert("resume_attachment", g.Map{
		"tenant_id":  1,
		"resume_id":  created.ID,
		"url":        "/files/v1/content/keep",
		"name":       "张三-后端.pdf",
		"size":       1024,
		"status":     "enabled",
		"file_id":    fileID,
		"created_at": now,
		"updated_at": now,
	})

	path := fmt.Sprintf("/api/v1/resumes/%d", created.ID)
	response, body := env.doJSON(http.MethodDelete, path, "tenant-a", token, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("delete with active application status = %d, want 409, body=%+v", response.StatusCode, body)
	}

	env.update("job_apply", g.Map{"status": "rejected", "updated_at": nowString()}, "resume_id = ?", created.ID)
	response, _ = env.doJSON(http.MethodDelete, path, "tenant-a", token, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete after terminal application status = %d, want 204", response.StatusCode)
	}
	if count := env.count("resume", "id = ?", created.ID); count != 0 {
		t.Fatalf("resume count = %d, want 0", count)
	}
	if count := env.count("resume_education", "resume_id = ?", created.ID); count != 0 {
		t.Fatalf("education count = %d, want 0", count)
	}
	if count := env.count("resume_attachment", "resume_id = ?", created.ID); count != 0 {
		t.Fatalf("attachment count = %d, want 0", count)
	}
	if count := env.count("file", "id = ?", fileID); count != 1 {
		t.Fatalf("file count = %d, want 1 (file object must survive)", count)
	}
}

func TestAdminBlockResume(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	adminToken := env.token(1, "1", consts.ScopeAdmin)
	companyToken := env.token(1, "company:20", consts.ScopeCompany)
	created := env.createResume("tenant-a", token, resumePayload("后台封禁"))

	path := fmt.Sprintf("/admin/v1/resumes/%d", created.ID)
	response, body := env.doJSON(http.MethodPatch, path, "tenant-a", adminToken, map[string]any{
		"status": "blocked",
		"reason": "违规内容",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin block status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	blocked := decode[apiresumes.Resume](t, body)
	if blocked.Status != "blocked" {
		t.Fatalf("status = %q, want blocked", blocked.Status)
	}

	response, body = env.doJSON(http.MethodGet, "/company/v1/talents", "tenant-a", companyToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("talent list status = %d, want 200", response.StatusCode)
	}
	if result := decode[apiresumes.TalentListResult](t, body); result.Total != 0 {
		t.Fatalf("talent total = %d, want 0 after block", result.Total)
	}

	response, body = env.doJSON(http.MethodGet, "/admin/v1/resumes?status=blocked", "tenant-a", adminToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin list status = %d, want 200", response.StatusCode)
	}
	if result := decode[apiresumes.ResumeListResult](t, body); result.Total != 1 || result.List[0].Status != "blocked" {
		t.Fatalf("admin list = %+v, want one blocked resume", result)
	}

	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", adminToken, map[string]any{"status": "active"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("admin patch without reason status = %d, want 422", response.StatusCode)
	}

	response, body = env.doJSON(http.MethodPatch, path, "tenant-a", adminToken, map[string]any{
		"status": "active",
		"reason": "误封纠正",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin unblock status = %d, want 200", response.StatusCode)
	}
	if unblocked := decode[apiresumes.Resume](t, body); unblocked.Status != "active" {
		t.Fatalf("status = %q, want active", unblocked.Status)
	}

	response, _ = env.doJSON(http.MethodPatch, path, "tenant-a", token, map[string]any{"status": "blocked"})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("app token admin patch status = %d, want 403", response.StatusCode)
	}
}

func TestAttachmentRequiresOwnFile(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	created := env.createResume("tenant-a", token, resumePayload("附件权限"))
	ownFile := env.insertFile(1, 1001, "resume_attachment")
	otherFile := env.insertFile(1, 1002, "resume_attachment")
	wrongPurpose := env.insertFile(1, 1001, "avatar")

	path := fmt.Sprintf("/api/v1/resumes/%d/attachments", created.ID)
	response, _ := env.doJSON(http.MethodPost, path, "tenant-a", token, map[string]any{"file_id": otherFile, "name": "他人文件.pdf"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("other owner's file status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", token, map[string]any{"file_id": wrongPurpose, "name": "头像.png"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("wrong purpose status = %d, want 404", response.StatusCode)
	}

	response, body := env.doJSON(http.MethodPost, path, "tenant-a", token, map[string]any{"file_id": ownFile, "name": "张三-后端.pdf"})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("attachment create status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	if location := response.Header.Get("Location"); location == "" || !bytes.Contains([]byte(location), []byte("/attachments/")) {
		t.Fatalf("Location = %q, want attachment location", location)
	}
	added := decode[apiresumes.Resume](t, body)
	if len(added.Attachments) != 1 {
		t.Fatalf("attachments = %d, want 1", len(added.Attachments))
	}
	attachment := added.Attachments[0]
	if attachment.FileID != ownFile || attachment.Name != "张三-后端.pdf" || attachment.Size != 1024 || attachment.URL == "" {
		t.Fatalf("attachment = %+v", attachment)
	}

	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", token, map[string]any{"file_id": ownFile, "name": "重复.pdf"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate file status = %d, want 409", response.StatusCode)
	}

	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/resumes/%d", created.ID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("resume detail status = %d, want 200", response.StatusCode)
	}
	if detail := decode[apiresumes.Resume](t, body); len(detail.Attachments) != 1 {
		t.Fatalf("attachments = %d, want 1", len(detail.Attachments))
	}

	response, _ = env.doJSON(http.MethodDelete, fmt.Sprintf("%s/%d", path, attachment.ID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete attachment status = %d, want 204", response.StatusCode)
	}
	if count := env.count("resume_attachment", "resume_id = ?", created.ID); count != 0 {
		t.Fatalf("attachment count = %d, want 0", count)
	}
	if count := env.count("file", "id = ?", ownFile); count != 1 {
		t.Fatalf("file count = %d, want 1", count)
	}
}

func TestAttachmentCrossTenant404(t *testing.T) {
	env := newEnv(t)
	tokenA := env.token(1, "1001", consts.ScopeApp)
	created := env.createResume("tenant-a", tokenA, resumePayload("附件隔离"))

	fileB := env.insertFile(2, 2001, "resume_attachment")
	path := fmt.Sprintf("/api/v1/resumes/%d/attachments", created.ID)
	response, _ := env.doJSON(http.MethodPost, path, "tenant-a", tokenA, map[string]any{"file_id": fileB, "name": "跨租户.pdf"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant file status = %d, want 404", response.StatusCode)
	}

	ownFile := env.insertFile(1, 1001, "resume_attachment")
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", tokenA, map[string]any{"file_id": ownFile, "name": "本人.pdf"})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("attachment create status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	added := decode[apiresumes.Resume](t, body)
	if len(added.Attachments) != 1 {
		t.Fatalf("attachments = %d, want 1", len(added.Attachments))
	}
	deletePath := fmt.Sprintf("%s/%d", path, added.Attachments[0].ID)

	tokenB := env.token(2, "2001", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodDelete, deletePath, "tenant-b", tokenB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant delete status = %d, want 404", response.StatusCode)
	}
	otherUser := env.token(1, "1002", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodDelete, deletePath, "tenant-a", otherUser, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross user delete status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodDelete, deletePath, "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("owner delete status = %d, want 204", response.StatusCode)
	}
}

func TestResumeSubTablesReplaced(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)

	payload := resumePayload("子表替换")
	payload["educations"] = []map[string]any{study("同济大学"), study("复旦大学")}
	payload["works"] = []map[string]any{job("某科技", "高级后端工程师")}
	payload["projects"] = []map[string]any{project("多租户招聘 SaaS")}
	created := env.createResume("tenant-a", token, payload)
	if len(created.Educations) != 2 || len(created.Works) != 1 || len(created.Projects) != 1 {
		t.Fatalf("created children = %d/%d/%d, want 2/1/1",
			len(created.Educations), len(created.Works), len(created.Projects))
	}
	oldEducationID := created.Educations[0].ID

	replacement := resumePayload("替换后")
	replacement["educations"] = []map[string]any{
		map[string]any{
			"id":       oldEducationID,
			"school":   "复旦大学",
			"major":    "软件工程",
			"degree":   "master",
			"start_on": "2019-09-01",
			"end_on":   "2022-06-30",
		},
	}
	replacement["works"] = []map[string]any{
		job("A 公司", "后端工程师"),
		job("B 公司", "高级后端工程师"),
	}
	replacement["projects"] = []map[string]any{}

	path := fmt.Sprintf("/api/v1/resumes/%d", created.ID)
	response, body := env.doJSON(http.MethodPut, path, "tenant-a", token, replacement)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("replace status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	updated := decode[apiresumes.Resume](t, body)
	if updated.Title != "替换后" {
		t.Fatalf("title = %q, want 替换后", updated.Title)
	}
	if len(updated.Educations) != 1 || updated.Educations[0].School != "复旦大学" {
		t.Fatalf("educations = %+v, want one 复旦大学", updated.Educations)
	}
	if updated.Educations[0].ID == oldEducationID {
		t.Fatal("education id was reused, want delete + reinsert")
	}
	if len(updated.Works) != 2 || updated.Works[0].CompanyName != "A 公司" || updated.Works[1].CompanyName != "B 公司" {
		t.Fatalf("works = %+v, want ordered A/B", updated.Works)
	}
	if updated.Works[0].ID >= updated.Works[1].ID {
		t.Fatalf("work ids = %d/%d, want ascending", updated.Works[0].ID, updated.Works[1].ID)
	}
	if len(updated.Projects) != 0 {
		t.Fatalf("projects = %d, want 0", len(updated.Projects))
	}

	if count := env.count("resume_education", "resume_id = ?", created.ID); count != 1 {
		t.Fatalf("education rows = %d, want 1", count)
	}
	if count := env.count("resume_work", "resume_id = ?", created.ID); count != 2 {
		t.Fatalf("work rows = %d, want 2", count)
	}
	if count := env.count("resume_project", "resume_id = ?", created.ID); count != 0 {
		t.Fatalf("project rows = %d, want 0", count)
	}
}
