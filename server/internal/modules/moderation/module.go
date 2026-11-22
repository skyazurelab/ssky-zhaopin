// Package moderation 实现内容审核队列与敏感词库。
package moderation

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("moderation", Register)

	middleware.BindPermission("GET", "/admin/v1/moderation/queue", consts.PermModerationQueue)
	middleware.BindPermission("GET", "/admin/v1/moderation/records", consts.PermModerationRead)
	middleware.BindPermission("POST", "/admin/v1/moderation/:target_type/:target_id/approve", consts.PermModerationReview)
	middleware.BindPermission("POST", "/admin/v1/moderation/:target_type/:target_id/reject", consts.PermModerationReview)

	middleware.BindPermission("GET", "/admin/v1/sensitive-words", consts.PermSensitiveWordRead)
	middleware.BindPermission("POST", "/admin/v1/sensitive-words", consts.PermSensitiveWordUpdate)
	middleware.BindPermission("POST", "/admin/v1/sensitive-words/import", consts.PermSensitiveWordUpdate)
	middleware.BindPermission("PATCH", "/admin/v1/sensitive-words/:id", consts.PermSensitiveWordUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/sensitive-words/:id", consts.PermSensitiveWordUpdate)
}

// Register 装配内容审核 10 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/admin/v1/moderation/queue", h.queue)
	r.GET("/admin/v1/moderation/records", h.records)
	r.POST("/admin/v1/moderation/:target_type/:target_id/approve", h.approve)
	r.POST("/admin/v1/moderation/:target_type/:target_id/reject", h.reject)

	r.GET("/admin/v1/sensitive-words", h.listWords)
	r.POST("/admin/v1/sensitive-words", h.createWord)
	r.POST("/admin/v1/sensitive-words/import", h.importWords)
	r.POST("/admin/v1/sensitive-words/test", h.testWords)
	r.PATCH("/admin/v1/sensitive-words/:id", h.updateWord)
	r.DELETE("/admin/v1/sensitive-words/:id", h.deleteWord)
}
