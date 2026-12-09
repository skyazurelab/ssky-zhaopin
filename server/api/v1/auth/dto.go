// Package auth 定义认证域四个端的 HTTP 请求与响应结构。
//
// 字段名严格对应 docs/api/openapi/auth.yaml 与 companies.yaml 的 CompanyAuthInfo，
// 不在此包做业务校验，解析与校验由 internal/modules/auth 负责。
package auth

// MobileLoginRequest 是 C 端手机号登录请求，password / sms_code 二选一。
type MobileLoginRequest struct {
	Mobile   string `json:"mobile"`
	Password string `json:"password"`
	SmsCode  string `json:"sms_code"`
}

// SmsCodeRequest 是发送验证码请求，scene 取值 login / register / reset。
type SmsCodeRequest struct {
	Mobile       string `json:"mobile"`
	Scene        string `json:"scene"`
	CaptchaToken string `json:"captcha_token"`
}

// RegisterRequest 是 C 端手机号注册请求。
type RegisterRequest struct {
	Mobile     string `json:"mobile"`
	SmsCode    string `json:"sms_code"`
	Password   string `json:"password"`
	Nickname   string `json:"nickname"`
	InviteCode string `json:"invite_code"`
}

// WechatLoginRequest 是微信小程序登录请求。
type WechatLoginRequest struct {
	Code       string `json:"code"`
	PhoneCode  string `json:"phone_code"`
	InviteCode string `json:"invite_code"`
}

// PasswordResetRequest 是通过短信验证码重置密码。
type PasswordResetRequest struct {
	Mobile      string `json:"mobile"`
	SmsCode     string `json:"sms_code"`
	NewPassword string `json:"new_password"`
}

// AdminLoginRequest 是租户后台登录请求。
type AdminLoginRequest struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captcha_token"`
}

// CompanyLoginRequest 是企业端登录请求。
type CompanyLoginRequest struct {
	Mobile   string `json:"mobile"`
	Password string `json:"password"`
}

// CompanyRegisterRequest 是企业注册请求，成功后自动创建企业与主账号。
type CompanyRegisterRequest struct {
	Mobile      string `json:"mobile"`
	SmsCode     string `json:"sms_code"`
	Password    string `json:"password"`
	CompanyName string `json:"company_name"`
	ContactName string `json:"contact_name"`
}

// PlatformLoginRequest 是平台后台登录请求。
type PlatformLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TotpCode string `json:"totp_code"`
}

// RefreshRequest 是所有端共用的刷新请求。
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// LogoutRequest 是登出请求，可选携带 refresh_token 一并吊销。
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// TenantSummary 是响应里的租户摘要。
type TenantSummary struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// UserSummary 是响应里的当前账号摘要。
type UserSummary struct {
	ID           int64  `json:"id"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	MobileMasked string `json:"mobile_masked,omitempty"`
}

// LoginResult 与 LoginOK 响应完全对应。
type LoginResult struct {
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token"`
	TokenType    string        `json:"token_type"`
	ExpiresIn    int           `json:"expires_in"`
	Scope        string        `json:"scope"`
	Tenant       TenantSummary `json:"tenant"`
	User         UserSummary   `json:"user"`
}

// RefreshResult 是 refresh 接口结果；代登录只读会话额外带回只读标记与整体到期时间。
type RefreshResult struct {
	LoginResult
	Readonly        bool   `json:"readonly"`
	ImpersonationID string `json:"impersonation_id,omitempty"`
	ExpiresAt       string `json:"expires_at,omitempty"`
}

// MeResult 与 MeOK 响应完全对应。
type MeResult struct {
	User        UserSummary   `json:"user"`
	Tenant      TenantSummary `json:"tenant"`
	Scope       string        `json:"scope"`
	Roles       []string      `json:"roles"`
	Permissions []string      `json:"permissions"`
}

// SmsCodeResult 是验证码发送结果。
type SmsCodeResult struct {
	ExpiresIn int `json:"expires_in"`
}

// ErrorItem 是 422 响应 data.errors 的单条结构。
type ErrorItem struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ValidationData 是 422 响应的 data 结构。
type ValidationData struct {
	Errors []ErrorItem `json:"errors"`
}

// CompanyAuthSubmitRequest 是 PUT /company/v1/company-auth 的请求体。
//
// company_type / registered_capital_cent / established_on 在契约中存在，
// 但当前 company_auth 表没有对应列（见 docs/db/schema.md），暂不落库，读取时返回 null。
type CompanyAuthSubmitRequest struct {
	LicenseNo             string `json:"license_no"`
	LicenseImageFileID    int64  `json:"license_image_file_id"`
	LegalPerson           string `json:"legal_person"`
	CompanyType           string `json:"company_type"`
	RegisteredCapitalCent *int64 `json:"registered_capital_cent"`
	EstablishedOn         string `json:"established_on"`
	ContactName           string `json:"contact_name"`
	ContactMobile         string `json:"contact_mobile"`
}

// CityBrief 是行政区划摘要，对应 components.yaml#CityBrief。
type CityBrief struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	ProvinceCode *string `json:"province_code"`
	DistrictCode *string `json:"district_code,omitempty"`
	DistrictName *string `json:"district_name,omitempty"`
}

// ProfileUpdateRequest 是 PUT /api/v1/profile 的请求体。
// 全量提交：未传或 null 表示清空；nickname / gender / job_status 必填。
type ProfileUpdateRequest struct {
	Nickname  string     `json:"nickname"`
	AvatarURL *string    `json:"avatar_url"`
	Gender    string     `json:"gender"`
	Birthday  *string    `json:"birthday"`
	City      *CityBrief `json:"city"`
	Email     *string    `json:"email"`
	JobStatus string     `json:"job_status"`
}

// Profile 与 ProfileOK 响应 data 对应。
type Profile struct {
	ID           int64      `json:"id"`
	Nickname     string     `json:"nickname"`
	AvatarURL    *string    `json:"avatar_url"`
	Gender       string     `json:"gender"`
	Birthday     *string    `json:"birthday"`
	City         *CityBrief `json:"city"`
	Email        *string    `json:"email"`
	JobStatus    string     `json:"job_status"`
	MobileMasked string     `json:"mobile_masked"`
	UpdatedAt    string     `json:"updated_at"`
}

// PasswordChangeRequest 是 PUT /api/v1/profile/password 的请求体。
// 首次设置密码（微信注册账号）时 old_password 传空字符串。
type PasswordChangeRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// CompanyAuthInfo 与 CompanyAuthOK 响应 data 对应。
type CompanyAuthInfo struct {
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

// ImpersonationRequest 是平台进入票据兑换请求；ticket 也可放在查询参数。
type ImpersonationRequest struct {
	Ticket string `json:"ticket"`
}

// ImpersonationOperator 是发起代登录的平台管理员摘要。
type ImpersonationOperator struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ImpersonationResult 是代登录兑换结果。
// 代登录不下发 refresh_token：票据一次性，过期后需平台重新签发。
type ImpersonationResult struct {
	AccessToken     string                `json:"access_token"`
	RefreshToken    string                `json:"refresh_token"`
	TokenType       string                `json:"token_type"`
	ExpiresIn       int                   `json:"expires_in"`
	Scope           string                `json:"scope"`
	Tenant          TenantSummary         `json:"tenant"`
	User            UserSummary           `json:"user"`
	Readonly        bool                  `json:"readonly"`
	ImpersonationID string                `json:"impersonation_id"`
	TicketID        string                `json:"ticket_id"`
	Operator        ImpersonationOperator `json:"operator"`
	ExpiresAt       string                `json:"expires_at"`
}
