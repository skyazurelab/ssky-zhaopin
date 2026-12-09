// Package orders 定义交易域的请求与响应 DTO。
package orders

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PackageQuota 是套餐配额；nil 表示不限。
type PackageQuota struct {
	JobPostLimit    *int `json:"job_post_limit"`
	ResumeViewLimit *int `json:"resume_view_limit"`
	BoostCount      *int `json:"boost_count"`
	MemberLimit     *int `json:"member_limit"`
}

// Package 是可购套餐。
type Package struct {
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
}

// PackageList 是套餐列表。
type PackageList struct {
	List []Package `json:"list"`
}

// QuotaUsage 是单项配额用量；Limit 为 nil 表示不限。
type QuotaUsage struct {
	Limit     *int `json:"limit"`
	Used      int  `json:"used"`
	Remaining *int `json:"remaining"`
}

// SubscriptionQuota 是订阅的四类配额。
type SubscriptionQuota struct {
	JobPost    QuotaUsage `json:"job_post"`
	ResumeView QuotaUsage `json:"resume_view"`
	Boost      QuotaUsage `json:"boost"`
	Member     QuotaUsage `json:"member"`
}

// Subscription 是当前生效订阅。
type Subscription struct {
	ID          int64             `json:"id"`
	PackageID   int64             `json:"package_id"`
	PackageName string            `json:"package_name"`
	Status      string            `json:"status"`
	StartAt     string            `json:"start_at"`
	EndAt       string            `json:"end_at"`
	AutoRenew   bool              `json:"auto_renew"`
	DaysLeft    int               `json:"days_left"`
	Quota       SubscriptionQuota `json:"quota"`
}

// AdminSubscription 是租户后台可见的企业订阅。
type AdminSubscription struct {
	ID          int64             `json:"id"`
	CompanyID   int64             `json:"company_id"`
	CompanyName string            `json:"company_name"`
	PackageID   int64             `json:"package_id"`
	PackageName string            `json:"package_name"`
	Status      string            `json:"status"`
	StartAt     string            `json:"start_at"`
	EndAt       string            `json:"end_at"`
	DaysLeft    int               `json:"days_left"`
	Quota       SubscriptionQuota `json:"quota"`
}

// AdminSubscriptionPage 是订阅分页。
type AdminSubscriptionPage struct {
	List     []AdminSubscription `json:"list"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

// AdminSubscriptionAction 是租户后台取消订阅的返回。
type AdminSubscriptionAction struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

// AdminPackageOrderRequest 是后台代企业下套餐订单的请求。
type AdminPackageOrderRequest struct {
	PackageID int64   `json:"package_id"`
	Remark    *string `json:"remark"`
}

// AdminPackageOrderResult 是代企业下单后返回的订单与订阅。
type AdminPackageOrderResult struct {
	Order        Order             `json:"order"`
	Subscription AdminSubscription `json:"subscription"`
}

// OrderPackageInfo 是订单关联的套餐快照。
type OrderPackageInfo struct {
	PackageID    int64  `json:"package_id"`
	Name         string `json:"name"`
	DurationDays int    `json:"duration_days"`
}

// OrderBoostInfo 是订单关联的职位置顶信息。
type OrderBoostInfo struct {
	JobPostID int64   `json:"job_post_id"`
	JobTitle  *string `json:"job_title"`
	Days      int     `json:"days"`
}

// Order 是订单详情与列表项。
type Order struct {
	ID               int64             `json:"id"`
	OrderNo          string            `json:"order_no"`
	Type             string            `json:"type"`
	Status           string            `json:"status"`
	Title            string            `json:"title"`
	AmountCent       int64             `json:"amount_cent"`
	DiscountCent     int64             `json:"discount_cent"`
	PayableCent      int64             `json:"payable_cent"`
	PaidCent         *int64            `json:"paid_cent"`
	Channel          *string           `json:"channel"`
	Package          *OrderPackageInfo `json:"package"`
	Boost            *OrderBoostInfo   `json:"boost"`
	CompanyID        int64             `json:"company_id"`
	CompanyName      *string           `json:"company_name"`
	ExpiresAt        *string           `json:"expires_at"`
	PaidAt           *string           `json:"paid_at"`
	RefundAmountCent *int64            `json:"refund_amount_cent"`
	RefundedAt       *string           `json:"refunded_at"`
	CreatedAt        string            `json:"created_at"`
	UpdatedAt        string            `json:"updated_at"`
}

// OrderPage 是订单分页。
type OrderPage struct {
	List     []Order `json:"list"`
	Total    int     `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}

// OrderCreateRequest 是下单请求。
type OrderCreateRequest struct {
	Type      string `json:"type"`
	PackageID *int64 `json:"package_id"`
	JobPostID *int64 `json:"job_post_id"`
	BoostDays *int   `json:"boost_days"`
}

// PayRequest 是取支付参数请求。
type PayRequest struct {
	Channel   string  `json:"channel"`
	ReturnURL *string `json:"return_url"`
}

// PayParams 是渠道预支付参数。
type PayParams struct {
	Channel   string            `json:"channel"`
	Payload   map[string]string `json:"payload"`
	ExpiresAt string            `json:"expires_at"`
}

// OrderAction 是取消/退款/查单后的订单摘要。
type OrderAction struct {
	ID               int64  `json:"id"`
	Status           string `json:"status"`
	RefundAmountCent *int64 `json:"refund_amount_cent"`
}

// RefundRequest 是发起退款请求。
type RefundRequest struct {
	AmountCent int64  `json:"amount_cent"`
	Reason     string `json:"reason"`
}

// Invoice 是发票申请。
type Invoice struct {
	ID           int64   `json:"id"`
	CompanyID    int64   `json:"company_id"`
	CompanyName  *string `json:"company_name"`
	OrderIDs     []int64 `json:"order_ids"`
	AmountCent   int64   `json:"amount_cent"`
	Type         string  `json:"type"`
	Title        string  `json:"title"`
	TaxNo        *string `json:"tax_no"`
	Email        string  `json:"email"`
	Status       string  `json:"status"`
	InvoiceNo    *string `json:"invoice_no"`
	FileURL      *string `json:"file_url"`
	RejectReason *string `json:"reject_reason"`
	Remark       *string `json:"remark"`
	IssuedAt     *string `json:"issued_at"`
	CreatedAt    string  `json:"created_at"`
}

// InvoicePage 是发票分页。
type InvoicePage struct {
	List     []Invoice `json:"list"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

// InvoiceCreateRequest 是申请开票请求。
type InvoiceCreateRequest struct {
	OrderIDs []int64 `json:"order_ids"`
	Type     string  `json:"type"`
	Title    string  `json:"title"`
	TaxNo    *string `json:"tax_no"`
	Email    string  `json:"email"`
	Remark   *string `json:"remark"`
}

// InvoiceIssueRequest 是开具发票请求。
type InvoiceIssueRequest struct {
	InvoiceNo string  `json:"invoice_no"`
	FileURL   string  `json:"file_url"`
	IssuedAt  *string `json:"issued_at"`
}

// InvoiceRejectRequest 是驳回开票请求。
type InvoiceRejectRequest struct {
	Reason string `json:"reason"`
}
