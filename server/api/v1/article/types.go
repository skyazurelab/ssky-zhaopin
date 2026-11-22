// Package article 定义资讯域的请求与响应 DTO。
package article

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Summary 是资讯列表项，不含正文。
type Summary struct {
	ID          int64   `json:"id"`
	Category    string  `json:"category"`
	Title       string  `json:"title"`
	Summary     *string `json:"summary"`
	CoverURL    *string `json:"cover_url"`
	Author      string  `json:"author"`
	Status      string  `json:"status"`
	IsTop       bool    `json:"is_top"`
	Sort        int     `json:"sort"`
	ViewCount   int     `json:"view_count"`
	PublishedAt *string `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
}

// Article 是资讯详情，含正文。
type Article struct {
	Summary
	Content   string `json:"content"`
	UpdatedAt string `json:"updated_at"`
}

// ListResult 是资讯分页。
type ListResult struct {
	List     []Summary `json:"list"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

// CreateRequest 是新增资讯请求。
type CreateRequest struct {
	Category *string `json:"category"`
	Title    *string `json:"title"`
	Summary  *string `json:"summary"`
	CoverURL *string `json:"cover_url"`
	Content  *string `json:"content"`
	Author   *string `json:"author"`
	IsTop    *bool   `json:"is_top"`
	Sort     *int    `json:"sort"`
	Publish  *bool   `json:"publish"`
}

// UpdateRequest 是资讯部分更新请求。
type UpdateRequest struct {
	Category *string `json:"category"`
	Title    *string `json:"title"`
	Summary  *string `json:"summary"`
	CoverURL *string `json:"cover_url"`
	Content  *string `json:"content"`
	Author   *string `json:"author"`
	IsTop    *bool   `json:"is_top"`
	Sort     *int    `json:"sort"`
}

// ActionResult 是发布/下线结果。
type ActionResult struct {
	ID          int64   `json:"id"`
	Status      string  `json:"status"`
	PublishedAt *string `json:"published_at"`
}
