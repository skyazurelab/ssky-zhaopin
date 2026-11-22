package model

// Banner 对应 banner 表：轮播、开屏与列表插入位统一用 position 区分。
type Banner struct {
	ID         int64   `orm:"id"`
	TenantID   int64   `orm:"tenant_id"`
	Title      string  `orm:"title"`
	ImageURL   string  `orm:"image_url"`
	LinkType   string  `orm:"link_type"`
	LinkValue  string  `orm:"link_value"`
	Sort       int     `orm:"sort"`
	Status     string  `orm:"status"`
	Position   string  `orm:"position"`
	Client     string  `orm:"client"`
	StartAt    *string `orm:"start_at"`
	EndAt      *string `orm:"end_at"`
	ViewCount  int     `orm:"view_count"`
	ClickCount int     `orm:"click_count"`
	Subtitle   string  `orm:"subtitle"`
	CreatedAt  string  `orm:"created_at"`
	UpdatedAt  string  `orm:"updated_at"`
}
