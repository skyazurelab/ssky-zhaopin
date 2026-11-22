// Package company 是企业域模块：C 端企业主页、企业端资料与子账号、
// 租户后台企业审核。
//
// 认证接口 GET/PUT /company/v1/company-auth 由 auth 模块实现（与登录同一批
// 企业账号上下文），本模块不重复注册，避免路由冲突。
package company

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("company", Register)

	// C 端企业列表与主页匿名可读；登录态只用于 is_favorite。
	middleware.AllowAnonymous("GET", "/api/v1/companies")
	middleware.AllowAnonymous("GET", "/api/v1/companies/:id")

	// 企业端。
	middleware.BindPermission("GET", "/company/v1/profile", consts.PermCompanyProfile)
	middleware.BindPermission("PATCH", "/company/v1/profile", consts.PermCompanyProfileUpdate)
	middleware.BindPermission("GET", "/company/v1/members", consts.PermCompanyMember)
	middleware.BindPermission("POST", "/company/v1/members", consts.PermCompanyMemberCreate)
	middleware.BindPermission("PATCH", "/company/v1/members/:id", consts.PermCompanyMemberUpdate)
	middleware.BindPermission("DELETE", "/company/v1/members/:id", consts.PermCompanyMemberDelete)
	middleware.BindPermission("POST", "/company/v1/members/:id/reset-password", consts.PermCompanyMemberReset)
	middleware.BindPermission("GET", "/company/v1/dashboard", consts.PermCompanyDashboard)

	// 租户后台：契约里的 company.read / company.audit 不在权限码表里，
	// 映射到最接近且已存在的 company.list / view / approve / reject。
	middleware.BindPermission("GET", "/admin/v1/companies", consts.PermCompanyList)
	middleware.BindPermission("GET", "/admin/v1/companies/:id", consts.PermCompanyView)
	middleware.BindPermission("PATCH", "/admin/v1/companies/:id", consts.PermCompanyUpdate)
	middleware.BindPermission("POST", "/admin/v1/companies/:id/approve", consts.PermCompanyApprove)
	middleware.BindPermission("POST", "/admin/v1/companies/:id/reject", consts.PermCompanyReject)
	// 批量审核同时覆盖通过/驳回，按通过权限绑定，与 job-post-reviews 同构。
	middleware.BindPermission("POST", "/admin/v1/company-reviews", consts.PermCompanyApprove)
}

// Register 装配企业域路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/companies", h.listPublic)
	r.GET("/api/v1/companies/:id", h.detail)

	r.GET("/company/v1/profile", h.getProfile)
	r.PATCH("/company/v1/profile", h.updateProfile)
	r.GET("/company/v1/members", h.listMembers)
	r.POST("/company/v1/members", h.createMember)
	r.PATCH("/company/v1/members/:id", h.updateMember)
	r.DELETE("/company/v1/members/:id", h.disableMember)
	r.POST("/company/v1/members/:id/reset-password", h.resetMemberPassword)
	r.GET("/company/v1/dashboard", h.dashboard)

	r.GET("/admin/v1/companies", h.adminList)
	r.GET("/admin/v1/companies/:id", h.adminGet)
	r.PATCH("/admin/v1/companies/:id", h.adminUpdate)
	r.POST("/admin/v1/companies/:id/approve", h.adminApprove)
	r.POST("/admin/v1/companies/:id/reject", h.adminReject)
	r.POST("/admin/v1/company-reviews", h.adminBatchReview)
}
