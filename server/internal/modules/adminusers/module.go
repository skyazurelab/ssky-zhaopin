// Package adminusers 实现后台账号、角色与权限树。
package adminusers

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("adminusers", Register)

	middleware.BindPermission("GET", "/admin/v1/users", consts.PermAdminUserRead)
	middleware.BindPermission("POST", "/admin/v1/users", consts.PermAdminUserCreate)
	middleware.BindPermission("GET", "/admin/v1/users/:id", consts.PermAdminUserRead)
	middleware.BindPermission("PATCH", "/admin/v1/users/:id", consts.PermAdminUserUpdate)
	middleware.BindPermission("POST", "/admin/v1/users/:id/status", consts.PermAdminUserUpdate)

	middleware.BindPermission("GET", "/admin/v1/roles", consts.PermRoleRead)
	middleware.BindPermission("POST", "/admin/v1/roles", consts.PermRoleCreate)
	middleware.BindPermission("GET", "/admin/v1/roles/:id", consts.PermRoleRead)
	middleware.BindPermission("PATCH", "/admin/v1/roles/:id", consts.PermRoleUpdate)
	middleware.BindPermission("DELETE", "/admin/v1/roles/:id", consts.PermRoleDelete)

	middleware.BindPermission("GET", "/admin/v1/permissions/tree", consts.PermRoleRead)
}

// Register 装配后台账号 11 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/admin/v1/users", h.listUsers)
	r.POST("/admin/v1/users", h.createUser)
	r.GET("/admin/v1/users/:id", h.getUser)
	r.PATCH("/admin/v1/users/:id", h.updateUser)
	r.POST("/admin/v1/users/:id/status", h.setStatus)

	r.GET("/admin/v1/roles", h.listRoles)
	r.POST("/admin/v1/roles", h.createRole)
	r.GET("/admin/v1/roles/:id", h.getRole)
	r.PATCH("/admin/v1/roles/:id", h.updateRole)
	r.DELETE("/admin/v1/roles/:id", h.deleteRole)

	r.GET("/admin/v1/permissions/tree", h.permissionTree)
	r.GET("/admin/v1/menus", h.menus)
}
