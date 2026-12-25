package platform

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantstore "recruit/server/internal/repository/tenant"
)

// TenantLifecycleRow 是租户到期推进所需的最小字段集。
type TenantLifecycleRow struct {
	ID         int64   `orm:"id"`
	Code       string  `orm:"code"`
	Status     string  `orm:"status"`
	ExpiresAt  *string `orm:"expires_at"`
	GraceUntil *string `orm:"grace_until"`
	DeletedAt  *string `orm:"deleted_at"`
}

// ListActiveExpiredTenants 返回已到期、仍为 active 且未注销的租户。
func ListActiveExpiredTenants(ctx context.Context, now string, afterID int64, limit int) ([]TenantLifecycleRow, error) {
	rows := make([]TenantLifecycleRow, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Fields("id", "code", "status", "expires_at", "grace_until", "deleted_at").
		Where("status", "active").
		WhereNotNull("expires_at").
		WhereLTE("expires_at", now).
		WhereNull("deleted_at").
		WhereGT("id", afterID).
		OrderAsc("id").
		Limit(limit).
		Scan(&rows)
	return rows, err
}

// ListGraceExpiredTenants 返回宽限期已满（或宽限字段缺失但到期已超 15 天）的租户。
func ListGraceExpiredTenants(ctx context.Context, now, graceCutoff string, afterID int64, limit int) ([]TenantLifecycleRow, error) {
	rows := make([]TenantLifecycleRow, 0)
	d := dialect.ForDB(tenantstore.DB())
	graceUntil := d.Quote("grace_until")
	expiresAt := d.Quote("expires_at")
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Fields("id", "code", "status", "expires_at", "grace_until", "deleted_at").
		Where("status", "grace").
		WhereNull("deleted_at").
		Where("("+graceUntil+" IS NOT NULL AND "+graceUntil+" <= ?) OR ("+graceUntil+" IS NULL AND "+expiresAt+" IS NOT NULL AND "+expiresAt+" <= ?)", now, graceCutoff).
		WhereGT("id", afterID).
		OrderAsc("id").
		Limit(limit).
		Scan(&rows)
	return rows, err
}

// ListTenantsDeletedBefore 返回注销时间早于 cutoffs 且尚未归档的租户。
func ListTenantsDeletedBefore(ctx context.Context, cutoff string, afterID int64, limit int) ([]TenantLifecycleRow, error) {
	rows := make([]TenantLifecycleRow, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Unscoped().
		Fields("id", "code", "status", "expires_at", "grace_until", "deleted_at").
		WhereNot("status", "archived").
		WhereNotNull("deleted_at").
		WhereLTE("deleted_at", cutoff).
		WhereGT("id", afterID).
		OrderAsc("id").
		Limit(limit).
		Scan(&rows)
	return rows, err
}

// AdvanceTenantLifecycle 以条件更新推进租户状态，并同步最近一期订阅状态。
// 条件更新保证多实例并发执行时只有一方生效；返回 false 表示状态已被其他任务改变。
func AdvanceTenantLifecycle(ctx context.Context, tenantID int64, from, to string, graceUntil *string) (bool, error) {
	changed := false
	err := tenantstore.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		data := g.Map{"status": to}
		if graceUntil != nil {
			data["grace_until"] = *graceUntil
		}
		injectUpdatedAt(data)
		result, err := tx.Model("tenant").Ctx(ctx).Unscoped().
			Data(data).
			Where("id", tenantID).
			Where("status", from).
			Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}
		changed = true
		if err = writeLifecycleAudit(ctx, tx, tenantID, from, to, graceUntil); err != nil {
			return err
		}
		return syncLatestSubscription(ctx, tx, tenantID, to)
	})
	return changed, err
}

// writeLifecycleAudit 在状态更新同一事务内写租户审计，保证状态与审计不脱节。
func writeLifecycleAudit(ctx context.Context, tx gdb.TX, tenantID int64, from, to string, graceUntil *string) error {
	detail := g.Map{"from": from, "to": to}
	if graceUntil != nil {
		detail["grace_until"] = *graceUntil
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.Model("tenant_operation_log").Ctx(ctx).Data(g.Map{
		"tenant_id":   tenantID,
		"actor_type":  "system",
		"actor_id":    0,
		"actor_name":  "lifecycle",
		"module":      "tenant",
		"action":      "tenant." + to,
		"target_type": "tenant",
		"target_id":   tenantID,
		"detail_json": string(raw),
		"ip":          "",
		"result":      "success",
	}).Insert()
	return err
}

// syncLatestSubscription 只改最近一期订阅，保留历史周期原始状态。
func syncLatestSubscription(ctx context.Context, tx gdb.TX, tenantID int64, to string) error {
	var row struct {
		ID     int64  `orm:"id"`
		Status string `orm:"status"`
	}
	err := tx.Model("tenant_subscription").Ctx(ctx).
		Fields("id", "status").
		Where("tenant_id", tenantID).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil
		}
		return err
	}
	if row.ID == 0 {
		return nil
	}

	target := ""
	switch to {
	case "grace":
		if row.Status == "trial" || row.Status == "active" {
			target = "grace"
		}
	case "frozen":
		if row.Status == "trial" || row.Status == "active" || row.Status == "grace" {
			target = "frozen"
		}
	case "archived":
		if row.Status != "expired" {
			target = "expired"
		}
	}
	if target == "" || target == row.Status {
		return nil
	}
	data := g.Map{"status": target}
	injectUpdatedAt(data)
	_, err = tx.Model("tenant_subscription").Ctx(ctx).
		Data(data).
		Where("id", row.ID).
		Update()
	return err
}
