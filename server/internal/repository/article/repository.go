// Package article 访问 article 表。
package article

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
	"recruit/server/internal/dialect"
)

const timeLayout = "2006-01-02 15:04:05"

// Filter 是资讯查询条件。
type Filter struct {
	Status   string
	Category string
	Keyword  string
	Sort     []string
	Page     int
	PageSize int
}

var sortable = map[string]bool{
	"id":           true,
	"sort":         true,
	"is_top":       true,
	"view_count":   true,
	"published_at": true,
	"created_at":   true,
	"updated_at":   true,
}

// List 返回资讯分页，默认置顶优先、发布时间倒序。
func List(ctx context.Context, f Filter) ([]model.Article, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "article").Unscoped()
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		if f.Category != "" {
			m = m.Where("category", f.Category)
		}
		if f.Keyword != "" {
			keyword := "%" + f.Keyword + "%"
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where("("+d.Like("title")+" OR "+d.Like("summary")+")", keyword, keyword)
		}
		return m
	}

	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.Article{}, 0, nil
	}

	ordered := false
	m := query()
	for _, item := range f.Sort {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		desc := strings.HasPrefix(item, "-")
		field := strings.TrimPrefix(item, "-")
		if !sortable[field] {
			continue
		}
		if desc {
			m = m.OrderDesc(field)
		} else {
			m = m.OrderAsc(field)
		}
		ordered = true
	}
	if !ordered {
		m = m.OrderDesc("is_top").OrderDesc("published_at").OrderDesc("id")
	}

	var rows []model.Article
	if err = m.Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.Article{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.Article{}
	}
	return rows, total, nil
}

// Get 按主键取资讯。
func Get(ctx context.Context, id int64) (*model.Article, error) {
	var row model.Article
	err := tenantrepo.Model(ctx, "article").Unscoped().Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// Create 新增资讯并返回主键。
func Create(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "article", data)
}

// Update 按主键增量更新资讯。
func Update(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "article", data, "id", id)
	return err
}

// Delete 物理删除资讯。
func Delete(ctx context.Context, id int64) error {
	_, err := tenantrepo.Delete(ctx, "article", "id", id)
	return err
}

// IncrementView 累加浏览量。
func IncrementView(ctx context.Context, id int64) error {
	_, err := tenantrepo.Model(ctx, "article").Unscoped().Where("id", id).Increment("view_count", 1)
	return err
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}
