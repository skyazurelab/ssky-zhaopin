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

	"recruit/server/internal/purge"
)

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

	result, err := purge.JobPosts(context.Background(), db, time.Now().UTC(), purge.Options{
		Days:   *days,
		DryRun: *dryRun,
		Batch:  *batch,
	})
	if err != nil {
		fatal(err)
	}

	if *dryRun {
		fmt.Printf("dry-run: deletable=%d, skipped(has applications)=%d\n", result.Deleted, result.Skipped)
		return
	}
	fmt.Printf("purge done: deleted=%d, skipped(has applications)=%d\n", result.Deleted, result.Skipped)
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
