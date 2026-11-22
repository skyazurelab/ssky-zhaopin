// Package banner 实现广告位域：C 端按位置取生效素材，后台维护投放。
package banner

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("banner", Register)

	// C 端按位置取素材，允许匿名。
	middleware.AllowAnonymous("GET", "/api/v1/banners")

	middleware.BindPermission("GET", "/admin/v1/banners", consts.PermBannerList)
	middleware.BindPermission("POST", "/admin/v1/banners", consts.PermBannerUpdate)
	middleware.BindPermission("GET", "/admin/v1/banners/:id", consts.PermBannerList)
	middleware.BindPermission("PATCH", "/admin/v1/banners/:id", consts.PermBannerUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/banners/:id", consts.PermBannerUpdate)
}

// Register 装配 6 个广告位端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/banners", h.listPublic)

	r.GET("/admin/v1/banners", h.adminList)
	r.POST("/admin/v1/banners", h.adminCreate)
	r.GET("/admin/v1/banners/:id", h.adminGet)
	r.PATCH("/admin/v1/banners/:id", h.adminUpdate)
	r.DELETE("/admin/v1/banners/:id", h.adminDelete)
}
