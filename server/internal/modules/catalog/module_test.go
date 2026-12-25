package catalog_test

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

	apicatalog "recruit/server/api/v1/catalog"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	catalogmodule "recruit/server/internal/modules/catalog"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

// testSecret 仅供测试签发 JWT；生产从环境变量/配置读取。
const testSecret = "catalog-test-secret"

// testDBLayout 与库内时间列保持一致，便于构造 days 过滤的旧数据。
const testDBLayout = "2006-01-02 15:04:05"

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
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)

	db := dbtest.Open(t)
	seedRegion(t, db)
	seedCatalogSchema(t, db)
	seedCatalogFixtures(t, db)
	// 后台权限中间件 fail closed，必须先预置 admin_user/admin_role。
	testkit.SeedAdminPermission(t, db)
	dbtest.SyncIdentity(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("catalog-test-" + trace.New())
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
		t:      t,
		base:   fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()),
		db:     db,
		server: s,
	}
}

func seedRegion(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	dbtest.ApplySchema(t, db, `CREATE TABLE region (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		level INTEGER NOT NULL DEFAULT 1,
		parent_code TEXT NOT NULL DEFAULT '',
		province_code TEXT NOT NULL DEFAULT '',
		city_code TEXT NOT NULL DEFAULT '',
		sort INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'enabled'
	)`)

	rows := []g.Map{
		{"code": "310000", "name": "上海市", "level": 1, "parent_code": "", "province_code": "310000", "city_code": "310000", "sort": 1},
		{"code": "110000", "name": "北京市", "level": 1, "parent_code": "", "province_code": "110000", "city_code": "110000", "sort": 2},
		{"code": "310100", "name": "上海市", "level": 2, "parent_code": "310000", "province_code": "310000", "city_code": "310100", "sort": 10},
		{"code": "310200", "name": "停用市", "level": 2, "parent_code": "310000", "province_code": "310000", "city_code": "310200", "sort": 99, "status": "disabled"},
		{"code": "310101", "name": "黄浦区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100", "sort": 10},
		{"code": "310115", "name": "浦东新区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100", "sort": 20},
		{"code": "110100", "name": "市辖区", "level": 2, "parent_code": "110000", "province_code": "110000", "city_code": "110100", "sort": 10},
		{"code": "110101", "name": "东城区", "level": 3, "parent_code": "110100", "province_code": "110000", "city_code": "110100", "sort": 10},
	}
	for _, data := range rows {
		if _, err := db.Model("region").Ctx(ctx).Data(data).Insert(); err != nil {
			t.Fatalf("seed region %v: %v", data["code"], err)
		}
	}
}

func seedCatalogSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE dict_item (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			dict_key TEXT NOT NULL,
			code TEXT NOT NULL,
			label TEXT NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			value_type TEXT NOT NULL DEFAULT 'int',
			extra_json TEXT,
			is_system INTEGER NOT NULL DEFAULT 1,
			remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT '',
			UNIQUE (tenant_id, dict_key, code)
		)`,
		`CREATE TABLE industry (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE job_category (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			icon TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE favorite (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			favorite_type TEXT NOT NULL DEFAULT 'job',
			target_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (tenant_id, user_id, favorite_type, target_id)
		)`,
		`CREATE TABLE browse_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			target_type TEXT NOT NULL DEFAULT 'job',
			target_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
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
		`CREATE TABLE company_auth (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_review'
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
	}

	dbtest.ApplySchema(t, db, statements...)
}

func seedCatalogFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, data g.Map) {
		t.Helper()
		// Unscoped 关闭 GoFrame 自动软时间：否则 sqlite 会把 deleted_at 写成 0，
		// 导致后续 deleted_at IS NULL 过滤失效。
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}

	const seededAt = "2026-11-01 00:00:00"

	// 字典：gender 用于读取映射与排序；education 用于 PUT 全量替换；
	// salary_unit 保持为空，用于验证合法 group 但无数据的 404。
	dictRows := []g.Map{
		{"tenant_id": 1, "dict_key": "gender", "code": "male", "label": "男", "sort": 1, "status": "enabled", "value_type": "string", "extra_json": `{"color":"#3b82f6"}`, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 1, "dict_key": "gender", "code": "female", "label": "女", "sort": 2, "status": "enabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 1, "dict_key": "gender", "code": "undisclosed", "label": "保密", "sort": 3, "status": "enabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 1, "dict_key": "gender", "code": "disabled_item", "label": "停用项", "sort": 0, "status": "disabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 1, "dict_key": "education", "code": "high_school", "label": "高中", "sort": 1, "status": "enabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 1, "dict_key": "education", "code": "bachelor", "label": "本科", "sort": 2, "status": "enabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
		{"tenant_id": 2, "dict_key": "gender", "code": "male", "label": "男(租户B)", "sort": 1, "status": "enabled", "value_type": "string", "extra_json": nil, "is_system": 0, "created_at": seededAt, "updated_at": seededAt},
	}
	for _, row := range dictRows {
		insert("dict_item", row)
	}

	insert("industry", g.Map{"id": 1, "parent_id": 0, "name": "互联网", "sort": 1, "status": "enabled"})
	insert("industry", g.Map{"id": 2, "parent_id": 0, "name": "智能制造", "sort": 2, "status": "enabled"})
	insert("industry", g.Map{"id": 3, "parent_id": 0, "name": "零售", "sort": 0, "status": "disabled"})

	insert("company", g.Map{"id": 10, "tenant_id": 1, "status": "active", "name": "Acme 科技", "short_name": "Acme", "logo": "https://cdn.example.com/logo/10.png", "industry_id": 1, "scale": "100-499 人", "province_code": "310000", "city_code": "310100", "district_code": "310115"})
	insert("company", g.Map{"id": 11, "tenant_id": 1, "status": "active", "name": "Beta 制造", "short_name": "Beta", "industry_id": 2, "scale": "500-999 人", "province_code": "310000", "city_code": "310100"})
	insert("company", g.Map{"id": 12, "tenant_id": 1, "status": "disabled", "name": "停用企业", "short_name": "停用", "industry_id": 1, "city_code": "310100"})
	insert("company", g.Map{"id": 20, "tenant_id": 2, "status": "active", "name": "B 租户企业", "short_name": "B", "industry_id": 1, "city_code": "310100"})
	insert("company_auth", g.Map{"tenant_id": 1, "company_id": 10, "status": "approved"})

	categoryRows := []g.Map{
		{"id": 20, "parent_id": 0, "name": "技术", "icon": "code", "sort": 1, "status": "enabled"},
		{"id": 21, "parent_id": 20, "name": "后端开发", "icon": "", "sort": 1, "status": "enabled"},
		{"id": 22, "parent_id": 20, "name": "前端开发", "icon": "", "sort": 2, "status": "enabled"},
		{"id": 23, "parent_id": 21, "name": "Go 开发", "icon": "", "sort": 1, "status": "enabled"},
		{"id": 30, "parent_id": 0, "name": "产品", "icon": "", "sort": 2, "status": "enabled"},
		{"id": 31, "parent_id": 30, "name": "产品经理", "icon": "", "sort": 1, "status": "enabled"},
		{"id": 40, "parent_id": 0, "name": "运营", "icon": "", "sort": 3, "status": "enabled"},
		{"id": 32, "parent_id": 0, "name": "停用分类", "icon": "", "sort": 0, "status": "disabled"},
	}
	for _, row := range categoryRows {
		insert("job_category", row)
	}

	const jobAt = "2026-11-18 02:00:00"
	jobRows := []g.Map{
		{"id": 9001, "tenant_id": 1, "status": "published", "company_id": 10, "title": "高级 Go 后端工程师", "category_id": 23, "city_code": "310100", "district_code": "310115", "published_at": jobAt, "refreshed_at": jobAt, "created_at": jobAt, "updated_at": jobAt, "view_count": 3280, "apply_count": 46},
		{"id": 9002, "tenant_id": 1, "status": "published", "company_id": 10, "title": "Java 开发工程师", "category_id": 22, "city_code": "310100", "published_at": jobAt, "refreshed_at": jobAt, "created_at": jobAt, "updated_at": jobAt, "view_count": 1520, "apply_count": 23},
		{"id": 9003, "tenant_id": 1, "status": "offline", "company_id": 10, "title": "已下线职位", "category_id": 21, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
		{"id": 9004, "tenant_id": 1, "status": "published", "company_id": 10, "title": "已删除职位", "category_id": 21, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt, "deleted_at": "2026-11-20 00:00:00"},
		{"id": 9005, "tenant_id": 1, "status": "published", "company_id": 12, "title": "停用企业职位", "category_id": 21, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
		{"id": 9006, "tenant_id": 1, "status": "draft", "company_id": 10, "title": "草稿职位", "category_id": 21, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
		{"id": 9007, "tenant_id": 2, "status": "published", "company_id": 20, "title": "B 租户职位", "category_id": 21, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
		{"id": 9008, "tenant_id": 1, "status": "published", "company_id": 11, "title": "制造工程师", "category_id": 31, "city_code": "310100", "created_at": jobAt, "updated_at": jobAt},
	}
	for _, row := range jobRows {
		insert("job", row)
	}

	// 收藏：user 1 有 3 条（其中指向软删职位的 1 条不应返回），user 2 的收藏对 user 1 不可见。
	favoriteRows := []g.Map{
		{"id": 601, "tenant_id": 1, "user_id": 1, "favorite_type": "job", "target_id": 9001, "created_at": "2026-11-18 02:00:00", "updated_at": "2026-11-18 02:00:00"},
		{"id": 602, "tenant_id": 1, "user_id": 1, "favorite_type": "job", "target_id": 9003, "created_at": "2026-11-19 02:00:00", "updated_at": "2026-11-19 02:00:00"},
		{"id": 603, "tenant_id": 1, "user_id": 1, "favorite_type": "job", "target_id": 9004, "created_at": "2026-11-20 02:00:00", "updated_at": "2026-11-20 02:00:00"},
		{"id": 604, "tenant_id": 1, "user_id": 2, "favorite_type": "job", "target_id": 9001, "created_at": "2026-11-21 02:00:00", "updated_at": "2026-11-21 02:00:00"},
	}
	for _, row := range favoriteRows {
		insert("favorite", row)
	}
}

// ---------------------------------------------------------------------------
// HTTP 辅助
// ---------------------------------------------------------------------------

// get 不携带 Authorization，用于验证匿名路由；tenant 为空时不发 X-Tenant。
func (e *testEnv) get(path, tenant string) (*http.Response, envelope) {
	e.t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.base+path, nil)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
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

func (e *testEnv) regions(query, tenant string) (int, envelope) {
	e.t.Helper()
	response, body := e.get("/api/v1/regions"+query, tenant)
	return response.StatusCode, body
}

func decodeRegionList(t *testing.T, env envelope) []apicatalog.RegionItem {
	t.Helper()
	var data apicatalog.RegionListResult
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode region list %s: %v", env.Data, err)
	}
	return data.List
}

func regionByCode(list []apicatalog.RegionItem, code string) (apicatalog.RegionItem, bool) {
	for _, item := range list {
		if item.Code == code {
			return item, true
		}
	}
	return apicatalog.RegionItem{}, false
}

func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), 1, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

// do 发送任意方法请求；token 为空时不带 Authorization，用于匿名用例。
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

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestListProvincesByDefault(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("", "tenant-a")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%+v", status, body)
	}
	if body.Code != consts.CodeOK || body.TraceID == "" {
		t.Fatalf("envelope = %+v, want code=0 and non-empty trace_id", body)
	}

	list := decodeRegionList(t, body)
	if len(list) != 2 {
		t.Fatalf("province count = %d, want 2; list=%+v", len(list), list)
	}
	first := list[0]
	if first.Code != "310000" || first.Name != "上海市" {
		t.Fatalf("first province = %+v, want 310000 上海市", first)
	}
	if first.Level != "province" {
		t.Fatalf("first level = %q, want province", first.Level)
	}
	if first.ParentCode != nil {
		t.Fatalf("province parent_code = %q, want null", *first.ParentCode)
	}
	if !first.HasChildren {
		t.Fatalf("province %s has_children = false, want true", first.Code)
	}
	if first.Sort != 1 {
		t.Fatalf("first sort = %d, want 1", first.Sort)
	}
	if list[1].Code != "110000" || list[1].Level != "province" {
		t.Fatalf("second province = %+v, want 110000 北京市", list[1])
	}
}

func TestListCitiesByParentCode(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("?parent_code=310000", "tenant-a")
	if status != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", status, body)
	}

	list := decodeRegionList(t, body)
	if len(list) != 1 {
		t.Fatalf("city count = %d, want 1（停用行必须被过滤）; list=%+v", len(list), list)
	}
	city := list[0]
	if city.Code != "310100" || city.Name != "上海市" {
		t.Fatalf("city = %+v, want 310100 上海市", city)
	}
	if city.Level != "city" {
		t.Fatalf("city level = %q, want city", city.Level)
	}
	if city.ParentCode == nil || *city.ParentCode != "310000" {
		t.Fatalf("city parent_code = %v, want 310000", city.ParentCode)
	}
	if !city.HasChildren {
		t.Fatalf("city %s has_children = false, want true", city.Code)
	}
}

func TestParentCodeTakesPrecedenceOverLevel(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("?level=district&parent_code=310100", "tenant-a")
	if status != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", status, body)
	}

	list := decodeRegionList(t, body)
	if len(list) != 2 {
		t.Fatalf("district count = %d, want 2（level 应被 parent_code 覆盖）; list=%+v", len(list), list)
	}
	for _, item := range list {
		if item.Level != "district" {
			t.Fatalf("item %s level = %q, want district", item.Code, item.Level)
		}
		if item.ParentCode == nil || *item.ParentCode != "310100" {
			t.Fatalf("item %s parent_code = %v, want 310100", item.Code, item.ParentCode)
		}
	}
	if _, ok := regionByCode(list, "110101"); ok {
		t.Fatalf("list leaked district outside parent_code=310100: %+v", list)
	}
	if list[0].Code != "310101" || list[1].Code != "310115" {
		t.Fatalf("district order = [%s, %s], want [310101, 310115]", list[0].Code, list[1].Code)
	}
}

func TestUnknownParentCodeReturnsEmptyList(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("?parent_code=999999", "tenant-a")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%+v", status, body)
	}
	if body.Code != consts.CodeOK {
		t.Fatalf("code = %d, want 0", body.Code)
	}

	list := decodeRegionList(t, body)
	if list == nil {
		t.Fatal("list = null, want []")
	}
	if len(list) != 0 {
		t.Fatalf("list = %+v, want empty", list)
	}
}

func TestDistrictWithoutChildren(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("?parent_code=310100", "tenant-a")
	if status != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", status, body)
	}

	list := decodeRegionList(t, body)
	district, ok := regionByCode(list, "310115")
	if !ok {
		t.Fatalf("district 310115 not found in %+v", list)
	}
	if district.Level != "district" {
		t.Fatalf("district level = %q, want district", district.Level)
	}
	if district.HasChildren {
		t.Fatalf("district %s has_children = true, want false", district.Code)
	}
	if district.ParentCode == nil || *district.ParentCode != "310100" {
		t.Fatalf("district parent_code = %v, want 310100", district.ParentCode)
	}
}

func TestInvalidLevelRejected(t *testing.T) {
	env := newEnv(t)
	status, body := env.regions("?level=foo", "tenant-a")
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422, body=%+v", status, body)
	}
	if body.Code != consts.CodeUnprocessable {
		t.Fatalf("code = %d, want %d", body.Code, consts.CodeUnprocessable)
	}

	var data struct {
		Errors []apicatalog.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &data); err != nil {
		t.Fatalf("decode errors %s: %v", body.Data, err)
	}
	if len(data.Errors) != 1 {
		t.Fatalf("field errors = %+v, want exactly 1", data.Errors)
	}
	if data.Errors[0].Field != "level" || data.Errors[0].Code != "invalid" {
		t.Fatalf("field error = %+v, want level/invalid", data.Errors[0])
	}
}

func TestRegionsAnonymousAccess(t *testing.T) {
	env := newEnv(t)
	// 不带 token，也不带 X-Tenant，确认路由本身匿名且不依赖登录态。
	status, body := env.regions("", "")
	if status != http.StatusOK {
		t.Fatalf("anonymous status = %d, want 200, body=%+v", status, body)
	}
	list := decodeRegionList(t, body)
	if len(list) == 0 {
		t.Fatal("anonymous list is empty, want provinces")
	}
	if list[0].Code != "310000" || list[0].Level != "province" {
		t.Fatalf("anonymous first item = %+v, want 310000/province", list[0])
	}
}

// ---------------------------------------------------------------------------
// 字典
// ---------------------------------------------------------------------------

func TestDictionaryGetMappingAndSort(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/gender", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	data := decodeData[apicatalog.DictionaryResult](t, body)
	if data.Group != "gender" {
		t.Fatalf("group = %q, want gender", data.Group)
	}
	if len(data.List) != 3 {
		t.Fatalf("list len = %d, want 3（停用项必须过滤）; list=%+v", len(data.List), data.List)
	}
	if data.List[0].Value != "male" || data.List[0].Label != "男" || data.List[0].Sort != 1 {
		t.Fatalf("first item = %+v, want male/男/1", data.List[0])
	}
	if data.List[1].Value != "female" || data.List[2].Value != "undisclosed" {
		t.Fatalf("sort order = [%s, %s, %s], want male/female/undisclosed", data.List[0].Value, data.List[1].Value, data.List[2].Value)
	}
	if data.List[0].Extra == nil || data.List[0].Extra["color"] != "#3b82f6" {
		t.Fatalf("male extra = %+v, want color=#3b82f6", data.List[0].Extra)
	}
	if data.List[1].Extra != nil {
		t.Fatalf("female extra = %+v, want null", data.List[1].Extra)
	}
}

func TestDictionaryGetUnknownGroupAndEmptyGroup(t *testing.T) {
	env := newEnv(t)

	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/not_a_group", "tenant-a", "", nil)
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("unknown group status = %d code = %d, want 422/%d", response.StatusCode, body.Code, consts.CodeUnprocessable)
	}
	var validation struct {
		Errors []apicatalog.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &validation); err != nil {
		t.Fatalf("decode validation errors %s: %v", body.Data, err)
	}
	if len(validation.Errors) != 1 || validation.Errors[0].Field != "group" || validation.Errors[0].Code != "invalid" {
		t.Fatalf("validation errors = %+v, want group/invalid", validation.Errors)
	}

	response, body = env.do(http.MethodGet, "/api/v1/dictionaries/salary_unit", "tenant-a", "", nil)
	if response.StatusCode != http.StatusNotFound || body.Code != consts.CodeNotFound {
		t.Fatalf("empty group status = %d code = %d, want 404/%d", response.StatusCode, body.Code, consts.CodeNotFound)
	}
}

func TestDictionaryReplaceFullReplacement(t *testing.T) {
	env := newEnv(t)
	adminToken := env.token(1, "1", consts.ScopeAdmin)

	payload := apicatalog.DictionaryReplaceRequest{Items: []apicatalog.DictionaryItem{
		{Value: "master", Label: "硕士", Sort: 1, Extra: map[string]any{"badge": "M"}},
		{Value: "doctor", Label: "博士", Sort: 2},
	}}
	response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", adminToken, payload)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("replace status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	data := decodeData[apicatalog.DictionaryResult](t, body)
	if data.Group != "education" || len(data.List) != 2 {
		t.Fatalf("replace result = %+v, want education with 2 items", data)
	}
	if data.List[0].Value != "master" || data.List[1].Value != "doctor" {
		t.Fatalf("replace order = [%s, %s], want master/doctor", data.List[0].Value, data.List[1].Value)
	}
	if data.List[0].Extra == nil || data.List[0].Extra["badge"] != "M" {
		t.Fatalf("replace extra = %+v, want badge=M", data.List[0].Extra)
	}

	ctx := context.Background()
	oldCount, err := env.db.Model("dict_item").Ctx(ctx).
		Where("tenant_id", 1).
		Where("dict_key", "education").
		WhereIn("code", []string{"high_school", "bachelor"}).
		Count()
	if err != nil {
		t.Fatalf("count old dict rows: %v", err)
	}
	if oldCount != 0 {
		t.Fatalf("old dict rows = %d, want 0（全量替换必须删除旧项）", oldCount)
	}

	newCount, err := env.db.Model("dict_item").Ctx(ctx).
		Where("tenant_id", 1).
		Where("dict_key", "education").
		Count()
	if err != nil {
		t.Fatalf("count new dict rows: %v", err)
	}
	if newCount != 2 {
		t.Fatalf("new dict rows = %d, want 2", newCount)
	}

	var stored struct {
		ValueType string `orm:"value_type"`
		IsSystem  int    `orm:"is_system"`
		Status    string `orm:"status"`
	}
	if err = env.db.Model("dict_item").Ctx(ctx).
		Fields("value_type", "is_system", "status").
		Where("tenant_id", 1).
		Where("dict_key", "education").
		Where("code", "master").
		Scan(&stored); err != nil {
		t.Fatalf("scan stored dict row: %v", err)
	}
	if stored.ValueType != "string" || stored.IsSystem != 0 || stored.Status != "enabled" {
		t.Fatalf("stored row = %+v, want value_type=string is_system=0 status=enabled", stored)
	}
}

func TestDictionaryReplaceRejectsDuplicateAndEmptyValue(t *testing.T) {
	env := newEnv(t)
	adminToken := env.token(1, "1", consts.ScopeAdmin)

	cases := []apicatalog.DictionaryReplaceRequest{
		{Items: []apicatalog.DictionaryItem{{Value: "dup", Label: "甲"}, {Value: "dup", Label: "乙"}}},
		{Items: []apicatalog.DictionaryItem{{Value: "  ", Label: "空值"}}},
		{Items: []apicatalog.DictionaryItem{{Value: "ok", Label: ""}}},
	}
	for index, payload := range cases {
		response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", adminToken, payload)
		if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
			t.Fatalf("case %d status = %d code = %d, want 422/%d", index, response.StatusCode, body.Code, consts.CodeUnprocessable)
		}
	}

	// items 缺失同样应 422，不能把整组误删。
	response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", adminToken, map[string]any{})
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("missing items status = %d code = %d, want 422/%d", response.StatusCode, body.Code, consts.CodeUnprocessable)
	}

	count, err := env.db.Model("dict_item").Ctx(context.Background()).
		Where("tenant_id", 1).
		Where("dict_key", "education").
		Count()
	if err != nil {
		t.Fatalf("count education rows: %v", err)
	}
	if count != 2 {
		t.Fatalf("education rows = %d, want 2（校验失败不得改动数据）", count)
	}
}

// ---------------------------------------------------------------------------
// 行业与职位分类
// ---------------------------------------------------------------------------

func TestIndustriesAnonymousAndJobCount(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/industries", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("anonymous status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	data := decodeData[apicatalog.IndustryListResult](t, body)
	if len(data.List) != 2 {
		t.Fatalf("industry count = %d, want 2（disabled 必须过滤）; list=%+v", len(data.List), data.List)
	}
	first := data.List[0]
	if first.ID != 1 || first.Name != "互联网" || first.Sort != 1 {
		t.Fatalf("first industry = %+v, want 1/互联网/1", first)
	}
	if first.Icon != nil {
		t.Fatalf("icon = %q, want null", *first.Icon)
	}
	if first.Hot {
		t.Fatal("hot = true, want false")
	}
	if first.JobCount != 2 {
		t.Fatalf("industry 1 job_count = %d, want 2", first.JobCount)
	}
	if data.List[1].ID != 2 || data.List[1].JobCount != 1 {
		t.Fatalf("industry 2 = %+v, want id=2 job_count=1", data.List[1])
	}

	// 带 token 也应正常返回，匿名与登录两种访问方式一致。
	appToken := env.token(1, "1", consts.ScopeApp)
	response, body = env.do(http.MethodGet, "/api/v1/industries", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("authenticated status = %d, want 200", response.StatusCode)
	}
	authed := decodeData[apicatalog.IndustryListResult](t, body)
	if len(authed.List) != len(data.List) || authed.List[0].JobCount != 2 {
		t.Fatalf("authenticated list = %+v, want same as anonymous", authed.List)
	}
}

func TestJobCategoryTreeAndAggregatedCounts(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/job-categories", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	data := decodeData[apicatalog.JobCategoryTreeResult](t, body)
	if len(data.List) != 3 {
		t.Fatalf("root count = %d, want 3（disabled 分类不得出现）; list=%+v", len(data.List), data.List)
	}

	tech := data.List[0]
	if tech.ID != 20 || tech.Name != "技术" || tech.ParentID != nil {
		t.Fatalf("root tech = %+v, want id=20 parent_id=null", tech)
	}
	if tech.Icon == nil || *tech.Icon != "code" {
		t.Fatalf("tech icon = %v, want code", tech.Icon)
	}
	if tech.JobCount != 3 {
		t.Fatalf("tech job_count = %d, want 3", tech.JobCount)
	}
	if len(tech.Children) != 2 {
		t.Fatalf("tech children = %d, want 2", len(tech.Children))
	}

	backend := tech.Children[0]
	if backend.ID != 21 || backend.ParentID == nil || *backend.ParentID != 20 {
		t.Fatalf("backend = %+v, want id=21 parent_id=20", backend)
	}
	if backend.JobCount != 2 {
		t.Fatalf("backend job_count = %d, want 2（直属 1 + Go 子分类 1）", backend.JobCount)
	}
	if len(backend.Children) != 1 || backend.Children[0].ID != 23 {
		t.Fatalf("backend children = %+v, want [23]", backend.Children)
	}
	if backend.Children[0].Children == nil || len(backend.Children[0].Children) != 0 {
		t.Fatalf("third level children = %v, want []", backend.Children[0].Children)
	}

	frontend := tech.Children[1]
	if frontend.ID != 22 || frontend.JobCount != 1 || frontend.Children == nil || len(frontend.Children) != 0 {
		t.Fatalf("frontend = %+v, want id=22 count=1 children=[]", frontend)
	}

	product := data.List[1]
	if product.ID != 30 || product.ParentID != nil || product.JobCount != 1 {
		t.Fatalf("product = %+v, want id=30 parent=null count=1", product)
	}
	if len(product.Children) != 1 || product.Children[0].ID != 31 {
		t.Fatalf("product children = %+v, want [31]", product.Children)
	}

	ops := data.List[2]
	if ops.ID != 40 || ops.Children == nil || len(ops.Children) != 0 {
		t.Fatalf("ops = %+v, want id=40 children=[]", ops)
	}
}

// ---------------------------------------------------------------------------
// 收藏
// ---------------------------------------------------------------------------

func TestFavoriteIdempotencyAndDeletion(t *testing.T) {
	env := newEnv(t)
	appToken := env.token(1, "3", consts.ScopeApp)
	ctx := context.Background()

	for attempt := 0; attempt < 2; attempt++ {
		response, body := env.do(http.MethodPut, "/api/v1/favorites/9001", "tenant-a", appToken, nil)
		if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
			t.Fatalf("add attempt %d status = %d body=%+v, want 200/code=0", attempt, response.StatusCode, body)
		}
		result := decodeData[apicatalog.FavoriteResult](t, body)
		if result.JobID != 9001 || !result.Favorited {
			t.Fatalf("add result = %+v, want job_id=9001 favorited=true", result)
		}
	}

	count, err := env.db.Model("favorite").Ctx(ctx).
		Where("tenant_id", 1).
		Where("user_id", 3).
		Where("favorite_type", "job").
		Where("target_id", 9001).
		Count()
	if err != nil {
		t.Fatalf("count favorites: %v", err)
	}
	if count != 1 {
		t.Fatalf("favorite rows = %d, want 1（重复收藏必须幂等）", count)
	}

	for attempt := 0; attempt < 2; attempt++ {
		response, _ := env.do(http.MethodDelete, "/api/v1/favorites/9001", "tenant-a", appToken, nil)
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("delete attempt %d status = %d, want 204", attempt, response.StatusCode)
		}
	}
	count, err = env.db.Model("favorite").Ctx(ctx).
		Where("tenant_id", 1).Where("user_id", 3).Where("target_id", 9001).Count()
	if err != nil {
		t.Fatalf("count favorites after delete: %v", err)
	}
	if count != 0 {
		t.Fatalf("favorite rows after delete = %d, want 0", count)
	}

	// 草稿、软删、跨租户职位都不可收藏。
	for _, jobID := range []int64{9006, 9004, 9007} {
		response, body := env.do(http.MethodPut, fmt.Sprintf("/api/v1/favorites/%d", jobID), "tenant-a", appToken, nil)
		if response.StatusCode != http.StatusNotFound || body.Code != consts.CodeNotFound {
			t.Fatalf("job %d status = %d code = %d, want 404/%d", jobID, response.StatusCode, body.Code, consts.CodeNotFound)
		}
	}
	count, err = env.db.Model("favorite").Ctx(ctx).Where("tenant_id", 1).Where("user_id", 3).Count()
	if err != nil {
		t.Fatalf("count favorites after invalid adds: %v", err)
	}
	if count != 0 {
		t.Fatalf("favorite rows after invalid adds = %d, want 0", count)
	}
}

func TestFavoriteListScopeAndFilters(t *testing.T) {
	env := newEnv(t)
	appToken := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodGet, "/api/v1/favorites", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d body=%+v, want 200/code=0", response.StatusCode, body)
	}
	data := decodeData[apicatalog.FavoriteListResult](t, body)
	if data.Total != 2 || len(data.List) != 2 {
		t.Fatalf("favorites total=%d len=%d, want 2/2（软删职位排除、跨用户不可见）", data.Total, len(data.List))
	}
	if data.Page != 1 || data.PageSize != 20 {
		t.Fatalf("page=%d page_size=%d, want 1/20", data.Page, data.PageSize)
	}
	if data.List[0].Job.ID != 9003 || data.List[0].Job.Status != "offline" {
		t.Fatalf("first favorite = %+v, want offline job 9003（已下线仍返回）", data.List[0])
	}
	if data.List[1].Job.ID != 9001 {
		t.Fatalf("second favorite job = %d, want 9001", data.List[1].Job.ID)
	}
	if data.List[1].Job.Company.ID != 10 || data.List[1].Job.Company.Name != "Acme 科技" {
		t.Fatalf("job company = %+v, want Acme 科技（摘要必须带 company）", data.List[1].Job.Company)
	}
	if data.List[1].CreatedAt == "" {
		t.Fatal("created_at is empty, want RFC3339")
	}
	for _, item := range data.List {
		if item.Job.ID == 9004 {
			t.Fatalf("soft-deleted job 9004 leaked into favorites: %+v", item)
		}
	}

	response, body = env.do(http.MethodGet, "/api/v1/favorites?keyword=Go", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("keyword status = %d, want 200", response.StatusCode)
	}
	filtered := decodeData[apicatalog.FavoriteListResult](t, body)
	if filtered.Total != 1 || len(filtered.List) != 1 || filtered.List[0].Job.ID != 9001 {
		t.Fatalf("keyword result = %+v, want only job 9001", filtered)
	}

	response, body = env.do(http.MethodGet, "/api/v1/favorites?page=1&page_size=1", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("page status = %d, want 200", response.StatusCode)
	}
	paged := decodeData[apicatalog.FavoriteListResult](t, body)
	if paged.Total != 2 || len(paged.List) != 1 || paged.PageSize != 1 {
		t.Fatalf("paged result = %+v, want total=2 len=1 page_size=1", paged)
	}
}

// ---------------------------------------------------------------------------
// 浏览历史
// ---------------------------------------------------------------------------

func TestBrowseHistoryDedupeWindowAndClear(t *testing.T) {
	env := newEnv(t)
	ctx := tenantctx.With(context.Background(), tenantctx.Info{
		ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive,
	})
	svc := catalogmodule.NewService()

	// 第一遍插入，随后把时间改成旧值；第二遍应只刷新时间，不新增行。
	if err := svc.RecordBrowse(ctx, 3, 9001); err != nil {
		t.Fatalf("record browse first: %v", err)
	}
	if _, err := env.db.Model("browse_history").Ctx(context.Background()).
		Data(g.Map{"updated_at": "2020-01-01 00:00:00"}).
		Where("tenant_id", 1).
		Where("user_id", 3).
		Where("target_type", "job").
		Where("target_id", 9001).
		Update(); err != nil {
		t.Fatalf("rewind browse time: %v", err)
	}
	if err := svc.RecordBrowse(ctx, 3, 9001); err != nil {
		t.Fatalf("record browse second: %v", err)
	}

	rowCount, err := env.db.Model("browse_history").Ctx(context.Background()).
		Where("tenant_id", 1).Where("user_id", 3).Where("target_id", 9001).Count()
	if err != nil {
		t.Fatalf("count browse rows: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("browse rows = %d, want 1（同职位必须去重）", rowCount)
	}
	var stored struct {
		UpdatedAt string `orm:"updated_at"`
	}
	if err = env.db.Model("browse_history").Ctx(context.Background()).
		Fields("updated_at").
		Where("tenant_id", 1).Where("user_id", 3).Where("target_id", 9001).
		Scan(&stored); err != nil {
		t.Fatalf("scan browse time: %v", err)
	}
	if stored.UpdatedAt == "2020-01-01 00:00:00" || stored.UpdatedAt == "" {
		t.Fatalf("updated_at = %q, want refreshed", stored.UpdatedAt)
	}

	// 10 天前的记录用于验证 days 过滤。
	oldAt := time.Now().UTC().AddDate(0, 0, -10).Format(testDBLayout)
	if _, err = env.db.Model("browse_history").Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "user_id": 3, "target_type": "job", "target_id": 9002,
		"created_at": oldAt, "updated_at": oldAt,
	}).Insert(); err != nil {
		t.Fatalf("seed old browse row: %v", err)
	}
	nowAt := time.Now().UTC().Format(testDBLayout)
	if _, err = env.db.Model("browse_history").Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "user_id": 2, "target_type": "job", "target_id": 9001,
		"created_at": nowAt, "updated_at": nowAt,
	}).Insert(); err != nil {
		t.Fatalf("seed other user browse row: %v", err)
	}

	appToken := env.token(1, "3", consts.ScopeApp)
	response, body := env.do(http.MethodGet, "/api/v1/browse-history?days=5", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("days=5 status = %d, body=%+v", response.StatusCode, body)
	}
	recent := decodeData[apicatalog.BrowseHistoryListResult](t, body)
	if recent.Total != 1 || len(recent.List) != 1 || recent.List[0].Job.ID != 9001 {
		t.Fatalf("days=5 result = %+v, want only job 9001", recent)
	}
	if recent.List[0].ViewedAt == "" {
		t.Fatal("viewed_at is empty, want RFC3339")
	}

	response, body = env.do(http.MethodGet, "/api/v1/browse-history?days=90", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("days=90 status = %d, body=%+v", response.StatusCode, body)
	}
	all := decodeData[apicatalog.BrowseHistoryListResult](t, body)
	if all.Total != 2 || len(all.List) != 2 {
		t.Fatalf("days=90 result = %+v, want 2 rows", all)
	}
	if all.List[0].Job.ID != 9001 || all.List[1].Job.ID != 9002 {
		t.Fatalf("days=90 order = [%d, %d], want [9001, 9002] by updated_at desc", all.List[0].Job.ID, all.List[1].Job.ID)
	}

	response, body = env.do(http.MethodDelete, "/api/v1/browse-history", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("clear status = %d body=%+v, want 200/code=0", response.StatusCode, body)
	}
	cleared := decodeData[apicatalog.BrowseHistoryClearResult](t, body)
	if cleared.Deleted != 2 {
		t.Fatalf("deleted = %d, want 2（返回实际影响行数）", cleared.Deleted)
	}

	userRows, err := env.db.Model("browse_history").Ctx(context.Background()).
		Where("tenant_id", 1).Where("user_id", 3).Count()
	if err != nil {
		t.Fatalf("count user browse rows: %v", err)
	}
	if userRows != 0 {
		t.Fatalf("user 3 browse rows = %d, want 0", userRows)
	}
	otherRows, err := env.db.Model("browse_history").Ctx(context.Background()).
		Where("tenant_id", 1).Where("user_id", 2).Count()
	if err != nil {
		t.Fatalf("count other user browse rows: %v", err)
	}
	if otherRows != 1 {
		t.Fatalf("user 2 browse rows = %d, want 1（清空只影响当前用户）", otherRows)
	}

	response, body = env.do(http.MethodDelete, "/api/v1/browse-history", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second clear status = %d, want 200", response.StatusCode)
	}
	if again := decodeData[apicatalog.BrowseHistoryClearResult](t, body); again.Deleted != 0 {
		t.Fatalf("second clear deleted = %d, want 0", again.Deleted)
	}
}

func TestRecordBrowseRoute(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	appToken := env.token(1, "3", consts.ScopeApp)

	// 未登录 401；企业端 scope 403。
	response, body := env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", "", map[string]any{"job_id": 9001})
	if response.StatusCode != http.StatusUnauthorized || body.Code != consts.CodeUnauthorized {
		t.Fatalf("anonymous status = %d code = %d, want 401/%d", response.StatusCode, body.Code, consts.CodeUnauthorized)
	}
	companyToken := env.token(1, "company:10", consts.ScopeCompany)
	response, body = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", companyToken, map[string]any{"job_id": 9001})
	if response.StatusCode != http.StatusForbidden || body.Code != consts.CodeForbidden {
		t.Fatalf("company scope status = %d code = %d, want 403/%d", response.StatusCode, body.Code, consts.CodeForbidden)
	}

	// 空体 400；job_id 缺失或非正数 422。
	response, body = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusBadRequest || body.Code != consts.CodeBadRequest {
		t.Fatalf("empty body status = %d code = %d, want 400/%d", response.StatusCode, body.Code, consts.CodeBadRequest)
	}
	for _, payload := range []map[string]any{{}, {"job_id": 0}, {"job_id": -1}} {
		response, body = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", appToken, payload)
		if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
			t.Fatalf("payload %+v status = %d code = %d, want 422/%d", payload, response.StatusCode, body.Code, consts.CodeUnprocessable)
		}
	}

	// 草稿、软删、跨租户与不存在的职位都不可记录。
	for _, jobID := range []int64{9006, 9004, 9007, 999999} {
		response, body = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", appToken, map[string]any{"job_id": jobID})
		if response.StatusCode != http.StatusNotFound || body.Code != consts.CodeNotFound {
			t.Fatalf("job %d status = %d code = %d, want 404/%d", jobID, response.StatusCode, body.Code, consts.CodeNotFound)
		}
	}

	// 首次上报 204，重复上报不新增行。
	for attempt := 0; attempt < 2; attempt++ {
		response, _ = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", appToken, map[string]any{"job_id": 9001})
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("record attempt %d status = %d, want 204", attempt, response.StatusCode)
		}
	}
	count, err := env.db.Model("browse_history").Ctx(ctx).
		Where("tenant_id", 1).Where("user_id", 3).Where("target_type", "job").Count()
	if err != nil {
		t.Fatalf("count browse rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("browse rows = %d, want 1（重复上报只刷新时间）", count)
	}

	// 回拨时间后再上报，updated_at 必须被刷新；列表也能读到这条记录。
	if _, err = env.db.Model("browse_history").Ctx(ctx).
		Data(g.Map{"updated_at": "2020-01-01 00:00:00"}).
		Where("tenant_id", 1).Where("user_id", 3).Where("target_id", 9001).
		Update(); err != nil {
		t.Fatalf("rewind browse time: %v", err)
	}
	response, _ = env.do(http.MethodPost, "/api/v1/browse-history", "tenant-a", appToken, map[string]any{"job_id": 9001})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("refresh status = %d, want 204", response.StatusCode)
	}
	var stored struct {
		UpdatedAt string `orm:"updated_at"`
	}
	if err = env.db.Model("browse_history").Ctx(ctx).
		Fields("updated_at").
		Where("tenant_id", 1).Where("user_id", 3).Where("target_id", 9001).
		Scan(&stored); err != nil {
		t.Fatalf("scan browse time: %v", err)
	}
	if stored.UpdatedAt == "2020-01-01 00:00:00" || stored.UpdatedAt == "" {
		t.Fatalf("updated_at = %q, want refreshed", stored.UpdatedAt)
	}

	response, body = env.do(http.MethodGet, "/api/v1/browse-history", "tenant-a", appToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, body=%+v", response.StatusCode, body)
	}
	list := decodeData[apicatalog.BrowseHistoryListResult](t, body)
	if list.Total != 1 || len(list.List) != 1 || list.List[0].Job.ID != 9001 {
		t.Fatalf("history = %+v, want only job 9001", list)
	}
}
