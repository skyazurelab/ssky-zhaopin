package conversation_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	conversationapi "recruit/server/api/v1/conversations"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	_ "recruit/server/internal/modules/conversation"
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
	Errors []conversationapi.FieldError `json:"errors"`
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

	path := filepath.Join(t.TempDir(), "conversation.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedSchema(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("conversation-test-" + trace.New())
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
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			owner_user_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			short_name TEXT NOT NULL DEFAULT '',
			logo TEXT NOT NULL DEFAULT '',
			industry_id INTEGER NOT NULL DEFAULT 0,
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
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'published',
			company_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE resume (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			is_public INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE job_apply (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'miniapp',
			status TEXT NOT NULL DEFAULT 'submitted',
			last_action_at TEXT,
			company_remark TEXT NOT NULL DEFAULT '',
			user_remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE job_apply_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_apply_id INTEGER NOT NULL DEFAULT 0,
			from_status TEXT NOT NULL DEFAULT '',
			to_status TEXT NOT NULL DEFAULT '',
			operator_type TEXT NOT NULL DEFAULT '',
			operator_id INTEGER NOT NULL DEFAULT 0,
			remark TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE chat_conversation (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			last_message TEXT NOT NULL DEFAULT '',
			last_message_at TEXT,
			last_sender_type TEXT NOT NULL DEFAULT '',
			user_unread INTEGER NOT NULL DEFAULT 0,
			company_unread INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE chat_message (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			conversation_id INTEGER NOT NULL DEFAULT 0,
			sender_type TEXT NOT NULL DEFAULT 'user',
			sender_id INTEGER NOT NULL DEFAULT 0,
			content TEXT NOT NULL DEFAULT '',
			read_at TEXT,
			type TEXT NOT NULL DEFAULT 'text',
			file_id INTEGER NOT NULL DEFAULT 0,
			client_msg_id TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE file (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			purpose TEXT NOT NULL DEFAULT 'other',
			storage TEXT NOT NULL DEFAULT 'oss',
			object_key TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			mime TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			checksum TEXT NOT NULL DEFAULT '',
			scan_status TEXT NOT NULL DEFAULT 'pending',
			owner_type TEXT NOT NULL DEFAULT 'user',
			owner_id INTEGER NOT NULL DEFAULT 0,
			expires_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
	}
	ctx := context.Background()
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create table: %v\n%s", err, statement)
		}
	}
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

func (e *testEnv) update(table string, id int64, data g.Map) {
	e.t.Helper()
	if _, err := e.db.Model(table).Unscoped().Ctx(context.Background()).Data(data).Where("id", id).Update(); err != nil {
		e.t.Fatalf("update %s/%d: %v", table, id, err)
	}
}

func (e *testEnv) count(table, where string, args ...any) int {
	e.t.Helper()
	model := e.db.Model(table).Unscoped().Ctx(context.Background())
	if where != "" {
		model = model.Where(where, args...)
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

func (e *testEnv) insertCompany(tenantID, id int64, name string) {
	e.t.Helper()
	now := nowString()
	e.insert("company", g.Map{
		"id": id, "tenant_id": tenantID, "status": "active", "name": name,
		"short_name": name, "logo": "https://cdn.example.com/logo.png",
		"created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertCompanyUser(tenantID, id, companyID int64, realname string) {
	e.t.Helper()
	now := nowString()
	e.insert("company_user", g.Map{
		"id": id, "tenant_id": tenantID, "company_id": companyID,
		"username": fmt.Sprintf("company-%d", id), "realname": realname,
		"is_owner": 0, "status": "active", "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertJob(tenantID, id, companyID int64, title string) {
	e.t.Helper()
	now := nowString()
	e.insert("job", g.Map{
		"id": id, "tenant_id": tenantID, "company_id": companyID,
		"title": title, "status": "published", "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertApply(tenantID, id, userID, companyID, jobID int64, status string) {
	e.t.Helper()
	now := nowString()
	e.insert("job_apply", g.Map{
		"id": id, "tenant_id": tenantID, "user_id": userID, "company_id": companyID,
		"job_id": jobID, "resume_id": id, "source": "miniapp", "status": status,
		"last_action_at": now, "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertResume(tenantID, id, userID int64, isPublic int, status string) {
	e.t.Helper()
	now := nowString()
	e.insert("resume", g.Map{
		"id": id, "tenant_id": tenantID, "user_id": userID, "title": "默认简历",
		"name": "候选人", "mobile": fmt.Sprintf("139%08d", id), "status": status,
		"is_public": isPublic, "created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertFile(tenantID, id int64, scanStatus string) {
	e.t.Helper()
	now := nowString()
	e.insert("file", g.Map{
		"id": id, "tenant_id": tenantID, "purpose": "chat", "storage": "oss",
		"object_key": fmt.Sprintf("tenants/%d/chat/%d.png", tenantID, id),
		"url":        fmt.Sprintf("https://cdn.example.com/%d.png", id),
		"name":       "截图.png", "mime": "image/png", "size_bytes": 2048,
		"scan_status": scanStatus, "owner_type": "user", "owner_id": 1001,
		"created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertConversation(tenantID, userID, companyID, companyUserID, jobID int64, userUnread, companyUnread int, lastSenderType string) int64 {
	e.t.Helper()
	now := nowString()
	lastMessage := ""
	var lastAt any
	if lastSenderType != "" {
		lastMessage = "历史消息"
		lastAt = now
	}
	return e.insert("chat_conversation", g.Map{
		"tenant_id": tenantID, "user_id": userID, "company_id": companyID,
		"company_user_id": companyUserID, "job_id": jobID,
		"last_message": lastMessage, "last_message_at": lastAt,
		"last_sender_type": lastSenderType, "user_unread": userUnread,
		"company_unread": companyUnread, "status": "active",
		"created_at": now, "updated_at": now,
	})
}

func (e *testEnv) insertMessage(tenantID, conversationID int64, senderType string, senderID int64, content, clientMsgID string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("chat_message", g.Map{
		"tenant_id": tenantID, "conversation_id": conversationID,
		"sender_type": senderType, "sender_id": senderID, "content": content,
		"type": "text", "client_msg_id": clientMsgID,
		"created_at": now, "updated_at": now,
	})
}

func findConversation(list []conversationapi.ConversationSummary, id int64) *conversationapi.ConversationSummary {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

func decodeCursorID(t *testing.T, cursor string) int64 {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		t.Fatalf("decode cursor %q: %v", cursor, err)
	}
	id, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		t.Fatalf("parse cursor %q: %v", cursor, err)
	}
	return id
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestOpenConversationReused(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	env.insertApply(1, 7001, 1001, 10, 9001, "submitted")

	payload := map[string]any{"company_id": 10, "job_id": 9001}
	response, body := env.doJSON(http.MethodPost, "/api/v1/conversations", "tenant-a", user, payload)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("first open status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	created := decode[conversationapi.OpenConversationResult](t, body)
	if created.Reused || created.ID <= 0 {
		t.Fatalf("first open = %+v", created)
	}
	if created.Peer.Type != "company" || created.Peer.ID != 10 || created.Peer.Name != "Acme 科技" {
		t.Fatalf("peer = %+v", created.Peer)
	}
	if created.Job == nil || created.Job.ID != 9001 || created.Job.Title != "Go 后端工程师" {
		t.Fatalf("job = %+v", created.Job)
	}
	if created.UnreadCount != 0 || created.UpdatedAt == "" {
		t.Fatalf("summary = %+v", created)
	}

	response, body = env.doJSON(http.MethodPost, "/api/v1/conversations", "tenant-a", user, payload)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("repeat open status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	reused := decode[conversationapi.OpenConversationResult](t, body)
	if !reused.Reused || reused.ID != created.ID {
		t.Fatalf("reused = %+v, first=%d", reused, created.ID)
	}
	if env.count("chat_conversation", "tenant_id = ? AND user_id = ? AND company_id = ? AND job_id = ?", 1, 1001, 10, 9001) != 1 {
		t.Fatalf("repeated open created extra conversation")
	}
}

func TestOpenConversationRequiresApplication(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	companyToken := env.token(1, "5001", consts.ScopeCompany)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompanyUser(1, 5001, 10, "王五")
	env.insertJob(1, 9001, 10, "Go 后端工程师")

	response, body := env.doJSON(http.MethodPost, "/api/v1/conversations", "tenant-a", user, map[string]any{
		"company_id": 10, "job_id": 9001,
	})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("open without application status = %d, want 403, body=%+v", response.StatusCode, body)
	}
	if env.count("chat_conversation", "") != 0 {
		t.Fatalf("forbidden open created conversation")
	}

	response, _ = env.doJSON(http.MethodPost, "/company/v1/conversations", "tenant-a", companyToken, map[string]any{
		"user_id": 1002, "job_id": 9001,
	})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("company open without relation status = %d, want 403", response.StatusCode)
	}
	if env.count("chat_conversation", "") != 0 {
		t.Fatalf("company forbidden open created conversation")
	}

	env.insertResume(1, 7002, 1002, 1, "active")
	response, body = env.doJSON(http.MethodPost, "/company/v1/conversations", "tenant-a", companyToken, map[string]any{
		"user_id": 1002, "job_id": 9001,
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("company open public resume status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	opened := decode[conversationapi.OpenConversationResult](t, body)
	if opened.Peer.Type != "user" || opened.Peer.ID != 1002 || opened.Peer.Name != "李四" {
		t.Fatalf("company open peer = %+v", opened.Peer)
	}
}

func TestConversationListUnreadCount(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertJob(1, 9001, 10, "Go 后端工程师")

	unread := env.insertConversation(1, 1001, 10, 5001, 9001, 2, 1, "company")
	read := env.insertConversation(1, 1001, 10, 5001, 9001, 0, 0, "user")
	foreign := env.insertConversation(1, 1002, 10, 5001, 9001, 5, 0, "company")

	response, body := env.doJSON(http.MethodGet, "/api/v1/conversations", "tenant-a", user, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	result := decode[conversationapi.ConversationListResult](t, body)
	if result.Total != 2 || len(result.List) != 2 {
		t.Fatalf("list total=%d len=%d, want 2", result.Total, len(result.List))
	}
	if result.Page != 1 || result.PageSize != 20 {
		t.Fatalf("pagination = %d/%d, want 1/20", result.Page, result.PageSize)
	}
	unreadItem := findConversation(result.List, unread)
	if unreadItem == nil || unreadItem.UnreadCount != 2 || !unreadItem.Unreplied {
		t.Fatalf("unread conversation = %+v", unreadItem)
	}
	if unreadItem.LastMessage == nil || unreadItem.LastMessage.SenderType != "peer" || unreadItem.LastMessage.Preview != "历史消息" {
		t.Fatalf("last message = %+v", unreadItem.LastMessage)
	}
	if readItem := findConversation(result.List, read); readItem == nil || readItem.UnreadCount != 0 {
		t.Fatalf("read conversation = %+v", readItem)
	}
	if findConversation(result.List, foreign) != nil {
		t.Fatalf("foreign conversation %d leaked into list", foreign)
	}

	response, body = env.doJSON(http.MethodGet, "/api/v1/conversations/unread-count", "tenant-a", user, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unread count status = %d, want 200", response.StatusCode)
	}
	count := decode[conversationapi.UnreadCountResult](t, body)
	if count.UnreadTotal != 2 || count.UnreadConversations != 1 {
		t.Fatalf("unread count = %+v", count)
	}
}

func TestSendMessageDedupByClientMsgID(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 0, 9001, 0, 0, "")

	path := fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID)
	payload := map[string]any{
		"type": "text", "content": "您好，方便约个时间聊聊吗？", "client_msg_id": "client-msg-0001",
	}
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", user, payload)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("send status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	sent := decode[conversationapi.Message](t, body)
	if sent.ID <= 0 || sent.SenderType != "user" || sent.Content == nil || *sent.Content != payload["content"] {
		t.Fatalf("sent message = %+v", sent)
	}
	if env.count("chat_message", "") != 1 {
		t.Fatalf("message rows != 1")
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "company_unread") != 1 || recordString(row, "last_sender_type") != "user" {
		t.Fatalf("conversation after send = %+v", row)
	}

	payload["content"] = "重复提交不应覆盖"
	response, body = env.doJSON(http.MethodPost, path, "tenant-a", user, payload)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("repeat send status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	repeated := decode[conversationapi.Message](t, body)
	if repeated.ID != sent.ID {
		t.Fatalf("repeat send id = %d, want %d", repeated.ID, sent.ID)
	}
	if repeated.Content == nil || *repeated.Content != "您好，方便约个时间聊聊吗？" {
		t.Fatalf("repeat send content = %+v", repeated.Content)
	}
	if env.count("chat_message", "") != 1 {
		t.Fatalf("dedupe inserted extra message")
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "company_unread") != 1 {
		t.Fatalf("dedupe changed unread: %+v", row)
	}

	response, body = env.doJSON(http.MethodPost, path, "tenant-a", user, map[string]any{
		"type": "text", "content": "太短", "client_msg_id": "short",
	})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("short client_msg_id status = %d, want 422, body=%+v", response.StatusCode, body)
	}
	if fields := decode[fieldErrors](t, body); len(fields.Errors) == 0 || fields.Errors[0].Field != "client_msg_id" {
		t.Fatalf("short client_msg_id fields = %+v", fields)
	}
}

func TestSendMessageUpdatesUnread(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	companyToken := env.token(1, "5001", consts.ScopeCompany)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompanyUser(1, 5001, 10, "王五")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 0, 9001, 0, 0, "")

	longContent := strings.Repeat("长", 250)
	response, body := env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID), "tenant-a", user, map[string]any{
		"type": "text", "content": longContent, "client_msg_id": "client-msg-0002",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("user send status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	row := env.one("chat_conversation", conversationID)
	if recordInt(row, "company_unread") != 1 || recordInt(row, "user_unread") != 0 {
		t.Fatalf("unread after user send = %+v", row)
	}
	if recordString(row, "last_sender_type") != "user" {
		t.Fatalf("last sender after user send = %q", recordString(row, "last_sender_type"))
	}
	if got := utf8.RuneCountInString(recordString(row, "last_message")); got != 200 {
		t.Fatalf("last_message runes = %d, want 200", got)
	}

	response, body = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-a", companyToken, map[string]any{
		"type": "text", "content": "收到，我们看下简历", "client_msg_id": "client-msg-0003",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("company send status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	row = env.one("chat_conversation", conversationID)
	if recordInt(row, "user_unread") != 1 || recordInt(row, "company_unread") != 1 {
		t.Fatalf("unread after company send = %+v", row)
	}
	if recordString(row, "last_sender_type") != "company" || recordString(row, "last_message") != "收到，我们看下简历" {
		t.Fatalf("conversation after company send = %+v", row)
	}
	if env.count("chat_message", "") != 2 {
		t.Fatalf("message rows != 2")
	}
}

func TestMarkReadThroughMessage(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompanyUser(1, 5001, 10, "王五")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 5001, 9001, 3, 0, "company")

	first := env.insertMessage(1, conversationID, "company", 5001, "第一条", "company-msg-0001")
	second := env.insertMessage(1, conversationID, "company", 5001, "第二条", "company-msg-0002")
	third := env.insertMessage(1, conversationID, "company", 5001, "第三条", "company-msg-0003")
	env.insertMessage(1, conversationID, "user", 1001, "我的回复", "user-msg-0001")

	path := fmt.Sprintf("/api/v1/conversations/%d/read", conversationID)
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", user, map[string]any{"through_message_id": second})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("read through status = %d, want 204, body=%+v", response.StatusCode, body)
	}
	if recordString(env.one("chat_message", first), "read_at") == "" || recordString(env.one("chat_message", second), "read_at") == "" {
		t.Fatalf("messages up to through id not marked read")
	}
	if recordString(env.one("chat_message", third), "read_at") != "" {
		t.Fatalf("message after through id was marked read")
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "user_unread") != 1 {
		t.Fatalf("user_unread after partial read = %+v", row)
	}

	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", user, map[string]any{"through_message_id": second})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("repeat read status = %d, want 204", response.StatusCode)
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "user_unread") != 1 {
		t.Fatalf("repeat read changed unread: %+v", row)
	}

	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", user, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("read all status = %d, want 204", response.StatusCode)
	}
	if recordString(env.one("chat_message", third), "read_at") == "" {
		t.Fatalf("read all did not mark remaining message")
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "user_unread") != 0 {
		t.Fatalf("user_unread after read all = %+v", row)
	}
}

func TestMessageCursorPagination(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 0, 9001, 0, 0, "")

	ids := make([]int64, 0, 5)
	for i := 1; i <= 5; i++ {
		ids = append(ids, env.insertMessage(1, conversationID, "user", 1001, fmt.Sprintf("消息 %d", i), fmt.Sprintf("cursor-msg-%04d", i)))
	}

	path := fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID)
	response, body := env.doJSON(http.MethodGet, path+"?limit=2", "tenant-a", user, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("page 1 status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	page1 := decode[conversationapi.MessageListResult](t, body)
	if len(page1.List) != 2 || page1.List[0].ID != ids[3] || page1.List[1].ID != ids[4] {
		t.Fatalf("page 1 list = %+v, ids=%v", page1.List, ids)
	}
	if !page1.HasMore || page1.NextCursor == "" {
		t.Fatalf("page 1 has_more=%v cursor=%q", page1.HasMore, page1.NextCursor)
	}
	if cursorID := decodeCursorID(t, page1.NextCursor); cursorID != ids[3] {
		t.Fatalf("next cursor id = %d, want %d", cursorID, ids[3])
	}

	response, body = env.doJSON(http.MethodGet, path+"?limit=2&cursor="+page1.NextCursor, "tenant-a", user, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("page 2 status = %d, want 200", response.StatusCode)
	}
	page2 := decode[conversationapi.MessageListResult](t, body)
	if len(page2.List) != 2 || page2.List[0].ID != ids[1] || page2.List[1].ID != ids[2] {
		t.Fatalf("page 2 list = %+v", page2.List)
	}
	if !page2.HasMore || page2.NextCursor == "" {
		t.Fatalf("page 2 has_more=%v cursor=%q", page2.HasMore, page2.NextCursor)
	}

	response, body = env.doJSON(http.MethodGet, path+"?limit=2&cursor="+page2.NextCursor, "tenant-a", user, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("page 3 status = %d, want 200", response.StatusCode)
	}
	page3 := decode[conversationapi.MessageListResult](t, body)
	if len(page3.List) != 1 || page3.List[0].ID != ids[0] {
		t.Fatalf("page 3 list = %+v", page3.List)
	}
	if page3.HasMore || page3.NextCursor != "" {
		t.Fatalf("page 3 has_more=%v cursor=%q, want false/empty", page3.HasMore, page3.NextCursor)
	}

	response, body = env.doJSON(http.MethodGet, path+"?limit=101", "tenant-a", user, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("limit 101 status = %d, want 422, body=%+v", response.StatusCode, body)
	}
}

func TestCompanySharedInbox(t *testing.T) {
	env := newEnv(t)
	first := env.token(1, "5001", consts.ScopeCompany)
	second := env.token(1, "5002", consts.ScopeCompany)
	foreign := env.token(1, "5003", consts.ScopeCompany)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompany(1, 20, "Other 科技")
	env.insertCompanyUser(1, 5001, 10, "王五")
	env.insertCompanyUser(1, 5002, 10, "赵六")
	env.insertCompanyUser(1, 5003, 20, "钱七")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 5001, 9001, 0, 2, "user")

	response, body := env.doJSON(http.MethodGet, "/company/v1/conversations", "tenant-a", first, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company A list status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	listA := decode[conversationapi.ConversationListResult](t, body)
	if listA.Total != 1 || len(listA.List) != 1 || listA.List[0].ID != conversationID {
		t.Fatalf("company A list = %+v", listA)
	}
	if listA.List[0].UnreadCount != 2 || listA.List[0].Assignee == nil || listA.List[0].Assignee.CompanyUserID != 5001 {
		t.Fatalf("company A summary = %+v", listA.List[0])
	}

	response, body = env.doJSON(http.MethodGet, "/company/v1/conversations", "tenant-a", second, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company B list status = %d, want 200", response.StatusCode)
	}
	listB := decode[conversationapi.ConversationListResult](t, body)
	if listB.Total != 1 || len(listB.List) != 1 || listB.List[0].ID != conversationID || listB.List[0].UnreadCount != 2 {
		t.Fatalf("shared inbox list = %+v", listB)
	}

	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-a", second, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("shared inbox messages status = %d, want 200, body=%+v", response.StatusCode, body)
	}
	response, body = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-a", second, map[string]any{
		"type": "text", "content": "我来跟进", "client_msg_id": "shared-msg-0001",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("shared inbox send status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "company_user_id") != 5002 {
		t.Fatalf("assignee not moved to sender: %+v", row)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/conversations", "tenant-a", second, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company B list after send status = %d, want 200", response.StatusCode)
	}
	listB = decode[conversationapi.ConversationListResult](t, body)
	if listB.List[0].Assignee == nil || listB.List[0].Assignee.CompanyUserID != 5002 || listB.List[0].Assignee.Name != "赵六" {
		t.Fatalf("assignee after send = %+v", listB.List[0].Assignee)
	}

	response, body = env.doJSON(http.MethodGet, "/company/v1/conversations", "tenant-a", foreign, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("foreign company list status = %d, want 200", response.StatusCode)
	}
	if result := decode[conversationapi.ConversationListResult](t, body); result.Total != 0 {
		t.Fatalf("foreign company list = %+v", result)
	}
}

func TestFirstCompanyReplyAdvancesApply(t *testing.T) {
	env := newEnv(t)
	user := env.token(1, "1001", consts.ScopeApp)
	companyToken := env.token(1, "5001", consts.ScopeCompany)
	env.insertUser(1, 1001, "张三")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompanyUser(1, 5001, 10, "王五")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	env.insertApply(1, 7001, 1001, 10, 9001, "submitted")

	response, body := env.doJSON(http.MethodPost, "/api/v1/conversations", "tenant-a", user, map[string]any{
		"company_id": 10, "job_id": 9001,
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("open status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	opened := decode[conversationapi.OpenConversationResult](t, body)
	path := fmt.Sprintf("/company/v1/conversations/%d/messages", opened.ID)

	response, body = env.doJSON(http.MethodPost, path, "tenant-a", companyToken, map[string]any{
		"type": "text", "content": "您好，我们聊聊", "client_msg_id": "company-first-0001",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("first company reply status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	apply := env.one("job_apply", 7001)
	if recordString(apply, "status") != "communicating" {
		t.Fatalf("apply status = %q, want communicating", recordString(apply, "status"))
	}
	if recordString(apply, "last_action_at") == "" {
		t.Fatalf("apply last_action_at is empty")
	}
	if env.count("job_apply_log", "job_apply_id = ? AND from_status = ? AND to_status = ? AND operator_type = ?", 7001, "submitted", "communicating", "company") != 1 {
		t.Fatalf("communicating log missing")
	}

	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", companyToken, map[string]any{
		"type": "text", "content": "再补充一句", "client_msg_id": "company-first-0002",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("second company reply status = %d, want 201", response.StatusCode)
	}
	if env.count("job_apply_log", "job_apply_id = ? AND to_status = ?", 7001, "communicating") != 1 {
		t.Fatalf("second company reply wrote extra communicating log")
	}
	if recordString(env.one("job_apply", 7001), "status") != "communicating" {
		t.Fatalf("apply status changed on second reply")
	}
}

func TestCrossTenantConversationInvisible(t *testing.T) {
	env := newEnv(t)
	userA := env.token(1, "1001", consts.ScopeApp)
	userAOther := env.token(1, "1002", consts.ScopeApp)
	userB := env.token(2, "2001", consts.ScopeApp)
	companyA := env.token(1, "5001", consts.ScopeCompany)
	companyAOther := env.token(1, "5003", consts.ScopeCompany)
	companyB := env.token(2, "5002", consts.ScopeCompany)

	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	env.insertUser(2, 2001, "王五")
	env.insertCompany(1, 10, "Acme 科技")
	env.insertCompany(1, 30, "Tenant A Other 科技")
	env.insertCompany(2, 20, "Tenant B 科技")
	env.insertCompanyUser(1, 5001, 10, "企业A")
	env.insertCompanyUser(1, 5003, 30, "企业A其他")
	env.insertCompanyUser(2, 5002, 20, "企业B")
	env.insertJob(1, 9001, 10, "Go 后端工程师")
	conversationID := env.insertConversation(1, 1001, 10, 5001, 9001, 1, 1, "company")

	response, _ := env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID), "tenant-b", userB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant C GET status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-b", companyB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant company GET status = %d, want 404", response.StatusCode)
	}

	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID), "tenant-b", userB, map[string]any{
		"type": "text", "content": "越权消息", "client_msg_id": "cross-msg-0001",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant send status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/conversations/%d/read", conversationID), "tenant-b", userB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant read status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-b", companyB, map[string]any{
		"type": "text", "content": "越权企业消息", "client_msg_id": "cross-msg-0002",
	})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant company send status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/conversations/%d/read", conversationID), "tenant-b", companyB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant company read status = %d, want 404", response.StatusCode)
	}

	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID), "tenant-a", userA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("same tenant owner status = %d, want 200", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-a", companyA, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("same tenant owner company status = %d, want 200", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/conversations/%d/messages", conversationID), "tenant-a", userAOther, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("same tenant other user status = %d, want 404", response.StatusCode)
	}
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/conversations/%d/messages", conversationID), "tenant-a", companyAOther, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross company within tenant status = %d, want 404", response.StatusCode)
	}

	response, body := env.doJSON(http.MethodGet, "/api/v1/conversations", "tenant-b", userB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant list status = %d, want 200", response.StatusCode)
	}
	if result := decode[conversationapi.ConversationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant list = %+v", result)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/conversations", "tenant-b", companyB, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cross tenant company list status = %d, want 200", response.StatusCode)
	}
	if result := decode[conversationapi.ConversationListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant company list = %+v", result)
	}
	if env.count("chat_message", "") != 0 {
		t.Fatalf("cross tenant requests wrote messages")
	}
	if row := env.one("chat_conversation", conversationID); recordInt(row, "user_unread") != 1 || recordInt(row, "company_unread") != 1 {
		t.Fatalf("cross tenant requests changed unread: %+v", row)
	}
}
