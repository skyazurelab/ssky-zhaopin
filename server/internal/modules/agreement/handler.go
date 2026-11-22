package agreement

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apiag "recruit/server/api/v1/agreement"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listEffective 处理 GET /api/v1/agreements。
func (h *handler) listEffective(r *ghttp.Request) {
	var requiresConsent *bool
	if raw := strings.TrimSpace(r.Get("requires_consent").String()); raw != "" {
		value := raw == "true" || raw == "1"
		requiresConsent = &value
	}
	result, err := h.svc.ListEffective(r.Context(), requiresConsent)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// getContent 处理 GET /api/v1/agreements/{code}。
func (h *handler) getContent(r *ghttp.Request) {
	code := strings.TrimSpace(r.Get("code").String())
	version := r.Get("version").Int()
	if version < 0 {
		version = 0
	}
	result, err := h.svc.GetContent(r.Context(), code, version)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminList 处理 GET /admin/v1/agreements。
func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(),
		r.Get("code").String(),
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

// adminGet 处理 GET /admin/v1/agreements/{id}。
func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// create 处理 POST /admin/v1/agreements。
func (h *handler) create(r *ghttp.Request) {
	var req apiag.CreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/agreements/"+strconv.FormatInt(result.ID, 10))
}

// update 处理 PATCH /admin/v1/agreements/{id}。
func (h *handler) update(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiag.UpdateRequest
	if err := decodeBody(r, &req); err != nil {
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

// delete 处理 DELETE /admin/v1/agreements/{id}。
func (h *handler) delete(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// publish 处理 POST /admin/v1/agreements/{id}/publish。
func (h *handler) publish(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiag.PublishRequest
	if body := strings.TrimSpace(string(r.GetBody())); body != "" {
		if err := json.Unmarshal([]byte(body), &req); err != nil {
			r.SetError(resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON"))
			return
		}
	}
	result, err := h.svc.Publish(r.Context(), id, req)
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
