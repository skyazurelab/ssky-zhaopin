// Package catalog 定义基础目录域对外契约的请求与响应结构。
//
// 字段名与枚举值均以 docs/api/openapi/catalog.yaml 为准：行政区划、字典分组、
// 行业、职位分类、收藏与浏览历史。收藏与浏览历史只返回职位摘要
// （jobposts.JobSummary，必须带 company），不返回职位正文。
package catalog

import "recruit/server/api/v1/jobposts"

// RegionItem 是行政区划列表项，对应 RegionItem schema。
//
// 省级节点的 parent_code 为 null；level 是字符串枚举（province/city/district），
// 与库内 tinyint 1/2/3 的转换由 service 负责。
type RegionItem struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Level       string  `json:"level"`
	ParentCode  *string `json:"parent_code"`
	HasChildren bool    `json:"has_children"`
	Sort        int     `json:"sort"`
}

// RegionListResult 是行政区划列表响应 data。
type RegionListResult struct {
	List []RegionItem `json:"list"`
}

// FieldError 字段级校验错误，对应 422 的 data.errors。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// DictionaryItem 是字典项，对应 DictionaryItem schema。
//
// 库列 code/label/sort/extra_json 分别映射为 value/label/sort/extra；
// extra 为空时输出 null。
type DictionaryItem struct {
	Value string         `json:"value"`
	Label string         `json:"label"`
	Sort  int            `json:"sort"`
	Extra map[string]any `json:"extra"`
}

// DictionaryResult 是整组字典响应 data。
type DictionaryResult struct {
	Group string           `json:"group"`
	List  []DictionaryItem `json:"list"`
}

// DictionaryReplaceRequest 是全量替换字典的请求体。
type DictionaryReplaceRequest struct {
	Items []DictionaryItem `json:"items"`
}

// IndustryItem 是行业列表项，对应 IndustryItem schema。
//
// 库表没有 icon/hot 列，按契约固定输出 null/false；JobCount 为聚合值。
type IndustryItem struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Icon     *string `json:"icon"`
	Hot      bool    `json:"hot"`
	Sort     int     `json:"sort"`
	JobCount int     `json:"job_count"`
}

// IndustryListResult 是行业列表响应 data。
type IndustryListResult struct {
	List []IndustryItem `json:"list"`
}

// JobCategoryNode 是职位分类树节点，对应 JobCategoryNode schema。
//
// 顶层节点 ParentID 为 null；没有子节点时 Children 输出 [] 而不是 null。
type JobCategoryNode struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	ParentID *int64            `json:"parent_id"`
	Icon     *string           `json:"icon"`
	Sort     int               `json:"sort"`
	JobCount int               `json:"job_count"`
	Children []JobCategoryNode `json:"children"`
}

// JobCategoryTreeResult 是职位分类树响应 data。
type JobCategoryTreeResult struct {
	List []JobCategoryNode `json:"list"`
}

// FavoriteItem 是我的收藏列表项，对应 Favorite schema。
type FavoriteItem struct {
	ID        int64               `json:"id"`
	Job       jobposts.JobSummary `json:"job"`
	CreatedAt string              `json:"created_at"`
}

// FavoriteListResult 是收藏分页列表响应 data。
type FavoriteListResult struct {
	List     []FavoriteItem `json:"list"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// FavoriteResult 是收藏/取消收藏结果。
type FavoriteResult struct {
	JobID     int64 `json:"job_id"`
	Favorited bool  `json:"favorited"`
}

// BrowseHistoryItem 是浏览历史列表项，对应 BrowseHistoryItem schema。
type BrowseHistoryItem struct {
	ID       int64               `json:"id"`
	Job      jobposts.JobSummary `json:"job"`
	ViewedAt string              `json:"viewed_at"`
}

// BrowseHistoryListResult 是浏览历史分页列表响应 data。
type BrowseHistoryListResult struct {
	List     []BrowseHistoryItem `json:"list"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

// BrowseHistoryClearResult 是清空浏览历史的结果，Deleted 为实际删除条数。
type BrowseHistoryClearResult struct {
	Deleted int `json:"deleted"`
}

// BrowseHistoryRecordRequest 是记录浏览的请求体，对应 BrowseHistoryRecordRequest schema。
type BrowseHistoryRecordRequest struct {
	JobID int64 `json:"job_id"`
}
