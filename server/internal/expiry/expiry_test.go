package expiry

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

func setupDB(t *testing.T) gdb.DB {
	t.Helper()
	node := gdb.ConfigNode{
		Type: "sqlite",
		Link: "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "expiry.db")) + ")",
	}
	db, err := gdb.New(node)
	if err != nil {
		t.Fatalf("new sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	if _, err = db.Exec(ctx, `CREATE TABLE company_package_order (
		id INTEGER PRIMARY KEY,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		company_id INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT '',
		start_at TEXT,
		end_at TEXT,
		updated_at TEXT
	)`); err != nil {
		t.Fatalf("ddl: %v", err)
	}
	return db
}

func seedSubscriptions(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	rows := []gdb.Map{
		{"id": 1, "company_id": 11, "status": "active", "start_at": "2026-11-01 00:00:00", "end_at": "2026-12-01 00:00:00"},
		{"id": 2, "company_id": 11, "status": "active", "start_at": "2026-12-01 00:00:00", "end_at": "2027-01-01 00:00:00"},
		{"id": 3, "company_id": 12, "status": "closed", "start_at": "2026-11-01 00:00:00", "end_at": "2026-12-01 00:00:00"},
		{"id": 4, "company_id": 12, "status": "pending_payment", "start_at": nil, "end_at": nil},
		{"id": 5, "company_id": 13, "status": "active", "start_at": "2026-01-01 00:00:00", "end_at": nil},
		{"id": 6, "company_id": 13, "status": "active", "start_at": "2026-06-01 00:00:00", "end_at": "2026-12-07 23:59:59"},
	}
	for _, row := range rows {
		if _, err := db.Model("company_package_order").Unscoped().Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("seed subscription: %v", err)
		}
	}
}

func statusOf(t *testing.T, db gdb.DB, id int64) string {
	t.Helper()
	value, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).
		Where("id", id).Value("status")
	if err != nil {
		t.Fatalf("read status %d: %v", id, err)
	}
	return value.String()
}

// 到期时间早于 now 的 active 订阅被置为 expired，其余状态不动。
func TestSubscriptionsExpiresDueActiveRows(t *testing.T) {
	db := setupDB(t)
	seedSubscriptions(t, db)
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

	result, err := Subscriptions(context.Background(), db, now, Options{Batch: 1})
	if err != nil {
		t.Fatalf("expire: %v", err)
	}
	if result.Expired != 2 || result.DryRun {
		t.Fatalf("result = %+v, want expired=2", result)
	}
	for _, id := range []int64{1, 6} {
		if got := statusOf(t, db, id); got != "expired" {
			t.Fatalf("subscription %d status = %q, want expired", id, got)
		}
	}
	for id, want := range map[int64]string{2: "active", 3: "closed", 4: "pending_payment", 5: "active"} {
		if got := statusOf(t, db, id); got != want {
			t.Fatalf("subscription %d status = %q, want %q", id, got, want)
		}
	}
	updated, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).
		Where("id", 1).Value("updated_at")
	if err != nil {
		t.Fatalf("read updated_at: %v", err)
	}
	if updated.String() != "2026-12-08 00:00:00" {
		t.Fatalf("updated_at = %q, want 2026-12-08 00:00:00", updated.String())
	}
}

// DryRun 只统计不写库。
func TestSubscriptionsDryRunCountsWithoutUpdating(t *testing.T) {
	db := setupDB(t)
	seedSubscriptions(t, db)
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

	result, err := Subscriptions(context.Background(), db, now, Options{DryRun: true})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if result.Expired != 2 || !result.DryRun {
		t.Fatalf("result = %+v, want expired=2 dry_run=true", result)
	}
	if got := statusOf(t, db, 1); got != "active" {
		t.Fatalf("subscription 1 status after dry run = %q, want active", got)
	}
}

// 重复执行是幂等的，第二次不再更新任何行。
func TestSubscriptionsIsIdempotent(t *testing.T) {
	db := setupDB(t)
	seedSubscriptions(t, db)
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

	if _, err := Subscriptions(context.Background(), db, now, Options{}); err != nil {
		t.Fatalf("first run: %v", err)
	}
	result, err := Subscriptions(context.Background(), db, now, Options{})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if result.Expired != 0 {
		t.Fatalf("second run expired = %d, want 0", result.Expired)
	}
}

// 旧表缺少 end_at/status 时不做处理，也不报错。
func TestSubscriptionsSkipsLegacyTable(t *testing.T) {
	node := gdb.ConfigNode{
		Type: "sqlite",
		Link: "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "legacy.db")) + ")",
	}
	db, err := gdb.New(node)
	if err != nil {
		t.Fatalf("new sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	if _, err = db.Exec(ctx, "CREATE TABLE company_package_order (id INTEGER PRIMARY KEY, company_id INTEGER NOT NULL DEFAULT 0)"); err != nil {
		t.Fatalf("ddl: %v", err)
	}

	result, err := Subscriptions(ctx, db, time.Now(), Options{})
	if err != nil {
		t.Fatalf("legacy: %v", err)
	}
	if result.Expired != 0 {
		t.Fatalf("legacy result = %+v, want zero", result)
	}
}
