package permission

import (
	"context"
	"fmt"
	"recruit/server/internal/testkit/dbtest"
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	tenantstore "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

func setupDB(t *testing.T) gdb.DB {
	t.Helper()

	// 包级缓存跨测试复用，先清空，避免 -count>1 时读到上一轮的结果。
	if err := codesCache.Clear(context.Background()); err != nil {
		t.Fatalf("clear permission cache: %v", err)
	}

	db := dbtest.Open(t)
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantstore.SetDBProvider(nil) })

	dbtest.ApplySchema(t, db, `CREATE TABLE admin_user (
		id INTEGER PRIMARY KEY,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		username TEXT NOT NULL DEFAULT '',
		password_hash TEXT NOT NULL DEFAULT '',
		role_id INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active'
	)`)
	dbtest.ApplySchema(t, db, `CREATE TABLE admin_role (
		id INTEGER PRIMARY KEY,
		tenant_id INTEGER NOT NULL DEFAULT 0,
		name TEXT NOT NULL DEFAULT '',
		code TEXT NOT NULL DEFAULT '',
		permission_json TEXT,
		status TEXT NOT NULL DEFAULT 'enabled'
	)`)
	return db
}

func seedAdmin(t *testing.T, db gdb.DB, id, tenantID, roleID int64) {
	t.Helper()
	if _, err := db.Exec(context.Background(),
		"INSERT INTO "+dbtest.Quote(db, "admin_user")+" ("+dbtest.Quote(db, "id")+", "+dbtest.Quote(db, "tenant_id")+", "+dbtest.Quote(db, "username")+", "+dbtest.Quote(db, "password_hash")+", "+dbtest.Quote(db, "role_id")+") VALUES (?, ?, ?, ?, ?)",
		id, tenantID, fmt.Sprintf("admin-%d", id), "", roleID); err != nil {
		t.Fatalf("seed admin %d: %v", id, err)
	}
}

func seedRole(t *testing.T, db gdb.DB, id, tenantID int64, permissionJSON, status string) {
	t.Helper()
	if _, err := db.Exec(context.Background(),
		"INSERT INTO "+dbtest.Quote(db, "admin_role")+" ("+dbtest.Quote(db, "id")+", "+dbtest.Quote(db, "tenant_id")+", "+dbtest.Quote(db, "name")+", "+dbtest.Quote(db, "code")+", "+dbtest.Quote(db, "permission_json")+", "+dbtest.Quote(db, "status")+") VALUES (?, ?, ?, ?, ?, ?)",
		id, tenantID, fmt.Sprintf("角色 %d", id), fmt.Sprintf("role-%d", id), permissionJSON, status); err != nil {
		t.Fatalf("seed role %d: %v", id, err)
	}
}

func tenantContext(id int64) context.Context {
	return tenantctx.With(context.Background(), tenantctx.Info{ID: id, Code: fmt.Sprintf("tenant-%d", id)})
}

func assertCodes(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("codes = %#v, want %#v", got, want)
	}
}

// TestCodesForPrincipalEnabledRole 固定正常路径：角色启用时返回解析后的权限码。
func TestCodesForPrincipalEnabledRole(t *testing.T) {
	db := setupDB(t)
	ctx := tenantContext(1)
	seedAdmin(t, db, 101, 1, 201)
	seedRole(t, db, 201, 1, `["job_post.read"]`, "enabled")

	codes, resolved, err := CodesForPrincipal(ctx, 101, false)
	if err != nil {
		t.Fatalf("CodesForPrincipal: %v", err)
	}
	if !resolved {
		t.Fatal("resolved = false, want true")
	}
	assertCodes(t, codes, []string{"job_post.read"})
}

// TestCodesForPrincipalWithoutRole 固定 role_id=0 的 fail closed 语义。
func TestCodesForPrincipalWithoutRole(t *testing.T) {
	db := setupDB(t)
	ctx := tenantContext(1)
	seedAdmin(t, db, 102, 1, 0)

	codes, resolved, err := CodesForPrincipal(ctx, 102, false)
	if err != nil {
		t.Fatalf("CodesForPrincipal: %v", err)
	}
	if resolved {
		t.Fatal("resolved = true, want false")
	}
	if len(codes) != 0 {
		t.Fatalf("codes = %#v, want empty", codes)
	}
}

// TestCodesForPrincipalDisabledRole 固定停用角色不返回任何权限码。
func TestCodesForPrincipalDisabledRole(t *testing.T) {
	db := setupDB(t)
	ctx := tenantContext(1)
	seedAdmin(t, db, 103, 1, 203)
	seedRole(t, db, 203, 1, `["job_post.approve"]`, "disabled")

	codes, resolved, err := CodesForPrincipal(ctx, 103, false)
	if err != nil {
		t.Fatalf("CodesForPrincipal: %v", err)
	}
	if resolved {
		t.Fatal("resolved = true, want false")
	}
	if len(codes) != 0 {
		t.Fatalf("codes = %#v, want empty", codes)
	}
}

// TestCodesForPrincipalTenantIsolation 固定租户作用域：租户 1 看不到租户 2 的管理员。
func TestCodesForPrincipalTenantIsolation(t *testing.T) {
	db := setupDB(t)
	seedAdmin(t, db, 104, 1, 204)
	seedRole(t, db, 204, 1, `["job_post.read"]`, "enabled")
	seedAdmin(t, db, 105, 2, 205)
	seedRole(t, db, 205, 2, `["company.approve"]`, "enabled")

	ctx := tenantContext(1)
	codes, resolved, err := CodesForPrincipal(ctx, 105, false)
	if err != nil {
		t.Fatalf("CodesForPrincipal cross tenant: %v", err)
	}
	if resolved {
		t.Fatal("cross-tenant resolved = true, want false")
	}
	if len(codes) != 0 {
		t.Fatalf("cross-tenant codes = %#v, want empty", codes)
	}

	// 同租户账号仍能正常解析，证明上面的 false 不是建表或查询整体失败。
	codes, resolved, err = CodesForPrincipal(ctx, 104, false)
	if err != nil {
		t.Fatalf("CodesForPrincipal same tenant: %v", err)
	}
	if !resolved {
		t.Fatal("same-tenant resolved = false, want true")
	}
	assertCodes(t, codes, []string{"job_post.read"})
}

// TestCodesForPrincipalPlatformAccount 固定平台账号（tenant_id=0）按自身角色解析。
func TestCodesForPrincipalPlatformAccount(t *testing.T) {
	db := setupDB(t)
	seedAdmin(t, db, 106, 0, 206)
	seedRole(t, db, 206, 0, `{"permissions":["platform_tenant.list"]}`, "enabled")

	codes, resolved, err := CodesForPrincipal(context.Background(), 106, true)
	if err != nil {
		t.Fatalf("CodesForPrincipal platform: %v", err)
	}
	if !resolved {
		t.Fatal("platform resolved = false, want true")
	}
	assertCodes(t, codes, []string{"platform_tenant.list"})
}

func TestVersionForPrincipalChangesWithRolePermissions(t *testing.T) {
	db := setupDB(t)
	ctx := tenantContext(1)
	seedAdmin(t, db, 901, 1, 701)
	seedRole(t, db, 701, 1, `["job_post.read"]`, "enabled")

	first, err := VersionForPrincipal(ctx, 901, false)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	again, err := VersionForPrincipal(ctx, 901, false)
	if err != nil || again != first {
		t.Fatalf("version should be stable: %d vs %d err=%v", first, again, err)
	}
	if first == 0 {
		t.Fatal("version should be non-zero when role resolved")
	}

	if _, err = db.Exec(context.Background(),
		"UPDATE "+dbtest.Quote(db, "admin_role")+" SET "+dbtest.Quote(db, "permission_json")+" = ? WHERE "+dbtest.Quote(db, "id")+" = 701", `["job_post.read","job_post.audit"]`); err != nil {
		t.Fatalf("update role: %v", err)
	}
	InvalidateCache(ctx)

	changed, err := VersionForPrincipal(ctx, 901, false)
	if err != nil {
		t.Fatalf("version after update: %v", err)
	}
	if changed == first {
		t.Fatalf("version should change after permission update: %d", changed)
	}

	// 未配置角色时指纹为 0，与登录时写入 token 的默认值一致。
	seedAdmin(t, db, 902, 1, 0)
	unresolved, err := VersionForPrincipal(ctx, 902, false)
	if err != nil || unresolved != 0 {
		t.Fatalf("unresolved version = %d err=%v", unresolved, err)
	}
}
