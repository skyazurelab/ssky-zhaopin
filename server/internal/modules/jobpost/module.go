// Package jobpost 是职位域模块：路由注册、状态机与聚合。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包；通过 middleware 的
// AllowAnonymous / BindPermission 声明匿名与权限规则，不修改共享中间件文件。
package jobpost

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("jobpost", Register)

	// C 端匿名路由（middleware 已有默认注册，这里显式声明保持模块自包含）。
	middleware.AllowAnonymous("GET", "/api/v1/job-posts")
	middleware.AllowAnonymous("GET", "/api/v1/job-posts/:id")

	// 企业端。
	middleware.BindPermission("GET", "/company/v1/job-posts", consts.PermCJobPost)
	middleware.BindPermission("POST", "/company/v1/job-posts", consts.PermCJobPostCreate)
	middleware.BindPermission("GET", "/company/v1/job-posts/:id", consts.PermCJobPost)
	middleware.BindPermission("PATCH", "/company/v1/job-posts/:id", consts.PermCJobPostUpdate)
	middleware.BindPermission("DELETE", "/company/v1/job-posts/:id", consts.PermCJobPostDelete)
	middleware.BindPermission("POST", "/company/v1/job-posts/:id/submit", consts.PermCJobPostSubmit)
	middleware.BindPermission("POST", "/company/v1/job-posts/:id/close", consts.PermCJobPostClose)
	middleware.BindPermission("POST", "/company/v1/job-posts/:id/refresh", consts.PermCJobPostRefresh)
	middleware.BindPermission("POST", "/company/v1/job-posts/:id/duplicate", consts.PermCJobPostCreate)

	// 租户后台。契约中的 job_post.read / job_post.audit 不在权限码表里，
	// 映射到最接近且已存在的 job_post.list / view / approve / reject / offline。
	middleware.BindPermission("GET", "/admin/v1/job-posts", consts.PermJobPostList)
	middleware.BindPermission("GET", "/admin/v1/job-posts/:id", consts.PermJobPostView)
	middleware.BindPermission("PATCH", "/admin/v1/job-posts/:id", consts.PermJobPostUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/job-posts/:id", consts.PermJobPostDelete)
	middleware.BindPermission("POST", "/admin/v1/job-posts/:id/approve", consts.PermJobPostApprove)
	middleware.BindPermission("POST", "/admin/v1/job-posts/:id/reject", consts.PermJobPostReject)
	middleware.BindPermission("POST", "/admin/v1/job-posts/:id/offline", consts.PermJobPostOffline)
	middleware.BindPermission("POST", "/admin/v1/job-post-reviews", consts.PermJobPostApprove)
}

// Register 装配职位域全部路由。批量审核使用独立集合资源 /admin/v1/job-post-reviews，
// 与 /admin/v1/job-posts/:id 不冲突。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/job-posts", h.listPublic)
	r.GET("/api/v1/job-posts/:id", h.getPublic)

	r.GET("/company/v1/job-posts", h.companyList)
	r.POST("/company/v1/job-posts", h.companyCreate)
	r.GET("/company/v1/job-posts/:id", h.companyGet)
	r.PATCH("/company/v1/job-posts/:id", h.companyUpdate)
	r.DELETE("/company/v1/job-posts/:id", h.companyDelete)
	r.POST("/company/v1/job-posts/:id/submit", h.companySubmit)
	r.POST("/company/v1/job-posts/:id/close", h.companyClose)
	r.POST("/company/v1/job-posts/:id/refresh", h.companyRefresh)
	r.POST("/company/v1/job-posts/:id/duplicate", h.companyDuplicate)

	r.GET("/admin/v1/job-posts", h.adminList)
	r.GET("/admin/v1/job-posts/:id", h.adminGet)
	r.PATCH("/admin/v1/job-posts/:id", h.adminUpdate)
	r.DELETE("/admin/v1/job-posts/:id", h.adminDelete)
	r.POST("/admin/v1/job-posts/:id/approve", h.adminApprove)
	r.POST("/admin/v1/job-posts/:id/reject", h.adminReject)
	r.POST("/admin/v1/job-posts/:id/offline", h.adminOffline)
	r.POST("/admin/v1/job-post-reviews", h.adminBatchReview)
}
