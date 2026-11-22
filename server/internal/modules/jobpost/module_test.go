package jobpost_test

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

	"recruit/server/api/v1/jobposts"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	"recruit/server/internal/repository/jobpost"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "jobpost-test-secret"

// ---------------------------------------------------------------------------
// 测试环境
// ---------------------------------------------------------------------------

type testEnv struct {
	t      *testing.T
	base   string
	db     gdb.DB
	server *ghttp.Server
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
	if id == 1 {
		return tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)

	path := filepath.Join(t.TempDir(), "jobpost.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedSchema(t, db)
	seedFixtures(t, db)
	testkit.SeedAdminPermission(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("jobpost-test-" + trace.New())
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
		t:      t,
		base:   fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()),
		db:     db,
		server: s,
	}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			company_id INTEGER NOT NULL DEFAULT 0,
			publisher_company_user_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL,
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
			updated_at TEXT NOT NULL,
			deleted_at TEXT
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			name TEXT NOT NULL,
			short_name TEXT NOT NULL DEFAULT '',
			logo TEXT NOT NULL DEFAULT '',
			industry_id INTEGER NOT NULL DEFAULT 0,
			scale TEXT NOT NULL DEFAULT '',
			province_code TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active'
		)`,
		`CREATE TABLE company_auth (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_review'
		)`,
		`CREATE TABLE job_category (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL
		)`,
		`CREATE TABLE industry (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL
		)`,
		`CREATE TABLE region (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL,
			name TEXT NOT NULL,
			level INTEGER NOT NULL DEFAULT 1,
			parent_code TEXT NOT NULL DEFAULT '',
			province_code TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled'
		)`,
		`CREATE TABLE job_audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			operator_admin_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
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
		`CREATE TABLE favorite (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			favorite_type TEXT NOT NULL DEFAULT 'job',
			target_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE job_apply (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'submitted',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
	}
	ctx := context.Background()
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create table: %v\n%s", err, statement)
		}
	}
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	rows := []struct {
		table string
		data  g.Map
	}{
		{"company", g.Map{"id": 10, "tenant_id": 1, "status": "active", "name": "Acme 科技", "short_name": "Acme", "industry_id": 5, "scale": "100-499 人", "province_code": "310000", "city_code": "310100", "district_code": "310115"}},
		{"company", g.Map{"id": 20, "tenant_id": 2, "status": "active", "name": "Beta 科技", "short_name": "Beta", "city_code": "310100"}},
		{"company", g.Map{"id": 30, "tenant_id": 1, "status": "disabled", "name": "停用企业", "short_name": "停用", "city_code": "310100"}},
		{"company_user", g.Map{"id": 100, "tenant_id": 1, "company_id": 10, "username": "acme", "realname": "张招聘", "mobile": "13800001111", "status": "active"}},
		{"company_user", g.Map{"id": 200, "tenant_id": 2, "company_id": 20, "username": "beta", "realname": "李招聘", "mobile": "13900002222", "status": "active"}},
		{"company_auth", g.Map{"tenant_id": 1, "company_id": 10, "status": "approved"}},
		{"job_category", g.Map{"id": 33, "parent_id": 30, "name": "后端开发"}},
		{"industry", g.Map{"id": 5, "name": "互联网"}},
		{"region", g.Map{"code": "310100", "name": "上海", "level": 2, "parent_code": "310000", "province_code": "310000", "city_code": "310100"}},
		{"region", g.Map{"code": "310115", "name": "浦东新区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100"}},
	}
	for _, row := range rows {
		if _, err := db.Model(row.table).Ctx(ctx).Data(row.data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", row.table, err)
		}
	}
}

// insertJob 直接落库，便于构造状态与跨租户数据。
func (e *testEnv) insertJob(tenantID, companyID int64, status, title string) int64 {
	e.t.Helper()
	now := jobpost.NowString()
	id, err := e.db.Model("job").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":                 tenantID,
		"status":                    status,
		"company_id":                companyID,
		"publisher_company_user_id": companyUserFor(companyID),
		"title":                     title,
		"category_id":               33,
		"employment_type":           "full_time",
		"experience_level":          "one_to_3",
		"education_level":           "bachelor",
		"salary_min_cent":           2000000,
		"salary_max_cent":           3500000,
		"salary_months":             14,
		"headcount":                 3,
		"city_code":                 "310100",
		"district_code":             "310115",
		"address":                   "浦东新区张江路 88 号",
		"description":               "负责招聘平台核心服务的设计与实现。",
		"requirement":               "3 年以上 Go 经验，熟悉 MySQL、Redis。",
		"benefit_tags":              `["五险一金","弹性工作"]`,
		"is_top":                    0,
		"view_count":                10,
		"apply_count":               2,
		"offline_reason":            "",
		"created_at":                now,
		"updated_at":                now,
	}).InsertAndGetId()
	if err != nil {
		e.t.Fatalf("insert job: %v", err)
	}
	return id
}

func companyUserFor(companyID int64) int64 {
	if companyID == 20 {
		return 200
	}
	return 100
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

func (e *testEnv) do(method, path, tenant, token string, body any, headers map[string]string) (*http.Response, envelope) {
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
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	client := &http.Client{Timeout: 20 * time.Second}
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
// 用例
// ---------------------------------------------------------------------------

func TestPublicListAndDetailAreAnonymous(t *testing.T) {
	env := newEnv(t)
	published := env.insertJob(1, 10, "published", "Go 后端工程师")
	env.insertJob(1, 10, "draft", "草稿职位")
	env.insertJob(1, 30, "published", "停用企业的职位")
	env.insertJob(2, 20, "published", "B 租户职位")

	response, body := env.do(http.MethodGet, "/api/v1/job-posts?keyword=Go", "tenant-a", "", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[jobposts.ListResult](t, body)
	if len(result.List) != 1 {
		t.Fatalf("public list len = %d, want 1; data=%s", len(result.List), body.Data)
	}
	item := result.List[0]
	if item.ID != published || item.Company.Name != "Acme 科技" {
		t.Fatalf("unexpected list item: %+v", item)
	}
	if item.Category == nil || item.Category.Name != "后端开发" {
		t.Fatalf("category not aggregated: %+v", item.Category)
	}
	if item.City == nil || item.City.Name != "上海" || item.City.DistrictName == nil || *item.City.DistrictName != "浦东新区" {
		t.Fatalf("city not aggregated: %+v", item.City)
	}
	if result.Total == nil || *result.Total != 1 {
		t.Fatalf("total = %v, want 1", result.Total)
	}

	response, body = env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", published), "tenant-a", "", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d, want 200", response.StatusCode)
	}
	detail := decode[jobposts.JobDetail](t, body)
	if detail.Job.ID != published || detail.Company.Name != "Acme 科技" {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.IsFavorite != nil {
		t.Fatalf("anonymous is_favorite = %v, want null", *detail.IsFavorite)
	}
	if detail.ApplicationStatus != nil {
		t.Fatalf("anonymous application_status = %v, want null", *detail.ApplicationStatus)
	}
	if detail.CompanyJobCount != 1 {
		t.Fatalf("company_job_count = %d, want 1", detail.CompanyJobCount)
	}

	// 求职者访问详情时返回真实用户态：已收藏 + 最近一次投递状态。
	now := jobpost.NowString()
	if _, err := env.db.Model("favorite").Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "user_id": 501, "favorite_type": "job", "target_id": published,
		"created_at": now, "updated_at": now,
	}).Insert(); err != nil {
		t.Fatalf("seed favorite: %v", err)
	}
	if _, err := env.db.Model("job_apply").Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "job_id": published, "user_id": 501, "status": "submitted",
		"created_at": now, "updated_at": now,
	}).Insert(); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := env.db.Model("job_apply").Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "job_id": published, "user_id": 501, "status": "viewed",
		"created_at": "2099-01-01 00:00:00", "updated_at": "2099-01-01 00:00:00",
	}).Insert(); err != nil {
		t.Fatalf("seed latest application: %v", err)
	}
	appToken := env.token(1, "501", consts.ScopeApp)
	response, body = env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", published), "tenant-a", appToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("authed detail status = %d, want 200", response.StatusCode)
	}
	authed := decode[jobposts.JobDetail](t, body)
	if authed.IsFavorite == nil || !*authed.IsFavorite {
		t.Fatalf("authenticated is_favorite = %v, want true", authed.IsFavorite)
	}
	if authed.ApplicationStatus == nil || *authed.ApplicationStatus != "viewed" {
		t.Fatalf("authenticated application_status = %v, want viewed", authed.ApplicationStatus)
	}

	// 未收藏、未投递的求职者仍返回 false / null，而不是省略字段。
	anonymousApp := env.token(1, "502", consts.ScopeApp)
	_, body = env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", published), "tenant-a", anonymousApp, nil, nil)
	other := decode[jobposts.JobDetail](t, body)
	if other.IsFavorite == nil || *other.IsFavorite {
		t.Fatalf("other user is_favorite = %v, want false", other.IsFavorite)
	}
	if other.ApplicationStatus != nil {
		t.Fatalf("other user application_status = %v, want null", *other.ApplicationStatus)
	}

	// 非求职者主体（含非法 subject）按匿名处理，不返回用户态。
	adminOnApp := env.token(1, "1", consts.ScopeAdmin)
	_, body = env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", published), "tenant-a", adminOnApp, nil, nil)
	adminViewed := decode[jobposts.JobDetail](t, body)
	if adminViewed.IsFavorite != nil || adminViewed.ApplicationStatus != nil {
		t.Fatalf("admin user state = %v/%v, want null/null", adminViewed.IsFavorite, adminViewed.ApplicationStatus)
	}

	// 草稿与停用企业的职位对 C 端不可见。
	response, _ = env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", published+1), "tenant-a", "", nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("draft detail status = %d, want 404", response.StatusCode)
	}
}

func TestCrossTenantIsolation(t *testing.T) {
	env := newEnv(t)
	jobA := env.insertJob(1, 10, "published", "A 的职位")
	jobB := env.insertJob(2, 20, "published", "B 的职位")
	adminA := env.token(1, "1", consts.ScopeAdmin)
	companyA := env.token(1, "100", consts.ScopeCompany)

	// C 端列表不串数据。
	_, body := env.do(http.MethodGet, "/api/v1/job-posts", "tenant-a", "", nil, nil)
	result := decode[jobposts.ListResult](t, body)
	if len(result.List) != 1 || result.List[0].ID != jobA {
		t.Fatalf("tenant A list = %+v, want only job %d", result.List, jobA)
	}

	// A 的 token 读取 B 的职位 → 404。
	appA := env.token(1, "user-1", consts.ScopeApp)
	response, _ := env.do(http.MethodGet, fmt.Sprintf("/api/v1/job-posts/%d", jobB), "tenant-a", appA, nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant C detail status = %d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, fmt.Sprintf("/admin/v1/job-posts/%d", jobB), "tenant-a", adminA, nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant admin detail status = %d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, fmt.Sprintf("/company/v1/job-posts/%d", jobB), "tenant-a", companyA, nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant company detail status = %d, want 404", response.StatusCode)
	}

	// 企业列表只返回本企业职位。
	_, body = env.do(http.MethodGet, "/company/v1/job-posts", "tenant-a", companyA, nil, nil)
	companyList := decode[jobposts.ListResult](t, body)
	if len(companyList.List) != 1 || companyList.List[0].ID != jobA {
		t.Fatalf("company list = %+v", companyList.List)
	}

	// 后台列表只返回本租户。
	_, body = env.do(http.MethodGet, "/admin/v1/job-posts", "tenant-a", adminA, nil, nil)
	adminList := decode[jobposts.ListResult](t, body)
	if len(adminList.List) != 1 || adminList.List[0].ID != jobA {
		t.Fatalf("admin list = %+v", adminList.List)
	}
	if adminList.Stats == nil || adminList.Stats.Published != 1 {
		t.Fatalf("admin stats = %+v", adminList.Stats)
	}
}

func TestStateMachineAndInvalidTransitions(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "100", consts.ScopeCompany)
	adminToken := env.token(1, "1", consts.ScopeAdmin)

	payload := map[string]any{
		"title":            "Go 后端工程师",
		"category_id":      33,
		"employment_type":  "full_time",
		"experience_level": "one_to_3",
		"education_level":  "bachelor",
		"salary":           map[string]any{"min_cent": 2000000, "max_cent": 3500000, "months": 14, "negotiable": false},
		"headcount":        3,
		"city_code":        "310100",
		"district_code":    "310115",
		"description":      "负责招聘平台核心服务的设计与实现。",
		"requirement":      "3 年以上 Go 经验，熟悉 MySQL、Redis。",
		"benefit_tags":     []string{"五险一金", "弹性工作"},
	}

	response, body := env.do(http.MethodPost, "/company/v1/job-posts", "tenant-a", companyToken, payload, nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body=%+v", response.StatusCode, body)
	}
	created := decode[jobposts.Job](t, body)
	if created.Status != "draft" {
		t.Fatalf("created status = %s, want draft", created.Status)
	}
	if location := response.Header.Get("Location"); location != fmt.Sprintf("/company/v1/job-posts/%d", created.ID) {
		t.Fatalf("location = %q", location)
	}

	// draft -> pending_review
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/submit", created.ID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("submit status = %d, body=%+v", response.StatusCode, body)
	}
	if result := decode[jobposts.ActionResult](t, body); result.Status != "pending_review" {
		t.Fatalf("submit result = %+v", result)
	}

	// 重复提交为非法迁移 → 409
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/submit", created.ID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusConflict || body.Code != consts.CodeConflict {
		t.Fatalf("duplicate submit status = %d code=%d, want 409/40901", response.StatusCode, body.Code)
	}

	// 审核中不可编辑。
	response, _ = env.do(http.MethodPatch, fmt.Sprintf("/company/v1/job-posts/%d", created.ID), "tenant-a", companyToken, map[string]any{"title": "改个名字"}, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("edit pending_review status = %d, want 409", response.StatusCode)
	}

	// pending_review -> published
	response, body = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/approve", created.ID), "tenant-a", adminToken, map[string]any{"remark": "资料齐全"}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("approve status = %d, body=%+v", response.StatusCode, body)
	}
	if result := decode[jobposts.ActionResult](t, body); result.Status != "published" {
		t.Fatalf("approve result = %+v", result)
	}

	// 编辑已发布职位 → pending_review
	response, body = env.do(http.MethodPatch, fmt.Sprintf("/company/v1/job-posts/%d", created.ID), "tenant-a", companyToken, map[string]any{"title": "Go 高级后端工程师"}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("edit published status = %d, body=%+v", response.StatusCode, body)
	}
	if job := decode[jobposts.Job](t, body); job.Status != "pending_review" || job.Title != "Go 高级后端工程师" {
		t.Fatalf("edited job = %+v, want pending_review", job)
	}

	// 对已发布职位执行 close，先再次通过审核。
	response, _ = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/approve", created.ID), "tenant-a", adminToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("re-approve status = %d", response.StatusCode)
	}
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/close", created.ID), "tenant-a", companyToken, map[string]any{"reason": "已招满"}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("close status = %d, body=%+v", response.StatusCode, body)
	}
	if result := decode[jobposts.ActionResult](t, body); result.Status != "closed" {
		t.Fatalf("close result = %+v", result)
	}

	// closed -> close 非法。
	response, _ = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/close", created.ID), "tenant-a", companyToken, map[string]any{"reason": "再次关闭"}, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("close closed status = %d, want 409", response.StatusCode)
	}

	// 已发布职位不可直接删除。
	draftID := env.insertJob(1, 10, "published", "待删除的已发布职位")
	response, _ = env.do(http.MethodDelete, fmt.Sprintf("/company/v1/job-posts/%d?reason=测试删除", draftID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("delete published status = %d, want 409", response.StatusCode)
	}

	// 驳回需要 remark。
	pendingID := env.insertJob(1, 10, "pending_review", "待驳回职位")
	response, _ = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/reject", pendingID), "tenant-a", adminToken, map[string]any{}, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reject without remark status = %d, want 422", response.StatusCode)
	}
	response, body = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/reject", pendingID), "tenant-a", adminToken, map[string]any{"remark": "信息不完整"}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("reject status = %d, body=%+v", response.StatusCode, body)
	}
	if result := decode[jobposts.ActionResult](t, body); result.Status != "rejected" {
		t.Fatalf("reject result = %+v", result)
	}
}

func TestBatchReviewPartialFailure(t *testing.T) {
	env := newEnv(t)
	adminToken := env.token(1, "1", consts.ScopeAdmin)

	pending1 := env.insertJob(1, 10, "pending_review", "待审 1")
	pending2 := env.insertJob(1, 10, "pending_review", "待审 2")
	draft := env.insertJob(1, 10, "draft", "草稿")
	otherTenant := env.insertJob(2, 20, "pending_review", "B 租户的职位")

	response, body := env.do(http.MethodPost, "/admin/v1/job-post-reviews", "tenant-a", adminToken, map[string]any{
		"action":  "approve",
		"job_ids": []int64{pending1, draft, otherTenant, pending2, 999999},
		"remark":  "资料齐全",
	}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("batch status = %d, body=%+v", response.StatusCode, body)
	}
	result := decode[jobposts.BatchReviewResult](t, body)
	if result.Succeeded != 2 || result.Failed != 3 {
		t.Fatalf("batch result = %+v, want succeeded=2 failed=3", result)
	}
	if len(result.Results) != 5 {
		t.Fatalf("results len = %d, want 5", len(result.Results))
	}
	want := map[int64]struct {
		ok     bool
		code   int
		status string
	}{
		pending1:    {true, 0, "published"},
		draft:       {false, consts.CodeConflict, ""},
		otherTenant: {false, consts.CodeNotFound, ""},
		pending2:    {true, 0, "published"},
		999999:      {false, consts.CodeNotFound, ""},
	}
	for _, item := range result.Results {
		expected, ok := want[item.JobID]
		if !ok {
			t.Fatalf("unexpected result item %+v", item)
		}
		if item.OK != expected.ok || item.Code != expected.code {
			t.Fatalf("item %d = %+v, want ok=%v code=%d", item.JobID, item, expected.ok, expected.code)
		}
		if expected.ok && item.Status != expected.status {
			t.Fatalf("item %d status = %s, want %s", item.JobID, item.Status, expected.status)
		}
	}

	// reject 动作必须带 remark。
	response, _ = env.do(http.MethodPost, "/admin/v1/job-post-reviews", "tenant-a", adminToken, map[string]any{
		"action":  "reject",
		"job_ids": []int64{pending1},
	}, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("batch reject without remark status = %d, want 422", response.StatusCode)
	}
}

func TestRefreshIdempotency(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "100", consts.ScopeCompany)

	jobID := env.insertJob(1, 10, "published", "需要刷新的职位")
	old := time.Now().UTC().Add(-48 * time.Hour).Format("2006-01-02 15:04:05")
	if _, err := env.db.Model("job").Unscoped().Ctx(context.Background()).Data(g.Map{
		"refreshed_at": old,
		"published_at": old,
		"updated_at":   old,
	}).Where("id", jobID).Update(); err != nil {
		t.Fatalf("prepare refreshed_at: %v", err)
	}

	path := fmt.Sprintf("/company/v1/job-posts/%d/refresh", jobID)
	headers := map[string]string{"Idempotency-Key": "refresh-key-0001"}
	response, body := env.do(http.MethodPost, path, "tenant-a", companyToken, nil, headers)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first refresh status = %d, body=%+v", response.StatusCode, body)
	}
	first := decode[jobposts.ActionResult](t, body)
	if first.RefreshedAt == nil || *first.RefreshedAt == "" {
		t.Fatalf("first refresh result = %+v", first)
	}

	// 相同 Idempotency-Key 再请求，24h 内返回首次结果。
	response, body = env.do(http.MethodPost, path, "tenant-a", companyToken, nil, headers)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("idempotent retry status = %d, body=%+v", response.StatusCode, body)
	}
	second := decode[jobposts.ActionResult](t, body)
	if second.RefreshedAt == nil || *second.RefreshedAt != *first.RefreshedAt {
		t.Fatalf("idempotent retry = %+v, first = %+v", second, first)
	}

	// 24h 内换 key 或无 key 刷新 → 409。
	response, _ = env.do(http.MethodPost, path, "tenant-a", companyToken, nil, map[string]string{"Idempotency-Key": "refresh-key-0002"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("different key status = %d, want 409", response.StatusCode)
	}
	response, _ = env.do(http.MethodPost, path, "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("no key status = %d, want 409", response.StatusCode)
	}
}

func TestSoftDeleteAndDuplicate(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "100", consts.ScopeCompany)

	draftID := env.insertJob(1, 10, "draft", "待删除草稿")
	response, _ := env.do(http.MethodDelete, fmt.Sprintf("/company/v1/job-posts/%d", draftID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("delete without reason status = %d, want 422", response.StatusCode)
	}

	response, _ = env.do(http.MethodDelete, fmt.Sprintf("/company/v1/job-posts/%d?reason=不再招聘", draftID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", response.StatusCode)
	}
	response, body := env.do(http.MethodGet, fmt.Sprintf("/company/v1/job-posts/%d", draftID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted job status = %d code=%d, want 404", response.StatusCode, body.Code)
	}

	// 复制为新草稿，标题追加（副本）。
	sourceID := env.insertJob(1, 10, "published", "源职位")
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/duplicate", sourceID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("duplicate status = %d, body=%+v", response.StatusCode, body)
	}
	copied := decode[jobposts.Job](t, body)
	if copied.Status != "draft" || !strings.HasSuffix(copied.Title, "（副本）") {
		t.Fatalf("duplicated job = %+v", copied)
	}
	if copied.ID == sourceID {
		t.Fatal("duplicate reused source id")
	}
}

func TestJobPostQuotaEnforced(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "100", consts.ScopeCompany)
	adminToken := env.token(1, "1", consts.ScopeAdmin)

	if _, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":      1,
		"company_id":     10,
		"package_id":     1,
		"status":         "active",
		"job_post_limit": 1,
		"job_post_used":  0,
	}).Insert(); err != nil {
		t.Fatalf("seed package: %v", err)
	}
	payload := func(title string) map[string]any {
		return map[string]any{
			"title":            title,
			"category_id":      33,
			"employment_type":  "full_time",
			"experience_level": "one_to_3",
			"education_level":  "bachelor",
			"salary":           map[string]any{"min_cent": 2000000, "max_cent": 3500000, "months": 14},
			"headcount":        1,
			"city_code":        "310100",
			"district_code":    "310115",
			"description":      "负责招聘平台核心服务的设计与实现。",
			"requirement":      "3 年以上 Go 经验，熟悉 MySQL、Redis。",
		}
	}

	response, body := env.do(http.MethodPost, "/company/v1/job-posts", "tenant-a", companyToken, payload("额度测试职位"), nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create draft status = %d, body=%+v", response.StatusCode, body)
	}
	first := decode[jobposts.Job](t, body)
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/submit", first.ID), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("submit status = %d, body=%+v", response.StatusCode, body)
	}

	submitPayload := payload("额度测试职位 2")
	submitPayload["submit"] = true
	response, body = env.do(http.MethodPost, "/company/v1/job-posts", "tenant-a", companyToken, submitPayload, nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create submit status = %d, body=%+v", response.StatusCode, body)
	}
	second := decode[jobposts.Job](t, body)
	if second.Status != "pending_review" {
		t.Fatalf("submitted job status = %s", second.Status)
	}

	response, body = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/approve", first.ID), "tenant-a", adminToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first approve status = %d, body=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/approve", second.ID), "tenant-a", adminToken, nil, nil)
	if response.StatusCode != http.StatusConflict || body.Code != consts.CodeConflict {
		t.Fatalf("second approve status = %d code=%d, want 409/40901", response.StatusCode, body.Code)
	}

	row, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read package: %v", err)
	}
	if row["job_post_used"].Int() != 1 {
		t.Fatalf("job_post_used = %d, want 1", row["job_post_used"].Int())
	}

	// 额度用尽后，提交式创建与草稿提交都应在入口被拒绝；草稿本身仍可保存。
	response, body = env.do(http.MethodPost, "/company/v1/job-posts", "tenant-a", companyToken, submitPayload, nil)
	assertQuotaExceeded(t, response, body)
	response, body = env.do(http.MethodPost, "/company/v1/job-posts", "tenant-a", companyToken, payload("额度测试草稿"), nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("draft create status = %d, body=%+v", response.StatusCode, body)
	}
	draft := decode[jobposts.Job](t, body)
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/submit", draft.ID), "tenant-a", companyToken, nil, nil)
	assertQuotaExceeded(t, response, body)

	// 已发布职位编辑后重新审核不重复占用发布额度。
	response, body = env.do(http.MethodPatch, fmt.Sprintf("/company/v1/job-posts/%d", first.ID), "tenant-a", companyToken, map[string]any{"title": "额度测试职位（改）"}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("edit published status = %d, body=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodPost, fmt.Sprintf("/admin/v1/job-posts/%d/approve", first.ID), "tenant-a", adminToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("re-approve status = %d, body=%+v", response.StatusCode, body)
	}
	row, err = env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read package after re-approve: %v", err)
	}
	if row["job_post_used"].Int() != 1 {
		t.Fatalf("job_post_used after re-approve = %d, want 1", row["job_post_used"].Int())
	}
}

func TestJobRefreshQuotaEnforced(t *testing.T) {
	env := newEnv(t)
	companyToken := env.token(1, "100", consts.ScopeCompany)
	if _, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":         1,
		"company_id":        10,
		"package_id":        1,
		"status":            "active",
		"job_refresh_limit": 1,
		"job_refresh_used":  0,
	}).Insert(); err != nil {
		t.Fatalf("seed package: %v", err)
	}
	first := env.insertJob(1, 10, "published", "刷新额度职位 1")
	second := env.insertJob(1, 10, "published", "刷新额度职位 2")
	old := time.Now().UTC().Add(-48 * time.Hour).Format("2006-01-02 15:04:05")
	if _, err := env.db.Model("job").Unscoped().Ctx(context.Background()).Data(g.Map{
		"refreshed_at": old,
		"updated_at":   old,
	}).WhereIn("id", []int64{first, second}).Update(); err != nil {
		t.Fatalf("prepare refreshed_at: %v", err)
	}

	response, body := env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/refresh", first), "tenant-a", companyToken, nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first refresh status = %d, body=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodPost, fmt.Sprintf("/company/v1/job-posts/%d/refresh", second), "tenant-a", companyToken, nil, nil)
	assertQuotaExceeded(t, response, body)
	row, err := env.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read package: %v", err)
	}
	if row["job_refresh_used"].Int() != 1 {
		t.Fatalf("job_refresh_used = %d, want 1", row["job_refresh_used"].Int())
	}
}

func TestAllJobPostRoutesRegistered(t *testing.T) {
	env := newEnv(t)
	want := map[string]bool{
		"GET /api/v1/job-posts":                    false,
		"GET /api/v1/job-posts/:id":                false,
		"GET /company/v1/job-posts":                false,
		"POST /company/v1/job-posts":               false,
		"GET /company/v1/job-posts/:id":            false,
		"PATCH /company/v1/job-posts/:id":          false,
		"DELETE /company/v1/job-posts/:id":         false,
		"POST /company/v1/job-posts/:id/submit":    false,
		"POST /company/v1/job-posts/:id/close":     false,
		"POST /company/v1/job-posts/:id/refresh":   false,
		"POST /company/v1/job-posts/:id/duplicate": false,
		"GET /admin/v1/job-posts":                  false,
		"GET /admin/v1/job-posts/:id":              false,
		"PATCH /admin/v1/job-posts/:id":            false,
		"DELETE /admin/v1/job-posts/:id":           false,
		"POST /admin/v1/job-posts/:id/approve":     false,
		"POST /admin/v1/job-posts/:id/reject":      false,
		"POST /admin/v1/job-posts/:id/offline":     false,
		"POST /admin/v1/job-post-reviews":          false,
	}
	for _, route := range env.server.GetRoutes() {
		key := strings.ToUpper(route.Method) + " " + route.Route
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for key, seen := range want {
		if !seen {
			t.Errorf("route not registered: %s", key)
		}
	}
	if len(want) != 19 {
		t.Fatalf("expected 19 endpoints, table has %d", len(want))
	}
}
