package company_test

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

	apicompany "recruit/server/api/v1/companies"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "catalog-test-secret"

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
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)

	path := filepath.Join(t.TempDir(), "company.db")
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

	s := g.Server("company-test-" + trace.New())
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
	return &testEnv{t: t, base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()), db: db, server: s}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE industry (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled'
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
		`CREATE TABLE file (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			purpose TEXT NOT NULL DEFAULT 'other',
			storage TEXT NOT NULL DEFAULT 'local',
			object_key TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			mime TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			checksum TEXT NOT NULL DEFAULT '',
			scan_status TEXT NOT NULL DEFAULT 'clean',
			owner_type TEXT NOT NULL DEFAULT 'company',
			owner_id INTEGER NOT NULL DEFAULT 0,
			expires_at TEXT,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_review',
			owner_user_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			short_name TEXT NOT NULL DEFAULT '',
			logo TEXT NOT NULL DEFAULT '',
			industry_id INTEGER NOT NULL DEFAULT 0,
			scale TEXT NOT NULL DEFAULT '',
			financing_stage TEXT NOT NULL DEFAULT '',
			province_code TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT '',
			address TEXT NOT NULL DEFAULT '',
			longitude REAL NOT NULL DEFAULT 0,
			latitude REAL NOT NULL DEFAULT 0,
			description TEXT,
			benefit_tags TEXT,
			admin_remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL,
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			last_login_at TEXT,
			token_version INTEGER NOT NULL DEFAULT 0,
			last_password_change_at TEXT,
			settings TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (tenant_id, username),
			UNIQUE (tenant_id, mobile)
		)`,
		`CREATE TABLE company_auth (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			license_no TEXT NOT NULL DEFAULT '',
			license_image TEXT NOT NULL DEFAULT '',
			legal_person TEXT NOT NULL DEFAULT '',
			company_type TEXT NOT NULL DEFAULT '',
			registered_capital_cent INTEGER NOT NULL DEFAULT 0,
			established_on TEXT,
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending_review',
			audit_remark TEXT NOT NULL DEFAULT '',
			audited_by INTEGER NOT NULL DEFAULT 0,
			audited_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (tenant_id, company_id)
		)`,
		`CREATE TABLE company_image (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			url TEXT NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			file_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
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
		`CREATE TABLE job_apply (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'submitted',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE interview (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_apply_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE chat_conversation (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_unread INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE favorite (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			favorite_type TEXT NOT NULL DEFAULT 'job',
			target_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			code TEXT NOT NULL DEFAULT '',
			price_cent INTEGER NOT NULL DEFAULT 0,
			member_limit INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled'
		)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0,
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_payment',
			start_at TEXT,
			end_at TEXT,
			job_post_limit INTEGER NOT NULL DEFAULT 0,
			job_post_used INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			job_refresh_used INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_used INTEGER NOT NULL DEFAULT 0,
			boost_limit INTEGER NOT NULL DEFAULT 0,
			boost_used INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE user_notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			receiver_type TEXT NOT NULL DEFAULT 'company',
			receiver_id INTEGER NOT NULL DEFAULT 0,
			biz_type TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			link_type TEXT NOT NULL DEFAULT '',
			link_value TEXT NOT NULL DEFAULT '',
			is_read INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
	}
	ctx := context.Background()
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create company table: %v\n%s", err, statement)
		}
	}
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, data g.Map) {
		t.Helper()
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	const seededAt = "2026-11-01 00:00:00"

	insert("industry", g.Map{"id": 1, "name": "互联网", "sort": 1, "status": "enabled"})
	insert("industry", g.Map{"id": 2, "name": "智能制造", "sort": 2, "status": "enabled"})
	insert("region", g.Map{"code": "310100", "name": "上海", "level": 2, "province_code": "310000", "city_code": "310100", "status": "enabled"})

	insert("file", g.Map{"id": 501, "tenant_id": 1, "purpose": "logo", "url": "https://cdn.example.com/501.jpg", "created_at": seededAt, "updated_at": seededAt})
	insert("file", g.Map{"id": 502, "tenant_id": 1, "purpose": "job_image", "url": "https://cdn.example.com/502.jpg", "created_at": seededAt, "updated_at": seededAt})
	insert("file", g.Map{"id": 503, "tenant_id": 1, "purpose": "job_image", "url": "https://cdn.example.com/503.jpg", "created_at": seededAt, "updated_at": seededAt})

	companyRows := []g.Map{
		{"id": 10, "tenant_id": 1, "status": "active", "owner_user_id": 1101, "name": "Acme 科技", "short_name": "Acme", "industry_id": 1, "scale": "100_499", "financing_stage": "series_b", "province_code": "310000", "city_code": "310100", "district_code": "310115", "address": "张江路 88 号", "longitude": 121.5, "latitude": 31.2, "description": "专注招聘数字化", "benefit_tags": `["五险一金","弹性工作"]`, "created_at": seededAt, "updated_at": seededAt},
		{"id": 11, "tenant_id": 1, "status": "pending_review", "owner_user_id": 1103, "name": "Beta 制造", "short_name": "Beta", "industry_id": 2, "city_code": "310100", "created_at": seededAt, "updated_at": seededAt},
		{"id": 12, "tenant_id": 1, "status": "disabled", "owner_user_id": 1104, "name": "停用企业", "short_name": "停用", "industry_id": 1, "city_code": "310100", "created_at": seededAt, "updated_at": seededAt},
		{"id": 20, "tenant_id": 2, "status": "active", "owner_user_id": 2101, "name": "B 租户企业", "short_name": "B", "industry_id": 1, "city_code": "310100", "created_at": seededAt, "updated_at": seededAt},
	}
	for _, row := range companyRows {
		insert("company", row)
	}

	userRows := []g.Map{
		{"id": 1101, "tenant_id": 1, "company_id": 10, "username": "owner_a", "mobile": "13800000001", "realname": "主账号A", "is_owner": 1, "status": "active", "token_version": 1, "created_at": seededAt, "updated_at": seededAt},
		{"id": 1102, "tenant_id": 1, "company_id": 10, "username": "staff_a", "mobile": "13800000002", "realname": "员工A", "is_owner": 0, "status": "active", "token_version": 1, "created_at": seededAt, "updated_at": seededAt},
		{"id": 1103, "tenant_id": 1, "company_id": 11, "username": "owner_b", "mobile": "13800000003", "realname": "主账号B", "is_owner": 1, "status": "active", "token_version": 1, "created_at": seededAt, "updated_at": seededAt},
		{"id": 1104, "tenant_id": 1, "company_id": 12, "username": "owner_d", "mobile": "13800000004", "realname": "主账号D", "is_owner": 1, "status": "active", "token_version": 1, "created_at": seededAt, "updated_at": seededAt},
		{"id": 2101, "tenant_id": 2, "company_id": 20, "username": "owner_c", "mobile": "13900000001", "realname": "主账号C", "is_owner": 1, "status": "active", "token_version": 1, "created_at": seededAt, "updated_at": seededAt},
	}
	for _, row := range userRows {
		insert("company_user", row)
	}

	insert("company_auth", g.Map{"tenant_id": 1, "company_id": 10, "license_no": "91310115MA1K2AAAAA", "license_image": "https://cdn.example.com/501.jpg", "legal_person": "李四", "company_type": "limited", "registered_capital_cent": 100000000, "established_on": "2018-06-01", "contact_name": "王五", "contact_mobile": "13800000000", "status": "approved", "audited_by": 0, "created_at": seededAt, "updated_at": seededAt})
	insert("company_auth", g.Map{"tenant_id": 1, "company_id": 11, "license_no": "91310115MA1K2BBBBB", "legal_person": "赵六", "contact_name": "钱七", "contact_mobile": "13800000009", "status": "pending_review", "created_at": seededAt, "updated_at": seededAt})

	insert("company_image", g.Map{"tenant_id": 1, "company_id": 10, "file_id": 501, "url": "https://cdn.example.com/501.jpg", "sort": 0, "status": "enabled", "created_at": seededAt, "updated_at": seededAt})

	const jobAt = "2026-11-18 02:00:00"
	jobRows := []g.Map{
		{"id": 9001, "tenant_id": 1, "status": "published", "company_id": 10, "title": "Go 后端工程师", "category_id": 0, "city_code": "310100", "salary_min_cent": 2000000, "salary_max_cent": 3500000, "published_at": jobAt, "refreshed_at": jobAt, "created_at": jobAt, "updated_at": jobAt},
		{"id": 9002, "tenant_id": 1, "status": "draft", "company_id": 10, "title": "草稿职位", "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
		{"id": 9003, "tenant_id": 1, "status": "published", "company_id": 11, "title": "制造业职位", "city_code": "310100", "published_at": jobAt, "refreshed_at": jobAt, "created_at": jobAt, "updated_at": jobAt},
		{"id": 9004, "tenant_id": 2, "status": "published", "company_id": 20, "title": "B 租户职位", "city_code": "310100", "published_at": jobAt, "refreshed_at": jobAt, "created_at": jobAt, "updated_at": jobAt},
	}
	for _, row := range jobRows {
		insert("job", row)
	}

	insert("job_apply", g.Map{"id": 7001, "tenant_id": 1, "job_id": 9001, "company_id": 10, "user_id": 101, "resume_id": 1, "status": "submitted", "created_at": jobAt, "updated_at": jobAt})
	insert("job_apply", g.Map{"id": 7002, "tenant_id": 1, "job_id": 9001, "company_id": 10, "user_id": 102, "resume_id": 2, "status": "rejected", "created_at": jobAt, "updated_at": jobAt})
	insert("interview", g.Map{"tenant_id": 1, "job_apply_id": 7001, "job_id": 9001, "company_id": 10, "user_id": 101, "status": "pending", "created_at": jobAt, "updated_at": jobAt})
	insert("chat_conversation", g.Map{"tenant_id": 1, "user_id": 101, "company_id": 10, "company_unread": 3, "created_at": jobAt, "updated_at": jobAt})
	insert("favorite", g.Map{"tenant_id": 1, "user_id": 101, "favorite_type": "company", "target_id": 10, "created_at": jobAt, "updated_at": jobAt})

	insert("package", g.Map{"id": 1, "name": "标准版", "code": "standard", "price_cent": 9900, "status": "enabled"})
	insert("company_package_order", g.Map{"id": 1, "tenant_id": 1, "company_id": 10, "package_id": 1, "status": "active", "start_at": "2026-11-01 00:00:00", "end_at": "2099-12-01 00:00:00", "job_post_limit": 10, "job_post_used": 3, "job_refresh_limit": 0, "job_refresh_used": 0, "resume_view_limit": 100, "resume_view_used": 40, "created_at": seededAt, "updated_at": seededAt})
}

func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	// 企业端版本号存库（夹具里为 1）；C 端与后台版本号存缓存，未设置时为 0。
	version := 0
	if scope == consts.ScopeCompany {
		version = 1
	}
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), version, time.Now().Add(time.Hour))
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

func companyRow(t *testing.T, db gdb.DB, id int64) gdb.Record {
	t.Helper()
	record, err := db.Model("company").Ctx(context.Background()).Where("id", id).One()
	if err != nil {
		t.Fatalf("load company %d: %v", id, err)
	}
	return record
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

func TestPublicCompanyListOnlyActive(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/companies", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	result := decodeData[apicompany.CompanyListResult](t, body)
	if result.Total != 1 || len(result.List) != 1 {
		t.Fatalf("list=%+v", result)
	}
	item := result.List[0]
	if item.ID != 10 || item.Status != "active" || !item.Verified {
		t.Fatalf("item=%+v", item)
	}
	if item.JobCount != 1 {
		t.Fatalf("job_count=%d, want 1", item.JobCount)
	}
	if item.Industry == nil || item.Industry.Name != "互联网" {
		t.Fatalf("industry=%+v", item.Industry)
	}
	if item.City == nil || item.City.Name != "上海" {
		t.Fatalf("city=%+v", item.City)
	}
	if item.LogoURL != nil {
		t.Fatalf("logo=%v, want nil", item.LogoURL)
	}
}

func TestPublicCompanyListFilters(t *testing.T) {
	env := newEnv(t)

	_, body := env.do(http.MethodGet, "/api/v1/companies?verified=true", "tenant-a", "", nil)
	if result := decodeData[apicompany.CompanyListResult](t, body); result.Total != 1 {
		t.Fatalf("verified filter total=%d", result.Total)
	}

	_, body = env.do(http.MethodGet, "/api/v1/companies?verified=false", "tenant-a", "", nil)
	if result := decodeData[apicompany.CompanyListResult](t, body); result.Total != 0 {
		t.Fatalf("unverified filter total=%d", result.Total)
	}

	_, body = env.do(http.MethodGet, "/api/v1/companies?has_jobs=true", "tenant-a", "", nil)
	if result := decodeData[apicompany.CompanyListResult](t, body); result.Total != 1 {
		t.Fatalf("has_jobs total=%d", result.Total)
	}

	_, body = env.do(http.MethodGet, "/api/v1/companies?keyword=Nope", "tenant-a", "", nil)
	if result := decodeData[apicompany.CompanyListResult](t, body); result.Total != 0 {
		t.Fatalf("keyword total=%d", result.Total)
	}

	response, _ := env.do(http.MethodGet, "/api/v1/companies?verified=maybe", "tenant-a", "", nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad verified status=%d, want 400", response.StatusCode)
	}
}

func TestCompanyDetailAggregate(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/companies/10?job_limit=5", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	detail := decodeData[apicompany.CompanyDetail](t, body)
	if detail.Company.ID != 10 || detail.Company.AuthStatus != "approved" {
		t.Fatalf("company=%+v", detail.Company)
	}
	if detail.ActiveJobCount != 1 || len(detail.Jobs) != 1 || detail.Jobs[0].ID != 9001 {
		t.Fatalf("jobs=%+v active=%d", detail.Jobs, detail.ActiveJobCount)
	}
	if detail.Company.Description == nil || *detail.Company.Description == "" {
		t.Fatalf("description missing")
	}
	if len(detail.Company.BenefitTags) != 2 {
		t.Fatalf("benefit_tags=%v", detail.Company.BenefitTags)
	}
	if len(detail.Company.Images) != 1 || detail.Company.Images[0].FileID != 501 {
		t.Fatalf("images=%+v", detail.Company.Images)
	}
	if detail.IsFavorite != nil {
		t.Fatalf("anonymous is_favorite=%v, want nil", *detail.IsFavorite)
	}

	appToken := env.token(1, "101", consts.ScopeApp)
	_, body = env.do(http.MethodGet, "/api/v1/companies/10", "tenant-a", appToken, nil)
	detail = decodeData[apicompany.CompanyDetail](t, body)
	if detail.IsFavorite == nil || !*detail.IsFavorite {
		t.Fatalf("logged-in is_favorite=%v", detail.IsFavorite)
	}
}

func TestCompanyDetailNotFound(t *testing.T) {
	env := newEnv(t)
	response, _ := env.do(http.MethodGet, "/api/v1/companies/12", "tenant-a", "", nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("disabled company status=%d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/api/v1/companies/10", "tenant-b", "", nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant status=%d, want 404", response.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// 企业端资料
// ---------------------------------------------------------------------------

func TestCompanyProfileOwnerOnlyUpdate(t *testing.T) {
	env := newEnv(t)
	staff := env.token(1, "1102", consts.ScopeCompany)
	owner := env.token(1, "1101", consts.ScopeCompany)

	response, body := env.do(http.MethodGet, "/company/v1/profile", "tenant-a", staff, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("staff get profile status=%d env=%+v", response.StatusCode, body)
	}
	profile := decodeData[apicompany.CompanyProfile](t, body)
	if profile.ID != 10 || profile.AuthStatus != "approved" {
		t.Fatalf("profile=%+v", profile)
	}

	response, _ = env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", staff, g.Map{"short_name": "Nope"})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("staff patch status=%d, want 403", response.StatusCode)
	}

	response, body = env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", owner, g.Map{"short_name": "NewAcme", "scale": "500_999"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("owner patch status=%d env=%+v", response.StatusCode, body)
	}
	profile = decodeData[apicompany.CompanyProfile](t, body)
	if profile.ShortName != "NewAcme" || profile.Scale != "500_999" {
		t.Fatalf("profile=%+v", profile)
	}

	response, _ = env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", owner, g.Map{"city_code": "abc"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("bad city status=%d, want 422", response.StatusCode)
	}
}

func TestCompanyRenameTriggersReview(t *testing.T) {
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)

	_, body := env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", owner, g.Map{"name": "Acme 新名称"})
	if body.Code != 0 {
		t.Fatalf("rename env=%+v", body)
	}
	profile := decodeData[apicompany.CompanyProfile](t, body)
	if profile.Name != "Acme 新名称" {
		t.Fatalf("name=%q", profile.Name)
	}
	if profile.Status != "pending_review" || profile.AuthStatus != "pending_review" {
		t.Fatalf("status=%s auth=%s", profile.Status, profile.AuthStatus)
	}
	row := companyRow(t, env.db, 10)
	if got := row["status"].String(); got != "pending_review" {
		t.Fatalf("db status=%s", got)
	}
}

func TestCompanyProfileImagesReplace(t *testing.T) {
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)

	response, body := env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", owner, g.Map{
		"image_file_ids": []int64{502, 503},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	profile := decodeData[apicompany.CompanyProfile](t, body)
	if len(profile.Images) != 2 {
		t.Fatalf("images=%+v", profile.Images)
	}
	if profile.Images[0].FileID != 502 || profile.Images[0].Sort != 0 || profile.Images[1].FileID != 503 {
		t.Fatalf("images=%+v", profile.Images)
	}

	response, _ = env.do(http.MethodPatch, "/company/v1/profile", "tenant-a", owner, g.Map{
		"image_file_ids": []int64{9999},
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("missing file status=%d, want 422", response.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// 子账号
// ---------------------------------------------------------------------------

func TestCompanyMembersCRUD(t *testing.T) {
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)

	response, body := env.do(http.MethodGet, "/company/v1/members", "tenant-a", owner, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d env=%+v", response.StatusCode, body)
	}
	list := decodeData[apicompany.MemberListResult](t, body)
	if list.Total != 2 || !list.List[0].IsOwner {
		t.Fatalf("list=%+v", list)
	}
	if list.List[0].MobileMasked != "138****0001" {
		t.Fatalf("masked=%q", list.List[0].MobileMasked)
	}

	response, body = env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "new_staff", "mobile": "13800000011", "password": "company123", "realname": "新人",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d env=%+v", response.StatusCode, body)
	}
	created := decodeData[apicompany.Member](t, body)
	if created.ID == 0 || created.IsOwner || created.Username != "new_staff" {
		t.Fatalf("created=%+v", created)
	}

	response, _ = env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "new_staff", "mobile": "13800000012", "password": "company123",
	})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status=%d, want 409", response.StatusCode)
	}

	response, _ = env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "x", "mobile": "123", "password": "short",
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status=%d, want 422", response.StatusCode)
	}

	response, body = env.do(http.MethodPatch, "/company/v1/members/"+fmt.Sprint(created.ID), "tenant-a", owner, g.Map{"realname": "改名"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("patch status=%d env=%+v", response.StatusCode, body)
	}
	if updated := decodeData[apicompany.Member](t, body); updated.Realname != "改名" {
		t.Fatalf("updated=%+v", updated)
	}

	response, _ = env.do(http.MethodDelete, "/company/v1/members/"+fmt.Sprint(created.ID), "tenant-a", owner, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d, want 204", response.StatusCode)
	}

	response, _ = env.do(http.MethodDelete, "/company/v1/members/1101", "tenant-a", owner, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("disable owner status=%d, want 403", response.StatusCode)
	}
}

func TestCompanyMemberQuotaEnforced(t *testing.T) {
	metrics.Reset()
	t.Cleanup(metrics.Reset)
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)
	if _, err := env.db.Model("package").Unscoped().Ctx(context.Background()).Data(g.Map{"member_limit": 2}).Where("id", 1).Update(); err != nil {
		t.Fatalf("set member limit: %v", err)
	}

	response, body := env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "quota_staff", "mobile": "13800000021", "password": "company123", "realname": "配额员工",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("first member status=%d env=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "quota_staff2", "mobile": "13800000022", "password": "company123", "realname": "配额员工2",
	})
	assertQuotaExceeded(t, response, body)
	count, err := env.db.Model("company_user").Unscoped().Ctx(context.Background()).
		Where("tenant_id", 1).
		Where("company_id", 10).
		Where("is_owner", 0).
		Where("status", "active").
		Count()
	if err != nil {
		t.Fatalf("count members: %v", err)
	}
	if count != 2 {
		t.Fatalf("active sub accounts = %d, want 2", count)
	}
	text := metrics.Render()
	want := `package_quota_usage_ratio{tenant="tenant-a",resource="member"} 1.0000`
	if !strings.Contains(text, want) {
		t.Fatalf("render missing %q\n%s", want, text)
	}
}

func TestCompanyMemberReenableQuotaEnforced(t *testing.T) {
	metrics.Reset()
	t.Cleanup(metrics.Reset)
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)
	if _, err := env.db.Model("package").Unscoped().Ctx(context.Background()).Data(g.Map{"member_limit": 1}).Where("id", 1).Update(); err != nil {
		t.Fatalf("set member limit: %v", err)
	}

	response, body := env.do(http.MethodDelete, "/company/v1/members/1102", "tenant-a", owner, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("disable status=%d env=%+v", response.StatusCode, body)
	}
	response, body = env.do(http.MethodPost, "/company/v1/members", "tenant-a", owner, g.Map{
		"username": "seat_taker", "mobile": "13800000031", "password": "company123", "realname": "占位员工",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d env=%+v", response.StatusCode, body)
	}

	response, body = env.do(http.MethodPatch, "/company/v1/members/1102", "tenant-a", owner, g.Map{"status": "active"})
	assertQuotaExceeded(t, response, body)

	row, err := env.db.Model("company_user").Unscoped().Ctx(context.Background()).Where("id", 1102).One()
	if err != nil {
		t.Fatalf("load member: %v", err)
	}
	if row["status"].String() != consts.AccountStatusDisabled {
		t.Fatalf("member status=%q, want disabled", row["status"].String())
	}
}

func TestCompanyMemberNonOwnerForbidden(t *testing.T) {
	env := newEnv(t)
	staff := env.token(1, "1102", consts.ScopeCompany)
	response, _ := env.do(http.MethodGet, "/company/v1/members", "tenant-a", staff, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("staff list status=%d, want 403", response.StatusCode)
	}
}

func TestCompanyMemberResetPassword(t *testing.T) {
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)

	response, body := env.do(http.MethodPost, "/company/v1/members/1102/reset-password", "tenant-a", owner, g.Map{"password": "{{SECRET_newpass1}}"})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("reset status=%d env=%+v", response.StatusCode, body)
	}
	row, err := env.db.Model("company_user").Ctx(context.Background()).Where("id", 1102).One()
	if err != nil {
		t.Fatalf("load member: %v", err)
	}
	if row["token_version"].Int() != 2 {
		t.Fatalf("token_version=%d, want 2", row["token_version"].Int())
	}

	response, _ = env.do(http.MethodPost, "/company/v1/members/1101/reset-password", "tenant-a", owner, g.Map{"password": "{{SECRET_newpass1}}"})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("reset owner status=%d, want 403", response.StatusCode)
	}

	response, _ = env.do(http.MethodPost, "/company/v1/members/1102/reset-password", "tenant-a", owner, g.Map{"password": "short"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short password status=%d, want 422", response.StatusCode)
	}
}

func TestCompanyDashboard(t *testing.T) {
	env := newEnv(t)
	owner := env.token(1, "1101", consts.ScopeCompany)
	response, body := env.do(http.MethodGet, "/company/v1/dashboard", "tenant-a", owner, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	dashboard := decodeData[apicompany.Dashboard](t, body)
	if dashboard.RecruitingJobCount != 1 || dashboard.PendingApplyCount != 1 || dashboard.PendingInterviewCount != 1 {
		t.Fatalf("dashboard=%+v", dashboard)
	}
	if dashboard.UnreadMessageCount != 3 {
		t.Fatalf("unread=%d", dashboard.UnreadMessageCount)
	}
	if dashboard.Package == nil || dashboard.Package.Name != "标准版" {
		t.Fatalf("package=%+v", dashboard.Package)
	}
	if dashboard.Package.JobPostRemain == nil || *dashboard.Package.JobPostRemain != 7 {
		t.Fatalf("job_post_remain=%v", dashboard.Package.JobPostRemain)
	}
	if dashboard.Package.JobRefreshRemain != nil {
		t.Fatalf("job_refresh_remain=%v, want nil for unlimited", dashboard.Package.JobRefreshRemain)
	}
	if len(dashboard.Todos) != 4 {
		t.Fatalf("todos=%+v", dashboard.Todos)
	}
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

func TestAdminCompanyList(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	response, body := env.do(http.MethodGet, "/admin/v1/companies", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	result := decodeData[apicompany.AdminCompanyListResult](t, body)
	if result.Total != 3 || len(result.List) != 3 {
		t.Fatalf("result=%+v", result)
	}
	if result.Stats == nil || result.Stats.Total != 3 || result.Stats.Active != 1 || result.Stats.PendingReview != 1 {
		t.Fatalf("stats=%+v", result.Stats)
	}
	var acme *apicompany.AdminCompany
	for index := range result.List {
		if result.List[index].ID == 10 {
			acme = &result.List[index]
		}
	}
	if acme == nil {
		t.Fatalf("company 10 missing: %+v", result.List)
	}
	if acme.AuthStatus != "approved" || acme.LicenseNo == nil || *acme.LicenseNo != "91310115MA1K2AAAAA" {
		t.Fatalf("admin row=%+v", acme)
	}
	if acme.Owner == nil || acme.Owner.Username != "owner_a" || acme.Owner.MobileMasked != "138****0001" {
		t.Fatalf("owner=%+v", acme.Owner)
	}
	if acme.Package == nil || acme.Package.Name != "标准版" {
		t.Fatalf("package=%+v", acme.Package)
	}
	if acme.JobStats == nil || acme.JobStats.Total != 2 || acme.JobStats.Published != 1 {
		t.Fatalf("job_stats=%+v", acme.JobStats)
	}
}

func TestAdminCompanyDetailAndCrossTenant(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	response, body := env.do(http.MethodGet, "/admin/v1/companies/10", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	detail := decodeData[apicompany.AdminCompanyDetail](t, body)
	if detail.Profile.ID != 10 || detail.Auth.Status != "approved" {
		t.Fatalf("detail=%+v", detail)
	}
	if detail.Auth.CompanyType == nil || *detail.Auth.CompanyType != "limited" {
		t.Fatalf("company_type=%v", detail.Auth.CompanyType)
	}
	if detail.Auth.RegisteredCapitalCent == nil || *detail.Auth.RegisteredCapitalCent != 100000000 {
		t.Fatalf("capital=%v", detail.Auth.RegisteredCapitalCent)
	}
	if detail.Owner == nil || detail.Owner.ID != 1101 {
		t.Fatalf("owner=%+v", detail.Owner)
	}

	otherAdmin := env.token(2, "2", consts.ScopeAdmin)
	response, _ = env.do(http.MethodGet, "/admin/v1/companies/10", "tenant-b", otherAdmin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant status=%d, want 404", response.StatusCode)
	}
}

func TestAdminApproveAndReject(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/companies/11/approve", "tenant-a", admin, g.Map{"remark": "执照清晰"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("approve status=%d env=%+v", response.StatusCode, body)
	}
	if action := decodeData[apicompany.ActionResult](t, body); action.Status != "active" || action.AuthStatus != "approved" {
		t.Fatalf("action=%+v", action)
	}

	response, _ = env.do(http.MethodPost, "/admin/v1/companies/11/approve", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("re-approve status=%d, want 409", response.StatusCode)
	}

	response, _ = env.do(http.MethodPost, "/admin/v1/companies/10/reject", "tenant-a", admin, g.Map{"remark": ""})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("empty remark status=%d, want 422", response.StatusCode)
	}
}

func TestAdminBatchReview(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/company-reviews", "tenant-a", admin, g.Map{
		"action": "approve", "company_ids": []int64{11, 10}, "remark": "批量",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	result := decodeData[apicompany.BatchReviewResult](t, body)
	if result.Succeeded != 1 || result.Failed != 1 {
		t.Fatalf("result=%+v", result)
	}
	if !result.Results[0].OK || result.Results[1].OK {
		t.Fatalf("results=%+v", result.Results)
	}
	if result.Results[1].Code != consts.CodeConflict {
		t.Fatalf("failed code=%d, want %d", result.Results[1].Code, consts.CodeConflict)
	}

	response, _ = env.do(http.MethodPost, "/admin/v1/company-reviews", "tenant-a", admin, g.Map{"action": "reject", "company_ids": []int64{12}})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reject without remark status=%d, want 422", response.StatusCode)
	}
}

func TestAdminUpdateCompanyStatus(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPatch, "/admin/v1/companies/10", "tenant-a", admin, g.Map{"status": "disabled", "remark": "违规"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	action := decodeData[apicompany.ActionResult](t, body)
	if action.Status != "disabled" || action.AuthStatus != "approved" {
		t.Fatalf("action=%+v", action)
	}
	row := companyRow(t, env.db, 10)
	if row["admin_remark"].String() != "违规" {
		t.Fatalf("admin_remark=%q", row["admin_remark"].String())
	}

	response, _ = env.do(http.MethodPatch, "/admin/v1/companies/11", "tenant-a", admin, g.Map{"status": "disabled"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("pending company status=%d, want 409", response.StatusCode)
	}

	response, _ = env.do(http.MethodPatch, "/admin/v1/companies/10", "tenant-a", admin, g.Map{"status": "bogus"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status=%d, want 422", response.StatusCode)
	}
}
