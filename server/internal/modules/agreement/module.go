// Package agreement 实现协议中心的 C 端查阅与后台版本管理。
package agreement

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("agreement", Register)

	middleware.AllowAnonymous("GET", "/api/v1/agreements")
	middleware.AllowAnonymous("GET", "/api/v1/agreements/:code")

	middleware.BindPermission("GET", "/admin/v1/agreements", consts.PermAgreementRead)
	middleware.BindPermission("POST", "/admin/v1/agreements", consts.PermAgreementCreate)
	middleware.BindPermission("GET", "/admin/v1/agreements/:id", consts.PermAgreementRead)
	middleware.BindPermission("PATCH", "/admin/v1/agreements/:id", consts.PermAgreementUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/agreements/:id", consts.PermAgreementDelete)
	middleware.BindPermission("POST", "/admin/v1/agreements/:id/publish", consts.PermAgreementPublish)
}

// Register 装配协议 8 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/agreements", h.listEffective)
	r.GET("/api/v1/agreements/:code", h.getContent)

	r.GET("/admin/v1/agreements", h.adminList)
	r.POST("/admin/v1/agreements", h.create)
	r.GET("/admin/v1/agreements/:id", h.adminGet)
	r.PATCH("/admin/v1/agreements/:id", h.update)
	r.DELETE("/admin/v1/agreements/:id", h.delete)
	r.POST("/admin/v1/agreements/:id/publish", h.publish)
}
