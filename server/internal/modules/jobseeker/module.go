// Package jobseeker 实现后台求职者（C 端 user）管理。
package jobseeker

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("jobseeker", Register)

	middleware.BindPermission("GET", "/admin/v1/job-seekers", consts.PermUserList)
	middleware.BindPermission("GET", "/admin/v1/job-seekers/:id", consts.PermUserView)
	middleware.BindPermission("PATCH", "/admin/v1/job-seekers/:id", consts.PermUserUpdate)
	middleware.BindPermission("POST", "/admin/v1/job-seekers/:id/status", consts.PermUserStatus)
}

// Register 装配后台求职者 3 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()
	r.GET("/admin/v1/job-seekers", h.list)
	r.GET("/admin/v1/job-seekers/:id", h.get)
	r.PATCH("/admin/v1/job-seekers/:id", h.update)
	r.POST("/admin/v1/job-seekers/:id/status", h.setStatus)
}
