package adminusers_test

import (
	"bytes"
	"context"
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

	apiu "recruit/server/api/v1/adminuser"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	permissionrepo "recruit/server/internal/repository/permission"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "adminusers-test-secret"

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
	testkit.SeedAdminPermission(t, db)
	seedFixtures(t, db)
	dbtest.SyncIdentity(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })
	permissionrepo.InvalidateCache(context.Background())
	t.Cleanup(func() { permissionrepo.InvalidateCache(context.Background()) })

	s := g.Server("adminusers-test-" + trace.New())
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

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	insert("admin_role", g.Map{"id": 10, "tenant_id": 1, "name": "招聘专员", "code": "recruiter", "description": "负责职位发布", "is_system": 0, "permission_json": `["job_post.list","resume.list"]`, "status": "enabled"})
	insert("admin_role", g.Map{"id": 11, "tenant_id": 1, "name": "面试官", "code": "interviewer", "is_system": 0, "permission_json": `["interview.list"]`, "status": "enabled"})
	insert("admin_user", g.Map{"id": 3, "tenant_id": 1, "username": "13800138001", "password_hash": "x", "name": "李四", "phone": "13800138001", "email": "lisi@example.com", "role_id": 10, "status": "active"})
	insert("admin_user", g.Map{"id": 4, "tenant_id": 1, "username": "13800138002", "password_hash": "x", "name": "王五", "phone": "13800138002", "role_id": 11, "status": "active"})
	insert("admin_user_role", g.Map{"tenant_id": 1, "admin_user_id": 3, "role_id": 10})
	insert("admin_user_role", g.Map{"tenant_id": 1, "admin_user_id": 4, "role_id": 11})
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
		Errors []apiu.FieldError `json:"errors"`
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

func TestListAndFilterUsers(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/users", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list: %d %+v", res.StatusCode, body)
	}
	page := decodeData[apiu.Page](t, body)
	if page.Total != 3 || len(page.List) != 3 {
		t.Fatalf("expected 3 users, got %+v", page)
	}
	if len(page.List[1].Roles) == 0 || page.List[1].Roles[0].Code != "recruiter" {
		t.Fatalf("roles missing: %+v", page.List[1])
	}

	_, body = env.do("GET", "/admin/v1/users?keyword=李四", "tenant-a", admin, nil)
	if page = decodeData[apiu.Page](t, body); page.Total != 1 || page.List[0].ID != 3 {
		t.Fatalf("keyword filter failed: %+v", page)
	}
	_, body = env.do("GET", "/admin/v1/users?role_id=10", "tenant-a", admin, nil)
	if page = decodeData[apiu.Page](t, body); page.Total != 1 || page.List[0].ID != 3 {
		t.Fatalf("role filter failed: %+v", page)
	}
	res, body = env.do("GET", "/admin/v1/users?status=bogus", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("bogus status should be 422, got %d %+v", res.StatusCode, body)
	}

	app := env.token(1, "501", consts.ScopeApp)
	res, _ = env.do("GET", "/admin/v1/users", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/users", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}

func TestCreateUser(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/users", "tenant-a", admin, map[string]any{"username": "123", "name": "x"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid create should be 422, got %d %+v", res.StatusCode, body)
	}
	fields := fieldSet(t, body)
	if !fields["username"] || !fields["name"] || !fields["phone"] || !fields["role_ids"] {
		t.Fatalf("missing field errors: %+v", fields)
	}

	res, body = env.do("POST", "/admin/v1/users", "tenant-a", admin, map[string]any{
		"username": "13800138001", "name": "重复账号", "phone": "13800138001", "role_ids": []int64{10},
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate username should be 409, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/users", "tenant-a", admin, map[string]any{
		"username": "13800138009", "name": "赵六", "phone": "13800138009", "email": "zhaoliu@example.com", "role_ids": []int64{10, 11},
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiu.CreateResult](t, body)
	if created.InitialPassword == nil || len(*created.InitialPassword) != 12 {
		t.Fatalf("initial password missing: %+v", created)
	}
	if created.Status != "active" || len(created.Roles) != 2 {
		t.Fatalf("unexpected created user: %+v", created)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/users/%d", created.ID) {
		t.Fatalf("location wrong: %q", loc)
	}

	res, body = env.do("POST", "/admin/v1/users", "tenant-a", admin, map[string]any{
		"username": "13800138010", "name": "钱七", "phone": "13800138010", "password": "pass12345", "role_ids": []int64{999},
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["role_ids"] {
		t.Fatalf("unknown role should be 422, got %d %+v", res.StatusCode, body)
	}
}

func TestUpdateUserAndSelfProtection(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("PATCH", "/admin/v1/users/3", "tenant-a", admin, map[string]any{"name": "李四四", "email": "lisi2@example.com"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch: %d %+v", res.StatusCode, body)
	}
	updated := decodeData[apiu.User](t, body)
	if updated.Name != "李四四" || updated.Email == nil || *updated.Email != "lisi2@example.com" {
		t.Fatalf("update failed: %+v", updated)
	}

	res, body = env.do("PATCH", "/admin/v1/users/3", "tenant-a", admin, map[string]any{"role_ids": []int64{11}})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("replace roles: %d %+v", res.StatusCode, body)
	}
	if updated = decodeData[apiu.User](t, body); len(updated.Roles) != 1 || updated.Roles[0].ID != 11 {
		t.Fatalf("roles not replaced: %+v", updated)
	}

	res, _ = env.do("PATCH", "/admin/v1/users/3", "tenant-a", admin, map[string]any{"role_ids": []int64{}})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("empty role_ids should be 422, got %d", res.StatusCode)
	}
	res, _ = env.do("PATCH", "/admin/v1/users/1", "tenant-a", admin, map[string]any{"role_ids": []int64{11}})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("changing own roles should be 403, got %d", res.StatusCode)
	}
	res, _ = env.do("PATCH", "/admin/v1/users/9999", "tenant-a", admin, map[string]any{"name": "无人"})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing user should be 404, got %d", res.StatusCode)
	}
}

func TestSetStatus(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/users/3/status", "tenant-a", admin, map[string]any{"status": "bogus"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("bogus status should be 422, got %d %+v", res.StatusCode, body)
	}
	res, _ = env.do("POST", "/admin/v1/users/1/status", "tenant-a", admin, map[string]any{"status": "disabled"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("disabling self should be 409, got %d", res.StatusCode)
	}
	res, body = env.do("POST", "/admin/v1/users/3/status", "tenant-a", admin, map[string]any{"status": "disabled", "reason": "离职"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("disable: %d %+v", res.StatusCode, body)
	}
	if user := decodeData[apiu.User](t, body); user.Status != "disabled" {
		t.Fatalf("status not updated: %+v", user)
	}
	res, body = env.do("POST", "/admin/v1/users/3/status", "tenant-a", admin, map[string]any{"status": "active"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("enable: %d %+v", res.StatusCode, body)
	}
	if user := decodeData[apiu.User](t, body); user.Status != "active" {
		t.Fatalf("status not restored: %+v", user)
	}
}

func TestRolesCRUDAndPermissionTree(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("GET", "/admin/v1/roles", "tenant-a", admin, nil)
	roles := decodeData[apiu.RoleList](t, body)
	if len(roles.List) != 3 {
		t.Fatalf("expected 3 roles, got %+v", roles.List)
	}
	for _, role := range roles.List {
		if role.ID == 10 && (role.UserCount != 1 || len(role.PermissionCodes) != 2) {
			t.Fatalf("role 10 aggregate wrong: %+v", role)
		}
	}

	res, body := env.do("POST", "/admin/v1/roles", "tenant-a", admin, map[string]any{"code": "Bad", "name": "x", "permission_codes": []string{"nope.code"}})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid role should be 422, got %d %+v", res.StatusCode, body)
	}
	fields := fieldSet(t, body)
	if !fields["code"] || !fields["name"] || !fields["permission_codes"] {
		t.Fatalf("missing field errors: %+v", fields)
	}

	res, body = env.do("POST", "/admin/v1/roles", "tenant-a", admin, map[string]any{"code": "recruiter", "name": "重复角色"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate code should be 409, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/roles", "tenant-a", admin, map[string]any{
		"code": "operator", "name": "运营专员", "description": "内容运营", "permission_codes": []string{"article.read", "job_fair.read"},
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create role: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiu.Role](t, body)
	if created.IsSystem || len(created.PermissionCodes) != 2 {
		t.Fatalf("unexpected role: %+v", created)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/roles/%d", created.ID) {
		t.Fatalf("location wrong: %q", loc)
	}

	res, body = env.do("PATCH", fmt.Sprintf("/admin/v1/roles/%d", created.ID), "tenant-a", admin, map[string]any{"name": "运营主管", "permission_codes": []string{"article.read"}})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch role: %d %+v", res.StatusCode, body)
	}
	if updated := decodeData[apiu.Role](t, body); updated.Name != "运营主管" || len(updated.PermissionCodes) != 1 {
		t.Fatalf("role update failed: %+v", updated)
	}

	if _, err := env.db.Model("admin_role").Ctx(context.Background()).Unscoped().Data(g.Map{"is_system": 1}).Where("id", 1).Update(); err != nil {
		t.Fatalf("mark system role: %v", err)
	}
	res, _ = env.do("PATCH", "/admin/v1/roles/1", "tenant-a", admin, map[string]any{"code": "new_admin"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("changing system role code should be 409, got %d", res.StatusCode)
	}

	_, body = env.do("GET", "/admin/v1/permissions/tree", "tenant-a", admin, nil)
	tree := decodeData[apiu.PermissionTree](t, body)
	if len(tree.List) == 0 {
		t.Fatalf("permission tree empty")
	}
	foundJobPost := false
	for _, node := range tree.List {
		if node.Code == "job_post" && len(node.Children) > 0 {
			foundJobPost = true
		}
		if node.Code == "platform_tenant" {
			t.Fatalf("platform permissions should not leak into tenant tree")
		}
	}
	if !foundJobPost {
		t.Fatalf("job_post node missing: %+v", tree.List)
	}
}

func TestDeleteRole(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	ctx := context.Background()

	res, body := env.do("POST", "/admin/v1/roles", "tenant-a", admin, map[string]any{
		"code": "temp_role", "name": "临时角色", "permission_codes": []string{"article.read"},
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create role: %d %+v", res.StatusCode, body)
	}
	created := decodeData[apiu.Role](t, body)
	path := fmt.Sprintf("/admin/v1/roles/%d", created.ID)

	if _, err := env.db.Model("admin_user_role").Ctx(ctx).Unscoped().Data(g.Map{
		"tenant_id": 1, "admin_user_id": 4, "role_id": created.ID,
	}).Insert(); err != nil {
		t.Fatalf("seed user role link: %v", err)
	}
	res, body = env.do("DELETE", path, "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict || !strings.Contains(body.Msg, "1 个账号") {
		t.Fatalf("role in use should be 409, got %d %+v", res.StatusCode, body)
	}
	if _, err := env.db.Model("admin_user_role").Ctx(ctx).Unscoped().
		Where("admin_user_id", 4).Where("role_id", created.ID).Delete(); err != nil {
		t.Fatalf("clean user role link: %v", err)
	}

	res, _ = env.do("DELETE", "/admin/v1/roles/1", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("system role should be 409, got %d", res.StatusCode)
	}
	res, _ = env.do("DELETE", "/admin/v1/roles/9999", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing role should be 404, got %d", res.StatusCode)
	}

	interviewer := env.token(1, "4", consts.ScopeAdmin)
	res, _ = env.do("DELETE", path, "tenant-a", interviewer, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("role without role.delete should be 403, got %d", res.StatusCode)
	}

	if _, err := env.db.Model("admin_user_role").Ctx(ctx).Unscoped().Data(g.Map{
		"tenant_id": 1, "admin_user_id": 9999, "role_id": created.ID,
	}).Insert(); err != nil {
		t.Fatalf("seed orphan link: %v", err)
	}
	res, body = env.do("DELETE", path, "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete role: %d %+v", res.StatusCode, body)
	}
	if count, err := env.db.Model("admin_role").Ctx(ctx).Unscoped().Where("id", created.ID).Count(); err != nil || count != 0 {
		t.Fatalf("role row should be gone, count=%d err=%v", count, err)
	}
	if count, err := env.db.Model("admin_user_role").Ctx(ctx).Unscoped().Where("role_id", created.ID).Count(); err != nil || count != 0 {
		t.Fatalf("role links should be gone, count=%d err=%v", count, err)
	}
}

func TestMenusFollowPermissions(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("GET", "/admin/v1/menus", "tenant-a", admin, nil)
	menus := decodeData[apiu.MenuList](t, body)
	if len(menus.List) < 4 {
		t.Fatalf("wildcard admin should see full menu: %+v", menus.List)
	}
	hasSystem := false
	for _, item := range menus.List {
		if item.Path == "/system" {
			hasSystem = true
		}
	}
	if !hasSystem {
		t.Fatalf("wildcard admin should see system menu: %+v", menus.List)
	}

	interviewer := env.token(1, "4", consts.ScopeAdmin)
	_, body = env.do("GET", "/admin/v1/menus", "tenant-a", interviewer, nil)
	menus = decodeData[apiu.MenuList](t, body)
	if len(menus.List) != 1 || menus.List[0].Path != "/recruit" {
		t.Fatalf("interviewer menu should be limited: %+v", menus.List)
	}
	for _, child := range menus.List[0].Children {
		if child.Path != "/recruit/interviews" {
			t.Fatalf("unexpected child menu: %+v", menus.List[0].Children)
		}
	}

	res, _ := env.do("GET", "/admin/v1/menus", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}

// TestMenuPathsMatchFeatureRoutes 守住 §9 风险 13：菜单叶子 path 必须在前端注册表存在。
// 新增、改名或删除页面时同步改这里的清单，忘记注册路由会在 CI 暴露。
func TestMenuPathsMatchFeatureRoutes(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	_, body := env.do("GET", "/admin/v1/menus", "tenant-a", admin, nil)
	menus := decodeData[apiu.MenuList](t, body)

	known := map[string]bool{
		"/dashboard":                     true,
		"/recruit/jobs":                  true,
		"/recruit/resumes":               true,
		"/recruit/applications":          true,
		"/recruit/interviews":            true,
		"/recruit/job-seekers":           true,
		"/recruit/companies":             true,
		"/content/articles":              true,
		"/content/job-fairs":             true,
		"/content/moderation":            true,
		"/content/banners":               true,
		"/content/live-rooms":            true,
		"/content/red-packets":           true,
		"/content/announcements":         true,
		"/content/distribution":          true,
		"/finance/orders":                true,
		"/finance/invoices":              true,
		"/finance/plans":                 true,
		"/service/feedback":              true,
		"/service/complaints":            true,
		"/system/users":                  true,
		"/system/roles":                  true,
		"/content/agreements":            true,
		"/system/notifications":          true,
		"/system/notification-templates": true,
		"/system/dictionaries":           true,
		"/system/settings":               true,
		"/system/audit-logs":             true,
		"/system/sensitive-words":        true,
		"/system/files":                  true,
	}
	var walk func(items []apiu.MenuItem)
	walk = func(items []apiu.MenuItem) {
		for _, item := range items {
			if len(item.Children) > 0 {
				walk(item.Children)
				continue
			}
			if !known[item.Path] {
				t.Fatalf("menu %q (%s) 未在前端注册表命中", item.Name, item.Path)
			}
			delete(known, item.Path)
		}
	}
	walk(menus.List)
	if len(known) > 0 {
		paths := make([]string, 0, len(known))
		for path := range known {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		t.Fatalf("以下路由已注册但没有菜单入口：%v", paths)
	}
}
