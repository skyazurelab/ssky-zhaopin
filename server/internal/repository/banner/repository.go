// Package banner 访问 banner 表。
package banner

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// Order 是排序项，Column 必须是调用方白名单后的列名。
type Order struct {
	Column string
	Desc   bool
}

// Filter 是后台列表过滤条件。
type Filter struct {
	Position   string
	Client     string
	Status     string
	ActiveOnly bool
	Keyword    string
	Page       int
	PageSize   int
	Sort       []Order
}

// List 返回后台列表与总数。
func List(ctx context.Context, f Filter) ([]model.Banner, int, error) {
	total, err := filtered(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.Banner{}, 0, nil
	}

	m := filtered(ctx, f)
	for _, order := range f.Sort {
		if order.Desc {
			m = m.OrderDesc(order.Column)
		} else {
			m = m.OrderAsc(order.Column)
		}
	}
	var rows []model.Banner
	if err = m.Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.Banner{}
	}
	return rows, total, nil
}

// ListPublic 返回某个位置当前生效的素材，最多 20 条。
func ListPublic(ctx context.Context, position string, clients []string, now string) ([]model.Banner, error) {
	d := dialect.ForDB(tenantrepo.DB())
	m := tenantrepo.Model(ctx, "banner").
		Where("position", position).
		Where("status", "enabled").
		Where("("+d.Quote("start_at")+" IS NULL OR "+d.Quote("start_at")+" <= ?)", now).
		Where("("+d.Quote("end_at")+" IS NULL OR "+d.Quote("end_at")+" >= ?)", now)
	if len(clients) > 0 {
		m = m.WhereIn("client", clients)
	}
	var rows []model.Banner
	if err := m.OrderAsc("sort").OrderDesc("created_at").OrderDesc("id").Limit(20).Scan(&rows); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []model.Banner{}
	}
	return rows, nil
}

// Get 按 ID 取单条；不存在返回 nil。
func Get(ctx context.Context, id int64) (*model.Banner, error) {
	var row model.Banner
	if err := tenantrepo.Model(ctx, "banner").Where("id", id).Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows") {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// Create 插入一条广告位并返回 ID。
func Create(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "banner", data)
}

// Update 按 ID 更新；返回受影响行数。
func Update(ctx context.Context, id int64, data map[string]any) (int64, error) {
	data["updated_at"] = time.Now().UTC().Format("2006-01-02 15:04:05")
	return tenantrepo.Update(ctx, "banner", data, "id", id)
}

// Delete 物理删除一条广告位。
func Delete(ctx context.Context, id int64) (int64, error) {
	return tenantrepo.Delete(ctx, "banner", "id", id)
}

func filtered(ctx context.Context, f Filter) *gdb.Model {
	m := tenantrepo.Model(ctx, "banner")
	if f.Position != "" {
		m = m.Where("position", f.Position)
	}
	if f.Client != "" {
		m = m.Where("client", f.Client)
	}
	if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if f.ActiveOnly {
		now := time.Now().UTC().Format("2006-01-02 15:04:05")
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where("status", "enabled").
			Where("("+d.Quote("start_at")+" IS NULL OR "+d.Quote("start_at")+" <= ?)", now).
			Where("("+d.Quote("end_at")+" IS NULL OR "+d.Quote("end_at")+" >= ?)", now)
	}
	if f.Keyword != "" {
		like := "%" + strings.TrimSpace(f.Keyword) + "%"
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where("("+d.Like("title")+" OR "+d.Like("subtitle")+")", like, like)
	}
	return m
}
