package model

// Article 对应 article 表，承载运营资讯。
type Article struct {
	ID          int64   `orm:"id"`
	TenantID    int64   `orm:"tenant_id"`
	Category    string  `orm:"category"`
	Title       string  `orm:"title"`
	Summary     string  `orm:"summary"`
	CoverURL    string  `orm:"cover_url"`
	Content     string  `orm:"content"`
	Author      string  `orm:"author"`
	Status      string  `orm:"status"`
	IsTop       int     `orm:"is_top"`
	ViewCount   int     `orm:"view_count"`
	PublishedAt *string `orm:"published_at"`
	Sort        int     `orm:"sort"`
	CreatedAt   string  `orm:"created_at"`
	UpdatedAt   string  `orm:"updated_at"`
}
