package dbtest_test

// B4 语义回归：tinyint(1) 布尔与 DATE() 在 MySQL / PostgreSQL / SQLite 三种驱动下的读回一致性。
//
// 背景：PG DDL 把 MySQL 的 tinyint(1) 映射为 smallint，datetime 映射为 timestamp，
// DATE(col) 在 PG/SQLite/MySQL 上返回类型不同（date / TEXT / date）。这些差异不能
// 泄漏到业务层，否则同一份代码在不同库下行为不一致。本文件在真实驱动下断言：
//
//  1. 写 0/1 读回仍是 0/1（不会因为 PG 的 smallint 或 bool 语义变成 true/false）；
//  2. DATE(col) 的字符串读回统一为 "YYYY-MM-DD"；
//  3. dialect.Like 的模糊匹配大小写不敏感（含 DM 的 LOWER(col) LIKE LOWER(?)）；
//  4. JSON 列写入→读回→Unmarshal 结构一致（MySQL JSON / PG JSONB / DM CLOB / SQLite TEXT）。
//
// 五种驱动（sqlite 默认 / RECRUIT_TEST_DRIVER=mysql / pgsql / opengauss / dm）由 CI 矩阵覆盖。

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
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
		// MySQL / PG / DM 模式由 dbtest 按 docs/db/ddl 建表；这里按方言引用标识符，
		// 避免 DM 把未加引号的表/列折叠成大写而与驱动返回的小写列名不一致。
		d := dialect.ForDB(db)
		stmt := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			%s BIGINT PRIMARY KEY,
			%s SMALLINT NOT NULL DEFAULT 0,
			%s TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`, d.Quote("semantic_probe"), d.Quote("id"), d.Quote("flag"), d.Quote("created_at"))
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("create semantic_probe: %v", err)
		}
	}
	return db
}

// TestTinyintFlagReadBack 验证 0/1 标志位在各驱动下读回为整数而不是布尔。
func semanticIdent(d dialect.Dialect, name string) string { return d.Quote(name) }

func TestTinyintFlagReadBack(t *testing.T) {
	db := newSemanticDB(t)
	ctx := context.Background()
	d := dialect.ForDB(db)
	table := semanticIdent(d, "semantic_probe")
	idCol := semanticIdent(d, "id")
	flagCol := semanticIdent(d, "flag")

	// 清空潜在残留
	if _, err := db.Exec(ctx, "DELETE FROM "+table); err != nil {
		t.Fatalf("clean: %v", err)
	}

	_, err := db.Exec(ctx, fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)", table, idCol, flagCol), 1, 1)
	if err != nil {
		t.Fatalf("insert flag=1: %v", err)
	}

	one, err := db.GetAll(ctx, fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?", flagCol, table, idCol), 1)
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

	_, err = db.Exec(ctx, fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)", table, idCol, flagCol), 2, 0)
	if err != nil {
		t.Fatalf("insert flag=0: %v", err)
	}
	zero, err := db.GetAll(ctx, fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?", flagCol, table, idCol), 2)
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
	d := dialect.ForDB(db)
	table := semanticIdent(d, "semantic_probe")
	idCol := semanticIdent(d, "id")
	createdCol := semanticIdent(d, "created_at")

	if _, err := db.Exec(ctx, "DELETE FROM "+table); err != nil {
		t.Fatalf("clean: %v", err)
	}
	ts := "2026-03-05 12:34:56"
	if _, err := db.Exec(ctx, fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)", table, idCol, createdCol), 10, dbtest.TimeValue(t, ts)); err != nil {
		t.Fatalf("insert: %v", err)
	}

	dateOf := d.DateOf(createdCol)
	rows, err := db.GetAll(ctx, fmt.Sprintf("SELECT %s AS %s FROM %s WHERE %s = ?", dateOf, d.Quote("d"), table, idCol), 10)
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

// newLikeProbeDB 建一张带文本列的探针表，用于验证 dialect.Like 的大小写语义。
func newLikeProbeDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	if dbtest.DriverName() == "sqlite" {
		dbtest.ApplySchema(t, db,
			`CREATE TABLE like_probe (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL DEFAULT ''
			)`,
		)
		return db
	}
	d := dialect.ForDB(db)
	stmt := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		%s BIGINT PRIMARY KEY,
		%s VARCHAR(200) NOT NULL DEFAULT ''
	)`, d.Quote("like_probe"), d.Quote("id"), d.Quote("title"))
	if _, err := db.Exec(context.Background(), stmt); err != nil {
		t.Fatalf("create like_probe: %v", err)
	}
	return db
}

// TestLikeCaseInsensitive 验证各驱动下 dialect.Like 对 ASCII 大小写不敏感。
// DM8 默认区分大小写，需经 LOWER(col) LIKE LOWER(?) 与 MySQL/PG/SQLite 对齐。
func TestLikeCaseInsensitive(t *testing.T) {
	db := newLikeProbeDB(t)
	ctx := context.Background()
	d := dialect.ForDB(db)
	table := d.Quote("like_probe")
	idCol := d.Quote("id")
	titleCol := d.Quote("title")

	if _, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM %s", table)); err != nil {
		t.Fatalf("clean: %v", err)
	}
	if _, err := db.Exec(ctx,
		fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)", table, idCol, titleCol),
		1, "Senior Go Engineer",
	); err != nil {
		t.Fatalf("insert: %v", err)
	}

	rows, err := db.GetAll(ctx,
		fmt.Sprintf("SELECT %s FROM %s WHERE %s", idCol, table, d.Like(titleCol)),
		"%go engineer%",
	)
	if err != nil {
		t.Fatalf("like query: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("LIKE case-insensitive on %s: want 1 row, got %d", dbtest.DriverName(), len(rows))
	}
}

// TestJSONWriteReadUnmarshal 验证 JSON 列在各驱动下写入、读回、Unmarshal 后结构一致。
// MySQL JSON 会保留/规范化对象，PG JSONB 会重排键并去重，DM 为 CLOB 原文、SQLite 为 TEXT；
// 业务代码只依赖整体 json.Marshal/Unmarshal，不依赖键顺序与存储格式。
func TestJSONWriteReadUnmarshal(t *testing.T) {
	db := dbtest.Open(t)
	if dbtest.DriverName() == "sqlite" {
		dbtest.ApplySchema(t, db,
			`CREATE TABLE json_probe (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				payload TEXT NOT NULL
			)`,
		)
	} else {
		d := dialect.ForDB(db)
		payloadType := "CLOB"
		switch dbtest.DriverName() {
		case "mysql":
			payloadType = "JSON"
		case "pgsql", "opengauss":
			payloadType = "JSONB"
		}
		stmt := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			%s BIGINT PRIMARY KEY,
			%s %s
		)`, d.Quote("json_probe"), d.Quote("id"), d.Quote("payload"), payloadType)
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("create json_probe: %v", err)
		}
	}

	ctx := context.Background()
	d := dialect.ForDB(db)
	table := d.Quote("json_probe")
	idCol := d.Quote("id")
	payloadCol := d.Quote("payload")

	if _, err := db.Exec(ctx, "DELETE FROM "+table); err != nil {
		t.Fatalf("clean: %v", err)
	}

	const rawPayload = `{"meta":{"b":"2","a":"1"},"count":3,"title":"Go 引擎","active":true,"tags":["go","backend"],"note":"line1\n\"quoted\""}`
	if _, err := db.Exec(ctx,
		fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)", table, idCol, payloadCol),
		1, rawPayload,
	); err != nil {
		t.Fatalf("insert json on %s: %v", dbtest.DriverName(), err)
	}

	rows, err := db.GetAll(ctx,
		fmt.Sprintf("SELECT %s AS %s FROM %s WHERE %s = ?", payloadCol, d.Quote("payload"), table, idCol),
		1,
	)
	if err != nil {
		t.Fatalf("select json on %s: %v", dbtest.DriverName(), err)
	}
	if len(rows) != 1 {
		t.Fatalf("want 1 row, got %d", len(rows))
	}
	stored := rows[0]["payload"].String()

	type jsonProbePayload struct {
		Title  string            `json:"title"`
		Tags   []string          `json:"tags"`
		Meta   map[string]string `json:"meta"`
		Active bool              `json:"active"`
		Count  int               `json:"count"`
		Note   string            `json:"note"`
	}
	var want, got jsonProbePayload
	if err := json.Unmarshal([]byte(rawPayload), &want); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	if err := json.Unmarshal([]byte(stored), &got); err != nil {
		t.Fatalf("unmarshal stored json on %s: %v (raw=%q)", dbtest.DriverName(), err, stored)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("json round trip mismatch on %s: got %+v, want %+v (raw=%q)", dbtest.DriverName(), got, want, stored)
	}
}

// TestSessionTimezoneUTC 验证服务端驱动的会话/读写时区固定为 UTC。
// 生产与 CI 的 DSN 均显式带时区参数，dbtest 也为非 sqlite 连接统一设置 Timezone=UTC。
func TestSessionTimezoneUTC(t *testing.T) {
	driver := dbtest.DriverName()
	if driver == "sqlite" {
		t.Skip("sqlite has no server session time zone")
	}
	db := dbtest.Open(t)
	if got := db.GetConfig().Timezone; got != "UTC" {
		t.Fatalf("config timezone = %q on %s, want UTC", got, driver)
	}

	ctx := context.Background()
	var query string
	switch driver {
	case "mysql":
		query = "SELECT @@session.time_zone AS tz"
	case "pgsql", "opengauss":
		query = "SHOW timezone"
	default:
		// DM 的会话时区由驱动通过 timeZone 偏移参数设置，连接配置已在上方断言。
		return
	}
	rows, err := db.GetAll(ctx, query)
	if err != nil {
		t.Fatalf("query session timezone: %v", err)
	}
	if len(rows) != 1 || len(rows[0]) != 1 {
		t.Fatalf("query session timezone: unexpected rows %v", rows)
	}
	var raw string
	for _, value := range rows[0] {
		raw = value.String()
	}
	got := strings.TrimSpace(raw)
	if driver == "mysql" {
		if got != "+00:00" {
			t.Fatalf("mysql session time_zone = %q, want +00:00", got)
		}
		return
	}
	if !strings.EqualFold(got, "UTC") && !strings.EqualFold(got, "Etc/UTC") {
		t.Fatalf("pgsql session timezone = %q, want UTC", got)
	}
}
