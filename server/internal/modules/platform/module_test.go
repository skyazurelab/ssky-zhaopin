package platform_test

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"recruit/server/internal/testkit/dbtest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"

	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "platform-test-secret"

type testEnv struct {
	t    *testing.T
	base string
	db   gdb.DB
}

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type tenantDTO struct {
	ID                 int64   `json:"id"`
	Code               string  `json:"code"`
	Name               string  `json:"name"`
	Status             string  `json:"status"`
	Remark             *string `json:"remark"`
	PackageID          *int64  `json:"package_id"`
	PackageName        *string `json:"package_name"`
	SubscriptionStatus *string `json:"subscription_status"`
	PrimaryDomain      *string `json:"primary_domain"`
	DomainCount        int     `json:"domain_count"`
	AdminCount         int     `json:"admin_count"`
	DisabledReason     *string `json:"disabled_reason"`
}

type tenantPage struct {
	List     []tenantDTO `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type initialAdmin struct {
	Username        string  `json:"username"`
	Phone           string  `json:"phone"`
	InitialPassword *string `json:"initial_password"`
}

type tenantCreateResult struct {
	tenantDTO
	DefaultHost  string        `json:"default_host"`
	InitialAdmin *initialAdmin `json:"initial_admin"`
}

type tenantAction struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

type dnsRecord struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type domainDTO struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	Host          string     `json:"host"`
	Type          string     `json:"type"`
	Status        string     `json:"status"`
	IsPrimary     bool       `json:"is_primary"`
	DNSRecord     *dnsRecord `json:"dns_record"`
	LastError     *string    `json:"last_error"`
	LastCheckedAt *string    `json:"last_checked_at"`
}

type domainList struct {
	List []domainDTO `json:"list"`
}

type packageQuota struct {
	JobPostLimit    *int `json:"job_post_limit"`
	ResumeViewLimit *int `json:"resume_view_limit"`
	BoostCount      *int `json:"boost_count"`
	MemberLimit     *int `json:"member_limit"`
}

type packageDTO struct {
	ID           int64        `json:"id"`
	Code         string       `json:"code"`
	Name         string       `json:"name"`
	DurationDays int          `json:"duration_days"`
	PriceCent    int64        `json:"price_cent"`
	Quota        packageQuota `json:"quota"`
	Features     []string     `json:"features"`
	Recommended  bool         `json:"recommended"`
	Status       string       `json:"status"`
	TenantCount  int          `json:"tenant_count"`
}

type packagePage struct {
	List  []packageDTO `json:"list"`
	Total int          `json:"total"`
}

type quotaItem struct {
	Resource  string `json:"resource"`
	Limit     *int64 `json:"limit"`
	Used      int64  `json:"used"`
	Remaining *int64 `json:"remaining"`
}

type quotaList struct {
	List []quotaItem `json:"list"`
}

type subscriptionDTO struct {
	ID           int64   `json:"id"`
	TenantID     int64   `json:"tenant_id"`
	PackageID    int64   `json:"package_id"`
	PackageName  string  `json:"package_name"`
	Status       string  `json:"status"`
	Source       string  `json:"source"`
	StartAt      string  `json:"start_at"`
	EndAt        string  `json:"end_at"`
	DurationDays int     `json:"duration_days"`
	AmountCent   *int64  `json:"amount_cent"`
	Remark       *string `json:"remark"`
}

type subscriptionPage struct {
	List  []subscriptionDTO `json:"list"`
	Total int               `json:"total"`
}

type subscriptionAction struct {
	ID      int64   `json:"id"`
	Status  string  `json:"status"`
	EndedAt *string `json:"ended_at"`
}

type wechatAccount struct {
	AppID           *string `json:"app_id"`
	AppSecretMasked *string `json:"app_secret_masked"`
	VerifiedAt      *string `json:"verified_at"`
	UnionIDReady    bool    `json:"unionid_ready"`
	LastError       *string `json:"last_error"`
}

type wechatConfig struct {
	TenantID        int64          `json:"tenant_id"`
	OfficialAccount *wechatAccount `json:"official_account"`
	MiniProgram     *wechatAccount `json:"mini_program"`
}

type wechatVerifyItem struct {
	OK           bool    `json:"ok"`
	UnionIDReady bool    `json:"unionid_ready"`
	Error        *string `json:"error"`
}

type wechatVerifyResult struct {
	OfficialAccount wechatVerifyItem `json:"official_account"`
	MiniProgram     wechatVerifyItem `json:"mini_program"`
}

type operatorSummary struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

type impersonationDTO struct {
	ID         string          `json:"id"`
	TenantID   int64           `json:"tenant_id"`
	TenantName string          `json:"tenant_name"`
	Operator   operatorSummary `json:"operator"`
	Target     string          `json:"target"`
	Status     string          `json:"status"`
	Reason     string          `json:"reason"`
	ExpiresAt  string          `json:"expires_at"`
}

type impersonationCreateResult struct {
	impersonationDTO
	Ticket   string `json:"ticket"`
	LoginURL string `json:"login_url"`
}

type impersonationPage struct {
	List  []impersonationDTO `json:"list"`
	Total int                `json:"total"`
}

type auditLogDTO struct {
	ID         int64            `json:"id"`
	Operator   *operatorSummary `json:"operator"`
	Action     string           `json:"action"`
	TargetType string           `json:"target_type"`
	TargetID   *string          `json:"target_id"`
	Detail     map[string]any   `json:"detail"`
	IP         *string          `json:"ip"`
}

type auditPage struct {
	List  []auditLogDTO `json:"list"`
	Total int           `json:"total"`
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
	t.Setenv("RECRUIT_SECRET_KEY", "platform-secret-key")

	oldAdapter := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`platform:
  baseDomain: example.com
  domainVerifyMock: true
`)
	if err != nil {
		t.Fatalf("config adapter: %v", err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(oldAdapter) })

	db := dbtest.Open(t)
	seedSchema(t, db)
	seedFixtures(t, db)
	testkit.SeedAdminPermission(t, db)
	seedPlatformAdmin(t, db)
	dbtest.SyncIdentity(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("platform-test-" + trace.New())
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
	return &testEnv{t: t, base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()), db: db}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	ddls := []string{
		`CREATE TABLE tenant (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			short_name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			package_id INTEGER NOT NULL DEFAULT 0,
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			contact_email TEXT NOT NULL DEFAULT '',
			primary_domain TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			disabled_reason TEXT NOT NULL DEFAULT '',
			trial_ends_at DATETIME NULL,
			expires_at DATETIME NULL,
			grace_until DATETIME NULL,
			timezone TEXT NOT NULL DEFAULT 'Asia/Shanghai',
			locale TEXT NOT NULL DEFAULT 'zh-CN',
			logo_url TEXT NOT NULL DEFAULT '',
			theme_color TEXT NOT NULL DEFAULT '#1677ff',
			deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_tenant_code ON tenant (code)`,
		`CREATE TABLE tenant_domain (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			host TEXT NOT NULL DEFAULT '',
			type TEXT NOT NULL DEFAULT 'custom',
			is_primary INTEGER NOT NULL DEFAULT 0,
			verify_token TEXT NOT NULL DEFAULT '',
			verified_at DATETIME NULL,
			ssl_status TEXT NOT NULL DEFAULT 'pending',
			status TEXT NOT NULL DEFAULT 'pending',
			last_error TEXT NOT NULL DEFAULT '',
			last_checked_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_domain_host ON tenant_domain (host)`,
		`CREATE TABLE tenant_quota (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resource TEXT NOT NULL DEFAULT '',
			limit_value INTEGER NOT NULL DEFAULT 0,
			used_value INTEGER NOT NULL DEFAULT 0,
			period TEXT NOT NULL DEFAULT 'total',
			reset_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_quota ON tenant_quota (tenant_id, resource)`,
		`CREATE TABLE tenant_subscription (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			start_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			end_at DATETIME NULL,
			grace_until DATETIME NULL,
			auto_renew INTEGER NOT NULL DEFAULT 0,
			source_order_id TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL DEFAULT 'system',
			duration_days INTEGER NOT NULL DEFAULT 0,
			amount_cent INTEGER NOT NULL DEFAULT 0,
			remark TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE tenant_wechat (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			channel TEXT NOT NULL DEFAULT '',
			appid TEXT NOT NULL DEFAULT '',
			appsecret_enc TEXT NOT NULL DEFAULT '',
			token TEXT NOT NULL DEFAULT '',
			aes_key_enc TEXT NOT NULL DEFAULT '',
			mch_id TEXT NOT NULL DEFAULT '',
			mch_key_enc TEXT NOT NULL DEFAULT '',
			cert_path TEXT NOT NULL DEFAULT '',
			template_ids_json TEXT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			open_platform_appid TEXT NOT NULL DEFAULT '',
			unionid_ready INTEGER NOT NULL DEFAULT 0,
			key_version INTEGER NOT NULL DEFAULT 1,
			verified_at DATETIME NULL,
			last_error TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_wechat_appid ON tenant_wechat (appid)`,
		`CREATE UNIQUE INDEX uk_wechat_channel ON tenant_wechat (tenant_id, channel)`,
		`CREATE TABLE platform_impersonation_log (
			id TEXT PRIMARY KEY,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			tenant_name TEXT NOT NULL DEFAULT '',
			platform_admin_id INTEGER NOT NULL DEFAULT 0,
			platform_admin_name TEXT NOT NULL DEFAULT '',
			ticket_id TEXT NOT NULL DEFAULT '',
			scope TEXT NOT NULL DEFAULT 'readonly',
			target TEXT NOT NULL DEFAULT 'admin',
			status TEXT NOT NULL DEFAULT 'issued',
			reason TEXT NOT NULL DEFAULT '',
			started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME NULL,
			ended_at DATETIME NULL,
			duration_sec INTEGER NOT NULL DEFAULT 0,
			ip TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			modules TEXT NULL,
			write_actions TEXT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_imp_ticket ON platform_impersonation_log (ticket_id)`,
		`CREATE TABLE platform_audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			operator_id INTEGER NOT NULL DEFAULT 0,
			operator_name TEXT NOT NULL DEFAULT '',
			action TEXT NOT NULL DEFAULT '',
			target_type TEXT NOT NULL DEFAULT '',
			target_id TEXT NOT NULL DEFAULT '',
			detail_json TEXT NULL,
			ip TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '',
			code TEXT NOT NULL DEFAULT '',
			price_cent INTEGER NOT NULL DEFAULT 0,
			duration_days INTEGER NOT NULL DEFAULT 30,
			job_post_limit INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			description TEXT NULL,
			status TEXT NOT NULL DEFAULT 'enabled',
			sort INTEGER NOT NULL DEFAULT 0,
			original_price_cent INTEGER NOT NULL DEFAULT 0,
			features TEXT NULL,
			is_recommended INTEGER NOT NULL DEFAULT 0,
			boost_count INTEGER NOT NULL DEFAULT 0,
			member_limit INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_package_code ON package (code)`,
		`CREATE TABLE dict_item (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			dict_key TEXT NOT NULL DEFAULT '',
			code TEXT NOT NULL DEFAULT '',
			label TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			value_type TEXT NOT NULL DEFAULT 'string',
			extra_json TEXT NULL,
			is_system INTEGER NOT NULL DEFAULT 1,
			remark TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_dict_item ON dict_item (tenant_id, dict_key, code)`,
	}
	dbtest.ApplySchema(t, db, ddls...)
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	rows := []struct {
		table string
		data  g.Map
	}{
		{"package", g.Map{"id": 3, "name": "标准版 30 天", "code": "standard_30", "price_cent": 9900, "duration_days": 30, "job_post_limit": 20, "resume_view_limit": 200, "boost_count": 3, "member_limit": 5, "features": `["20 个在招职位"]`, "is_recommended": 1, "status": "enabled", "sort": 1}},
		{"package", g.Map{"id": 4, "name": "专业版 90 天", "code": "pro_90", "price_cent": 25900, "duration_days": 90, "job_post_limit": 60, "resume_view_limit": 800, "boost_count": 12, "member_limit": 15, "status": "enabled", "sort": 2}},
		{"tenant", g.Map{"id": 1, "code": "tenant-a", "name": "甲招聘", "status": "active", "package_id": 3, "contact_name": "张三", "contact_mobile": "13800000001", "primary_domain": "tenant-a.example.com", "remark": "老客户"}},
		{"tenant", g.Map{"id": 2, "code": "tenant-b", "name": "乙招聘", "status": "active", "package_id": 4, "contact_name": "李四", "contact_mobile": "13800000002", "primary_domain": "tenant-b.example.com"}},
		{"tenant_subscription", g.Map{"id": 1, "tenant_id": 1, "package_id": 3, "status": "active", "start_at": "2026-01-01 00:00:00", "end_at": "2027-01-01 00:00:00", "source": "system", "duration_days": 30}},
		{"tenant_subscription", g.Map{"id": 2, "tenant_id": 2, "package_id": 4, "status": "active", "start_at": "2026-01-01 00:00:00", "end_at": "2027-04-01 00:00:00", "source": "system", "duration_days": 90}},
		{"tenant_quota", g.Map{"tenant_id": 1, "resource": "job_post", "limit_value": 20, "used_value": 4, "period": "total"}},
		{"tenant_quota", g.Map{"tenant_id": 1, "resource": "resume_view", "limit_value": 200, "used_value": 10, "period": "total"}},
		{"tenant_quota", g.Map{"tenant_id": 1, "resource": "boost", "limit_value": 3, "used_value": 0, "period": "total"}},
		{"tenant_quota", g.Map{"tenant_id": 1, "resource": "member", "limit_value": 5, "used_value": 1, "period": "total"}},
		{"tenant_quota", g.Map{"tenant_id": 1, "resource": "storage_mb", "limit_value": 0, "used_value": 0, "period": "total"}},
		{"tenant_domain", g.Map{"id": 1, "tenant_id": 1, "host": "tenant-a.example.com", "type": "subdomain", "is_primary": 1, "status": "verified", "verified_at": "2026-01-01 00:00:00", "ssl_status": "issued"}},
		{"tenant_wechat", g.Map{"tenant_id": 1, "channel": "mp", "appid": "wxmp0", "token": "tk-webhook", "status": "pending"}},
	}
	for _, row := range rows {
		if _, err := db.Model(row.table).Ctx(ctx).Unscoped().Data(row.data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", row.table, err)
		}
	}
}

func seedPlatformAdmin(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.Model("admin_role").Ctx(ctx).Data(g.Map{
		"id": 900, "tenant_id": 0, "name": "平台运营", "code": "platform_admin",
		"is_system": 1, "permission_json": `["*"]`, "status": "enabled",
	}).Insert(); err != nil {
		t.Fatalf("seed platform role: %v", err)
	}
	if _, err := db.Model("admin_user").Ctx(ctx).Data(g.Map{
		"id": 100, "tenant_id": 0, "role_id": 900, "username": "platform", "password_hash": "",
		"name": "平台运营", "phone": "13900000000", "status": "active",
	}).Insert(); err != nil {
		t.Fatalf("seed platform admin: %v", err)
	}
}
func (e *testEnv) token(subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(1, subject, scope, "jti-"+trace.New(), 0, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

func (e *testEnv) platformToken() string { return e.token("100", consts.ScopePlatform) }

func (e *testEnv) do(method, path, token string, body any) (*http.Response, envelope) {
	return e.doH(method, path, token, body, nil)
}

func (e *testEnv) doH(method, path, token string, body any, headers map[string]string) (*http.Response, envelope) {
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
	req.Header.Set("X-Tenant", "tenant-a")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &env)
	}
	return res, env
}

func (e *testEnv) doRaw(method, path, token string, body []byte) (int, string, string) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, e.base+path, reader)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Tenant", "tenant-a")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	return res.StatusCode, res.Header.Get("Content-Type"), string(raw)
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if len(env.Data) == 0 {
		t.Fatalf("empty data, code=%d msg=%s", env.Code, env.Msg)
	}
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data: %v raw=%s", err, env.Data)
	}
	return value
}

func TestTenantLifecycle(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodGet, "/platform/v1/tenants", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d msg=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[tenantPage](t, env)
	if page.Total != 2 || len(page.List) != 2 || page.List[0].ID != 2 {
		t.Fatalf("unexpected tenant page %+v", page)
	}
	if page.List[0].PackageName == nil || *page.List[0].PackageName != "专业版 90 天" {
		t.Fatalf("package name = %+v", page.List[0].PackageName)
	}

	res, env = e.do(http.MethodPost, "/platform/v1/tenants", token, map[string]any{
		"name":          "丙招聘",
		"code":          "tenant-c",
		"contact_name":  "王五",
		"contact_phone": "13800000003",
		"admin_name":    "管理员丙",
		"admin_phone":   "13800000003",
		"package_id":    3,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d code=%d msg=%s", res.StatusCode, env.Code, env.Msg)
	}
	created := decodeData[tenantCreateResult](t, env)
	if created.Code != "tenant-c" || created.Status != "active" || created.DefaultHost != "tenant-c.example.com" {
		t.Fatalf("unexpected created tenant %+v", created)
	}
	if created.InitialAdmin == nil || created.InitialAdmin.InitialPassword == nil || *created.InitialAdmin.InitialPassword == "" {
		t.Fatalf("initial password missing %+v", created.InitialAdmin)
	}
	if created.AdminCount != 1 || created.DomainCount != 1 {
		t.Fatalf("counts admin=%d domain=%d", created.AdminCount, created.DomainCount)
	}
	if created.PrimaryDomain == nil || *created.PrimaryDomain != "tenant-c.example.com" {
		t.Fatalf("primary domain = %+v", created.PrimaryDomain)
	}

	dictCount, err := e.db.Model("dict_item").Ctx(context.Background()).
		Where("tenant_id", created.ID).
		Count()
	if err != nil {
		t.Fatalf("count dict_item: %v", err)
	}
	if dictCount < 10 {
		t.Fatalf("expected at least 10 default dict items, got %d", dictCount)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants", token, map[string]any{
		"name": "重复编码", "code": "tenant-c", "admin_name": "管理员丁", "admin_phone": "13800000004", "package_id": 3,
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate code should 409, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants", token, map[string]any{
		"name": "短编码", "code": "ab", "admin_name": "管理员戊", "admin_phone": "13800000005", "package_id": 3,
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid code should 422, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodGet, fmt.Sprintf("/platform/v1/tenants/%d", created.ID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get status=%d msg=%s", res.StatusCode, env.Msg)
	}
	detail := decodeData[tenantDTO](t, env)
	if detail.Code != "tenant-c" {
		t.Fatalf("detail code = %s", detail.Code)
	}

	res, env = e.do(http.MethodPatch, fmt.Sprintf("/platform/v1/tenants/%d", created.ID), token, map[string]any{
		"name":   "丙招聘科技",
		"remark": "重点客户",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch status=%d msg=%s", res.StatusCode, env.Msg)
	}
	patched := decodeData[tenantDTO](t, env)
	if patched.Name != "丙招聘科技" || patched.Remark == nil || *patched.Remark != "重点客户" {
		t.Fatalf("patched tenant %+v", patched)
	}

	res, env = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/tenants/%d/disable", created.ID), token, map[string]any{"reason": "欠费停用"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("disable status=%d msg=%s", res.StatusCode, env.Msg)
	}
	if action := decodeData[tenantAction](t, env); action.Status != "disabled" {
		t.Fatalf("disable action %+v", action)
	}
	res, _ = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/tenants/%d/disable", created.ID), token, map[string]any{"reason": "再次停用"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("disable twice should 409, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/tenants/%d/enable", created.ID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("enable status=%d msg=%s", res.StatusCode, env.Msg)
	}
	if action := decodeData[tenantAction](t, env); action.Status != "active" {
		t.Fatalf("enable action %+v", action)
	}

	if _, err := e.db.Model("tenant").Ctx(context.Background()).Data(g.Map{"status": "archived"}).Where("id", 2).Update(); err != nil {
		t.Fatalf("archive tenant: %v", err)
	}
	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/2/disable", token, map[string]any{"reason": "归档停用"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("archived disable should 409, got %d", res.StatusCode)
	}
}

func TestDomainBindVerifyPrimary(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodPost, "/platform/v1/tenants/1/domains", token, map[string]any{"host": "Career.Acme.com"})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("bind status=%d msg=%s", res.StatusCode, env.Msg)
	}
	custom := decodeData[domainDTO](t, env)
	if custom.Host != "career.acme.com" || custom.Type != "custom" || custom.Status != "pending" {
		t.Fatalf("unexpected domain %+v", custom)
	}
	if custom.DNSRecord == nil || custom.DNSRecord.Type != "TXT" ||
		custom.DNSRecord.Name != "_recruit-verify.career.acme.com" ||
		!strings.HasPrefix(custom.DNSRecord.Value, "recruit-verify=") {
		t.Fatalf("dns record = %+v", custom.DNSRecord)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/1/domains", token, map[string]any{"host": "career.acme.com"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate host should 409, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/1/domains", token, map[string]any{"host": "bad host"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid host should 422, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/999/domains", token, map[string]any{"host": "x.acme.com"})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing tenant should 404, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/domains/%d/verify", custom.ID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("verify status=%d msg=%s", res.StatusCode, env.Msg)
	}
	verified := decodeData[domainDTO](t, env)
	if verified.Status != "verified" || verified.LastCheckedAt == nil {
		t.Fatalf("verify result %+v", verified)
	}

	res, _ = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/domains/%d/set-primary", custom.ID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("set primary status=%d", res.StatusCode)
	}
	res, env = e.do(http.MethodGet, "/platform/v1/tenants/1", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("tenant status=%d", res.StatusCode)
	}
	tenant := decodeData[tenantDTO](t, env)
	if tenant.PrimaryDomain == nil || *tenant.PrimaryDomain != "career.acme.com" {
		t.Fatalf("primary domain = %+v", tenant.PrimaryDomain)
	}

	res, _ = e.do(http.MethodDelete, fmt.Sprintf("/platform/v1/domains/%d", custom.ID), token, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("delete primary should 409, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodPost, "/platform/v1/tenants/1/domains", token, map[string]any{"host": "hr.example.com"})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("bind subdomain status=%d msg=%s", res.StatusCode, env.Msg)
	}
	sub := decodeData[domainDTO](t, env)
	if sub.Type != "subdomain" || sub.Status != "verified" {
		t.Fatalf("subdomain %+v", sub)
	}

	res, _ = e.do(http.MethodDelete, fmt.Sprintf("/platform/v1/domains/%d", sub.ID), token, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete subdomain should 204, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodGet, "/platform/v1/tenants/1/domains", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list domains status=%d", res.StatusCode)
	}
	list := decodeData[domainList](t, env)
	if len(list.List) != 2 {
		t.Fatalf("domain list len=%d", len(list.List))
	}
}

func TestPackageCRUD(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodGet, "/platform/v1/packages", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d msg=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[packagePage](t, env)
	if page.Total != 2 || len(page.List) != 2 {
		t.Fatalf("package page %+v", page)
	}
	if page.List[0].ID != 3 || page.List[0].TenantCount != 1 {
		t.Fatalf("package 3 tenant_count = %d", page.List[0].TenantCount)
	}

	res, env = e.do(http.MethodPost, "/platform/v1/packages", token, map[string]any{
		"code":          "trial_14",
		"name":          "试用版",
		"duration_days": 14,
		"price_cent":    0,
		"features":      []string{"14 天全功能"},
		"quota":         map[string]any{"job_post_limit": 5, "resume_view_limit": 20},
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create package status=%d msg=%s", res.StatusCode, env.Msg)
	}
	created := decodeData[packageDTO](t, env)
	if created.Code != "trial_14" || created.Status != "enabled" || len(created.Features) != 1 {
		t.Fatalf("created package %+v", created)
	}
	if created.Quota.JobPostLimit == nil || *created.Quota.JobPostLimit != 5 {
		t.Fatalf("created quota %+v", created.Quota)
	}

	res, env = e.do(http.MethodPatch, fmt.Sprintf("/platform/v1/packages/%d", created.ID), token, map[string]any{
		"price_cent": 19900,
		"status":     "disabled",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch package status=%d msg=%s", res.StatusCode, env.Msg)
	}
	patched := decodeData[packageDTO](t, env)
	if patched.PriceCent != 19900 || patched.Status != "disabled" {
		t.Fatalf("patched package %+v", patched)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/packages", token, map[string]any{
		"code": "standard_30", "name": "重复套餐", "duration_days": 30, "price_cent": 100,
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate package code should 409, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodGet, "/platform/v1/packages?status=disabled", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("filter status=%d", res.StatusCode)
	}
	if filtered := decodeData[packagePage](t, env); filtered.Total != 1 {
		t.Fatalf("disabled total = %d", filtered.Total)
	}

	res, _ = e.do(http.MethodGet, "/platform/v1/packages/999", token, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing package should 404, got %d", res.StatusCode)
	}
}

func TestQuotaOverrideAndAdd(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodGet, "/platform/v1/tenants/1/quotas", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("quotas status=%d msg=%s", res.StatusCode, env.Msg)
	}
	list := decodeData[quotaList](t, env)
	if len(list.List) != 5 {
		t.Fatalf("quota list len=%d", len(list.List))
	}
	if list.List[0].Resource != "job_post" || list.List[0].Limit == nil || *list.List[0].Limit != 20 ||
		list.List[0].Used != 4 || list.List[0].Remaining == nil || *list.List[0].Remaining != 16 {
		t.Fatalf("first quota %+v", list.List[0])
	}

	res, env = e.do(http.MethodPatch, "/platform/v1/tenants/1/quotas", token, map[string]any{
		"mode":   "override",
		"items":  []map[string]any{{"resource": "job_post", "limit": 50}, {"resource": "resume_view", "limit": 100}},
		"reason": "商务追加",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("override status=%d msg=%s", res.StatusCode, env.Msg)
	}
	overridden := decodeData[quotaList](t, env)
	if overridden.List[0].Limit == nil || *overridden.List[0].Limit != 50 {
		t.Fatalf("override job_post %+v", overridden.List[0])
	}

	res, env = e.do(http.MethodPatch, "/platform/v1/tenants/1/quotas", token, map[string]any{
		"mode":  "add",
		"items": []map[string]any{{"resource": "job_post", "limit": 10}},
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("add status=%d msg=%s", res.StatusCode, env.Msg)
	}
	added := decodeData[quotaList](t, env)
	if added.List[0].Limit == nil || *added.List[0].Limit != 60 {
		t.Fatalf("add job_post %+v", added.List[0])
	}

	res, env = e.do(http.MethodPatch, "/platform/v1/tenants/1/quotas", token, map[string]any{
		"mode":  "add",
		"items": []map[string]any{{"resource": "storage_mb", "limit": 100}},
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("add unlimited status=%d msg=%s", res.StatusCode, env.Msg)
	}
	unlimited := decodeData[quotaList](t, env)
	if unlimited.List[4].Resource != "storage_mb" || unlimited.List[4].Limit != nil || unlimited.List[4].Remaining != nil {
		t.Fatalf("unlimited quota %+v", unlimited.List[4])
	}

	res, _ = e.do(http.MethodPatch, "/platform/v1/tenants/1/quotas", token, map[string]any{
		"mode":  "override",
		"items": []map[string]any{{"resource": "unknown", "limit": 1}},
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("unknown resource should 422, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodPatch, "/platform/v1/tenants/1/quotas", token, map[string]any{
		"mode":  "reset",
		"items": []map[string]any{{"resource": "job_post", "limit": 1}},
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid mode should 422, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodGet, "/platform/v1/tenants/999/quotas", token, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing tenant should 404, got %d", res.StatusCode)
	}
}
func TestSubscriptionGrantAndCancel(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodGet, "/platform/v1/tenants/1/subscriptions", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d msg=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[subscriptionPage](t, env)
	if page.Total != 1 || page.List[0].Status != "active" || page.List[0].Source != "system" {
		t.Fatalf("subscription page %+v", page)
	}
	previousEnd := page.List[0].EndAt

	res, env = e.do(http.MethodPost, "/platform/v1/tenants/1/subscriptions", token, map[string]any{
		"package_id": 4,
		"remark":     "手工续费",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("grant status=%d code=%d msg=%s", res.StatusCode, env.Code, env.Msg)
	}
	granted := decodeData[subscriptionDTO](t, env)
	if granted.PackageID != 4 || granted.DurationDays != 90 || granted.Source != "grant" {
		t.Fatalf("granted subscription %+v", granted)
	}
	if granted.StartAt != previousEnd {
		t.Fatalf("grant should continue from previous end: start=%s previous=%s", granted.StartAt, previousEnd)
	}
	if granted.Remark == nil || *granted.Remark != "手工续费" {
		t.Fatalf("grant remark %+v", granted.Remark)
	}

	res, env = e.do(http.MethodGet, "/platform/v1/tenants/1/quotas", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("quotas status=%d", res.StatusCode)
	}
	quotas := decodeData[quotaList](t, env)
	if quotas.List[0].Limit == nil || *quotas.List[0].Limit != 60 {
		t.Fatalf("quota not reset by package: %+v", quotas.List[0])
	}

	res, env = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/subscriptions/%d/cancel", granted.ID), token, map[string]any{"reason": "客户退订"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("cancel status=%d msg=%s", res.StatusCode, env.Msg)
	}
	action := decodeData[subscriptionAction](t, env)
	if action.Status != "cancelled" || action.EndedAt == nil {
		t.Fatalf("cancel action %+v", action)
	}

	res, _ = e.do(http.MethodPost, fmt.Sprintf("/platform/v1/subscriptions/%d/cancel", granted.ID), token, map[string]any{"reason": "再次取消"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("cancel twice should 409, got %d", res.StatusCode)
	}

	if _, err := e.db.Model("tenant").Ctx(context.Background()).Data(g.Map{"status": "archived"}).Where("id", 2).Update(); err != nil {
		t.Fatalf("archive tenant: %v", err)
	}
	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/2/subscriptions", token, map[string]any{"package_id": 3})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("grant on archived tenant should 409, got %d", res.StatusCode)
	}
}

func TestWechatConfigMaskAndVerify(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodPut, "/platform/v1/tenants/1/wechat", token, map[string]any{
		"official_account": map[string]any{"app_id": "wxmp1", "app_secret": "sec-mp-plain-123", "token": "tk1"},
		"mini_program":     map[string]any{"app_id": "wxmini1", "app_secret": "sec-mini-plain-456", "token": "tk2"},
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("put wechat status=%d msg=%s", res.StatusCode, env.Msg)
	}
	config := decodeData[wechatConfig](t, env)
	if config.OfficialAccount == nil || config.OfficialAccount.AppID == nil || *config.OfficialAccount.AppID != "wxmp1" {
		t.Fatalf("official account %+v", config.OfficialAccount)
	}
	if config.OfficialAccount.AppSecretMasked == nil || *config.OfficialAccount.AppSecretMasked != "sec-****-123" {
		t.Fatalf("masked secret = %+v", config.OfficialAccount.AppSecretMasked)
	}
	if config.MiniProgram == nil || *config.MiniProgram.AppSecretMasked != "sec-****-456" {
		t.Fatalf("mini masked = %+v", config.MiniProgram)
	}
	if config.OfficialAccount.UnionIDReady || config.MiniProgram.UnionIDReady {
		t.Fatalf("unionid should be false before verify")
	}

	status, _, raw := e.doRaw(http.MethodGet, "/platform/v1/tenants/1/wechat", token, nil)
	if status != http.StatusOK {
		t.Fatalf("get wechat status=%d", status)
	}
	if strings.Contains(raw, "sec-mp-plain-123") || strings.Contains(raw, "sec-mini-plain-456") {
		t.Fatalf("plaintext secret leaked: %s", raw)
	}

	res, env = e.do(http.MethodPost, "/platform/v1/tenants/1/wechat/verify", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("verify status=%d msg=%s", res.StatusCode, env.Msg)
	}
	verified := decodeData[wechatVerifyResult](t, env)
	if !verified.OfficialAccount.OK || !verified.MiniProgram.OK {
		t.Fatalf("verify result %+v", verified)
	}
	if !verified.OfficialAccount.UnionIDReady || !verified.MiniProgram.UnionIDReady {
		t.Fatalf("unionid should be true after verify")
	}

	res, env = e.do(http.MethodGet, "/platform/v1/tenants/1/wechat", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get after verify status=%d", res.StatusCode)
	}
	afterVerify := decodeData[wechatConfig](t, env)
	if !afterVerify.OfficialAccount.UnionIDReady || afterVerify.OfficialAccount.VerifiedAt == nil {
		t.Fatalf("verified state %+v", afterVerify.OfficialAccount)
	}

	res, _ = e.do(http.MethodPut, "/platform/v1/tenants/2/wechat", token, map[string]any{
		"official_account": map[string]any{"app_id": "wxmp1", "app_secret": "other"},
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate appid should 422, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodPut, "/platform/v1/tenants/1/wechat", token, map[string]any{
		"official_account": map[string]any{"app_secret": "no-appid"},
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("missing appid should 422, got %d", res.StatusCode)
	}
}

func TestImpersonationIssueListRevoke(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodPost, "/platform/v1/tenants/1/impersonations", token, map[string]any{
		"reason": "协助排查职位审核",
		"target": "admin",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("issue status=%d code=%d msg=%s", res.StatusCode, env.Code, env.Msg)
	}
	issued := decodeData[impersonationCreateResult](t, env)
	if issued.ID == "" || !strings.HasPrefix(issued.Ticket, "imp_") {
		t.Fatalf("issued %+v", issued)
	}
	if !strings.Contains(issued.LoginURL, "/admin/v1/auth/impersonate?ticket="+issued.Ticket) {
		t.Fatalf("login url = %s", issued.LoginURL)
	}
	if issued.Status != "issued" || issued.Operator.ID != 100 || issued.Operator.Nickname != "平台运营" {
		t.Fatalf("issued operator/status %+v", issued)
	}

	res, env = e.do(http.MethodPost, "/platform/v1/tenants/1/impersonations", token, map[string]any{
		"reason": "协助企业端操作",
		"target": "company",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("issue company status=%d msg=%s", res.StatusCode, env.Msg)
	}
	companyTicket := decodeData[impersonationCreateResult](t, env)
	if !strings.Contains(companyTicket.LoginURL, "/company/v1/auth/impersonate?ticket=") {
		t.Fatalf("company login url = %s", companyTicket.LoginURL)
	}

	res, _ = e.do(http.MethodPost, "/platform/v1/tenants/1/impersonations", token, map[string]any{
		"reason": "非法目标", "target": "app",
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid target should 422, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodGet, "/platform/v1/impersonations?tenant_id=1", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d msg=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[impersonationPage](t, env)
	if page.Total != 2 || len(page.List) != 2 || page.List[0].Status != "issued" {
		t.Fatalf("impersonation page %+v", page)
	}

	res, _ = e.do(http.MethodDelete, "/platform/v1/impersonations/"+issued.ID, token, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke status=%d", res.StatusCode)
	}
	res, _ = e.do(http.MethodDelete, "/platform/v1/impersonations/"+issued.ID, token, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("revoke twice should 409, got %d", res.StatusCode)
	}

	if _, err := e.db.Model("platform_impersonation_log").Ctx(context.Background()).
		Data(g.Map{"expires_at": "2020-01-01 00:00:00"}).Where("id", companyTicket.ID).Update(); err != nil {
		t.Fatalf("expire ticket: %v", err)
	}
	res, env = e.do(http.MethodGet, "/platform/v1/impersonations?tenant_id=1&status=expired", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list expired status=%d", res.StatusCode)
	}
	expired := decodeData[impersonationPage](t, env)
	if expired.Total != 1 || expired.List[0].ID != companyTicket.ID || expired.List[0].Status != "expired" {
		t.Fatalf("expired page %+v", expired)
	}
}

func wechatSignature(token, timestamp, nonce string) string {
	parts := []string{token, timestamp, nonce}
	sort.Strings(parts)
	sum := sha1.Sum([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(sum[:])
}

func TestPlatformAuditAndWechatWebhook(t *testing.T) {
	e := newEnv(t)
	token := e.platformToken()

	res, env := e.do(http.MethodPost, "/platform/v1/packages", token, map[string]any{
		"code": "audit_case", "name": "审计用例套餐", "duration_days": 30, "price_cent": 100,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create package status=%d msg=%s", res.StatusCode, env.Msg)
	}
	created := decodeData[packageDTO](t, env)

	res, env = e.do(http.MethodGet, "/platform/v1/audit-logs?action=package.create", token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("audit list status=%d msg=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[auditPage](t, env)
	if page.Total != 1 || page.List[0].Action != "package.create" || page.List[0].TargetType != "package" {
		t.Fatalf("audit page %+v", page)
	}
	if page.List[0].Operator == nil || page.List[0].Operator.ID != 100 {
		t.Fatalf("audit operator %+v", page.List[0].Operator)
	}
	if page.List[0].Operator.Nickname != "平台运营" ||
		page.List[0].Operator.MobileMasked == nil || *page.List[0].Operator.MobileMasked != "139****0000" {
		t.Fatalf("audit operator detail %+v", page.List[0].Operator)
	}
	if code, ok := page.List[0].Detail["code"]; !ok || code != "audit_case" {
		t.Fatalf("audit detail %+v", page.List[0].Detail)
	}

	res, env = e.do(http.MethodGet, fmt.Sprintf("/platform/v1/audit-logs?target_type=package&target_id=%d", created.ID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("audit filter status=%d", res.StatusCode)
	}
	if filtered := decodeData[auditPage](t, env); filtered.Total != 1 {
		t.Fatalf("audit filter total = %d", filtered.Total)
	}

	res, _ = e.do(http.MethodGet, "/platform/v1/packages", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should 401, got %d", res.StatusCode)
	}

	companyToken := e.token("900", consts.ScopeCompany)
	res, _ = e.do(http.MethodGet, "/platform/v1/packages", companyToken, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company scope on platform route should 403, got %d", res.StatusCode)
	}

	timestamp := "1760000000"
	nonce := "nonce-1"
	signature := wechatSignature("tk-webhook", timestamp, nonce)

	status, contentType, body := e.doRaw(http.MethodGet,
		"/webhooks/wechat/message?signature="+signature+"&timestamp="+timestamp+"&nonce="+nonce+"&echostr=hello-world", "", nil)
	if status != http.StatusOK {
		t.Fatalf("webhook verify status=%d body=%s", status, body)
	}
	if !strings.Contains(contentType, "text/plain") || body != "hello-world" {
		t.Fatalf("webhook verify content-type=%s body=%s", contentType, body)
	}

	status, _, body = e.doRaw(http.MethodGet,
		"/webhooks/wechat/message?signature=bad&timestamp="+timestamp+"&nonce="+nonce+"&echostr=hello", "", nil)
	if status != http.StatusForbidden {
		t.Fatalf("bad signature should 403, got %d body=%s", status, body)
	}

	status, _, body = e.doRaw(http.MethodPost,
		"/webhooks/wechat/message?signature="+signature+"&timestamp="+timestamp+"&nonce="+nonce, "", []byte(`<xml></xml>`))
	if status != http.StatusOK || body != "success" {
		t.Fatalf("webhook message status=%d body=%s", status, body)
	}
}

type menuItem struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Icon       *string    `json:"icon"`
	Sort       int        `json:"sort"`
	Permission *string    `json:"permission"`
	Children   []menuItem `json:"children"`
}

type menuList struct {
	List []menuItem `json:"list"`
}

func TestPlatformMenus(t *testing.T) {
	env := newEnv(t)
	token := env.platformToken()

	response, body := env.do(http.MethodGet, "/platform/v1/menus", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("menus status=%d body=%+v", response.StatusCode, body)
	}
	menus := decodeData[menuList](t, body)
	if len(menus.List) != 3 {
		t.Fatalf("bootstrap platform admin should see 3 menus: %+v", menus.List)
	}
	paths := make([]string, 0, len(menus.List))
	for _, item := range menus.List {
		paths = append(paths, item.Path)
		if item.Permission == nil || *item.Permission == "" {
			t.Fatalf("menu %s should carry permission", item.Path)
		}
	}
	want := []string{"/platform/tenants", "/platform/packages", "/platform/audit-logs"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("menu paths = %v, want %v", paths, want)
	}

	// 未认证：401
	response, _ = env.do(http.MethodGet, "/platform/v1/menus", "", nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous menus status=%d, want 401", response.StatusCode)
	}
}
