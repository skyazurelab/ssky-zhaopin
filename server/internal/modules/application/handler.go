package application

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/applications"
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
	result, err := h.svc.ListMine(
		r.Context(),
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

func (h *handler) create(r *ghttp.Request) {
	key := strings.ToLower(strings.TrimSpace(r.Header.Get("Idempotency-Key")))
	if err := ValidateIdempotencyKey(key); err != nil {
		r.SetError(err)
		return
	}
	var request applications.ApplicationCreateRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Create(r.Context(), request, key)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, fmt.Sprintf("/api/v1/applications/%d", object.ID))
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

func (h *handler) withdraw(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request applications.ApplicationWithdrawRequest
	if err = decodeOptionalJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Withdraw(r.Context(), id, request.Reason)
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
	unreadOnly, err := optionalBool(r, "unread_only")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CompanyList(r.Context(), CompanyQuery{
		Status:      r.Get("status").String(),
		JobID:       r.Get("job_id").Int64(),
		Keyword:     r.Get("keyword").String(),
		UnreadOnly:  unreadOnly != nil && *unreadOnly,
		AppliedFrom: r.Get("applied_from").String(),
		AppliedTo:   r.Get("applied_to").String(),
		Sort:        r.Get("sort").String(),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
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

func (h *handler) companyUpdateStatus(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request applications.ApplicationStatusUpdateRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.CompanyUpdateStatus(r.Context(), id, request.Status, request.Remark)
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
		CompanyID: r.Get("company_id").Int64(),
		JobID:     r.Get("job_id").Int64(),
		Status:    r.Get("status").String(),
		Keyword:   r.Get("keyword").String(),
		Page:      r.Get("page").Int(),
		PageSize:  r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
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

func decodeOptionalJSON(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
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
