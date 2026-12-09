// Package catalog 是基础目录域模块：行政区划、数据字典、行业、职位分类、
// 收藏与浏览历史。
//
// 路由与权限声明集中在本文件：字典整组替换需要 dictionary.update，其余读取
// 接口匿名开放；收藏与浏览历史由 service 校验 scope=app 的登录主体。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；通过 middleware 的
// AllowAnonymous / BindPermission 声明规则，不修改共享中间件文件。
package catalog

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("catalog", Register)

	// 基础目录数据是全局共享的只读资源，C 端、企业端与后台共用，匿名可读。
	middleware.AllowAnonymous("GET", "/api/v1/regions")
	middleware.AllowAnonymous("GET", "/api/v1/dictionaries/:group")
	middleware.AllowAnonymous("GET", "/api/v1/industries")
	middleware.AllowAnonymous("GET", "/api/v1/job-categories")

	// 字典整组替换是后台写操作，必须带 dictionary.update。
	middleware.BindPermission("PUT", "/admin/v1/dictionaries/:group", consts.PermDictionaryUpdate)
}

// Register 装配基础目录域路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/regions", h.listRegions)
	r.GET("/api/v1/dictionaries/:group", h.getDictionary)
	r.PUT("/admin/v1/dictionaries/:group", h.replaceDictionary)
	r.GET("/api/v1/industries", h.listIndustries)
	r.GET("/api/v1/job-categories", h.listJobCategories)

	r.GET("/api/v1/favorites", h.listFavorites)
	r.PUT("/api/v1/favorites/:job_id", h.addFavorite)
	r.DELETE("/api/v1/favorites/:job_id", h.removeFavorite)

	r.GET("/api/v1/browse-history", h.listBrowseHistory)
	r.POST("/api/v1/browse-history", h.recordBrowse)
	r.DELETE("/api/v1/browse-history", h.clearBrowseHistory)
}
