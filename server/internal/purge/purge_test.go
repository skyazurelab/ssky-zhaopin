package purge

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
		Link: "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "purge.db")) + ")",
	}
	db, err := gdb.New(node)
	if err != nil {
		t.Fatalf("new sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	for _, ddl := range []string{
		"CREATE TABLE job (id INTEGER PRIMARY KEY, tenant_id INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT '', deleted_at TEXT)",
		"CREATE TABLE job_apply (id INTEGER PRIMARY KEY, tenant_id INTEGER NOT NULL DEFAULT 0, job_id INTEGER NOT NULL)",
	} {
		if _, err = db.Exec(ctx, ddl); err != nil {
			t.Fatalf("ddl: %v", err)
		}
	}
	return db
}

func seedJobs(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	rows := []gdb.Map{
		{"id": 1, "tenant_id": 1, "status": "offline", "deleted_at": "2026-08-01 00:00:00"},
		{"id": 2, "tenant_id": 1, "status": "offline", "deleted_at": "2026-08-01 00:00:00"},
		{"id": 3, "tenant_id": 1, "status": "offline", "deleted_at": "2026-11-15 00:00:00"},
		{"id": 4, "tenant_id": 1, "status": "published", "deleted_at": nil},
		{"id": 5, "tenant_id": 2, "status": "offline", "deleted_at": "2026-07-01 00:00:00"},
	}
	for _, row := range rows {
		if _, err := db.Model("job").Unscoped().Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("seed job: %v", err)
		}
	}
	if _, err := db.Model("job_apply").Unscoped().Ctx(ctx).
		Data(gdb.Map{"id": 1, "tenant_id": 1, "job_id": 2}).
		Insert(); err != nil {
		t.Fatalf("seed apply: %v", err)
	}
}

func TestJobPostsDryRunCountsWithoutDeleting(t *testing.T) {
	db := setupDB(t)
	seedJobs(t, db)

	result, err := JobPosts(context.Background(), db, time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), Options{Days: 90, DryRun: true})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if result.Deleted != 2 || result.Skipped != 1 {
		t.Fatalf("result = %+v, want deleted=2 skipped=1", result)
	}
	if count, err := db.Model("job").Unscoped().Ctx(context.Background()).Count(); err != nil || count != 5 {
		t.Fatalf("job count after dry run = %d, err=%v, want 5", count, err)
	}
}

func TestJobPostsDeletesExpiredJobsWithoutApplications(t *testing.T) {
	db := setupDB(t)
	seedJobs(t, db)

	result, err := JobPosts(context.Background(), db, time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), Options{Days: 90, Batch: 1})
	if err != nil {
		t.Fatalf("purge: %v", err)
	}
	if result.Deleted != 2 || result.Skipped != 1 {
		t.Fatalf("result = %+v, want deleted=2 skipped=1", result)
	}
	for _, id := range []int64{2, 3, 4} {
		count, err := db.Model("job").Unscoped().Ctx(context.Background()).Where("id", id).Count()
		if err != nil {
			t.Fatalf("count job %d: %v", id, err)
		}
		if count != 1 {
			t.Fatalf("job %d should remain, count=%d", id, count)
		}
	}
	for _, id := range []int64{1, 5} {
		count, err := db.Model("job").Unscoped().Ctx(context.Background()).Where("id", id).Count()
		if err != nil {
			t.Fatalf("count job %d: %v", id, err)
		}
		if count != 0 {
			t.Fatalf("job %d should be deleted, count=%d", id, count)
		}
	}
}

func TestJobPostsSkipsLegacyTableWithoutDeletedAt(t *testing.T) {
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
	if _, err = db.Exec(ctx, "CREATE TABLE job (id INTEGER PRIMARY KEY, tenant_id INTEGER NOT NULL DEFAULT 0)"); err != nil {
		t.Fatalf("ddl: %v", err)
	}

	result, err := JobPosts(ctx, db, time.Now(), Options{Days: 90})
	if err != nil {
		t.Fatalf("legacy purge: %v", err)
	}
	if result.Deleted != 0 || result.Skipped != 0 {
		t.Fatalf("legacy result = %+v, want zero", result)
	}
}
