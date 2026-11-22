// Package companies 定义企业域的请求与响应 DTO。
//
// 字段与 docs/api/openapi/companies.yaml 一一对应：金额一律整数分，
// 时间一律 RFC3339（+08:00），可空字段用指针表达 null。
package companies

import (
	jobposts "recruit/server/api/v1/jobposts"
)

// IndustryBrief 是行业摘要。
type IndustryBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CityBrief 是行政区划摘要。
type CityBrief struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// CompanySummary 是企业列表与嵌入其它对象的最小集合。
type CompanySummary struct {
	ID             int64          `json:"id"`
	Name           string         `json:"name"`
	ShortName      string         `json:"short_name,omitempty"`
	LogoURL        *string        `json:"logo_url"`
	Industry       *IndustryBrief `json:"industry,omitempty"`
	Scale          string         `json:"scale,omitempty"`
	FinancingStage string         `json:"financing_stage,omitempty"`
	City           *CityBrief     `json:"city,omitempty"`
	Verified       bool           `json:"verified"`
	Status         string         `json:"status"`
	JobCount       int            `json:"job_count"`
	CreatedAt      string         `json:"created_at"`
}

// CompanyImage 是企业相册项。
type CompanyImage struct {
	FileID int64  `json:"file_id"`
	URL    string `json:"url"`
	Sort   int    `json:"sort"`
}

// Geo 是企业经纬度。
type Geo struct {
	Longitude *float64 `json:"longitude"`
	Latitude  *float64 `json:"latitude"`
}

// CompanyProfile 是企业完整资料。
type CompanyProfile struct {
	CompanySummary
	Address     *string        `json:"address"`
	Geo         *Geo           `json:"geo"`
	Description *string        `json:"description"`
	BenefitTags []string       `json:"benefit_tags"`
	Images      []CompanyImage `json:"images"`
	AuthStatus  string         `json:"auth_status"`
	UpdatedAt   string         `json:"updated_at"`
}

// CompanyDetail 是 C 端企业主页聚合结果。
type CompanyDetail struct {
	Company        CompanyProfile        `json:"company"`
	ActiveJobCount int                   `json:"active_job_count"`
	Jobs           []jobposts.JobSummary `json:"jobs"`
	IsFavorite     *bool                 `json:"is_favorite"`
}

// CompanyListResult 是企业列表结果。
type CompanyListResult struct {
	List     []CompanySummary `json:"list"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// CompanyProfileUpdateRequest 是资料局部更新请求。
type CompanyProfileUpdateRequest struct {
	Name           *string   `json:"name"`
	ShortName      *string   `json:"short_name"`
	LogoFileID     *int64    `json:"logo_file_id"`
	IndustryID     *int64    `json:"industry_id"`
	Scale          *string   `json:"scale"`
	FinancingStage *string   `json:"financing_stage"`
	CityCode       *string   `json:"city_code"`
	DistrictCode   *string   `json:"district_code"`
	Address        *string   `json:"address"`
	Longitude      *float64  `json:"longitude"`
	Latitude       *float64  `json:"latitude"`
	Description    *string   `json:"description"`
	BenefitTags    *[]string `json:"benefit_tags"`
	ImageFileIDs   *[]int64  `json:"image_file_ids"`
}

// AuthInfo 是企业认证信息（企业端与后台共用）。
type AuthInfo struct {
	Status                string  `json:"status"`
	LicenseNo             *string `json:"license_no"`
	LicenseImageURL       *string `json:"license_image_url"`
	LegalPerson           *string `json:"legal_person"`
	CompanyType           *string `json:"company_type"`
	RegisteredCapitalCent *int64  `json:"registered_capital_cent"`
	EstablishedOn         *string `json:"established_on"`
	ContactName           *string `json:"contact_name"`
	ContactMobile         *string `json:"contact_mobile"`
	Remark                *string `json:"remark"`
	SubmittedAt           *string `json:"submitted_at"`
	ReviewedAt            *string `json:"reviewed_at"`
	ReviewerName          *string `json:"reviewer_name"`
}

// Member 是企业子账号。
type Member struct {
	ID           int64   `json:"id"`
	Username     string  `json:"username"`
	Realname     string  `json:"realname"`
	MobileMasked string  `json:"mobile_masked"`
	IsOwner      bool    `json:"is_owner"`
	Status       string  `json:"status"`
	LastLoginAt  *string `json:"last_login_at"`
	CreatedAt    string  `json:"created_at"`
}

// MemberListResult 是子账号列表结果。
type MemberListResult struct {
	List  []Member `json:"list"`
	Total int      `json:"total"`
}

// MemberCreateRequest 是新增子账号请求。
type MemberCreateRequest struct {
	Username string `json:"username"`
	Mobile   string `json:"mobile"`
	Password string `json:"password"`
	Realname string `json:"realname"`
}

// MemberUpdateRequest 是子账号局部更新请求。
type MemberUpdateRequest struct {
	Realname *string `json:"realname"`
	Status   *string `json:"status"`
}

// ResetPasswordRequest 是重置子账号密码请求。
type ResetPasswordRequest struct {
	Password string `json:"password"`
}

// PackageBrief 是企业当前有效套餐余量；limit=0 表示不限，故用 null 表达。
type PackageBrief struct {
	Name             string  `json:"name"`
	EndAt            *string `json:"end_at"`
	JobPostRemain    *int    `json:"job_post_remain"`
	JobRefreshRemain *int    `json:"job_refresh_remain"`
	ResumeViewRemain *int    `json:"resume_view_remain"`
}

// Todo 是工作台待办入口。
type Todo struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Count int    `json:"count"`
	Path  string `json:"path"`
}

// Dashboard 是企业工作台。
type Dashboard struct {
	RecruitingJobCount    int           `json:"recruiting_job_count"`
	TodayApplyCount       int           `json:"today_apply_count"`
	PendingApplyCount     int           `json:"pending_apply_count"`
	PendingInterviewCount int           `json:"pending_interview_count"`
	UnreadMessageCount    int           `json:"unread_message_count"`
	Package               *PackageBrief `json:"package"`
	Todos                 []Todo        `json:"todos"`
}

// OwnerBrief 是企业主账号摘要。
type OwnerBrief struct {
	ID           int64   `json:"id"`
	Username     string  `json:"username"`
	Realname     string  `json:"realname"`
	MobileMasked string  `json:"mobile_masked"`
	LastLoginAt  *string `json:"last_login_at"`
}

// JobStats 是后台企业的职位分布。
type JobStats struct {
	Total         int `json:"total"`
	Published     int `json:"published"`
	PendingReview int `json:"pending_review"`
	Offline       int `json:"offline,omitempty"`
}

// AdminCompany 是后台企业列表项。
type AdminCompany struct {
	CompanySummary
	Owner      *OwnerBrief   `json:"owner,omitempty"`
	LicenseNo  *string       `json:"license_no"`
	AuthStatus string        `json:"auth_status"`
	JobStats   *JobStats     `json:"job_stats,omitempty"`
	Package    *PackageBrief `json:"package"`
}

// AdminCompanyDetail 是后台企业详情。
type AdminCompanyDetail struct {
	Profile   CompanyProfile `json:"profile"`
	Owner     *OwnerBrief    `json:"owner,omitempty"`
	Auth      AuthInfo       `json:"auth"`
	JobStats  *JobStats      `json:"job_stats,omitempty"`
	Package   *PackageBrief  `json:"package"`
	CreatedAt string         `json:"created_at"`
}

// AdminCompanyListStats 是后台列表头部统计。
type AdminCompanyListStats struct {
	Total         int `json:"total"`
	Active        int `json:"active"`
	PendingReview int `json:"pending_review"`
}

// AdminCompanyListResult 是后台企业列表结果。
type AdminCompanyListResult struct {
	List     []AdminCompany         `json:"list"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	Stats    *AdminCompanyListStats `json:"stats,omitempty"`
}

// AdminCompanyUpdateRequest 是后台启停与备注请求。
type AdminCompanyUpdateRequest struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

// ReviewRequest 是单条审核请求（approve 可空体）。
type ReviewRequest struct {
	Remark string `json:"remark"`
}

// ActionResult 是审核/启停后的状态回执。
type ActionResult struct {
	ID         int64  `json:"id"`
	Status     string `json:"status"`
	AuthStatus string `json:"auth_status"`
}

// BatchReviewRequest 是批量审核请求。
type BatchReviewRequest struct {
	Action     string  `json:"action"`
	CompanyIDs []int64 `json:"company_ids"`
	Remark     string  `json:"remark"`
}

// BatchReviewItem 是批量审核的单条结果。
type BatchReviewItem struct {
	ID     int64  `json:"id"`
	OK     bool   `json:"ok"`
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Status string `json:"status,omitempty"`
}

// BatchReviewResult 是批量审核结果。
type BatchReviewResult struct {
	Succeeded int               `json:"succeeded"`
	Failed    int               `json:"failed"`
	Results   []BatchReviewItem `json:"results"`
}

// FieldError 是字段级校验错误明细。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}
