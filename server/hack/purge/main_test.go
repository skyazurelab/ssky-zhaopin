package main

import (
	"context"
	"path/filepath"
	"testing"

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

func TestPurgeOnlyDeletesExpiredJobsWithoutApplications(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	rows := []gdb.Map{
		{"id": 1, "tenant_id": 1, "status": "offline", "deleted_at": "2026-08-01 00:00:00"},
		{"id": 2, "tenant_id": 1, "status": "offline", "deleted_at": "2026-08-01 00:00:00"},
		{"id": 3, "tenant_id": 1, "status": "offline", "deleted_at": "2026-11-15 00:00:00"},
		{"id": 4, "tenant_id": 1, "status": "published", "deleted_at": nil},
	}
	for _, row := range rows {
		if _, err := db.Model("job").Unscoped().Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("seed job: %v", err)
		}
	}
	if _, err := db.Model("job_apply").Unscoped().Ctx(ctx).Data(gdb.Map{"id": 1, "tenant_id": 1, "job_id": 2}).Insert(); err != nil {
		t.Fatalf("seed apply: %v", err)
	}

	cutoff := "2026-08-23 00:00:00"
	ready, err := countReady(ctx, db, cutoff)
	if err != nil {
		t.Fatalf("countReady: %v", err)
	}
	if ready != 1 {
		t.Fatalf("ready = %d, want 1", ready)
	}
	blocked, err := countBlocked(ctx, db, cutoff)
	if err != nil {
		t.Fatalf("countBlocked: %v", err)
	}
	if blocked != 1 {
		t.Fatalf("blocked = %d, want 1", blocked)
	}

	ids, err := selectBatch(ctx, db, cutoff, 200)
	if err != nil {
		t.Fatalf("selectBatch: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("selectBatch = %v, want [1]", ids)
	}
}

func TestPurgeSkipsWhenColumnMissing(t *testing.T) {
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
	fields, err := db.TableFields(ctx, "job")
	if err != nil {
		t.Fatalf("table fields: %v", err)
	}
	if _, ok := fields["deleted_at"]; ok {
		t.Fatal("deleted_at should be absent")
	}
}
