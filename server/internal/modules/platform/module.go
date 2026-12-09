// Package platform 实现平台管理端：租户生命周期、域名、套餐、配额、订阅、微信配置、代登录与审计。
package platform

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("platform", Register)

	middleware.BindPermission("GET", "/platform/v1/tenants", consts.PermPlatformTenant)
	middleware.BindPermission("POST", "/platform/v1/tenants", consts.PermPlatformTenantCreate)
	middleware.BindPermission("GET", "/platform/v1/tenants/:id", consts.PermPlatformTenant)
	middleware.BindPermission("PATCH", "/platform/v1/tenants/:id", consts.PermPlatformTenantUpdate)
	middleware.BindPermission("POST", "/platform/v1/tenants/:id/disable", consts.PermPlatformTenantDisable)
	middleware.BindPermission("POST", "/platform/v1/tenants/:id/enable", consts.PermPlatformTenantDisable)

	middleware.BindPermission("GET", "/platform/v1/tenants/:tenant_id/domains", consts.PermPlatformDomain)
	middleware.BindPermission("POST", "/platform/v1/tenants/:tenant_id/domains", consts.PermPlatformDomainCreate)
	middleware.BindPermission("POST", "/platform/v1/domains/:id/verify", consts.PermPlatformDomainVerify)
	middleware.BindPermission("POST", "/platform/v1/domains/:id/set-primary", consts.PermPlatformDomainPrimary)
	middleware.BindPermission("DELETE", "/platform/v1/domains/:id", consts.PermPlatformDomain)

	middleware.BindPermission("GET", "/platform/v1/packages", consts.PermPlatformPackage)
	middleware.BindPermission("POST", "/platform/v1/packages", consts.PermPlatformPackageUpdate)
	middleware.BindPermission("GET", "/platform/v1/packages/:id", consts.PermPlatformPackage)
	middleware.BindPermission("PATCH", "/platform/v1/packages/:id", consts.PermPlatformPackageUpdate)

	middleware.BindPermission("GET", "/platform/v1/tenants/:tenant_id/quotas", consts.PermPlatformQuota)
	middleware.BindPermission("PATCH", "/platform/v1/tenants/:tenant_id/quotas", consts.PermPlatformQuotaUpdate)

	middleware.BindPermission("GET", "/platform/v1/tenants/:tenant_id/subscriptions", consts.PermPlatformSubscription)
	middleware.BindPermission("POST", "/platform/v1/tenants/:tenant_id/subscriptions", consts.PermPlatformSubscription)
	middleware.BindPermission("POST", "/platform/v1/subscriptions/:id/cancel", consts.PermPlatformSubscriptionCancel)

	middleware.BindPermission("GET", "/platform/v1/tenants/:tenant_id/wechat", consts.PermPlatformWechat)
	middleware.BindPermission("PUT", "/platform/v1/tenants/:tenant_id/wechat", consts.PermPlatformWechatUpdate)
	middleware.BindPermission("POST", "/platform/v1/tenants/:tenant_id/wechat/verify", consts.PermPlatformWechatVerify)

	middleware.BindPermission("POST", "/platform/v1/tenants/:tenant_id/impersonations", consts.PermPlatformImpersonationIssue)
	middleware.BindPermission("GET", "/platform/v1/impersonations", consts.PermPlatformImpersonation)
	middleware.BindPermission("DELETE", "/platform/v1/impersonations/:id", consts.PermPlatformImpersonationRevoke)

	middleware.BindPermission("GET", "/platform/v1/audit-logs", consts.PermPlatformAuditLog)
}

// Register 装配平台端 29 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/platform/v1/tenants", h.listTenants)
	r.POST("/platform/v1/tenants", h.createTenant)
	r.GET("/platform/v1/tenants/:id", h.getTenant)
	r.PATCH("/platform/v1/tenants/:id", h.updateTenant)
	r.POST("/platform/v1/tenants/:id/disable", h.disableTenant)
	r.POST("/platform/v1/tenants/:id/enable", h.enableTenant)

	r.GET("/platform/v1/tenants/:tenant_id/domains", h.listDomains)
	r.POST("/platform/v1/tenants/:tenant_id/domains", h.createDomain)
	r.POST("/platform/v1/domains/:id/verify", h.verifyDomain)
	r.POST("/platform/v1/domains/:id/set-primary", h.setPrimaryDomain)
	r.DELETE("/platform/v1/domains/:id", h.deleteDomain)

	r.GET("/platform/v1/packages", h.listPackages)
	r.POST("/platform/v1/packages", h.createPackage)
	r.GET("/platform/v1/packages/:id", h.getPackage)
	r.PATCH("/platform/v1/packages/:id", h.updatePackage)

	r.GET("/platform/v1/tenants/:tenant_id/quotas", h.getQuotas)
	r.PATCH("/platform/v1/tenants/:tenant_id/quotas", h.updateQuotas)

	r.GET("/platform/v1/tenants/:tenant_id/subscriptions", h.listSubscriptions)
	r.POST("/platform/v1/tenants/:tenant_id/subscriptions", h.grantSubscription)
	r.POST("/platform/v1/subscriptions/:id/cancel", h.cancelSubscription)

	r.GET("/platform/v1/tenants/:tenant_id/wechat", h.getWechat)
	r.PUT("/platform/v1/tenants/:tenant_id/wechat", h.updateWechat)
	r.POST("/platform/v1/tenants/:tenant_id/wechat/verify", h.verifyWechat)

	r.POST("/platform/v1/tenants/:tenant_id/impersonations", h.createImpersonation)
	r.GET("/platform/v1/impersonations", h.listImpersonations)
	r.DELETE("/platform/v1/impersonations/:id", h.revokeImpersonation)

	r.GET("/platform/v1/audit-logs", h.listAuditLogs)

	r.GET("/platform/v1/menus", h.menus)

	r.GET("/webhooks/wechat/message", h.webhookVerify)
	r.POST("/webhooks/wechat/message", h.webhookMessage)
}
