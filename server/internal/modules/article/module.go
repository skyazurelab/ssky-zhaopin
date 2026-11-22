// Package article 实现运营资讯的 C 端浏览与后台管理。
package article

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("article", Register)

	middleware.AllowAnonymous("GET", "/api/v1/articles")
	middleware.AllowAnonymous("GET", "/api/v1/articles/:id")

	middleware.BindPermission("GET", "/admin/v1/articles", consts.PermArticleRead)
	middleware.BindPermission("GET", "/admin/v1/articles/:id", consts.PermArticleRead)
	middleware.BindPermission("POST", "/admin/v1/articles", consts.PermArticleCreate)
	middleware.BindPermission("PATCH", "/admin/v1/articles/:id", consts.PermArticleUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/articles/:id", consts.PermArticleDelete)
	middleware.BindPermission("POST", "/admin/v1/articles/:id/publish", consts.PermArticlePublish)
	middleware.BindPermission("POST", "/admin/v1/articles/:id/offline", consts.PermArticleOffline)
}

// Register 装配资讯 9 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/articles", h.listPublished)
	r.GET("/api/v1/articles/:id", h.getPublished)

	r.GET("/admin/v1/articles", h.adminList)
	r.POST("/admin/v1/articles", h.create)
	r.GET("/admin/v1/articles/:id", h.adminGet)
	r.PATCH("/admin/v1/articles/:id", h.update)
	r.DELETE("/admin/v1/articles/:id", h.delete)
	r.POST("/admin/v1/articles/:id/publish", h.publish)
	r.POST("/admin/v1/articles/:id/offline", h.offline)
}
