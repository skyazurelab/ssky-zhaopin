package model

// Agreement 对应 agreement 表，一个 code 下允许多个版本。
type Agreement struct {
	ID              int64   `orm:"id"`
	TenantID        int64   `orm:"tenant_id"`
	Code            string  `orm:"code"`
	Title           string  `orm:"title"`
	Summary         *string `orm:"summary"`
	Content         *string `orm:"content"`
	Status          string  `orm:"status"`
	Version         int     `orm:"version"`
	RequiresConsent int     `orm:"requires_consent"`
	ChangeNote      *string `orm:"change_note"`
	EffectiveAt     *string `orm:"effective_at"`
	PublishedAt     *string `orm:"published_at"`
	PublishedBy     int64   `orm:"published_by"`
	CreatedAt       string  `orm:"created_at"`
	UpdatedAt       string  `orm:"updated_at"`
}
