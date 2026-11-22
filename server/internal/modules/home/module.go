// Package home 是 C 端首页聚合域：把 banner、分类、推荐职位、资讯、公告、
// 未读数合并为一次请求。
//
// 首页对未登录用户开放；登录后额外返回未读通知数。区块级降级在 service 完成。
package home

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("home", Register)

	middleware.AllowAnonymous("GET", "/api/v1/home")
}

// Register 装配首页路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()
	r.GET("/api/v1/home", h.getHome)
}
