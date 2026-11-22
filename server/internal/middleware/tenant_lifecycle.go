package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

// TenantLifecycle 按租户状态机限制业务访问（规划 §16.2）：
//   - provisioning：只允许平台端接口与认证会话接口；
//   - grace：只读；认证会话、支付与账单接口例外，保证租户可以续费；
//   - frozen：除平台端、认证会话、只读账单与支付回调外一律 403；
//   - 空状态按 active 处理，兼容未写 status 的存量数据。
//
// disabled / archived 已由 Tenant 中间件在解析阶段拒绝，这里只处理剩余状态。
// 该中间件必须挂在 Auth 之后：认证会话接口需要在冻结/宽限期仍可登录与登出。
func TenantLifecycle(r *ghttp.Request) {
	info, ok := tenantctx.From(r.Context())
	if !ok {
		r.Middleware.Next()
		return
	}

	switch info.Status {
	case "", consts.TenantStatusActive:
		r.Middleware.Next()
		return
	}

	path := r.URL.Path
	if isOperationalPath(path) || isWebhookPath(path) || isSessionPath(path) {
		r.Middleware.Next()
		return
	}

	switch info.Status {
	case consts.TenantStatusProvisioning:
		if strings.HasPrefix(path, "/platform/v1/") {
			r.Middleware.Next()
			return
		}
		resp.Fail(r, consts.CodeForbidden, "tenant is provisioning")
	case consts.TenantStatusGrace:
		// 宽限期只读：GET/HEAD/OPTIONS 与续费相关接口放行。
		if isSafeMethod(r.Method) || isBillingPath(path) {
			r.Middleware.Next()
			return
		}
		resp.Fail(r, consts.CodeForbidden, "tenant is in grace period, read-only")
	case consts.TenantStatusFrozen:
		// 冻结后仅保留账单查看与平台端操作；续费/开票等写操作需要平台介入。
		if strings.HasPrefix(path, "/platform/v1/") || (isSafeMethod(r.Method) && isBillingPath(path)) {
			r.Middleware.Next()
			return
		}
		resp.Fail(r, consts.CodeForbidden, "tenant is frozen")
	default:
		resp.Fail(r, consts.CodeForbidden, "tenant is unavailable")
	}
}

func isSessionPath(path string) bool {
	for _, prefix := range []string{"/api/v1/auth/", "/admin/v1/auth/", "/company/v1/auth/", "/platform/v1/auth/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func isBillingPath(path string) bool {
	for _, prefix := range []string{
		"/company/v1/packages",
		"/company/v1/subscriptions",
		"/company/v1/orders",
		"/company/v1/invoices",
		"/admin/v1/orders",
		"/admin/v1/invoices",
	} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func isWebhookPath(path string) bool {
	return strings.HasPrefix(path, "/webhooks/") || strings.HasPrefix(path, "/payments/callback/")
}
