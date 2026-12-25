// Package quota 负责企业套餐配额的读取与原子扣减。
//
// 配额口径以 company_package_order 快照为准：job_post / job_refresh / resume_view
// 的 limit=0 表示不限，boost 的 limit=0 表示无赠送；企业没有有效套餐时
// 按历史兼容处理为不限制，不做扣减。
// 扣减使用条件更新（used < limit），多实例并发下不会超卖。
package quota

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/metrics"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// Kind 是套餐配额资源类型。
type Kind string

const (
	JobPost    Kind = "job_post"
	JobRefresh Kind = "job_refresh"
	ResumeView Kind = "resume_view"
	Boost      Kind = "boost"
)

// ErrExhausted 表示套餐存在但额度已经用完。
var ErrExhausted = errors.New("package quota exhausted")

type columns struct {
	Limit         string
	Used          string
	ZeroUnlimited bool
}

var columnMap = map[Kind]columns{
	JobPost:    {Limit: "job_post_limit", Used: "job_post_used", ZeroUnlimited: true},
	JobRefresh: {Limit: "job_refresh_limit", Used: "job_refresh_used", ZeroUnlimited: true},
	ResumeView: {Limit: "resume_view_limit", Used: "resume_view_used", ZeroUnlimited: true},
	// 置顶赠送次数 0 表示不包含赠送，用尽后回落到单次付费，不按“0=不限”处理。
	Boost: {Limit: "boost_limit", Used: "boost_used"},
}

const table = "company_package_order"

// Decision 是一次配额检查/扣减的结果。
type Decision struct {
	Managed   bool
	Allowed   bool
	Limit     int
	Used      int
	Remaining *int
}

func decision(cols columns, limit, used int) Decision {
	result := Decision{Managed: true, Allowed: true, Limit: limit, Used: used}
	if !cols.ZeroUnlimited && limit == 0 {
		zero := 0
		result.Allowed = false
		result.Remaining = &zero
		return result
	}
	if limit > 0 {
		remaining := limit - used
		if remaining < 0 {
			remaining = 0
		}
		result.Remaining = &remaining
		if used >= limit {
			result.Allowed = false
		}
	}
	return result
}

func consumed(cols columns, limit, used int) Decision {
	result := Decision{Managed: true, Allowed: true, Limit: limit, Used: used}
	if limit > 0 {
		remaining := limit - used
		if remaining < 0 {
			remaining = 0
		}
		result.Remaining = &remaining
	}
	return result
}

func observeUsage(ctx context.Context, kind Kind, item Decision) {
	code := ""
	if info, ok := tenantctx.From(ctx); ok {
		code = info.Code
	}
	if item.Managed {
		metrics.SetPackageQuotaUsage(code, string(kind), item.Used, item.Limit)
		return
	}
	metrics.DeletePackageQuotaUsage(code, string(kind))
}

func resolve(kind Kind) (columns, error) {
	item, ok := columnMap[kind]
	if !ok {
		return columns{}, errors.New("unknown quota kind: " + string(kind))
	}
	return item, nil
}

type orderRow struct {
	ID    int64 `orm:"id"`
	Limit int   `orm:"limit_value"`
	Used  int   `orm:"used_value"`
}

// Check 只读取当前套餐额度，不扣减；用于提交前快速失败。
func Check(ctx context.Context, companyID int64, kind Kind) (Decision, error) {
	cols, err := resolve(kind)
	if err != nil {
		return Decision{}, err
	}
	var row orderRow
	d := dialect.ForDB(tenantrepo.DB())
	fields := []any{"id", d.Quote(cols.Limit) + " AS " + d.Quote("limit_value"), d.Quote(cols.Used) + " AS " + d.Quote("used_value")}
	endAt := d.Quote("end_at")
	err = tenantrepo.Model(ctx, table).Unscoped().
		Fields(fields...).
		Where("company_id", companyID).
		Where("status", "active").
		Where("("+endAt+" IS NULL OR "+endAt+" > ?)", nowString()).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil && !isNoRows(err) {
		return Decision{}, err
	}
	if row.ID == 0 {
		item := Decision{Managed: false, Allowed: true}
		observeUsage(ctx, kind, item)
		return item, nil
	}
	item := decision(cols, row.Limit, row.Used)
	observeUsage(ctx, kind, item)
	return item, nil
}

// Consume 在独立连接上扣减一次配额。
func Consume(ctx context.Context, companyID int64, kind Kind) (Decision, error) {
	return consume(ctx, nil, companyID, kind)
}

// ConsumeTX 在事务内扣减一次配额。
func ConsumeTX(ctx context.Context, tx gdb.TX, companyID int64, kind Kind) (Decision, error) {
	return consume(ctx, tx, companyID, kind)
}

func consume(ctx context.Context, tx gdb.TX, companyID int64, kind Kind) (Decision, error) {
	cols, err := resolve(kind)
	if err != nil {
		return Decision{}, err
	}
	read := tenantrepo.Model(ctx, table).Unscoped()
	update := tenantrepo.Model(ctx, table).Unscoped()
	if tx != nil {
		read = read.TX(tx)
		update = update.TX(tx)
	}
	var row orderRow
	d := dialect.ForDB(tenantrepo.DB())
	fields := []any{"id", d.Quote(cols.Limit) + " AS " + d.Quote("limit_value"), d.Quote(cols.Used) + " AS " + d.Quote("used_value")}
	endAt := d.Quote("end_at")
	err = read.
		Fields(fields...).
		Where("company_id", companyID).
		Where("status", "active").
		Where("("+endAt+" IS NULL OR "+endAt+" > ?)", nowString()).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil && !isNoRows(err) {
		return Decision{}, err
	}
	if row.ID == 0 {
		item := Decision{Managed: false, Allowed: true}
		observeUsage(ctx, kind, item)
		return item, nil
	}
	if current := decision(cols, row.Limit, row.Used); !current.Allowed {
		observeUsage(ctx, kind, current)
		return current, nil
	}
	usedCol := d.Quote(cols.Used)
	limitCol := d.Quote(cols.Limit)
	limitCondition := usedCol + " < " + limitCol
	if cols.ZeroUnlimited {
		limitCondition = "(" + limitCol + " = 0 OR " + limitCondition + ")"
	}
	result, err := update.
		Data(g.Map{
			cols.Used:    gdb.Raw(usedCol + " + 1"),
			"updated_at": nowString(),
		}).
		Where("id", row.ID).
		Where("status", "active").
		Where(limitCondition).
		Update()
	if err != nil {
		return Decision{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Decision{}, err
	}
	if affected == 0 {
		// 并发请求抢先耗尽额度或套餐状态已变化，返回失败但不视为系统错误。
		item := decision(cols, row.Limit, row.Limit)
		item.Allowed = false
		observeUsage(ctx, kind, item)
		return item, nil
	}
	item := consumed(cols, row.Limit, row.Used+1)
	observeUsage(ctx, kind, item)
	return item, nil
}

func nowString() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
