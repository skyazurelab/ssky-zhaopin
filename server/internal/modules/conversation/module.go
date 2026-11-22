// Package conversation 是会话域模块：C 端与企业端会话列表、发起、消息历史与
// 发送、已读。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；权限规则通过
// middleware.BindPermission 在 init 中声明。
//
// C 端 6 条只要求登录：permissions.csv 中与会话相关的码只有 company scope 的
// c_conversation / c_conversation.send，没有 C 端码，故不绑定权限（已知缺口）。
package conversation

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("conversation", Register)

	// 企业端 6 条：列表/未读/历史与已读绑 c_conversation，发送绑 c_conversation.send。
	middleware.BindPermission("GET", "/company/v1/conversations", consts.PermCConversation)
	middleware.BindPermission("POST", "/company/v1/conversations", consts.PermCConversation)
	middleware.BindPermission("GET", "/company/v1/conversations/unread-count", consts.PermCConversation)
	middleware.BindPermission("GET", "/company/v1/conversations/:id/messages", consts.PermCConversation)
	middleware.BindPermission("POST", "/company/v1/conversations/:id/messages", consts.PermCConversationSend)
	middleware.BindPermission("POST", "/company/v1/conversations/:id/read", consts.PermCConversation)
}

// Register 装配会话域全部 12 条契约路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端会话。静态段 /unread-count 必须注册在 /:id/messages 之前。
	r.GET("/api/v1/conversations", h.listMine)
	r.POST("/api/v1/conversations", h.openMine)
	r.GET("/api/v1/conversations/unread-count", h.unreadCount)
	r.GET("/api/v1/conversations/:id/messages", h.listMineMessages)
	r.POST("/api/v1/conversations/:id/messages", h.sendMineMessage)
	r.POST("/api/v1/conversations/:id/read", h.markMineRead)

	// 企业端会话，同企业成员共享收件箱。
	r.GET("/company/v1/conversations", h.companyList)
	r.POST("/company/v1/conversations", h.companyOpen)
	r.GET("/company/v1/conversations/unread-count", h.companyUnreadCount)
	r.GET("/company/v1/conversations/:id/messages", h.companyMessages)
	r.POST("/company/v1/conversations/:id/messages", h.companySendMessage)
	r.POST("/company/v1/conversations/:id/read", h.companyMarkRead)
}
