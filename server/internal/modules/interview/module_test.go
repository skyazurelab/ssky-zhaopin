package interview_test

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

	api "recruit/server/api/v1/interviews"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	interviewrepo "recruit/server/internal/repository/interview"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "interview-module-test-secret"

const dbTimeLayout = "2006-01-02 15:04:05"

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
	Errors []api.FieldError `json:"errors"`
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

	path := filepath.Join(t.TempDir(), "interview.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedSchema(t, db)
	testkit.SeedAdminPermission(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("interview-test-" + trace.New())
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
			gender TEXT NOT NULL DEFAULT 'undisclosed',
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
			scale TEXT NOT NULL DEFAULT '',
			province_code TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT '',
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
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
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
			gender TEXT NOT NULL DEFAULT 'undisclosed',
			birth_date TEXT,
			mobile TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			education_level TEXT NOT NULL DEFAULT 'none',
			work_years INTEGER NOT NULL DEFAULT 0,
			is_default INTEGER NOT NULL DEFAULT 0,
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
		`CREATE UNIQUE INDEX uk_job_apply ON job_apply (tenant_id, job_id, user_id, resume_id)`,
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
		`CREATE TABLE interview (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			job_apply_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			round INTEGER NOT NULL DEFAULT 1,
			type TEXT NOT NULL DEFAULT 'onsite',
			status TEXT NOT NULL DEFAULT 'pending',
			scheduled_at TEXT,
			location TEXT NOT NULL DEFAULT '',
			meeting_url TEXT NOT NULL DEFAULT '',
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			feedback TEXT,
			duration_minutes INTEGER NOT NULL DEFAULT 0,
			confirmed_at TEXT,
			canceled_reason TEXT NOT NULL DEFAULT '',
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
	req, err := http.NewRequest(method, e.base+path, body)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if payload != nil {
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
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(bytes.TrimSpace(raw)) > 0 {
		if err = json.Unmarshal(raw, &env); err != nil {
			e.t.Fatalf("decode envelope %q: %v", raw, err)
		}
	}
	return response, env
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
	return time.Now().UTC().Format(dbTimeLayout)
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
		model = model.Where(where, args...)
	}
	count, err := model.Count()
	if err != nil {
		e.t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func (e *testEnv) insertUser(tenantID, id int64, nickname string) {
	e.t.Helper()
	now := nowString()
	e.insert("user", g.Map{
		"id":         id,
		"tenant_id":  tenantID,
		"mobile":     fmt.Sprintf("138%08d", id),
		"nickname":   nickname,
		"avatar":     "",
		"gender":     "male",
		"status":     "active",
		"created_at": now,
		"updated_at": now,
	})
}

func (e *testEnv) insertCompany(tenantID int64, name string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("company", g.Map{
		"tenant_id":  tenantID,
		"status":     "active",
		"name":       name,
		"short_name": name,
		"created_at": now,
		"updated_at": now,
	})
}

func (e *testEnv) insertJob(tenantID, companyID int64, title string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("job", g.Map{
		"tenant_id":  tenantID,
		"status":     "published",
		"company_id": companyID,
		"title":      title,
		"created_at": now,
		"updated_at": now,
	})
}

func (e *testEnv) insertResume(tenantID, userID int64, name, mobile string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("resume", g.Map{
		"tenant_id":       tenantID,
		"user_id":         userID,
		"title":           name + "的简历",
		"name":            name,
		"gender":          "male",
		"birth_date":      "1997-01-01",
		"mobile":          mobile,
		"email":           "candidate@example.com",
		"education_level": "bachelor",
		"work_years":      6,
		"is_default":      1,
		"status":          "active",
		"is_public":       1,
		"created_at":      now,
		"updated_at":      now,
	})
}

func (e *testEnv) insertApplication(tenantID, companyID, jobID, userID, resumeID int64, status string) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("job_apply", g.Map{
		"tenant_id":      tenantID,
		"job_id":         jobID,
		"company_id":     companyID,
		"user_id":        userID,
		"resume_id":      resumeID,
		"source":         "miniapp",
		"status":         status,
		"last_action_at": now,
		"company_remark": "",
		"user_remark":    "",
		"created_at":     now,
		"updated_at":     now,
	})
}

type noticeRow struct {
	ReceiverType string `orm:"receiver_type"`
	ReceiverID   int64  `orm:"receiver_id"`
	BizType      string `orm:"biz_type"`
	Title        string `orm:"title"`
	Content      string `orm:"content"`
	LinkType     string `orm:"link_type"`
	LinkValue    string `orm:"link_value"`
}

func (e *testEnv) noticeRows(where string, args ...any) []noticeRow {
	e.t.Helper()
	model := e.db.Model("user_notice").Unscoped().Ctx(context.Background())
	if where != "" {
		model = model.Where(where, args...)
	}
	var rows []noticeRow
	if err := model.Order("id ASC").Scan(&rows); err != nil {
		e.t.Fatalf("read user_notice: %v", err)
	}
	return rows
}

func (e *testEnv) insertInterviewRow(tenantID, appID, jobID, companyID, userID int64, round int, typ, status, scheduledAt string, duration int) int64 {
	e.t.Helper()
	now := nowString()
	return e.insert("interview", g.Map{
		"tenant_id":        tenantID,
		"job_apply_id":     appID,
		"job_id":           jobID,
		"company_id":       companyID,
		"user_id":          userID,
		"round":            round,
		"type":             typ,
		"status":           status,
		"scheduled_at":     scheduledAt,
		"location":         "",
		"meeting_url":      "https://meeting.example.com/abc",
		"contact_name":     "",
		"contact_mobile":   "",
		"remark":           "",
		"duration_minutes": duration,
		"canceled_reason":  "",
		"created_at":       now,
		"updated_at":       now,
	})
}

// ---------------------------------------------------------------------------
// 请求辅助
// ---------------------------------------------------------------------------

func futureAt(offset time.Duration) string {
	return time.Now().Add(offset).Truncate(time.Second).Format(time.RFC3339)
}

func createPayload(appID int64, round int, typ, scheduledAt string, duration int) map[string]any {
	payload := map[string]any{
		"application_id":   appID,
		"round":            round,
		"type":             typ,
		"scheduled_at":     scheduledAt,
		"duration_minutes": duration,
	}
	switch typ {
	case "onsite":
		payload["location"] = "上海市浦东新区世纪大道 100 号"
	case "video":
		payload["meeting_url"] = "https://meeting.example.com/abc-defg"
	case "phone":
		payload["location"] = ""
		payload["meeting_url"] = ""
	}
	return payload
}

func (e *testEnv) mustCreateInterview(tenant, token string, payload map[string]any) api.Interview {
	e.t.Helper()
	response, body := e.doJSON(http.MethodPost, "/company/v1/interviews", tenant, token, payload)
	if response.StatusCode != http.StatusCreated {
		e.t.Fatalf("create interview status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	object := decode[api.Interview](e.t, body)
	if object.ID <= 0 {
		e.t.Fatalf("create interview returned id=%d", object.ID)
	}
	return object
}

func (e *testEnv) assertStatus(response *http.Response, want int, context string) {
	e.t.Helper()
	if response.StatusCode != want {
		e.t.Fatalf("%s status = %d, want %d", context, response.StatusCode, want)
	}
}

func hasField(fields []api.FieldError, name string) bool {
	for _, item := range fields {
		if item.Field == name {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestInterviewCreateAdvancesApply(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")

	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	scheduled := futureAt(2 * time.Hour)
	response, body := env.doJSON(http.MethodPost, "/company/v1/interviews", "tenant-a", companyToken,
		createPayload(appID, 1, "video", scheduled, 60))
	env.assertStatus(response, http.StatusCreated, "create interview")

	created := decode[api.Interview](t, body)
	if created.ApplicationID != appID || created.Round != 1 || created.Status != "pending" || created.Type != "video" {
		t.Fatalf("created interview = %+v", created)
	}
	if created.Job.ID != jobID || created.Company.ID != companyID || created.Candidate.UserID != 1001 {
		t.Fatalf("created summaries = %+v", created)
	}
	if created.ConfirmedAt != nil || created.Location != nil || created.MeetingURL == nil {
		t.Fatalf("created nullable fields = %+v", created)
	}
	wantLocation := fmt.Sprintf("/company/v1/interviews/%d", created.ID)
	if location := response.Header.Get("Location"); location != wantLocation {
		t.Fatalf("Location = %q, want %q", location, wantLocation)
	}
	if count := env.count("interview", "id = ? AND status = ? AND round = ?", created.ID, "pending", 1); count != 1 {
		t.Fatalf("interview rows = %d, want 1", count)
	}
	if count := env.count("job_apply", "id = ? AND status = ?", appID, "interviewing"); count != 1 {
		t.Fatal("job_apply was not advanced to interviewing")
	}
	if count := env.count("job_apply_log", "job_apply_id = ? AND to_status = ? AND remark = ?",
		appID, "interviewing", "已安排面试"); count != 1 {
		t.Fatalf("interviewing log rows = %d, want 1", count)
	}
}

func TestInterviewRoundUniquePerApply(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	first := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 1, "video", futureAt(2*time.Hour), 60))

	response, body := env.doJSON(http.MethodPost, "/company/v1/interviews", "tenant-a", companyToken,
		createPayload(appID, 1, "video", futureAt(5*time.Hour), 60))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate round status = %d, want 409, body=%+v", response.StatusCode, body)
	}
	if count := env.count("interview", "job_apply_id = ? AND round = ?", appID, 1); count != 1 {
		t.Fatalf("round 1 rows = %d, want 1", count)
	}

	second := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 2, "video", futureAt(5*time.Hour), 60))
	if second.Round != 2 || second.ID == first.ID {
		t.Fatalf("round 2 interview = %+v", second)
	}
}

func TestInterviewTypeFieldValidation(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	valid := func(typ string) map[string]any {
		return createPayload(appID, 1, typ, futureAt(2*time.Hour), 60)
	}

	cases := []struct {
		name   string
		change func(map[string]any)
		field  string
	}{
		{name: "onsite requires location", change: func(p map[string]any) {
			p["type"] = "onsite"
			delete(p, "location")
		}, field: "location"},
		{name: "video requires meeting url", change: func(p map[string]any) { delete(p, "meeting_url") }, field: "meeting_url"},
		{name: "invalid type", change: func(p map[string]any) { p["type"] = "online" }, field: "type"},
		{name: "invalid round", change: func(p map[string]any) { p["round"] = 11 }, field: "round"},
		{name: "invalid duration", change: func(p map[string]any) { p["duration_minutes"] = 10 }, field: "duration_minutes"},
		{name: "past scheduled time", change: func(p map[string]any) {
			p["scheduled_at"] = time.Now().Add(-time.Hour).Format(time.RFC3339)
		}, field: "scheduled_at"},
		{name: "invalid meeting url", change: func(p map[string]any) { p["meeting_url"] = "not-a-url" }, field: "meeting_url"},
	}

	for _, item := range cases {
		payload := valid("video")
		item.change(payload)
		response, body := env.doJSON(http.MethodPost, "/company/v1/interviews", "tenant-a", companyToken, payload)
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("%s status = %d, want 422, body=%+v", item.name, response.StatusCode, body)
		}
		fields := decode[fieldErrors](t, body)
		if !hasField(fields.Errors, item.field) {
			t.Fatalf("%s fields = %+v, want %s", item.name, fields.Errors, item.field)
		}
	}

	// phone 允许 location / meeting_url 都为空。
	phone := valid("phone")
	response, _ := env.doJSON(http.MethodPost, "/company/v1/interviews", "tenant-a", companyToken, phone)
	env.assertStatus(response, http.StatusCreated, "phone interview")

	if count := env.count("interview", ""); count != 1 {
		t.Fatalf("interview rows = %d, want 1", count)
	}
}

func TestInterviewConfirmOnlyOwner(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	env.insertUser(2, 2001, "王五")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	created := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 1, "video", futureAt(2*time.Hour), 60))

	ownerToken := env.token(1, "1001", consts.ScopeApp)
	path := fmt.Sprintf("/api/v1/interviews/%d/confirm", created.ID)
	response, body := env.doJSON(http.MethodPost, path, "tenant-a", ownerToken, nil)
	env.assertStatus(response, http.StatusOK, "confirm")
	action := decode[api.InterviewAction](t, body)
	if action.ID != created.ID || action.Status != "confirmed" || action.ScheduledAt == "" {
		t.Fatalf("confirm action = %+v", action)
	}
	if count := env.count("interview", "id = ? AND status = ? AND confirmed_at IS NOT NULL", created.ID, "confirmed"); count != 1 {
		t.Fatal("confirmed_at not written")
	}

	// 重复确认幂等 200，不重复写 confirmed_at。
	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", ownerToken, nil)
	env.assertStatus(response, http.StatusOK, "confirm replay")

	// 同租户其他用户、跨租户用户一律 404。
	otherToken := env.token(1, "1002", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodPost, path, "tenant-a", otherToken, nil)
	env.assertStatus(response, http.StatusNotFound, "confirm other user")
	crossToken := env.token(2, "2001", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodPost, path, "tenant-b", crossToken, nil)
	env.assertStatus(response, http.StatusNotFound, "confirm cross tenant")

	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/interviews/%d", created.ID), "tenant-a", otherToken, nil)
	env.assertStatus(response, http.StatusNotFound, "get other user")
}

func TestInterviewCancelBothSides(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	resume1 := env.insertResume(1, 1001, "张三", "13800000000")
	resume2 := env.insertResume(1, 1002, "李四", "13900000000")
	app1 := env.insertApplication(1, companyID, jobID, 1001, resume1, "submitted")
	app2 := env.insertApplication(1, companyID, jobID, 1002, resume2, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	interview1 := env.mustCreateInterview("tenant-a", companyToken, createPayload(app1, 1, "video", futureAt(2*time.Hour), 60))
	interview2 := env.mustCreateInterview("tenant-a", companyToken, createPayload(app2, 1, "video", futureAt(4*time.Hour), 60))

	// C 端取消本人面试。
	ownerToken := env.token(1, "1001", consts.ScopeApp)
	path1 := fmt.Sprintf("/api/v1/interviews/%d/cancel", interview1.ID)
	response, body := env.doJSON(http.MethodPost, path1, "tenant-a", ownerToken, map[string]any{"reason": "计划有变"})
	env.assertStatus(response, http.StatusOK, "candidate cancel")
	if action := decode[api.InterviewAction](t, body); action.Status != "cancelled" {
		t.Fatalf("candidate cancel action = %+v", action)
	}
	if count := env.count("interview", "id = ? AND status = ? AND canceled_reason = ?", interview1.ID, "cancelled", "计划有变"); count != 1 {
		t.Fatal("candidate cancel reason missing")
	}

	// 重复取消幂等 200，且不覆盖原因。
	response, _ = env.doJSON(http.MethodPost, path1, "tenant-a", ownerToken, map[string]any{"reason": "再次取消"})
	env.assertStatus(response, http.StatusOK, "candidate cancel replay")
	if count := env.count("interview", "id = ? AND canceled_reason = ?", interview1.ID, "计划有变"); count != 1 {
		t.Fatal("candidate cancel replay overwrote reason")
	}

	// 企业端取消本企业面试。
	path2 := fmt.Sprintf("/company/v1/interviews/%d/cancel", interview2.ID)
	response, body = env.doJSON(http.MethodPost, path2, "tenant-a", companyToken, map[string]any{"reason": "岗位调整"})
	env.assertStatus(response, http.StatusOK, "company cancel")
	if action := decode[api.InterviewAction](t, body); action.Status != "cancelled" {
		t.Fatalf("company cancel action = %+v", action)
	}
	response, _ = env.doJSON(http.MethodPost, path2, "tenant-a", companyToken, map[string]any{"reason": "岗位调整"})
	env.assertStatus(response, http.StatusOK, "company cancel replay")

	// 原因长度不合法 → 422。
	interview3 := env.mustCreateInterview("tenant-a", companyToken, createPayload(app1, 2, "video", futureAt(6*time.Hour), 60))
	response, body = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/interviews/%d/cancel", interview3.ID),
		"tenant-a", ownerToken, map[string]any{"reason": "x"})
	env.assertStatus(response, http.StatusUnprocessableEntity, "cancel invalid reason")
	if fields := decode[fieldErrors](t, body); !hasField(fields.Errors, "reason") {
		t.Fatalf("cancel fields = %+v, want reason", fields.Errors)
	}

	// completed 不可取消 → 409。
	if _, err := env.db.Model("interview").Unscoped().Ctx(context.Background()).
		Data(g.Map{"status": "completed", "feedback": "已面试"}).Where("id", interview3.ID).Update(); err != nil {
		t.Fatalf("mark completed: %v", err)
	}
	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/company/v1/interviews/%d/cancel", interview3.ID),
		"tenant-a", companyToken, map[string]any{"reason": "临时取消"})
	env.assertStatus(response, http.StatusConflict, "cancel completed")
}

func TestInterviewCompleteRequiresFeedback(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	ownerToken := env.token(1, "1001", consts.ScopeApp)
	created := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 1, "video", futureAt(2*time.Hour), 60))
	completePath := fmt.Sprintf("/company/v1/interviews/%d/complete", created.ID)

	// pending 不能直接完成。
	response, _ := env.doJSON(http.MethodPost, completePath, "tenant-a", companyToken, map[string]any{"feedback": "表现不错"})
	env.assertStatus(response, http.StatusConflict, "complete pending")

	response, _ = env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/interviews/%d/confirm", created.ID),
		"tenant-a", ownerToken, nil)
	env.assertStatus(response, http.StatusOK, "confirm before complete")

	for _, feedback := range []string{"", "x"} {
		response, body := env.doJSON(http.MethodPost, completePath, "tenant-a", companyToken, map[string]any{"feedback": feedback})
		env.assertStatus(response, http.StatusUnprocessableEntity, "complete invalid feedback")
		if fields := decode[fieldErrors](t, body); !hasField(fields.Errors, "feedback") {
			t.Fatalf("complete fields = %+v, want feedback", fields.Errors)
		}
	}

	response, body := env.doJSON(http.MethodPost, completePath, "tenant-a", companyToken, map[string]any{"feedback": "表现不错"})
	env.assertStatus(response, http.StatusOK, "complete")
	if action := decode[api.InterviewAction](t, body); action.Status != "completed" {
		t.Fatalf("complete action = %+v", action)
	}
	if count := env.count("interview", "id = ? AND status = ? AND feedback = ?", created.ID, "completed", "表现不错"); count != 1 {
		t.Fatal("feedback not written")
	}
	// 完成面试不改变投递状态。
	if count := env.count("job_apply", "id = ? AND status = ?", appID, "interviewing"); count != 1 {
		t.Fatal("complete changed job_apply status")
	}
	response, _ = env.doJSON(http.MethodPost, completePath, "tenant-a", companyToken, map[string]any{"feedback": "再次完成"})
	env.assertStatus(response, http.StatusConflict, "complete replay")

	// 企业详情可见 feedback，C 端详情为 null。
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/company/v1/interviews/%d", created.ID), "tenant-a", companyToken, nil)
	env.assertStatus(response, http.StatusOK, "company detail")
	companyDetail := decode[api.Interview](t, body)
	if companyDetail.Feedback == nil || *companyDetail.Feedback != "表现不错" {
		t.Fatalf("company feedback = %+v", companyDetail.Feedback)
	}
	response, body = env.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/interviews/%d", created.ID), "tenant-a", ownerToken, nil)
	env.assertStatus(response, http.StatusOK, "candidate detail")
	candidateDetail := decode[api.Interview](t, body)
	if candidateDetail.Feedback != nil {
		t.Fatalf("candidate feedback = %+v, want nil", candidateDetail.Feedback)
	}
}

func TestInterviewRescheduleCancelsOld(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)
	ownerToken := env.token(1, "1001", consts.ScopeApp)

	firstTime := futureAt(2 * time.Hour)
	old := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 1, "video", firstTime, 60))
	response, _ := env.doJSON(http.MethodPost, fmt.Sprintf("/api/v1/interviews/%d/confirm", old.ID),
		"tenant-a", ownerToken, nil)
	env.assertStatus(response, http.StatusOK, "confirm before reschedule")

	newTime := futureAt(26 * time.Hour)
	response, body := env.doJSON(http.MethodPatch, fmt.Sprintf("/company/v1/interviews/%d", old.ID), "tenant-a", companyToken,
		map[string]any{
			"type":             "onsite",
			"location":         "上海市徐汇区漕溪北路 1 号",
			"duration_minutes": 90,
			"scheduled_at":     newTime,
			"remark":           "面试改期",
		})
	env.assertStatus(response, http.StatusOK, "reschedule")
	fresh := decode[api.Interview](t, body)
	if fresh.ID == old.ID || fresh.Round != old.Round || fresh.Status != "pending" {
		t.Fatalf("rescheduled interview = %+v", fresh)
	}
	if fresh.Type != "onsite" || fresh.DurationMinutes != 90 || fresh.ConfirmedAt != nil {
		t.Fatalf("rescheduled fields = %+v", fresh)
	}
	if fresh.Location == nil || *fresh.Location != "上海市徐汇区漕溪北路 1 号" {
		t.Fatalf("rescheduled location = %+v", fresh.Location)
	}
	wantTime, err := time.Parse(time.RFC3339, newTime)
	if err != nil {
		t.Fatalf("parse new time: %v", err)
	}
	gotTime, err := time.Parse(time.RFC3339, fresh.ScheduledAt)
	if err != nil || !gotTime.Equal(wantTime) {
		t.Fatalf("scheduled_at = %q, want %q (err=%v)", fresh.ScheduledAt, newTime, err)
	}
	if fresh.Remark == nil || *fresh.Remark != "面试改期" {
		t.Fatalf("rescheduled remark = %+v", fresh.Remark)
	}

	if count := env.count("interview", ""); count != 2 {
		t.Fatalf("interview rows = %d, want 2", count)
	}
	if count := env.count("interview", "id = ? AND status = ? AND canceled_reason = ?", old.ID, "cancelled", "rescheduled"); count != 1 {
		t.Fatal("old interview was not cancelled as rescheduled")
	}
	if count := env.count("interview", "id = ? AND status = ? AND round = ?", fresh.ID, "pending", old.Round); count != 1 {
		t.Fatal("new interview is not pending with same round")
	}

	// 旧记录已取消，不能再改期。
	response, _ = env.doJSON(http.MethodPatch, fmt.Sprintf("/company/v1/interviews/%d", old.ID), "tenant-a", companyToken,
		map[string]any{"scheduled_at": futureAt(48 * time.Hour)})
	env.assertStatus(response, http.StatusConflict, "reschedule cancelled")
}

func TestInterviewNoShowSQLIdempotent(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")

	past := time.Now().UTC().Add(-4 * time.Hour).Format(dbTimeLayout)
	future := time.Now().UTC().Add(2 * time.Hour).Format(dbTimeLayout)
	oldPending := env.insertInterviewRow(1, appID, jobID, companyID, 1001, 1, "video", "pending", past, 60)
	oldConfirmed := env.insertInterviewRow(1, appID, jobID, companyID, 1001, 2, "video", "confirmed", past, 60)
	futurePending := env.insertInterviewRow(1, appID, jobID, companyID, 1001, 3, "video", "pending", future, 60)
	oldCompleted := env.insertInterviewRow(1, appID, jobID, companyID, 1001, 4, "video", "completed", past, 60)

	ctx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive})
	affected, err := interviewrepo.MarkNoShow(ctx, interviewrepo.NowString())
	if err != nil {
		t.Fatalf("mark no_show: %v", err)
	}
	if affected != 2 {
		t.Fatalf("first mark affected = %d, want 2", affected)
	}
	affected, err = interviewrepo.MarkNoShow(ctx, interviewrepo.NowString())
	if err != nil {
		t.Fatalf("mark no_show second: %v", err)
	}
	if affected != 0 {
		t.Fatalf("second mark affected = %d, want 0", affected)
	}

	if count := env.count("interview", "id IN (?, ?) AND status = ?", oldPending, oldConfirmed, "no_show"); count != 2 {
		t.Fatalf("timed out rows marked no_show = %d, want 2", count)
	}
	if count := env.count("interview", "id = ? AND status = ?", futurePending, "pending"); count != 1 {
		t.Fatal("future interview was changed")
	}
	if count := env.count("interview", "id = ? AND status = ?", oldCompleted, "completed"); count != 1 {
		t.Fatal("completed interview was changed")
	}
}

func TestCrossTenantInterviewInvisible(t *testing.T) {
	env := newEnv(t)
	companyA := env.insertCompany(1, "Acme 科技")
	companyB := env.insertCompany(1, "Globex 科技")
	companyC := env.insertCompany(2, "Tenant B 科技")
	jobA := env.insertJob(1, companyA, "Go 后端工程师")
	jobB := env.insertJob(1, companyB, "Java 后端工程师")
	jobC := env.insertJob(2, companyC, "Python 后端工程师")
	env.insertUser(1, 1001, "张三")
	env.insertUser(1, 1002, "李四")
	env.insertUser(2, 2001, "王五")
	resume1 := env.insertResume(1, 1001, "张三", "13800000000")
	resume2 := env.insertResume(1, 1002, "李四", "13900000000")
	resume3 := env.insertResume(2, 2001, "王五", "13700000000")
	appA := env.insertApplication(1, companyA, jobA, 1001, resume1, "submitted")
	env.insertApplication(1, companyB, jobB, 1002, resume2, "submitted")
	env.insertApplication(2, companyC, jobC, 2001, resume3, "submitted")
	companyTokenA := env.token(1, fmt.Sprintf("company:%d", companyA), consts.ScopeCompany)
	companyTokenB := env.token(1, fmt.Sprintf("company:%d", companyB), consts.ScopeCompany)
	interviewA := env.mustCreateInterview("tenant-a", companyTokenA, createPayload(appA, 1, "video", futureAt(2*time.Hour), 60))

	crossTenantToken := env.token(2, "2001", consts.ScopeApp)
	sameTenantOtherToken := env.token(1, "1002", consts.ScopeApp)
	path := fmt.Sprintf("/api/v1/interviews/%d", interviewA.ID)

	response, _ := env.doJSON(http.MethodGet, path, "tenant-b", crossTenantToken, nil)
	env.assertStatus(response, http.StatusNotFound, "cross tenant get")
	response, _ = env.doJSON(http.MethodGet, path, "tenant-a", sameTenantOtherToken, nil)
	env.assertStatus(response, http.StatusNotFound, "other user get")
	response, _ = env.doJSON(http.MethodPost, path+"/confirm", "tenant-b", crossTenantToken, nil)
	env.assertStatus(response, http.StatusNotFound, "cross tenant confirm")
	response, _ = env.doJSON(http.MethodPost, path+"/confirm", "tenant-a", sameTenantOtherToken, nil)
	env.assertStatus(response, http.StatusNotFound, "other user confirm")
	response, _ = env.doJSON(http.MethodPost, path+"/cancel", "tenant-b", crossTenantToken, map[string]any{"reason": "越权取消"})
	env.assertStatus(response, http.StatusNotFound, "cross tenant cancel")

	// 同租户其他企业不可见。
	companyPath := fmt.Sprintf("/company/v1/interviews/%d", interviewA.ID)
	response, _ = env.doJSON(http.MethodGet, companyPath, "tenant-a", companyTokenB, nil)
	env.assertStatus(response, http.StatusNotFound, "cross company get")
	response, _ = env.doJSON(http.MethodPatch, companyPath, "tenant-a", companyTokenB, map[string]any{"scheduled_at": futureAt(30 * time.Hour)})
	env.assertStatus(response, http.StatusNotFound, "cross company update")
	response, _ = env.doJSON(http.MethodPost, companyPath+"/complete", "tenant-a", companyTokenB, map[string]any{"feedback": "越权评价"})
	env.assertStatus(response, http.StatusNotFound, "cross company complete")
	response, _ = env.doJSON(http.MethodPost, companyPath+"/cancel", "tenant-a", companyTokenB, map[string]any{"reason": "越权取消"})
	env.assertStatus(response, http.StatusNotFound, "cross company cancel")

	// 列表与后台查询都不泄露。
	response, body := env.doJSON(http.MethodGet, "/api/v1/interviews", "tenant-b", crossTenantToken, nil)
	env.assertStatus(response, http.StatusOK, "cross tenant list")
	if result := decode[api.InterviewListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant list total = %d", result.Total)
	}
	response, body = env.doJSON(http.MethodGet, "/company/v1/interviews", "tenant-a", companyTokenB, nil)
	env.assertStatus(response, http.StatusOK, "cross company list")
	if result := decode[api.InterviewListResult](t, body); result.Total != 0 {
		t.Fatalf("cross company list total = %d", result.Total)
	}
	response, body = env.doJSON(http.MethodGet, "/api/v1/interviews", "tenant-a", sameTenantOtherToken, nil)
	env.assertStatus(response, http.StatusOK, "other user list")
	if result := decode[api.InterviewListResult](t, body); result.Total != 0 {
		t.Fatalf("other user list total = %d", result.Total)
	}
	crossAdmin := env.token(2, "2", consts.ScopeAdmin)
	response, body = env.doJSON(http.MethodGet, "/admin/v1/interviews", "tenant-b", crossAdmin, nil)
	env.assertStatus(response, http.StatusOK, "cross tenant admin list")
	if result := decode[api.InterviewListResult](t, body); result.Total != 0 {
		t.Fatalf("cross tenant admin total = %d", result.Total)
	}

	adminA := env.token(1, "1", consts.ScopeAdmin)
	response, body = env.doJSON(http.MethodGet, "/admin/v1/interviews", "tenant-a", adminA, nil)
	env.assertStatus(response, http.StatusOK, "admin list")
	adminResult := decode[api.InterviewListResult](t, body)
	if adminResult.Total != 1 || len(adminResult.List) != 1 || adminResult.List[0].ID != interviewA.ID {
		t.Fatalf("admin list = %+v", adminResult)
	}
	if adminResult.Stats != nil {
		t.Fatal("admin list must not include stats")
	}
}

func TestInterviewCreateNotifiesUser(t *testing.T) {
	env := newEnv(t)
	companyID := env.insertCompany(1, "Acme 科技")
	jobID := env.insertJob(1, companyID, "Go 后端工程师")
	env.insertUser(1, 1001, "张三")
	resumeID := env.insertResume(1, 1001, "张三", "13800000000")
	appID := env.insertApplication(1, companyID, jobID, 1001, resumeID, "submitted")
	companyToken := env.token(1, fmt.Sprintf("company:%d", companyID), consts.ScopeCompany)

	created := env.mustCreateInterview("tenant-a", companyToken, createPayload(appID, 1, "video", futureAt(2*time.Hour), 60))

	rows := env.noticeRows("receiver_type = ? AND receiver_id = ?", "user", 1001)
	if len(rows) != 1 {
		t.Fatalf("user notices = %d, want 1: %+v", len(rows), rows)
	}
	row := rows[0]
	if row.BizType != "interview" {
		t.Fatalf("notice biz_type = %q, want interview", row.BizType)
	}
	if row.Title != "面试邀约" {
		t.Fatalf("notice title = %q, want 面试邀约", row.Title)
	}
	if row.LinkType != "interview" || row.LinkValue != fmt.Sprintf("%d", created.ID) {
		t.Fatalf("notice link = %s/%s, want interview/%d", row.LinkType, row.LinkValue, created.ID)
	}
	if !strings.Contains(row.Content, "Go 后端工程师") {
		t.Fatalf("notice content = %q, want job title", row.Content)
	}
	if companyRows := env.noticeRows("receiver_type = ?", "company_user"); len(companyRows) != 0 {
		t.Fatalf("company_user notices = %d, want 0 on invite", len(companyRows))
	}
}
