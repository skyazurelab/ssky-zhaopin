package home_test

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

	apihome "recruit/server/api/v1/home"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const testSecret = "catalog-test-secret"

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
	if code == "tenant-a" {
		return tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

type testEnv struct {
	t    *testing.T
	base string
	db   gdb.DB
}

func newEnv(t *testing.T, withNotice bool) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)

	path := filepath.Join(t.TempDir(), "home.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedHome(t, db, withNotice)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("home-test-" + trace.New())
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

func seedHome(t *testing.T, db gdb.DB, withNotice bool) {
	t.Helper()
	ctx := context.Background()
	statements := []string{
		`CREATE TABLE banner (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			image_url TEXT NOT NULL,
			link_type TEXT NOT NULL DEFAULT '',
			link_value TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			position TEXT NOT NULL DEFAULT 'home_banner',
			client TEXT NOT NULL DEFAULT 'all',
			start_at TEXT,
			end_at TEXT
		)`,
		`CREATE TABLE article (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'draft',
			is_top INTEGER NOT NULL DEFAULT 0,
			published_at TEXT,
			sort INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE job_category (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			icon TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled'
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
		`CREATE TABLE user_notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			receiver_type TEXT NOT NULL,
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
	}
	if withNotice {
		statements = append(statements, `CREATE TABLE notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL,
			content TEXT,
			target_type INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'draft',
			published_at TEXT,
			is_pinned INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`)
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create table: %v\n%s", err, statement)
		}
	}

	const at = "2026-11-18 10:00:00"
	insert := func(table string, data g.Map) {
		t.Helper()
		// Unscoped 关闭自动软时间，避免 sqlite 把时间列写成 0。
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}

	insert("region", g.Map{"code": "310100", "name": "上海", "level": 2, "parent_code": "310000", "province_code": "310000", "city_code": "310100"})
	insert("company", g.Map{"id": 10, "tenant_id": 1, "status": "active", "name": "Acme 科技", "short_name": "Acme", "logo": "https://cdn.example.com/10.png", "city_code": "310100", "district_code": "310115"})
	insert("company_auth", g.Map{"tenant_id": 1, "company_id": 10, "status": "approved"})
	insert("job_category", g.Map{"id": 20, "parent_id": 0, "name": "技术", "sort": 1, "status": "enabled"})
	insert("job_category", g.Map{"id": 21, "parent_id": 20, "name": "后端开发", "sort": 1, "status": "enabled"})
	insert("job_category", g.Map{"id": 22, "parent_id": 0, "name": "产品", "sort": 2, "status": "enabled"})
	insert("job_category", g.Map{"id": 23, "parent_id": 0, "name": "停用分类", "sort": 0, "status": "disabled"})

	insert("job", g.Map{"id": 9001, "tenant_id": 1, "status": "published", "company_id": 10, "title": "Go 后端工程师", "category_id": 21, "city_code": "310100", "district_code": "310115", "is_top": 1, "refreshed_at": at, "published_at": at, "created_at": at, "updated_at": at})
	insert("job", g.Map{"id": 9002, "tenant_id": 1, "status": "draft", "company_id": 10, "title": "草稿职位", "category_id": 21, "city_code": "310100", "created_at": at, "updated_at": at})

	insert("banner", g.Map{"id": 1, "tenant_id": 1, "title": "金秋招聘季", "image_url": "https://cdn.example.com/b1.jpg", "link_type": "activity", "link_value": "9", "sort": 1, "status": "enabled", "position": "home_banner", "client": "all"})
	insert("banner", g.Map{"id": 2, "tenant_id": 1, "title": "求职指南", "image_url": "https://cdn.example.com/b2.jpg", "link_type": "article", "link_value": "21", "sort": 2, "status": "enabled", "position": "home_banner", "client": "user"})
	insert("banner", g.Map{"id": 3, "tenant_id": 1, "title": "企业版", "image_url": "https://cdn.example.com/b3.jpg", "link_type": "none", "sort": 3, "status": "enabled", "position": "home_banner", "client": "company"})
	insert("banner", g.Map{"id": 4, "tenant_id": 1, "title": "停用", "image_url": "https://cdn.example.com/b4.jpg", "link_type": "none", "sort": 4, "status": "disabled", "position": "home_banner", "client": "all"})
	insert("banner", g.Map{"id": 5, "tenant_id": 1, "title": "已过期", "image_url": "https://cdn.example.com/b5.jpg", "link_type": "none", "sort": 5, "status": "enabled", "position": "home_banner", "client": "all", "end_at": "2020-01-01 00:00:00"})

	insert("article", g.Map{"id": 21, "tenant_id": 1, "title": "面试官最在意的三件事", "summary": "面试准备清单", "cover_url": "https://cdn.example.com/a21.jpg", "content": "正文", "status": "published", "is_top": 0, "published_at": "2026-11-18 02:00:00"})
	insert("article", g.Map{"id": 22, "tenant_id": 1, "title": "秋招时间表", "content": "正文", "status": "published", "is_top": 1, "published_at": "2026-11-17 02:00:00"})
	insert("article", g.Map{"id": 23, "tenant_id": 1, "title": "草稿文章", "content": "正文", "status": "draft"})

	if withNotice {
		insert("notice", g.Map{"id": 7, "tenant_id": 1, "title": "平台服务协议更新", "content": "内容", "target_type": 1, "status": "published", "published_at": "2026-11-15 01:00:00", "is_pinned": 1, "created_at": at, "updated_at": at})
		insert("notice", g.Map{"id": 8, "tenant_id": 1, "title": "求职者公告", "content": "内容", "target_type": 2, "status": "published", "published_at": "2026-11-16 01:00:00", "is_pinned": 0, "created_at": at, "updated_at": at})
		insert("notice", g.Map{"id": 9, "tenant_id": 1, "title": "企业公告", "content": "内容", "target_type": 3, "status": "published", "published_at": "2026-11-17 01:00:00", "is_pinned": 0, "created_at": at, "updated_at": at})
		insert("notice", g.Map{"id": 10, "tenant_id": 1, "title": "草稿公告", "content": "内容", "target_type": 1, "status": "draft", "is_pinned": 0, "created_at": at, "updated_at": at})
	}

	insert("user_notice", g.Map{"tenant_id": 1, "receiver_type": "user", "receiver_id": 1001, "title": "投递通过", "is_read": 0, "created_at": at, "updated_at": at})
	insert("user_notice", g.Map{"tenant_id": 1, "receiver_type": "user", "receiver_id": 1001, "title": "面试邀请", "is_read": 0, "created_at": at, "updated_at": at})
	insert("user_notice", g.Map{"tenant_id": 1, "receiver_type": "user", "receiver_id": 1001, "title": "已读通知", "is_read": 1, "created_at": at, "updated_at": at})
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

func (e *testEnv) get(path, tenant, token string) (*http.Response, envelope) {
	e.t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.base+path, nil)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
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

func decodeHome(t *testing.T, env envelope) apihome.HomeResult {
	t.Helper()
	var data apihome.HomeResult
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode home %s: %v", env.Data, err)
	}
	return data
}

func TestHomeAnonymousFeed(t *testing.T) {
	env := newEnv(t, true)
	response, body := env.get("/api/v1/home", "tenant-a", "")
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}

	data := decodeHome(t, body)
	if len(data.Banners) != 2 {
		t.Fatalf("banners = %+v, want 2（company/停用/过期都不返回）", data.Banners)
	}
	if data.Banners[0].Title == nil || *data.Banners[0].Title != "金秋招聘季" {
		t.Fatalf("first banner = %+v, want 金秋招聘季", data.Banners[0])
	}
	if *data.Banners[0].LinkValue != "9" {
		t.Fatalf("banner link_value = %q", *data.Banners[0].LinkValue)
	}

	if len(data.QuickEntries) != 3 {
		t.Fatalf("quick_entries = %+v, want 3", data.QuickEntries)
	}

	if len(data.Categories) != 2 {
		t.Fatalf("categories = %+v, want 2 个一级分类（停用与子级不返回）", data.Categories)
	}
	if data.Categories[0].ID != 20 || data.Categories[0].Name != "技术" {
		t.Fatalf("first category = %+v, want 20/技术", data.Categories[0])
	}

	if len(data.RecommendJobs) != 1 {
		t.Fatalf("recommend_jobs = %+v, want 1（草稿不返回）", data.RecommendJobs)
	}
	job := data.RecommendJobs[0]
	if job.ID != 9001 || job.Title != "Go 后端工程师" || job.Company.Name != "Acme 科技" {
		t.Fatalf("job = %+v, want 9001/Go 后端工程师/Acme 科技", job)
	}

	if len(data.LatestArticles) != 2 {
		t.Fatalf("articles = %+v, want 2（草稿不返回）", data.LatestArticles)
	}
	// 置顶优先：22 在前。
	if data.LatestArticles[0].ID != 22 || data.LatestArticles[1].ID != 21 {
		t.Fatalf("article order = [%d, %d], want [22, 21]", data.LatestArticles[0].ID, data.LatestArticles[1].ID)
	}
	if !strings.HasSuffix(data.LatestArticles[1].PublishedAt, "+08:00") {
		t.Fatalf("published_at = %q, want RFC3339 +08:00", data.LatestArticles[1].PublishedAt)
	}

	if len(data.Notices) != 2 {
		t.Fatalf("notices = %+v, want 2（企业公告与草稿不返回）", data.Notices)
	}
	if !data.Notices[0].IsPinned || data.Notices[0].ID != 7 {
		t.Fatalf("first notice = %+v, want 置顶的 7", data.Notices[0])
	}

	if data.UnreadNotificationCount != nil {
		t.Fatalf("unread = %v, want null（未登录）", *data.UnreadNotificationCount)
	}
	if len(data.Degraded) != 0 {
		t.Fatalf("degraded = %v, want []", data.Degraded)
	}
	if data.ServerTime == "" {
		t.Fatal("server_time is empty")
	}
}

func TestHomeWithLoginReturnsUnread(t *testing.T) {
	env := newEnv(t, true)
	token := env.token(1, "1001", consts.ScopeApp)
	response, body := env.get("/api/v1/home", "tenant-a", token)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}
	data := decodeHome(t, body)
	if data.UnreadNotificationCount == nil || *data.UnreadNotificationCount != 2 {
		t.Fatalf("unread = %v degraded=%v, want 2", data.UnreadNotificationCount, data.Degraded)
	}
}

func TestHomeInvalidCityCodeAndLimits(t *testing.T) {
	env := newEnv(t, true)
	for _, path := range []string{
		"/api/v1/home?city_code=3101",
		"/api/v1/home?city_code=abcdef",
		"/api/v1/home?job_limit=0",
		"/api/v1/home?job_limit=21",
		"/api/v1/home?article_limit=11",
	} {
		response, body := env.get(path, "tenant-a", "")
		if response.StatusCode != http.StatusBadRequest || body.Code != consts.CodeBadRequest {
			t.Fatalf("%s status = %d, body=%+v, want 400", path, response.StatusCode, body)
		}
	}
}

func TestHomeDegradesWhenBlockFails(t *testing.T) {
	env := newEnv(t, false)
	response, body := env.get("/api/v1/home", "tenant-a", "")
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200（区块失败不得影响整体）", response.StatusCode, body)
	}
	data := decodeHome(t, body)
	found := false
	for _, name := range data.Degraded {
		if name == "notices" {
			found = true
		}
	}
	if !found {
		t.Fatalf("degraded = %v, want 含 notices", data.Degraded)
	}
	if len(data.Notices) != 0 {
		t.Fatalf("notices = %+v, want 空数组", data.Notices)
	}
	if len(data.Banners) == 0 || len(data.RecommendJobs) == 0 {
		t.Fatalf("其他区块应正常返回：banners=%d jobs=%d", len(data.Banners), len(data.RecommendJobs))
	}
}
