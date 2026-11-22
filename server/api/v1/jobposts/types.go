// Package jobposts 定义职位域对外契约的请求与响应结构。
//
// 字段名、状态值均以 docs/api/openapi/job-posts.yaml 为准。金额单位为整数分，
// 时间由 handler 统一格式化为 RFC3339（+08:00）。
package jobposts

// SalaryRange 薪资区间。
type SalaryRange struct {
	MinCent    int64 `json:"min_cent"`
	MaxCent    int64 `json:"max_cent"`
	Months     int   `json:"months"`
	Negotiable bool  `json:"negotiable"`
}

// IndustryBrief 行业摘要。
type IndustryBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CategoryBrief 职位分类摘要。
type CategoryBrief struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

// CityBrief 行政区划摘要。
type CityBrief struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	ProvinceCode *string `json:"province_code,omitempty"`
	DistrictCode *string `json:"district_code,omitempty"`
	DistrictName *string `json:"district_name,omitempty"`
}

// CompanyBrief 企业摘要。
type CompanyBrief struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	ShortName string         `json:"short_name,omitempty"`
	LogoURL   string         `json:"logo_url,omitempty"`
	Industry  *IndustryBrief `json:"industry,omitempty"`
	Scale     string         `json:"scale,omitempty"`
	City      *CityBrief     `json:"city,omitempty"`
	Verified  bool           `json:"verified"`
}

// Publisher 发布人摘要（企业端与后台可见）。
type Publisher struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	MobileMasked string `json:"mobile_masked"`
}

// AuditRecord 最近一次审核结论。
type AuditRecord struct {
	Status       string  `json:"status"`
	Remark       *string `json:"remark"`
	ReviewerName *string `json:"reviewer_name"`
	ReviewedAt   *string `json:"reviewed_at"`
}

// JobSummary 列表项。
type JobSummary struct {
	ID               int64          `json:"id"`
	Title            string         `json:"title"`
	Company          CompanyBrief   `json:"company"`
	Category         *CategoryBrief `json:"category,omitempty"`
	City             *CityBrief     `json:"city,omitempty"`
	EmploymentType   string         `json:"employment_type"`
	Salary           SalaryRange    `json:"salary"`
	ExperienceLevel  string         `json:"experience_level"`
	EducationLevel   string         `json:"education_level"`
	Headcount        int            `json:"headcount"`
	Status           string         `json:"status"`
	IsTop            bool           `json:"is_top"`
	PublishedAt      *string        `json:"published_at"`
	RefreshedAt      string         `json:"refreshed_at"`
	ExpiresAt        *string        `json:"expires_at"`
	ViewCount        int            `json:"view_count"`
	ApplicationCount int            `json:"application_count"`
}

// Job 完整职位（企业端与后台）。
type Job struct {
	JobSummary
	Address       string       `json:"address"`
	Longitude     float64      `json:"longitude"`
	Latitude      float64      `json:"latitude"`
	Description   string       `json:"description"`
	Requirement   string       `json:"requirement"`
	BenefitTags   []string     `json:"benefit_tags"`
	Publisher     *Publisher   `json:"publisher,omitempty"`
	Audit         *AuditRecord `json:"audit,omitempty"`
	CreatedAt     string       `json:"created_at"`
	UpdatedAt     string       `json:"updated_at"`
	OfflineReason string       `json:"offline_reason,omitempty"`
}

// JobDetail C 端聚合详情。
type JobDetail struct {
	Job               JobSummary   `json:"job"`
	Description       string       `json:"description"`
	Requirement       string       `json:"requirement"`
	BenefitTags       []string     `json:"benefit_tags"`
	Company           CompanyBrief `json:"company"`
	CompanyJobCount   int          `json:"company_job_count"`
	IsFavorite        *bool        `json:"is_favorite"`
	ApplicationStatus *string      `json:"application_status"`
	SimilarJobIDs     []int64      `json:"similar_job_ids"`
}

// ListResult 分页信封。total 在 with_total=0 时省略。
type ListResult struct {
	List     []JobSummary `json:"list"`
	Total    *int         `json:"total,omitempty"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
	Stats    *Stats       `json:"stats,omitempty"`
}

// Stats 后台列表待办计数。
type Stats struct {
	PendingReview int `json:"pending_review"`
	Published     int `json:"published"`
	Rejected      int `json:"rejected"`
}

// ActionResult 状态动作结果。
type ActionResult struct {
	ID          int64   `json:"id"`
	Status      string  `json:"status"`
	RefreshedAt *string `json:"refreshed_at,omitempty"`
}

// BatchReviewResultItem 批量审核逐条结果。
type BatchReviewResultItem struct {
	JobID  int64  `json:"job_id"`
	OK     bool   `json:"ok"`
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Status string `json:"status,omitempty"`
}

// BatchReviewResult 批量审核总结果（HTTP 恒为 200）。
type BatchReviewResult struct {
	Succeeded int                     `json:"succeeded"`
	Failed    int                     `json:"failed"`
	Results   []BatchReviewResultItem `json:"results"`
}

// FieldError 字段级校验错误，对应 422 的 data.errors。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CreateRequest 创建职位。
type CreateRequest struct {
	Title           string      `json:"title"`
	CategoryID      int64       `json:"category_id"`
	EmploymentType  string      `json:"employment_type"`
	ExperienceLevel string      `json:"experience_level"`
	EducationLevel  string      `json:"education_level"`
	Salary          SalaryRange `json:"salary"`
	Headcount       int         `json:"headcount"`
	CityCode        string      `json:"city_code"`
	DistrictCode    string      `json:"district_code"`
	Address         string      `json:"address"`
	Longitude       float64     `json:"longitude"`
	Latitude        float64     `json:"latitude"`
	Description     string      `json:"description"`
	Requirement     string      `json:"requirement"`
	BenefitTags     []string    `json:"benefit_tags"`
	Submit          bool        `json:"submit"`
}

// UpdateRequest 局部更新，使用指针区分“未提供”和“置零”。
type UpdateRequest struct {
	Title           *string      `json:"title"`
	CategoryID      *int64       `json:"category_id"`
	EmploymentType  *string      `json:"employment_type"`
	ExperienceLevel *string      `json:"experience_level"`
	EducationLevel  *string      `json:"education_level"`
	Salary          *SalaryRange `json:"salary"`
	Headcount       *int         `json:"headcount"`
	CityCode        *string      `json:"city_code"`
	DistrictCode    *string      `json:"district_code"`
	Address         *string      `json:"address"`
	Longitude       *float64     `json:"longitude"`
	Latitude        *float64     `json:"latitude"`
	Description     *string      `json:"description"`
	Requirement     *string      `json:"requirement"`
	BenefitTags     *[]string    `json:"benefit_tags"`
	ExpiresAt       *string      `json:"expires_at"`
}

// ReviewRequest 审核通过备注。
type ReviewRequest struct {
	Remark string `json:"remark"`
}

// RejectRequest 审核驳回。
type RejectRequest struct {
	Remark string `json:"remark"`
}

// OfflineRequest 平台下架。
type OfflineRequest struct {
	Reason string `json:"reason"`
}

// CloseRequest 企业关闭职位。
type CloseRequest struct {
	Reason string `json:"reason"`
}

// BatchReviewRequest 批量审核。
type BatchReviewRequest struct {
	Action string  `json:"action"`
	JobIDs []int64 `json:"job_ids"`
	Remark string  `json:"remark"`
}
