package system

import (
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apisys "recruit/server/api/v1/system"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// appConfig 处理 GET /api/v1/app-config。
func (h *handler) appConfig(r *ghttp.Request) {
	result, err := h.svc.AppConfig(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// getSettings 处理 GET /admin/v1/settings。
func (h *handler) getSettings(r *ghttp.Request) {
	result, err := h.svc.GetSettings(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// updateSettings 处理 PATCH /admin/v1/settings。
func (h *handler) updateSettings(r *ghttp.Request) {
	var req apisys.SettingsUpdateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateSettings(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// dashboard 处理 GET /admin/v1/dashboard。
func (h *handler) dashboard(r *ghttp.Request) {
	result, err := h.svc.Dashboard(r.Context(), r.Get("days").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// listAuditLogs 处理 GET /admin/v1/audit-logs。
func (h *handler) listAuditLogs(r *ghttp.Request) {
	result, err := h.svc.ListAuditLogs(r.Context(), AuditLogFilter{
		Action:      r.Get("action").String(),
		TargetType:  r.Get("target_type").String(),
		TargetID:    r.Get("target_id").String(),
		OperatorID:  r.Get("operator_id").Int64(),
		CreatedFrom: r.Get("created_from").String(),
		CreatedTo:   r.Get("created_to").String(),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// getTask 处理 GET /admin/v1/tasks/{id}。
func (h *handler) getTask(r *ghttp.Request) {
	result, err := h.svc.GetTask(r.Context(), r.Get("id").String())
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
