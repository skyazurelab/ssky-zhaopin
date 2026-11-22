// Command purge 物理清理软删除超过保留期的职位。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/purge --dry-run            # 只统计，不删除
//	go run ./hack/purge --days 90            # 删除 deleted_at 超过 90 天的职位
//	go run ./hack/purge --days 90 --dsn "mysql:root:root@tcp(127.0.0.1:3306)/recruit?charset=utf8mb4&parseTime=True"
//
// 有投递记录（job_apply）的职位不会被删除：投递记录里没有职位快照，
// 物理删除会让企业端与候选人端的投递列表丢失职位信息。这类职位保留，
// 由 skipped 计数暴露出来，供人工决定后续处理。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const dbTimeLayout = "2006-01-02 15:04:05"

func main() {
	days := flag.Int("days", 90, "软删保留天数")
	dryRun := flag.Bool("dry-run", false, "只统计，不删除")
	dsn := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	batch := flag.Int("batch", 200, "每批删除条数")
	flag.Parse()

	if *days <= 0 {
		fatal(errors.New("--days must be positive"))
	}

	db, err := openDB(*dsn)
	if err != nil {
		fatal(err)
	}
	ctx := context.Background()

	fields, err := db.TableFields(ctx, "job")
	if err != nil {
		fatal(fmt.Errorf("read job table fields: %w", err))
	}
	if _, ok := fields["deleted_at"]; !ok {
		fmt.Println("job.deleted_at 不存在（DDL 未升级），无需清理")
		return
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -*days).Format(dbTimeLayout)
	fmt.Printf("cutoff=%s (deleted_at < cutoff)\n", cutoff)

	if *dryRun {
		ready, err := countReady(ctx, db, cutoff)
		if err != nil {
			fatal(err)
		}
		skipped, err := countBlocked(ctx, db, cutoff)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("dry-run: deletable=%d, skipped(has applications)=%d\n", ready, skipped)
		return
	}

	deleted := 0
	for {
		ids, err := selectBatch(ctx, db, cutoff, *batch)
		if err != nil {
			fatal(err)
		}
		if len(ids) == 0 {
			break
		}
		if _, err = db.Model("job").Unscoped().Ctx(ctx).WhereIn("id", ids).Delete(); err != nil {
			fatal(fmt.Errorf("delete batch: %w", err))
		}
		deleted += len(ids)
		fmt.Printf("deleted %d (total %d)\n", len(ids), deleted)
	}

	skipped, err := countBlocked(ctx, db, cutoff)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("purge done: deleted=%d, skipped(has applications)=%d\n", deleted, skipped)
}

// selectBatch 取一批「已软删、超过保留期、且没有投递记录」的职位 ID。
func selectBatch(ctx context.Context, db gdb.DB, cutoff string, limit int) ([]int64, error) {
	var rows []struct {
		ID int64 `orm:"id"`
	}
	err := db.Model("job").Unscoped().Ctx(ctx).
		Fields("id").
		WhereNotNull("deleted_at").
		WhereLT("deleted_at", cutoff).
		WhereNotIn("id", db.Model("job_apply").Unscoped().Fields("job_id")).
		OrderAsc("id").
		Limit(limit).
		Scan(&rows)
	if err != nil {
		return nil, fmt.Errorf("select batch: %w", err)
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

func countReady(ctx context.Context, db gdb.DB, cutoff string) (int, error) {
	value, err := db.Model("job").Unscoped().Ctx(ctx).
		WhereNotNull("deleted_at").
		WhereLT("deleted_at", cutoff).
		WhereNotIn("id", db.Model("job_apply").Unscoped().Fields("job_id")).
		Count()
	if err != nil {
		return 0, fmt.Errorf("count deletable: %w", err)
	}
	return value, nil
}

func countBlocked(ctx context.Context, db gdb.DB, cutoff string) (int, error) {
	value, err := db.Model("job").Unscoped().Ctx(ctx).
		WhereNotNull("deleted_at").
		WhereLT("deleted_at", cutoff).
		WhereIn("id", db.Model("job_apply").Unscoped().Fields("job_id")).
		Count()
	if err != nil {
		return 0, fmt.Errorf("count skipped: %w", err)
	}
	return value, nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "purge:", err)
	os.Exit(1)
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
