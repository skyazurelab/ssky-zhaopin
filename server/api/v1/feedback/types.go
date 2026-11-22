// Package feedback 定义意见反馈与举报投诉接口的 DTO。
package feedback

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UserSummary 是后台列表里的提交人摘要。
type UserSummary struct {
	ID           int64  `json:"id"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	MobileMasked string `json:"mobile_masked,omitempty"`
}

// Feedback 是意见反馈对外结构。
type Feedback struct {
	ID         int64    `json:"id"`
	Type       string   `json:"type"`
	Content    string   `json:"content"`
	Images     []string `json:"images"`
	Contact    *string  `json:"contact"`
	PageURL    *string  `json:"page_url"`
	AppVersion *string  `json:"app_version"`
	Device     *string  `json:"device"`
	Status     string   `json:"status"`
	Reply      *string  `json:"reply"`
	RepliedAt  *string  `json:"replied_at"`
	CreatedAt  string   `json:"created_at"`
}

// AdminFeedback 在 Feedback 上补提交人与内部备注。
type AdminFeedback struct {
	Feedback
	User         *UserSummary `json:"user,omitempty"`
	InternalNote *string      `json:"internal_note"`
	SLABreached  bool         `json:"sla_breached"`
}

// FeedbackPage 是反馈分页结果。
type FeedbackPage struct {
	List     []Feedback `json:"list"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

// AdminFeedbackPage 是后台反馈分页结果。
type AdminFeedbackPage struct {
	List     []AdminFeedback `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// FeedbackCreateRequest 是提交反馈请求。
type FeedbackCreateRequest struct {
	Type       string   `json:"type"`
	Content    string   `json:"content"`
	Images     []string `json:"images"`
	Contact    string   `json:"contact"`
	PageURL    string   `json:"page_url"`
	AppVersion string   `json:"app_version"`
	Device     string   `json:"device"`
}

// FeedbackReplyRequest 是后台回复请求。
type FeedbackReplyRequest struct {
	Reply        string `json:"reply"`
	Status       string `json:"status"`
	InternalNote string `json:"internal_note"`
}

// Complaint 是举报投诉对外结构。
type Complaint struct {
	ID           int64    `json:"id"`
	TargetType   string   `json:"target_type"`
	TargetID     string   `json:"target_id"`
	TargetTitle  *string  `json:"target_title"`
	Reason       string   `json:"reason"`
	Description  string   `json:"description"`
	EvidenceURLs []string `json:"evidence_urls"`
	Contact      *string  `json:"contact"`
	Anonymous    bool     `json:"anonymous"`
	Status       string   `json:"status"`
	Result       *string  `json:"result"`
	Penalty      *string  `json:"penalty"`
	HandledAt    *string  `json:"handled_at"`
	CreatedAt    string   `json:"created_at"`
}

// AdminComplaint 在 Complaint 上补提交人、内部备注与同对象投诉数。
type AdminComplaint struct {
	Complaint
	Submitter       *UserSummary `json:"submitter,omitempty"`
	Note            *string      `json:"note"`
	SameTargetCount int          `json:"same_target_count"`
}

// ComplaintPage 是投诉分页结果。
type ComplaintPage struct {
	List     []Complaint `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// AdminComplaintPage 是后台投诉分页结果。
type AdminComplaintPage struct {
	List     []AdminComplaint `json:"list"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// ComplaintCreateRequest 是提交投诉请求。
type ComplaintCreateRequest struct {
	TargetType   string   `json:"target_type"`
	TargetID     string   `json:"target_id"`
	Reason       string   `json:"reason"`
	Description  string   `json:"description"`
	EvidenceURLs []string `json:"evidence_urls"`
	Contact      string   `json:"contact"`
	Anonymous    bool     `json:"anonymous"`
}

// ComplaintHandleRequest 是后台处理投诉请求。
type ComplaintHandleRequest struct {
	Result  string `json:"result"`
	Penalty string `json:"penalty"`
	Note    string `json:"note"`
	Notify  *bool  `json:"notify"`
}
