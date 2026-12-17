package dbtest_test

// B4 语义回归：tinyint(1) 布尔与 DATE() 在 MySQL / PostgreSQL / SQLite 三种驱动下的读回一致性。
//
// 背景：PG DDL 把 MySQL 的 tinyint(1) 映射为 smallint，datetime 映射为 timestamp，
// DATE(col) 在 PG/SQLite/MySQL 上返回类型不同（date / TEXT / date）。这些差异不能
// 泄漏到业务层，否则同一份代码在不同库下行为不一致。本文件在真实驱动下断言：
//
//  1. 写 0/1 读回仍是 0/1（不会因为 PG 的 smallint 或 bool 语义变成 true/false）；
//  2. DATE(col) 的字符串读回统一为 "YYYY-MM-DD"。
//
// 这三种驱动（sqlite 默认 / RECRUIT_TEST_DRIVER=mysql / pgsql）由 CI 矩阵覆盖。

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/testkit/dbtest"
)

// newSemanticDB 建一张最小表，用于验证类型读回。
func newSemanticDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	if dbtest.DriverName() == "sqlite" {
		dbtest.ApplySchema(t, db,
			`CREATE TABLE semantic_probe (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				flag INTEGER NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
		)
	} else {
		// MySQL / PG 模式由 dbtest 按 docs/db/ddl 建表；这里用真实表
		if _, err := db.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS semantic_probe (
			id BIGINT PRIMARY KEY,
			flag SMALLINT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			t.Fatalf("create semantic_probe: %v", err)
		}
	}
	return db
}

// TestTinyintFlagReadBack 验证 0/1 标志位在各驱动下读回为整数而不是布尔。
func TestTinyintFlagReadBack(t *testing.T) {
	db := newSemanticDB(t)
	ctx := context.Background()

	// 清空潜在残留
	if _, err := db.Exec(ctx, "DELETE FROM semantic_probe"); err != nil {
		t.Fatalf("clean: %v", err)
	}

	_, err := db.Exec(ctx, "INSERT INTO semantic_probe (id, flag) VALUES (?, ?)", 1, 1)
	if err != nil {
		t.Fatalf("insert flag=1: %v", err)
	}

	one, err := db.GetAll(ctx, "SELECT flag FROM semantic_probe WHERE id = ?", 1)
	if err != nil {
		t.Fatalf("select flag=1: %v", err)
	}
	if len(one) != 1 {
		t.Fatalf("want 1 row, got %d", len(one))
	}
	if v := one[0]["flag"].Int(); v != 1 {
		t.Fatalf("flag=1 read back as %d, want 1", v)
	}

	// 观察是否是 bool（某些驱动会把 bit/tinyint 映射成 bool）
	if _, ok := one[0]["flag"].Val().(bool); ok {
		t.Fatalf("flag read back as bool; tinyint semantics broke on %s", dbtest.DriverName())
	}

	_, err = db.Exec(ctx, "INSERT INTO semantic_probe (id, flag) VALUES (?, ?)", 2, 0)
	if err != nil {
		t.Fatalf("insert flag=0: %v", err)
	}
	zero, err := db.GetAll(ctx, "SELECT flag FROM semantic_probe WHERE id = ?", 2)
	if err != nil {
		t.Fatalf("select flag=0: %v", err)
	}
	if v := zero[0]["flag"].Int(); v != 0 {
		t.Fatalf("flag=0 read back as %d, want 0", v)
	}
}

// TestDateFuncReturnsYMD 验证 DATE(col) 在各驱动下读回为 YYYY-MM-DD。
func TestDateFuncReturnsYMD(t *testing.T) {
	db := newSemanticDB(t)
	ctx := context.Background()

	if _, err := db.Exec(ctx, "DELETE FROM semantic_probe"); err != nil {
		t.Fatalf("clean: %v", err)
	}
	ts := "2026-03-05 12:34:56"
	if _, err := db.Exec(ctx, "INSERT INTO semantic_probe (id, created_at) VALUES (?, ?)", 10, dbtest.TimeValue(t, ts)); err != nil {
		t.Fatalf("insert: %v", err)
	}

	rows, err := db.GetAll(ctx, "SELECT DATE(created_at) AS d FROM semantic_probe WHERE id = ?", 10)
	if err != nil {
		t.Fatalf("select date: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("want 1 row, got %d", len(rows))
	}
	got := rows[0]["d"].String()
	if got != "2026-03-05" {
		t.Fatalf("DATE() = %q on %s, want 2026-03-05", got, dbtest.DriverName())
	}
}
