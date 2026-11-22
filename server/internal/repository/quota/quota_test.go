package quota_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/metrics"
	quotarepo "recruit/server/internal/repository/quota"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

func setup(t *testing.T) gdb.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "quota.db")
	link := fmt.Sprintf(`sqlite::@file(%s)`, path)
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: link})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	metrics.Reset()
	t.Cleanup(metrics.Reset)
	if _, err = db.Exec(ctx, `CREATE TABLE company_package_order (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		company_id INTEGER NOT NULL DEFAULT 0,
		package_id INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active',
		end_at TEXT NULL,
		job_post_limit INTEGER NOT NULL DEFAULT 0,
		job_post_used INTEGER NOT NULL DEFAULT 0,
		job_refresh_limit INTEGER NOT NULL DEFAULT 0,
		job_refresh_used INTEGER NOT NULL DEFAULT 0,
		resume_view_limit INTEGER NOT NULL DEFAULT 0,
		resume_view_used INTEGER NOT NULL DEFAULT 0,
		boost_limit INTEGER NOT NULL DEFAULT 0,
		boost_used INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT ''
	)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	return db
}

func tenantCtx() context.Context {
	return tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: "active"})
}

func insertPackage(t *testing.T, db gdb.DB, companyID int64, limit, used int) {
	t.Helper()
	if _, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":         1,
		"company_id":        companyID,
		"package_id":        1,
		"status":            "active",
		"job_post_limit":    limit,
		"job_post_used":     used,
		"job_refresh_limit": limit,
		"job_refresh_used":  used,
		"resume_view_limit": limit,
		"resume_view_used":  used,
		"boost_limit":       limit,
		"boost_used":        used,
	}).Insert(); err != nil {
		t.Fatalf("insert package: %v", err)
	}
}

func TestCheckAndConsumeBoundary(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx()
	insertPackage(t, db, 10, 2, 0)

	check, err := quotarepo.Check(ctx, 10, quotarepo.JobPost)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !check.Managed || !check.Allowed || check.Remaining == nil || *check.Remaining != 2 {
		t.Fatalf("initial check = %+v", check)
	}

	for i := 0; i < 2; i++ {
		got, err := quotarepo.Consume(ctx, 10, quotarepo.JobPost)
		if err != nil {
			t.Fatalf("consume %d: %v", i, err)
		}
		if !got.Allowed {
			t.Fatalf("consume %d denied: %+v", i, got)
		}
	}
	exhausted, err := quotarepo.Consume(ctx, 10, quotarepo.JobPost)
	if err != nil {
		t.Fatalf("consume exhausted: %v", err)
	}
	if exhausted.Allowed {
		t.Fatalf("third consume allowed: %+v", exhausted)
	}
	row, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if row["job_post_used"].Int() != 2 {
		t.Fatalf("used = %d, want 2", row["job_post_used"].Int())
	}

	text := metrics.Render()
	want := `package_quota_usage_ratio{tenant="tenant-a",resource="job_post"} 1.0000`
	if !strings.Contains(text, want) {
		t.Fatalf("render missing %q\n%s", want, text)
	}
	unmanaged, err := quotarepo.Consume(ctx, 20, quotarepo.JobPost)
	if err != nil {
		t.Fatalf("consume without package: %v", err)
	}
	if unmanaged.Managed || !unmanaged.Allowed {
		t.Fatalf("no package decision = %+v", unmanaged)
	}

}

func TestUnlimitedPackageIncrementsUsage(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx()
	insertPackage(t, db, 10, 0, 0)
	for i := 0; i < 3; i++ {
		got, err := quotarepo.Consume(ctx, 10, quotarepo.ResumeView)
		if err != nil || !got.Allowed {
			t.Fatalf("consume %d = %+v, err=%v", i, got, err)
		}
		if got.Remaining != nil {
			t.Fatalf("unlimited remaining = %v", *got.Remaining)
		}
	}
	row, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if row["resume_view_used"].Int() != 3 {
		t.Fatalf("used = %d, want 3", row["resume_view_used"].Int())
	}
}

func TestConcurrentConsumeDoesNotOversell(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx()
	insertPackage(t, db, 10, 5, 0)

	const workers = 24
	var allowed atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := quotarepo.Consume(ctx, 10, quotarepo.JobRefresh)
			if err != nil {
				t.Errorf("consume: %v", err)
				return
			}
			if got.Allowed {
				allowed.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if allowed.Load() != 5 {
		t.Fatalf("allowed = %d, want 5", allowed.Load())
	}
	row, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if row["job_refresh_used"].Int() != 5 {
		t.Fatalf("used = %d, want 5", row["job_refresh_used"].Int())
	}
}

func TestBoostCreditsDoNotTreatZeroAsUnlimited(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx()
	insertPackage(t, db, 10, 0, 0)

	none, err := quotarepo.Consume(ctx, 10, quotarepo.Boost)
	if err != nil {
		t.Fatalf("consume zero boost: %v", err)
	}
	if !none.Managed || none.Allowed || none.Remaining == nil || *none.Remaining != 0 {
		t.Fatalf("zero boost decision = %+v", none)
	}

	insertPackage(t, db, 11, 2, 0)
	for i := 0; i < 2; i++ {
		got, err := quotarepo.Consume(ctx, 11, quotarepo.Boost)
		if err != nil || !got.Allowed {
			t.Fatalf("consume boost %d = %+v, err=%v", i, got, err)
		}
	}
	exhausted, err := quotarepo.Consume(ctx, 11, quotarepo.Boost)
	if err != nil {
		t.Fatalf("consume exhausted boost: %v", err)
	}
	if exhausted.Allowed {
		t.Fatalf("third boost allowed: %+v", exhausted)
	}
	row, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 11).One()
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if row["boost_used"].Int() != 2 {
		t.Fatalf("boost_used = %d, want 2", row["boost_used"].Int())
	}
}
func TestExpiredPackageDoesNotConsume(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx()
	insertPackage(t, db, 10, 2, 0)
	if _, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).
		Where("company_id", 10).
		Data(g.Map{"end_at": "2020-01-01 00:00:00"}).
		Update(); err != nil {
		t.Fatalf("expire package: %v", err)
	}

	got, err := quotarepo.Consume(ctx, 10, quotarepo.JobPost)
	if err != nil {
		t.Fatalf("consume expired package: %v", err)
	}
	if got.Managed || !got.Allowed {
		t.Fatalf("expired package decision = %+v", got)
	}
	row, err := db.Model("company_package_order").Unscoped().Ctx(context.Background()).Where("company_id", 10).One()
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if row["job_post_used"].Int() != 0 {
		t.Fatalf("job_post_used = %d, want 0", row["job_post_used"].Int())
	}
}
