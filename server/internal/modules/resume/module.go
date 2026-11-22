// Package resume 是简历域模块：C 端简历、企业人才库与租户后台简历库。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明，不修改共享中间件文件。
//
// /api/v1/resumes* 只要求登录，不绑权限码；service 内从 authn.Principal
// 取 scope=app 的 subject 作为 user_id，非 app scope 返回 403。
package resume

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("resume", Register)

	middleware.BindPermission("GET", "/company/v1/talents", consts.PermCTalent)
	middleware.BindPermission("GET", "/company/v1/talents/:id", consts.PermCTalentView)
	middleware.BindPermission("GET", "/admin/v1/resumes", consts.PermResumeList)
	middleware.BindPermission("GET", "/admin/v1/resumes/:id", consts.PermResumeView)
	middleware.BindPermission("PATCH", "/admin/v1/resumes/:id", consts.PermResumeStatus)
}

// Register 装配简历域全部 14 条契约路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端简历。
	r.GET("/api/v1/resumes", h.listMine)
	r.POST("/api/v1/resumes", h.create)
	r.GET("/api/v1/resumes/:id", h.getMine)
	r.PUT("/api/v1/resumes/:id", h.update)
	r.DELETE("/api/v1/resumes/:id", h.delete)
	r.POST("/api/v1/resumes/:id/default", h.setDefault)
	r.PATCH("/api/v1/resumes/:id/visibility", h.setVisibility)
	r.POST("/api/v1/resumes/:id/attachments", h.addAttachment)
	r.DELETE("/api/v1/resumes/:id/attachments/:attachmentId", h.deleteAttachment)

	// 企业人才库。静态路径放在 :id 之前。
	r.GET("/company/v1/talents", h.listTalents)
	r.GET("/company/v1/talents/:id", h.getTalent)

	// 租户后台。
	r.GET("/admin/v1/resumes", h.adminList)
	r.GET("/admin/v1/resumes/:id", h.adminGet)
	r.PATCH("/admin/v1/resumes/:id", h.adminUpdateStatus)
}
