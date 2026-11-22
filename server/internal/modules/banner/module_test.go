package banner_test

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

	apibanners "recruit/server/api/v1/banners"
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

	path := filepath.Join(t.TempDir(), "banner.db")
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

	s := g.Server("banner-test-" + trace.New())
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
			end_at TEXT,
			view_count INTEGER NOT NULL DEFAULT 0,
			click_count INTEGER NOT NULL DEFAULT 0,
			subtitle TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(context.Background(), statement); err != nil {
			t.Fatalf("schema: %v", err)
		}
	}
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	insert := func(row g.Map) {
		if _, err := db.Model("banner").Ctx(context.Background()).Data(row).Insert(); err != nil {
			t.Fatalf("seed banner: %v", err)
		}
	}
	const seededAt = "2026-11-01 00:00:00"

	insert(g.Map{"id": 1, "tenant_id": 1, "title": "长期轮播", "image_url": "https://cdn.example.com/1.jpg", "link_type": "page", "link_value": "home", "sort": 10, "status": "enabled", "position": "home_top", "client": "all", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 2, "tenant_id": 1, "title": "未开始", "image_url": "https://cdn.example.com/2.jpg", "link_type": "none", "sort": 20, "status": "enabled", "position": "home_top", "client": "all", "start_at": "2030-01-01 00:00:00", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 3, "tenant_id": 1, "title": "已结束", "image_url": "https://cdn.example.com/3.jpg", "link_type": "none", "sort": 30, "status": "enabled", "position": "home_top", "client": "all", "end_at": "2020-01-01 00:00:00", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 4, "tenant_id": 1, "title": "停用素材", "image_url": "https://cdn.example.com/4.jpg", "link_type": "none", "sort": 5, "status": "disabled", "position": "home_top", "client": "all", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 5, "tenant_id": 1, "title": "Web 专属", "image_url": "https://cdn.example.com/5.jpg", "link_type": "none", "sort": 5, "status": "enabled", "position": "home_top", "client": "web", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 6, "tenant_id": 1, "title": "中部运营位", "image_url": "https://cdn.example.com/6.jpg", "link_type": "none", "sort": 1, "status": "enabled", "position": "home_middle", "client": "all", "created_at": seededAt, "updated_at": seededAt})
	insert(g.Map{"id": 7, "tenant_id": 2, "title": "B 租户素材", "image_url": "https://cdn.example.com/7.jpg", "link_type": "none", "sort": 1, "status": "enabled", "position": "home_top", "client": "all", "created_at": seededAt, "updated_at": seededAt})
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

func TestPublicListOnlyActive(t *testing.T) {
	env := newEnv(t)

	response, body := env.do(http.MethodGet, "/api/v1/banners?position=home_top", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	data := decodeData[apibanners.PublicListResult](t, body)
	if len(data.List) != 1 || data.List[0].ID != 1 {
		t.Fatalf("list=%+v, want only banner 1", data.List)
	}
	if data.ServerTime == "" {
		t.Fatal("server_time is empty")
	}

	response, body = env.do(http.MethodGet, "/api/v1/banners?position=home_top&client=web", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("web status=%d env=%+v", response.StatusCode, body)
	}
	data = decodeData[apibanners.PublicListResult](t, body)
	if len(data.List) != 2 || data.List[0].ID != 5 || data.List[1].ID != 1 {
		t.Fatalf("web list=%+v, want [5,1]（sort 5 在前，all 与 web 合并）", data.List)
	}
}

func TestPublicListPositionRequired(t *testing.T) {
	env := newEnv(t)

	response, _ := env.do(http.MethodGet, "/api/v1/banners", "tenant-a", "", nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing position status=%d, want 400", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/api/v1/banners?position=not_exist", "tenant-a", "", nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid position status=%d, want 400", response.StatusCode)
	}
}

func TestAdminListFilters(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do(http.MethodGet, "/admin/v1/banners", "tenant-a", admin, nil)
	data := decodeData[apibanners.PageResult](t, body)
	if data.Total != 6 || len(data.List) != 6 {
		t.Fatalf("total=%d len=%d, want 6（B 租户不串数据）", data.Total, len(data.List))
	}

	_, body = env.do(http.MethodGet, "/admin/v1/banners?status=disabled", "tenant-a", admin, nil)
	data = decodeData[apibanners.PageResult](t, body)
	if data.Total != 1 || data.List[0].ID != 4 {
		t.Fatalf("disabled list=%+v, want banner 4", data.List)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/banners?keyword=轮播", "tenant-a", admin, nil)
	data = decodeData[apibanners.PageResult](t, body)
	if data.Total != 1 || data.List[0].ID != 1 {
		t.Fatalf("keyword list=%+v, want banner 1", data.List)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/banners?active_only=true", "tenant-a", admin, nil)
	data = decodeData[apibanners.PageResult](t, body)
	if data.Total != 3 {
		t.Fatalf("active total=%d, want 3（id 1、5、6 均在窗口内）", data.Total)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/banners?page=2&page_size=2", "tenant-a", admin, nil)
	data = decodeData[apibanners.PageResult](t, body)
	if data.Page != 2 || data.PageSize != 2 || len(data.List) != 2 {
		t.Fatalf("page=%d size=%d len=%d", data.Page, data.PageSize, len(data.List))
	}
}

func TestAdminCreateDefaultsDisabled(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/banners", "tenant-a", admin, g.Map{
		"position": "job_list", "client": "app", "title": "名企直招",
		"image_url": "https://cdn.example.com/new.jpg", "link_type": "company", "link_value": "12",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	created := decodeData[apibanners.Banner](t, body)
	if created.Status != "disabled" || created.Position != "job_list" {
		t.Fatalf("created=%+v, want disabled job_list", created)
	}
	if response.Header.Get("Location") != fmt.Sprintf("/admin/v1/banners/%d", created.ID) {
		t.Fatalf("location=%q", response.Header.Get("Location"))
	}
	row, err := env.db.Model("banner").Ctx(context.Background()).Where("id", created.ID).One()
	if err != nil {
		t.Fatalf("load banner: %v", err)
	}
	if row["tenant_id"].Int() != 1 || row["status"].String() != "disabled" {
		t.Fatalf("db row=%+v", row.Map())
	}
}

func TestAdminCreateValidation(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/banners", "tenant-a", admin, g.Map{
		"position": "job_list", "client": "app", "title": "",
		"image_url": "http://cdn.example.com/x.jpg", "link_type": "none", "link_value": "x",
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	var payload struct {
		Errors []apibanners.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &payload); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	fields := map[string]bool{}
	for _, item := range payload.Errors {
		fields[item.Field] = true
	}
	for _, want := range []string{"title", "image_url", "link_value"} {
		if !fields[want] {
			t.Fatalf("missing field error %q in %+v", want, payload.Errors)
		}
	}
}

func TestAdminUpdatePartialAndClearWindow(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPatch, "/admin/v1/banners/1", "tenant-a", admin, g.Map{"title": "改名后的轮播"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	updated := decodeData[apibanners.Banner](t, body)
	if updated.Title != "改名后的轮播" || updated.Position != "home_top" || updated.LinkValue == nil || *updated.LinkValue != "home" {
		t.Fatalf("updated=%+v, want only title changed", updated)
	}

	response, body = env.do(http.MethodPatch, "/admin/v1/banners/2", "tenant-a", admin, g.Map{"start_at": nil, "status": "enabled"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("clear status=%d env=%+v", response.StatusCode, body)
	}
	cleared := decodeData[apibanners.Banner](t, body)
	if cleared.StartAt != nil {
		t.Fatalf("start_at=%v, want nil", cleared.StartAt)
	}
	row, err := env.db.Model("banner").Ctx(context.Background()).Where("id", 2).One()
	if err != nil {
		t.Fatalf("load banner: %v", err)
	}
	if row["start_at"].String() != "" || !row["start_at"].IsNil() {
		t.Fatalf("db start_at=%v, want NULL", row["start_at"].Val())
	}
}

func TestAdminGetDeleteAndCrossTenant(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodGet, "/admin/v1/banners/1", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get status=%d env=%+v", response.StatusCode, body)
	}
	if got := decodeData[apibanners.Banner](t, body); got.ID != 1 {
		t.Fatalf("id=%d, want 1", got.ID)
	}

	response, _ = env.do(http.MethodGet, "/admin/v1/banners/7", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant get status=%d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodDelete, "/admin/v1/banners/7", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant delete status=%d, want 404", response.StatusCode)
	}

	response, _ = env.do(http.MethodDelete, "/admin/v1/banners/1", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d, want 204", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/admin/v1/banners/1", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete status=%d, want 404", response.StatusCode)
	}
}
