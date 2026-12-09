// Package jobfair 实现招聘会 C 端浏览报名与后台管理。
package jobfair

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("jobfair", Register)

	middleware.AllowAnonymous("GET", "/api/v1/job-fairs")
	middleware.AllowAnonymous("GET", "/api/v1/job-fairs/:id")

	middleware.BindPermission("GET", "/admin/v1/job-fairs", consts.PermJobFairRead)
	middleware.BindPermission("POST", "/admin/v1/job-fairs", consts.PermJobFairCreate)
	middleware.BindPermission("GET", "/admin/v1/job-fairs/:id", consts.PermJobFairRead)
	middleware.BindPermission("PATCH", "/admin/v1/job-fairs/:id", consts.PermJobFairUpdate)
	middleware.BindPermission("GET", "/admin/v1/job-fairs/:id/signups", consts.PermJobFairRead)
	middleware.BindPermission("GET", "/admin/v1/job-fairs/:id/signups/export", consts.PermJobFairExport)
}

// Register 装配招聘会 10 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/job-fairs", h.listPublished)
	r.GET("/api/v1/job-fairs/:id", h.getDetail)
	r.POST("/api/v1/job-fairs/:id/signup", h.signup)
	r.DELETE("/api/v1/job-fairs/:id/signup", h.cancelSignup)

	r.GET("/admin/v1/job-fairs", h.adminList)
	r.POST("/admin/v1/job-fairs", h.adminCreate)
	r.GET("/admin/v1/job-fairs/:id", h.adminGet)
	r.PATCH("/admin/v1/job-fairs/:id", h.adminUpdate)
	r.GET("/admin/v1/job-fairs/:id/signups", h.adminSignups)
	r.GET("/admin/v1/job-fairs/:id/signups/export", h.adminExportSignups)
}
