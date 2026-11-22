// Package interview 是面试域模块：C 端面试确认与取消、企业端发起/改期/完成/
// 取消、租户后台只读查询。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明，不修改共享中间件文件。
//
// /api/v1/interviews* 只要求登录，不绑权限码；企业端按 c_interview.* 绑定权限，
// 后台按 interview.list 绑定权限。
package interview

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("interview", Register)

	middleware.BindPermission("GET", "/company/v1/interviews", consts.PermCInterview)
	middleware.BindPermission("GET", "/company/v1/interviews/:id", consts.PermCInterview)
	middleware.BindPermission("POST", "/company/v1/interviews", consts.PermCInterviewCreate)
	middleware.BindPermission("PATCH", "/company/v1/interviews/:id", consts.PermCInterviewUpdate)
	middleware.BindPermission("POST", "/company/v1/interviews/:id/cancel", consts.PermCInterviewUpdate)
	middleware.BindPermission("POST", "/company/v1/interviews/:id/complete", consts.PermCInterviewComplete)
	middleware.BindPermission("GET", "/admin/v1/interviews", consts.PermInterviewList)
}

// Register 装配面试域全部 11 条契约路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端面试。
	r.GET("/api/v1/interviews", h.listMine)
	r.GET("/api/v1/interviews/:id", h.getMine)
	r.POST("/api/v1/interviews/:id/confirm", h.confirm)
	r.POST("/api/v1/interviews/:id/cancel", h.cancel)

	// 企业端面试。
	r.GET("/company/v1/interviews", h.companyList)
	r.POST("/company/v1/interviews", h.companyCreate)
	r.GET("/company/v1/interviews/:id", h.companyGet)
	r.PATCH("/company/v1/interviews/:id", h.companyUpdate)
	r.POST("/company/v1/interviews/:id/complete", h.companyComplete)
	r.POST("/company/v1/interviews/:id/cancel", h.companyCancel)

	// 租户后台面试。
	r.GET("/admin/v1/interviews", h.adminList)
}
