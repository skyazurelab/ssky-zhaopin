// Package system 实现系统支撑域：租户配置、工作台、审计日志、异步任务与 C 端应用配置。
package system

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("system", Register)

	middleware.AllowAnonymous("GET", "/api/v1/app-config")

	middleware.BindPermission("GET", "/admin/v1/settings", consts.PermSetting)
	middleware.BindPermission("PATCH", "/admin/v1/settings", consts.PermSettingUpdate)
	middleware.BindPermission("GET", "/admin/v1/dashboard", consts.PermDashboard)
	middleware.BindPermission("GET", "/admin/v1/audit-logs", consts.PermAuditLog)
	middleware.BindPermission("GET", "/admin/v1/tasks/:id", consts.PermTaskView)
}

// Register 装配系统支撑 6 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/app-config", h.appConfig)

	r.GET("/admin/v1/settings", h.getSettings)
	r.PATCH("/admin/v1/settings", h.updateSettings)
	r.GET("/admin/v1/dashboard", h.dashboard)
	r.GET("/admin/v1/audit-logs", h.listAuditLogs)
	r.GET("/admin/v1/tasks/:id", h.getTask)
}
