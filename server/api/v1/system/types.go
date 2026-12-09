// Package system 定义系统支撑域的请求与响应 DTO。
package system

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UserSummary 是审计与配置里的操作人摘要。
type UserSummary struct {
	ID           int64  `json:"id"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	MobileMasked string `json:"mobile_masked,omitempty"`
}

// SiteSettings 是站点配置。
type SiteSettings struct {
	Name           string `json:"name"`
	LogoURL        string `json:"logo_url"`
	FaviconURL     string `json:"favicon_url"`
	SEOTitle       string `json:"seo_title"`
	SEOKeywords    string `json:"seo_keywords"`
	SEODescription string `json:"seo_description"`
}

// ContactSettings 是联系方式配置。
type ContactSettings struct {
	ServicePhone  string   `json:"service_phone"`
	ServiceWechat string   `json:"service_wechat"`
	ServiceEmail  string   `json:"service_email"`
	WorkTime      string   `json:"work_time"`
	Address       string   `json:"address"`
	Longitude     *float64 `json:"longitude"`
	Latitude      *float64 `json:"latitude"`
}

// RecruitSettings 是招聘规则配置。
type RecruitSettings struct {
	JobReviewRequired       bool   `json:"job_review_required"`
	JobExpireDays           int    `json:"job_expire_days"`
	ResumeVisibilityDefault string `json:"resume_visibility_default"`
	AllowAnonymousApply     bool   `json:"allow_anonymous_apply"`
	MaxJobPostsPerCompany   int    `json:"max_job_posts_per_company"`
}

// NotifySettings 是通知开关配置。
type NotifySettings struct {
	SMSEnabled             bool `json:"sms_enabled"`
	EmailEnabled           bool `json:"email_enabled"`
	WechatSubscribeEnabled bool `json:"wechat_subscribe_enabled"`
	DailySMSLimit          int  `json:"daily_sms_limit"`
}

// TenantSettings 是租户配置聚合。
type TenantSettings struct {
	Site      SiteSettings    `json:"site"`
	Contact   ContactSettings `json:"contact"`
	Recruit   RecruitSettings `json:"recruit"`
	Notify    NotifySettings  `json:"notify"`
	UpdatedAt *string         `json:"updated_at"`
	UpdatedBy *UserSummary    `json:"updated_by"`
}

// SiteSettingsPatch 是站点配置的部分更新。
type SiteSettingsPatch struct {
	Name           *string `json:"name"`
	LogoURL        *string `json:"logo_url"`
	FaviconURL     *string `json:"favicon_url"`
	SEOTitle       *string `json:"seo_title"`
	SEOKeywords    *string `json:"seo_keywords"`
	SEODescription *string `json:"seo_description"`
}

// ContactSettingsPatch 是联系方式配置的部分更新。
type ContactSettingsPatch struct {
	ServicePhone  *string  `json:"service_phone"`
	ServiceWechat *string  `json:"service_wechat"`
	ServiceEmail  *string  `json:"service_email"`
	WorkTime      *string  `json:"work_time"`
	Address       *string  `json:"address"`
	Longitude     *float64 `json:"longitude"`
	Latitude      *float64 `json:"latitude"`
}

// RecruitSettingsPatch 是招聘规则的部分更新。
type RecruitSettingsPatch struct {
	JobReviewRequired       *bool   `json:"job_review_required"`
	JobExpireDays           *int    `json:"job_expire_days"`
	ResumeVisibilityDefault *string `json:"resume_visibility_default"`
	AllowAnonymousApply     *bool   `json:"allow_anonymous_apply"`
	MaxJobPostsPerCompany   *int    `json:"max_job_posts_per_company"`
}

// NotifySettingsPatch 是通知开关的部分更新。
type NotifySettingsPatch struct {
	SMSEnabled             *bool `json:"sms_enabled"`
	EmailEnabled           *bool `json:"email_enabled"`
	WechatSubscribeEnabled *bool `json:"wechat_subscribe_enabled"`
	DailySMSLimit          *int  `json:"daily_sms_limit"`
}

// SettingsUpdateRequest 是租户配置的部分更新请求。
type SettingsUpdateRequest struct {
	Site    *SiteSettingsPatch    `json:"site"`
	Contact *ContactSettingsPatch `json:"contact"`
	Recruit *RecruitSettingsPatch `json:"recruit"`
	Notify  *NotifySettingsPatch  `json:"notify"`
}

// AppDownload 是应用下载地址。
type AppDownload struct {
	IOSURL     *string `json:"ios_url"`
	AndroidURL *string `json:"android_url"`
}

// AppShare 是分享卡片配置。
type AppShare struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	URL         *string `json:"url"`
}

// AppFeatures 是功能开关。
type AppFeatures struct {
	Live         bool `json:"live"`
	RedPacket    bool `json:"red_packet"`
	Distribution bool `json:"distribution"`
	JobFair      bool `json:"job_fair"`
}

// AgreementRef 是协议版本引用。
type AgreementRef struct {
	Code    string `json:"code"`
	Title   string `json:"title"`
	Version int    `json:"version"`
}

// AppConfig 是 C 端启动配置。
type AppConfig struct {
	AppName               string         `json:"app_name"`
	CompanyName           string         `json:"company_name"`
	ICPNo                 *string        `json:"icp_no"`
	CustomerServicePhone  *string        `json:"customer_service_phone"`
	CustomerServiceWechat *string        `json:"customer_service_wechat"`
	WorkTime              *string        `json:"work_time"`
	Download              AppDownload    `json:"download"`
	Share                 AppShare       `json:"share"`
	Features              AppFeatures    `json:"features"`
	Agreements            []AgreementRef `json:"agreements"`
	UpdatedAt             string         `json:"updated_at"`
}

// DashboardCounts 是工作台计数。
type DashboardCounts struct {
	PendingJobPosts       int `json:"pending_job_posts"`
	PendingCompanies      int `json:"pending_companies"`
	PendingComplaints     int `json:"pending_complaints"`
	OpenFeedback          int `json:"open_feedback"`
	ApplicationsToday     int `json:"applications_today"`
	ActiveJobPosts        int `json:"active_job_posts"`
	ActiveCompanies       int `json:"active_companies"`
	ExpiringSubscriptions int `json:"expiring_subscriptions"`
}

// DashboardTodo 是工作台待办卡片。
type DashboardTodo struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Count    int    `json:"count"`
	Path     string `json:"path"`
	Priority string `json:"priority"`
}

// TrendPoint 是一天的趋势点。
type TrendPoint struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// AdminDashboard 是工作台聚合结果。
type AdminDashboard struct {
	Days              int             `json:"days"`
	Counts            DashboardCounts `json:"counts"`
	Todos             []DashboardTodo `json:"todos"`
	ApplicationsTrend []TrendPoint    `json:"applications_trend"`
	NewCompaniesTrend []TrendPoint    `json:"new_companies_trend"`
	GeneratedAt       string          `json:"generated_at"`
}

// TenantAuditLog 是租户审计日志条目。
type TenantAuditLog struct {
	ID         int64          `json:"id"`
	Operator   *UserSummary   `json:"operator"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   *string        `json:"target_id"`
	Detail     map[string]any `json:"detail"`
	IP         *string        `json:"ip"`
	UserAgent  *string        `json:"user_agent"`
	CreatedAt  string         `json:"created_at"`
}

// AuditLogPage 是审计日志分页。
type AuditLogPage struct {
	List     []TenantAuditLog `json:"list"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// AsyncTask 是异步任务状态。
type AsyncTask struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Status     string  `json:"status"`
	Progress   int     `json:"progress"`
	ResultURL  *string `json:"result_url"`
	Error      *string `json:"error"`
	Retryable  bool    `json:"retryable"`
	CreatedAt  string  `json:"created_at"`
	StartedAt  *string `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
}
