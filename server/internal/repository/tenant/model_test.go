package tenant_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

func newTestDB(t *testing.T) gdb.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tenant_test.db")
	db, err := gdb.New(gdb.ConfigNode{
		Type: "sqlite",
		Link: fmt.Sprintf("sqlite::@file(%s)", path),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })

	_, err = db.Exec(ctx, `CREATE TABLE job (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	return db
}

func setup(t *testing.T) gdb.DB {
	t.Helper()
	db := newTestDB(t)
	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	return db
}

func tenantCtx(id int64, code string) context.Context {
	return tenantctx.With(context.Background(), tenantctx.Info{ID: id, Code: code, Status: "active"})
}

func count(t *testing.T, ctx context.Context, model interface {
	Count(where ...any) (int, error)
}) int {
	t.Helper()
	total, err := model.Count()
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	return total
}

func TestModelIsolatesTenants(t *testing.T) {
	setup(t)
	ctxA := tenantCtx(1, "tenant-a")
	ctxB := tenantCtx(2, "tenant-b")

	a1, err := tenantrepo.Create(ctxA, "job", g.Map{"title": "a-1"})
	if err != nil {
		t.Fatalf("create a1: %v", err)
	}
	if _, err = tenantrepo.Create(ctxA, "job", g.Map{"title": "a-2"}); err != nil {
		t.Fatalf("create a2: %v", err)
	}
	b1, err := tenantrepo.Create(ctxB, "job", g.Map{"title": "b-1"})
	if err != nil {
		t.Fatalf("create b1: %v", err)
	}

	if got := count(t, ctxA, tenantrepo.Model(ctxA, "job")); got != 2 {
		t.Fatalf("tenant A should see 2 rows, got %d", got)
	}
	if got := count(t, ctxB, tenantrepo.Model(ctxB, "job")); got != 1 {
		t.Fatalf("tenant B should see 1 row, got %d", got)
	}
	if got := count(t, context.Background(), tenantrepo.ModelWithoutScope(context.Background(), "job")); got != 3 {
		t.Fatalf("unscoped should see 3 rows, got %d", got)
	}

	// A 用 B 的主键查询必须查不到。
	if got := count(t, ctxA, tenantrepo.Model(ctxA, "job").Where("id", b1)); got != 0 {
		t.Fatalf("tenant A must not see tenant B row %d, got %d", b1, got)
	}
	if got := count(t, ctxB, tenantrepo.Model(ctxB, "job").Where("id", a1)); got != 0 {
		t.Fatalf("tenant B must not see tenant A row %d, got %d", a1, got)
	}

	// 跨租户更新/删除影响 0 行。
	affected, err := tenantrepo.Update(ctxB, "job", g.Map{"title": "hacked"}, "id", a1)
	if err != nil {
		t.Fatalf("cross-tenant update: %v", err)
	}
	if affected != 0 {
		t.Fatalf("cross-tenant update affected %d rows, want 0", affected)
	}
	affected, err = tenantrepo.Delete(ctxB, "job", "id", a1)
	if err != nil {
		t.Fatalf("cross-tenant delete: %v", err)
	}
	if affected != 0 {
		t.Fatalf("cross-tenant delete affected %d rows, want 0", affected)
	}
}

func TestInsertOverridesTenantID(t *testing.T) {
	setup(t)
	ctxA := tenantCtx(1, "tenant-a")
	ctxB := tenantCtx(2, "tenant-b")

	// 业务层误传 tenant_id 时，hook 必须以上下文为准。
	id, err := tenantrepo.Create(ctxA, "job", g.Map{"tenant_id": 999, "title": "a"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	var row struct {
		TenantID int64  `orm:"tenant_id"`
		Title    string `orm:"title"`
	}
	if err = tenantrepo.ModelWithoutScope(ctxB, "job").Where("id", id).Scan(&row); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if row.TenantID != 1 {
		t.Fatalf("tenant_id = %d, want 1", row.TenantID)
	}
}

func TestWriteWithoutTenantContextRejected(t *testing.T) {
	setup(t)
	ctx := context.Background()

	if _, err := tenantrepo.Model(ctx, "job").Data(g.Map{"title": "x"}).Insert(); err == nil {
		t.Fatal("insert without tenant context should fail")
	}
	if _, err := tenantrepo.Update(ctx, "job", g.Map{"title": "x"}, "id", 1); err == nil {
		t.Fatal("update without tenant context should fail")
	}
	if _, err := tenantrepo.Delete(ctx, "job", "id", 1); err == nil {
		t.Fatal("delete without tenant context should fail")
	}
}

func TestReadWithoutTenantContextIsEmpty(t *testing.T) {
	setup(t)
	ctxA := tenantCtx(1, "tenant-a")
	if _, err := tenantrepo.Create(ctxA, "job", g.Map{"title": "a"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := count(t, context.Background(), tenantrepo.Model(context.Background(), "job")); got != 0 {
		t.Fatalf("read without tenant context should be empty, got %d", got)
	}
}
