// Package system 访问租户配置、审计日志与异步任务表，并提供工作台计数。
package system

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/biztime"
	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

// OperationLogFilter 是审计日志查询条件。
type OperationLogFilter struct {
	PermissionCode string
	PermissionLike string
	TargetID       int64
	OperatorID     int64
	CreatedFrom    string
	CreatedTo      string
	Page           int
	PageSize       int
}

// ListSettings 返回当前租户全部配置项。
func ListSettings(ctx context.Context) ([]model.Setting, error) {
	var rows []model.Setting
	if err := tenantrepo.Model(ctx, "setting").Unscoped().OrderAsc("group_key").OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.Setting{}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []model.Setting{}
	}
	return rows, nil
}

// UpsertSetting 按 (group_key, item_key) 写入配置，存在则更新。
func UpsertSetting(ctx context.Context, group, key, value, valueType string, isPublic bool) error {
	row, err := tenantrepo.Model(ctx, "setting").Unscoped().
		Where("group_key", group).Where("item_key", key).One()
	if err != nil && !isNotFound(err) {
		return err
	}
	now := time.Now().UTC().Format(timeLayout)
	publicFlag := 0
	if isPublic {
		publicFlag = 1
	}
	if row != nil && !row.IsEmpty() {
		_, err = tenantrepo.Update(ctx, "setting", map[string]any{
			"item_value": value,
			"value_type": valueType,
			"is_public":  publicFlag,
			"updated_at": now,
		}, "id", row["id"].Int64())
		return err
	}
	_, err = tenantrepo.Create(ctx, "setting", map[string]any{
		"group_key":  group,
		"item_key":   key,
		"item_value": value,
		"value_type": valueType,
		"is_public":  publicFlag,
		"created_at": now,
		"updated_at": now,
	})
	return err
}

// ListOperationLogs 返回审计日志分页。
func ListOperationLogs(ctx context.Context, f OperationLogFilter) ([]model.AdminOperationLog, int, error) {
	total, err := operationQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.AdminOperationLog{}, 0, nil
	}
	var rows []model.AdminOperationLog
	if err = operationQuery(ctx, f).OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.AdminOperationLog{}, 0, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.AdminOperationLog{}
	}
	return rows, total, nil
}

func operationQuery(ctx context.Context, f OperationLogFilter) *gdb.Model {
	m := tenantrepo.Model(ctx, "admin_operation_log").Unscoped()
	if f.PermissionCode != "" {
		m = m.Where("permission_code", f.PermissionCode)
	}
	if f.PermissionLike != "" {
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where(d.Like("permission_code"), f.PermissionLike+"%")
	}
	if f.TargetID > 0 {
		m = m.Where("target_id", f.TargetID)
	}
	if f.OperatorID > 0 {
		m = m.Where("admin_id", f.OperatorID)
	}
	if f.CreatedFrom != "" {
		m = m.WhereGTE("created_at", f.CreatedFrom+" 00:00:00")
	}
	if f.CreatedTo != "" {
		m = m.WhereLTE("created_at", f.CreatedTo+" 23:59:59")
	}
	return m
}

// Count 统计某表的行数，表名与条件由调用方保证安全。
func Count(ctx context.Context, table, where string, args ...any) (int, error) {
	m := tenantrepo.Model(ctx, table).Unscoped()
	if strings.TrimSpace(where) != "" {
		m = m.Where(where, args...)
	}
	return m.Count()
}

// Trend 返回 since 之后按天聚合的计数。
func Trend(ctx context.Context, table, since string) (map[string]int, error) {
	d := dialect.ForDB(tenantrepo.DB())
	// since 是 UTC 存储时间的下界；分桶按业务时区 CST 自然日，避免 UTC 日期错位。
	dateExpr := d.DateOfOffset(d.Quote("created_at"), biztime.CSTOffsetHours)
	rows, err := tenantrepo.Model(ctx, table).Unscoped().
		Fields(dateExpr+" AS "+d.Quote("d"), "COUNT(*) AS "+d.Quote("c")).
		WhereGTE("created_at", since).
		Group(dateExpr).All()
	if err != nil {
		if isNotFound(err) {
			return map[string]int{}, nil
		}
		return nil, err
	}
	result := make(map[string]int, len(rows))
	for _, row := range rows {
		result[strings.TrimSpace(row["d"].String())] = row["c"].Int()
	}
	return result, nil
}

// GetTask 按任务 ID 取异步任务。
func GetTask(ctx context.Context, id string) (*model.AsyncTask, error) {
	var row model.AsyncTask
	if err := tenantrepo.Model(ctx, "async_task").Unscoped().Where("id", id).Scan(&row); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == "" {
		return nil, nil
	}
	return &row, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}
