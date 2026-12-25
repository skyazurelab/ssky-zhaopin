// Package testkit 提供跨模块复用的测试夹具。
//
// 只被 *_test.go 引用，不参与生产构建。
package testkit

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/testkit/dbtest"
)

// adminUserDDL 是 admin_user 的 sqlite 子集，只保留权限解析与登录断言需要的列。
const adminUserDDL = `CREATE TABLE admin_user (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	role_id INTEGER NOT NULL DEFAULT 0,
	username TEXT NOT NULL DEFAULT '',
	password_hash TEXT NOT NULL DEFAULT '',
	password TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL DEFAULT '',
	nickname TEXT NOT NULL DEFAULT '',
	avatar TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active',
	last_login_at DATETIME NULL,
	last_login_ip TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const adminUserRoleDDL = `CREATE TABLE admin_user_role (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	admin_user_id INTEGER NOT NULL DEFAULT 0,
	role_id INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const adminRoleDDL = `CREATE TABLE admin_role (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	name TEXT NOT NULL DEFAULT '',
	code TEXT NOT NULL DEFAULT '',
	description TEXT NULL,
	is_system INTEGER NOT NULL DEFAULT 0,
	permission_json TEXT,
	status TEXT NOT NULL DEFAULT 'enabled'
)`

// SeedAdminPermission 建 admin_user / admin_role 两表，并给 tenant 1、tenant 2 各写一个
// 通配管理员（permission_json = ["*"]）：
//
//	tenant 1 → admin_user.id = 1, admin_role.id = 1
//	tenant 2 → admin_user.id = 2, admin_role.id = 2
//
// admin_user.id 是全局主键（真实 DDL 为 PRIMARY KEY(id)），所以跨租户的后台用例
// 必须用各自租户的 id（tenant 2 用 "2"），不能复用 "1"。
//
// 权限中间件对 admin scope 是 fail closed 的：库里没有角色、角色停用或 permission_json
// 为空都会 403，因此凡是会调用 /admin/v1/** 的模块测试都必须先调用本函数。
func SeedAdminPermission(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()

	dbtest.ApplySchema(t, db, adminUserDDL, adminRoleDDL, adminUserRoleDDL)

	for _, tenantID := range []int64{1, 2} {
		if _, err := db.Model("admin_role").Ctx(ctx).Data(g.Map{
			"id":              tenantID,
			"tenant_id":       tenantID,
			"name":            "超级管理员",
			"is_system":       1,
			"code":            "tenant_admin",
			"permission_json": `["*"]`,
			"status":          "enabled",
		}).Insert(); err != nil {
			t.Fatalf("seed admin_role for tenant %d: %v", tenantID, err)
		}

		if _, err := db.Model("admin_user").Ctx(ctx).Data(g.Map{
			"id":            tenantID,
			"tenant_id":     tenantID,
			"role_id":       tenantID,
			"password_hash": "",
			"username":      "admin",
			"name":          "管理员",
			"nickname":      "管理员",
			"phone":         "13800000001",
			"status":        "active",
		}).Insert(); err != nil {
			t.Fatalf("seed admin_user for tenant %d: %v", tenantID, err)
		}
	}
	// 显式写入 id 后，PG 的 identity 序列仍从 1 开始，后台新增用户会撞主键。
	dbtest.SyncIdentity(t, db)
}
