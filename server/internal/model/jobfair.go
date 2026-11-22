package model

// JobFair 对应 job_fair 表。
type JobFair struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	Title          string  `orm:"title"`
	CoverImage     string  `orm:"cover_image"`
	Summary        string  `orm:"summary"`
	Content        *string `orm:"content"`
	CityCode       string  `orm:"city_code"`
	Venue          string  `orm:"venue"`
	StartAt        *string `orm:"start_at"`
	EndAt          *string `orm:"end_at"`
	OrganizerName  string  `orm:"organizer_name"`
	ContactName    string  `orm:"contact_name"`
	ContactMobile  string  `orm:"contact_mobile"`
	SignupURL      string  `orm:"signup_url"`
	Sort           int     `orm:"sort"`
	Status         string  `orm:"status"`
	ViewCount      int     `orm:"view_count"`
	SignupEnabled  int     `orm:"signup_enabled"`
	Capacity       int     `orm:"capacity"`
	Type           string  `orm:"type"`
	SignupDeadline *string `orm:"signup_deadline"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}

// EventSignup 对应 event_signup 表，承载招聘会与直播报名。
type EventSignup struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	TargetType     string  `orm:"target_type"`
	TargetID       int64   `orm:"target_id"`
	UserID         int64   `orm:"user_id"`
	ResumeID       int64   `orm:"resume_id"`
	Name           string  `orm:"name"`
	Phone          string  `orm:"phone"`
	Identity       int     `orm:"identity"`
	CompanyName    string  `orm:"company_name"`
	PositionIntent string  `orm:"position_intent"`
	Remark         string  `orm:"remark"`
	Status         string  `orm:"status"`
	AuditRemark    string  `orm:"audit_remark"`
	AuditedAt      *string `orm:"audited_at"`
	AuditedBy      int64   `orm:"audited_by"`
	Source         string  `orm:"source"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}
