// Package applications 定义投递域对外契约的请求与响应结构。
//
// 字段名、状态值与可空性均以 docs/api/openapi/applications.yaml 为准；这里只做
// DTO，不承载数据库列名或业务逻辑。
package applications

// FieldError 是 422 响应里的单字段校验明细。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JobRef 是投递关联职位的摘要。
type JobRef struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// CompanyBrief 是企业摘要。
type CompanyBrief struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
}

// Candidate 是候选人摘要。
type Candidate struct {
	UserID       int64   `json:"user_id"`
	Nickname     string  `json:"nickname"`
	AvatarURL    *string `json:"avatar_url"`
	Realname     *string `json:"realname,omitempty"`
	MobileMasked *string `json:"mobile_masked"`
}

// ApplicationSummary 是投递列表项，也是详情的公共部分。
type ApplicationSummary struct {
	ID           int64        `json:"id"`
	Job          JobRef       `json:"job"`
	Company      CompanyBrief `json:"company"`
	Status       string       `json:"status"`
	Source       string       `json:"source"`
	Candidate    Candidate    `json:"candidate"`
	IsUnread     bool         `json:"is_unread"`
	LastActionAt *string      `json:"last_action_at"`
	CreatedAt    string       `json:"created_at"`
}

// ResumeSnapshot 是投递详情里的简历摘要。企业端未查看时仅 title 有值。
type ResumeSnapshot struct {
	ID              int64    `json:"id"`
	Title           string   `json:"title"`
	Name            *string  `json:"name"`
	Gender          *string  `json:"gender"`
	Age             *int     `json:"age"`
	EducationLevel  *string  `json:"education_level"`
	ExperienceYears *float64 `json:"experience_years"`
}

// ApplicationEvent 是状态时间线的一条记录。
type ApplicationEvent struct {
	ID           int64   `json:"id"`
	FromStatus   *string `json:"from_status,omitempty"`
	ToStatus     string  `json:"to_status"`
	OperatorType string  `json:"operator_type"`
	OperatorName *string `json:"operator_name,omitempty"`
	Remark       *string `json:"remark,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// ApplicationDetail 是投递详情。
type ApplicationDetail struct {
	ApplicationSummary
	ResumeID      int64              `json:"resume_id"`
	UserRemark    *string            `json:"user_remark"`
	CompanyRemark *string            `json:"company_remark,omitempty"`
	Resume        *ResumeSnapshot    `json:"resume"`
	Events        []ApplicationEvent `json:"events"`
}

// ApplicationStats 是企业端列表的状态计数，不含 withdrawn。
type ApplicationStats struct {
	Submitted     int `json:"submitted"`
	Viewed        int `json:"viewed"`
	Communicating int `json:"communicating"`
	Interviewing  int `json:"interviewing"`
	Offered       int `json:"offered"`
	Rejected      int `json:"rejected"`
}

// ApplicationListResult 是分页列表。stats 仅企业端返回。
type ApplicationListResult struct {
	List     []ApplicationSummary `json:"list"`
	Total    int                  `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Stats    *ApplicationStats    `json:"stats,omitempty"`
}

// ApplicationActionResult 是状态推进与撤回的响应。
type ApplicationActionResult struct {
	ID           int64  `json:"id"`
	Status       string `json:"status"`
	LastActionAt string `json:"last_action_at"`
}

// ApplicationCreateRequest 是投递请求体。
type ApplicationCreateRequest struct {
	JobID    int64  `json:"job_id"`
	ResumeID int64  `json:"resume_id"`
	Remark   string `json:"remark"`
}

// ApplicationStatusUpdateRequest 是企业端推进状态的请求体。
type ApplicationStatusUpdateRequest struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

// ApplicationWithdrawRequest 是撤回请求体，允许为空。
type ApplicationWithdrawRequest struct {
	Reason string `json:"reason"`
}
