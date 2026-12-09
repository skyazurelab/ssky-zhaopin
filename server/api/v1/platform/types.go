// Package platform 定义平台管理端的请求与响应 DTO。
package platform

// Tenant 是平台视角的租户。
type Tenant struct {
	ID                 int64   `json:"id"`
	Code               string  `json:"code"`
	Name               string  `json:"name"`
	Status             string  `json:"status"`
	ContactName        *string `json:"contact_name"`
	ContactPhone       *string `json:"contact_phone"`
	Remark             *string `json:"remark"`
	PackageID          *int64  `json:"package_id"`
	PackageName        *string `json:"package_name"`
	SubscriptionStatus *string `json:"subscription_status"`
	SubscriptionEndAt  *string `json:"subscription_end_at"`
	PrimaryDomain      *string `json:"primary_domain"`
	DomainCount        int     `json:"domain_count"`
	AdminCount         int     `json:"admin_count"`
	CompanyCount       int     `json:"company_count"`
	UserCount          int     `json:"user_count"`
	DisabledReason     *string `json:"disabled_reason"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// TenantPage 是租户分页。
type TenantPage struct {
	List     []Tenant `json:"list"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// TenantCreateRequest 是开通租户请求。
type TenantCreateRequest struct {
	Name          string `json:"name"`
	Code          string `json:"code"`
	ContactName   string `json:"contact_name"`
	ContactPhone  string `json:"contact_phone"`
	AdminName     string `json:"admin_name"`
	AdminPhone    string `json:"admin_phone"`
	AdminPassword string `json:"admin_password"`
	PackageID     *int64 `json:"package_id"`
}

// TenantInitialAdmin 是创建租户时返回的初始管理员。
type TenantInitialAdmin struct {
	Username        string  `json:"username"`
	Phone           string  `json:"phone"`
	InitialPassword *string `json:"initial_password"`
}

// TenantCreateResult 是开通租户结果。
type TenantCreateResult struct {
	Tenant
	DefaultHost  string              `json:"default_host"`
	InitialAdmin *TenantInitialAdmin `json:"initial_admin"`
}

// TenantUpdateRequest 是修改租户资料请求；nil 表示不修改。
type TenantUpdateRequest struct {
	Name         *string `json:"name"`
	ContactName  *string `json:"contact_name"`
	ContactPhone *string `json:"contact_phone"`
	Remark       *string `json:"remark"`
}

// TenantAction 是停用/启用结果。
type TenantAction struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

// DNSRecord 是域名校验需要的 DNS 记录。
type DNSRecord struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Domain 是租户域名。
type Domain struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	Host          string     `json:"host"`
	Type          string     `json:"type"`
	Status        string     `json:"status"`
	IsPrimary     bool       `json:"is_primary"`
	DNSRecord     *DNSRecord `json:"dns_record"`
	LastError     *string    `json:"last_error"`
	VerifiedAt    *string    `json:"verified_at"`
	LastCheckedAt *string    `json:"last_checked_at"`
	CreatedAt     string     `json:"created_at"`
}

// DomainList 是域名列表。
type DomainList struct {
	List []Domain `json:"list"`
}

// DomainCreateRequest 是绑定域名请求。
type DomainCreateRequest struct {
	Host      string `json:"host"`
	IsPrimary bool   `json:"is_primary"`
}

// PackageQuota 是套餐配额；nil 表示不限。
type PackageQuota struct {
	JobPostLimit    *int `json:"job_post_limit"`
	ResumeViewLimit *int `json:"resume_view_limit"`
	BoostCount      *int `json:"boost_count"`
	MemberLimit     *int `json:"member_limit"`
}

// PackageTemplate 是平台套餐模板。
type PackageTemplate struct {
	ID                int64        `json:"id"`
	Code              string       `json:"code"`
	Name              string       `json:"name"`
	Description       *string      `json:"description"`
	DurationDays      int          `json:"duration_days"`
	PriceCent         int64        `json:"price_cent"`
	OriginalPriceCent *int64       `json:"original_price_cent"`
	Quota             PackageQuota `json:"quota"`
	Features          []string     `json:"features"`
	Recommended       bool         `json:"recommended"`
	Status            string       `json:"status"`
	TenantCount       int          `json:"tenant_count"`
	Sort              int          `json:"sort"`
	CreatedAt         string       `json:"created_at"`
	UpdatedAt         string       `json:"updated_at"`
}

// PackagePage 是套餐分页。
type PackagePage struct {
	List     []PackageTemplate `json:"list"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// PackageUpsertRequest 是套餐新建/修改请求；修改时 nil 表示不变。
type PackageUpsertRequest struct {
	Code              *string       `json:"code"`
	Name              *string       `json:"name"`
	Description       *string       `json:"description"`
	DurationDays      *int          `json:"duration_days"`
	PriceCent         *int64        `json:"price_cent"`
	OriginalPriceCent *int64        `json:"original_price_cent"`
	Quota             *PackageQuota `json:"quota"`
	Features          *[]string     `json:"features"`
	Recommended       *bool         `json:"recommended"`
	Sort              *int          `json:"sort"`
	Status            *string       `json:"status"`
}

// QuotaItem 是租户单项配额。
type QuotaItem struct {
	Resource  string  `json:"resource"`
	Limit     *int64  `json:"limit"`
	Used      int64   `json:"used"`
	Remaining *int64  `json:"remaining"`
	ResetAt   *string `json:"reset_at"`
}

// QuotaList 是租户配额列表。
type QuotaList struct {
	List []QuotaItem `json:"list"`
}

// QuotaUpdateItem 是单项配额调整。
type QuotaUpdateItem struct {
	Resource string `json:"resource"`
	Limit    int64  `json:"limit"`
}

// QuotaUpdateRequest 是配额调整请求。
type QuotaUpdateRequest struct {
	Mode   string            `json:"mode"`
	Items  []QuotaUpdateItem `json:"items"`
	Reason string            `json:"reason"`
}

// Subscription 是平台视角的租户订阅。
type Subscription struct {
	ID           int64   `json:"id"`
	TenantID     int64   `json:"tenant_id"`
	TenantName   string  `json:"tenant_name"`
	PackageID    int64   `json:"package_id"`
	PackageName  string  `json:"package_name"`
	Status       string  `json:"status"`
	Source       string  `json:"source"`
	StartAt      string  `json:"start_at"`
	EndAt        string  `json:"end_at"`
	DurationDays int     `json:"duration_days"`
	AmountCent   *int64  `json:"amount_cent"`
	Remark       *string `json:"remark"`
	CreatedAt    string  `json:"created_at"`
}

// SubscriptionPage 是订阅分页。
type SubscriptionPage struct {
	List     []Subscription `json:"list"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// SubscriptionGrantRequest 是手工开通/续费请求。
type SubscriptionGrantRequest struct {
	PackageID    int64   `json:"package_id"`
	DurationDays *int    `json:"duration_days"`
	StartAt      *string `json:"start_at"`
	Remark       string  `json:"remark"`
}

// SubscriptionAction 是取消订阅结果。
type SubscriptionAction struct {
	ID      int64   `json:"id"`
	Status  string  `json:"status"`
	EndedAt *string `json:"ended_at"`
}

// WechatAccountConfig 是脱敏后的微信账号配置。
type WechatAccountConfig struct {
	AppID           *string `json:"app_id"`
	AppSecretMasked *string `json:"app_secret_masked"`
	VerifiedAt      *string `json:"verified_at"`
	UnionIDReady    bool    `json:"unionid_ready"`
	LastError       *string `json:"last_error"`
}

// WechatConfig 是租户微信配置。
type WechatConfig struct {
	TenantID        int64                `json:"tenant_id"`
	OfficialAccount *WechatAccountConfig `json:"official_account"`
	MiniProgram     *WechatAccountConfig `json:"mini_program"`
	UpdatedAt       string               `json:"updated_at"`
}

// WechatAccountUpdate 是单个渠道的写入项。
type WechatAccountUpdate struct {
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
	Token     string `json:"token"`
}

// WechatConfigUpdateRequest 是保存微信配置请求。
type WechatConfigUpdateRequest struct {
	OfficialAccount *WechatAccountUpdate `json:"official_account"`
	MiniProgram     *WechatAccountUpdate `json:"mini_program"`
}

// WechatVerifyItem 是单个渠道校验结果。
type WechatVerifyItem struct {
	OK           bool    `json:"ok"`
	UnionIDReady bool    `json:"unionid_ready"`
	Error        *string `json:"error"`
}

// WechatVerifyResult 是微信配置校验结果。
type WechatVerifyResult struct {
	OfficialAccount WechatVerifyItem `json:"official_account"`
	MiniProgram     WechatVerifyItem `json:"mini_program"`
}

// OperatorSummary 是平台操作人摘要。
type OperatorSummary struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

// Impersonation 是代登录记录。
type Impersonation struct {
	ID         string          `json:"id"`
	TenantID   int64           `json:"tenant_id"`
	TenantName string          `json:"tenant_name"`
	Operator   OperatorSummary `json:"operator"`
	Target     string          `json:"target"`
	Status     string          `json:"status"`
	Reason     string          `json:"reason"`
	ExpiresAt  string          `json:"expires_at"`
	UsedAt     *string         `json:"used_at"`
	CreatedAt  string          `json:"created_at"`
}

// ImpersonationPage 是代登录记录分页。
type ImpersonationPage struct {
	List     []Impersonation `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// ImpersonationCreateRequest 是签发进入票据请求。
type ImpersonationCreateRequest struct {
	Reason string `json:"reason"`
	Target string `json:"target"`
}

// ImpersonationCreateResult 是签发结果。
type ImpersonationCreateResult struct {
	Impersonation
	Ticket   string `json:"ticket"`
	LoginURL string `json:"login_url"`
}

// AuditLog 是平台审计日志。
type AuditLog struct {
	ID         int64            `json:"id"`
	Operator   *OperatorSummary `json:"operator"`
	Action     string           `json:"action"`
	TargetType string           `json:"target_type"`
	TargetID   *string          `json:"target_id"`
	Detail     map[string]any   `json:"detail"`
	IP         *string          `json:"ip"`
	UserAgent  *string          `json:"user_agent"`
	CreatedAt  string           `json:"created_at"`
}

// AuditLogPage 是平台审计分页。
type AuditLogPage struct {
	List     []AuditLog `json:"list"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

// MenuItem 是平台控制台菜单项，按当前账号权限过滤。
type MenuItem struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Icon       *string    `json:"icon"`
	Sort       int        `json:"sort"`
	Permission *string    `json:"permission"`
	Children   []MenuItem `json:"children"`
}

// MenuList 是平台菜单响应。
type MenuList struct {
	List []MenuItem `json:"list"`
}
