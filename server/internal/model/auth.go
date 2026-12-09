// Package model 定义认证域使用的数据库行结构。
//
// 字段与 docs/db/schema.md 的列名一一对应，不做聚合或改名。
package model

import "time"

// User 对应 user 表（C 端求职者账号）。
type User struct {
	ID            int64      `orm:"id"`
	TenantID      int64      `orm:"tenant_id"`
	Mobile        string     `orm:"mobile"`
	PasswordHash  string     `orm:"password_hash"`
	Nickname      string     `orm:"nickname"`
	Avatar        string     `orm:"avatar"`
	Gender        string     `orm:"gender"`
	WechatOpenID  string     `orm:"wechat_openid"`
	WechatUnionID string     `orm:"wechat_unionid"`
	Status        string     `orm:"status"`
	LastLoginAt   *time.Time `orm:"last_login_at"`
	Email         *string    `orm:"email"`
	CreatedAt     time.Time  `orm:"created_at"`
	UpdatedAt     time.Time  `orm:"updated_at"`
}

// AdminUser 对应 admin_user 表（租户后台管理员）。
// tenant_id = 0 的行是平台级账号，仅平台登录使用。
type AdminUser struct {
	ID           int64      `orm:"id"`
	TenantID     int64      `orm:"tenant_id"`
	Username     string     `orm:"username"`
	PasswordHash string     `orm:"password_hash"`
	Name         string     `orm:"name"`
	Avatar       string     `orm:"avatar"`
	RoleID       int64      `orm:"role_id"`
	Status       string     `orm:"status"`
	LastLoginAt  *time.Time `orm:"last_login_at"`
	LastLoginIP  string     `orm:"last_login_ip"`
	Phone        string     `orm:"phone"`
	Email        string     `orm:"email"`
	TotpSecret   string     `orm:"totp_secret"`
	TotpEnabled  int        `orm:"totp_enabled"`
	TotpLastStep int64      `orm:"totp_last_step"`
	CreatedAt    time.Time  `orm:"created_at"`
	UpdatedAt    time.Time  `orm:"updated_at"`
}

// AdminRole 对应 admin_role 表。
type AdminRole struct {
	ID             int64     `orm:"id"`
	TenantID       int64     `orm:"tenant_id"`
	Name           string    `orm:"name"`
	Code           string    `orm:"code"`
	Description    *string   `orm:"description"`
	IsSystem       int       `orm:"is_system"`
	PermissionJSON *string   `orm:"permission_json"`
	Status         string    `orm:"status"`
	CreatedAt      time.Time `orm:"created_at"`
	UpdatedAt      time.Time `orm:"updated_at"`
}

// Company 对应 company 表。
type Company struct {
	ID             int64     `orm:"id"`
	TenantID       int64     `orm:"tenant_id"`
	Status         string    `orm:"status"`
	OwnerUserID    int64     `orm:"owner_user_id"`
	Name           string    `orm:"name"`
	ShortName      string    `orm:"short_name"`
	Logo           string    `orm:"logo"`
	IndustryID     int64     `orm:"industry_id"`
	Scale          string    `orm:"scale"`
	FinancingStage string    `orm:"financing_stage"`
	ProvinceCode   string    `orm:"province_code"`
	CityCode       string    `orm:"city_code"`
	DistrictCode   string    `orm:"district_code"`
	Address        string    `orm:"address"`
	Longitude      float64   `orm:"longitude"`
	Latitude       float64   `orm:"latitude"`
	Description    *string   `orm:"description"`
	BenefitTags    *string   `orm:"benefit_tags"`
	AdminRemark    string    `orm:"admin_remark"`
	CreatedAt      time.Time `orm:"created_at"`
	UpdatedAt      time.Time `orm:"updated_at"`
}

// CompanyUser 对应 company_user 表（企业端账号）。
type CompanyUser struct {
	ID           int64      `orm:"id"`
	TenantID     int64      `orm:"tenant_id"`
	CompanyID    int64      `orm:"company_id"`
	Username     string     `orm:"username"`
	Mobile       string     `orm:"mobile"`
	PasswordHash string     `orm:"password_hash"`
	Realname     string     `orm:"realname"`
	IsOwner      int        `orm:"is_owner"`
	Status       string     `orm:"status"`
	LastLoginAt  *time.Time `orm:"last_login_at"`
	TokenVersion int        `orm:"token_version"`
	CreatedAt    time.Time  `orm:"created_at"`
	UpdatedAt    time.Time  `orm:"updated_at"`
}

// CompanyAuth 对应 company_auth 表。
type CompanyAuth struct {
	ID                    int64      `orm:"id"`
	TenantID              int64      `orm:"tenant_id"`
	CompanyID             int64      `orm:"company_id"`
	LicenseNo             string     `orm:"license_no"`
	LicenseImage          string     `orm:"license_image"`
	LegalPerson           string     `orm:"legal_person"`
	CompanyType           string     `orm:"company_type"`
	RegisteredCapitalCent int64      `orm:"registered_capital_cent"`
	EstablishedOn         *string    `orm:"established_on"`
	ContactName           string     `orm:"contact_name"`
	ContactMobile         string     `orm:"contact_mobile"`
	Status                string     `orm:"status"`
	AuditRemark           string     `orm:"audit_remark"`
	AuditedBy             int64      `orm:"audited_by"`
	AuditedAt             *time.Time `orm:"audited_at"`
	CreatedAt             time.Time  `orm:"created_at"`
	UpdatedAt             time.Time  `orm:"updated_at"`
}

// CompanyImage 对应 company_image 表（企业相册）。
type CompanyImage struct {
	ID        int64  `orm:"id"`
	TenantID  int64  `orm:"tenant_id"`
	CompanyID int64  `orm:"company_id"`
	FileID    int64  `orm:"file_id"`
	URL       string `orm:"url"`
	Sort      int    `orm:"sort"`
	Status    string `orm:"status"`
}

// CompanyPackage 是 company_package_order 与全局 package 的连接结果，
// 用于工作台与后台展示当前有效套餐余量。
type CompanyPackage struct {
	OrderID         int64   `orm:"order_id"`
	PackageID       int64   `orm:"package_id"`
	Name            string  `orm:"name"`
	StartAt         *string `orm:"start_at"`
	EndAt           *string `orm:"end_at"`
	JobPostLimit    int     `orm:"job_post_limit"`
	JobPostUsed     int     `orm:"job_post_used"`
	JobRefreshLimit int     `orm:"job_refresh_limit"`
	JobRefreshUsed  int     `orm:"job_refresh_used"`
	ResumeViewLimit int     `orm:"resume_view_limit"`
	ResumeViewUsed  int     `orm:"resume_view_used"`
	BoostLimit      int     `orm:"boost_limit"`
	BoostUsed       int     `orm:"boost_used"`
}
