// Command migrate 按文件名数字顺序执行 docs/db/ddl/*.sql，并把执行结果写入 schema_migration 台账。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/migrate --dry-run
//	go run ./hack/migrate --status
//	go run ./hack/migrate --dsn "mysql:root:root@tcp(127.0.0.1:3306)/recruit?charset=utf8mb4&parseTime=True"
//	go run ./hack/migrate --seed --dsn "..."   # 建表后追加 docs/db/seed/*.sql
//	go run ./hack/migrate --baseline --dsn "..." # 已有库：只登记台账，不执行 SQL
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
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	ledgerTable  = "schema_migration"
	dbTimeLayout = "2006-01-02 15:04:05"
)

const ledgerDDL = `CREATE TABLE IF NOT EXISTS schema_migration (
	version VARCHAR(191) PRIMARY KEY,
	checksum VARCHAR(64) NOT NULL,
	applied_at DATETIME NOT NULL,
	execution_ms INTEGER NOT NULL
)`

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
	dirFlag := flag.String("dir", "", "DDL 目录，默认自动查找 docs/db/ddl")
	dsnFlag := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	dryRun := flag.Bool("dry-run", false, "只打印将执行的文件，不连接数据库")
	seed := flag.Bool("seed", false, "建表后执行 docs/db/seed/*.sql 种子数据")
	statusOnly := flag.Bool("status", false, "只查询台账，不执行 SQL")
	baseline := flag.Bool("baseline", false, "把当前文件登记为已执行，不执行 SQL（已有库初始化台账）")
	flag.Parse()

	dir, err := resolveDir(*dirFlag)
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
	plan, err := buildPlan(dir, seedDir)
	if err != nil {
		fatal(err)
	}
	if len(plan) == 0 {
		fatal(fmt.Errorf("no .sql files under %s", dir))
	}

	if *dryRun {
		total := 0
		fmt.Printf("migration plan (%d files) from %s:\n", len(plan), dir)
		for _, item := range plan {
			total += len(item.Statements)
			fmt.Printf("  - %s (%d statements)\n", item.Version, len(item.Statements))
		}
		fmt.Printf("dry-run: %d files, %d statements; database not touched\n", len(plan), total)
		return
	}

	db, err := openDB(*dsnFlag)
	if err != nil {
		fatal(err)
	}
	ctx := context.Background()
	if err = ensureLedger(ctx, db); err != nil {
		fatal(fmt.Errorf("ensure %s: %w", ledgerTable, err))
	}
	records, err := loadRecords(ctx, db)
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
		if err = baselineAll(ctx, db, state.Pending); err != nil {
			fatal(err)
		}
		fmt.Printf("baseline done: %d files recorded, no SQL executed\n", len(state.Pending))
		return
	}

	for _, item := range state.Pending {
		fmt.Printf("executing %s ...\n", item.Version)
		if err = apply(ctx, db, item); err != nil {
			fatal(err)
		}
	}
	fmt.Printf("migration done: applied=%d skipped=%d drift=0\n", len(state.Pending), len(state.Applied))
}

func buildPlan(ddlDir, seedDir string) ([]migration, error) {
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
		plan = append(plan, item)
	}
	return plan, nil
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

func ensureLedger(ctx context.Context, db gdb.DB) error {
	_, err := db.Exec(ctx, ledgerDDL)
	return err
}

func loadRecords(ctx context.Context, db gdb.DB) (map[string]string, error) {
	rows, err := db.GetAll(ctx, "SELECT version, checksum FROM "+ledgerTable)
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

func apply(ctx context.Context, db gdb.DB, item migration) error {
	start := time.Now()
	for index, statement := range item.Statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s statement %d failed: %w", item.Version, index+1, err)
		}
	}
	_, err := db.Exec(ctx,
		"INSERT INTO "+ledgerTable+" (version, checksum, applied_at, execution_ms) VALUES (?, ?, ?, ?)",
		item.Version, item.Checksum, time.Now().UTC().Format(dbTimeLayout), time.Since(start).Milliseconds(),
	)
	return err
}

func baselineAll(ctx context.Context, db gdb.DB, items []migration) error {
	now := time.Now().UTC().Format(dbTimeLayout)
	for _, item := range items {
		if _, err := db.Exec(ctx, "DELETE FROM "+ledgerTable+" WHERE version = ?", item.Version); err != nil {
			return err
		}
		if _, err := db.Exec(ctx,
			"INSERT INTO "+ledgerTable+" (version, checksum, applied_at, execution_ms) VALUES (?, ?, ?, 0)",
			item.Version, item.Checksum, now,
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

func resolveDir(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	candidates := []string{
		filepath.Join("..", "docs", "db", "ddl"),
		filepath.Join("docs", "db", "ddl"),
		filepath.Join("..", "..", "docs", "db", "ddl"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("docs/db/ddl not found, pass --dir")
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

func openDB(dsn string) (gdb.DB, error) {
	if dsn == "" {
		return g.DB(), nil
	}
	node := gdb.ConfigNode{Link: dsn}
	switch {
	case strings.HasPrefix(dsn, "sqlite:"):
		node.Type = "sqlite"
	case strings.HasPrefix(dsn, "mysql:"):
		node.Type = "mysql"
	}
	return gdb.New(node)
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
