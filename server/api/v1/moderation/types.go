// Package moderation 定义内容审核域的请求与响应 DTO。
package moderation

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Submitter 是提交方摘要。
type Submitter struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Reviewer 是审核人摘要。
type Reviewer struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

// Record 是审核记录，队列与历史记录共用同一结构。
type Record struct {
	ID          int64          `json:"id"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	TargetTitle *string        `json:"target_title"`
	Priority    string         `json:"priority"`
	Status      string         `json:"status"`
	Submitter   *Submitter     `json:"submitter"`
	Snapshot    map[string]any `json:"snapshot"`
	Reason      *string        `json:"reason"`
	Note        *string        `json:"note"`
	Reviewer    *Reviewer      `json:"reviewer"`
	ReviewedAt  *string        `json:"reviewed_at"`
	CreatedAt   string         `json:"created_at"`
}

// RecordPage 是审核记录分页。
type RecordPage struct {
	List     []Record `json:"list"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// ApproveRequest 是审核通过请求。
type ApproveRequest struct {
	Note *string `json:"note"`
}

// RejectRequest 是审核驳回请求。
type RejectRequest struct {
	Reason  *string `json:"reason"`
	Penalty *string `json:"penalty"`
	Note    *string `json:"note"`
}

// SensitiveWord 是敏感词。
type SensitiveWord struct {
	ID        int64  `json:"id"`
	Keyword   string `json:"keyword"`
	Category  string `json:"category"`
	Level     string `json:"level"`
	Enabled   bool   `json:"enabled"`
	HitCount  int    `json:"hit_count"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SensitiveWordPage 是敏感词分页。
type SensitiveWordPage struct {
	List     []SensitiveWord `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// SensitiveWordCreateRequest 是新增敏感词请求。
type SensitiveWordCreateRequest struct {
	Keyword  *string `json:"keyword"`
	Category *string `json:"category"`
	Level    *string `json:"level"`
	Enabled  *bool   `json:"enabled"`
}

// SensitiveWordUpdateRequest 是敏感词部分更新请求。
type SensitiveWordUpdateRequest struct {
	Keyword  *string `json:"keyword"`
	Category *string `json:"category"`
	Level    *string `json:"level"`
	Enabled  *bool   `json:"enabled"`
}

// SensitiveWordItem 是批量导入的单条明细。
type SensitiveWordItem struct {
	Keyword  *string `json:"keyword"`
	Category *string `json:"category"`
	Level    *string `json:"level"`
}

// SensitiveWordImportRequest 是批量导入请求。
type SensitiveWordImportRequest struct {
	Mode     *string             `json:"mode"`
	Text     *string             `json:"text"`
	Items    []SensitiveWordItem `json:"items"`
	Category *string             `json:"category"`
	Level    *string             `json:"level"`
}

// SensitiveWordImportResult 是导入结果。
type SensitiveWordImportResult struct {
	Created int      `json:"created"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Invalid []string `json:"invalid"`
}

// SensitiveWordTestRequest 是匹配预览请求。
type SensitiveWordTestRequest struct {
	Text *string `json:"text"`
}

// SensitiveMatch 是命中明细。
type SensitiveMatch struct {
	Keyword   string `json:"keyword"`
	Category  string `json:"category"`
	Level     string `json:"level"`
	Positions []int  `json:"positions"`
}

// SensitiveTestResult 是匹配预览结果。
type SensitiveTestResult struct {
	Action  string           `json:"action"`
	Matches []SensitiveMatch `json:"matches"`
}
