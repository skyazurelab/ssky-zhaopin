package company

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/companies"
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

// listPublic 处理 GET /api/v1/companies。
func (h *handler) listPublic(r *ghttp.Request) {
	verified, err := optionalBoolQuery(r, "verified")
	if err != nil {
		r.SetError(err)
		return
	}
	hasJobs, err := optionalBoolQuery(r, "has_jobs")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListPublic(r.Context(), PublicListFilter{
		Keyword:    strings.TrimSpace(r.Get("keyword").String()),
		IndustryID: r.Get("industry_id").Int64(),
		Scale:      strings.TrimSpace(r.Get("scale").String()),
		CityCode:   strings.TrimSpace(r.Get("city_code").String()),
		Verified:   verified,
		HasJobs:    hasJobs != nil && *hasJobs,
		Page:       r.Get("page").Int(),
		PageSize:   r.Get("page_size").Int(),
		Sort:       strings.TrimSpace(r.Get("sort").String()),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// detail 处理 GET /api/v1/companies/{id}。
func (h *handler) detail(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Detail(r.Context(), id, r.Get("job_limit").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 企业端资料
// ---------------------------------------------------------------------------

// getProfile 处理 GET /company/v1/profile。
func (h *handler) getProfile(r *ghttp.Request) {
	result, err := h.svc.GetProfile(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// updateProfile 处理 PATCH /company/v1/profile。
func (h *handler) updateProfile(r *ghttp.Request) {
	var req companies.CompanyProfileUpdateRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateProfile(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 子账号
// ---------------------------------------------------------------------------

// listMembers 处理 GET /company/v1/members。
func (h *handler) listMembers(r *ghttp.Request) {
	result, err := h.svc.ListMembers(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// createMember 处理 POST /company/v1/members。
func (h *handler) createMember(r *ghttp.Request) {
	var req companies.MemberCreateRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateMember(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/company/v1/members/"+strconv.FormatInt(result.ID, 10))
}

// updateMember 处理 PATCH /company/v1/members/{id}。
func (h *handler) updateMember(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var req companies.MemberUpdateRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateMember(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// disableMember 处理 DELETE /company/v1/members/{id}。
func (h *handler) disableMember(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.DisableMember(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// resetMemberPassword 处理 POST /company/v1/members/{id}/reset-password。
func (h *handler) resetMemberPassword(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var req companies.ResetPasswordRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.ResetMemberPassword(r.Context(), id, req); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// dashboard 处理 GET /company/v1/dashboard。
func (h *handler) dashboard(r *ghttp.Request) {
	result, err := h.svc.Dashboard(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// adminList 处理 GET /admin/v1/companies。
func (h *handler) adminList(r *ghttp.Request) {
	withTotal := true
	if raw := strings.TrimSpace(r.Get("with_total").String()); raw != "" {
		withTotal = raw != "0"
	}
	result, err := h.svc.AdminList(r.Context(), AdminListFilter{
		Keyword:    strings.TrimSpace(r.Get("keyword").String()),
		Status:     strings.TrimSpace(r.Get("status").String()),
		IndustryID: r.Get("industry_id").Int64(),
		WithTotal:  withTotal,
		Page:       r.Get("page").Int(),
		PageSize:   r.Get("page_size").Int(),
		Sort:       strings.TrimSpace(r.Get("sort").String()),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminGet 处理 GET /admin/v1/companies/{id}。
func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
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

// adminUpdate 处理 PATCH /admin/v1/companies/{id}。
func (h *handler) adminUpdate(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var req companies.AdminCompanyUpdateRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminUpdate(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminApprove 处理 POST /admin/v1/companies/{id}/approve。
func (h *handler) adminApprove(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var req companies.ReviewRequest
	if err = decodeBody(r, &req, false); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Approve(r.Context(), id, req.Remark)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminReject 处理 POST /admin/v1/companies/{id}/reject。
func (h *handler) adminReject(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var req companies.ReviewRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Reject(r.Context(), id, req.Remark)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminBatchReview 处理 POST /admin/v1/company-reviews。
func (h *handler) adminBatchReview(r *ghttp.Request) {
	var req companies.BatchReviewRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.BatchReview(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 参数解析
// ---------------------------------------------------------------------------

func parsePathID(r *ghttp.Request, key string) (int64, error) {
	id := r.Get(key).Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, key+" 必须为正整数")
	}
	return id, nil
}

func decodeBody(r *ghttp.Request, pointer any, required bool) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		if required {
			return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
		}
		return nil
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

// optionalBoolQuery 区分“未传”与“传了 false”。
func optionalBoolQuery(r *ghttp.Request, key string) (*bool, error) {
	raw := strings.TrimSpace(r.Get(key).String())
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, resp.NewError(consts.CodeBadRequest, key+" 需为 true 或 false")
	}
	return &value, nil
}
