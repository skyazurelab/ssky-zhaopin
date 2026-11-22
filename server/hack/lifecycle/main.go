// Command lifecycle 手动或由外部调度器推进租户订阅状态。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/lifecycle --dry-run
//	go run ./hack/lifecycle --phase subscriptions --dsn "mysql:..."
//	go run ./hack/lifecycle --phase archive --now 2026-11-22T02:00:00Z
//
// 进程内定时任务由 lifecycle.enabled 控制；本命令用于运维补跑与演练。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/lifecycle"
	tenantstore "recruit/server/internal/repository/tenant"
)

func main() {
	dsnFlag := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	nowFlag := flag.String("now", "", "推进基准时间（RFC3339），默认当前 UTC 时间")
	dryRun := flag.Bool("dry-run", false, "只打印将要推进的租户，不写库")
	batch := flag.Int("batch", 200, "每批处理的租户数")
	phase := flag.String("phase", "all", "执行阶段：all / subscriptions / archive")
	flag.Parse()

	now := time.Now().UTC()
	if strings.TrimSpace(*nowFlag) != "" {
		parsed, err := time.Parse(time.RFC3339, *nowFlag)
		if err != nil {
			fatal(fmt.Errorf("parse --now: %w", err))
		}
		now = parsed.UTC()
	}

	db, err := openDB(*dsnFlag)
	if err != nil {
		fatal(err)
	}
	// 命令进程独占数据库句柄；lifecycle 内部的仓储统一从这里取连接。
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	ctx := context.Background()
	opts := lifecycle.Options{DryRun: *dryRun, BatchSize: *batch}

	var result lifecycle.Result
	switch strings.ToLower(strings.TrimSpace(*phase)) {
	case "", "all":
		result, err = lifecycle.AdvanceTenants(ctx, now, opts)
	case "subscriptions", "subs":
		result, err = lifecycle.AdvanceSubscriptions(ctx, now, opts)
	case "archive":
		result, err = lifecycle.ArchiveTenants(ctx, now, opts)
	default:
		fatal(fmt.Errorf("unknown --phase %q", *phase))
	}
	if err != nil {
		fatal(err)
	}

	printChanges("to_grace", result.ToGrace)
	printChanges("to_frozen", result.ToFrozen)
	printChanges("archived", result.Archived)
	fmt.Printf("tenant lifecycle: now=%s dry_run=%v to_grace=%d to_frozen=%d archived=%d\n",
		now.Format(time.RFC3339), *dryRun, len(result.ToGrace), len(result.ToFrozen), len(result.Archived))
}

func printChanges(label string, items []lifecycle.Change) {
	for _, item := range items {
		extra := ""
		if item.GraceUntil != "" {
			extra = ", grace_until=" + item.GraceUntil
		}
		fmt.Printf("  [%s] %s (%s -> %s%s)\n", label, item.Code, item.From, item.To, extra)
	}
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

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lifecycle:", err)
	os.Exit(1)
}
