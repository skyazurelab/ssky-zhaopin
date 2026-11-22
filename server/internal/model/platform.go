package model

// Tenant 对应平台 tenant 表。
type Tenant struct {
	ID             int64   `orm:"id"`
	Code           string  `orm:"code"`
	Name           string  `orm:"name"`
	ShortName      string  `orm:"short_name"`
	Status         string  `orm:"status"`
	PackageID      int64   `orm:"package_id"`
	ContactName    string  `orm:"contact_name"`
	ContactMobile  string  `orm:"contact_mobile"`
	ContactEmail   string  `orm:"contact_email"`
	PrimaryDomain  string  `orm:"primary_domain"`
	Remark         string  `orm:"remark"`
	DisabledReason string  `orm:"disabled_reason"`
	ExpiresAt      *string `orm:"expires_at"`
	GraceUntil     *string `orm:"grace_until"`
	TrialEndsAt    *string `orm:"trial_ends_at"`
	DeletedAt      *string `orm:"deleted_at"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}

// TenantDomain 对应 tenant_domain 表。
type TenantDomain struct {
	ID            int64   `orm:"id"`
	TenantID      int64   `orm:"tenant_id"`
	Host          string  `orm:"host"`
	Type          string  `orm:"type"`
	IsPrimary     int     `orm:"is_primary"`
	VerifyToken   string  `orm:"verify_token"`
	VerifiedAt    *string `orm:"verified_at"`
	SSLStatus     string  `orm:"ssl_status"`
	Status        string  `orm:"status"`
	LastError     string  `orm:"last_error"`
	LastCheckedAt *string `orm:"last_checked_at"`
	CreatedAt     string  `orm:"created_at"`
	UpdatedAt     string  `orm:"updated_at"`
}

// TenantQuota 对应 tenant_quota 表。
type TenantQuota struct {
	ID         int64   `orm:"id"`
	TenantID   int64   `orm:"tenant_id"`
	Resource   string  `orm:"resource"`
	LimitValue int64   `orm:"limit_value"`
	UsedValue  int64   `orm:"used_value"`
	Period     string  `orm:"period"`
	ResetAt    *string `orm:"reset_at"`
	CreatedAt  string  `orm:"created_at"`
	UpdatedAt  string  `orm:"updated_at"`
}

// TenantSubscription 对应 tenant_subscription 表。
type TenantSubscription struct {
	ID            int64   `orm:"id"`
	TenantID      int64   `orm:"tenant_id"`
	PackageID     int64   `orm:"package_id"`
	Status        string  `orm:"status"`
	StartAt       string  `orm:"start_at"`
	EndAt         *string `orm:"end_at"`
	GraceUntil    *string `orm:"grace_until"`
	AutoRenew     int     `orm:"auto_renew"`
	SourceOrderID string  `orm:"source_order_id"`
	Source        string  `orm:"source"`
	DurationDays  int     `orm:"duration_days"`
	AmountCent    int64   `orm:"amount_cent"`
	Remark        string  `orm:"remark"`
	CreatedAt     string  `orm:"created_at"`
	UpdatedAt     string  `orm:"updated_at"`
}

// TenantWechat 对应 tenant_wechat 表。
type TenantWechat struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	Channel        string  `orm:"channel"`
	AppID          string  `orm:"appid"`
	AppSecretEnc   string  `orm:"appsecret_enc"`
	Token          string  `orm:"token"`
	AESKeyEnc      string  `orm:"aes_key_enc"`
	MchID          string  `orm:"mch_id"`
	MchKeyEnc      string  `orm:"mch_key_enc"`
	CertPath       string  `orm:"cert_path"`
	TemplateIDs    *string `orm:"template_ids_json"`
	Status         string  `orm:"status"`
	OpenPlatformID string  `orm:"open_platform_appid"`
	UnionIDReady   int     `orm:"unionid_ready"`
	KeyVersion     int     `orm:"key_version"`
	VerifiedAt     *string `orm:"verified_at"`
	LastError      string  `orm:"last_error"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}

// ImpersonationLog 对应 platform_impersonation_log 表。
type ImpersonationLog struct {
	ID                string  `orm:"id"`
	TenantID          int64   `orm:"tenant_id"`
	TenantName        string  `orm:"tenant_name"`
	PlatformAdminID   int64   `orm:"platform_admin_id"`
	PlatformAdminName string  `orm:"platform_admin_name"`
	TicketID          string  `orm:"ticket_id"`
	Scope             string  `orm:"scope"`
	Target            string  `orm:"target"`
	Status            string  `orm:"status"`
	Reason            string  `orm:"reason"`
	StartedAt         string  `orm:"started_at"`
	ExpiresAt         *string `orm:"expires_at"`
	EndedAt           *string `orm:"ended_at"`
	DurationSec       int     `orm:"duration_sec"`
	IP                string  `orm:"ip"`
	UserAgent         string  `orm:"user_agent"`
	CreatedAt         string  `orm:"created_at"`
	UpdatedAt         string  `orm:"updated_at"`
}

// PlatformAuditLog 对应 platform_audit_log 表。
type PlatformAuditLog struct {
	ID           int64   `orm:"id"`
	OperatorID   int64   `orm:"operator_id"`
	OperatorName string  `orm:"operator_name"`
	Action       string  `orm:"action"`
	TargetType   string  `orm:"target_type"`
	TargetID     string  `orm:"target_id"`
	DetailJSON   *string `orm:"detail_json"`
	IP           string  `orm:"ip"`
	UserAgent    string  `orm:"user_agent"`
	CreatedAt    string  `orm:"created_at"`
	UpdatedAt    string  `orm:"updated_at"`
}
