// Package agreement 定义协议中心的请求与响应 DTO。
package agreement

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UserSummary 是发布人摘要。
type UserSummary struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

// Brief 是协议元信息，不含正文。
type Brief struct {
	ID              int64  `json:"id"`
	Code            string `json:"code"`
	Title           string `json:"title"`
	Version         int    `json:"version"`
	EffectiveAt     string `json:"effective_at"`
	RequiresConsent bool   `json:"requires_consent"`
}

// Agreement 是协议完整信息。
type Agreement struct {
	Brief
	Summary     *string      `json:"summary"`
	Content     string       `json:"content"`
	Status      string       `json:"status"`
	ChangeNote  *string      `json:"change_note"`
	PublishedAt *string      `json:"published_at"`
	PublishedBy *UserSummary `json:"published_by"`
	CreatedAt   string       `json:"created_at"`
	UpdatedAt   string       `json:"updated_at"`
}

// ListResult 是当前生效协议清单。
type ListResult struct {
	List []Brief `json:"list"`
}

// Page 是后台协议版本分页。
type Page struct {
	List     []Agreement `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// CreateRequest 是新建协议版本请求。
type CreateRequest struct {
	Code            string  `json:"code"`
	Title           string  `json:"title"`
	Version         *int    `json:"version"`
	Summary         *string `json:"summary"`
	Content         string  `json:"content"`
	RequiresConsent *bool   `json:"requires_consent"`
	ChangeNote      *string `json:"change_note"`
}

// UpdateRequest 是修改草稿请求，字段为空表示不修改。
type UpdateRequest struct {
	Title           *string `json:"title"`
	Summary         *string `json:"summary"`
	Content         *string `json:"content"`
	RequiresConsent *bool   `json:"requires_consent"`
	ChangeNote      *string `json:"change_note"`
}

// PublishRequest 是发布请求。
type PublishRequest struct {
	EffectiveAt *string `json:"effective_at"`
}

// ActionResult 是发布后的精简结果。
type ActionResult struct {
	ID          int64  `json:"id"`
	Status      string `json:"status"`
	EffectiveAt string `json:"effective_at"`
}
