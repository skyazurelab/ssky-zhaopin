package catalog

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// BrowseHistoryRow 是 browse_history 表的读取行。
type BrowseHistoryRow struct {
	ID        int64  `orm:"id"`
	TargetID  int64  `orm:"target_id"`
	UpdatedAt string `orm:"updated_at"`
}

// FindBrowseHistory 查当前用户对某职位的最近一条浏览记录；不存在返回 (nil, nil)。
// browse_history 没有唯一键，命中多条时取 updated_at 最新的一条。
func FindBrowseHistory(ctx context.Context, userID, jobID int64) (*BrowseHistoryRow, error) {
	var row BrowseHistoryRow
	err := tenantrepo.Model(ctx, "browse_history").Ctx(ctx).
		Fields("id", "target_id", "updated_at").
		Where("user_id", userID).
		Where("target_type", "job").
		Where("target_id", jobID).
		Order("updated_at DESC, id DESC").
		Limit(1).
		Scan(&row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// InsertBrowseHistory 新增一条职位浏览记录。
func InsertBrowseHistory(ctx context.Context, userID, jobID int64, now string) (int64, error) {
	return tenantrepo.Model(ctx, "browse_history").Ctx(ctx).Data(g.Map{
		"user_id":     userID,
		"target_type": "job",
		"target_id":   jobID,
		"created_at":  now,
		"updated_at":  now,
	}).InsertAndGetId()
}

// TouchBrowseHistory 刷新已有浏览记录的时间，实现同职位去重。
func TouchBrowseHistory(ctx context.Context, id, userID int64, now string) (int64, error) {
	result, err := tenantrepo.Model(ctx, "browse_history").Ctx(ctx).
		Where("id", id).
		Where("user_id", userID).
		Data(g.Map{"updated_at": now}).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ListBrowseHistory 读取当前用户在时间窗口内的全部职位浏览记录，按 updated_at 倒序。
// 去重在 service 层完成（表无唯一键），这里不做 DISTINCT，便于保留稳定顺序。
func ListBrowseHistory(ctx context.Context, userID int64, cutoff string) ([]BrowseHistoryRow, error) {
	rows := make([]BrowseHistoryRow, 0)
	d := dialect.ForDB(tenantrepo.DB())
	jobSubquery := "SELECT " + d.Quote("id") + " FROM " + d.Quote("job") +
		" WHERE " + d.Quote("tenant_id") + " = ? AND " + d.Quote("deleted_at") + " IS NULL"
	err := tenantrepo.Model(ctx, "browse_history").Ctx(ctx).
		Fields("id", "target_id", "updated_at").
		Where("user_id", userID).
		Where("target_type", "job").
		Where(d.Quote("target_id")+" IN ("+jobSubquery+")", tenantctx.ID(ctx)).
		WhereGTE("updated_at", cutoff).
		Order("updated_at DESC, id DESC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ClearBrowseHistory 删除当前用户全部职位浏览记录，返回实际影响行数。
func ClearBrowseHistory(ctx context.Context, userID int64) (int64, error) {
	result, err := tenantrepo.Model(ctx, "browse_history").Ctx(ctx).
		Where("user_id", userID).
		Where("target_type", "job").
		Delete()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
