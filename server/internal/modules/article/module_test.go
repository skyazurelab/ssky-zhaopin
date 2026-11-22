package article_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	apiart "recruit/server/api/v1/article"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "article-test-secret"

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

	path := filepath.Join(t.TempDir(), "article.db")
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

	s := g.Server("article-test-" + trace.New())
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
	ddl := `CREATE TABLE article (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		category TEXT NOT NULL DEFAULT 'news',
		title TEXT NOT NULL DEFAULT '',
		summary TEXT NOT NULL DEFAULT '',
		cover_url TEXT NOT NULL DEFAULT '',
		content TEXT NOT NULL DEFAULT '',
		author TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'draft',
		is_top INTEGER NOT NULL DEFAULT 0,
		view_count INTEGER NOT NULL DEFAULT 0,
		published_at DATETIME NULL,
		sort INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`
	if _, err := db.Exec(context.Background(), ddl); err != nil {
		t.Fatalf("create article: %v", err)
	}
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(row g.Map) {
		if _, err := db.Model("article").Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed article: %v", err)
		}
	}
	insert(g.Map{"id": 1, "tenant_id": 1, "category": "news", "title": "春季招聘会圆满结束", "summary": "现场收到 300 份简历", "content": "正文一", "author": "运营", "status": "published", "is_top": 1, "published_at": "2026-11-20 02:00:00", "view_count": 10, "sort": 1, "created_at": "2026-11-19 02:00:00", "updated_at": "2026-11-20 02:00:00"})
	insert(g.Map{"id": 2, "tenant_id": 1, "category": "guide", "title": "简历怎么写才好看", "summary": "三步优化简历", "content": "正文二", "author": "运营", "status": "published", "is_top": 0, "published_at": "2026-11-21 02:00:00", "view_count": 99, "sort": 0, "created_at": "2026-11-20 02:00:00", "updated_at": "2026-11-21 02:00:00"})
	insert(g.Map{"id": 3, "tenant_id": 1, "category": "policy", "title": "就业补贴政策解读", "content": "草稿正文", "author": "运营", "status": "draft", "created_at": "2026-11-21 03:00:00", "updated_at": "2026-11-21 03:00:00"})
	insert(g.Map{"id": 4, "tenant_id": 1, "category": "news", "title": "已下线的旧闻", "content": "旧正文", "author": "运营", "status": "offline", "published_at": "2026-11-01 02:00:00", "created_at": "2026-11-01 02:00:00", "updated_at": "2026-11-05 02:00:00"})
	insert(g.Map{"id": 5, "tenant_id": 2, "category": "news", "title": "B 租户资讯", "content": "B 正文", "author": "运营", "status": "published", "published_at": "2026-11-20 02:00:00", "created_at": "2026-11-20 02:00:00", "updated_at": "2026-11-20 02:00:00"})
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
		Errors []apiart.FieldError `json:"errors"`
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

func TestListPublishedOrderAndFilter(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/articles", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("anonymous list: %d %+v", res.StatusCode, body)
	}
	page := decodeData[apiart.ListResult](t, body)
	if page.Total != 2 || len(page.List) != 2 {
		t.Fatalf("expected 2 published, got %+v", page)
	}
	if page.List[0].ID != 1 || !page.List[0].IsTop {
		t.Fatalf("top article should be first, got %+v", page.List[0])
	}
	if page.List[1].ID != 2 {
		t.Fatalf("unexpected second item: %+v", page.List[1])
	}

	_, body = env.do("GET", "/api/v1/articles?category=guide", "tenant-a", "", nil)
	if page = decodeData[apiart.ListResult](t, body); page.Total != 1 || page.List[0].ID != 2 {
		t.Fatalf("category filter failed: %+v", page)
	}

	_, body = env.do("GET", "/api/v1/articles?keyword=简历", "tenant-a", "", nil)
	if page = decodeData[apiart.ListResult](t, body); page.Total != 2 {
		t.Fatalf("keyword should match title and summary: %+v", page)
	}

	_, body = env.do("GET", "/api/v1/articles?keyword=现场收到", "tenant-a", "", nil)
	if page = decodeData[apiart.ListResult](t, body); page.Total != 1 || page.List[0].ID != 1 {
		t.Fatalf("summary keyword filter failed: %+v", page)
	}

	res, body = env.do("GET", "/api/v1/articles?category=bogus", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["category"] {
		t.Fatalf("bogus category should be 422, got %d %+v", res.StatusCode, body)
	}

	_, body = env.do("GET", "/api/v1/articles", "tenant-b", "", nil)
	if page = decodeData[apiart.ListResult](t, body); page.Total != 1 || page.List[0].ID != 5 {
		t.Fatalf("tenant isolation failed: %+v", page)
	}
}

func TestGetPublishedIncrementsView(t *testing.T) {
	env := newEnv(t)

	res, body := env.do("GET", "/api/v1/articles/1", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("detail: %d %+v", res.StatusCode, body)
	}
	item := decodeData[apiart.Article](t, body)
	if item.Content != "正文一" || item.ViewCount != 11 {
		t.Fatalf("unexpected detail: %+v", item)
	}
	if item.PublishedAt == nil || *item.PublishedAt != "2026-11-20T10:00:00+08:00" {
		t.Fatalf("published_at not formatted: %+v", item.PublishedAt)
	}

	var stored struct {
		ViewCount int `orm:"view_count"`
	}
	if err := env.db.Model("article").Ctx(context.Background()).Unscoped().Where("id", 1).Scan(&stored); err != nil {
		t.Fatalf("read article: %v", err)
	}
	if stored.ViewCount != 11 {
		t.Fatalf("view_count should be 11, got %d", stored.ViewCount)
	}

	res, _ = env.do("GET", "/api/v1/articles/3", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("draft should be 404, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/api/v1/articles/5", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant should be 404, got %d", res.StatusCode)
	}
}

func TestAdminListSortAndGet(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("GET", "/admin/v1/articles", "tenant-a", admin, nil)
	if page := decodeData[apiart.ListResult](t, body); page.Total != 4 {
		t.Fatalf("admin should see 4, got %+v", page)
	}

	_, body = env.do("GET", "/admin/v1/articles?status=draft", "tenant-a", admin, nil)
	page := decodeData[apiart.ListResult](t, body)
	if page.Total != 1 || page.List[0].ID != 3 {
		t.Fatalf("status filter failed: %+v", page)
	}

	_, body = env.do("GET", "/admin/v1/articles?sort=-view_count", "tenant-a", admin, nil)
	page = decodeData[apiart.ListResult](t, body)
	if page.List[0].ID != 2 {
		t.Fatalf("sort by view_count failed: %+v", page.List[0])
	}

	_, body = env.do("GET", "/admin/v1/articles/3", "tenant-a", admin, nil)
	item := decodeData[apiart.Article](t, body)
	if item.Content != "草稿正文" || item.Status != "draft" {
		t.Fatalf("admin detail failed: %+v", item)
	}

	res, _ := env.do("GET", "/admin/v1/articles/5", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant admin detail should be 404, got %d", res.StatusCode)
	}
}

func TestCreateValidationAndPublishFlag(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/articles", "tenant-a", admin, map[string]any{})
	fields := fieldSet(t, body)
	if res.StatusCode != http.StatusUnprocessableEntity || !fields["category"] || !fields["title"] || !fields["content"] {
		t.Fatalf("empty create should be 422, got %d %+v", res.StatusCode, fields)
	}

	res, body = env.do("POST", "/admin/v1/articles", "tenant-a", admin, map[string]any{
		"category": "news", "title": "新资讯标题", "content": "新正文", "cover_url": "http://insecure.example.com/a.png",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["cover_url"] {
		t.Fatalf("non-https cover should be 422, got %d", res.StatusCode)
	}

	res, body = env.do("POST", "/admin/v1/articles", "tenant-a", admin, map[string]any{
		"category": "news", "title": "新资讯标题", "content": "新正文", "publish": true,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiart.Article](t, body)
	if created.Status != "published" || created.PublishedAt == nil {
		t.Fatalf("publish=true should publish: %+v", created)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/articles/%d", created.ID) {
		t.Fatalf("location wrong: %q", loc)
	}

	_, body = env.do("GET", "/api/v1/articles", "tenant-a", "", nil)
	if page := decodeData[apiart.ListResult](t, body); page.Total != 3 {
		t.Fatalf("new published article should be visible: %+v", page)
	}
}

func TestPublishIdempotentAndOffline(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("POST", "/admin/v1/articles/3/publish", "tenant-a", admin, nil)
	first := decodeData[apiart.ActionResult](t, body)
	if first.Status != "published" || first.PublishedAt == nil {
		t.Fatalf("publish failed: %+v", first)
	}

	_, body = env.do("POST", "/admin/v1/articles/3/publish", "tenant-a", admin, nil)
	second := decodeData[apiart.ActionResult](t, body)
	if second.PublishedAt == nil || *second.PublishedAt != *first.PublishedAt {
		t.Fatalf("repeat publish should be idempotent: %+v vs %+v", first, second)
	}

	res, body := env.do("POST", "/admin/v1/articles/3/offline", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("offline: %d %+v", res.StatusCode, body)
	}
	if got := decodeData[apiart.ActionResult](t, body); got.Status != "offline" {
		t.Fatalf("offline status wrong: %+v", got)
	}

	res, _ = env.do("POST", "/admin/v1/articles/3/offline", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("offline twice should be 409, got %d", res.StatusCode)
	}

	res, _ = env.do("GET", "/api/v1/articles/3", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("offline article should be 404 on C side, got %d", res.StatusCode)
	}

	res, _ = env.do("POST", "/admin/v1/articles/9999/publish", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing article publish should be 404, got %d", res.StatusCode)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("PATCH", "/admin/v1/articles/2", "tenant-a", admin, map[string]any{
		"title": "简历优化指南", "is_top": true, "sort": 5,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch: %d %+v", res.StatusCode, body)
	}
	updated := decodeData[apiart.Article](t, body)
	if updated.Title != "简历优化指南" || !updated.IsTop || updated.Sort != 5 || updated.Content != "正文二" {
		t.Fatalf("partial update failed: %+v", updated)
	}

	res, body = env.do("PATCH", "/admin/v1/articles/2", "tenant-a", admin, map[string]any{"title": "x"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["title"] {
		t.Fatalf("short title should be 422, got %d", res.StatusCode)
	}

	res, _ = env.do("DELETE", "/admin/v1/articles/2", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("delete published should be 409, got %d", res.StatusCode)
	}

	if _, body := env.do("POST", "/admin/v1/articles/2/offline", "tenant-a", admin, nil); body.Code != 0 {
		t.Fatalf("offline before delete: %+v", body)
	}
	res, _ = env.do("DELETE", "/admin/v1/articles/2", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete should be 204, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/articles/2", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted article should be 404, got %d", res.StatusCode)
	}
}

func TestAdminScopeOnly(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)
	res, _ := env.do("GET", "/admin/v1/articles", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/articles", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}
