// Package interviews 定义面试域对外契约的请求与响应结构。
//
// 字段名、状态值与可空性均以 docs/api/openapi/interviews.yaml 为准；这里只做
// DTO，不承载数据库列名或业务逻辑。
package interviews

// FieldError 是 422 响应里的单字段校验明细。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JobRef 是面试关联职位的摘要。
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

// CandidateBrief 是候选人摘要。
type CandidateBrief struct {
	UserID       int64   `json:"user_id"`
	Nickname     string  `json:"nickname"`
	Realname     *string `json:"realname"`
	MobileMasked *string `json:"mobile_masked"`
}

// InterviewSummary 是面试列表项，也是详情的公共部分。
type InterviewSummary struct {
	ID              int64          `json:"id"`
	ApplicationID   int64          `json:"application_id"`
	Job             JobRef         `json:"job"`
	Company         CompanyBrief   `json:"company"`
	Candidate       CandidateBrief `json:"candidate"`
	Round           int            `json:"round"`
	Type            string         `json:"type"`
	ScheduledAt     string         `json:"scheduled_at"`
	DurationMinutes int            `json:"duration_minutes"`
	Status          string         `json:"status"`
	Location        *string        `json:"location"`
	MeetingURL      *string        `json:"meeting_url"`
	ConfirmedAt     *string        `json:"confirmed_at"`
	CanceledReason  *string        `json:"canceled_reason"`
}

// Interview 是面试详情。feedback 仅企业端可见，C 端为 null。
type Interview struct {
	InterviewSummary
	Remark    *string `json:"remark"`
	Feedback  *string `json:"feedback"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// InterviewStats 是企业端列表的状态计数。
type InterviewStats struct {
	Pending   int `json:"pending"`
	Confirmed int `json:"confirmed"`
	Completed int `json:"completed"`
	Cancelled int `json:"cancelled"`
}

// InterviewListResult 是分页列表。stats 仅企业端返回。
type InterviewListResult struct {
	List     []InterviewSummary `json:"list"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
	Stats    *InterviewStats    `json:"stats,omitempty"`
}

// InterviewAction 是确认、取消、完成动作的响应。
type InterviewAction struct {
	ID          int64  `json:"id"`
	Status      string `json:"status"`
	ScheduledAt string `json:"scheduled_at"`
}

// InterviewCreateRequest 是企业端发起面试的请求体。
type InterviewCreateRequest struct {
	ApplicationID   int64  `json:"application_id"`
	Round           int    `json:"round"`
	Type            string `json:"type"`
	ScheduledAt     string `json:"scheduled_at"`
	DurationMinutes int    `json:"duration_minutes"`
	Location        string `json:"location"`
	MeetingURL      string `json:"meeting_url"`
	Remark          string `json:"remark"`
}

// InterviewUpdateRequest 是企业端改期的请求体；未传字段保留原值。
type InterviewUpdateRequest struct {
	Type            *string `json:"type"`
	ScheduledAt     *string `json:"scheduled_at"`
	DurationMinutes *int    `json:"duration_minutes"`
	Location        *string `json:"location"`
	MeetingURL      *string `json:"meeting_url"`
	Remark          *string `json:"remark"`
}

// InterviewCancelRequest 是取消面试的请求体。
type InterviewCancelRequest struct {
	Reason string `json:"reason"`
}

// InterviewCompleteRequest 是标记面试完成的请求体。
type InterviewCompleteRequest struct {
	Feedback string `json:"feedback"`
}
