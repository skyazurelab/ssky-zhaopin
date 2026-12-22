package moderation_test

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

	apimod "recruit/server/api/v1/moderation"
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

type recordPage struct {
	List     []apimod.Record `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type wordPage struct {
	List     []apimod.SensitiveWord `json:"list"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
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
	seedFixtures(t, db)
	testkit.SeedAdminPermission(t, db)
	dbtest.SyncIdentity(t, db)
	if _, err := db.Exec(context.Background(), "UPDATE "+dbtest.Quote(db, "admin_user")+" SET "+dbtest.Quote(db, "phone")+" = '13800000001'"); err != nil {
		t.Fatalf("seed admin phone: %v", err)
	}

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("moderation-test-" + trace.New())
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

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE moderation_task (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			target_type TEXT NOT NULL DEFAULT '',
			target_id TEXT NOT NULL DEFAULT '',
			target_title TEXT NOT NULL DEFAULT '',
			priority TEXT NOT NULL DEFAULT 'normal',
			status TEXT NOT NULL DEFAULT 'pending',
			submitter_type TEXT NOT NULL DEFAULT 'user',
			submitter_id INTEGER NOT NULL DEFAULT 0,
			submitter_name TEXT NOT NULL DEFAULT '',
			snapshot_json TEXT NULL,
			reason TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			penalty TEXT NOT NULL DEFAULT 'none',
			reviewer_id INTEGER NOT NULL DEFAULT 0,
			reviewed_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE sensitive_word (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			keyword TEXT NOT NULL,
			category TEXT NOT NULL DEFAULT '',
			level TEXT NOT NULL DEFAULT 'review',
			enabled INTEGER NOT NULL DEFAULT 1,
			remark TEXT NOT NULL DEFAULT '',
			hit_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending_review',
			deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending_review',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE article (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'draft',
			published_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, row g.Map) {
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
	insert("job", g.Map{"id": 1001, "tenant_id": 1, "company_id": 2001, "title": "高级 Go 工程师", "status": "pending_review"})
	insert("job", g.Map{"id": 1002, "tenant_id": 1, "company_id": 2001, "title": "已下线职位", "status": "pending_review"})
	insert("job", g.Map{"id": 4001, "tenant_id": 2, "company_id": 2001, "title": "B 租户职位", "status": "pending_review"})
	insert("company", g.Map{"id": 2001, "tenant_id": 1, "name": "星辰科技", "status": "pending_review"})

	insert("moderation_task", g.Map{
		"id": 1, "tenant_id": 1, "target_type": "job_post", "target_id": "1001",
		"target_title": "高级 Go 工程师", "priority": "high", "status": "pending",
		"submitter_type": "company", "submitter_id": 2001, "submitter_name": "星辰科技",
		"snapshot_json": `{"title":"高级 Go 工程师","salary_min_cent":2000000}`,
		"created_at":    "2026-11-20 10:00:00", "updated_at": "2026-11-20 10:00:00",
	})
	insert("moderation_task", g.Map{
		"id": 2, "tenant_id": 1, "target_type": "company", "target_id": "2001",
		"target_title": "星辰科技", "priority": "normal", "status": "pending",
		"submitter_type": "company", "submitter_id": 2001, "submitter_name": "星辰科技",
		"created_at": "2026-11-19 10:00:00", "updated_at": "2026-11-19 10:00:00",
	})
	insert("moderation_task", g.Map{
		"id": 3, "tenant_id": 1, "target_type": "job_post", "target_id": "1002",
		"target_title": "已下线职位", "priority": "low", "status": "pending",
		"submitter_type": "company", "submitter_id": 2001, "submitter_name": "星辰科技",
		"created_at": "2026-11-21 10:00:00", "updated_at": "2026-11-21 10:00:00",
	})
	insert("moderation_task", g.Map{
		"id": 4, "tenant_id": 1, "target_type": "job_post", "target_id": "1900",
		"target_title": "历史通过职位", "priority": "normal", "status": "approved",
		"submitter_type": "company", "submitter_id": 2001, "submitter_name": "星辰科技",
		"reviewer_id": 1, "reviewed_at": "2026-11-18 10:00:00",
		"created_at": "2026-11-17 10:00:00", "updated_at": "2026-11-18 10:00:00",
	})
	insert("moderation_task", g.Map{
		"id": 5, "tenant_id": 2, "target_type": "job_post", "target_id": "4001",
		"target_title": "B 租户职位", "priority": "high", "status": "pending",
		"submitter_type": "company", "submitter_id": 4001, "submitter_name": "B 公司",
		"created_at": "2026-11-20 10:00:00", "updated_at": "2026-11-20 10:00:00",
	})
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
		Errors []apimod.FieldError `json:"errors"`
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

func TestQueueOrderAndFilter(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("GET", "/admin/v1/moderation/queue", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusOK || body.Code != 0 {
		t.Fatalf("queue: status=%d body=%+v", res.StatusCode, body)
	}
	page := decodeData[recordPage](t, body)
	if page.Total != 3 || len(page.List) != 3 {
		t.Fatalf("expected 3 pending, got total=%d len=%d", page.Total, len(page.List))
	}
	if page.List[0].TargetID != "1001" || page.List[0].Priority != "high" {
		t.Fatalf("high priority should come first, got %+v", page.List[0])
	}
	if page.List[1].TargetID != "2001" || page.List[2].TargetID != "1002" {
		t.Fatalf("unexpected order: %s, %s", page.List[1].TargetID, page.List[2].TargetID)
	}
	if page.List[0].Submitter == nil || page.List[0].Submitter.Name != "星辰科技" {
		t.Fatalf("submitter missing: %+v", page.List[0].Submitter)
	}
	if page.List[0].Snapshot["title"] != "高级 Go 工程师" {
		t.Fatalf("snapshot missing: %+v", page.List[0].Snapshot)
	}

	_, body = env.do("GET", "/admin/v1/moderation/queue?target_type=company,job_post", "tenant-a", admin, nil)
	if page = decodeData[recordPage](t, body); page.Total != 3 {
		t.Fatalf("comma target_type should keep all, got %d", page.Total)
	}

	_, body = env.do("GET", "/admin/v1/moderation/queue?target_type=company", "tenant-a", admin, nil)
	if page = decodeData[recordPage](t, body); page.Total != 1 || page.List[0].TargetID != "2001" {
		t.Fatalf("company filter failed: %+v", page)
	}

	res, body = env.do("GET", "/admin/v1/moderation/queue?target_type=bogus", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["target_type"] {
		t.Fatalf("bogus target_type should be 422, got %d %+v", res.StatusCode, body)
	}
}

func TestRecordsRevealReviewed(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("GET", "/admin/v1/moderation/records?status=approved", "tenant-a", admin, nil)
	page := decodeData[recordPage](t, body)
	if page.Total != 1 || page.List[0].ID != 4 {
		t.Fatalf("approved record missing: %+v", page)
	}
	if page.List[0].Reviewer == nil || page.List[0].Reviewer.Nickname != "管理员" {
		t.Fatalf("reviewer missing: %+v", page.List[0].Reviewer)
	}
	if page.List[0].Reviewer.MobileMasked == nil || *page.List[0].Reviewer.MobileMasked != "138****0001" {
		t.Fatalf("mobile mask wrong: %+v", page.List[0].Reviewer)
	}
	if page.List[0].ReviewedAt == nil || !strings.HasPrefix(*page.List[0].ReviewedAt, "2026-11-18T18:00:00") {
		t.Fatalf("reviewed_at not formatted: %+v", page.List[0].ReviewedAt)
	}

	_, body = env.do("GET", "/admin/v1/moderation/records?target_type=job_post&target_id=1001", "tenant-a", admin, nil)
	if page = decodeData[recordPage](t, body); page.Total != 1 || page.List[0].ID != 1 {
		t.Fatalf("target lookup failed: %+v", page)
	}

	_, body = env.do("GET", "/admin/v1/moderation/records?created_from=2026-11-20&created_to=2026-11-20", "tenant-a", admin, nil)
	if page = decodeData[recordPage](t, body); page.Total != 1 {
		t.Fatalf("date filter failed: %+v", page)
	}
}

func TestApproveSyncsJobStatus(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/moderation/job_post/1001/approve", "tenant-a", admin, map[string]any{"note": "内容合规"})
	if res.StatusCode != http.StatusOK || body.Code != 0 {
		t.Fatalf("approve: status=%d body=%+v", res.StatusCode, body)
	}
	record := decodeData[apimod.Record](t, body)
	if record.Status != "approved" || record.Note == nil || *record.Note != "内容合规" {
		t.Fatalf("unexpected record: %+v", record)
	}

	var job struct {
		Status string `json:"status"`
	}
	if err := env.db.Model("job").Ctx(context.Background()).Unscoped().Where("id", 1001).Scan(&job); err != nil {
		t.Fatalf("read job: %v", err)
	}
	if job.Status != "published" {
		t.Fatalf("job status should be published, got %s", job.Status)
	}

	res, body = env.do("POST", "/admin/v1/moderation/job_post/1001/approve", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusConflict || body.Code != consts.CodeConflict {
		t.Fatalf("second approve should be 409, got %d %+v", res.StatusCode, body)
	}

	_, body = env.do("POST", "/admin/v1/moderation/company/2001/approve", "tenant-a", admin, nil)
	if body.Code != 0 {
		t.Fatalf("company approve failed: %+v", body)
	}
	var company struct {
		Status string `json:"status"`
	}
	if err := env.db.Model("company").Ctx(context.Background()).Unscoped().Where("id", 2001).Scan(&company); err != nil {
		t.Fatalf("read company: %v", err)
	}
	if company.Status != "active" {
		t.Fatalf("company status should be active, got %s", company.Status)
	}
}

func TestApproveCrossTenantAndMissing(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/moderation/job_post/4001/approve", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant approve should be 404, got %d %+v", res.StatusCode, body)
	}

	res, _ = env.do("POST", "/admin/v1/moderation/job_post/9999/approve", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing task should be 404, got %d", res.StatusCode)
	}

	res, _ = env.do("POST", "/admin/v1/moderation/bogus/1/approve", "tenant-a", admin, nil)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("bogus target_type should be 400, got %d", res.StatusCode)
	}
}

func TestRejectValidationAndPenalty(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/moderation/job_post/1002/reject", "tenant-a", admin, map[string]any{"reason": "x"})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["reason"] {
		t.Fatalf("short reason should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/moderation/job_post/1002/reject", "tenant-a", admin, map[string]any{
		"reason": "薪资与职位描述不符", "penalty": "bogus",
	})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["penalty"] {
		t.Fatalf("bogus penalty should be 422, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/moderation/job_post/1002/reject", "tenant-a", admin, map[string]any{
		"reason": "薪资与职位描述不符", "penalty": "offline_job", "note": "已电话告知",
	})
	if res.StatusCode != http.StatusOK || body.Code != 0 {
		t.Fatalf("reject failed: %d %+v", res.StatusCode, body)
	}
	record := decodeData[apimod.Record](t, body)
	if record.Status != "rejected" || record.Reason == nil || *record.Reason != "薪资与职位描述不符" {
		t.Fatalf("unexpected record: %+v", record)
	}

	var job struct {
		Status string `json:"status"`
	}
	if err := env.db.Model("job").Ctx(context.Background()).Unscoped().Where("id", 1002).Scan(&job); err != nil {
		t.Fatalf("read job: %v", err)
	}
	if job.Status != "offline" {
		t.Fatalf("penalty should offline the job, got %s", job.Status)
	}
}

func TestSensitiveWordCRUD(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "刷单返利", "category": "fraud", "level": "block",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create word: %d %+v", res.StatusCode, body)
	}
	word := decodeData[apimod.SensitiveWord](t, body)
	if word.ID == 0 || !word.Enabled || word.HitCount != 0 {
		t.Fatalf("unexpected word: %+v", word)
	}
	if loc := res.Header.Get("Location"); loc != fmt.Sprintf("/admin/v1/sensitive-words/%d", word.ID) {
		t.Fatalf("location header wrong: %q", loc)
	}

	res, body = env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "刷单返利", "category": "fraud", "level": "block",
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate should be 409, got %d %+v", res.StatusCode, body)
	}

	res, body = env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "", "category": "bogus", "level": "nope",
	})
	fields := fieldSet(t, body)
	if res.StatusCode != http.StatusUnprocessableEntity || !fields["keyword"] || !fields["category"] || !fields["level"] {
		t.Fatalf("validation failed: %d %+v", res.StatusCode, fields)
	}

	res, body = env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "日结高薪", "category": "ad", "level": "review", "enabled": false,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create second word: %d %+v", res.StatusCode, body)
	}
	disabled := decodeData[apimod.SensitiveWord](t, body)
	if disabled.Enabled {
		t.Fatalf("enabled=false should be kept")
	}

	_, body = env.do("GET", "/admin/v1/sensitive-words?enabled=true", "tenant-a", admin, nil)
	page := decodeData[wordPage](t, body)
	if page.Total != 1 || page.List[0].Keyword != "刷单返利" {
		t.Fatalf("enabled filter failed: %+v", page)
	}

	_, body = env.do("PATCH", fmt.Sprintf("/admin/v1/sensitive-words/%d", disabled.ID), "tenant-a", admin, map[string]any{
		"level": "block", "enabled": true,
	})
	updated := decodeData[apimod.SensitiveWord](t, body)
	if updated.Level != "block" || !updated.Enabled || updated.Keyword != "日结高薪" {
		t.Fatalf("partial update failed: %+v", updated)
	}

	res, _ = env.do("PATCH", fmt.Sprintf("/admin/v1/sensitive-words/%d", disabled.ID), "tenant-a", admin, map[string]any{
		"keyword": "刷单返利",
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("rename to existing should be 409, got %d", res.StatusCode)
	}

	res, _ = env.do("DELETE", fmt.Sprintf("/admin/v1/sensitive-words/%d", disabled.ID), "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete should be 204, got %d", res.StatusCode)
	}
	res, _ = env.do("DELETE", fmt.Sprintf("/admin/v1/sensitive-words/%d", disabled.ID), "tenant-a", admin, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete should be 404, got %d", res.StatusCode)
	}
}

func TestSensitiveWordASCIIFold(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	res, body := env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "Spam", "category": "ad", "level": "block",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create ascii word: %d %+v", res.StatusCode, body)
	}
	if word := decodeData[apimod.SensitiveWord](t, body); word.Keyword != "spam" {
		t.Fatalf("keyword should be lowercased, got %q", word.Keyword)
	}

	// 大小写不同的同词必须视为重复，跨库（MySQL ai_ci / PG 精确比较）行为一致。
	res, body = env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "SPAM", "category": "ad", "level": "block",
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("case-insensitive duplicate should be 409, got %d %+v", res.StatusCode, body)
	}

	_, body = env.do("POST", "/admin/v1/sensitive-words/test", "tenant-a", admin, map[string]any{
		"text": "buy SPAM now",
	})
	result := decodeData[apimod.SensitiveTestResult](t, body)
	if result.Action != "block" || len(result.Matches) != 1 || result.Matches[0].Keyword != "spam" {
		t.Fatalf("unexpected ascii match result: %+v", result)
	}
	if got := result.Matches[0].Positions; len(got) != 1 || got[0] != 4 {
		t.Fatalf("ascii keyword position = %v, want [4]", got)
	}
}

func TestSensitiveWordImportAndIsolation(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	_, body := env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, map[string]any{
		"keyword": "刷单返利", "category": "fraud", "level": "block",
	})
	if body.Code != 0 {
		t.Fatalf("seed word: %+v", body)
	}

	res, body := env.do("POST", "/admin/v1/sensitive-words/import", "tenant-a", admin, map[string]any{
		"mode": "merge", "text": "刷单返利\n兼职日结高薪\n内部推荐费", "category": "fraud", "level": "block",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("import: %d %+v", res.StatusCode, body)
	}
	result := decodeData[apimod.SensitiveWordImportResult](t, body)
	if result.Created != 2 || result.Updated != 1 || result.Skipped != 0 {
		t.Fatalf("unexpected import result: %+v", result)
	}

	_, body = env.do("POST", "/admin/v1/sensitive-words/import", "tenant-a", admin, map[string]any{
		"mode": "skip", "text": "刷单返利\n兼职日结高薪\n兼职日结高薪",
	})
	result = decodeData[apimod.SensitiveWordImportResult](t, body)
	if result.Created != 0 || result.Updated != 0 || result.Skipped != 3 {
		t.Fatalf("skip mode failed: %+v", result)
	}

	_, body = env.do("POST", "/admin/v1/sensitive-words/import", "tenant-a", admin, map[string]any{
		"items": []map[string]any{
			{"keyword": strings.Repeat("长", 51)},
			{"keyword": ""},
			{"keyword": "新词", "category": "ad", "level": "review"},
		},
	})
	result = decodeData[apimod.SensitiveWordImportResult](t, body)
	if result.Created != 1 || len(result.Invalid) != 2 {
		t.Fatalf("items import failed: %+v", result)
	}

	res, body = env.do("POST", "/admin/v1/sensitive-words/import", "tenant-a", admin, map[string]any{})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["text"] {
		t.Fatalf("empty import should be 422, got %d", res.StatusCode)
	}

	// B 租户不应该看到 A 的敏感词
	bob := env.token(2, "2", consts.ScopeAdmin)
	_, body = env.do("GET", "/admin/v1/sensitive-words", "tenant-b", bob, nil)
	if page := decodeData[wordPage](t, body); page.Total != 0 {
		t.Fatalf("cross tenant words leaked: %+v", page)
	}
}

func TestSensitiveWordTestPreview(t *testing.T) {
	env := newEnv(t)
	admin := env.token(1, "1", consts.ScopeAdmin)

	for _, item := range []map[string]any{
		{"keyword": "刷单返利", "category": "fraud", "level": "block"},
		{"keyword": "日结高薪", "category": "ad", "level": "review"},
		{"keyword": "已停用词", "category": "other", "level": "block", "enabled": false},
	} {
		if _, body := env.do("POST", "/admin/v1/sensitive-words", "tenant-a", admin, item); body.Code != 0 {
			t.Fatalf("seed word: %+v", body)
		}
	}

	res, body := env.do("POST", "/admin/v1/sensitive-words/test", "tenant-a", admin, map[string]any{
		"text": "招聘兼职，日结高薪，刷单返利",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("test: %d %+v", res.StatusCode, body)
	}
	result := decodeData[apimod.SensitiveTestResult](t, body)
	if result.Action != "block" || len(result.Matches) != 2 {
		t.Fatalf("unexpected matches: %+v", result)
	}
	byWord := map[string]apimod.SensitiveMatch{}
	for _, match := range result.Matches {
		byWord[match.Keyword] = match
	}
	if got := byWord["日结高薪"].Positions; len(got) != 1 || got[0] != 5 {
		t.Fatalf("position of 日结高薪 wrong: %v", got)
	}
	if got := byWord["刷单返利"].Positions; len(got) != 1 || got[0] != 10 {
		t.Fatalf("position of 刷单返利 wrong: %v", got)
	}
	if _, ok := byWord["已停用词"]; ok {
		t.Fatalf("disabled word should not match")
	}

	// 预览不写库：hit_count 保持 0
	_, body = env.do("GET", "/admin/v1/sensitive-words", "tenant-a", admin, nil)
	page := decodeData[wordPage](t, body)
	for _, word := range page.List {
		if word.HitCount != 0 {
			t.Fatalf("hit_count should stay 0, got %d for %s", word.HitCount, word.Keyword)
		}
	}

	res, body = env.do("POST", "/admin/v1/sensitive-words/test", "tenant-a", admin, map[string]any{"text": ""})
	if res.StatusCode != http.StatusUnprocessableEntity || !fieldSet(t, body)["text"] {
		t.Fatalf("empty text should be 422, got %d", res.StatusCode)
	}
}

func TestAdminScopeOnly(t *testing.T) {
	env := newEnv(t)
	app := env.token(1, "1", consts.ScopeApp)
	res, _ := env.do("GET", "/admin/v1/moderation/queue", "tenant-a", app, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403 on admin route, got %d", res.StatusCode)
	}
	res, _ = env.do("GET", "/admin/v1/moderation/queue", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", res.StatusCode)
	}
}
