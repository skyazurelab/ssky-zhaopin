package adminusers

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apiu "recruit/server/api/v1/adminuser"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listUsers 处理 GET /admin/v1/users。
func (h *handler) listUsers(r *ghttp.Request) {
	result, err := h.svc.ListUsers(r.Context(),
		r.Get("keyword").String(),
		r.Get("role_id").Int64(),
		r.Get("status").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// createUser 处理 POST /admin/v1/users。
func (h *handler) createUser(r *ghttp.Request) {
	var req apiu.CreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateUser(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/users/"+strconv.FormatInt(result.ID, 10))
}

// getUser 处理 GET /admin/v1/users/{id}。
func (h *handler) getUser(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetUser(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// updateUser 处理 PATCH /admin/v1/users/{id}。
func (h *handler) updateUser(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiu.UpdateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateUser(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// setStatus 处理 POST /admin/v1/users/{id}/status。
func (h *handler) setStatus(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiu.StatusRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.SetStatus(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// listRoles 处理 GET /admin/v1/roles。
func (h *handler) listRoles(r *ghttp.Request) {
	result, err := h.svc.ListRoles(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// createRole 处理 POST /admin/v1/roles。
func (h *handler) createRole(r *ghttp.Request) {
	var req apiu.RoleRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateRole(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/roles/"+strconv.FormatInt(result.ID, 10))
}

// getRole 处理 GET /admin/v1/roles/{id}。
func (h *handler) getRole(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetRole(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// updateRole 处理 PATCH /admin/v1/roles/{id}。
func (h *handler) updateRole(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiu.RoleRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateRole(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// deleteRole 处理 DELETE /admin/v1/roles/{id}。
func (h *handler) deleteRole(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err := h.svc.DeleteRole(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// permissionTree 处理 GET /admin/v1/permissions/tree。
func (h *handler) permissionTree(r *ghttp.Request) {
	result, err := h.svc.PermissionTree(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// menus 处理 GET /admin/v1/menus。
func (h *handler) menus(r *ghttp.Request) {
	result, err := h.svc.Menus(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func decodeBody(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeNotFound, "资源不存在")
	}
	return id, nil
}
