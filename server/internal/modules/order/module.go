// Package order 实现交易域：套餐、订单、支付回调、退款与发票。
package order

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("order", Register)

	middleware.AllowAnonymous("POST", "/payments/callback/:channel")

	middleware.BindPermission("GET", "/admin/v1/orders", consts.PermOrderList)
	middleware.BindPermission("GET", "/admin/v1/orders/:id", consts.PermOrderView)
	middleware.BindPermission("POST", "/admin/v1/orders/:id/refund", consts.PermOrderRefund)
	middleware.BindPermission("GET", "/admin/v1/invoices", consts.PermInvoiceList)
	middleware.BindPermission("POST", "/admin/v1/invoices/:id/issue", consts.PermInvoiceIssue)
	middleware.BindPermission("POST", "/admin/v1/invoices/:id/reject", consts.PermInvoiceReject)
	middleware.BindPermission("GET", "/admin/v1/packages", consts.PermPackageList)
	middleware.BindPermission("GET", "/admin/v1/subscriptions", consts.PermSubscriptionList)
	middleware.BindPermission("POST", "/admin/v1/subscriptions/:id/cancel", consts.PermSubscriptionCancel)
	middleware.BindPermission("POST", "/admin/v1/companies/:company_id/package-orders", consts.PermSubscriptionRenew)
}

// Register 装配交易域 21 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/company/v1/packages", h.listPackages)
	r.GET("/company/v1/subscriptions/current", h.currentSubscription)

	r.GET("/company/v1/orders", h.listOrders)
	r.POST("/company/v1/orders", h.createOrder)
	r.GET("/company/v1/orders/:id", h.getOrder)
	r.POST("/company/v1/orders/:id/pay", h.payOrder)
	r.POST("/company/v1/orders/:id/cancel", h.cancelOrder)
	r.POST("/company/v1/orders/:id/sync-payment", h.syncPayment)

	r.GET("/company/v1/invoices", h.listInvoices)
	r.POST("/company/v1/invoices", h.createInvoice)
	r.GET("/company/v1/invoices/:id", h.getInvoice)

	r.GET("/admin/v1/orders", h.adminListOrders)
	r.GET("/admin/v1/orders/:id", h.adminGetOrder)
	r.POST("/admin/v1/orders/:id/refund", h.adminRefundOrder)

	r.GET("/admin/v1/invoices", h.adminListInvoices)
	r.POST("/admin/v1/invoices/:id/issue", h.adminIssueInvoice)
	r.POST("/admin/v1/invoices/:id/reject", h.adminRejectInvoice)

	r.GET("/admin/v1/packages", h.adminListPackages)
	r.GET("/admin/v1/subscriptions", h.adminListSubscriptions)
	r.POST("/admin/v1/subscriptions/:id/cancel", h.adminCancelSubscription)
	r.POST("/admin/v1/companies/:company_id/package-orders", h.adminCreatePackageOrder)

	r.POST("/payments/callback/:channel", h.paymentCallback)
}
