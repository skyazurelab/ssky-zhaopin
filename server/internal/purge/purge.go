// Package purge 提供软删数据物理清理能力。
//
// 当前只覆盖 `job` 表：删除 `deleted_at` 早于保留期且没有投递记录的职位。
// 有投递记录的职位不会被删除——`job_apply` 里没有职位快照，物理删除会让
// 企业端与候选人端的投递列表丢失职位信息。这类职位保留，由 `Result.Skipped`
// 暴露出来，供人工决定后续处理。
package purge

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
)

const dbTimeLayout = "2006-01-02 15:04:05"

// Result 是一次物理清理的汇总。
type Result struct {
	Deleted int `json:"deleted"`
	Skipped int `json:"skipped"`
}

// Options 控制清理行为。
type Options struct {
	Days   int
	DryRun bool
	Batch  int
}

// JobPosts 物理清理已软删超过保留期且无投递记录的职位。
//
// 当 `job` 表不存在 `deleted_at` 列时（DDL 未升级）直接返回零值，不报错；
// `DryRun` 为真时只统计不删除。
func JobPosts(ctx context.Context, db gdb.DB, now time.Time, opts Options) (Result, error) {
	if opts.Days <= 0 {
		opts.Days = 90
	}
	if opts.Batch <= 0 {
		opts.Batch = 200
	}
	fields, err := db.TableFields(ctx, "job")
	if err != nil {
		return Result{}, fmt.Errorf("read job fields: %w", err)
	}
	if _, ok := fields["deleted_at"]; !ok {
		return Result{}, nil
	}
	cutoff := now.UTC().AddDate(0, 0, -opts.Days).Format(dbTimeLayout)
	if opts.DryRun {
		ready, err := countReady(ctx, db, cutoff)
		if err != nil {
			return Result{}, err
		}
		skipped, err := countBlocked(ctx, db, cutoff)
		if err != nil {
			return Result{}, err
		}
		return Result{Deleted: ready, Skipped: skipped}, nil
	}
	var total int
	for {
		ids, err := selectBatch(ctx, db, cutoff, opts.Batch)
		if err != nil {
			return Result{}, err
		}
		if len(ids) == 0 {
			break
		}
		if _, err = db.Model("job").Unscoped().Ctx(ctx).WhereIn("id", ids).Delete(); err != nil {
			return Result{}, fmt.Errorf("delete batch: %w", err)
		}
		total += len(ids)
	}
	skipped, err := countBlocked(ctx, db, cutoff)
	if err != nil {
		return Result{}, err
	}
	return Result{Deleted: total, Skipped: skipped}, nil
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
