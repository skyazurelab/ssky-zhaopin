// Package lifecycle 负责按时间推进租户订阅状态：
//
//	active --到期--> grace --宽限期满--> frozen
//	注销满 90 天（deleted_at）--> archived
//
// 状态推进只做单向变更，不做回退；续费恢复 active 由支付/订阅流程负责。
// 所有更新都带源状态条件，多实例并发执行时只有一方生效。
package lifecycle

import (
	"context"
	"fmt"
	"time"

	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	repo "recruit/server/internal/repository/platform"
)

const (
	// GraceDays 是 ADR-001 规定的只读宽限期。
	GraceDays = 15
	// ArchiveAfterDays 是 ADR-002 规定的注销归档等待期。
	ArchiveAfterDays = 90

	defaultBatchSize = 200
	dbLayout         = "2006-01-02 15:04:05"
)

// Change 描述一次租户状态推进。
type Change struct {
	TenantID   int64  `json:"tenant_id"`
	Code       string `json:"code"`
	From       string `json:"from"`
	To         string `json:"to"`
	GraceUntil string `json:"grace_until,omitempty"`
}

// Result 是单次推进的汇总。
type Result struct {
	DryRun   bool     `json:"dry_run"`
	ToGrace  []Change `json:"to_grace"`
	ToFrozen []Change `json:"to_frozen"`
	Archived []Change `json:"archived"`
}

// Changed 返回实际发生（或 dry-run 将要发生）的变更总数。
func (r Result) Changed() int {
	return len(r.ToGrace) + len(r.ToFrozen) + len(r.Archived)
}

// Add 合并另一次推进结果。
func (r *Result) Add(other Result) {
	r.ToGrace = append(r.ToGrace, other.ToGrace...)
	r.ToFrozen = append(r.ToFrozen, other.ToFrozen...)
	r.Archived = append(r.Archived, other.Archived...)
}

// Options 控制推进行为。
type Options struct {
	DryRun    bool
	BatchSize int
}

// AdvanceTenants 推进所有到期、宽限期满与注销满 90 天的租户（全部阶段）。
func AdvanceTenants(ctx context.Context, now time.Time, opts Options) (Result, error) {
	result, err := AdvanceSubscriptions(ctx, now, opts)
	if err != nil {
		return result, err
	}
	archived, err := ArchiveTenants(ctx, now, opts)
	if err != nil {
		return result, err
	}
	result.Add(archived)
	return result, nil
}

// AdvanceSubscriptions 只推进订阅状态：active -> grace -> frozen。
func AdvanceSubscriptions(ctx context.Context, now time.Time, opts Options) (Result, error) {
	now = now.UTC()
	batch := normalizeBatch(opts.BatchSize)
	result := Result{DryRun: opts.DryRun}

	if err := advance(ctx, now, batch, opts.DryRun, &result.ToGrace, consts.TenantStatusGrace,
		func(after int64, limit int) ([]repo.TenantLifecycleRow, error) {
			return repo.ListActiveExpiredTenants(ctx, formatDB(now), after, limit)
		}); err != nil {
		return result, err
	}

	if err := advance(ctx, now, batch, opts.DryRun, &result.ToFrozen, consts.TenantStatusFrozen,
		func(after int64, limit int) ([]repo.TenantLifecycleRow, error) {
			cutoff := formatDB(now.AddDate(0, 0, -GraceDays))
			return repo.ListGraceExpiredTenants(ctx, formatDB(now), cutoff, after, limit)
		}); err != nil {
		return result, err
	}

	return result, nil
}

// ArchiveTenants 只推进归档：注销（deleted_at）满 90 天 -> archived。
func ArchiveTenants(ctx context.Context, now time.Time, opts Options) (Result, error) {
	now = now.UTC()
	batch := normalizeBatch(opts.BatchSize)
	result := Result{DryRun: opts.DryRun}
	if err := advance(ctx, now, batch, opts.DryRun, &result.Archived, consts.TenantStatusArchived,
		func(after int64, limit int) ([]repo.TenantLifecycleRow, error) {
			cutoff := formatDB(now.AddDate(0, 0, -ArchiveAfterDays))
			return repo.ListTenantsDeletedBefore(ctx, cutoff, after, limit)
		}); err != nil {
		return result, err
	}
	return result, nil
}

func normalizeBatch(value int) int {
	if value <= 0 {
		return defaultBatchSize
	}
	return value
}

func advance(
	ctx context.Context,
	now time.Time,
	batch int,
	dryRun bool,
	out *[]Change,
	target string,
	list func(after int64, limit int) ([]repo.TenantLifecycleRow, error),
) error {
	var after int64
	for {
		rows, err := list(after, batch)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			after = row.ID
			next, graceUntil := decide(row, now)
			if next != target {
				continue
			}
			change := Change{
				TenantID: row.ID,
				Code:     row.Code,
				From:     row.Status,
				To:       next,
			}
			if graceUntil != nil {
				change.GraceUntil = *graceUntil
			}
			if !dryRun {
				changed, err := repo.AdvanceTenantLifecycle(ctx, row.ID, row.Status, next, graceUntil)
				if err != nil {
					return fmt.Errorf("advance tenant %s: %w", row.Code, err)
				}
				if !changed {
					continue
				}
				metrics.IncTenantTransition(row.Status, next)
			}
			*out = append(*out, change)
		}
		if len(rows) < batch {
			return nil
		}
	}
}

// decide 是纯函数：给定租户时间字段，返回下一个状态与新的宽限截止时间。
func decide(row repo.TenantLifecycleRow, now time.Time) (string, *string) {
	if row.Status == consts.TenantStatusArchived {
		return "", nil
	}
	if deletedAt := parseDBTime(row.DeletedAt); deletedAt != nil {
		if !deletedAt.After(now.AddDate(0, 0, -ArchiveAfterDays)) {
			return consts.TenantStatusArchived, nil
		}
		// 注销未满 90 天：冻结状态由注销流程决定，不再推进订阅状态。
		return "", nil
	}
	if row.Status == consts.TenantStatusDisabled {
		// disabled 是平台商务/合规决定，定时任务不得覆盖。
		return "", nil
	}

	expiresAt := parseDBTime(row.ExpiresAt)
	graceUntil := parseDBTime(row.GraceUntil)

	switch row.Status {
	case "", consts.TenantStatusActive:
		if expiresAt == nil || expiresAt.After(now) {
			return "", nil
		}
		until := expiresAt.AddDate(0, 0, GraceDays)
		if graceUntil != nil && graceUntil.After(until) {
			until = *graceUntil
		}
		value := formatDB(until)
		return consts.TenantStatusGrace, &value
	case consts.TenantStatusGrace:
		effective := graceUntil
		if effective == nil && expiresAt != nil {
			value := expiresAt.AddDate(0, 0, GraceDays)
			effective = &value
		}
		if effective == nil || effective.After(now) {
			return "", nil
		}
		return consts.TenantStatusFrozen, nil
	default:
		return "", nil
	}
}

func parseDBTime(raw *string) *time.Time {
	if raw == nil {
		return nil
	}
	value := *raw
	if value == "" {
		return nil
	}
	for _, layout := range []string{dbLayout, time.RFC3339, "2006-01-02T15:04:05"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			utc := parsed.UTC()
			return &utc
		}
	}
	return nil
}

func formatDB(t time.Time) string {
	return t.UTC().Format(dbLayout)
}
