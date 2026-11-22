package lifecycle_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/lifecycle"
	tenantstore "recruit/server/internal/repository/tenant"
)

func setupDB(t *testing.T) gdb.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lifecycle.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	if _, err = db.Exec(ctx, `CREATE TABLE tenant (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		status TEXT NOT NULL,
		expires_at DATETIME NULL,
		grace_until DATETIME NULL,
		deleted_at DATETIME NULL
	)`); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	if _, err = db.Exec(ctx, `CREATE TABLE tenant_subscription (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		status TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create subscription: %v", err)
	}
	if _, err = db.Exec(ctx, `CREATE TABLE tenant_operation_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		actor_type TEXT NOT NULL DEFAULT '',
		actor_id INTEGER NOT NULL DEFAULT 0,
		actor_name TEXT NOT NULL DEFAULT '',
		impersonation_id TEXT NOT NULL DEFAULT '',
		module TEXT NOT NULL DEFAULT '',
		action TEXT NOT NULL DEFAULT '',
		target_type TEXT NOT NULL DEFAULT '',
		target_id INTEGER NOT NULL DEFAULT 0,
		detail_json TEXT,
		ip TEXT NOT NULL DEFAULT '',
		result TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		t.Fatalf("create operation log: %v", err)
	}
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantstore.SetDBProvider(nil) })
	return db
}

func insertTenant(t *testing.T, db gdb.DB, code, status string, expiresAt, graceUntil, deletedAt any) int64 {
	t.Helper()
	id, err := db.Model("tenant").Ctx(context.Background()).Data(g.Map{
		"code":        code,
		"status":      status,
		"expires_at":  expiresAt,
		"grace_until": graceUntil,
		"deleted_at":  deletedAt,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert tenant %s: %v", code, err)
	}
	return id
}

func insertSubscription(t *testing.T, db gdb.DB, tenantID int64, status string) int64 {
	t.Helper()
	id, err := db.Model("tenant_subscription").Ctx(context.Background()).Data(g.Map{
		"tenant_id": tenantID,
		"status":    status,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert subscription: %v", err)
	}
	return id
}

func tenantStatus(t *testing.T, db gdb.DB, id int64) (string, string) {
	t.Helper()
	var row struct {
		Status     string  `orm:"status"`
		GraceUntil *string `orm:"grace_until"`
	}
	err := db.Model("tenant").Ctx(context.Background()).Unscoped().Fields("status", "grace_until").Where("id", id).Scan(&row)
	if err != nil {
		t.Fatalf("read tenant %d: %v", id, err)
	}
	grace := ""
	if row.GraceUntil != nil {
		grace = *row.GraceUntil
	}
	return row.Status, grace
}

func subscriptionStatus(t *testing.T, db gdb.DB, id int64) string {
	t.Helper()
	var row struct {
		Status string `orm:"status"`
	}
	if err := db.Model("tenant_subscription").Ctx(context.Background()).Fields("status").Where("id", id).Scan(&row); err != nil {
		t.Fatalf("read subscription %d: %v", id, err)
	}
	return row.Status
}

func TestAdvanceTenantsTransitionsAndSubscriptionSync(t *testing.T) {
	db := setupDB(t)
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)

	toGrace := insertTenant(t, db, "to-grace", "active", "2026-11-20 00:00:00", nil, nil)
	oldSub := insertSubscription(t, db, toGrace, "expired")
	graceSub := insertSubscription(t, db, toGrace, "active")

	stillActive := insertTenant(t, db, "still-active", "active", "2026-12-01 00:00:00", nil, nil)
	activeSub := insertSubscription(t, db, stillActive, "active")

	neverExpires := insertTenant(t, db, "never", "active", nil, nil, nil)

	toFrozen := insertTenant(t, db, "to-frozen", "grace", "2026-10-20 00:00:00", "2026-11-21 00:00:00", nil)
	frozenSub := insertSubscription(t, db, toFrozen, "grace")

	stillGrace := insertTenant(t, db, "still-grace", "grace", "2026-11-10 00:00:00", "2026-12-01 00:00:00", nil)

	legacyGrace := insertTenant(t, db, "legacy-grace", "grace", "2026-11-01 00:00:00", nil, nil)

	disabled := insertTenant(t, db, "disabled", "disabled", "2026-11-01 00:00:00", nil, nil)

	toArchive := insertTenant(t, db, "to-archive", "active", "2026-01-01 00:00:00", "2026-01-16 00:00:00", "2026-08-01 00:00:00")
	archiveSub := insertSubscription(t, db, toArchive, "active")

	recentlyDeleted := insertTenant(t, db, "recently-deleted", "active", "2026-11-01 00:00:00", nil, "2026-11-01 00:00:00")

	archived := insertTenant(t, db, "archived", "archived", "2026-01-01 00:00:00", nil, "2020-01-01 00:00:00")

	provisioning := insertTenant(t, db, "provisioning", "provisioning", "2026-01-01 00:00:00", nil, nil)

	// dry-run 只报告，不落库。
	dry, err := lifecycle.AdvanceTenants(context.Background(), now, lifecycle.Options{DryRun: true, BatchSize: 2})
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if dry.Changed() != 4 {
		t.Fatalf("dry-run changed = %d, want 4: %+v", dry.Changed(), dry)
	}
	if status, _ := tenantStatus(t, db, toGrace); status != "active" {
		t.Fatalf("dry-run must not update status, got %s", status)
	}

	result, err := lifecycle.AdvanceTenants(context.Background(), now, lifecycle.Options{BatchSize: 2})
	if err != nil {
		t.Fatalf("advance: %v", err)
	}
	if len(result.ToGrace) != 1 || result.ToGrace[0].TenantID != toGrace {
		t.Fatalf("to grace = %+v", result.ToGrace)
	}
	if len(result.ToFrozen) != 2 {
		t.Fatalf("to frozen = %+v, want 2", result.ToFrozen)
	}
	if len(result.Archived) != 1 || result.Archived[0].TenantID != toArchive {
		t.Fatalf("archived = %+v", result.Archived)
	}

	if status, grace := tenantStatus(t, db, toGrace); status != "grace" || grace != "2026-12-05 00:00:00" {
		t.Fatalf("to-grace = %s / %s", status, grace)
	}
	if status, _ := tenantStatus(t, db, stillActive); status != "active" {
		t.Fatalf("still-active = %s", status)
	}
	if status, _ := tenantStatus(t, db, stillGrace); status != "grace" {
		t.Fatalf("still-grace = %s", status)
	}
	if status, _ := tenantStatus(t, db, neverExpires); status != "active" {
		t.Fatalf("never = %s", status)
	}
	if status, _ := tenantStatus(t, db, toFrozen); status != "frozen" {
		t.Fatalf("to-frozen = %s", status)
	}
	if status, _ := tenantStatus(t, db, legacyGrace); status != "frozen" {
		t.Fatalf("legacy-grace = %s", status)
	}
	if status, _ := tenantStatus(t, db, disabled); status != "disabled" {
		t.Fatalf("disabled = %s", status)
	}
	if status, _ := tenantStatus(t, db, toArchive); status != "archived" {
		t.Fatalf("to-archive = %s", status)
	}
	if status, _ := tenantStatus(t, db, recentlyDeleted); status != "active" {
		t.Fatalf("recently-deleted = %s", status)
	}
	if status, _ := tenantStatus(t, db, archived); status != "archived" {
		t.Fatalf("archived = %s", status)
	}
	if status, _ := tenantStatus(t, db, provisioning); status != "provisioning" {
		t.Fatalf("provisioning = %s", status)
	}

	if got := subscriptionStatus(t, db, graceSub); got != "grace" {
		t.Fatalf("current subscription = %s, want grace", got)
	}
	if got := subscriptionStatus(t, db, oldSub); got != "expired" {
		t.Fatalf("historical subscription = %s, must stay expired", got)
	}
	if got := subscriptionStatus(t, db, activeSub); got != "active" {
		t.Fatalf("active subscription = %s", got)
	}
	if got := subscriptionStatus(t, db, frozenSub); got != "frozen" {
		t.Fatalf("frozen subscription = %s", got)
	}
	if got := subscriptionStatus(t, db, archiveSub); got != "expired" {
		t.Fatalf("archived subscription = %s", got)
	}

	// 幂等：再次执行不应产生任何变更。
	again, err := lifecycle.AdvanceTenants(context.Background(), now, lifecycle.Options{})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if again.Changed() != 0 {
		t.Fatalf("second run changed = %d, want 0: %+v", again.Changed(), again)
	}

	logs, err := db.Model("tenant_operation_log").Ctx(context.Background()).Count()
	if err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if logs != 4 {
		t.Fatalf("audit rows = %d, want 4", logs)
	}
	archivedLogs, err := db.Model("tenant_operation_log").Ctx(context.Background()).Where("action", "tenant.archived").Count()
	if err != nil {
		t.Fatalf("count archived audit: %v", err)
	}
	if archivedLogs != 1 {
		t.Fatalf("archived audit rows = %d, want 1", archivedLogs)
	}
}
