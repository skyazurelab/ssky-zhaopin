// Package banners 定义广告位接口的请求与响应 DTO。
package banners

import "encoding/json"

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Banner 是广告位对外结构。
type Banner struct {
	ID         int64   `json:"id"`
	Position   string  `json:"position"`
	Client     string  `json:"client"`
	Title      string  `json:"title"`
	Subtitle   *string `json:"subtitle"`
	ImageURL   string  `json:"image_url"`
	LinkType   string  `json:"link_type"`
	LinkValue  *string `json:"link_value"`
	Sort       int     `json:"sort"`
	Status     string  `json:"status"`
	StartAt    *string `json:"start_at"`
	EndAt      *string `json:"end_at"`
	ViewCount  int     `json:"view_count"`
	ClickCount int     `json:"click_count"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

// PublicListResult 是 C 端按位置取素材的结果。
type PublicListResult struct {
	List       []Banner `json:"list"`
	ServerTime string   `json:"server_time"`
}

// PageResult 是后台分页结果。
type PageResult struct {
	List     []Banner `json:"list"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// CreateRequest 是新建广告位请求；status 缺省为 disabled。
type CreateRequest struct {
	Position  string  `json:"position"`
	Client    string  `json:"client"`
	Title     string  `json:"title"`
	Subtitle  string  `json:"subtitle"`
	ImageURL  string  `json:"image_url"`
	LinkType  string  `json:"link_type"`
	LinkValue string  `json:"link_value"`
	Sort      int     `json:"sort"`
	StartAt   *string `json:"start_at"`
	EndAt     *string `json:"end_at"`
	Status    string  `json:"status"`
}

// UpdateRequest 是部分更新请求；nil 表示不修改。
//
// start_at / end_at 用 RawMessage 区分「未传」与「传 null」：
// 未传保持原值，传 null 清空。
type UpdateRequest struct {
	Position  *string         `json:"position"`
	Client    *string         `json:"client"`
	Title     *string         `json:"title"`
	Subtitle  *string         `json:"subtitle"`
	ImageURL  *string         `json:"image_url"`
	LinkType  *string         `json:"link_type"`
	LinkValue *string         `json:"link_value"`
	Sort      *int            `json:"sort"`
	StartAt   json.RawMessage `json:"start_at"`
	EndAt     json.RawMessage `json:"end_at"`
	Status    *string         `json:"status"`
}

// DeleteResult 预留给需要返回删除结果的场景；DELETE 目前返回 204。
type DeleteResult struct {
	Deleted int `json:"deleted"`
}
