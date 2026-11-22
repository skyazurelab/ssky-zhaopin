package activity_test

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

	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "activity-test-secret"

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

type livePage struct {
	List     []liveSummary `json:"list"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type liveSummary struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Status       string  `json:"status"`
	StartAt      *string `json:"start_at"`
	ReserveCount int     `json:"reserve_count"`
	HostName     *string `json:"host_name"`
}

type liveDetail struct {
	liveSummary
	Description *string   `json:"description"`
	PlaybackURL *string   `json:"playback_url"`
	Reserved    bool      `json:"reserved"`
	Jobs        []liveJob `json:"jobs"`
}

type liveJob struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	CompanyName *string `json:"company_name"`
	CityName    *string `json:"city_name"`
	SalaryText  *string `json:"salary_text"`
}

type packetPage struct {
	List     []packet `json:"list"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

type packet struct {
	ID                  int64  `json:"id"`
	Title               string `json:"title"`
	AmountTotalCent     int64  `json:"amount_total_cent"`
	AmountRemainingCent int64  `json:"amount_remaining_cent"`
	PerUserMinCent      int64  `json:"per_user_min_cent"`
	PerUserMaxCent      int64  `json:"per_user_max_cent"`
	Status              string `json:"status"`
	ClaimCount          int    `json:"claim_count"`
	MyClaimedAmountCent *int64 `json:"my_claimed_amount_cent"`
}

type claimResult struct {
	ClaimID    int64  `json:"claim_id"`
	PacketID   int64  `json:"packet_id"`
	AmountCent int64  `json:"amount_cent"`
	ClaimedAt  string `json:"claimed_at"`
}

type distribution struct {
	Enabled               bool    `json:"enabled"`
	InviteCode            *string `json:"invite_code"`
	InviteURL             *string `json:"invite_url"`
	InvitedCount          int     `json:"invited_count"`
	RegisteredCount       int     `json:"registered_count"`
	CommissionTotalCent   int64   `json:"commission_total_cent"`
	CommissionPendingCent int64   `json:"commission_pending_cent"`
	CommissionSettledCent int64   `json:"commission_settled_cent"`
}

type commissionPage struct {
	List     []commission `json:"list"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

type commission struct {
	ID          int64      `json:"id"`
	Scene       string     `json:"scene"`
	InviteeName *string    `json:"invitee_name"`
	AmountCent  int64      `json:"amount_cent"`
	Status      string     `json:"status"`
	CreatedAt   string     `json:"created_at"`
	SettledAt   *string    `json:"settled_at"`
	Inviter     *userBrief `json:"inviter"`
	OrderNo     *string    `json:"order_no"`
}

type userBrief struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

type summaryFair struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

type activitiesSummary struct {
	LiveRooms  []liveSummary `json:"live_rooms"`
	JobFairs   []summaryFair `json:"job_fairs"`
	RedPackets []packet      `json:"red_packets"`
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

	path := filepath.Join(t.TempDir(), "activity.db")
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

	s := g.Server("activity-test-" + trace.New())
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
	ddls := []string{
		`CREATE TABLE live_room (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			content TEXT NULL,
			host_user_id INTEGER NOT NULL DEFAULT 0,
			host_name TEXT NOT NULL DEFAULT '',
			stream_name TEXT NOT NULL DEFAULT '',
			playback_url TEXT NOT NULL DEFAULT '',
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			started_at DATETIME NULL,
			ended_at DATETIME NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'enabled',
			live_status TEXT NOT NULL DEFAULT 'scheduled',
			view_count INTEGER NOT NULL DEFAULT 0,
			signup_enabled INTEGER NOT NULL DEFAULT 1,
			capacity INTEGER NOT NULL DEFAULT 0,
			reserve_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE live_room_job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			live_room_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			sort INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE UNIQUE INDEX uk_room_job ON live_room_job (tenant_id, live_room_id, job_id)`,
		`CREATE TABLE red_packet (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			cover_image TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			content TEXT NULL,
			packet_type INTEGER NOT NULL DEFAULT 1,
			amount_total_cent INTEGER NOT NULL DEFAULT 0,
			total_quantity INTEGER NOT NULL DEFAULT 1,
			claimed_amount_cent INTEGER NOT NULL DEFAULT 0,
			claim_count INTEGER NOT NULL DEFAULT 0,
			claim_limit_per_user INTEGER NOT NULL DEFAULT 1,
			per_user_min_cent INTEGER NOT NULL DEFAULT 0,
			per_user_max_cent INTEGER NOT NULL DEFAULT 0,
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'disabled',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE red_packet_claim (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			red_packet_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			claim_amount_cent INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			claimed_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_claim ON red_packet_claim (tenant_id, red_packet_id, user_id)`,
		`CREATE TABLE distribution_relation (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			promoter_user_id INTEGER NOT NULL DEFAULT 0,
			invitee_user_id INTEGER NOT NULL DEFAULT 0,
			level INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'enabled',
			bound_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE distribution_record (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			promoter_user_id INTEGER NOT NULL DEFAULT 0,
			invitee_user_id INTEGER NOT NULL DEFAULT 0,
			level INTEGER NOT NULL DEFAULT 1,
			biz_type TEXT NOT NULL DEFAULT '',
			biz_id INTEGER NOT NULL DEFAULT 0,
			order_amount_cent INTEGER NOT NULL DEFAULT 0,
			commission_rate REAL NOT NULL DEFAULT 0,
			commission_amount_cent INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			settled_at DATETIME NULL,
			remark TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE event_signup (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			target_type TEXT NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL DEFAULT 0,
			resume_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			phone TEXT NOT NULL DEFAULT '',
			identity INTEGER NOT NULL DEFAULT 10,
			company_name TEXT NOT NULL DEFAULT '',
			position_intent TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			audit_remark TEXT NOT NULL DEFAULT '',
			audited_at DATETIME NULL,
			audited_by INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'app',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE job_fair (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			cover_image TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			content TEXT NULL,
			city_code TEXT NOT NULL DEFAULT '',
			venue TEXT NOT NULL DEFAULT '',
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			organizer_name TEXT NOT NULL DEFAULT '',
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			signup_url TEXT NOT NULL DEFAULT '',
			sort INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			view_count INTEGER NOT NULL DEFAULT 0,
			signup_enabled INTEGER NOT NULL DEFAULT 1,
			capacity INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL DEFAULT 'offline',
			signup_deadline DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'published',
			company_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT '',
			district_code TEXT NOT NULL DEFAULT '',
			salary_min_cent INTEGER NOT NULL DEFAULT 0,
			salary_max_cent INTEGER NOT NULL DEFAULT 0,
			salary_months INTEGER NOT NULL DEFAULT 12,
			category_id INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			city_code TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE region (
			code TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			level INTEGER NOT NULL DEFAULT 0,
			province_code TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			nickname TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT ''
		)`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(context.Background(), ddl); err != nil {
			t.Fatalf("create table: %v\n%s", err, ddl)
		}
	}
}
func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, rows ...g.Map) {
		for _, row := range rows {
			if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(row).Insert(); err != nil {
				t.Fatalf("seed %s: %v", table, err)
			}
		}
	}

	insert("live_room",
		g.Map{"id": 11, "tenant_id": 1, "title": "大厂技术岗专场", "host_name": "招聘运营", "cover_url": "https://cdn.example.com/live/11.jpg", "content": "技术岗专场", "stream_name": "s-11", "start_at": "2026-12-05 11:00:00", "end_at": "2026-12-05 13:00:00", "live_status": "scheduled", "status": "enabled"},
		g.Map{"id": 12, "tenant_id": 1, "title": "正在进行", "host_name": "主播A", "stream_name": "s-12", "start_at": "2026-12-09 11:00:00", "end_at": "2026-12-09 13:00:00", "live_status": "live", "status": "enabled", "view_count": 120},
		g.Map{"id": 13, "tenant_id": 1, "title": "已结束回放", "host_name": "主播B", "stream_name": "s-13", "start_at": "2026-11-01 11:00:00", "end_at": "2026-11-01 13:00:00", "live_status": "ended", "status": "enabled", "playback_url": "https://cdn.example.com/live/13.m3u8"},
		g.Map{"id": 14, "tenant_id": 1, "title": "已取消", "stream_name": "s-14", "live_status": "cancelled", "status": "enabled"},
		g.Map{"id": 15, "tenant_id": 2, "title": "B 租户直播", "stream_name": "s-15", "live_status": "scheduled", "status": "enabled", "start_at": "2026-12-06 11:00:00", "end_at": "2026-12-06 13:00:00"},
	)
	insert("live_room_job",
		g.Map{"tenant_id": 1, "live_room_id": 11, "job_id": 9001, "sort": 0},
		g.Map{"tenant_id": 1, "live_room_id": 11, "job_id": 9002, "sort": 1},
	)
	insert("red_packet",
		g.Map{"id": 21, "tenant_id": 1, "title": "新人见面礼", "amount_total_cent": 100000, "claimed_amount_cent": 13500, "claim_count": 32, "per_user_min_cent": 100, "per_user_max_cent": 2000, "start_at": "2026-01-01 00:00:00", "end_at": "2027-01-01 00:00:00", "status": "active"},
		g.Map{"id": 22, "tenant_id": 1, "title": "双十二预热", "amount_total_cent": 50000, "per_user_min_cent": 100, "per_user_max_cent": 500, "start_at": "2026-12-01 00:00:00", "end_at": "2026-12-31 00:00:00", "status": "scheduled"},
		g.Map{"id": 23, "tenant_id": 1, "title": "已结束红包", "amount_total_cent": 20000, "per_user_min_cent": 100, "per_user_max_cent": 500, "status": "ended"},
		g.Map{"id": 24, "tenant_id": 1, "title": "停用红包", "amount_total_cent": 20000, "per_user_min_cent": 100, "per_user_max_cent": 500, "status": "disabled"},
		g.Map{"id": 25, "tenant_id": 2, "title": "B 租户红包", "amount_total_cent": 30000, "per_user_min_cent": 100, "per_user_max_cent": 500, "status": "active", "start_at": "2026-01-01 00:00:00", "end_at": "2027-01-01 00:00:00"},
	)
	insert("red_packet_claim",
		g.Map{"id": 31, "tenant_id": 1, "red_packet_id": 21, "user_id": 1001, "claim_amount_cent": 500, "status": "claimed", "claimed_at": "2026-11-20 10:40:00"},
	)
	insert("distribution_relation",
		g.Map{"tenant_id": 1, "promoter_user_id": 1001, "invitee_user_id": 2001, "status": "enabled", "bound_at": "2026-11-01 10:00:00"},
		g.Map{"tenant_id": 1, "promoter_user_id": 1001, "invitee_user_id": 2002, "status": "enabled", "bound_at": "2026-11-02 10:00:00"},
		g.Map{"tenant_id": 1, "promoter_user_id": 2001, "invitee_user_id": 2003, "status": "enabled", "bound_at": "2026-11-03 10:00:00"},
	)
	insert("distribution_record",
		g.Map{"id": 41, "tenant_id": 1, "promoter_user_id": 1001, "invitee_user_id": 2001, "biz_type": "invite_purchase", "biz_id": 8001, "commission_amount_cent": 990, "status": "settled", "settled_at": "2026-11-12 02:00:00", "created_at": "2026-11-10 02:00:00"},
		g.Map{"id": 42, "tenant_id": 1, "promoter_user_id": 1001, "invitee_user_id": 2002, "biz_type": "invite_register", "biz_id": 8002, "commission_amount_cent": 300, "status": "pending", "created_at": "2026-11-15 02:00:00"},
		g.Map{"id": 43, "tenant_id": 1, "promoter_user_id": 2001, "invitee_user_id": 2003, "biz_type": "", "biz_id": 8003, "commission_amount_cent": 120, "status": "pending", "created_at": "2026-11-16 02:00:00"},
		g.Map{"id": 44, "tenant_id": 1, "promoter_user_id": 1001, "invitee_user_id": 2002, "biz_type": "activity", "biz_id": 8004, "commission_amount_cent": 500, "status": "cancelled", "created_at": "2026-10-01 02:00:00"},
	)
	insert("job_fair",
		g.Map{"id": 51, "tenant_id": 1, "title": "2026 金秋线上招聘会", "type": "online", "status": "published", "start_at": "2027-01-10 01:00:00", "end_at": "2027-01-10 10:00:00", "city_code": "310100"},
		g.Map{"id": 52, "tenant_id": 1, "title": "已过期招聘会", "type": "offline", "status": "published", "start_at": "2020-01-10 01:00:00", "end_at": "2020-01-10 10:00:00"},
		g.Map{"id": 53, "tenant_id": 1, "title": "草稿招聘会", "type": "offline", "status": "draft", "start_at": "2027-02-10 01:00:00", "end_at": "2027-02-10 10:00:00"},
		g.Map{"id": 54, "tenant_id": 2, "title": "B 租户招聘会", "type": "offline", "status": "published", "start_at": "2027-01-11 01:00:00", "end_at": "2027-01-11 10:00:00"},
	)
	insert("job",
		g.Map{"id": 9001, "tenant_id": 1, "title": "高级 Go 后端工程师", "company_id": 501, "city_code": "310100", "salary_min_cent": 2000000, "salary_max_cent": 3500000, "status": "published", "created_at": "2026-11-01 02:00:00"},
		g.Map{"id": 9002, "tenant_id": 1, "title": "前端工程师", "company_id": 501, "city_code": "310100", "salary_min_cent": 1500000, "salary_max_cent": 2500000, "status": "published", "created_at": "2026-11-02 02:00:00"},
	)
	insert("company",
		g.Map{"id": 501, "tenant_id": 1, "name": "杭州某某科技有限公司", "city_code": "310100"},
	)
	insert("region",
		g.Map{"code": "310100", "name": "上海", "level": 2, "province_code": "310000"},
	)
	insert("user",
		g.Map{"id": 1001, "tenant_id": 1, "nickname": "刘一", "mobile": "13800000001"},
		g.Map{"id": 2001, "tenant_id": 1, "nickname": "王小二", "mobile": "13800000002"},
		g.Map{"id": 2002, "tenant_id": 1, "nickname": "张三", "mobile": "13800000003"},
		g.Map{"id": 2003, "tenant_id": 1, "nickname": "李四", "mobile": "13800000004"},
	)
}

func (e *testEnv) token(tenantID int64, subject, scope string, ver int) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), ver, time.Now().Add(time.Hour))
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
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			e.t.Fatalf("decode envelope: %v body=%s", err, raw)
		}
	}
	return res, env
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if len(env.Data) == 0 {
		t.Fatalf("empty data, code=%d msg=%s", env.Code, env.Msg)
	}
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data: %v raw=%s", err, env.Data)
	}
	return value
}
func TestLiveRoomListAndDetail(t *testing.T) {
	e := newEnv(t)

	res, env := e.do(http.MethodGet, "/api/v1/live-rooms?page=1&page_size=10", "tenant-a", "", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d body=%s", res.StatusCode, env.Msg)
	}
	page := decodeData[livePage](t, env)
	if page.Total != 3 {
		t.Fatalf("total = %d, want 3", page.Total)
	}
	if len(page.List) != 3 || page.List[0].ID != 12 {
		t.Fatalf("live room should be first, got %+v", page.List)
	}
	for _, item := range page.List {
		if item.ID == 14 {
			t.Fatal("cancelled room should not be listed")
		}
	}

	_, env = e.do(http.MethodGet, "/api/v1/live-rooms?status=scheduled", "tenant-a", "", nil)
	page = decodeData[livePage](t, env)
	if page.Total != 1 || page.List[0].ID != 11 {
		t.Fatalf("scheduled filter = %+v", page.List)
	}

	res, _ = e.do(http.MethodGet, "/api/v1/live-rooms?status=bogus", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status code = %d, want 422", res.StatusCode)
	}

	_, env = e.do(http.MethodGet, "/api/v1/live-rooms", "tenant-b", "", nil)
	page = decodeData[livePage](t, env)
	if page.Total != 1 || page.List[0].ID != 15 {
		t.Fatalf("tenant isolation broken: %+v", page.List)
	}

	_, env = e.do(http.MethodGet, "/api/v1/live-rooms/11", "tenant-a", "", nil)
	detail := decodeData[liveDetail](t, env)
	if detail.PlaybackURL != nil {
		t.Fatalf("playback should be null before ended, got %v", *detail.PlaybackURL)
	}
	if len(detail.Jobs) != 2 || detail.Jobs[0].ID != 9001 {
		t.Fatalf("jobs = %+v", detail.Jobs)
	}
	if detail.Jobs[0].CompanyName == nil || *detail.Jobs[0].CompanyName != "杭州某某科技有限公司" {
		t.Fatalf("company name = %v", detail.Jobs[0].CompanyName)
	}
	if detail.Jobs[0].CityName == nil || *detail.Jobs[0].CityName != "上海" {
		t.Fatalf("city name = %v", detail.Jobs[0].CityName)
	}
	if detail.Jobs[0].SalaryText == nil || *detail.Jobs[0].SalaryText != "20-35K" {
		t.Fatalf("salary text = %v", detail.Jobs[0].SalaryText)
	}

	_, env = e.do(http.MethodGet, "/api/v1/live-rooms/13", "tenant-a", "", nil)
	detail = decodeData[liveDetail](t, env)
	if detail.PlaybackURL == nil || !strings.HasSuffix(*detail.PlaybackURL, ".m3u8") {
		t.Fatalf("ended room playback = %v", detail.PlaybackURL)
	}

	res, _ = e.do(http.MethodGet, "/api/v1/live-rooms/14", "tenant-a", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cancelled room detail code = %d, want 404", res.StatusCode)
	}
	res, _ = e.do(http.MethodGet, "/api/v1/live-rooms/11", "tenant-b", "", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant detail code = %d, want 404", res.StatusCode)
	}
}

func TestReserveIsIdempotent(t *testing.T) {
	e := newEnv(t)
	appToken := e.token(1, "1001", consts.ScopeApp, 0)
	companyToken := e.token(1, "company:900", consts.ScopeCompany, 1)
	otherToken := e.token(2, "1001", consts.ScopeApp, 0)

	res, env := e.do(http.MethodPost, "/api/v1/live-rooms/11/reserve", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first reserve code = %d body=%s", res.StatusCode, env.Msg)
	}
	result := decodeData[struct {
		LiveRoomID int64   `json:"live_room_id"`
		Reserved   bool    `json:"reserved"`
		ReservedAt *string `json:"reserved_at"`
	}](t, env)
	if !result.Reserved || result.LiveRoomID != 11 || result.ReservedAt == nil {
		t.Fatalf("reserve result = %+v", result)
	}

	res, _ = e.do(http.MethodPost, "/api/v1/live-rooms/11/reserve", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("repeat reserve code = %d, want 200", res.StatusCode)
	}

	_, env = e.do(http.MethodGet, "/api/v1/live-rooms/11", "tenant-a", appToken, nil)
	detail := decodeData[liveDetail](t, env)
	if !detail.Reserved {
		t.Fatal("detail should report reserved")
	}
	if detail.ReserveCount != 1 {
		t.Fatalf("reserve_count = %d, want 1", detail.ReserveCount)
	}

	res, _ = e.do(http.MethodPost, "/api/v1/live-rooms/11/reserve", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company reserve code = %d, want 403", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/live-rooms/11/reserve", "tenant-b", otherToken, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant reserve code = %d, want 404", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/live-rooms/13/reserve", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ended reserve code = %d, want 422", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/live-rooms/11/reserve", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous reserve code = %d, want 401", res.StatusCode)
	}
}

func TestAdminLiveRoomCRUD(t *testing.T) {
	e := newEnv(t)
	adminToken := e.token(1, "1", consts.ScopeAdmin, 0)
	appToken := e.token(1, "1001", consts.ScopeApp, 0)

	_, env := e.do(http.MethodGet, "/admin/v1/live-rooms?page=1&page_size=10", "tenant-a", adminToken, nil)
	page := decodeData[livePage](t, env)
	if page.Total != 4 {
		t.Fatalf("admin total = %d, want 4", page.Total)
	}

	res, env := e.do(http.MethodPost, "/admin/v1/live-rooms", "tenant-a", adminToken, map[string]any{
		"title":        "新增直播",
		"host_name":    "招聘运营",
		"start_at":     "2026-12-20T19:00:00+08:00",
		"end_at":       "2026-12-20T21:00:00+08:00",
		"job_post_ids": []int64{9001},
		"description":  "直播简介",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create code = %d body=%s", res.StatusCode, env.Msg)
	}
	created := decodeData[liveDetail](t, env)
	if created.ID <= 0 || created.Status != "scheduled" || len(created.Jobs) != 1 {
		t.Fatalf("created = %+v", created)
	}
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "/admin/v1/live-rooms/") {
		t.Fatalf("location = %q", loc)
	}
	id := created.ID

	res, env = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/live-rooms/%d", id), "tenant-a", adminToken, map[string]any{"status": "live"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch live code = %d body=%s", res.StatusCode, env.Msg)
	}
	if got := decodeData[liveDetail](t, env); got.Status != "live" {
		t.Fatalf("status after live = %s", got.Status)
	}

	_, env = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/live-rooms/%d", id), "tenant-a", adminToken, map[string]any{
		"status":       "ended",
		"playback_url": "https://cdn.example.com/live/new.m3u8",
	})
	ended := decodeData[liveDetail](t, env)
	if ended.Status != "ended" || ended.PlaybackURL == nil {
		t.Fatalf("ended = %+v", ended)
	}

	res, _ = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/live-rooms/%d", id), "tenant-a", adminToken, map[string]any{"status": "scheduled"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("reopen ended room code = %d, want 409", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/live-rooms", "tenant-a", adminToken, map[string]any{"title": "x", "status": "bogus", "start_at": "2026-12-21T19:00:00+08:00", "end_at": "2026-12-21T20:00:00+08:00"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status code = %d, want 422", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/live-rooms", "tenant-a", adminToken, map[string]any{"title": "坏职位", "job_post_ids": []int64{9999}, "start_at": "2026-12-22T19:00:00+08:00", "end_at": "2026-12-22T20:00:00+08:00"})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("unknown job code = %d, want 422", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/live-rooms", "tenant-a", appToken, map[string]any{"title": "无权限"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app create code = %d, want 403", res.StatusCode)
	}

	res, env = e.do(http.MethodPatch, "/admin/v1/live-rooms/11", "tenant-a", adminToken, map[string]any{"job_post_ids": []int64{9002}})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch job ids code = %d body=%s", res.StatusCode, env.Msg)
	}
	_, env = e.do(http.MethodGet, "/api/v1/live-rooms/11", "tenant-a", "", nil)
	detail := decodeData[liveDetail](t, env)
	if len(detail.Jobs) != 1 || detail.Jobs[0].ID != 9002 {
		t.Fatalf("jobs after replace = %+v", detail.Jobs)
	}
}
func TestRedPacketListAndClaim(t *testing.T) {
	e := newEnv(t)
	appToken := e.token(1, "1001", consts.ScopeApp, 0)
	newToken := e.token(1, "1003", consts.ScopeApp, 0)
	companyToken := e.token(1, "company:900", consts.ScopeCompany, 1)
	otherToken := e.token(2, "1003", consts.ScopeApp, 0)

	_, env := e.do(http.MethodGet, "/api/v1/red-packets?page=1&page_size=10", "tenant-a", "", nil)
	page := decodeData[packetPage](t, env)
	if page.Total != 2 {
		t.Fatalf("visible packets = %d, want 2", page.Total)
	}
	for _, item := range page.List {
		if item.ID == 23 || item.ID == 24 {
			t.Fatalf("hidden packet leaked: %d", item.ID)
		}
	}

	_, env = e.do(http.MethodGet, "/api/v1/red-packets", "tenant-a", appToken, nil)
	page = decodeData[packetPage](t, env)
	if page.List[0].ID != 21 || page.List[0].MyClaimedAmountCent == nil || *page.List[0].MyClaimedAmountCent != 500 {
		t.Fatalf("claimed amount = %+v", page.List[0])
	}
	if page.List[0].AmountRemainingCent != 86500 {
		t.Fatalf("remaining = %d, want 86500", page.List[0].AmountRemainingCent)
	}
	if page.List[1].MyClaimedAmountCent != nil {
		t.Fatal("unclaimed packet should have null my_claimed_amount_cent")
	}

	res, env := e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("repeat claim code = %d body=%s", res.StatusCode, env.Msg)
	}
	if got := decodeData[claimResult](t, env); got.AmountCent != 500 || got.ClaimID != 31 {
		t.Fatalf("repeat claim result = %+v", got)
	}

	res, env = e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-a", newToken, nil)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first claim code = %d body=%s", res.StatusCode, env.Msg)
	}
	first := decodeData[claimResult](t, env)
	if first.AmountCent < 100 || first.AmountCent > 2000 {
		t.Fatalf("claim amount out of range: %d", first.AmountCent)
	}

	res, env = e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-a", newToken, nil)
	again := decodeData[claimResult](t, env)
	if res.StatusCode != http.StatusOK || again.ClaimID != first.ClaimID || again.AmountCent != first.AmountCent {
		t.Fatalf("second claim = %d %+v", res.StatusCode, again)
	}

	res, _ = e.do(http.MethodPost, "/api/v1/red-packets/22/claim", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("scheduled claim code = %d, want 422", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/red-packets/23/claim", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ended claim code = %d, want 422", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-b", otherToken, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross tenant claim code = %d, want 404", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company claim code = %d, want 403", res.StatusCode)
	}
	res, _ = e.do(http.MethodPost, "/api/v1/red-packets/21/claim", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous claim code = %d, want 401", res.StatusCode)
	}

	var packetRow struct {
		Claimed int64 `orm:"claimed_amount_cent"`
		Count   int   `orm:"claim_count"`
	}
	if err := e.db.Model("red_packet").Ctx(context.Background()).Where("id", 21).Scan(&packetRow); err != nil {
		t.Fatalf("reload packet: %v", err)
	}
	if packetRow.Claimed != 13500+first.AmountCent || packetRow.Count != 33 {
		t.Fatalf("packet counters = %+v", packetRow)
	}
}

func TestAdminRedPacketCRUD(t *testing.T) {
	e := newEnv(t)
	adminToken := e.token(1, "1", consts.ScopeAdmin, 0)
	appToken := e.token(1, "1001", consts.ScopeApp, 0)

	_, env := e.do(http.MethodGet, "/admin/v1/red-packets?page=1&page_size=10", "tenant-a", adminToken, nil)
	page := decodeData[packetPage](t, env)
	if page.Total != 4 {
		t.Fatalf("admin packets = %d, want 4", page.Total)
	}

	res, env := e.do(http.MethodPost, "/admin/v1/red-packets", "tenant-a", adminToken, map[string]any{
		"title":             "新人见面礼二期",
		"amount_total_cent": 100000,
		"per_user_min_cent": 100,
		"per_user_max_cent": 1000,
		"start_at":          "2026-12-01T00:00:00+08:00",
		"end_at":            "2026-12-31T23:59:59+08:00",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create packet code = %d body=%s", res.StatusCode, env.Msg)
	}
	created := decodeData[packet](t, env)
	if created.Status != "disabled" || created.AmountRemainingCent != 100000 {
		t.Fatalf("created packet = %+v", created)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/red-packets", "tenant-a", adminToken, map[string]any{
		"title":             "区间错误",
		"amount_total_cent": 100000,
		"per_user_min_cent": 2000,
		"per_user_max_cent": 100,
		"start_at":          "2026-12-01T00:00:00+08:00",
		"end_at":            "2026-12-31T23:59:59+08:00",
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reversed range code = %d, want 422", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/red-packets", "tenant-a", adminToken, map[string]any{
		"title":             "总额过小",
		"amount_total_cent": 50,
		"per_user_min_cent": 100,
		"per_user_max_cent": 1000,
		"start_at":          "2026-12-01T00:00:00+08:00",
		"end_at":            "2026-12-31T23:59:59+08:00",
	})
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("total too small code = %d, want 422", res.StatusCode)
	}

	res, env = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/red-packets/%d", created.ID), "tenant-a", adminToken, map[string]any{
		"title":  "新人见面礼二期（开启）",
		"status": "active",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch packet code = %d body=%s", res.StatusCode, env.Msg)
	}
	if got := decodeData[packet](t, env); got.Status != "active" {
		t.Fatalf("status after patch = %s", got.Status)
	}

	res, _ = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/red-packets/%d", created.ID), "tenant-a", adminToken, map[string]any{"amount_total_cent": 200000})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("amount change code = %d, want 409", res.StatusCode)
	}

	res, _ = e.do(http.MethodPatch, fmt.Sprintf("/admin/v1/red-packets/%d", created.ID), "tenant-a", adminToken, map[string]any{"amount_total_cent": 100000})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("same amount code = %d, want 200", res.StatusCode)
	}

	res, _ = e.do(http.MethodPost, "/admin/v1/red-packets", "tenant-a", appToken, map[string]any{"title": "无权限"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app create packet code = %d, want 403", res.StatusCode)
	}
}
func TestDistributionSummary(t *testing.T) {
	e := newEnv(t)
	token := e.token(1, "1001", consts.ScopeApp, 0)

	_, env := e.do(http.MethodGet, "/api/v1/distribution", "tenant-a", token, nil)
	summary := decodeData[distribution](t, env)
	if !summary.Enabled || summary.InviteCode == nil || len(*summary.InviteCode) != 6 {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.InvitedCount != 2 || summary.RegisteredCount != 2 {
		t.Fatalf("invite counts = %d/%d", summary.InvitedCount, summary.RegisteredCount)
	}
	if summary.CommissionTotalCent != 1290 || summary.CommissionPendingCent != 300 || summary.CommissionSettledCent != 990 {
		t.Fatalf("commission sums = %+v", summary)
	}
	if summary.InviteURL == nil || !strings.Contains(*summary.InviteURL, *summary.InviteCode) {
		t.Fatalf("invite url = %v", summary.InviteURL)
	}

	_, env = e.do(http.MethodGet, "/api/v1/distribution", "tenant-a", token, nil)
	again := decodeData[distribution](t, env)
	if *again.InviteCode != *summary.InviteCode {
		t.Fatal("invite code should be stable")
	}

	otherToken := e.token(1, "2001", consts.ScopeApp, 0)
	_, env = e.do(http.MethodGet, "/api/v1/distribution", "tenant-a", otherToken, nil)
	other := decodeData[distribution](t, env)
	if other.InvitedCount != 1 || other.CommissionTotalCent != 120 {
		t.Fatalf("other promoter summary = %+v", other)
	}

	res, _ := e.do(http.MethodGet, "/api/v1/distribution", "tenant-a", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous distribution code = %d, want 401", res.StatusCode)
	}

	tenantB := e.token(2, "1001", consts.ScopeApp, 0)
	_, env = e.do(http.MethodGet, "/api/v1/distribution", "tenant-b", tenantB, nil)
	isolated := decodeData[distribution](t, env)
	if isolated.InvitedCount != 0 || isolated.CommissionTotalCent != 0 {
		t.Fatalf("tenant isolation broken: %+v", isolated)
	}
}

func TestDistributionRecords(t *testing.T) {
	e := newEnv(t)
	token := e.token(1, "1001", consts.ScopeApp, 0)
	adminToken := e.token(1, "1", consts.ScopeAdmin, 0)

	_, env := e.do(http.MethodGet, "/api/v1/distribution/records?page=1&page_size=10", "tenant-a", token, nil)
	page := decodeData[commissionPage](t, env)
	if page.Total != 3 {
		t.Fatalf("own records = %d, want 3", page.Total)
	}
	for _, item := range page.List {
		if item.ID == 43 {
			t.Fatal("other promoter record leaked")
		}
	}
	if page.List[0].Scene != "invite_register" || page.List[0].InviteeName == nil {
		t.Fatalf("first record = %+v", page.List[0])
	}

	_, env = e.do(http.MethodGet, "/api/v1/distribution/records?status=pending", "tenant-a", token, nil)
	page = decodeData[commissionPage](t, env)
	if page.Total != 1 || page.List[0].ID != 42 {
		t.Fatalf("pending filter = %+v", page.List)
	}

	res, _ := e.do(http.MethodGet, "/api/v1/distribution/records?status=bogus", "tenant-a", token, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status code = %d, want 422", res.StatusCode)
	}

	_, env = e.do(http.MethodGet, "/admin/v1/distribution/records?page=1&page_size=10", "tenant-a", adminToken, nil)
	adminPage := decodeData[commissionPage](t, env)
	if adminPage.Total != 4 {
		t.Fatalf("admin records = %d, want 4", adminPage.Total)
	}
	if adminPage.List[0].Inviter == nil || adminPage.List[0].Inviter.Nickname == "" {
		t.Fatalf("inviter missing: %+v", adminPage.List[0])
	}

	_, env = e.do(http.MethodGet, "/admin/v1/distribution/records?scene=invite_purchase", "tenant-a", adminToken, nil)
	adminPage = decodeData[commissionPage](t, env)
	if adminPage.Total != 1 || adminPage.List[0].ID != 41 {
		t.Fatalf("scene filter = %+v", adminPage.List)
	}

	_, env = e.do(http.MethodGet, "/admin/v1/distribution/records?created_from=2026-11-14T00:00:00%2B08:00&created_to=2026-11-30T00:00:00%2B08:00", "tenant-a", adminToken, nil)
	adminPage = decodeData[commissionPage](t, env)
	if adminPage.Total != 2 {
		t.Fatalf("time filter = %d, want 2", adminPage.Total)
	}

	res, _ = e.do(http.MethodGet, "/admin/v1/distribution/records?created_from=not-a-time", "tenant-a", adminToken, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid time code = %d, want 422", res.StatusCode)
	}

	res, _ = e.do(http.MethodGet, "/admin/v1/distribution/records", "tenant-a", token, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app admin records code = %d, want 403", res.StatusCode)
	}
}

func TestActivitiesSummary(t *testing.T) {
	e := newEnv(t)

	_, env := e.do(http.MethodGet, "/api/v1/activities/summary", "tenant-a", "", nil)
	summary := decodeData[activitiesSummary](t, env)
	if len(summary.LiveRooms) != 2 {
		t.Fatalf("live rooms = %d, want 2", len(summary.LiveRooms))
	}
	if summary.LiveRooms[0].ID != 12 {
		t.Fatalf("live should come first: %+v", summary.LiveRooms)
	}
	if len(summary.RedPackets) != 2 {
		t.Fatalf("red packets = %d, want 2", len(summary.RedPackets))
	}
	if len(summary.JobFairs) != 1 || summary.JobFairs[0].ID != 51 {
		t.Fatalf("job fairs = %+v", summary.JobFairs)
	}
	if summary.JobFairs[0].Status != "published" {
		t.Fatalf("job fair status = %s", summary.JobFairs[0].Status)
	}

	_, env = e.do(http.MethodGet, "/api/v1/activities/summary", "tenant-b", "", nil)
	other := decodeData[activitiesSummary](t, env)
	if len(other.LiveRooms) != 1 || other.LiveRooms[0].ID != 15 {
		t.Fatalf("tenant-b summary = %+v", other.LiveRooms)
	}

	appToken := e.token(1, "1001", consts.ScopeApp, 0)
	_, env = e.do(http.MethodGet, "/api/v1/activities/summary", "tenant-a", appToken, nil)
	withClaim := decodeData[activitiesSummary](t, env)
	found := false
	for _, item := range withClaim.RedPackets {
		if item.ID == 21 && item.MyClaimedAmountCent != nil && *item.MyClaimedAmountCent == 500 {
			found = true
		}
	}
	if !found {
		t.Fatalf("summary should include claimed amount: %+v", withClaim.RedPackets)
	}
}
