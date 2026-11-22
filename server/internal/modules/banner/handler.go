package banner

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apibanners "recruit/server/api/v1/banners"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listPublic 处理 GET /api/v1/banners。
func (h *handler) listPublic(r *ghttp.Request) {
	result, err := h.svc.ListPublic(r.Context(), r.Get("position").String(), r.Get("client").String())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminList 处理 GET /admin/v1/banners。
func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.List(r.Context(), ListFilter{
		Position:   r.Get("position").String(),
		Client:     r.Get("client").String(),
		Status:     r.Get("status").String(),
		ActiveOnly: parseBool(r.Get("active_only").String()),
		Keyword:    r.Get("keyword").String(),
		Sort:       r.Get("sort").String(),
		Page:       r.Get("page").Int(),
		PageSize:   r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminGet 处理 GET /admin/v1/banners/{id}。
func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Get(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminCreate 处理 POST /admin/v1/banners。
func (h *handler) adminCreate(r *ghttp.Request) {
	var req apibanners.CreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/banners/"+strconv.FormatInt(result.ID, 10))
}

// adminUpdate 处理 PATCH /admin/v1/banners/{id}。
func (h *handler) adminUpdate(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apibanners.UpdateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminDelete 处理 DELETE /admin/v1/banners/{id}。
func (h *handler) adminDelete(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.Delete(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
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

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}
