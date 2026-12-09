// Package notification 是通知域模块：C 端与企业端收件箱、已读，租户后台发信记录、
// 群发与模板管理。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明，不修改共享中间件文件。
//
// /api/v1/notifications* 要求登录（与其它 C 端路由一致，按登录用户过滤）；
// /company/v1/notifications* 绑定 c_notice.read；后台路由按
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

	// C 端收件箱：1-5 只要求登录。权限表没有 user 端权限码，绑定 admin 端的
	// notification 会被 Permission 中间件按 scope 拒绝（403 permission scope mismatch）。

	// 企业端收件箱：6-9 使用 company 端的 c_notice.read。
	middleware.BindPermission("GET", "/company/v1/notifications", consts.PermCNoticeRead)
	middleware.BindPermission("GET", "/company/v1/notifications/unread-count", consts.PermCNoticeRead)
	middleware.BindPermission("POST", "/company/v1/notifications/:id/read", consts.PermCNoticeRead)
	middleware.BindPermission("POST", "/company/v1/notifications/read-all", consts.PermCNoticeRead)

	// 租户后台发信：10-11。
	middleware.BindPermission("GET", "/admin/v1/notifications", consts.PermNotificationSend)
	middleware.BindPermission("POST", "/admin/v1/notifications", consts.PermNotificationSend)

	// 租户后台模板：12-13。
	middleware.BindPermission("GET", "/admin/v1/notification-templates", consts.PermNotificationTemplate)
	middleware.BindPermission("PUT", "/admin/v1/notification-templates/:code", consts.PermNotificationTemplate)

	// 租户后台公告：14-17。
	middleware.BindPermission("GET", "/admin/v1/announcements", consts.PermNoticeRead)
	middleware.BindPermission("POST", "/admin/v1/announcements", consts.PermNoticeCreate)
	middleware.BindPermission("PUT", "/admin/v1/announcements/:id", consts.PermNoticeUpdate)
	middleware.BindPermission("POST", "/admin/v1/announcements/:id/publish", consts.PermNoticePublish)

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

	// 租户后台公告管理。
	r.GET("/admin/v1/announcements", h.adminListAnnouncements)
	r.POST("/admin/v1/announcements", h.adminCreateAnnouncement)
	r.PUT("/admin/v1/announcements/:id", h.adminUpdateAnnouncement)
	r.POST("/admin/v1/announcements/:id/publish", h.adminPublishAnnouncement)
}
