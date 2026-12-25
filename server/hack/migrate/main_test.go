package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestSQLFilesSortedByNumericPrefix(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"003_tenant.sql", "001_platform.sql", "002_global.sql", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := sqlFiles(dir)
	if err != nil {
		t.Fatalf("sqlFiles: %v", err)
	}
	var names []string
	for _, file := range files {
		names = append(names, filepath.Base(file))
	}
	want := []string{"001_platform.sql", "002_global.sql", "003_tenant.sql"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("order = %v, want %v", names, want)
	}
}

func TestSplitStatements(t *testing.T) {
	script := `
-- leading comment with ; semicolon
CREATE TABLE a (id int);
/* block ; comment */
INSERT INTO a VALUES ('x;y');
INSERT INTO a VALUES ("a;b");
UPDATE a SET id = 2;
`
	statements := splitStatements(script)
	if len(statements) != 4 {
		t.Fatalf("statements = %d (%v), want 4", len(statements), statements)
	}
	if statements[0] != "CREATE TABLE a (id int)" {
		t.Fatalf("first statement = %q", statements[0])
	}
	if statements[1] != "INSERT INTO a VALUES ('x;y')" {
		t.Fatalf("second statement = %q", statements[1])
	}
	if statements[2] != `INSERT INTO a VALUES ("a;b")` {
		t.Fatalf("third statement = %q", statements[2])
	}
	if statements[3] != "UPDATE a SET id = 2" {
		t.Fatalf("fourth statement = %q", statements[3])
	}
}

func TestSplitStatementsKeepsTrailingStatement(t *testing.T) {
	statements := splitStatements("SELECT 1")
	if len(statements) != 1 || statements[0] != "SELECT 1" {
		t.Fatalf("statements = %v", statements)
	}
}

func setupMigrationDB(t *testing.T) gdb.DB {
	t.Helper()
	node := gdb.ConfigNode{
		Type: "sqlite",
		Link: "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "migrate.db")) + ")",
	}
	db, err := gdb.New(node)
	if err != nil {
		t.Fatalf("new sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	return db
}

func writeMigration(t *testing.T, dir, name, sql string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(sql), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestApplyWritesLedgerAndSkipsOnSecondRun(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "001_a.sql", "CREATE TABLE a (id INTEGER PRIMARY KEY);")
	writeMigration(t, dir, "002_b.sql", "CREATE TABLE b (id INTEGER PRIMARY KEY);")
	plan, err := buildPlan(dir, "", "sqlite")
	if err != nil {
		t.Fatalf("buildPlan: %v", err)
	}
	if len(plan) != 2 {
		t.Fatalf("plan = %d, want 2", len(plan))
	}

	db := setupMigrationDB(t)
	ctx := context.Background()
	if err = ensureLedger(ctx, db, "sqlite"); err != nil {
		t.Fatalf("ensureLedger: %v", err)
	}
	records, err := loadRecords(ctx, db, "sqlite")
	if err != nil {
		t.Fatalf("loadRecords: %v", err)
	}
	state := classify(plan, records)
	if len(state.Pending) != 2 || len(state.Applied) != 0 || len(state.Drift) != 0 {
		t.Fatalf("initial state = %+v", state)
	}
	for _, item := range state.Pending {
		if err = apply(ctx, db, "sqlite", item); err != nil {
			t.Fatalf("apply %s: %v", item.Version, err)
		}
	}

	records, err = loadRecords(ctx, db, "sqlite")
	if err != nil {
		t.Fatalf("loadRecords after apply: %v", err)
	}
	state = classify(plan, records)
	if len(state.Applied) != 2 || len(state.Pending) != 0 || len(state.Drift) != 0 {
		t.Fatalf("state after apply = %+v", state)
	}
	if _, err = db.GetOne(ctx, "SELECT id FROM a"); err != nil {
		t.Fatalf("table a should exist: %v", err)
	}
	if _, err = db.GetOne(ctx, "SELECT id FROM b"); err != nil {
		t.Fatalf("table b should exist: %v", err)
	}
}

func TestChecksumDriftIsDetected(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "001_a.sql", "CREATE TABLE a (id INTEGER PRIMARY KEY);")
	plan, err := buildPlan(dir, "", "sqlite")
	if err != nil {
		t.Fatalf("buildPlan: %v", err)
	}

	db := setupMigrationDB(t)
	ctx := context.Background()
	if err = ensureLedger(ctx, db, "sqlite"); err != nil {
		t.Fatalf("ensureLedger: %v", err)
	}
	if err = apply(ctx, db, "sqlite", plan[0]); err != nil {
		t.Fatalf("apply: %v", err)
	}

	writeMigration(t, dir, "001_a.sql", "CREATE TABLE a (id INTEGER PRIMARY KEY, name TEXT);")
	changed, err := buildPlan(dir, "", "sqlite")
	if err != nil {
		t.Fatalf("buildPlan changed: %v", err)
	}
	records, err := loadRecords(ctx, db, "sqlite")
	if err != nil {
		t.Fatalf("loadRecords: %v", err)
	}
	state := classify(changed, records)
	if len(state.Drift) != 1 || state.Drift[0].Version != "001_a.sql" {
		t.Fatalf("state = %+v, want one drift", state)
	}
}

func TestBaselineRecordsWithoutExecutingSQL(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "001_a.sql", "CREATE TABLE a (id INTEGER PRIMARY KEY);")
	plan, err := buildPlan(dir, "", "sqlite")
	if err != nil {
		t.Fatalf("buildPlan: %v", err)
	}

	db := setupMigrationDB(t)
	ctx := context.Background()
	if err = ensureLedger(ctx, db, "sqlite"); err != nil {
		t.Fatalf("ensureLedger: %v", err)
	}
	if err = baselineAll(ctx, db, "sqlite", plan); err != nil {
		t.Fatalf("baselineAll: %v", err)
	}
	if _, err = db.GetOne(ctx, "SELECT id FROM a"); err == nil {
		t.Fatal("baseline must not execute migration SQL")
	}
	records, err := loadRecords(ctx, db, "sqlite")
	if err != nil {
		t.Fatalf("loadRecords: %v", err)
	}
	if len(records) != 1 || records["001_a.sql"] != plan[0].Checksum {
		t.Fatalf("records = %+v", records)
	}
}

func TestDriverFromDSN(t *testing.T) {
	cases := map[string]string{
		"mysql:root:pw@tcp(127.0.0.1:3306)/recruit":                       "mysql",
		"pgsql:host=127.0.0.1 port=5432 user=r password=p dbname=recruit": "pgsql",
		"postgres:host=x":                  "pgsql",
		"kingbase:host=x":                  "pgsql",
		"opengauss:host=x":                 "opengauss",
		"sqlite::@file(./data/recruit.db)": "sqlite",
		"dm:SYSDBA:pw@tcp(127.0.0.1:5236)/SCHEMA?charset=utf8": "dm",
		"dameng:SYSDBA:pw@tcp(127.0.0.1:5236)/SCHEMA":          "dm",
		"DM8:SYSDBA:pw@tcp(127.0.0.1:5236)/SCHEMA":             "dm",
		"tidb:root:pw@tcp(h:4000)/db":                          "mysql",
		"unrecognized:whatever":                                "unrecognized",
		"":                                                     "mysql",
	}
	for dsn, want := range cases {
		if got := driverFromDSN(dsn); got != want {
			t.Errorf("driverFromDSN(%q) = %q, want %q", dsn, got, want)
		}
	}
}

func TestLedgerDDLByDriver(t *testing.T) {
	for _, driver := range []string{"pgsql", "opengauss"} {
		if ddl := ledgerDDL(driver); !strings.Contains(ddl, "TIMESTAMP") || strings.Contains(ddl, "DATETIME") {
			t.Fatalf("%s ledger DDL should use TIMESTAMP, got:\n%s", driver, ddl)
		}
	}
	for _, driver := range []string{"mysql", "sqlite"} {
		if ddl := ledgerDDL(driver); !strings.Contains(ddl, "DATETIME") {
			t.Fatalf("%s ledger DDL should use DATETIME, got:\n%s", driver, ddl)
		}
	}
	dmDDL := ledgerDDL("dm")
	if !strings.Contains(dmDDL, "TIMESTAMP") || strings.Contains(dmDDL, "DATETIME") {
		t.Fatalf("dm ledger DDL should use TIMESTAMP, got:\n%s", dmDDL)
	}
	for _, quoted := range []string{`"schema_migration"`, `"version"`, `"checksum"`, `"applied_at"`, `"execution_ms"`} {
		if !strings.Contains(dmDDL, quoted) {
			t.Fatalf("dm ledger DDL should quote %s, got:\n%s", quoted, dmDDL)
		}
	}
}

func TestNormalizeDriver(t *testing.T) {
	cases := map[string]string{
		"": "mysql", "MySQL": "mysql", "tidb": "mysql", "oceanbase": "mysql",
		"pgsql": "pgsql", "postgresql": "pgsql", "kingbasees": "pgsql",
		"opengauss": "opengauss", "gaussdb": "opengauss",
		"sqlite3": "sqlite",
		"dm":      "dm", "DM": "dm", "dameng": "dm", "Dameng": "dm", "dm8": "dm", "DM8": "dm",
	}
	for in, want := range cases {
		if got := normalizeDriver(in); got != want {
			t.Errorf("normalizeDriver(%q) = %q, want %q", in, got, want)
		}
	}
}

// 非 MySQL 方言在未传 --dsn 时不能回落到 manifest 的默认连接，
// 否则会把 PG / SQLite / DM 的 DDL 打进默认 MySQL 库。
func TestOpenDBRejectsNonMySQLWithoutDSN(t *testing.T) {
	for _, driver := range []string{"pgsql", "postgres", "kingbase", "opengauss", "sqlite", "dm", "dameng", "dm8"} {
		t.Run(driver, func(t *testing.T) {
			if _, err := openDB("", driver); !errors.Is(err, errDSNRequired) {
				t.Fatalf("openDB(%q) error = %v, want errDSNRequired", driver, err)
			}
		})
	}
}

func TestConnectionTarget(t *testing.T) {
	if got := connectionTarget("", "mysql"); got != "manifest database.default" {
		t.Fatalf("empty dsn target = %q", got)
	}
	target := connectionTarget(
		"pgsql:host=127.0.0.1 port=5432 user=recruit password=secret dbname=recruit_test sslmode=disable",
		"pgsql",
	)
	if strings.Contains(target, "secret") {
		t.Fatalf("target leaks password: %q", target)
	}
	for _, want := range []string{"127.0.0.1:5432", "recruit_test", "sslmode=disable", "***"} {
		if !strings.Contains(target, want) {
			t.Fatalf("target = %q, want to contain %q", target, want)
		}
	}
	dmTarget := connectionTarget(
		"dm:SYSDBA:secret@tcp(127.0.0.1:5236)/SCHEMA?charset=utf8",
		"dm",
	)
	if strings.Contains(dmTarget, "secret") {
		t.Fatalf("dm target leaks password: %q", dmTarget)
	}
	for _, want := range []string{"127.0.0.1:5236", "SCHEMA", "charset=utf8", "***"} {
		if !strings.Contains(dmTarget, want) {
			t.Fatalf("dm target = %q, want to contain %q", dmTarget, want)
		}
	}
}

func TestMaskLinkPassword(t *testing.T) {
	cases := map[string]string{
		"pgsql:recruit:secret@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable": "pgsql:recruit:***@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable",
		"dm:SYSDBA:secret@tcp(127.0.0.1:5236)/SCHEMA?charset=utf8":              "dm:SYSDBA:***@tcp(127.0.0.1:5236)/SCHEMA?charset=utf8",
		"pgsql:garbage": "pgsql:garbage",
		"":              "",
	}
	for in, want := range cases {
		if got := maskLinkPassword(in); got != want {
			t.Errorf("maskLinkPassword(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDDLSubdir(t *testing.T) {
	cases := map[string]string{
		"mysql":     "ddl",
		"sqlite":    "ddl",
		"pgsql":     filepath.Join("ddl", "pg"),
		"opengauss": filepath.Join("ddl", "opengauss"),
		"gaussdb":   filepath.Join("ddl", "opengauss"),
		"dm":        filepath.Join("ddl", "dm"),
		"DM8":       filepath.Join("ddl", "dm"),
	}
	for driver, want := range cases {
		if got := ddlSubdir(driver); got != want {
			t.Errorf("ddlSubdir(%q) = %q, want %q", driver, got, want)
		}
	}
}

func TestAdaptSeedStatement(t *testing.T) {
	stmt := "INSERT INTO `region` (`code`,`name`) VALUES ('110000','北京市')"
	wantQuoted := `INSERT INTO "region" ("code","name") VALUES ('110000','北京市')`
	for _, driver := range []string{"dm", "pgsql", "kingbase", "opengauss"} {
		if got := adaptSeedStatement(driver, stmt); got != wantQuoted {
			t.Fatalf("adaptSeedStatement(%s) = %q, want %q", driver, got, wantQuoted)
		}
	}
	for _, driver := range []string{"mysql", "sqlite"} {
		if got := adaptSeedStatement(driver, stmt); got != stmt {
			t.Fatalf("adaptSeedStatement(%s) = %q, want unchanged", driver, got)
		}
	}
}
