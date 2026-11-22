// Package model 存放职位域的数据库行结构与状态常量。
//
// 时间列统一以 UTC 的 "YYYY-MM-DD HH:MM:SS" 字符串读写，避免 sqlite 与 MySQL
// 驱动在 time.Time 绑定上的差异；对外输出时再转成 RFC3339 +08:00。
package model

// 职位状态，取值与 docs/api/openapi/job-posts.yaml 的 JobPostStatus 一致。
const (
	JobStatusDraft         = "draft"
	JobStatusPendingReview = "pending_review"
	JobStatusPublished     = "published"
	JobStatusRejected      = "rejected"
	JobStatusOffline       = "offline"
	JobStatusClosed        = "closed"
	JobStatusExpired       = "expired"
)

// 审核记录状态。job_audit_log.status 允许 approved/rejected，额外使用
// pending_review/offline/updated 记录状态迁移留痕。
const (
	AuditStatusApproved = "approved"
	AuditStatusRejected = "rejected"
)

// 雇佣类型。
const (
	EmploymentFullTime   = "full_time"
	EmploymentPartTime   = "part_time"
	EmploymentInternship = "internship"
)

// IsJobStatus 判断字符串是否为合法职位状态。
func IsJobStatus(status string) bool {
	switch status {
	case JobStatusDraft, JobStatusPendingReview, JobStatusPublished,
		JobStatusRejected, JobStatusOffline, JobStatusClosed, JobStatusExpired:
		return true
	}
	return false
}

// IsEmploymentType 判断雇佣类型是否合法。
func IsEmploymentType(value string) bool {
	switch value {
	case EmploymentFullTime, EmploymentPartTime, EmploymentInternship:
		return true
	}
	return false
}

// Job 对应 job 表。时间字段保持库内字符串形态。
type Job struct {
	ID                     int64   `orm:"id"                     json:"id"`
	TenantID               int64   `orm:"tenant_id"              json:"tenant_id"`
	Status                 string  `orm:"status"                 json:"status"`
	CompanyID              int64   `orm:"company_id"             json:"company_id"`
	PublisherCompanyUserID int64   `orm:"publisher_company_user_id" json:"publisher_company_user_id"`
	Title                  string  `orm:"title"                  json:"title"`
	CategoryID             int64   `orm:"category_id"            json:"category_id"`
	EmploymentType         string  `orm:"employment_type"        json:"employment_type"`
	ExperienceLevel        string  `orm:"experience_level"       json:"experience_level"`
	EducationLevel         string  `orm:"education_level"        json:"education_level"`
	SalaryMinCent          int64   `orm:"salary_min_cent"        json:"salary_min_cent"`
	SalaryMaxCent          int64   `orm:"salary_max_cent"        json:"salary_max_cent"`
	SalaryMonths           int     `orm:"salary_months"          json:"salary_months"`
	Headcount              int     `orm:"headcount"              json:"headcount"`
	CityCode               string  `orm:"city_code"              json:"city_code"`
	DistrictCode           string  `orm:"district_code"          json:"district_code"`
	Address                string  `orm:"address"                json:"address"`
	Longitude              float64 `orm:"longitude"             json:"longitude"`
	Latitude               float64 `orm:"latitude"              json:"latitude"`
	Description            string  `orm:"description"            json:"description"`
	Requirement            string  `orm:"requirement"            json:"requirement"`
	BenefitTags            string  `orm:"benefit_tags"           json:"benefit_tags"`
	IsTop                  int     `orm:"is_top"                 json:"is_top"`
	RefreshedAt            string  `orm:"refreshed_at"           json:"refreshed_at"`
	ViewCount              int     `orm:"view_count"             json:"view_count"`
	ApplyCount             int     `orm:"apply_count"            json:"apply_count"`
	ToppedUntil            string  `orm:"topped_until"           json:"topped_until"`
	PublishedAt            string  `orm:"published_at"           json:"published_at"`
	ExpiresAt              string  `orm:"expires_at"             json:"expires_at"`
	OfflineReason          string  `orm:"offline_reason"         json:"offline_reason"`
	CreatedAt              string  `orm:"created_at"             json:"created_at"`
	UpdatedAt              string  `orm:"updated_at"             json:"updated_at"`
	DeletedAt              string  `orm:"deleted_at"             json:"deleted_at"`
}

// Company 对应 company 表在职位域用到的列。
type JobCompany struct {
	ID           int64  `orm:"id"            json:"id"`
	TenantID     int64  `orm:"tenant_id"     json:"tenant_id"`
	Status       string `orm:"status"        json:"status"`
	Name         string `orm:"name"          json:"name"`
	ShortName    string `orm:"short_name"    json:"short_name"`
	Logo         string `orm:"logo"          json:"logo"`
	IndustryID   int64  `orm:"industry_id"   json:"industry_id"`
	Scale        string `orm:"scale"         json:"scale"`
	ProvinceCode string `orm:"province_code" json:"province_code"`
	CityCode     string `orm:"city_code"     json:"city_code"`
	DistrictCode string `orm:"district_code" json:"district_code"`
}

// CompanyUser 对应 company_user 表，用于把登录主体映射到企业。
type JobCompanyUser struct {
	ID        int64  `orm:"id"         json:"id"`
	TenantID  int64  `orm:"tenant_id"  json:"tenant_id"`
	CompanyID int64  `orm:"company_id" json:"company_id"`
	Username  string `orm:"username"   json:"username"`
	Realname  string `orm:"realname"   json:"realname"`
	Mobile    string `orm:"mobile"     json:"mobile"`
	Status    string `orm:"status"     json:"status"`
}

// Category 对应全局字典 job_category。
type JobCategory struct {
	ID       int64  `orm:"id"        json:"id"`
	ParentID int64  `orm:"parent_id" json:"parent_id"`
	Name     string `orm:"name"      json:"name"`
}

// Industry 对应全局字典 industry。
type JobIndustry struct {
	ID   int64  `orm:"id"   json:"id"`
	Name string `orm:"name" json:"name"`
}

// City 对应行政区划表 city（编码遵循 GB/T 2260）。
type JobCity struct {
	Code         string `orm:"code"          json:"code"`
	Name         string `orm:"name"          json:"name"`
	ProvinceCode string `orm:"province_code" json:"province_code"`
}

// AuditLog 对应 job_audit_log 表。
type JobAuditLog struct {
	ID              int64  `orm:"id"                json:"id"`
	JobID           int64  `orm:"job_id"            json:"job_id"`
	Status          string `orm:"status"            json:"status"`
	Remark          string `orm:"remark"            json:"remark"`
	OperatorAdminID int64  `orm:"operator_admin_id" json:"operator_admin_id"`
	CreatedAt       string `orm:"created_at"        json:"created_at"`
}
