package jobseeker_test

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

	apijs "recruit/server/api/v1/jobseeker"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	permissionrepo "recruit/server/internal/repository/permission"
	tenantrepo "recruit/server/internal/repository/tenant"
	"recruit/server/internal/session"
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

const userDDL = `CREATE TABLE user (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	mobile TEXT NOT NULL DEFAULT '',
	password_hash TEXT NOT NULL DEFAULT '',
	nickname TEXT NOT NULL DEFAULT '',
	avatar TEXT NOT NULL DEFAULT '',
	gender TEXT NOT NULL DEFAULT 'undisclosed',
	wechat_openid TEXT NOT NULL DEFAULT '',
	wechat_unionid TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active',
	last_login_at DATETIME NULL,
	email TEXT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const userStatusLogDDL = `CREATE TABLE user_status_log (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	user_id INTEGER NOT NULL DEFAULT 0,
	operator_admin_id INTEGER NOT NULL DEFAULT 0,
	old_status TEXT NOT NULL DEFAULT '',
	new_status TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const resumeDDL = `CREATE TABLE resume (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	user_id INTEGER NOT NULL DEFAULT 0,
	title TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL DEFAULT '',
	gender TEXT NOT NULL DEFAULT 'undisclosed',
	birth_date DATE NULL,
	mobile TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	education_level TEXT NOT NULL DEFAULT 'none',
	work_years INTEGER NOT NULL DEFAULT 0,
	current_city_code TEXT NOT NULL DEFAULT '',
	job_status TEXT NOT NULL DEFAULT 'looking',
	self_intro TEXT NULL,
	expect_city_code TEXT NOT NULL DEFAULT '',
	expect_category_id INTEGER NOT NULL DEFAULT 0,
	expect_salary_min_cent INTEGER NOT NULL DEFAULT 0,
	expect_salary_max_cent INTEGER NOT NULL DEFAULT 0,
	is_default INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'active',
	is_public INTEGER NOT NULL DEFAULT 1,
	top_expire_at DATETIME NULL,
	top_updated_at DATETIME NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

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

	s := g.Server("jobseeker-test-" + trace.New())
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
	dbtest.ApplySchema(t, db, userDDL, userStatusLogDDL, resumeDDL)

	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}

	insert("user", g.Map{"id": 1001, "tenant_id": 1, "mobile": "13900001001", "nickname": "张三", "gender": "male", "status": "active", "email": "zhangsan@example.com"})
	insert("user", g.Map{"id": 1002, "tenant_id": 1, "mobile": "13900001002", "nickname": "李四", "gender": "female", "status": "active"})
	insert("user", g.Map{"id": 1003, "tenant_id": 1, "mobile": "13900001003", "nickname": "王五", "gender": "undisclosed", "status": "disabled"})
	insert("user", g.Map{"id": 2001, "tenant_id": 2, "mobile": "13900002001", "nickname": "跨租户用户", "gender": "male", "status": "active"})

	insert("resume", g.Map{"id": 1001, "tenant_id": 1, "user_id": 1001, "title": "张三的旧简历", "education_level": "college", "work_years": 1, "job_status": "looking", "expect_city_code": "110100", "status": "active", "is_default": 0})
	insert("resume", g.Map{"id": 1002, "tenant_id": 1, "user_id": 1001, "title": "张三的默认简历", "education_level": "bachelor", "work_years": 3, "job_status": "looking", "expect_city_code": "110100", "status": "active", "is_default": 1})
	insert("resume", g.Map{"id": 1003, "tenant_id": 1, "user_id": 1001, "title": "张三的被屏蔽简历", "education_level": "master", "work_years": 5, "job_status": "not_looking", "expect_city_code": "310100", "status": "blocked", "is_default": 0})
	insert("resume", g.Map{"id": 1004, "tenant_id": 1, "user_id": 1002, "title": "李四的简历", "education_level": "master", "work_years": 5, "job_status": "not_looking", "expect_city_code": "310100", "status": "active", "is_default": 1})
	insert("resume", g.Map{"id": 2001, "tenant_id": 2, "user_id": 2001, "title": "跨租户简历", "education_level": "college", "work_years": 1, "job_status": "looking", "expect_city_code": "440100", "status": "active", "is_default": 1})
	insert("resume", g.Map{"id": 101, "tenant_id": 1, "user_id": 1002, "title": "李四的简历", "education_level": "master", "work_years": 5, "job_status": "not_looking", "expect_city_code": "310100", "status": "active", "is_default": 1})
	insert("resume", g.Map{"id": 200, "tenant_id": 2, "user_id": 2001, "title": "跨租户简历", "education_level": "college", "work_years": 1, "job_status": "looking", "expect_city_code": "440100", "status": "active", "is_default": 1})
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
		Errors []apijs.FieldError `json:"errors"`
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

func TestListJobSeekers(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/job-seekers", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list: %d %+v", res.StatusCode, body)
	}
	page := decodeData[apijs.Page](t, body)
	if page.Total != 3 {
		t.Fatalf("expected 3 users, got %d", page.Total)
	}
	if page.Counts.Total != 3 || page.Counts.Active != 2 || page.Counts.Disabled != 1 {
		t.Fatalf("counts wrong: %+v", page.Counts)
	}
	if page.Counts.WithResume != 2 {
		t.Fatalf("with_resume should be 2, got %d", page.Counts.WithResume)
	}

	_, body = env.do("GET", "/admin/v1/job-seekers?keyword=张三", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 1001 {
		t.Fatalf("keyword filter failed: %+v", page)
	}
	// counts 应随筛选变化，而不是始终全量
	if page.Counts.Total != 1 || page.Counts.Active != 1 || page.Counts.Disabled != 0 {
		t.Fatalf("counts should follow keyword filter: %+v", page.Counts)
	}
	if page.Counts.WithResume != 1 {
		t.Fatalf("filtered with_resume should be 1, got %d", page.Counts.WithResume)
	}

	// LIKE 通配符需转义：% 和 _ 不应被当作通配符
	_, body = env.do("GET", "/admin/v1/job-seekers?keyword=%25", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 0 {
		t.Fatalf("literal %% should match nothing, got %+v", page)
	}
	_, body = env.do("GET", "/admin/v1/job-seekers?keyword=_", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 0 {
		t.Fatalf("literal _ should match nothing, got %+v", page)
	}

	_, body = env.do("GET", "/admin/v1/job-seekers?status=disabled", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 1003 {
		t.Fatalf("status filter failed: %+v", page)
	}
	if page.Counts.Total != 1 || page.Counts.Disabled != 1 || page.Counts.Active != 0 {
		t.Fatalf("counts should follow status filter: %+v", page.Counts)
	}

	_, body = env.do("GET", "/admin/v1/job-seekers?has_resume=true", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 2 {
		t.Fatalf("has_resume=true filter failed: %+v", page)
	}
	if page.Counts.Total != 2 || page.Counts.WithResume != 2 {
		t.Fatalf("counts should follow has_resume filter: %+v", page.Counts)
	}

	_, body = env.do("GET", "/admin/v1/job-seekers?has_resume=false", "tenant-a", admin, nil)
	page = decodeData[apijs.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 1003 {
		t.Fatalf("has_resume=false filter failed: %+v", page)
	}
	if page.Counts.Total != 1 || page.Counts.WithResume != 0 {
		t.Fatalf("counts should follow has_resume=false filter: %+v", page.Counts)
	}

	res, body = env.do("GET", "/admin/v1/job-seekers?status=bogus", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("bogus status should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("GET", "/admin/v1/job-seekers?has_resume=maybe", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["has_resume"] {
		t.Fatalf("bogus has_resume should be 422, got %d %+v", res.StatusCode, body)
	}
}

func TestGetJobSeekerDetail(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/job-seekers/1001", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get: %d %+v", res.StatusCode, body)
	}
	detail := decodeData[apijs.Detail](t, body)
	if detail.ID != 1001 || detail.Mobile != "13900001001" {
		t.Fatalf("detail wrong: %+v", detail)
	}
	if detail.ResumeCount != 3 {
		t.Fatalf("resume_count should be 3, got %d", detail.ResumeCount)
	}
	if detail.ResumeID == nil || *detail.ResumeID != 1002 {
		t.Fatalf("resume_id wrong: %+v", detail)
	}
	if detail.EducationLevel == nil || *detail.EducationLevel != "bachelor" {
		t.Fatalf("education_level wrong: %+v", detail)
	}
	if detail.WorkYears == nil || *detail.WorkYears != 3 {
		t.Fatalf("work_years wrong: %+v", detail)
	}

	res, _ = env.do("GET", "/admin/v1/job-seekers/9999", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing user should be 404, got %d", res.StatusCode)
	}

	res, _ = env.do("GET", "/admin/v1/job-seekers/2001", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant user should be 404, got %d", res.StatusCode)
	}
}

func TestSetJobSeekerStatus(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	sessionCtx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive})
	versionBefore, err := session.Default().Version(sessionCtx, consts.ScopeApp, 1001)
	if err != nil {
		t.Fatalf("read session version before disable: %v", err)
	}

	reason := "违规操作"
	res, body := env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "disabled",
		"reason": reason,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("disable: %d %+v", res.StatusCode, body)
	}
	updated := decodeData[apijs.JobSeeker](t, body)
	if updated.ID != 1001 || updated.Status != "disabled" {
		t.Fatalf("status not updated: %+v", updated)
	}
	// 封禁必须同时提升登录态版本：Session 中间件按 ver 比对，旧 access token 随即 401。
	versionAfter, err := session.Default().Version(sessionCtx, consts.ScopeApp, 1001)
	if err != nil {
		t.Fatalf("read session version after disable: %v", err)
	}
	if versionAfter != versionBefore+1 {
		t.Fatalf("session version = %d, want %d (bumped once)", versionAfter, versionBefore+1)
	}

	res, _ = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "disabled",
		"reason": reason,
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status should be 409, got %d", res.StatusCode)
	}

	res, body = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "active",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("enable: %d %+v", res.StatusCode, body)
	}
	updated = decodeData[apijs.JobSeeker](t, body)
	if updated.Status != "active" {
		t.Fatalf("status not re-enabled: %+v", updated)
	}

	res, body = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "disabled",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["reason"] {
		t.Fatalf("disable without reason should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "disabled",
		"reason": "x",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["reason"] {
		t.Fatalf("short reason should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", admin, map[string]any{
		"status": "bogus",
		"reason": reason,
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("bogus status should be 422, got %d %+v", res.StatusCode, body)
	}

	res, _ = env.do("POST", "/admin/v1/job-seekers/9999/status", "tenant-a", admin, map[string]any{
		"status": "disabled",
		"reason": reason,
	})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing user should be 404, got %d", res.StatusCode)
	}

	// 验证封禁日志已写入
	ctx := context.Background()
	logCount, err := env.db.Model("user_status_log").Ctx(ctx).Unscoped().Where("user_id", 1001).Count()
	if err != nil {
		t.Fatalf("count status log: %v", err)
	}
	if logCount < 1 {
		t.Fatalf("expected at least 1 status log for user 1001, got %d", logCount)
	}

	var logRow struct {
		OldStatus string `orm:"old_status"`
		NewStatus string `orm:"new_status"`
		Reason    string `orm:"reason"`
	}
	if err := env.db.Model("user_status_log").Ctx(ctx).Unscoped().Where("user_id", 1001).OrderDesc("id").Limit(1).Scan(&logRow); err != nil {
		t.Fatalf("read status log: %v", err)
	}
	// 验证至少有一条封禁日志（可能有多条，包括后续解封）
	var foundBanLog bool
	allLogs, err := env.db.Model("user_status_log").Ctx(ctx).Unscoped().Where("user_id", 1001).All()
	if err != nil {
		t.Fatalf("read status logs: %v", err)
	}
	for _, log := range allLogs {
		if log["old_status"].String() == "active" && log["new_status"].String() == "disabled" && log["reason"].String() == reason {
			foundBanLog = true
			break
		}
	}
	if !foundBanLog {
		t.Fatalf("expected ban log with old=active, new=disabled, reason=%q, got %d logs", reason, len(allLogs))
	}
}

func TestJobSeekerPermissionChecks(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1001", consts.ScopeApp)

	res, _ := env.do("GET", "/admin/v1/job-seekers", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}

	res, _ = env.do("GET", "/admin/v1/job-seekers", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}

	res, _ = env.do("GET", "/admin/v1/job-seekers/1001", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope detail should be 403, got %d", res.StatusCode)
	}

	res, _ = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-a", app, map[string]any{
		"status": "disabled",
		"reason": "违规",
	})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope status should be 403, got %d", res.StatusCode)
	}
}

func TestJobSeekerCrossTenantIsolation(t *testing.T) {
	env := newEnv(t)
	adminB := env.token(2, "2", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/job-seekers", "tenant-b", adminB, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list tenant-b: %d %+v", res.StatusCode, body)
	}
	page := decodeData[apijs.Page](t, body)
	if page.Total != 1 || page.List[0].ID != 2001 {
		t.Fatalf("tenant-b should see only 1 user, got %+v", page)
	}

	res, _ = env.do("GET", "/admin/v1/job-seekers/1001", "tenant-b", adminB, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("tenant-b should not see tenant-a user, got %d", res.StatusCode)
	}

	reason := "测试封禁"
	res, _ = env.do("POST", "/admin/v1/job-seekers/1001/status", "tenant-b", adminB, map[string]any{
		"status": "disabled",
		"reason": reason,
	})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("tenant-b should not modify tenant-a user, got %d", res.StatusCode)
	}
}

func TestUpdateJobSeeker(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	// 更新昵称
	res, body := env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"nickname": "新昵称",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update nickname: %d %+v", res.StatusCode, body)
	}
	updated := decodeData[apijs.JobSeeker](t, body)
	if updated.Nickname != "新昵称" {
		t.Fatalf("nickname not updated: got %q", updated.Nickname)
	}

	// 更新手机号
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"mobile": "13900139000",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update mobile: %d %+v", res.StatusCode, body)
	}
	updated = decodeData[apijs.JobSeeker](t, body)
	if updated.Mobile != "13900139000" {
		t.Fatalf("mobile not updated: got %q", updated.Mobile)
	}

	// 更新邮箱
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"email": "test@example.com",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update email: %d %+v", res.StatusCode, body)
	}
	updated = decodeData[apijs.JobSeeker](t, body)
	if updated.Email == nil || *updated.Email != "test@example.com" {
		t.Fatalf("email not updated: got %v", updated.Email)
	}

	// 清除邮箱（传空字符串）
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"email": "",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("clear email: %d %+v", res.StatusCode, body)
	}
	updated = decodeData[apijs.JobSeeker](t, body)
	if updated.Email != nil && *updated.Email != "" {
		t.Fatalf("email not cleared: got %v", updated.Email)
	}

	// 校验失败：昵称太短
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"nickname": "a",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["nickname"] {
		t.Fatalf("short nickname should be 422, got %d %+v", res.StatusCode, body)
	}

	// 校验失败：非法手机号
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"mobile": "12345",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["mobile"] {
		t.Fatalf("invalid mobile should be 422, got %d %+v", res.StatusCode, body)
	}

	// 校验失败：非法邮箱
	res, body = env.do("PATCH", "/admin/v1/job-seekers/1001", "tenant-a", admin, map[string]any{
		"email": "not-an-email",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["email"] {
		t.Fatalf("invalid email should be 422, got %d %+v", res.StatusCode, body)
	}

	// 404：不存在的用户
	res, _ = env.do("PATCH", "/admin/v1/job-seekers/9999", "tenant-a", admin, map[string]any{
		"nickname": "不存在",
	})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing user should be 404, got %d", res.StatusCode)
	}
}
