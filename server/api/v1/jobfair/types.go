// Package jobfair 定义招聘会域的请求与响应 DTO。
package jobfair

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UserBrief 是报名人摘要。
type UserBrief struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

// Summary 是招聘会列表项。
type Summary struct {
	ID             int64   `json:"id"`
	Title          string  `json:"title"`
	Type           string  `json:"type"`
	City           *string `json:"city"`
	Venue          *string `json:"venue"`
	StartAt        *string `json:"start_at"`
	EndAt          *string `json:"end_at"`
	SignupDeadline *string `json:"signup_deadline"`
	CoverURL       *string `json:"cover_url"`
	CompanyCount   int     `json:"company_count"`
	JobCount       int     `json:"job_count"`
	Status         string  `json:"status"`
}

// Fair 是招聘会详情（不含 my_signup）。
type Fair struct {
	Summary
	Description string `json:"description"`
	Capacity    *int   `json:"capacity"`
	SignupCount int    `json:"signup_count"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Signup 是报名记录。
type Signup struct {
	ID        int64      `json:"id"`
	FairID    int64      `json:"fair_id"`
	User      *UserBrief `json:"user"`
	Name      string     `json:"name"`
	Phone     string     `json:"phone"`
	ResumeID  *int64     `json:"resume_id"`
	Status    string     `json:"status"`
	Source    string     `json:"source"`
	CreatedAt string     `json:"created_at"`
}

// Detail 是 C 端详情，登录后带上 my_signup。
type Detail struct {
	Fair
	MySignup *Signup `json:"my_signup"`
}

// Page 是招聘会分页。
type Page struct {
	List     []Summary `json:"list"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

// SignupPage 是报名名单分页。
type SignupPage struct {
	List     []Signup `json:"list"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// SignupRequest 是 C 端报名请求。
type SignupRequest struct {
	Name     *string `json:"name"`
	Phone    *string `json:"phone"`
	ResumeID *int64  `json:"resume_id"`
}

// UpsertRequest 是后台新建/修改招聘会请求，字段为空表示不修改。
type UpsertRequest struct {
	Title          *string `json:"title"`
	Type           *string `json:"type"`
	City           *string `json:"city"`
	Venue          *string `json:"venue"`
	StartAt        *string `json:"start_at"`
	EndAt          *string `json:"end_at"`
	SignupDeadline *string `json:"signup_deadline"`
	Capacity       *int    `json:"capacity"`
	CoverURL       *string `json:"cover_url"`
	Description    *string `json:"description"`
	Status         *string `json:"status"`
}
