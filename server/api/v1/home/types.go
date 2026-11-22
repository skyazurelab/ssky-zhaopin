// Package home 定义 C 端首页聚合接口的响应结构。
//
// 字段以 docs/api/openapi/home.yaml 为准；推荐职位复用 jobposts.JobSummary，
// 分类复用 jobposts.CategoryBrief，避免跨域重复定义。
package home

import "recruit/server/api/v1/jobposts"

// BannerBrief 是首页广告位。
type BannerBrief struct {
	ID        int64   `json:"id"`
	Title     *string `json:"title"`
	ImageURL  string  `json:"image_url"`
	LinkType  string  `json:"link_type"`
	LinkValue *string `json:"link_value"`
	Sort      int     `json:"sort"`
}

// QuickEntry 是首页快捷入口，当前由服务端静态配置生成。
type QuickEntry struct {
	Code    string  `json:"code"`
	Label   string  `json:"label"`
	IconURL *string `json:"icon_url"`
	Path    string  `json:"path"`
}

// ArticleBrief 是资讯摘要，仅用于首屏列表。
type ArticleBrief struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Summary     *string `json:"summary"`
	CoverURL    *string `json:"cover_url"`
	PublishedAt string  `json:"published_at"`
}

// NoticeBrief 是公告摘要。
type NoticeBrief struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	PublishedAt string `json:"published_at"`
	IsPinned    bool   `json:"is_pinned"`
}

// HomeResult 是首页聚合响应 data。
//
// 所有数组字段在降级时返回空数组而不是 null；degraded 记录失败区块名。
type HomeResult struct {
	Banners                 []BannerBrief            `json:"banners"`
	QuickEntries            []QuickEntry             `json:"quick_entries"`
	Categories              []jobposts.CategoryBrief `json:"categories"`
	RecommendJobs           []jobposts.JobSummary    `json:"recommend_jobs"`
	LatestArticles          []ArticleBrief           `json:"latest_articles"`
	Notices                 []NoticeBrief            `json:"notices"`
	UnreadNotificationCount *int                     `json:"unread_notification_count"`
	Degraded                []string                 `json:"degraded"`
	ServerTime              string                   `json:"server_time"`
}
