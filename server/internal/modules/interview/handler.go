package interview

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/interviews"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

func (h *handler) listMine(r *ghttp.Request) {
	upcomingOnly, err := optionalBool(r, "upcoming_only")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListMine(
		r.Context(),
		r.Get("status").String(),
		upcomingOnly != nil && *upcomingOnly,
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) getMine(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.GetMine(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) confirm(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Confirm(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) cancel(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request interviews.InterviewCancelRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CancelMine(r.Context(), id, request.Reason)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

func (h *handler) companyList(r *ghttp.Request) {
	result, err := h.svc.CompanyList(r.Context(), CompanyQuery{
		Status:        r.Get("status").String(),
		JobID:         r.Get("job_id").Int64(),
		ScheduledFrom: r.Get("scheduled_from").String(),
		ScheduledTo:   r.Get("scheduled_to").String(),
		Sort:          r.Get("sort").String(),
		Page:          r.Get("page").Int(),
		PageSize:      r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyCreate(r *ghttp.Request) {
	var request interviews.InterviewCreateRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Create(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, fmt.Sprintf("/company/v1/interviews/%d", object.ID))
}

func (h *handler) companyGet(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CompanyGet(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) companyUpdate(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request interviews.InterviewUpdateRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CompanyUpdate(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) companyComplete(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request interviews.InterviewCompleteRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CompanyComplete(r.Context(), id, request.Feedback)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) companyCancel(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request interviews.InterviewCancelRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CompanyCancel(r.Context(), id, request.Reason)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(), AdminQuery{
		CompanyID:     r.Get("company_id").Int64(),
		Status:        r.Get("status").String(),
		ScheduledFrom: r.Get("scheduled_from").String(),
		ScheduledTo:   r.Get("scheduled_to").String(),
		Page:          r.Get("page").Int(),
		PageSize:      r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 参数辅助
// ---------------------------------------------------------------------------

func parsePathID(r *ghttp.Request, key string) (int64, error) {
	id := r.Get(key).Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, key+" 必须为正整数")
	}
	return id, nil
}

func decodeJSON(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

func optionalBool(r *ghttp.Request, key string) (*bool, error) {
	raw := strings.TrimSpace(r.Get(key).String())
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, resp.NewError(consts.CodeBadRequest, key+" 必须是布尔值")
	}
	return &value, nil
}
