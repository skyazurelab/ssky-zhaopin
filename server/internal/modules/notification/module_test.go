package notification_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"recruit/server/internal/testkit/dbtest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	notificationapi "recruit/server/api/v1/notifications"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	notificationmodule "recruit/server/internal/modules/notification"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const testSecret = "application-module-test-secret"

// ---------------------------------------------------------------------------
// 测试环境
// ---------------------------------------------------------------------------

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

type fieldErrors struct {
	Errors []notificationapi.FieldError `json:"errors"`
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
	seedSchema(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("notification-test-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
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
		t:    t,
		base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()),
		db:   db,
	}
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
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE user_notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			receiver_type TEXT NOT NULL DEFAULT '',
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
		`CREATE TABLE notification_template (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			code TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			channel TEXT NOT NULL DEFAULT 'inapp',
			scene TEXT NOT NULL DEFAULT 'system',
			title TEXT NOT NULL DEFAULT '',
			body TEXT,
			variables TEXT,
			wechat_template_id TEXT NOT NULL DEFAULT '',
			is_enabled INTEGER NOT NULL DEFAULT 1,
			updated_by INTEGER NOT NULL DEFAULT 0,
			remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			content TEXT,
			target_type INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'draft',
			published_at TEXT,
			is_pinned INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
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

func (e *testEnv) request(method, path, tenant, token string, body io.Reader) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, body)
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
	return response, payload
}

func (e *testEnv) doJSON(method, path, tenant, token string, payload any) (*http.Response, envelope) {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	response, raw := e.request(method, path, tenant, token, body)
	return response, parseEnvelope(e.t, raw)
}

func parseEnvelope(t *testing.T, payload []byte) envelope {
	t.Helper()
	var env envelope
	if len(bytes.TrimSpace(payload)) == 0 {
		return env
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatalf("decode envelope %q: %v", payload, err)
	}
	return env
}

func decode[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data %s: %v", env.Data, err)
	}
	return value
}

// ---------------------------------------------------------------------------
// 数据库辅助
// ---------------------------------------------------------------------------

func nowString() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

func (e *testEnv) insert(table string, data g.Map) int64 {
	e.t.Helper()
	id, err := e.db.Model(table).Unscoped().Ctx(context.Background()).Data(data).InsertAndGetId()
	if err != nil {
		e.t.Fatalf("insert %s: %v", table, err)
	}
	return id
}

func (e *testEnv) count(table, where string, args ...any) int {
	e.t.Helper()
	model := e.db.Model(table).Unscoped().Ctx(context.Background())
	if where != "" {
		model = model.Where(dbtest.QuoteCondition(e.db, where), args...)
	}
	count, err := model.Count()
	if err != nil {
		e.t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func (e *testEnv) one(table string, id int64) gdb.Record {
	e.t.Helper()
	record, err := e.db.Model(table).Unscoped().Ctx(context.Background()).Where("id", id).One()
	if err != nil {
		e.t.Fatalf("read %s/%d: %v", table, id, err)
	}
	if len(record) == 0 {
		e.t.Fatalf("%s/%d not found", table, id)
	}
	return record
}

func recordInt(record gdb.Record, key string) int {
	value := record[key]
	if value == nil {
		return 0
	}
	return value.Int()
}

func recordString(record gdb.Record, key string) string {
	value := record[key]
	if value == nil {
		return ""
	}
	return value.String()
}

func (e *testEnv) insertUser(tenantID, id int64, nickname string) {
	e.t.Helper()
	now := nowString()
	e.insert("user", g.Map{
		"id": id, "tenant_id": tenantID, "mobile": fmt.Sprintf("138%08d", id),
		"nickname": nickname, "status": "active", "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertCompanyUser(tenantID, id, companyID int64, owner int) {
	e.t.Helper()
	now := nowString()
	e.insert("company_user", g.Map{
		"id": id, "tenant_id": tenantID, "company_id": companyID,
		"username": fmt.Sprintf("company-%d", id), "password_hash": "", "mobile": fmt.Sprintf("139%08d", id), "realname": fmt.Sprintf("企业账号 %d", id),
		"is_owner": owner, "status": "active", "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertNotice(tenantID int64, receiverType string, receiverID int64, bizType, title string, isRead int, linkType, linkValue string) int64 {
	e.t.Helper()
	now := nowString()
	var readAt any
	if isRead == 1 {
		readAt = now
	}
	return e.insert("user_notice", g.Map{
		"tenant_id": tenantID, "receiver_type": receiverType, "receiver_id": receiverID,
		"biz_type": bizType, "title": title, "content": title + " 的正文",
		"is_read": isRead, "read_at": readAt, "link_type": linkType, "link_value": linkValue,
		"created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertTemplate(tenantID int64, code string, variables string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("notification_template", g.Map{
		"tenant_id": tenantID, "code": code, "name": "投递成功通知",
		"channel": "inapp", "scene": "application",
		"title": "投递成功通知", "body": "{{nickname}}，您已成功投递「{{job_title}}」。",
		"variables": variables, "is_enabled": 1, "updated_by": 0,
		"created_at": now, "updated_at": now,
	})
}

func findNotification(list []notificationapi.Notification, id int64) *notificationapi.Notification {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestNotificationListOnlyOwnScope(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	other := env.token(1, "1002", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")

	mine := env.insertNotice(1, "user", 1001, "application", "投递状态更新", 0, "job", "9001")
	read := env.insertNotice(1, "user", 1001, "interview", "面试邀约", 1, "interview", "8001")
	foreign := env.insertNotice(1, "user", 1002, "application", "他人投递", 0, "", "")
	sameIDOtherType := env.insertNotice(1, "company_user", 1001, "application", "企业通知", 0, "", "")

	response, body := env.doJSON(http.MethodGet, "/api/v1/notifications", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[notificationapi.NotificationListResult](t, body)
	if result.Total != 2 || len(result.List) != 2 {
		t.Fatalf("list total=%d len=%d, want 2", result.Total, len(result.List))
	}
	if result.Page != 1 || result.PageSize != 20 {
		t.Fatalf("pagination = %d/%d, want 1/20", result.Page, result.PageSize)
	}
	item := findNotification(result.List, mine)
	if item == nil {
		t.Fatalf("own notice %d missing: %+v", mine, result.List)
	}
	if item.Type != "application" || item.IsRead || item.ReadAt != nil {
		t.Fatalf("own notice = %+v", item)
	}
	if item.Link == nil || item.Link.Type != "job" || item.Link.Value != "9001" {
		t.Fatalf("own notice link = %+v", item.Link)
	}
	if !strings.HasSuffix(item.CreatedAt, "+08:00") {
		t.Fatalf("created_at = %q, want +08:00 RFC3339", item.CreatedAt)
	}
	if readItem := findNotification(result.List, read); readItem == nil || !readItem.IsRead || readItem.ReadAt == nil {
		t.Fatalf("read notice = %+v", readItem)
	}
	for _, forbidden := range []int64{foreign, sameIDOtherType} {
		if findNotification(result.List, forbidden) != nil {
			t.Fatalf("foreign notice %d leaked into own list", forbidden)
		}
	}

	response, body = env.doJSON(http.MethodGet, "/api/v1/notifications?is_read=false", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unread filter status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 || result.List[0].ID != mine {
		t.Fatalf("unread filter = %+v", result)
	}
	response, body = env.doJSON(http.MethodGet, "/api/v1/notifications?type=interview", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("type filter status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 || result.List[0].ID != read {
		t.Fatalf("type filter = %+v", result)
	}

	// 详情不自动已读；跨接收人 404。
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/notifications/%d", mine), "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	detail := decode[notificationapi.Notification](t, body)
	if detail.ID != mine || detail.IsRead {
		t.Fatalf("detail = %+v", detail)
	}
	if row := env.one("user_notice", mine); recordInt(row, "is_read") != 0 || recordString(row, "read_at") != "" {
		t.Fatalf("detail changed read state: %+v", row)
	}
	for _, id := range []int64{foreign, sameIDOtherType} {
		response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/notifications/%d", id), "tenant-a", token, nil)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("foreign detail %d status = %d, want 404", id, response.StatusCode)
		}
	}
	response, body = env.doJSON(http.MethodGet, "/api/v1/notifications", "tenant-a", other, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("other user list status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 || result.List[0].ID != foreign {
		t.Fatalf("other user list = %+v", result)
	}
}

func TestNotificationUnreadCount(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertNotice(1, "user", 1001, "application", "投递 1", 0, "", "")
	env.insertNotice(1, "user", 1001, "application", "投递 2", 0, "", "")
	env.insertNotice(1, "user", 1001, "interview", "面试", 0, "", "")
	env.insertNotice(1, "user", 1001, "application", "已读投递", 1, "", "")
	env.insertNotice(1, "user", 1002, "application", "他人未读", 0, "", "")
	env.insertNotice(1, "company_user", 1001, "application", "企业未读", 0, "", "")

	response, body := env.doJSON(http.MethodGet, "/api/v1/notifications/unread-count", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unread count status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[notificationapi.UnreadCountResult](t, body)
	if result.UnreadTotal != 3 {
		t.Fatalf("unread total = %d, want 3", result.UnreadTotal)
	}
	if result.ByType["application"] != 2 || result.ByType["interview"] != 1 || len(result.ByType) != 2 {
		t.Fatalf("by_type = %+v", result.ByType)
	}

	// Notify 供 M3-T3 跨域复用：只落一行原始文案，不渲染 {{变量}}。
	ctx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive})
	if err := notificationmodule.NewService().Notify(ctx, notificationmodule.NotifyInput{
		ReceiverType: "user",
		ReceiverID:   1001,
		BizType:      "application",
		Title:        "站内信直写",
		Content:      "原始 {{nickname}} 文案",
		LinkType:     "job",
		LinkValue:    "9001",
	}); err != nil {
		t.Fatalf("Notify() error = %v", err)
	}
	row, err := env.db.Model("user_notice").Unscoped().Ctx(context.Background()).
		Where("receiver_id", 1001).Where("title", "站内信直写").One()
	if err != nil {
		t.Fatalf("read notify row: %v", err)
	}
	if recordString(row, "content") != "原始 {{nickname}} 文案" || recordInt(row, "is_read") != 0 {
		t.Fatalf("Notify row = %+v", row)
	}
}

func TestNotificationReadIdempotent(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	other := env.token(1, "1002", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	id := env.insertNotice(1, "user", 1001, "application", "待读通知", 0, "", "")
	foreign := env.insertNotice(1, "user", 1002, "application", "他人通知", 0, "", "")

	path := fmt.Sprintf("/api/v1/notifications/%d/read", id)
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", token, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("mark read status = %d, want 204, body=%+v", response.StatusCode, body)
	}
	row := env.one("user_notice", id)
	if recordInt(row, "is_read") != 1 || recordString(row, "read_at") == "" {
		t.Fatalf("notice after read = %+v", row)
	}
	firstReadAt := recordString(row, "read_at")

	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", token, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("repeat mark read status = %d, want 204", response.StatusCode)
	}
	if row = env.one("user_notice", id); recordString(row, "read_at") != firstReadAt {
		t.Fatalf("repeat mark read changed read_at: %q -> %q", firstReadAt, recordString(row, "read_at"))
	}

	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/notifications/%d/read", foreign), "tenant-a", token, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross receiver read status = %d, want 404", response.StatusCode)
	}
	if row = env.one("user_notice", foreign); recordInt(row, "is_read") != 0 {
		t.Fatalf("cross receiver read changed notice: %+v", row)
	}
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/notifications/%d", foreign), "tenant-a", other, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("owner detail status = %d, want 200", response.StatusCode)
	}
}

func TestNotificationReadAllByType(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")

	appOne := env.insertNotice(1, "user", 1001, "application", "投递 1", 0, "", "")
	appTwo := env.insertNotice(1, "user", 1001, "application", "投递 2", 0, "", "")
	interview := env.insertNotice(1, "user", 1001, "interview", "面试", 0, "", "")
	already := env.insertNotice(1, "user", 1001, "application", "已读", 1, "", "")
	foreign := env.insertNotice(1, "user", 1002, "application", "他人", 0, "", "")

	response, body := env.doJSON(http.MethodPost, "/api/v1/notifications/read-all", "tenant-a", token, map[string]any{"type": "application"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read-all by type status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	if result := decode[notificationapi.ReadAllResult](t, body); result.Updated != 2 {
		t.Fatalf("read-all updated = %d, want 2", result.Updated)
	}
	for _, id := range []int64{appOne, appTwo, already} {
		if row := env.one("user_notice", id); recordInt(row, "is_read") != 1 {
			t.Fatalf("application notice %d still unread", id)
		}
	}
	if row := env.one("user_notice", interview); recordInt(row, "is_read") != 0 {
		t.Fatalf("interview notice changed by type read-all")
	}
	if row := env.one("user_notice", foreign); recordInt(row, "is_read") != 0 {
		t.Fatalf("foreign notice changed by read-all")
	}

	response, body = env.doJSON(http.MethodPost, "/api/v1/notifications/read-all", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read-all status = %d, want 200", response.StatusCode)
	}
	if result := decode[notificationapi.ReadAllResult](t, body); result.Updated != 1 {
		t.Fatalf("read-all all updated = %d, want 1", result.Updated)
	}
	response, body = env.doJSON(http.MethodPost, "/api/v1/notifications/read-all", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("repeat read-all status = %d, want 200", response.StatusCode)
	}
	if result := decode[notificationapi.ReadAllResult](t, body); result.Updated != 0 {
		t.Fatalf("repeat read-all updated = %d, want 0", result.Updated)
	}
}

func TestCompanyNotificationIsolation(t *testing.T) {
	env := newEnv(t)
	env.insertCompanyUser(1, 5001, 10, 1)
	env.insertCompanyUser(1, 5002, 20, 1)
	env.insertUser(1, 1001, "张三")

	tokenA := env.token(1, "5001", consts.ScopeCompany)
	tokenB := env.token(1, "5002", consts.ScopeCompany)
	legacyA := env.token(1, "company:10", consts.ScopeCompany)

	mine := env.insertNotice(1, "company_user", 5001, "application", "本企业通知", 0, "application", "7001")
	foreign := env.insertNotice(1, "company_user", 5002, "application", "其他企业通知", 0, "", "")
	userSameID := env.insertNotice(1, "user", 5001, "application", "用户通知", 0, "", "")

	response, body := env.doJSON(http.MethodGet, "/company/v1/notifications", "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[notificationapi.NotificationListResult](t, body)
	if result.Total != 1 || len(result.List) != 1 || result.List[0].ID != mine {
		t.Fatalf("company A list = %+v", result)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/notifications?unread_only=true", "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company unread list status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 {
		t.Fatalf("company unread list = %+v", result)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/notifications/unread-count", "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company unread count status = %d, want 200", response.StatusCode)
	}
	if count := decode[notificationapi.UnreadCountResult](t, body); count.UnreadTotal != 1 || count.ByType["application"] != 1 {
		t.Fatalf("company unread count = %+v", count)
	}

	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/notifications/%d/read", foreign), "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross company read status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/notifications/%d/read", userSameID), "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("user notice read as company status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/notifications/%d/read", mine), "tenant-a", tokenA, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("company own read status = %d, want 204", response.StatusCode)
	}
	if row := env.one("user_notice", mine); recordInt(row, "is_read") != 1 {
		t.Fatalf("company own notice not read")
	}

	response, body = env.doJSON(http.MethodGet, "/company/v1/notifications", "tenant-a", legacyA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("legacy company token list status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 || result.List[0].ID != mine {
		t.Fatalf("legacy company token list = %+v", result)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/notifications", "tenant-a", tokenB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company B list status = %d, want 200", response.StatusCode)
	}
	if result = decode[notificationapi.NotificationListResult](t, body); result.Total != 1 || result.List[0].ID != foreign {
		t.Fatalf("company B list = %+v", result)
	}
}

func TestAdminBroadcastToUsers(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")

	response, body := env.doJSON(http.MethodPost, "/admin/v1/notifications", "tenant-a", admin, map[string]any{
		"audience": map[string]any{"type": "users", "ids": []int64{1001, 1002}},
		"channels": []string{"inapp", "sms"},
		"type":     "announcement",
		"title":    "平台服务协议更新",
		"content":  "新版协议将于 12 月 1 日生效，请及时查看。",
		"link":     map[string]any{"type": "article", "value": "21"},
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("broadcast status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	sent := decode[notificationapi.Broadcast](t, body)
	if sent.ID <= 0 || sent.TargetType != 2 || sent.Status != "published" {
		t.Fatalf("broadcast = %+v", sent)
	}
	if sent.PublishedAt == nil || sent.CreatedAt == "" || sent.Content == nil {
		t.Fatalf("broadcast times/content = %+v", sent)
	}
	if env.count("notice", "tenant_id = ?", 1) != 1 {
		t.Fatalf("notice rows != 1")
	}
	if env.count("user_notice", "tenant_id = ? AND receiver_type = ? AND receiver_id IN (?, ?)", 1, "user", 1001, 1002) != 2 {
		t.Fatalf("user_notice rows != 2")
	}
	for _, id := range []int64{1001, 1002} {
		if env.count("user_notice", "receiver_id = ? AND biz_type = ? AND is_read = 0 AND link_type = ? AND link_value = ?",
			id, "announcement", "article", "21") != 1 {
			t.Fatalf("user %d notice content mismatch", id)
		}
	}

	response, body = env.doJSON(http.MethodGet, "/admin/v1/notifications?status=published&target_type=2", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	list := decode[notificationapi.BroadcastListResult](t, body)
	if list.Total != 1 || len(list.List) != 1 || list.List[0].ID != sent.ID {
		t.Fatalf("admin list = %+v", list)
	}
	response, body = env.doJSON(http.MethodGet, "/admin/v1/notifications?status=draft", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin draft list status = %d, want 200", response.StatusCode)
	}
	if list = decode[notificationapi.BroadcastListResult](t, body); list.Total != 0 {
		t.Fatalf("draft list = %+v", list)
	}
}

func TestAdminBroadcastToCompanies(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	env.insertCompanyUser(1, 5001, 10, 1)
	env.insertCompanyUser(1, 5002, 20, 1)
	env.insertCompanyUser(1, 5003, 10, 0)

	response, body := env.doJSON(http.MethodPost, "/admin/v1/notifications", "tenant-a", admin, map[string]any{
		"audience": map[string]any{"type": "companies", "ids": []int64{10, 20}},
		"channels": []string{"inapp"},
		"type":     "announcement",
		"title":    "企业服务通知",
		"content":  "请企业及时完善资质信息。",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("company broadcast status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	sent := decode[notificationapi.Broadcast](t, body)
	if sent.TargetType != 3 || sent.Status != "published" {
		t.Fatalf("company broadcast = %+v", sent)
	}
	if env.count("user_notice", "receiver_type = ?", "company_user") != 2 {
		t.Fatalf("company_user notice rows != 2")
	}
	for _, id := range []int64{5001, 5002} {
		if env.count("user_notice", "receiver_type = ? AND receiver_id = ?", "company_user", id) != 1 {
			t.Fatalf("company owner %d did not receive notice", id)
		}
	}
	if env.count("user_notice", "receiver_id = ?", 10) != 0 || env.count("user_notice", "receiver_id = ?", 20) != 0 {
		t.Fatalf("company ids were written as receiver_id")
	}
	if env.count("user_notice", "receiver_id = ?", 5003) != 0 {
		t.Fatalf("non-owner company user received owner notice")
	}
}

func TestBroadcastOver500Queued(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	ids := make([]int64, 0, 501)
	for i := 1; i <= 501; i++ {
		ids = append(ids, int64(i))
	}
	response, body := env.doJSON(http.MethodPost, "/admin/v1/notifications", "tenant-a", admin, map[string]any{
		"audience": map[string]any{"type": "users", "ids": ids},
		"channels": []string{"inapp"},
		"type":     "system",
		"title":    "批量通知",
		"content":  "本次通知超过 500 个目标。",
	})
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("over 500 status = %d, want 202, body=%+v", response.StatusCode, body)
	}
	task := decode[notificationapi.TaskAccepted](t, body)
	if !strings.HasPrefix(task.TaskID, "task_") || len(task.TaskID) <= len("task_") {
		t.Fatalf("task_id = %q", task.TaskID)
	}
	if env.count("notice", "") != 0 || env.count("user_notice", "") != 0 {
		t.Fatalf("queued broadcast wrote rows")
	}

	response, body = env.doJSON(http.MethodPost, "/admin/v1/notifications", "tenant-a", admin, map[string]any{
		"audience": map[string]any{"type": "all_users"},
		"channels": []string{"inapp"},
		"type":     "announcement",
		"title":    "全量通知",
		"content":  "全量发送走异步任务。",
	})
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("all users status = %d, want 202, body=%+v", response.StatusCode, body)
	}
	allTask := decode[notificationapi.TaskAccepted](t, body)
	if allTask.TaskID == "" || allTask.TaskID == task.TaskID {
		t.Fatalf("all users task_id = %q, first = %q", allTask.TaskID, task.TaskID)
	}
	if env.count("notice", "") != 0 || env.count("user_notice", "") != 0 {
		t.Fatalf("all-users broadcast wrote rows")
	}
}

func TestNotificationTemplateUpdate(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	id := env.insertTemplate(1, "application_received", `["nickname","job_title"]`)

	response, body := env.doJSON(http.MethodGet, "/admin/v1/notification-templates?code=application_received", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("template list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	list := decode[notificationapi.NotificationTemplateListResult](t, body)
	if len(list.List) != 1 || list.List[0].Code != "application_received" || len(list.List[0].Variables) != 2 {
		t.Fatalf("template list = %+v", list)
	}
	if !list.List[0].Enabled || list.List[0].UpdatedBy != nil {
		t.Fatalf("template flags = %+v", list.List[0])
	}

	// 模板 code 查询与保存大小写不敏感（跨库对齐 MySQL 行为）。
	response, _ = env.doJSON(http.MethodGet, "/admin/v1/notification-templates?code=APPLICATION_RECEIVED", "tenant-a", admin, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("uppercase template filter status = %d, want 200", response.StatusCode)
	}

	response, body = env.doJSON(http.MethodPut, "/admin/v1/notification-templates/APPLICATION_RECEIVED", "tenant-a", admin, map[string]any{
		"title":   "投递成功通知（新）",
		"body":    "{{nickname}}，您已成功投递「{{job_title}}」，请留意企业反馈。",
		"enabled": false,
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("template update status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	updated := decode[notificationapi.NotificationTemplate](t, body)
	if updated.Code != "application_received" || updated.Enabled || updated.UpdatedBy == nil || *updated.UpdatedBy != 1 {
		t.Fatalf("updated template = %+v", updated)
	}
	if !strings.Contains(updated.Body, "请留意企业反馈") {
		t.Fatalf("updated body = %q", updated.Body)
	}
	row := env.one("notification_template", id)
	if recordInt(row, "is_enabled") != 0 || recordString(row, "title") != "投递成功通知（新）" {
		t.Fatalf("template row = %+v", row)
	}
	if env.count("notification_template", "") != 1 {
		t.Fatalf("template update created extra rows")
	}

	response, _ = env.doJSON(http.MethodPut, "/admin/v1/notification-templates/not_exists", "tenant-a", admin, map[string]any{
		"title": "不存在的模板", "body": "不会新建", "enabled": true,
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown code status = %d, want 404", response.StatusCode)
	}
	if env.count("notification_template", "") != 1 {
		t.Fatalf("unknown code created template row")
	}
	response, body = env.doJSON(http.MethodPut, "/admin/v1/notification-templates/application_received", "tenant-a", admin, map[string]any{
		"title": "x", "body": "{{nickname}}", "enabled": true,
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short title status = %d, want 422, body=%+v", response.StatusCode, body)
	}
}

func TestTemplateUnknownVariable422(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	id := env.insertTemplate(1, "interview_reminder", `["nickname","company_name"]`)
	originalBody := recordString(env.one("notification_template", id), "body")

	response, body := env.doJSON(http.MethodPut, "/admin/v1/notification-templates/interview_reminder", "tenant-a", admin, map[string]any{
		"title":   "面试提醒",
		"body":    "{{nickname}}，{{job_title}} 的面试即将开始。",
		"enabled": true,
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("unknown variable status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	fields := decode[fieldErrors](t, body)
	if len(fields.Errors) == 0 || fields.Errors[0].Field != "body" || fields.Errors[0].Code != "unknown_variable" {
		t.Fatalf("unknown variable fields = %+v", fields)
	}
	if row := env.one("notification_template", id); recordString(row, "body") != originalBody {
		t.Fatalf("invalid update changed body: %q", recordString(row, "body"))
	}

	response, body = env.doJSON(http.MethodPut, "/admin/v1/notification-templates/interview_reminder", "tenant-a", admin, map[string]any{
		"title":   "面试提醒",
		"body":    strings.Repeat("淘", 1001),
		"enabled": true,
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("long body status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	if fields = decode[fieldErrors](t, body); len(fields.Errors) == 0 || fields.Errors[0].Field != "body" {
		t.Fatalf("long body fields = %+v", fields)
	}
	if row := env.one("notification_template", id); recordString(row, "body") != originalBody {
		t.Fatalf("long body update changed row")
	}
}

func TestNotificationCrossTenant404(t *testing.T) {
	env := newEnv(t)
	userB := env.token(2, "2001", consts.ScopeApp)
	adminB := env.token(2, "1", consts.ScopeAdmin)
	env.insertUser(1, 1001, "张三")
	env.insertUser(2, 2001, "王五")
	env.insertCompanyUser(1, 5001, 10, 1)
	env.insertCompanyUser(2, 5002, 10, 1)
	templateID := env.insertTemplate(1, "application_received", `["nickname","job_title"]`)

	noticeID := env.insertNotice(1, "user", 1001, "application", "租户一通知", 0, "", "")
	companyNotice := env.insertNotice(1, "company_user", 5001, "application", "租户一企业通知", 0, "", "")

	response, _ := env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/notifications/%d", noticeID), "tenant-b", userB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant detail status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/notifications/%d/read", noticeID), "tenant-b", userB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant read status = %d, want 404", response.StatusCode)
	}
	if row := env.one("user_notice", noticeID); recordInt(row, "is_read") != 0 {
		t.Fatalf("cross tenant read changed notice")
	}
	response, body := env.doJSON(http.MethodGet, "/api/v1/notifications", "tenant-b", userB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant list status = %d, want 200", response.StatusCode)
	}
	if result := decode[notificationapi.NotificationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant list = %+v", result)
	}

	companyB := env.token(2, "5002", consts.ScopeCompany)
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/notifications/%d/read", companyNotice), "tenant-b", companyB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant company read status = %d, want 404", response.StatusCode)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/notifications", "tenant-b", companyB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant company list status = %d, want 200", response.StatusCode)
	}
	if result := decode[notificationapi.NotificationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant company list = %+v", result)
	}

	response, body = env.doJSON(http.MethodGet, "/admin/v1/notifications", "tenant-b", adminB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant admin list status = %d, want 200", response.StatusCode)
	}
	if list := decode[notificationapi.BroadcastListResult](t, body); list.Total != 0 {
		t.Fatalf("cross tenant admin list = %+v", list)
	}
	response, _ = env.doJSON(http.MethodPut, "/admin/v1/notification-templates/application_received", "tenant-b", adminB, map[string]any{
		"title": "跨租户修改", "body": "{{nickname}}", "enabled": false,
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant template update status = %d, want 404", response.StatusCode)
	}
	if row := env.one("notification_template", templateID); recordString(row, "title") != "投递成功通知" || recordInt(row, "is_enabled") != 1 {
		t.Fatalf("cross tenant template update changed row: %+v", row)
	}

	// 同租户其他用户在列表与详情上同样不可见。
	otherUser := env.token(1, "1002", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/notifications/%d", noticeID), "tenant-a", otherUser, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("same tenant other user detail status = %d, want 404", response.StatusCode)
	}
	response, body = env.doJSON(http.MethodGet, "/api/v1/notifications", "tenant-a", otherUser, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("same tenant other user list status = %d, want 200", response.StatusCode)
	}
	if result := decode[notificationapi.NotificationListResult](t, body); result.Total != 0 {
		t.Fatalf("same tenant other user list = %+v", result)
	}
}

func TestAdminAnnouncementLifecycle(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)
	company := env.token(1, "5001", consts.ScopeCompany)

	res, _ := env.doJSON(http.MethodGet, "/admin/v1/announcements", "tenant-a", company, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company scope list should be 403, got %d", res.StatusCode)
	}

	// 新建草稿：默认 draft，无发布时间。
	res, body := env.doJSON(http.MethodPost, "/admin/v1/announcements", "tenant-a", admin, map[string]any{
		"title": "系统维护通知", "content": "12 月 10 日凌晨维护", "target_type": 1, "is_pinned": true,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create announcement status=%d msg=%s", res.StatusCode, body.Msg)
	}
	created := decode[notificationapi.Announcement](t, body)
	if created.Status != "draft" || !created.IsPinned || created.PublishedAt != nil || created.Content == nil {
		t.Fatalf("unexpected created announcement %+v", created)
	}

	res, body = env.doJSON(http.MethodGet, "/admin/v1/announcements?keyword=维护&status=draft", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list announcements status=%d msg=%s", res.StatusCode, body.Msg)
	}
	page := decode[notificationapi.AnnouncementPage](t, body)
	if page.Total != 1 || len(page.List) != 1 || page.List[0].ID != created.ID {
		t.Fatalf("unexpected announcement page %+v", page)
	}

	// 编辑标题与目标端。
	res, body = env.doJSON(http.MethodPut, fmt.Sprintf("/admin/v1/announcements/%d", created.ID), "tenant-a", admin, map[string]any{
		"title": "系统维护通知（延期）", "content": "维护推迟到下周二", "target_type": 2, "is_pinned": false,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update announcement status=%d msg=%s", res.StatusCode, body.Msg)
	}
	updated := decode[notificationapi.Announcement](t, body)
	if updated.Title != "系统维护通知（延期）" || updated.TargetType != 2 || updated.IsPinned {
		t.Fatalf("unexpected updated announcement %+v", updated)
	}

	// 发布：记录发布时间；重复发布幂等，发布时间不变。
	res, body = env.doJSON(http.MethodPost, fmt.Sprintf("/admin/v1/announcements/%d/publish", created.ID), "tenant-a", admin, map[string]any{"action": "publish"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("publish announcement status=%d msg=%s", res.StatusCode, body.Msg)
	}
	published := decode[notificationapi.Announcement](t, body)
	if published.Status != "published" || published.PublishedAt == nil {
		t.Fatalf("unexpected published announcement %+v", published)
	}
	res, body = env.doJSON(http.MethodPost, fmt.Sprintf("/admin/v1/announcements/%d/publish", created.ID), "tenant-a", admin, map[string]any{"action": "publish"})
	republished := decode[notificationapi.Announcement](t, body)
	if res.StatusCode != http.StatusOK || republished.PublishedAt == nil || *republished.PublishedAt != *published.PublishedAt {
		t.Fatalf("republish changed published_at: %v -> %v", published.PublishedAt, republished.PublishedAt)
	}

	// 下线：回到草稿，保留首次发布时间。
	res, body = env.doJSON(http.MethodPost, fmt.Sprintf("/admin/v1/announcements/%d/publish", created.ID), "tenant-a", admin, map[string]any{"action": "offline"})
	offline := decode[notificationapi.Announcement](t, body)
	if res.StatusCode != http.StatusOK || offline.Status != "draft" || offline.PublishedAt == nil {
		t.Fatalf("unexpected offline announcement %+v", offline)
	}
	res, body = env.doJSON(http.MethodPost, fmt.Sprintf("/admin/v1/announcements/%d/publish", created.ID), "tenant-a", admin, map[string]any{"action": "archive"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid action should be 422, got %d msg=%s", res.StatusCode, body.Msg)
	}
	res, _ = env.doJSON(http.MethodPut, "/admin/v1/announcements/999999", "tenant-a", admin, map[string]any{
		"title": "不存在的公告", "target_type": 1, "is_pinned": false,
	})
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing announcement update should be 404, got %d", res.StatusCode)
	}
}
