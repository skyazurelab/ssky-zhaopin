package feedback_test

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

	apifb "recruit/server/api/v1/feedback"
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

	path := filepath.Join(t.TempDir(), "feedback.db")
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

	s := g.Server("feedback-test-" + trace.New())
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
		`CREATE TABLE user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			nickname TEXT NOT NULL DEFAULT '',
			avatar TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'enabled',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE feedback (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL DEFAULT 'other',
			content TEXT NOT NULL DEFAULT '',
			images TEXT NOT NULL DEFAULT '[]',
			contact TEXT NOT NULL DEFAULT '',
			page_url TEXT,
			app_version TEXT,
			device TEXT,
			source TEXT NOT NULL DEFAULT 'miniapp',
			status TEXT NOT NULL DEFAULT 'pending',
			reply TEXT NOT NULL DEFAULT '',
			replied_at TEXT,
			replied_by INTEGER NOT NULL DEFAULT 0,
			internal_note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE report (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			reporter_user_id INTEGER NOT NULL DEFAULT 0,
			target_type TEXT NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			target_title TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL DEFAULT '',
			description TEXT,
			evidence_urls TEXT NOT NULL DEFAULT '[]',
			contact TEXT NOT NULL DEFAULT '',
			anonymous INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			result TEXT NOT NULL DEFAULT '',
			penalty TEXT NOT NULL DEFAULT '',
			handle_remark TEXT NOT NULL DEFAULT '',
			internal_note TEXT NOT NULL DEFAULT '',
			handled_by INTEGER NOT NULL DEFAULT 0,
			handled_at TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			deleted_at TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE article (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE chat_message (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			content TEXT NOT NULL DEFAULT '',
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
	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	const old = "2026-11-01 00:00:00"
	const recent = "2026-11-21 00:00:00"
	ts := "2026-11-20 00:00:00"

	insert("user", g.Map{"id": 1, "tenant_id": 1, "mobile": "13800001111", "nickname": "求职者甲", "avatar": "https://cdn.example.com/a.png", "status": "enabled", "created_at": recent, "updated_at": recent})
	insert("user", g.Map{"id": 2, "tenant_id": 1, "mobile": "13900002222", "nickname": "求职者乙", "status": "enabled", "created_at": recent, "updated_at": recent})
	insert("user", g.Map{"id": 9, "tenant_id": 2, "mobile": "13700009999", "nickname": "B 租户用户", "status": "enabled", "created_at": recent, "updated_at": recent})

	insert("feedback", g.Map{"id": 1, "tenant_id": 1, "user_id": 1, "type": "suggestion", "content": "首页加载太慢了，希望能优化", "status": "pending", "source": "miniapp", "created_at": old, "updated_at": old})
	insert("feedback", g.Map{"id": 2, "tenant_id": 1, "user_id": 1, "type": "bug", "content": "投递按钮点击后没有反应", "status": "resolved", "reply": "已修复，请更新版本", "replied_at": ts, "replied_by": 1, "source": "miniapp", "created_at": recent, "updated_at": ts})
	insert("feedback", g.Map{"id": 3, "tenant_id": 1, "user_id": 2, "type": "other", "content": "希望能增加收藏分组功能", "status": "pending", "source": "miniapp", "created_at": recent, "updated_at": recent})
	insert("feedback", g.Map{"id": 4, "tenant_id": 2, "user_id": 9, "type": "bug", "content": "B 租户的反馈内容不应串出", "status": "pending", "source": "miniapp", "created_at": old, "updated_at": old})
	insert("feedback", g.Map{"id": 5, "tenant_id": 1, "user_id": 2, "type": "other", "content": "已关闭的历史反馈记录", "status": "closed", "source": "miniapp", "created_at": recent, "updated_at": recent})

	insert("job", g.Map{"id": 1001, "tenant_id": 1, "title": "高级后端工程师", "created_at": recent, "updated_at": recent})
	insert("job", g.Map{"id": 1002, "tenant_id": 1, "title": "已删除职位", "deleted_at": recent, "created_at": recent, "updated_at": recent})
	insert("job", g.Map{"id": 4001, "tenant_id": 2, "title": "B 租户职位", "created_at": recent, "updated_at": recent})
	insert("company", g.Map{"id": 2001, "tenant_id": 1, "name": "星辰科技有限公司", "created_at": recent, "updated_at": recent})

	insert("report", g.Map{"id": 1, "tenant_id": 1, "reporter_user_id": 1, "target_type": "job_post", "target_id": 1001, "target_title": "高级后端工程师", "reason": "fake_job", "description": "该职位发布后一直联系不上企业，疑似虚假招聘", "status": "pending", "anonymous": 0, "created_at": old, "updated_at": old})
	insert("report", g.Map{"id": 2, "tenant_id": 1, "reporter_user_id": 2, "target_type": "company", "target_id": 2001, "target_title": "星辰科技有限公司", "reason": "fraud", "description": "企业以各种名义收取费用，请核实处理", "status": "pending", "anonymous": 1, "created_at": recent, "updated_at": recent})
	insert("report", g.Map{"id": 3, "tenant_id": 1, "reporter_user_id": 1, "target_type": "job_post", "target_id": 1001, "target_title": "高级后端工程师", "reason": "spam", "description": "重复发布同一个职位信息很多次", "status": "rejected", "result": "rejected", "penalty": "none", "anonymous": 0, "handled_at": ts, "handled_by": 1, "created_at": "2026-11-05 00:00:00", "updated_at": ts})
	insert("report", g.Map{"id": 4, "tenant_id": 2, "reporter_user_id": 9, "target_type": "job_post", "target_id": 4001, "target_title": "B 租户职位", "reason": "spam", "description": "B 租户的投诉记录不应该被 A 看到", "status": "pending", "anonymous": 0, "created_at": old, "updated_at": old})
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
		Errors []apifb.FieldError `json:"errors"`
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

func TestCreateAndListMine(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodPost, "/api/v1/feedback", "tenant-a", app, g.Map{
		"type": "bug", "content": "小程序偶尔白屏，麻烦排查", "images": []string{"https://cdn.example.com/x.png"},
		"contact": "13800001111", "page_url": "/pages/index", "app_version": "2.8.1", "device": "iPhone 15",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d env=%+v", response.StatusCode, body)
	}
	created := decodeData[apifb.Feedback](t, body)
	if created.ID == 0 || created.Status != "pending" || len(created.Images) != 1 {
		t.Fatalf("created=%+v", created)
	}
	if loc := response.Header.Get("Location"); loc != fmt.Sprintf("/api/v1/feedback/%d", created.ID) {
		t.Fatalf("location=%q", loc)
	}

	_, body = env.do(http.MethodGet, "/api/v1/feedback", "tenant-a", app, nil)
	page := decodeData[apifb.FeedbackPage](t, body)
	if page.Total != 3 {
		t.Fatalf("mine total=%d, want 3（user 1 的 1/2 加新建）", page.Total)
	}
	for _, item := range page.List {
		if item.ID == 3 || item.ID == 5 {
			t.Fatalf("list leaked other user feedback: %+v", item)
		}
	}

	response, body = env.do(http.MethodGet, fmt.Sprintf("/api/v1/feedback/%d", created.ID), "tenant-a", app, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get status=%d env=%+v", response.StatusCode, body)
	}
	if got := decodeData[apifb.Feedback](t, body); got.ID != created.ID {
		t.Fatalf("get id=%d, want %d", got.ID, created.ID)
	}
}

func TestGetMineIsolation(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)

	response, _ := env.do(http.MethodGet, "/api/v1/feedback/3", "tenant-a", app, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("others feedback status=%d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/api/v1/feedback/4", "tenant-a", app, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant feedback status=%d, want 404", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/api/v1/feedback/2", "tenant-a", app, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("own feedback status=%d, want 200", response.StatusCode)
	}
}

func TestCreateValidation(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodPost, "/api/v1/feedback", "tenant-a", app, g.Map{
		"type": "not_exist", "content": "短", "images": []string{"http://cdn.example.com/x.png"},
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	fields := fieldSet(t, body)
	for _, want := range []string{"type", "content", "images"} {
		if !fields[want] {
			t.Fatalf("missing field %q in %+v", want, fields)
		}
	}
}

func TestAdminListFiltersAndUserSummary(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do(http.MethodGet, "/admin/v1/feedback", "tenant-a", admin, nil)
	page := decodeData[apifb.AdminFeedbackPage](t, body)
	if page.Total != 4 {
		t.Fatalf("total=%d, want 4（B 租户不串数据）", page.Total)
	}
	var userSummary *apifb.UserSummary
	for _, item := range page.List {
		if item.ID == 2 {
			userSummary = item.User
		}
	}
	if userSummary == nil || userSummary.MobileMasked != "138****1111" || userSummary.Nickname != "求职者甲" {
		t.Fatalf("user summary=%+v", userSummary)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/feedback?type=bug", "tenant-a", admin, nil)
	page = decodeData[apifb.AdminFeedbackPage](t, body)
	if page.Total != 1 || page.List[0].ID != 2 {
		t.Fatalf("type filter=%+v", page.List)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/feedback?keyword=收藏", "tenant-a", admin, nil)
	page = decodeData[apifb.AdminFeedbackPage](t, body)
	if page.Total != 1 || page.List[0].ID != 3 {
		t.Fatalf("keyword filter=%+v", page.List)
	}

	response, body := env.do(http.MethodGet, "/admin/v1/feedback?status=bad", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["status"] {
		t.Fatalf("invalid status=%d env=%+v", response.StatusCode, body)
	}
}

func TestAdminListSLAFilter(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do(http.MethodGet, "/admin/v1/feedback?sla_breached=true", "tenant-a", admin, nil)
	page := decodeData[apifb.AdminFeedbackPage](t, body)
	if page.Total != 1 || page.List[0].ID != 1 {
		t.Fatalf("sla list=%+v, want only feedback 1", page.List)
	}
	if !page.List[0].SLABreached {
		t.Fatalf("sla_breached=false, want true")
	}

	response, body := env.do(http.MethodGet, "/admin/v1/feedback?sla_breached=maybe", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["sla_breached"] {
		t.Fatalf("invalid sla=%d env=%+v", response.StatusCode, body)
	}
}
func TestAdminReplyAndConflict(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/feedback/1/reply", "tenant-a", admin, g.Map{
		"reply": "已优化首屏加载，请更新到 2.8.2", "status": "resolved", "internal_note": "图片懒加载导致",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("reply status=%d env=%+v", response.StatusCode, body)
	}
	item := decodeData[apifb.AdminFeedback](t, body)
	if item.Status != "resolved" || item.Reply == nil || item.RepliedAt == nil {
		t.Fatalf("replied=%+v", item)
	}
	if item.InternalNote == nil || *item.InternalNote != "图片懒加载导致" {
		t.Fatalf("internal_note=%v", item.InternalNote)
	}
	if item.SLABreached {
		t.Fatal("resolved feedback should not be sla_breached")
	}

	response, body = env.do(http.MethodPost, "/admin/v1/feedback/2/reply", "tenant-a", admin, g.Map{"reply": "补充说明"})
	if response.StatusCode != http.StatusOK || decodeData[apifb.AdminFeedback](t, body).Status != "resolved" {
		t.Fatalf("default status reply=%d env=%+v", response.StatusCode, body)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/feedback/5/reply", "tenant-a", admin, g.Map{"reply": "再回复一次"})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("closed reply status=%d, want 409 env=%+v", response.StatusCode, body)
	}

	response, _ = env.do(http.MethodPost, "/admin/v1/feedback/4/reply", "tenant-a", admin, g.Map{"reply": "跨租户"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant reply status=%d, want 404", response.StatusCode)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/feedback/3/reply", "tenant-a", admin, g.Map{"reply": "", "status": "bad"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid reply status=%d env=%+v", response.StatusCode, body)
	}
	fields := fieldSet(t, body)
	if !fields["reply"] || !fields["status"] {
		t.Fatalf("fields=%+v", fields)
	}
}

func TestCreateComplaintAndSnapshot(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodPost, "/api/v1/complaints", "tenant-a", app, g.Map{
		"target_type": "job_post", "target_id": "1001", "reason": "fake_job",
		"description": "该职位疑似虚假招聘，投递后一直无人回复", "anonymous": true,
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d env=%+v", response.StatusCode, body)
	}
	created := decodeData[apifb.Complaint](t, body)
	if created.TargetType != "job_post" || created.TargetID != "1001" || created.Status != "pending" {
		t.Fatalf("created=%+v", created)
	}
	if created.TargetTitle == nil || *created.TargetTitle != "高级后端工程师" {
		t.Fatalf("target_title=%v", created.TargetTitle)
	}
	if !created.Anonymous {
		t.Fatal("anonymous=false, want true")
	}
	if loc := response.Header.Get("Location"); loc != fmt.Sprintf("/api/v1/complaints/%d", created.ID) {
		t.Fatalf("location=%q", loc)
	}

	response, body = env.do(http.MethodPost, "/api/v1/complaints", "tenant-a", app, g.Map{
		"target_type": "job_post", "target_id": "9999", "reason": "spam",
		"description": "投诉一个不存在的职位对象，应该直接返回 404",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing target status=%d env=%+v", response.StatusCode, body)
	}

	response, body = env.do(http.MethodPost, "/api/v1/complaints", "tenant-a", app, g.Map{
		"target_type": "job_post", "target_id": "1002", "reason": "spam",
		"description": "投诉一个已经软删除的职位，应当按不存在处理",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted target status=%d env=%+v", response.StatusCode, body)
	}
}

func TestComplaintValidationAndCrossTenantTarget(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodPost, "/api/v1/complaints", "tenant-a", app, g.Map{
		"target_type": "unknown", "target_id": "abc", "reason": "bad", "description": "太短",
		"evidence_urls": []string{"http://cdn.example.com/a.png"},
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d env=%+v", response.StatusCode, body)
	}
	fields := fieldSet(t, body)
	for _, want := range []string{"target_type", "target_id", "reason", "description", "evidence_urls"} {
		if !fields[want] {
			t.Fatalf("missing %q in %+v", want, fields)
		}
	}

	response, body = env.do(http.MethodPost, "/api/v1/complaints", "tenant-a", app, g.Map{
		"target_type": "job_post", "target_id": "4001", "reason": "spam",
		"description": "A 租户用户投诉 B 租户职位，应视为对象不存在",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant target status=%d env=%+v", response.StatusCode, body)
	}
}

func TestComplaintListMineAndAdminList(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do(http.MethodGet, "/api/v1/complaints", "tenant-a", app, nil)
	page := decodeData[apifb.ComplaintPage](t, body)
	if page.Total != 2 {
		t.Fatalf("mine total=%d, want 2（report 1/3）", page.Total)
	}
	for _, item := range page.List {
		if item.ID == 2 || item.ID == 4 {
			t.Fatalf("list leaked others complaint: %+v", item)
		}
	}

	response, _ := env.do(http.MethodGet, "/api/v1/complaints/2", "tenant-a", app, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("others complaint status=%d, want 404", response.StatusCode)
	}

	_, body = env.do(http.MethodGet, "/admin/v1/complaints", "tenant-a", admin, nil)
	adminPage := decodeData[apifb.AdminComplaintPage](t, body)
	if adminPage.Total != 3 {
		t.Fatalf("admin total=%d, want 3（B 租户不串数据）", adminPage.Total)
	}
	for _, item := range adminPage.List {
		switch item.ID {
		case 1:
			if item.Submitter == nil || item.SameTargetCount != 2 {
				t.Fatalf("report 1 submitter=%+v count=%d", item.Submitter, item.SameTargetCount)
			}
		case 2:
			if item.Submitter != nil {
				t.Fatalf("anonymous report should hide submitter: %+v", item.Submitter)
			}
		}
	}

	_, body = env.do(http.MethodGet, "/admin/v1/complaints?reason=fraud", "tenant-a", admin, nil)
	adminPage = decodeData[apifb.AdminComplaintPage](t, body)
	if adminPage.Total != 1 || adminPage.List[0].ID != 2 {
		t.Fatalf("reason filter=%+v", adminPage.List)
	}

	response, body = env.do(http.MethodGet, "/admin/v1/complaints?target_id=0", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["target_id"] {
		t.Fatalf("invalid target_id=%d env=%+v", response.StatusCode, body)
	}
}
func TestHandleComplaintFlow(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodPost, "/admin/v1/complaints/1/handle", "tenant-a", admin, g.Map{
		"result": "upheld", "penalty": "offline_job", "note": "已核实为虚假职位并下线", "notify": true,
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("handle status=%d env=%+v", response.StatusCode, body)
	}
	item := decodeData[apifb.AdminComplaint](t, body)
	if item.Status != "upheld" || item.Result == nil || *item.Result != "upheld" {
		t.Fatalf("handled=%+v", item)
	}
	if item.Penalty == nil || *item.Penalty != "offline_job" || item.HandledAt == nil {
		t.Fatalf("penalty=%v handled_at=%v", item.Penalty, item.HandledAt)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/complaints/1/handle", "tenant-a", admin, g.Map{
		"result": "rejected", "penalty": "none", "note": "重复处理应当被拒绝",
	})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("repeat handle status=%d, want 409 env=%+v", response.StatusCode, body)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/complaints/2/handle", "tenant-a", admin, g.Map{
		"result": "rejected", "penalty": "warning", "note": "驳回时不能同时处罚",
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("rejected+penalty status=%d env=%+v", response.StatusCode, body)
	}
	if !fieldSet(t, body)["penalty"] {
		t.Fatalf("missing penalty error: %+v", body)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/complaints/2/handle", "tenant-a", admin, g.Map{
		"result": "upheld", "note": "受理但未给出处罚措施",
	})
	if response.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["penalty"] {
		t.Fatalf("upheld without penalty status=%d env=%+v", response.StatusCode, body)
	}

	response, body = env.do(http.MethodPost, "/admin/v1/complaints/2/handle", "tenant-a", admin, g.Map{
		"result": "rejected", "penalty": "none", "note": "证据不足，予以驳回",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("rejected status=%d env=%+v", response.StatusCode, body)
	}
	if got := decodeData[apifb.AdminComplaint](t, body); got.Status != "rejected" || got.Penalty == nil || *got.Penalty != "none" {
		t.Fatalf("rejected=%+v", got)
	}
}

func TestAdminGetCrossTenant(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, body := env.do(http.MethodGet, "/admin/v1/feedback/1", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("feedback get status=%d env=%+v", response.StatusCode, body)
	}
	if got := decodeData[apifb.AdminFeedback](t, body); got.ID != 1 {
		t.Fatalf("id=%d, want 1", got.ID)
	}

	response, _ = env.do(http.MethodGet, "/admin/v1/feedback/4", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant feedback status=%d, want 404", response.StatusCode)
	}

	response, body = env.do(http.MethodGet, "/admin/v1/complaints/1", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("complaint get status=%d env=%+v", response.StatusCode, body)
	}
	if got := decodeData[apifb.AdminComplaint](t, body); got.ID != 1 || got.SameTargetCount != 2 {
		t.Fatalf("complaint=%+v", got)
	}

	response, _ = env.do(http.MethodGet, "/admin/v1/complaints/4", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant complaint status=%d, want 404", response.StatusCode)
	}

	response, _ = env.do(http.MethodPost, "/admin/v1/complaints/4/handle", "tenant-a", admin, g.Map{
		"result": "rejected", "penalty": "none", "note": "跨租户处理",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant handle status=%d, want 404", response.StatusCode)
	}
}

func TestAppScopeRequired(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	response, _ := env.do(http.MethodGet, "/api/v1/feedback", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("admin token on app route status=%d, want 403", response.StatusCode)
	}
	response, _ = env.do(http.MethodGet, "/api/v1/complaints", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("admin token on complaints status=%d, want 403", response.StatusCode)
	}
}
