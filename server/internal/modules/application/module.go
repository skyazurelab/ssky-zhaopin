// Package application 是投递域模块：C 端投递与撤回、企业投递处理、租户后台查询。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明，不修改共享中间件文件。
//
// /api/v1/applications* 只要求登录，不绑权限码；企业端与后台路由按
// c_application.* / application.* 绑定权限。
package application

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("application", Register)

	middleware.BindPermission("GET", "/company/v1/applications", consts.PermCApplicationView)
	middleware.BindPermission("GET", "/company/v1/applications/:id", consts.PermCApplicationView)
	middleware.BindPermission("PATCH", "/company/v1/applications/:id", consts.PermCApplicationUpdate)
	middleware.BindPermission("GET", "/admin/v1/applications", consts.PermApplicationList)
	middleware.BindPermission("GET", "/admin/v1/applications/:id", consts.PermApplicationView)
}

// Register 装配投递域全部 9 条契约路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端投递。
	r.GET("/api/v1/applications", h.listMine)
	r.POST("/api/v1/applications", h.create)
	r.GET("/api/v1/applications/:id", h.getMine)
	r.POST("/api/v1/applications/:id/withdraw", h.withdraw)

	// 企业端投递。
	r.GET("/company/v1/applications", h.companyList)
	r.GET("/company/v1/applications/:id", h.companyGet)
	r.PATCH("/company/v1/applications/:id", h.companyUpdateStatus)

	// 租户后台投递。
	r.GET("/admin/v1/applications", h.adminList)
	r.GET("/admin/v1/applications/:id", h.adminGet)
}
