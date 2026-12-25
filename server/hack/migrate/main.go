// Command migrate 按文件名数字顺序执行 docs/db/ddl/*.sql，并把执行结果写入 schema_migration 台账。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/migrate --dry-run
//	go run ./hack/migrate --status
//	go run ./hack/migrate --dsn "mysql:root:root@tcp(127.0.0.1:3306)/recruit?charset=utf8mb4&parseTime=True"
//	go run ./hack/migrate --seed --dsn "..."   # 建表后追加 docs/db/seed/*.sql
//	go run ./hack/migrate --baseline --dsn "..." # 已有库：只登记台账，不执行 SQL
//	go run ./hack/migrate --dsn "pgsql:host=... dbname=..."  # PostgreSQL / Kingbase
//	go run ./hack/migrate --dsn "opengauss:host=... dbname=..." # OpenGauss
//	go run ./hack/migrate --dsn "dm:SYSDBA:<pw>@tcp(127.0.0.1:5236)/SCHEMA?charset=utf8" # 达梦 DM8
//	go run ./hack/migrate --driver pgsql --dsn "..."          # 显式指定方言（DSN 前缀无法识别时）
//
// 方言选择：优先 --driver，其次从 DSN 前缀推断（mysql: / pgsql: / opengauss: / sqlite: / dm:）。
// pgsql 方言使用 docs/db/ddl/pg 下的 DDL；opengauss 方言使用 docs/db/ddl/opengauss 下的 DDL；
// dm 方言使用 docs/db/ddl/dm 下的 DDL；mysql / sqlite 使用 docs/db/ddl。DM 的 schema 需预先创建。
//
// 默认执行可重复：已登记且 checksum 未变化的文件跳过；checksum 变化视为漂移并中止，
// 避免生产库被静默改了定义。--dry-run 不连接数据库；--status 只读台账。
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dbcfg"
	_ "recruit/server/internal/dbcfg/dmdriver"
	_ "recruit/server/internal/dbcfg/opengaussdriver"
)

const (
	ledgerTable  = "schema_migration"
	dbTimeLayout = "2006-01-02 15:04:05"
)

// ledgerDDL 按方言返回台账建表语句。MySQL / SQLite 沿用原语句；PostgreSQL 用
// varchar + timestamp，避免 PG 下 DATETIME 类型不存在；DM 既没有 DATETIME 类型，
// 又要求与 DDL 策略一致的带双引号小写标识符，否则驱动返回的列名无法按小写取值。
func ledgerDDL(driver string) string {
	switch normalizeDriver(driver) {
	case "pgsql", "opengauss":
		return `CREATE TABLE IF NOT EXISTS schema_migration (
	version VARCHAR(191) PRIMARY KEY,
	checksum VARCHAR(64) NOT NULL,
	applied_at TIMESTAMP NOT NULL,
	execution_ms INTEGER NOT NULL
)`
	case "dm":
		return `CREATE TABLE IF NOT EXISTS "schema_migration" (
	"version" VARCHAR(191) PRIMARY KEY,
	"checksum" VARCHAR(64) NOT NULL,
	"applied_at" TIMESTAMP NOT NULL,
	"execution_ms" INTEGER NOT NULL
)`
	default:
		return `CREATE TABLE IF NOT EXISTS schema_migration (
	version VARCHAR(191) PRIMARY KEY,
	checksum VARCHAR(64) NOT NULL,
	applied_at DATETIME NOT NULL,
	execution_ms INTEGER NOT NULL
)`
	}
}

// ledgerIdent 按方言引用台账标识符。DM 的 DDL 策略是带双引号的小写标识符，
// 其余方言沿用原有的未加引号写法以保持 SQL 不变。
func ledgerIdent(driver, name string) string {
	if normalizeDriver(driver) == "dm" {
		return dbcfg.QuoteIdent("dm", name)
	}
	return name
}

// ledgerInsertSQL 生成台账插入语句；DM 下的表名与列名都带双引号小写。
func ledgerInsertSQL(driver string) string {
	return fmt.Sprintf("INSERT INTO %s (%s, %s, %s, %s) VALUES (?, ?, ?, ?)",
		ledgerIdent(driver, ledgerTable),
		ledgerIdent(driver, "version"),
		ledgerIdent(driver, "checksum"),
		ledgerIdent(driver, "applied_at"),
		ledgerIdent(driver, "execution_ms"),
	)
}

// normalizeDriver 把各种驱动别名收敛为 mysql / pgsql / opengauss / sqlite / dm。
func normalizeDriver(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees":
		return "pgsql"
	case "opengauss", "gaussdb":
		return "opengauss"
	case "sqlite", "sqlite3":
		return "sqlite"
	case "dm", "dameng", "dm8":
		return "dm"
	default:
		return name
	}
}

type migration struct {
	Version    string
	File       string
	Statements []string
	Checksum   string
}

type planStatus struct {
	Applied []migration
	Pending []migration
	Drift   []migration
}

func main() {
	dirFlag := flag.String("dir", "", "DDL 目录，默认按方言自动查找 docs/db/ddl、docs/db/ddl/pg、docs/db/ddl/opengauss 或 docs/db/ddl/dm")
	dsnFlag := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	driverFlag := flag.String("driver", "", "数据库方言（mysql/pgsql/opengauss/sqlite/dm，dm 支持别名 dameng/dm8）；留空则从 DSN 前缀推断")
	dryRun := flag.Bool("dry-run", false, "只打印将执行的文件，不连接数据库")
	seed := flag.Bool("seed", false, "建表后执行 docs/db/seed/*.sql 种子数据")
	statusOnly := flag.Bool("status", false, "只查询台账，不执行 SQL")
	baseline := flag.Bool("baseline", false, "把当前文件登记为已执行，不执行 SQL（已有库初始化台账）")
	flag.Parse()

	driver := normalizeDriver(*driverFlag)
	if driver == "" || *driverFlag == "" {
		driver = driverFromDSN(*dsnFlag)
	}

	dir, err := resolveDir(*dirFlag, driver)
	if err != nil {
		fatal(err)
	}
	var seedDir string
	if *seed {
		seedDir, err = resolveSeedDir()
		if err != nil {
			fatal(err)
		}
	}
	plan, err := buildPlan(dir, seedDir, driver)
	if err != nil {
		fatal(err)
	}
	if len(plan) == 0 {
		fatal(fmt.Errorf("no .sql files under %s", dir))
	}

	if *dryRun {
		total := 0
		fmt.Printf("migration plan (%d files) from %s [driver=%s target=%s]:\n",
			len(plan), dir, driver, connectionTarget(*dsnFlag, driver))
		for _, item := range plan {
			total += len(item.Statements)
			fmt.Printf("  - %s (%d statements)\n", item.Version, len(item.Statements))
		}
		fmt.Printf("dry-run: %d files, %d statements; database not touched\n", len(plan), total)
		return
	}

	db, err := openDB(*dsnFlag, driver)
	if err != nil {
		fatal(err)
	}
	ctx := context.Background()
	if err = ensureLedger(ctx, db, driver); err != nil {
		fatal(fmt.Errorf("ensure %s: %w", ledgerTable, err))
	}
	records, err := loadRecords(ctx, db, driver)
	if err != nil {
		fatal(fmt.Errorf("load %s: %w", ledgerTable, err))
	}
	state := classify(plan, records)

	if *statusOnly {
		printStatus(state, plan, records)
		if len(state.Pending) > 0 || len(state.Drift) > 0 {
			os.Exit(1)
		}
		return
	}
	if len(state.Drift) > 0 {
		printStatus(state, plan, records)
		fatal(errors.New("checksum drift detected; review the changed files before applying"))
	}

	if *baseline {
		if err = baselineAll(ctx, db, driver, state.Pending); err != nil {
			fatal(err)
		}
		fmt.Printf("baseline done: %d files recorded, no SQL executed\n", len(state.Pending))
		return
	}

	for _, item := range state.Pending {
		fmt.Printf("executing %s ...\n", item.Version)
		if err = apply(ctx, db, driver, item); err != nil {
			fatal(err)
		}
	}
	// PG 的 identity 序列与 DM 的 NEXTVAL 序列都不会因为显式 id 插入而推进
	// （MySQL 的 AUTO_INCREMENT 会），种子数据导入后必须补一次序列同步，
	// 否则线上第一条自增写入就撞主键。
	switch normalizeDriver(driver) {
	case "pgsql":
		synced, syncErr := dbcfg.SyncIdentity(ctx, db)
		if syncErr != nil {
			fatal(syncErr)
		}
		fmt.Printf("identity sequences synced: %d\n", synced)
	case "opengauss":
		synced, syncErr := dbcfg.SyncOpenGaussIdentity(ctx, db)
		if syncErr != nil {
			fatal(syncErr)
		}
		fmt.Printf("identity sequences synced: %d\n", synced)
	case "dm":
		synced, syncErr := dbcfg.SyncDMIdentity(ctx, db)
		if syncErr != nil {
			fatal(syncErr)
		}
		fmt.Printf("identity sequences synced: %d\n", synced)
	}
	fmt.Printf("migration done: applied=%d skipped=%d drift=0\n", len(state.Pending), len(state.Applied))
}

func buildPlan(ddlDir, seedDir, driver string) ([]migration, error) {
	files, err := sqlFiles(ddlDir)
	if err != nil {
		return nil, err
	}
	plan := make([]migration, 0, len(files))
	for _, file := range files {
		item, err := loadMigration(file, filepath.Base(file))
		if err != nil {
			return nil, err
		}
		plan = append(plan, item)
	}
	if seedDir == "" {
		return plan, nil
	}
	seedFiles, err := sqlFiles(seedDir)
	if err != nil {
		return nil, err
	}
	for _, file := range seedFiles {
		item, err := loadMigration(file, "seed/"+filepath.Base(file))
		if err != nil {
			return nil, err
		}
		// checksum 仍按原始文件计算；仅执行语句按目标方言适配，保证幂等判断稳定。
		for index, statement := range item.Statements {
			item.Statements[index] = adaptSeedStatement(driver, statement)
		}
		plan = append(plan, item)
	}
	return plan, nil
}

// adaptSeedStatement 把 docs/db/seed 下的种子 SQL 适配到目标方言。
// 种子文件按 MySQL 写法使用反引号标识符；MySQL 与 SQLite 接受反引号，保留原样，
// PostgreSQL / Kingbase / OpenGauss / DM 等其余方言用双引号标识符，
// 因此把反引号替换为双引号。
func adaptSeedStatement(driver, statement string) string {
	switch normalizeDriver(driver) {
	case "mysql", "sqlite":
		return statement
	default:
		return strings.ReplaceAll(statement, "`", `"`)
	}
}

func loadMigration(file, version string) (migration, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return migration{}, err
	}
	sum := sha256.Sum256(raw)
	return migration{
		Version:    version,
		File:       file,
		Statements: splitStatements(string(raw)),
		Checksum:   hex.EncodeToString(sum[:]),
	}, nil
}

func ensureLedger(ctx context.Context, db gdb.DB, driver string) error {
	_, err := db.Exec(ctx, ledgerDDL(driver))
	return err
}

func loadRecords(ctx context.Context, db gdb.DB, driver string) (map[string]string, error) {
	query := fmt.Sprintf("SELECT %s, %s FROM %s",
		ledgerIdent(driver, "version"),
		ledgerIdent(driver, "checksum"),
		ledgerIdent(driver, ledgerTable),
	)
	rows, err := db.GetAll(ctx, query)
	if err != nil {
		return nil, err
	}
	records := make(map[string]string, len(rows))
	for _, row := range rows {
		records[row["version"].String()] = row["checksum"].String()
	}
	return records, nil
}

func classify(plan []migration, records map[string]string) planStatus {
	var state planStatus
	for _, item := range plan {
		checksum, ok := records[item.Version]
		switch {
		case !ok:
			state.Pending = append(state.Pending, item)
		case checksum == item.Checksum:
			state.Applied = append(state.Applied, item)
		default:
			state.Drift = append(state.Drift, item)
		}
	}
	return state
}

func printStatus(state planStatus, plan []migration, records map[string]string) {
	fmt.Println("migration status:")
	known := make(map[string]struct{}, len(plan))
	for _, item := range plan {
		known[item.Version] = struct{}{}
		switch {
		case containsMigration(state.Applied, item.Version):
			fmt.Printf("  [applied] %s\n", item.Version)
		case containsMigration(state.Pending, item.Version):
			fmt.Printf("  [pending] %s\n", item.Version)
		case containsMigration(state.Drift, item.Version):
			fmt.Printf("  [drift]   %s (checksum changed)\n", item.Version)
		}
	}
	var unknown []string
	for version := range records {
		if _, ok := known[version]; !ok {
			unknown = append(unknown, version)
		}
	}
	sort.Strings(unknown)
	for _, version := range unknown {
		fmt.Printf("  [unknown] %s (recorded but file missing)\n", version)
	}
	fmt.Printf("applied=%d pending=%d drift=%d unknown=%d\n",
		len(state.Applied), len(state.Pending), len(state.Drift), len(unknown))
}

func containsMigration(items []migration, version string) bool {
	for _, item := range items {
		if item.Version == version {
			return true
		}
	}
	return false
}

func apply(ctx context.Context, db gdb.DB, driver string, item migration) error {
	start := time.Now()
	for index, statement := range item.Statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s statement %d failed: %w", item.Version, index+1, err)
		}
	}
	_, err := db.Exec(ctx, ledgerInsertSQL(driver),
		item.Version, item.Checksum, time.Now().UTC().Format(dbTimeLayout), time.Since(start).Milliseconds(),
	)
	return err
}

func baselineAll(ctx context.Context, db gdb.DB, driver string, items []migration) error {
	now := time.Now().UTC().Format(dbTimeLayout)
	deleteSQL := fmt.Sprintf("DELETE FROM %s WHERE %s = ?",
		ledgerIdent(driver, ledgerTable), ledgerIdent(driver, "version"))
	for _, item := range items {
		if _, err := db.Exec(ctx, deleteSQL, item.Version); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, ledgerInsertSQL(driver),
			item.Version, item.Checksum, now, 0,
		); err != nil {
			return err
		}
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "migrate:", err)
	os.Exit(1)
}

// ddlSubdir 返回各驱动对应的 DDL 子目录（相对 docs/db）。
// PostgreSQL 目录名是 pg，OpenGauss 目录名是 opengauss，达梦目录名是 dm；mysql / sqlite 直接使用 ddl。
func ddlSubdir(driver string) string {
	switch normalizeDriver(driver) {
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

func resolveDir(explicit, driver string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	subdir := filepath.Join("docs", "db", ddlSubdir(driver))
	candidates := []string{
		filepath.Join("..", subdir),
		subdir,
		filepath.Join("..", "..", subdir),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%s not found, pass --dir", filepath.ToSlash(subdir))
}

func resolveSeedDir() (string, error) {
	candidates := []string{
		filepath.Join("..", "docs", "db", "seed"),
		filepath.Join("docs", "db", "seed"),
		filepath.Join("..", "..", "docs", "db", "seed"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("docs/db/seed not found")
}

func sqlFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".sql") {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Slice(files, func(i, j int) bool {
		left, right := filepath.Base(files[i]), filepath.Base(files[j])
		leftNum, leftOK := numericPrefix(left)
		rightNum, rightOK := numericPrefix(right)
		if leftOK && rightOK && leftNum != rightNum {
			return leftNum < rightNum
		}
		return left < right
	})
	return files, nil
}

func numericPrefix(name string) (int, bool) {
	end := 0
	for end < len(name) && name[end] >= '0' && name[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	value, err := strconv.Atoi(name[:end])
	return value, err == nil
}

// errDSNRequired 表示非 MySQL 方言必须显式给出 --dsn。
//
// DDL 目录按 --driver 选择，而连接在 --dsn 为空时回落到 manifest 的
// database.default（默认 MySQL）。若不拦截，`--driver pgsql` 会把 PG DDL
// 打进默认 MySQL 库，因此这里只允许 MySQL 使用 manifest 默认连接。
var errDSNRequired = errors.New("--dsn is required when --driver is not mysql")

func openDB(dsn, driver string) (gdb.DB, error) {
	driver = normalizeDriver(driver)
	if dsn == "" {
		if driver != "mysql" {
			return nil, fmt.Errorf("%w (driver=%s); pass --dsn or omit --driver to use manifest database.default", errDSNRequired, driver)
		}
		return g.DB(), nil
	}
	// --dsn 允许 libpq 关键字式（pgsql:host=... dbname=...），gdb 只认 link 格式。
	node := gdb.ConfigNode{Link: dbcfg.NormalizeLink(driver, dsn), Type: driver}
	if driver != "sqlite" {
		// 与测试夹具保持一致：迁移连接按 UTC 解释/写入 time.Time，并固定会话时区。
		node.Timezone = "UTC"
	}
	return gdb.New(node)
}

// connectionTarget 返回 dry-run 输出中的实际连接目标。
// --dsn 为空时使用的是 manifest 的 database.default；否则打印归一化后的
// link，并把密码替换为 ***，避免日志泄漏凭据。
func connectionTarget(dsn, driver string) string {
	if strings.TrimSpace(dsn) == "" {
		return "manifest database.default"
	}
	return maskLinkPassword(dbcfg.NormalizeLink(driver, dsn))
}

// maskLinkPassword 把 gdb link 中 `type:user:password@` 的密码段替换为 ***。
// 不是 gdb link 形态时原样返回（例如无法识别的 DSN）。
func maskLinkPassword(link string) string {
	at := strings.Index(link, "@")
	if at < 0 {
		return link
	}
	head := link[:at]
	firstColon := strings.Index(head, ":")
	if firstColon < 0 {
		return link
	}
	secondColon := strings.Index(head[firstColon+1:], ":")
	if secondColon < 0 {
		return link
	}
	secondColon += firstColon + 1
	return head[:secondColon+1] + "***" + link[at:]
}

// driverFromDSN 从连接串前缀推断方言，例如 "pgsql:host=..." / "mysql:..." /
// "sqlite::@file(...)" / "dm:SYSDBA:...@tcp(...)/SCHEMA?charset=utf8"。
// 无法识别时回退 mysql（与既有默认一致）。
func driverFromDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	idx := strings.Index(dsn, ":")
	if idx <= 0 {
		return "mysql"
	}
	return normalizeDriver(dsn[:idx])
}

// splitStatements 按分号拆分 SQL，跳过字符串与注释中的分号。
func splitStatements(script string) []string {
	var (
		statements   []string
		current      strings.Builder
		quote        byte
		lineComment  bool
		blockComment bool
	)
	for i := 0; i < len(script); i++ {
		c := script[i]

		if lineComment {
			if c == '\n' {
				lineComment = false
				current.WriteByte(c)
			}
			continue
		}
		if blockComment {
			if c == '*' && i+1 < len(script) && script[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if quote != 0 {
			current.WriteByte(c)
			if c == '\\' && i+1 < len(script) {
				i++
				current.WriteByte(script[i])
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}

		switch {
		case c == '-' && i+1 < len(script) && script[i+1] == '-':
			lineComment = true
			i++
		case c == '#':
			lineComment = true
		case c == '/' && i+1 < len(script) && script[i+1] == '*':
			blockComment = true
			i++
		case c == '\'' || c == '"' || c == '`':
			quote = c
			current.WriteByte(c)
		case c == ';':
			if statement := strings.TrimSpace(current.String()); statement != "" {
				statements = append(statements, statement)
			}
			current.Reset()
		default:
			current.WriteByte(c)
		}
	}
	if statement := strings.TrimSpace(current.String()); statement != "" {
		statements = append(statements, statement)
	}
	return statements
}
