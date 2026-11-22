package company_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	companyrepo "recruit/server/internal/repository/company"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

func setupPackageDB(t *testing.T) gdb.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "company.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf(`sqlite::@file(%s)`, path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	statements := []string{
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '',
			member_limit INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			start_at TEXT NULL,
			end_at TEXT NULL,
			job_post_limit INTEGER NOT NULL DEFAULT 0,
			job_post_used INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			job_refresh_used INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_used INTEGER NOT NULL DEFAULT 0,
			boost_limit INTEGER NOT NULL DEFAULT 0,
			boost_used INTEGER NOT NULL DEFAULT 0
		)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("create schema: %v\n%s", err, statement)
		}
	}
	if _, err := db.Model("package").Unscoped().Ctx(ctx).Data(g.Map{"id": 7, "name": "专业版"}).Insert(); err != nil {
		t.Fatalf("seed package: %v", err)
	}
	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	return db
}

func tenantCtx() context.Context {
	return tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: "active"})
}

func insertOrder(t *testing.T, db gdb.DB, id int64, endAt any) {
	t.Helper()
	if _, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"id":         id,
		"tenant_id":  1,
		"company_id": 10,
		"package_id": 7,
		"status":     "active",
		"end_at":     endAt,
	}).Insert(); err != nil {
		t.Fatalf("seed order: %v", err)
	}
}

func TestActivePackageSkipsExpired(t *testing.T) {
	db := setupPackageDB(t)
	insertOrder(t, db, 1, "2020-01-01 00:00:00")
	insertOrder(t, db, 2, "2099-01-01 00:00:00")

	got, err := companyrepo.ActivePackage(tenantCtx(), 10)
	if err != nil {
		t.Fatalf("active package: %v", err)
	}
	if got == nil || got.OrderID != 2 {
		t.Fatalf("active package = %+v, want order 2", got)
	}
}

func TestActivePackageAllowsOpenEnded(t *testing.T) {
	db := setupPackageDB(t)
	insertOrder(t, db, 1, nil)

	got, err := companyrepo.ActivePackage(tenantCtx(), 10)
	if err != nil {
		t.Fatalf("active package: %v", err)
	}
	if got == nil || got.OrderID != 1 {
		t.Fatalf("active package = %+v, want order 1", got)
	}
}

// TestCreateMemberWithQuotaSerializesSeats 验证并发创建子账号不会突破套餐席位。
func TestCreateMemberWithQuotaSerializesSeats(t *testing.T) {
	db := setupPackageDB(t)
	insertOrder(t, db, 1, "2099-01-01 00:00:00")
	if _, err := db.Model("package").Unscoped().Ctx(context.Background()).
		Data(g.Map{"member_limit": 1}).Where("id", 7).Update(); err != nil {
		t.Fatalf("set member limit: %v", err)
	}

	const attempts = 8
	results := make(chan error, attempts)
	var group sync.WaitGroup
	for i := 0; i < attempts; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			_, err := companyrepo.CreateMemberWithQuota(tenantCtx(), 10, g.Map{
				"company_id": 10,
				"username":   fmt.Sprintf("concurrent_%d", index),
				"mobile":     fmt.Sprintf("139000000%02d", index),
				"realname":   "并发员工",
				"is_owner":   0,
				"status":     "active",
				"created_at": "2026-11-22 00:00:00",
				"updated_at": "2026-11-22 00:00:00",
			})
			results <- err
		}(i)
	}
	group.Wait()
	close(results)

	created, limited := 0, 0
	for err := range results {
		switch {
		case err == nil:
			created++
		case errors.Is(err, companyrepo.ErrMemberLimit):
			limited++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if created != 1 || limited != attempts-1 {
		t.Fatalf("created=%d limited=%d, want 1/%d", created, limited, attempts-1)
	}

	count, err := db.Model("company_user").Unscoped().Ctx(context.Background()).
		Where("tenant_id", 1).
		Where("company_id", 10).
		Where("is_owner", 0).
		Where("status", "active").
		Count()
	if err != nil {
		t.Fatalf("count members: %v", err)
	}
	if count != 1 {
		t.Fatalf("active members = %d, want 1", count)
	}
}
