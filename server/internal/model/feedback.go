package model

// Feedback 对应 feedback 表。
type Feedback struct {
	ID           int64   `orm:"id"`
	TenantID     int64   `orm:"tenant_id"`
	UserID       int64   `orm:"user_id"`
	Content      string  `orm:"content"`
	Contact      string  `orm:"contact"`
	Source       string  `orm:"source"`
	Status       string  `orm:"status"`
	Reply        string  `orm:"reply"`
	InternalNote string  `orm:"internal_note"`
	RepliedAt    *string `orm:"replied_at"`
	RepliedBy    int64   `orm:"replied_by"`
	Type         string  `orm:"type"`
	Images       string  `orm:"images"`
	PageURL      *string `orm:"page_url"`
	AppVersion   *string `orm:"app_version"`
	Device       *string `orm:"device"`
	CreatedAt    string  `orm:"created_at"`
	UpdatedAt    string  `orm:"updated_at"`
}

// Report 对应 report 表，承载 C 端举报与投诉。
type Report struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	ReporterUserID int64   `orm:"reporter_user_id"`
	TargetType     string  `orm:"target_type"`
	TargetID       int64   `orm:"target_id"`
	TargetTitle    string  `orm:"target_title"`
	Reason         string  `orm:"reason"`
	Description    *string `orm:"description"`
	Status         string  `orm:"status"`
	HandleRemark   string  `orm:"handle_remark"`
	InternalNote   string  `orm:"internal_note"`
	HandledBy      int64   `orm:"handled_by"`
	HandledAt      *string `orm:"handled_at"`
	EvidenceURLs   string  `orm:"evidence_urls"`
	Contact        string  `orm:"contact"`
	Anonymous      int     `orm:"anonymous"`
	Result         string  `orm:"result"`
	Penalty        string  `orm:"penalty"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}
