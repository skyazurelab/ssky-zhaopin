// Package dbtest 为测试提供 sqlite / MySQL 双驱动数据库。
//
// 默认行为与历史一致：每个测试创建独立 sqlite 临时库。
// 设置 RECRUIT_TEST_DRIVER=mysql 且提供 RECRUIT_TEST_MYSQL_DSN 后，
// 按测试包创建独立 schema，执行 docs/db/ddl 下的真实 MySQL DDL，
// 并在每个测试开始前清空全部表，保证用例之间互不影响。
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
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

const (
	driverEnv = "RECRUIT_TEST_DRIVER"
	dsnEnv    = "RECRUIT_TEST_MYSQL_DSN"
	collation = "utf8mb4_0900_ai_ci"
)

var (
	schemasMu sync.Mutex
	schemas   = map[string]bool{}
)

// IsMySQL 报告当前测试是否运行在 MySQL 驱动上。
func IsMySQL() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(driverEnv)), "mysql")
}

// Open 返回当前测试使用的数据库连接。sqlite 使用临时文件，MySQL 使用包级 schema。
func Open(t *testing.T) gdb.DB {
	t.Helper()

	if !IsMySQL() {
		path := filepath.Join(t.TempDir(), "test.db")
		db, err := gdb.New(gdb.ConfigNode{
			Type: "sqlite",
			Link: fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(path)),
		})
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		t.Cleanup(func() { _ = db.Close(context.Background()) })
		return db
	}

	link := strings.TrimSpace(os.Getenv(dsnEnv))
	if link == "" {
		t.Fatalf("%s is required when %s=mysql", dsnEnv, driverEnv)
	}
	if !strings.HasPrefix(link, "mysql:") {
		link = "mysql:" + link
	}
	link = ensureParam(link, "multiStatements", "true")
	link = ensureParam(link, "parseTime", "true")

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
		provision(t, link, schema, callerDir)
		schemasMu.Lock()
		schemas[schema] = true
		schemasMu.Unlock()
	}

	db, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: withDatabase(link, schema)})
	if err != nil {
		t.Fatalf("open mysql schema %s: %v", schema, err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	truncateAll(t, db)
	return db
}

// ApplySchema 执行测试自带的 sqlite DDL；MySQL 模式由真实 DDL 建表，直接跳过。
func ApplySchema(t *testing.T, db gdb.DB, statements ...string) {
	t.Helper()
	if IsMySQL() {
		return
	}
	for i, stmt := range statements {
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("apply schema statement %d: %v", i+1, err)
		}
	}
}

// TimeValue 把测试里的时间字符串转成当前驱动可写入的值。
// sqlite 列是 TEXT，保留原字符串；MySQL 列是 DATETIME，必须传 time.Time。
func TimeValue(t *testing.T, value string) any {
	t.Helper()
	if !IsMySQL() {
		return value
	}
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return parsed
		}
	}
	return value
}

func provision(t *testing.T, link, schema, callerDir string) {
	t.Helper()
	ctx := context.Background()

	admin, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: withDatabase(link, "")})
	if err != nil {
		t.Fatalf("connect mysql server: %v", err)
	}
	defer admin.Close(ctx)

	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS `"+schema+"`"); err != nil {
		t.Fatalf("drop schema %s: %v", schema, err)
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE `"+schema+"` CHARACTER SET utf8mb4 COLLATE "+collation); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}

	db, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: withDatabase(link, schema)})
	if err != nil {
		t.Fatalf("connect schema %s: %v", schema, err)
	}
	defer db.Close(ctx)

	ddlDir, err := findDDLDir(callerDir)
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
	rows, err := db.GetAll(ctx, "SHOW TABLES")
	if err != nil {
		t.Fatalf("show tables: %v", err)
	}
	for _, row := range rows {
		for _, value := range row {
			name := value.String()
			if name == "" {
				continue
			}
			// TRUNCATE 是 DDL，空表也执行会明显拖慢用例。先探测是否有行，
			// 只清空有数据的表；被 TRUNCATE 过的表自增值已回到 1。
			nonEmpty, err := db.GetValue(ctx, "SELECT EXISTS(SELECT 1 FROM `"+name+"` LIMIT 1)")
			if err != nil {
				t.Fatalf("probe %s: %v", name, err)
			}
			if nonEmpty.Int() == 0 {
				continue
			}
			if _, err := db.Exec(ctx, "TRUNCATE TABLE `"+name+"`"); err != nil {
				t.Fatalf("truncate %s: %v", name, err)
			}
		}
	}
}

func schemaName(dir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.ToSlash(dir))))
	return "recruit_t_" + hex.EncodeToString(sum[:])[:12]
}

func findDDLDir(start string) (string, error) {
	dir := start
	for i := 0; i < 10; i++ {
		candidate := filepath.Join(dir, "docs", "db", "ddl")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("docs/db/ddl not found from %s", start)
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

func ensureParam(link, key, value string) string {
	if strings.Contains(link, key+"=") {
		return link
	}
	sep := "?"
	if strings.Contains(link, "?") {
		sep = "&"
	}
	return link + sep + key + "=" + value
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
