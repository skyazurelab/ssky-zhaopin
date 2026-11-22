package model

// Package 对应全局 package 表。
type Package struct {
	ID                int64   `orm:"id"`
	Name              string  `orm:"name"`
	Code              string  `orm:"code"`
	PriceCent         int64   `orm:"price_cent"`
	DurationDays      int     `orm:"duration_days"`
	JobPostLimit      int     `orm:"job_post_limit"`
	JobRefreshLimit   int     `orm:"job_refresh_limit"`
	ResumeViewLimit   int     `orm:"resume_view_limit"`
	Description       *string `orm:"description"`
	Status            string  `orm:"status"`
	Sort              int     `orm:"sort"`
	OriginalPriceCent int64   `orm:"original_price_cent"`
	Features          *string `orm:"features"`
	IsRecommended     int     `orm:"is_recommended"`
	BoostCount        int     `orm:"boost_count"`
	MemberLimit       int     `orm:"member_limit"`
	CreatedAt         string  `orm:"created_at"`
	UpdatedAt         string  `orm:"updated_at"`
}

// PaymentOrder 对应 payment_order 表。
type PaymentOrder struct {
	ID                  int64   `orm:"id"`
	TenantID            int64   `orm:"tenant_id"`
	OrderNo             string  `orm:"order_no"`
	BuyerType           string  `orm:"buyer_type"`
	BuyerID             int64   `orm:"buyer_id"`
	BizType             string  `orm:"biz_type"`
	BizID               int64   `orm:"biz_id"`
	AmountCent          int64   `orm:"amount_cent"`
	Status              string  `orm:"status"`
	PaidAt              *string `orm:"paid_at"`
	PayChannel          string  `orm:"pay_channel"`
	PayMethod           string  `orm:"pay_method"`
	TransactionNo       string  `orm:"transaction_no"`
	OutTradeNo          string  `orm:"out_trade_no"`
	NotifyStatus        int     `orm:"notify_status"`
	NotifyPayload       *string `orm:"notify_payload"`
	NotifyAt            *string `orm:"notify_at"`
	BizSyncedAt         *string `orm:"biz_synced_at"`
	DiscountCent        int64   `orm:"discount_cent"`
	PayableCent         int64   `orm:"payable_cent"`
	PaidCent            int64   `orm:"paid_cent"`
	Title               string  `orm:"title"`
	CompanyUserID       int64   `orm:"company_user_id"`
	ExpiresAt           *string `orm:"expires_at"`
	IdempotencyKey      *string `orm:"idempotency_key"`
	PayPayload          *string `orm:"pay_payload"`
	PayPayloadExpiresAt *string `orm:"pay_payload_expires_at"`
	RefundAmountCent    int64   `orm:"refund_amount_cent"`
	RefundedAt          *string `orm:"refunded_at"`
	CreatedAt           string  `orm:"created_at"`
	UpdatedAt           string  `orm:"updated_at"`
}

// PaymentRefund 对应 payment_refund 表。
type PaymentRefund struct {
	ID              int64   `orm:"id"`
	TenantID        int64   `orm:"tenant_id"`
	RefundNo        string  `orm:"refund_no"`
	PaymentOrderID  int64   `orm:"payment_order_id"`
	AmountCent      int64   `orm:"amount_cent"`
	Reason          string  `orm:"reason"`
	Status          string  `orm:"status"`
	ChannelRefundNo string  `orm:"channel_refund_no"`
	RefundedAt      *string `orm:"refunded_at"`
	OperatorAdminID int64   `orm:"operator_admin_id"`
	IdempotencyKey  *string `orm:"idempotency_key"`
	CreatedAt       string  `orm:"created_at"`
	UpdatedAt       string  `orm:"updated_at"`
}

// CompanyPackageOrder 对应 company_package_order 表。
type CompanyPackageOrder struct {
	ID              int64   `orm:"id"`
	TenantID        int64   `orm:"tenant_id"`
	CompanyID       int64   `orm:"company_id"`
	CompanyUserID   int64   `orm:"company_user_id"`
	PackageID       int64   `orm:"package_id"`
	PaymentOrderID  int64   `orm:"payment_order_id"`
	Status          string  `orm:"status"`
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
	CreatedAt       string  `orm:"created_at"`
	UpdatedAt       string  `orm:"updated_at"`
}

// JobTopOrder 对应 job_top_order 表。
type JobTopOrder struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	CompanyID      int64   `orm:"company_id"`
	CompanyUserID  int64   `orm:"company_user_id"`
	JobID          int64   `orm:"job_id"`
	PaymentOrderID int64   `orm:"payment_order_id"`
	TopDays        int     `orm:"top_days"`
	UnitPriceCent  int64   `orm:"unit_price_cent"`
	AmountCent     int64   `orm:"amount_cent"`
	Status         string  `orm:"status"`
	StartAt        *string `orm:"start_at"`
	EndAt          *string `orm:"end_at"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}

// InvoiceRequest 对应 invoice_request 表。
type InvoiceRequest struct {
	ID             int64   `orm:"id"`
	TenantID       int64   `orm:"tenant_id"`
	CompanyID      int64   `orm:"company_id"`
	CompanyUserID  int64   `orm:"company_user_id"`
	PaymentOrderID int64   `orm:"payment_order_id"`
	OrderNo        string  `orm:"order_no"`
	BizType        string  `orm:"biz_type"`
	AmountCent     int64   `orm:"amount_cent"`
	Type           string  `orm:"type"`
	Title          string  `orm:"title"`
	TaxNo          string  `orm:"tax_no"`
	Email          string  `orm:"email"`
	Status         string  `orm:"status"`
	InvoiceNo      string  `orm:"invoice_no"`
	InvoiceURL     string  `orm:"invoice_url"`
	Remark         string  `orm:"remark"`
	RejectReason   string  `orm:"reject_reason"`
	HandledAt      *string `orm:"handled_at"`
	HandledBy      int64   `orm:"handled_by"`
	EmailSentAt    *string `orm:"email_sent_at"`
	CreatedAt      string  `orm:"created_at"`
	UpdatedAt      string  `orm:"updated_at"`
}

// InvoiceOrder 对应 invoice_order 表。
type InvoiceOrder struct {
	ID               int64  `orm:"id"`
	TenantID         int64  `orm:"tenant_id"`
	InvoiceRequestID int64  `orm:"invoice_request_id"`
	PaymentOrderID   int64  `orm:"payment_order_id"`
	OrderNo          string `orm:"order_no"`
	AmountCent       int64  `orm:"amount_cent"`
	CreatedAt        string `orm:"created_at"`
	UpdatedAt        string `orm:"updated_at"`
}
