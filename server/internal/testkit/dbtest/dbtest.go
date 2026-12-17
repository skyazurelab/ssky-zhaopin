// Package dbtest 为测试提供 sqlite / MySQL / PostgreSQL 多驱动数据库。
//
// 默认行为：每个测试创建独立 sqlite 临时库。
// 设置 RECRUIT_TEST_DRIVER=mysql 且提供 RECRUIT_TEST_DSN 后，按测试包创建独立 database，
// 执行 docs/db/ddl 下的真实 MySQL DDL。
// 设置 RECRUIT_TEST_DRIVER=pgsql（或 postgres / kingbase / opengauss）且提供 RECRUIT_TEST_DSN 后，
// 在同一 database 内按测试包创建独立 schema（search_path），执行 docs/db/ddl/pg 下的 PG DDL。
// RECRUIT_TEST_DSN 既可用 gdb 的 link 格式，也可用 libpq 关键字式，见 normalizeLink。
package dbtest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

const driverEnv = "RECRUIT_TEST_DRIVER"
const dsnEnv = "RECRUIT_TEST_DSN"

var (
	schemasMu sync.Mutex
	schemas   = map[string]bool{}
)

// DriverName 返回当前测试使用的方言名称，别名收敛为 sqlite / mysql / pgsql。
func DriverName() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(driverEnv))) {
	case "", "sqlite", "sqlite3":
		return "sqlite"
	case "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees", "opengauss", "gaussdb":
		return "pgsql"
	default:
		return strings.ToLower(strings.TrimSpace(os.Getenv(driverEnv)))
	}
}

// IsMySQL 报告当前测试是否运行在 MySQL 驱动上。
func IsMySQL() bool { return DriverName() == "mysql" }

// Open 返回当前测试使用的数据库连接。
func Open(t *testing.T) gdb.DB {
	t.Helper()
	driver := DriverName()

	if driver == "sqlite" {
		path := filepath.Join(t.TempDir(), "test.db")
		db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(path))})
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		t.Cleanup(func() { _ = db.Close(context.Background()) })
		return db
	}

	link := normalizeLink(driver, strings.TrimSpace(os.Getenv(dsnEnv)))
	if link == "" {
		t.Fatalf("%s is required when %s is set to %s", dsnEnv, driverEnv, driver)
	}

	_, file, _, ok := runtime.Caller(1)
	if !ok {
		t.Fatal("dbtest: cannot resolve caller")
	}
	callerDir := filepath.Dir(file)
	schema := schemaName(callerDir)

	schemasMu.Lock()
	provisioned := schemas[schema]
	schemasMu.Unlock()
	if !provisioned {
		provision(t, link, schema, callerDir, driver)
		schemasMu.Lock()
		schemas[schema] = true
		schemasMu.Unlock()
	}

	db, err := gdb.New(configNode(driver, link, schema))
	if err != nil {
		t.Fatalf("open %s schema %s: %v", driver, schema, err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	truncateAll(t, db)
	return db
}

// NeedsSchema 报告测试是否需要在连接上自建表结构。
// sqlite 每个测试一个临时库，必须自建；MySQL / PostgreSQL 由真实 DDL 建好。
func NeedsSchema() bool { return DriverName() == "sqlite" }

// SyncIdentity 把当前库各表的 identity 序列推进到 MAX(id) 之后。
//
// MySQL 的 AUTO_INCREMENT 在显式写入 id 时会把计数器推到 max(id)+1；
// PostgreSQL 的 identity 序列不会。于是用显式 id 播种夹具后，紧随其后的
// 自增插入会从 1 开始并撞上主键：
//
//	pq: duplicate key value violates unique constraint "agreement_pkey"
//
// 凡是用显式 id 播种的用例，播种结束后调用一次即可（sqlite / MySQL 为空操作）。
func SyncIdentity(t *testing.T, db gdb.DB) {
	t.Helper()
	if DriverName() != "pgsql" {
		return
	}
	ctx := context.Background()
	rows, err := db.GetAll(ctx, `SELECT table_name, column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND is_identity = 'YES'
		ORDER BY table_name, column_name`)
	if err != nil {
		t.Fatalf("list identity columns: %v", err)
	}
	for _, row := range rows {
		table := row["table_name"].String()
		column := row["column_name"].String()
		// setval(seq, n, false)：下一次 nextval 返回 n，即 MAX(id)+1；空表从 1 开始。
		stmt := fmt.Sprintf(
			`SELECT setval(pg_get_serial_sequence(%s, '%s'), COALESCE(MAX(%s), 0) + 1, false) FROM %s`,
			quoteLiteral(quoteIdent(table, "pgsql")), column, quoteIdent(column, "pgsql"), quoteIdent(table, "pgsql"),
		)
		if _, err = db.Exec(ctx, stmt); err != nil {
			t.Fatalf("sync identity %s.%s: %v", table, column, err)
		}
	}
}

// RenameTable 把表 from 改名为 to，用于「让某张表不可用」的负向用例。
// MySQL 用 RENAME TABLE，PostgreSQL 用 ALTER TABLE ... RENAME TO。
func RenameTable(t *testing.T, db gdb.DB, from, to string) {
	t.Helper()
	ctx := context.Background()
	driver := db.GetConfig().Type
	var stmt string
	switch driver {
	case "mysql":
		stmt = fmt.Sprintf("RENAME TABLE %s TO %s", quoteIdent(from, driver), quoteIdent(to, driver))
	case "pgsql":
		stmt = fmt.Sprintf("ALTER TABLE %s RENAME TO %s", quoteIdent(from, driver), quoteIdent(to, driver))
	default:
		t.Fatalf("RenameTable not supported on %s", driver)
	}
	if _, err := db.Exec(ctx, stmt); err != nil {
		t.Fatalf("rename %s to %s: %v", from, to, err)
	}
}

// ApplySchema 执行测试自带的 sqlite DDL；非 sqlite 模式由真实 DDL 建表，直接跳过。
func ApplySchema(t *testing.T, db gdb.DB, statements ...string) {
	t.Helper()
	if DriverName() != "sqlite" {
		return
	}
	for i, stmt := range statements {
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("apply schema statement %d: %v", i+1, err)
		}
	}
}

// TimeValue 把测试里的时间字符串转成当前驱动可写入的值。
func TimeValue(t *testing.T, value string) any {
	t.Helper()
	if DriverName() == "sqlite" {
		return value
	}
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return parsed
		}
	}
	return value
}

func provision(t *testing.T, link, schema, callerDir, driver string) {
	t.Helper()
	ctx := context.Background()
	admin, err := gdb.New(configNode(driver, link, ""))
	if err != nil {
		t.Fatalf("connect %s server: %v", driver, err)
	}
	defer admin.Close(ctx)

	q := quoteIdent(schema, driver)
	dropSQL := "DROP SCHEMA IF EXISTS " + q
	if driver == "pgsql" {
		// 上一次运行残留的表/序列随 schema 一起删除，避免受依赖顺序影响。
		dropSQL += " CASCADE"
	}
	if _, err := admin.Exec(ctx, dropSQL); err != nil {
		t.Fatalf("drop schema %s: %v", schema, err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+q); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}

	db, err := gdb.New(configNode(driver, link, schema))
	if err != nil {
		t.Fatalf("connect schema %s: %v", schema, err)
	}
	defer db.Close(ctx)

	ddlDir, err := findDDLDir(callerDir, driver)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(ddlDir)
	if err != nil {
		t.Fatalf("read ddl dir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(ddlDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, stmt := range splitSQL(string(raw)) {
			if _, err := db.Exec(ctx, stmt); err != nil {
				t.Fatalf("apply %s statement %d: %v", name, i+1, err)
			}
		}
	}
}

func truncateAll(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	driver := db.GetConfig().Type
	showSQL := showTablesSQL(driver)
	rows, err := db.GetAll(ctx, showSQL)
	if err != nil {
		t.Fatalf("show tables: %v", err)
	}
	for _, row := range rows {
		for _, value := range row {
			name := value.String()
			if name == "" {
				continue
			}
			quoted := quoteIdent(name, driver)
			existsSQL := existsSQL(driver, quoted)
			nonEmpty, err := db.GetValue(ctx, existsSQL)
			if err != nil {
				t.Fatalf("probe %s: %v", name, err)
			}
			if nonEmpty.Int() == 0 {
				continue
			}
			truncSQL := truncateSQL(driver, quoted)
			if _, err := db.Exec(ctx, truncSQL); err != nil {
				t.Fatalf("truncate %s: %v", name, err)
			}
		}
	}
}

func schemaName(dir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.ToSlash(dir))))
	return "recruit_t_" + hex.EncodeToString(sum[:])[:12]
}

// ddlSubdir 返回各驱动对应的 DDL 目录（相对 docs/db）。
// PostgreSQL 目录名是 pg（与 gen_ddl.py / hack/migrate 保持一致）。
func ddlSubdir(driver string) string {
	switch driver {
	case "pgsql":
		return filepath.Join("ddl", "pg")
	default:
		return "ddl"
	}
}

func findDDLDir(start string, driver string) (string, error) {
	dir := start
	subdir := ddlSubdir(driver)
	for i := 0; i < 10; i++ {
		candidate := filepath.Join(dir, "docs", "db", subdir)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("%s not found from %s", filepath.Join("docs", "db", subdir), start)
}

// configNode 按驱动构造连接配置。
//
// MySQL 的隔离单位是 database，直接换 link 里的 dbname；
// PostgreSQL 的隔离单位是 schema，保持 DSN 指定的 database，用 search_path
// （ConfigNode.Namespace）指向按测试包生成的 schema。
func configNode(driver, link, schema string) gdb.ConfigNode {
	if driver == "pgsql" {
		return gdb.ConfigNode{Type: driver, Link: link, Namespace: schema}
	}
	return gdb.ConfigNode{Type: driver, Link: withDatabase(link, schema)}
}

// normalizeLink 把 libpq 关键字式 DSN 转成 gdb 要求的 link 格式。
//
// gdb 只接受 type:username:password@protocol(host:port)/dbname?param1=value1，
// 而 psql / pgx 文档里常见的是关键字式：
//
//	pgsql:host=127.0.0.1 port=5432 user=recruit password=recruit dbname=recruit_test sslmode=disable
//	→ pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable
//
// 已经是 gdb 格式（含 "@"）的 link 原样返回；其余无法识别的也原样返回，
// 由 gdb 报出明确错误，避免在这里吞掉配置问题。
func normalizeLink(driver, link string) string {
	link = strings.TrimSpace(link)
	prefix := strings.ToLower(driver) + ":"
	if link == "" || !strings.HasPrefix(strings.ToLower(link), prefix) {
		return link
	}
	body := link[len(prefix):]
	// 关键字式一定以 "key=value" 开头；gdb 格式是 "user:pass@protocol(host)/db"。
	// 用首 token 判断，避免密码里带 @ 或 ( 时误判。
	first := body
	if i := strings.IndexAny(body, " \t"); i >= 0 {
		first = body[:i]
	}
	eq := strings.Index(first, "=")
	if eq <= 0 || strings.ContainsAny(first[:eq], ":@()") {
		return link
	}

	var (
		values = make(map[string]string, 8)
		extras []string
	)
	for _, field := range strings.Fields(body) {
		idx := strings.Index(field, "=")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(field[:idx])
		value := strings.Trim(field[idx+1:], `'"`)
		if isLinkCoreKey(key) {
			values[key] = value
			continue
		}
		extras = append(extras, key+"="+value)
	}

	host := firstNonEmpty(values["host"], values["hostaddr"], "127.0.0.1")
	if port := values["port"]; port != "" {
		host += ":" + port
	}
	normalized := fmt.Sprintf(
		"%s:%s:%s@tcp(%s)/%s",
		driver,
		firstNonEmpty(values["user"], values["username"]),
		firstNonEmpty(values["password"], values["pass"]),
		host,
		firstNonEmpty(values["dbname"], values["database"]),
	)
	if len(extras) > 0 {
		normalized += "?" + strings.Join(extras, "&")
	}
	return normalized
}

func isLinkCoreKey(key string) bool {
	switch key {
	case "user", "username", "password", "pass", "host", "hostaddr", "port", "dbname", "database":
		return true
	default:
		return false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func withDatabase(link, database string) string {
	idx := strings.Index(link, ")/")
	if idx < 0 {
		return link
	}
	head := link[:idx+2]
	rest := link[idx+2:]
	query := ""
	if q := strings.Index(rest, "?"); q >= 0 {
		query = rest[q:]
	}
	return head + database + query
}

func splitSQL(raw string) []string {
	var out []string
	var builder strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			stmt := strings.TrimSpace(builder.String())
			stmt = strings.TrimSuffix(stmt, ";")
			if stmt != "" {
				out = append(out, stmt)
			}
			builder.Reset()
		}
	}
	if stmt := strings.TrimSpace(builder.String()); stmt != "" {
		out = append(out, stmt)
	}
	return out
}

func quoteIdent(name, driver string) string {
	switch driver {
	case "mysql":
		return "`" + name + "`"
	default:
		return `"` + name + `"`
	}
}

// quoteLiteral 把标识符转成 SQL 字符串字面量，供 pg_get_serial_sequence 之类的
// 文本参数使用（例："agreement" → '"agreement"'）。
func quoteLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func showTablesSQL(driver string) string {
	switch driver {
	case "mysql":
		return "SHOW TABLES"
	case "pgsql":
		return "SELECT tablename FROM pg_tables WHERE schemaname = current_schema() ORDER BY tablename"
	default:
		return "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
	}
}

func existsSQL(driver, quotedTable string) string {
	return "SELECT EXISTS(SELECT 1 FROM " + quotedTable + " LIMIT 1)"
}

func truncateSQL(driver, quotedTable string) string {
	switch driver {
	case "mysql":
		return "TRUNCATE TABLE " + quotedTable
	case "pgsql":
		return "TRUNCATE TABLE " + quotedTable + " RESTART IDENTITY CASCADE"
	default:
		return "DELETE FROM " + quotedTable
	}
}
