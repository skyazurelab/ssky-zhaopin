// Package feedback 实现意见反馈与举报投诉域。
package feedback

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("feedback", Register)

	middleware.BindPermission("GET", "/admin/v1/feedback", consts.PermFeedbackList)
	middleware.BindPermission("GET", "/admin/v1/feedback/:id", consts.PermFeedbackList)
	middleware.BindPermission("POST", "/admin/v1/feedback/:id/reply", consts.PermFeedbackReply)

	middleware.BindPermission("GET", "/admin/v1/complaints", consts.PermComplaintList)
	middleware.BindPermission("GET", "/admin/v1/complaints/:id", consts.PermComplaintList)
	middleware.BindPermission("POST", "/admin/v1/complaints/:id/handle", consts.PermComplaintHandle)
}

// Register 装配反馈与投诉共 12 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/feedback", h.listMine)
	r.POST("/api/v1/feedback", h.create)
	r.GET("/api/v1/feedback/:id", h.getMine)

	r.GET("/admin/v1/feedback", h.adminList)
	r.GET("/admin/v1/feedback/:id", h.adminGet)
	r.POST("/admin/v1/feedback/:id/reply", h.reply)

	r.GET("/api/v1/complaints", h.listMyComplaints)
	r.POST("/api/v1/complaints", h.createComplaint)
	r.GET("/api/v1/complaints/:id", h.getMyComplaint)

	r.GET("/admin/v1/complaints", h.adminListComplaints)
	r.GET("/admin/v1/complaints/:id", h.adminGetComplaint)
	r.POST("/admin/v1/complaints/:id/handle", h.handleComplaint)
}
