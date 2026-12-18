package tenant_test

import (
	"context"
	"recruit/server/internal/testkit/dbtest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

func newTestDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	dbtest.ApplySchema(t, db, `CREATE TABLE job (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL
	)`)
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

	a1, err := tenantrepo.Create(ctxA, "job", g.Map{"company_id": 10, "title": "a-1"})
	if err != nil {
		t.Fatalf("create a1: %v", err)
	}
	if _, err = tenantrepo.Create(ctxA, "job", g.Map{"company_id": 10, "title": "a-2"}); err != nil {
		t.Fatalf("create a2: %v", err)
	}
	b1, err := tenantrepo.Create(ctxB, "job", g.Map{"company_id": 10, "title": "b-1"})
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
	id, err := tenantrepo.Create(ctxA, "job", g.Map{"tenant_id": 999, "company_id": 10, "title": "a"})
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
	if _, err := tenantrepo.Create(ctxA, "job", g.Map{"company_id": 10, "title": "a"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := count(t, context.Background(), tenantrepo.Model(context.Background(), "job")); got != 0 {
		t.Fatalf("read without tenant context should be empty, got %d", got)
	}
}

// injectUpdatedAt 单元测试：通过实际数据库写入验证 helper 行为。
func TestInjectUpdatedAtExplicitPreserved(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx(1, "test")
	dbtest.ApplySchema(t, db, `CREATE TABLE job_updatedat_test (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		updated_at TEXT
	)`)

	explicitTime := "2024-06-15 10:30:00"
	id, err := tenantrepo.Create(ctx, "job_updatedat_test", g.Map{"title": "original"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	data := g.Map{"title": "modified", "updated_at": explicitTime}
	_, err = tenantrepo.Update(ctx, "job_updatedat_test", data, "id", id)
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	var row struct {
		Title     string `orm:"title"`
		UpdatedAt string `orm:"updated_at"`
	}
	err = tenantrepo.ModelWithoutScope(ctx, "job_updatedat_test").Where("id", id).Scan(&row)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if row.UpdatedAt != explicitTime {
		t.Fatalf("explicit updated_at changed from %q to %q", explicitTime, row.UpdatedAt)
	}
}

func TestInjectUpdatedAtMissingFilled(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx(1, "test")
	dbtest.ApplySchema(t, db, `CREATE TABLE job_updatedat_fill_test (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		updated_at TEXT
	)`)

	id, err := tenantrepo.Create(ctx, "job_updatedat_fill_test", g.Map{"title": "original"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	time.Sleep(time.Second) // 确保注入的时间晚于创建时间
	data := g.Map{"title": "modified"}
	_, err = tenantrepo.Update(ctx, "job_updatedat_fill_test", data, "id", id)
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	var row struct {
		Title     string `orm:"title"`
		UpdatedAt string `orm:"updated_at"`
	}
	err = tenantrepo.ModelWithoutScope(ctx, "job_updatedat_fill_test").Where("id", id).Scan(&row)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if row.UpdatedAt == "" {
		t.Fatal("updated_at was not injected")
	}
	if row.UpdatedAt <= "2024-01-01" {
		t.Fatalf("injected updated_at %q looks like default value", row.UpdatedAt)
	}
}

// 补 updated_at 不得改变 Where 条件与 RowsAffected 语义：
// 条件不再匹配时仍返回 0 行（状态机/并发 409 判定依赖此法）。
func TestUpdateInjectionKeepsWhereSemantics(t *testing.T) {
	db := setup(t)
	ctx := tenantCtx(1, "test")
	dbtest.ApplySchema(t, db, `CREATE TABLE job_where_test (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active',
		updated_at TEXT
	)`)

	id, err := tenantrepo.Create(ctx, "job_where_test", g.Map{"status": "active"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	affected, err := tenantrepo.Model(ctx, "job_where_test").Unscoped().
		Data(g.Map{"status": "disabled"}).
		Where("id", id).
		Where("status", "active").
		UpdateAndGetAffected()
	if err != nil {
		t.Fatalf("first update: %v", err)
	}
	if affected != 1 {
		t.Fatalf("first conditional update affected %d, want 1", affected)
	}

	// 再次以旧状态为条件应命中 0 行：条件原样保留，未被 updated_at 影响。
	affected, err = tenantrepo.Model(ctx, "job_where_test").Unscoped().
		Data(g.Map{"status": "disabled"}).
		Where("id", id).
		Where("status", "active").
		UpdateAndGetAffected()
	if err != nil {
		t.Fatalf("second update: %v", err)
	}
	if affected != 0 {
		t.Fatalf("repeat conditional update affected %d, want 0", affected)
	}

	// 跨租户更新同样为 0 行。
	otherCtx := tenantCtx(2, "other")
	affected, err = tenantrepo.Update(otherCtx, "job_where_test", g.Map{"status": "hacked"}, "id", id)
	if err != nil {
		t.Fatalf("cross-tenant update: %v", err)
	}
	if affected != 0 {
		t.Fatalf("cross-tenant update affected %d, want 0", affected)
	}
}

const dbTimeLayout = "2006-01-02 15:04:05"
