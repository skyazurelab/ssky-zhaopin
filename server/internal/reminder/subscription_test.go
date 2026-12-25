package reminder_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/reminder"
	tenantrepo "recruit/server/internal/repository/tenant"
	"recruit/server/internal/testkit/dbtest"
)

func newDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	// MySQL / PostgreSQL 由 dbtest 按 docs/db/ddl 建好真实表结构，只有 sqlite 需要补建。
	if !dbtest.NeedsSchema() {
		return db
	}
	ddls := []string{
		`CREATE TABLE tenant (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL DEFAULT '', name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active', deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, name TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, company_id INTEGER NOT NULL DEFAULT 0,
			is_owner INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'active'
		)`,
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, company_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'active',
			start_at DATETIME NULL, end_at DATETIME NULL
		)`,
		`CREATE TABLE notification_template (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, code TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '', channel TEXT NOT NULL DEFAULT 'inapp',
			scene TEXT NOT NULL DEFAULT 'order', title TEXT NOT NULL DEFAULT '',
			body TEXT NULL, variables TEXT NULL, is_enabled INTEGER NOT NULL DEFAULT 1,
			updated_by INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, title TEXT NOT NULL DEFAULT '',
			content TEXT NULL, target_type INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'draft', published_at DATETIME NULL,
			is_pinned INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE user_notice (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, receiver_type TEXT NOT NULL DEFAULT '',
			receiver_id INTEGER NOT NULL DEFAULT 0, biz_type TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '', content TEXT NULL, is_read INTEGER NOT NULL DEFAULT 0,
			read_at DATETIME NULL, link_type TEXT NOT NULL DEFAULT '',
			link_value TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(context.Background(), ddl); err != nil {
			t.Fatalf("ddl: %v", err)
		}
	}
	return db
}

type fixture struct {
	t  *testing.T
	db gdb.DB
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := newDB(t)
	ctx := context.Background()
	insert := func(table string, data g.Map) int64 {
		t.Helper()
		id, err := db.Model(table).Ctx(ctx).Data(data).InsertAndGetId()
		if err != nil {
			t.Fatalf("insert %s: %v", table, err)
		}
		return id
	}
	insert("tenant", g.Map{"id": 1, "code": "tenant-a", "name": "甲租户", "status": "active"})
	insert("tenant", g.Map{"id": 2, "code": "tenant-b", "name": "乙租户", "status": "frozen"})
	insert("package", g.Map{"id": 3, "name": "标准版 30 天", "code": "standard_30"})
	insert("company", g.Map{"id": 12, "tenant_id": 1, "name": "星辰科技"})
	insert("company_user", g.Map{
		"id": 900, "tenant_id": 1, "company_id": 12, "username": "owner", "mobile": "139000000900",
		"password_hash": "x", "is_owner": 1, "status": "active",
	})
	insert("company_user", g.Map{
		"id": 901, "tenant_id": 1, "company_id": 12, "username": "hr", "mobile": "139000000901",
		"password_hash": "x", "is_owner": 0, "status": "active",
	})
	dbtest.SyncIdentity(t, db)
	return &fixture{t: t, db: db}
}

func (f *fixture) subscription(tenantID, id, companyID int64, endAt string) {
	f.t.Helper()
	if _, err := f.db.Model("company_package_order").Ctx(context.Background()).Data(g.Map{
		"id": id, "tenant_id": tenantID, "company_id": companyID,
		"package_id": 3, "status": "active", "start_at": "2026-11-10 00:00:00", "end_at": endAt,
	}).Insert(); err != nil {
		f.t.Fatalf("insert subscription: %v", err)
	}
}

func (f *fixture) template(tenantID int64, channel, title, body string) {
	f.t.Helper()
	if _, err := f.db.Model("notification_template").Ctx(context.Background()).Data(g.Map{
		"tenant_id": tenantID, "code": reminder.TemplateCode, "name": "订阅到期提醒",
		"channel": channel, "scene": "order", "title": title, "body": body,
		"variables": `["company","package","days","end_date"]`, "is_enabled": 1,
	}).Insert(); err != nil {
		f.t.Fatalf("insert template: %v", err)
	}
}

func (f *fixture) count(table string) int {
	f.t.Helper()
	n, err := f.db.Model(table).Ctx(context.Background()).Count()
	if err != nil {
		f.t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func setup(t *testing.T) (*fixture, func()) {
	t.Helper()
	f := newFixture(t)
	tenantrepo.SetDBProvider(func() gdb.DB { return f.db })
	return f, func() { tenantrepo.SetDBProvider(nil) }
}

func TestRunWritesReminderOnce(t *testing.T) {
	f, cleanup := setup(t)
	defer cleanup()

	now := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	f.subscription(1, 500, 12, "2026-12-10 23:59:59")

	result, err := reminder.Run(context.Background(), now, reminder.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Tenants != 1 || result.Scanned != 1 || result.Notified != 1 || result.Skipped != 0 {
		t.Fatalf("unexpected result %+v", result)
	}
	if result.Channels["inapp"] != 1 {
		t.Fatalf("channels = %+v, want inapp=1", result.Channels)
	}
	if f.count("notice") != 1 || f.count("user_notice") != 1 {
		t.Fatalf("notice=%d user_notice=%d, want 1/1", f.count("notice"), f.count("user_notice"))
	}

	row, err := f.db.Model("user_notice").Ctx(context.Background()).One()
	if err != nil {
		t.Fatalf("read user_notice: %v", err)
	}
	if row["receiver_type"].String() != "company_user" || row["receiver_id"].Int64() != 900 {
		t.Fatalf("receiver = %s/%d", row["receiver_type"].String(), row["receiver_id"].Int64())
	}
	if row["biz_type"].String() != "order" || row["link_type"].String() != "subscription" {
		t.Fatalf("biz_type/link_type = %s/%s", row["biz_type"].String(), row["link_type"].String())
	}
	if row["link_value"].String() != "500:3" {
		t.Fatalf("link_value = %q, want 500:3", row["link_value"].String())
	}
	if title := row["title"].String(); title != "企业套餐3天后到期" {
		t.Fatalf("title = %q", title)
	}
	if content := row["content"].String(); content == "" || !strings.Contains(content, "星辰科技") || !strings.Contains(content, "标准版 30 天") {
		t.Fatalf("content = %q", content)
	}

	again, err := reminder.Run(context.Background(), now, reminder.Options{})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if again.Notified != 0 || again.Skipped != 1 {
		t.Fatalf("second run result %+v", again)
	}
	if f.count("notice") != 1 || f.count("user_notice") != 1 {
		t.Fatalf("duplicated rows after rerun")
	}
}

func TestRunUsesConfiguredTemplate(t *testing.T) {
	f, cleanup := setup(t)
	defer cleanup()

	now := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	f.subscription(1, 501, 12, "2026-12-08 10:00:00")
	f.template(1, "inapp", "【{{company}}】还有 {{days}} 天到期", "套餐 {{package}} 将于 {{end_date}} 到期。")

	if _, err := reminder.Run(context.Background(), now, reminder.Options{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	row, err := f.db.Model("user_notice").Ctx(context.Background()).One()
	if err != nil {
		t.Fatalf("read user_notice: %v", err)
	}
	if row["title"].String() != "【星辰科技】还有 1 天到期" {
		t.Fatalf("title = %q", row["title"].String())
	}
	if row["content"].String() != "套餐 标准版 30 天 将于 2026-12-08 10:00:00 到期。" {
		t.Fatalf("content = %q", row["content"].String())
	}
}

func TestRunCountsExternalChannels(t *testing.T) {
	f, cleanup := setup(t)
	defer cleanup()

	f.subscription(1, 502, 12, "2026-12-10 09:00:00")
	f.template(1, "inapp", "到期提醒", "还有 {{days}} 天")
	f.template(1, "sms", "到期提醒", "还有 {{days}} 天")

	result, err := reminder.Run(context.Background(), time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC), reminder.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Channels["inapp"] != 1 || result.Channels["sms"] != 1 {
		t.Fatalf("channels = %+v", result.Channels)
	}
}

func TestRunSkipsWithoutOwnerAndDryRun(t *testing.T) {
	f, cleanup := setup(t)
	defer cleanup()

	now := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	f.subscription(1, 503, 999, "2026-12-10 09:00:00")
	f.subscription(1, 504, 12, "2026-12-10 09:00:00")

	dry, err := reminder.Run(context.Background(), now, reminder.Options{DryRun: true})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if dry.Scanned != 2 || dry.Notified != 1 || dry.Skipped != 1 {
		t.Fatalf("dry run result %+v", dry)
	}
	if f.count("notice") != 0 || f.count("user_notice") != 0 {
		t.Fatalf("dry run wrote rows")
	}

	live, err := reminder.Run(context.Background(), now, reminder.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if live.Notified != 1 || live.Skipped != 1 {
		t.Fatalf("live result %+v", live)
	}
	if f.count("user_notice") != 1 {
		t.Fatalf("user_notice=%d, want 1", f.count("user_notice"))
	}
}

func TestRunIgnoresInactiveTenant(t *testing.T) {
	f, cleanup := setup(t)
	defer cleanup()

	f.subscription(2, 510, 22, "2026-12-10 09:00:00")
	result, err := reminder.Run(context.Background(), time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC), reminder.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Tenants != 1 || result.Scanned != 0 || result.Notified != 0 {
		t.Fatalf("inactive tenant should be ignored, got %+v", result)
	}
}
