// Package dbtest 为测试提供 sqlite / MySQL / PostgreSQL 多驱动数据库。
//
// 默认行为：每个测试创建独立 sqlite 临时库。
// 设置 RECRUIT_TEST_DRIVER=mysql 且提供 RECRUIT_TEST_DSN 后，按测试包创建独立 database，
// 执行 docs/db/ddl 下的真实 MySQL DDL。
// 设置 RECRUIT_TEST_DRIVER=pgsql（或 postgres / kingbase）且提供 RECRUIT_TEST_DSN 后，
// 在同一 database 内按测试包创建独立 schema（search_path），执行 docs/db/ddl/pg 下的 PG DDL。
// 设置 RECRUIT_TEST_DRIVER=opengauss（或 gaussdb）且提供 RECRUIT_TEST_DSN 后，
// 按测试包创建独立 database（recruit_t_<hash>），执行 docs/db/ddl/opengauss 下的 OpenGauss DDL。
// 注：OpenGauss 下 gdb 的表字段查询会按表名跨 schema 关联 information_schema.columns，
// 多 schema 共享同名表时返回行数成倍增长且极慢，因此 OpenGauss 改用按测试包隔离 database。
// 设置 RECRUIT_TEST_DRIVER=dm（或 dameng）且提供 RECRUIT_TEST_DSN 后，
// 按测试包创建独立 schema，执行 docs/db/ddl/dm 下的 DM DDL。
// RECRUIT_TEST_DSN 既可用 gdb 的 link 格式，也可用 libpq 关键字式，见 dbcfg.NormalizeLink。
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

	"recruit/server/internal/dbcfg"
	_ "recruit/server/internal/dbcfg/dmdriver"
	_ "recruit/server/internal/dbcfg/opengaussdriver"
)

const driverEnv = "RECRUIT_TEST_DRIVER"
const dsnEnv = "RECRUIT_TEST_DSN"

var (
	schemasMu sync.Mutex
	schemas   = map[string]bool{}
)

// DriverName 返回当前测试使用的方言名称，别名收敛为 sqlite / mysql / pgsql / opengauss / dm。
func DriverName() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(driverEnv))) {
	case "", "sqlite", "sqlite3":
		return "sqlite"
	case "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees":
		return "pgsql"
	case "opengauss", "gaussdb":
		return "opengauss"
	case "dm", "dameng":
		return "dm"
	default:
		return strings.ToLower(strings.TrimSpace(os.Getenv(driverEnv)))
	}
}

// IsMySQL 报告当前测试是否运行在 MySQL 驱动上。
func IsMySQL() bool { return DriverName() == "mysql" }

// driverError 报告 RECRUIT_TEST_DRIVER 是否是受支持的方言。
// 未知驱动必须在入口显式失败，否则 DriverName 原样返回后
// NeedsSchema()=false，测试会在「表不存在」处给出误导性的失败点。
func driverError() error {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(driverEnv)))
	switch raw {
	case "", "sqlite", "sqlite3", "mysql", "tidb", "oceanbase",
		"pgsql", "postgres", "postgresql", "kingbase", "kingbasees", "opengauss", "gaussdb",
		"dm", "dameng":
		return nil
	default:
		return fmt.Errorf("%s=%q is not supported; use sqlite, mysql, pgsql, opengauss or dm", driverEnv, raw)
	}
}

// Open 返回当前测试使用的数据库连接。
func Open(t *testing.T) gdb.DB {
	t.Helper()
	if err := driverError(); err != nil {
		t.Fatalf("%v", err)
	}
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

	link := dbcfg.NormalizeLink(driver, strings.TrimSpace(os.Getenv(dsnEnv)))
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
	switch DriverName() {
	case "pgsql":
		// 查询 identity 列 + 单个 DO 块一次推进全部序列，实现与 hack/migrate 共用。
		if _, err := dbcfg.SyncIdentity(context.Background(), db); err != nil {
			t.Fatalf("sync identity sequences: %v", err)
		}
	case "opengauss":
		// OpenGauss 用 bigserial 序列实现自增（未启用 identity），按 nextval 默认值识别。
		if _, err := dbcfg.SyncOpenGaussIdentity(context.Background(), db); err != nil {
			t.Fatalf("sync opengauss sequences: %v", err)
		}
	case "dm":
		// DM 用序列默认值实现自增（显式写 id 时不会推进序列），播种后需重建序列。
		// 共享实现与 hack/migrate 的 DM 序列同步共用。
		if _, err := dbcfg.SyncDMIdentity(context.Background(), db); err != nil {
			t.Fatalf("sync dm sequences: %v", err)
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
	case "pgsql", "opengauss":
		stmt = fmt.Sprintf("ALTER TABLE %s RENAME TO %s", quoteIdent(from, driver), quoteIdent(to, driver))
	case "dm":
		stmt = fmt.Sprintf("ALTER TABLE %s RENAME TO %s", quoteIdent(from, driver), quoteIdent(to, driver))
	default:
		t.Fatalf("RenameTable not supported on %s", driver)
	}
	if _, err := db.Exec(ctx, stmt); err != nil {
		t.Fatalf("rename %s to %s: %v", from, to, err)
	}
}

// ApplySchema 执行测试自带的 sqlite DDL；非 sqlite 模式由真实 DDL 建表，直接跳过。
// 仅用于「临时库里缺少真实 DDL 已建好的结构」这一类补建场景。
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

// CreateTable 在任何驱动上都真正执行建表语句，供测试自建临时表。
//
// 与 ApplySchema 的区别：
//   - ApplySchema 只在 sqlite 下执行，语义是「给临时库补上真实 DDL 的结构」；
//     MySQL / PostgreSQL 已由 provision 执行真实 DDL 建好表，所以直接跳过。
//   - CreateTable 不做 NeedsSchema / 方言判断，语义是「测试自己建一张真实 DDL 里没有的临时表」。
//     因此调用方必须根据 dbtest.DriverName() 传入当前驱动可用的 DDL，
//     否则会在另一种驱动上因语法不兼容而失败。
func CreateTable(t *testing.T, db gdb.DB, statements ...string) {
	t.Helper()
	for i, stmt := range statements {
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("create table statement %d: %v", i+1, err)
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

// allowAnyDBEnv 显式放行非 _test 结尾的测试库（本地复用已有实例时使用）。
const allowAnyDBEnv = "RECRUIT_TEST_ALLOW_ANY_DB"

// provision 在真实库上重建隔离 schema/database。销毁动作不可逆，
// 因此先确认连接串指向测试库：
//   - PostgreSQL 会对整个 schema 执行 DROP SCHEMA ... CASCADE；
//   - MySQL 会 DROP/CREATE DATABASE。
//
// 默认要求 DSN 的库名以 _test 结尾；确需指向其它库时设置
// RECRUIT_TEST_ALLOW_ANY_DB=1 显式放行。
func provision(t *testing.T, link, schema, callerDir, driver string) {
	t.Helper()
	assertTestDatabase(t, link, driver)
	ctx := context.Background()
	admin, err := gdb.New(configNode(driver, link, ""))
	if err != nil {
		t.Fatalf("connect %s server: %v", driver, err)
	}
	defer admin.Close(ctx)

	if driver == "opengauss" {
		// OpenGauss 的隔离单位是 database + schema（见包注释）：每次重建 recruit_t_<hash> 库，
		// 库内只建一个同名 schema，避免 gdb 元数据查询受其它测试包同名表拖累。
		// 新库的 public schema 属主仍是 omm，重新建库无法直接建表，故使用自有 schema。
		q := schema
		if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+q); err != nil {
			t.Fatalf("drop database %s: %v", schema, err)
		}
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+q); err != nil {
			t.Fatalf("create database %s: %v", schema, err)
		}
		target, err := gdb.New(configNode(driver, link, schema))
		if err != nil {
			t.Fatalf("connect database %s: %v", schema, err)
		}
		if _, err := target.Exec(ctx, "CREATE SCHEMA "+quoteIdent(schema, driver)); err != nil {
			_ = target.Close(ctx)
			t.Fatalf("create schema %s: %v", schema, err)
		}
		_ = target.Close(ctx)
	} else {
		q := quoteIdent(schema, driver)
		if driver == "dm" {
			// DM 的 schema 必须用未加引号的大写标识符：DM 驱动连接时会按大写折叠
			// 未加引号的 schema 名（RECRUIT_T_XXX）；若这里创建的是带引号小写的
			// "recruit_t_xxx"，驱动折叠后找不到该模式。表/列仍是带引号小写。
			q = schema
		}
		dropSQL := "DROP SCHEMA IF EXISTS " + q
		if driver == "pgsql" || driver == "dm" {
			// 上一次运行残留的表/序列随 schema 一起删除，避免受依赖顺序影响。
			dropSQL += " CASCADE"
		}
		if _, err := admin.Exec(ctx, dropSQL); err != nil {
			t.Fatalf("drop schema %s: %v", schema, err)
		}
		createSQL := "CREATE SCHEMA " + q
		if driver == "dm" {
			user, err := admin.GetValue(ctx, "SELECT USER FROM DUAL")
			if err != nil {
				t.Fatalf("resolve dm user: %v", err)
			}
			createSQL += " AUTHORIZATION " + quoteIdent(user.String(), driver)
		}
		if _, err := admin.Exec(ctx, createSQL); err != nil {
			t.Fatalf("create schema %s: %v", schema, err)
		}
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

// assertTestDatabase 校验 link 里的库名以 _test 结尾，否则拒绝销毁。
func assertTestDatabase(t *testing.T, link, driver string) {
	t.Helper()
	if driver == "dm" {
		// DM 没有独立 database，实例内按 schema 隔离；provision 只删除
		// 由 schemaName() 生成的 recruit_t_* schema，不会碰连接串指向的 schema。
		return
	}
	if os.Getenv(allowAnyDBEnv) == "1" {
		return
	}
	database := databaseFromLink(link)
	if strings.HasSuffix(database, "_test") {
		return
	}
	t.Fatalf("refusing to drop/create on %s database %q: name does not end with _test; "+
		"set %s=1 to override", driver, database, allowAnyDBEnv)
}

// databaseFromLink 取 gdb link 的库名：`type:user:pass@tcp(host)/dbname?params`。
func databaseFromLink(link string) string {
	idx := strings.Index(link, ")/")
	if idx < 0 {
		return ""
	}
	rest := link[idx+2:]
	if q := strings.Index(rest, "?"); q >= 0 {
		rest = rest[:q]
	}
	return rest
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
	if driver == "dm" {
		if err := dbcfg.ResetDMSequences(ctx, db); err != nil {
			t.Fatalf("reset dm sequences: %v", err)
		}
	}
	if driver == "opengauss" {
		// OpenGauss 的 TRUNCATE 不支持 RESTART IDENTITY，需单独复位 bigserial 序列。
		if err := dbcfg.ResetOpenGaussSequences(ctx, db); err != nil {
			t.Fatalf("reset opengauss sequences: %v", err)
		}
	}
}

func schemaName(dir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.ToSlash(dir))))
	return "recruit_t_" + hex.EncodeToString(sum[:])[:12]
}

// ddlSubdir 返回各驱动对应的 DDL 目录（相对 docs/db）。
// PostgreSQL 目录名是 pg（与 gen_ddl.py / hack/migrate 保持一致）；
// OpenGauss 目录名是 opengauss；达梦目录名是 dm。
func ddlSubdir(driver string) string {
	switch driver {
	case "pgsql":
		return filepath.Join("ddl", "pg")
	case "opengauss":
		return filepath.Join("ddl", "opengauss")
	case "dm":
		return filepath.Join("ddl", "dm")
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
// （ConfigNode.Namespace）指向按测试包生成的 schema；
// OpenGauss 的隔离单位是 database，把 link 的库名换成按测试包生成的库名；
// DM 的隔离单位也是 schema，把 link 的 name 换成不带引号的 schema 名
// （驱动会把它折叠成大写，与 provision 创建的 RECRUIT_T_XXX 模式一致）。
func configNode(driver, link, schema string) gdb.ConfigNode {
	// 所有服务端驱动统一使用 UTC 作为驱动读写 time.Time 与会话时区的基准，
	// 与「timestamp 无时区列 + 全库统一存 UTC」的约定一致（docs/exec/PLAN-MULTI-DB.md §12.1）。
	// sqlite 走独立分支（本函数不用于 sqlite）。
	node := gdb.ConfigNode{Type: driver, Link: link, Timezone: "UTC"}
	switch driver {
	case "pgsql":
		node.Namespace = schema
	case "opengauss":
		if schema != "" {
			node.Link = withDatabase(link, schema)
			node.Namespace = schema
		}
	case "dm":
		if schema != "" {
			node.Link = withDatabase(link, schema)
		}
	default:
		node.Link = withDatabase(link, schema)
	}
	return node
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
	return dbcfg.QuoteIdent(driver, name)
}

func showTablesSQL(driver string) string {
	switch driver {
	case "mysql":
		return "SHOW TABLES"
	case "pgsql", "opengauss":
		return "SELECT tablename FROM pg_tables WHERE schemaname = current_schema() ORDER BY tablename"
	case "dm":
		return "SELECT table_name FROM all_tables WHERE owner = SYS_CONTEXT('USERENV','CURRENT_SCHEMA') AND table_name NOT LIKE '##%' ORDER BY table_name"
	default:
		return "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
	}
}

func existsSQL(driver, quotedTable string) string {
	if driver == "dm" {
		return "SELECT COUNT(*) FROM " + quotedTable + " WHERE ROWNUM = 1"
	}
	return "SELECT EXISTS(SELECT 1 FROM " + quotedTable + " LIMIT 1)"
}

func truncateSQL(driver, quotedTable string) string {
	switch driver {
	case "mysql":
		return "TRUNCATE TABLE " + quotedTable
	case "pgsql":
		return "TRUNCATE TABLE " + quotedTable + " RESTART IDENTITY CASCADE"
	case "opengauss":
		return "TRUNCATE TABLE " + quotedTable + " CASCADE"
	case "dm":
		return "TRUNCATE TABLE " + quotedTable
	default:
		return "DELETE FROM " + quotedTable
	}
}
