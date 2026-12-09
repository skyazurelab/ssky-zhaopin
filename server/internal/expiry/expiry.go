// Package expiry 把到期未续费的套餐订阅落库为 expired。
//
// `company_package_order` 过去只按 `end_at` 推导过期：列表筛选与配额判定各自
// 拼一遍条件，报表直接按 `status` 汇总时会把过期订阅算成生效中。这里把过期
// 状态物化，推导逻辑保留作为兜底：任务未开启或刚到期、还没跑到任务时，记录
// 依然按 `end_at` 判定。
package expiry

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	tableName     = "company_package_order"
	statusActive  = "active"
	statusExpired = "expired"
	dbTimeLayout  = "2006-01-02 15:04:05"
)

// Result 是一次过期落库的汇总。
type Result struct {
	Expired int  `json:"expired"`
	DryRun  bool `json:"dry_run"`
}

// Options 控制落库行为。
type Options struct {
	// DryRun 只统计不写库。
	DryRun bool
	// Batch 每批处理的行数，默认 200。
	Batch int
}

// Subscriptions 把已过期但仍为 active 的套餐订阅置为 expired。
//
// 判定口径与配额、订阅列表保持一致：`status='active'` 且 `end_at <= now`。
// `end_at` 为空表示长期有效，不参与过期。
func Subscriptions(ctx context.Context, db gdb.DB, now time.Time, opts Options) (Result, error) {
	if opts.Batch <= 0 {
		opts.Batch = 200
	}
	fields, err := db.TableFields(ctx, tableName)
	if err != nil {
		return Result{}, fmt.Errorf("read %s fields: %w", tableName, err)
	}
	for _, column := range []string{"status", "end_at", "updated_at"} {
		if _, ok := fields[column]; !ok {
			// DDL 尚未升级，保持旧行为，由读取方按 end_at 推导。
			return Result{}, nil
		}
	}

	nowStr := now.UTC().Format(dbTimeLayout)
	if opts.DryRun {
		count, err := countDue(ctx, db, nowStr)
		if err != nil {
			return Result{}, err
		}
		return Result{Expired: count, DryRun: true}, nil
	}

	var total int
	for {
		ids, err := selectBatch(ctx, db, nowStr, opts.Batch)
		if err != nil {
			return Result{}, err
		}
		if len(ids) == 0 {
			break
		}
		affected, err := expireBatch(ctx, db, ids, nowStr)
		if err != nil {
			return Result{}, err
		}
		if affected == 0 {
			break
		}
		total += affected
	}
	return Result{Expired: total}, nil
}

func dueModel(ctx context.Context, db gdb.DB, now string) *gdb.Model {
	return db.Model(tableName).Unscoped().Ctx(ctx).
		Where("status", statusActive).
		WhereNotNull("end_at").
		Where("end_at <= ?", now)
}

func countDue(ctx context.Context, db gdb.DB, now string) (int, error) {
	count, err := dueModel(ctx, db, now).Count()
	if err != nil {
		return 0, fmt.Errorf("count due subscriptions: %w", err)
	}
	return count, nil
}

func selectBatch(ctx context.Context, db gdb.DB, now string, limit int) ([]int64, error) {
	var rows []struct {
		ID int64 `orm:"id"`
	}
	err := dueModel(ctx, db, now).
		Fields("id").
		OrderAsc("id").
		Limit(limit).
		Scan(&rows)
	if err != nil {
		return nil, fmt.Errorf("select due subscriptions: %w", err)
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

func expireBatch(ctx context.Context, db gdb.DB, ids []int64, now string) (int, error) {
	result, err := db.Model(tableName).Unscoped().Ctx(ctx).
		Data(g.Map{"status": statusExpired, "updated_at": now}).
		WhereIn("id", ids).
		Where("status", statusActive).
		Update()
	if err != nil {
		return 0, fmt.Errorf("expire subscriptions: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("expire subscriptions affected: %w", err)
	}
	return int(affected), nil
}
