package jobpost_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	repo "recruit/server/internal/repository/jobpost"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// TestSoftDeleteFallsBackWhenColumnMissing 固定 DDL 尚未补 deleted_at 时的兼容行为：
// 查询不带 deleted_at 条件，删除退化为物理删除，仍保留租户隔离。
func TestSoftDeleteFallsBackWhenColumnMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	if _, err = db.Exec(ctx, `CREATE TABLE job (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'draft',
		title TEXT NOT NULL,
		is_top INTEGER NOT NULL DEFAULT 0,
		refreshed_at TEXT,
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT ''
	)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })

	tenantCtx := tenantctx.With(ctx, tenantctx.Info{ID: 1, Code: "tenant-a"})
	id, err := repo.Create(tenantCtx, g.Map{
		"status":     "draft",
		"title":      "legacy",
		"created_at": repo.NowString(),
		"updated_at": repo.NowString(),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, _, err = repo.List(tenantCtx, repo.ListFilter{Page: 1, PageSize: 20, WithTotal: true}); err != nil {
		t.Fatalf("list without deleted_at: %v", err)
	}
	if _, err = repo.SoftDelete(tenantCtx, id); err != nil {
		t.Fatalf("delete without deleted_at: %v", err)
	}
	job, err := repo.Get(tenantCtx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if job != nil {
		t.Fatalf("job still visible after fallback delete: %+v", job)
	}
}
