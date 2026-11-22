package feedback

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apifb "recruit/server/api/v1/feedback"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listMine 处理 GET /api/v1/feedback。
func (h *handler) listMine(r *ghttp.Request) {
	result, err := h.svc.ListMine(r.Context(), r.Get("status").String(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// create 处理 POST /api/v1/feedback。
func (h *handler) create(r *ghttp.Request) {
	var req apifb.FeedbackCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/api/v1/feedback/"+strconv.FormatInt(result.ID, 10))
}

// getMine 处理 GET /api/v1/feedback/{id}。
func (h *handler) getMine(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetMine(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminList 处理 GET /admin/v1/feedback。
func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(), FeedbackListFilter{
		Type:        r.Get("type").String(),
		Status:      r.Get("status").String(),
		Keyword:     r.Get("keyword").String(),
		SLABreached: r.Get("sla_breached").String(),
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

// adminGet 处理 GET /admin/v1/feedback/{id}。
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

// reply 处理 POST /admin/v1/feedback/{id}/reply。
func (h *handler) reply(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apifb.FeedbackReplyRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Reply(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// listMyComplaints 处理 GET /api/v1/complaints。
func (h *handler) listMyComplaints(r *ghttp.Request) {
	result, err := h.svc.ListMyComplaints(r.Context(), r.Get("status").String(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// createComplaint 处理 POST /api/v1/complaints。
func (h *handler) createComplaint(r *ghttp.Request) {
	var req apifb.ComplaintCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateComplaint(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/api/v1/complaints/"+strconv.FormatInt(result.ID, 10))
}

// getMyComplaint 处理 GET /api/v1/complaints/{id}。
func (h *handler) getMyComplaint(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetMyComplaint(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminListComplaints 处理 GET /admin/v1/complaints。
func (h *handler) adminListComplaints(r *ghttp.Request) {
	result, err := h.svc.AdminListComplaints(r.Context(), ComplaintListFilter{
		TargetType:  r.Get("target_type").String(),
		TargetID:    r.Get("target_id").String(),
		Reason:      r.Get("reason").String(),
		Status:      r.Get("status").String(),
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

// adminGetComplaint 处理 GET /admin/v1/complaints/{id}。
func (h *handler) adminGetComplaint(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminGetComplaint(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// handleComplaint 处理 POST /admin/v1/complaints/{id}/handle。
func (h *handler) handleComplaint(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apifb.ComplaintHandleRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.HandleComplaint(r.Context(), id, req)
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

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeBadRequest, "id 不合法")
	}
	return id, nil
}
