// Package home 是首页聚合的数据访问层。
//
// banner / article / notice 是租户表，走 tenantrepo.Model 保证隔离；
// job_category 是全局表，走 tenantrepo.DB()。本包只读，不负责降级。
package home

import (
	"context"
	"time"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// dbTimeLayout 与库内 datetime 列一致：UTC、秒级。
const dbTimeLayout = "2006-01-02 15:04:05"

// Banner 是首页广告位的读取行。
type Banner struct {
	ID        int64  `orm:"id"`
	Title     string `orm:"title"`
	ImageURL  string `orm:"image_url"`
	LinkType  string `orm:"link_type"`
	LinkValue string `orm:"link_value"`
	Sort      int    `orm:"sort"`
}

// Article 是资讯列表的读取行。
type Article struct {
	ID          int64  `orm:"id"`
	Title       string `orm:"title"`
	Summary     string `orm:"summary"`
	CoverURL    string `orm:"cover_url"`
	PublishedAt string `orm:"published_at"`
}

// Notice 是公告列表的读取行。
type Notice struct {
	ID          int64  `orm:"id"`
	Title       string `orm:"title"`
	PublishedAt string `orm:"published_at"`
	IsPinned    int    `orm:"is_pinned"`
}

// Category 是一级职位分类的读取行。
type Category struct {
	ID   int64  `orm:"id"`
	Name string `orm:"name"`
}

// ListBanners 返回当前生效的首页 C 端广告位，按 sort 升序。
//
// 投放窗口为空串或 NULL 都视为不限；client 同时接受 all 与 user。
func ListBanners(ctx context.Context) ([]Banner, error) {
	rows := make([]Banner, 0)
	now := time.Now().UTC().Format(dbTimeLayout)
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "banner").Ctx(ctx).
		Fields("id", "title", "image_url", "link_type", "link_value", "sort").
		Where("status", "enabled").
		Where("position", "home_banner").
		WhereIn("client", []string{"all", "user"}).
		Where("("+d.Quote("start_at")+" IS NULL OR "+d.Quote("start_at")+" <= ?)", now).
		Where("("+d.Quote("end_at")+" IS NULL OR "+d.Quote("end_at")+" >= ?)", now).
		Order("sort ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ListTopCategories 返回启用的一级职位分类，供首页宫格入口。
func ListTopCategories(ctx context.Context) ([]Category, error) {
	rows := make([]Category, 0)
	err := tenantrepo.DB().Model("job_category").Ctx(ctx).
		Fields("id", "name").
		Where("parent_id", 0).
		Where("status", "enabled").
		Order("sort ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ListLatestArticles 返回已发布资讯，置顶优先、发布时间倒序。
func ListLatestArticles(ctx context.Context, limit int) ([]Article, error) {
	rows := make([]Article, 0)
	err := tenantrepo.Model(ctx, "article").Ctx(ctx).
		Fields("id", "title", "summary", "cover_url", "published_at").
		Where("status", "published").
		WhereNotNull("published_at").
		Order("is_top DESC, published_at DESC, id DESC").
		Limit(limit).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ListNotices 返回已发布公告，target_type 1=全站、2=求职者。
func ListNotices(ctx context.Context, limit int) ([]Notice, error) {
	rows := make([]Notice, 0)
	err := tenantrepo.Model(ctx, "notice").Ctx(ctx).
		Fields("id", "title", "published_at", "is_pinned").
		Where("status", "published").
		WhereIn("target_type", []int{1, 2}).
		WhereNotNull("published_at").
		Order("is_pinned DESC, published_at DESC, id DESC").
		Limit(limit).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
