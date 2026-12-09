// Package files 是文件上传域模块：路由注册、存储编排与元数据生命周期。
//
// 通过 bootstrap.Register 自注册，cmd 只需空导入本包。
//
// 契约内路由全部要求登录；文件域被 C 端、企业端、后台共用，现有权限码
// 没有跨 scope 的文件权限，因此这里只声明认证与匿名规则，不绑定
// middleware.BindPermission（避免把 app/company 上传误限为 admin）。
//
// 契约外内部路由（local 存储所需）：
//   - PUT  /files/v1/local-uploads/{id}  接收 presign 后的真实字节
//   - GET  /files/v1/content/{key}       local 对象读取，供 file.url 直接打开
package files

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("files", Register)

	// local 对象读取地址需要能直接被浏览器打开，因此匿名；其余文件接口均需登录。
	middleware.AllowAnonymous("GET", "/files/v1/content/*")

	// 后台文件库：租户管理员查看与清理本租户上传文件。
	middleware.BindPermission("GET", "/admin/v1/files", consts.PermFileList)
	middleware.BindPermission("DELETE", "/admin/v1/files/:id", consts.PermFileDelete)
}

// Register 装配文件域路由。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// 静态路径放在 :id 之前，避免 presign 被当成 ID。
	r.POST("/files/v1/uploads", h.upload)
	r.POST("/files/v1/uploads/presign", h.presign)
	r.POST("/files/v1/uploads/:id/complete", h.complete)
	r.GET("/files/v1/uploads/:id", h.get)
	r.DELETE("/files/v1/uploads/:id", h.delete)

	r.GET("/admin/v1/files", h.adminList)
	r.DELETE("/admin/v1/files/:id", h.adminDelete)

	// 契约外：local 存储的直传落盘与内容读取。
	r.PUT("/files/v1/local-uploads/:id", h.localPut)
	r.GET("/files/v1/content/*any", h.content)
}
