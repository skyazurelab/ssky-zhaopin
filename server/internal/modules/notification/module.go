// Package notification 是通知域模块：C 端与企业端收件箱、已读，租户后台发信记录、
// 群发与模板管理。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明，不修改共享中间件文件。
//
// /api/v1/notifications* 与 /company/v1/notifications* 要求登录；后台路由按
// notification.send / notification.template 绑定权限。
package notification

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("notification", Register)

	// C 端收件箱：1-5 统一使用 notification。
	middleware.BindPermission("GET", "/api/v1/notifications", consts.PermNotification)
	middleware.BindPermission("GET", "/api/v1/notifications/unread-count", consts.PermNotification)
	middleware.BindPermission("GET", "/api/v1/notifications/:id", consts.PermNotification)
	middleware.BindPermission("POST", "/api/v1/notifications/:id/read", consts.PermNotification)
	middleware.BindPermission("POST", "/api/v1/notifications/read-all", consts.PermNotification)

	// 企业端收件箱：6-9 统一使用 notification。
	middleware.BindPermission("GET", "/company/v1/notifications", consts.PermNotification)
	middleware.BindPermission("GET", "/company/v1/notifications/unread-count", consts.PermNotification)
	middleware.BindPermission("POST", "/company/v1/notifications/:id/read", consts.PermNotification)
	middleware.BindPermission("POST", "/company/v1/notifications/read-all", consts.PermNotification)

	// 租户后台发信：10-11。
	middleware.BindPermission("GET", "/admin/v1/notifications", consts.PermNotificationSend)
	middleware.BindPermission("POST", "/admin/v1/notifications", consts.PermNotificationSend)

	// 租户后台模板：12-13。
	middleware.BindPermission("GET", "/admin/v1/notification-templates", consts.PermNotificationTemplate)
	middleware.BindPermission("PUT", "/admin/v1/notification-templates/:code", consts.PermNotificationTemplate)

	// 注意：permissions.csv 目前把 notification 登记为 admin 端。共享 Permission
	// 中间件会校验 token scope 与权限码 scope 一致；C 端/企业端 1-9 仍按任务说明
	// 绑定 notification，scope 适配需在权限表/中间件层另行评审后处理。
}

// Register 装配通知域全部 13 条契约路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端通知。静态段必须注册在 /:id 之前，避免被通配路由吃掉。
	r.GET("/api/v1/notifications", h.listMine)
	r.GET("/api/v1/notifications/unread-count", h.unreadCount)
	r.POST("/api/v1/notifications/read-all", h.markMineAllRead)
	r.GET("/api/v1/notifications/:id", h.getMine)
	r.POST("/api/v1/notifications/:id/read", h.markMineRead)

	// 企业端通知。
	r.GET("/company/v1/notifications", h.companyList)
	r.GET("/company/v1/notifications/unread-count", h.companyUnreadCount)
	r.POST("/company/v1/notifications/read-all", h.companyReadAll)
	r.POST("/company/v1/notifications/:id/read", h.companyMarkRead)

	// 租户后台发信记录、群发与模板。
	r.GET("/admin/v1/notifications", h.adminList)
	r.POST("/admin/v1/notifications", h.adminSend)
	r.GET("/admin/v1/notification-templates", h.adminTemplates)
	r.PUT("/admin/v1/notification-templates/:code", h.adminSaveTemplate)
}
