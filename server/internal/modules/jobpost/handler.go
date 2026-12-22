package jobpost

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/jobposts"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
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

func (h *handler) listPublic(r *ghttp.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		r.SetError(err)
		return
	}
	filter.Public = true
	filter.IncludeStats = false
	if filter.Status != "" {
		filter.Status = ""
	}
	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) getPublic(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	detail, err := h.svc.Detail(optionalPrincipal(r), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, detail)
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

func (h *handler) companyList(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	filter, err := parseListFilter(r)
	if err != nil {
		r.SetError(err)
		return
	}
	filter.CompanyID = companyID
	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyCreate(r *ghttp.Request) {
	companyID, companyUserID, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.CreateRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.Create(r.Context(), companyID, companyUserID, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, job, fmt.Sprintf("/company/v1/job-posts/%d", job.ID))
}

func (h *handler) companyGet(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.GetForCompany(r.Context(), id, companyID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, job)
}

func (h *handler) companyUpdate(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.UpdateRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.UpdateForCompany(r.Context(), id, companyID, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, job)
}

func (h *handler) companyDelete(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	reason := strings.TrimSpace(r.Get("reason").String())
	if err = h.svc.DeleteForCompany(r.Context(), id, companyID, reason); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) companySubmit(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Submit(r.Context(), id, companyID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyClose(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.CloseRequest
	if err = decodeBody(r, &req, false); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Close(r.Context(), id, companyID, req.Reason)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyRefresh(r *ghttp.Request) {
	companyID, _, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	key := strings.ToLower(strings.TrimSpace(r.Header.Get("Idempotency-Key")))
	if key != "" && (utf8.RuneCountInString(key) < 8 || utf8.RuneCountInString(key) > 64) {
		r.SetError(errValidation([]jobposts.FieldError{{Field: "Idempotency-Key", Code: "invalid_length", Message: "幂等键长度为 8-64"}}))
		return
	}
	result, err := h.svc.Refresh(r.Context(), id, companyID, key)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyDuplicate(r *ghttp.Request) {
	companyID, companyUserID, err := h.svc.CompanyActor(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.Duplicate(r.Context(), id, companyID, companyUserID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, job, fmt.Sprintf("/company/v1/job-posts/%d", job.ID))
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

func (h *handler) adminList(r *ghttp.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		r.SetError(err)
		return
	}
	filter.IncludeStats = true
	filter.WithTotal = withTotal(r)
	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.GetForAdmin(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, job)
}

func (h *handler) adminUpdate(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.UpdateRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	job, err := h.svc.UpdateForAdmin(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, job)
}

func (h *handler) adminDelete(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	reason := strings.TrimSpace(r.Get("reason").String())
	if err = h.svc.DeleteForAdmin(r.Context(), id, reason); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) adminApprove(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.ReviewRequest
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

func (h *handler) adminReject(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.RejectRequest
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

func (h *handler) adminOffline(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var req jobposts.OfflineRequest
	if err = decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Offline(r.Context(), id, req.Reason)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminBatchReview(r *ghttp.Request) {
	var req jobposts.BatchReviewRequest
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

// optionalPrincipal 为匿名路由补充“有 token 但未强制认证”的身份，
// 用于 C 端详情返回 is_favorite / application_status。token 无效时按匿名处理。
func optionalPrincipal(r *ghttp.Request) context.Context {
	ctx := r.Context()
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ctx
	}
	claims, err := authn.Parse(strings.TrimSpace(parts[1]), authn.Secret(ctx))
	if err != nil || claims.TenantID != tenantctx.ID(ctx) {
		return ctx
	}
	principal := authn.Principal{
		TenantID: claims.TenantID,
		Subject:  claims.Subject,
		Scope:    claims.Scope,
		Ver:      claims.Ver,
		JTI:      claims.ID,
		ActBy:    claims.ActBy,
		Readonly: claims.Readonly,
	}
	if claims.ExpiresAt != nil {
		principal.ExpiresAt = claims.ExpiresAt.Time
	}
	return authn.WithPrincipal(ctx, principal)
}

func parseID(r *ghttp.Request) (int64, error) {
	id := r.Get("id").Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, "id 必须为正整数")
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

func parseListFilter(r *ghttp.Request) (ListFilter, error) {
	filter := ListFilter{
		Keyword:        strings.TrimSpace(r.Get("keyword").String()),
		Status:         strings.TrimSpace(r.Get("status").String()),
		CategoryID:     r.Get("category_id").Int64(),
		IndustryID:     r.Get("industry_id").Int64(),
		EmploymentType: firstQuery(r, "employment_type", "job_type"),
		CityCode:       firstQuery(r, "city_code", "city_id"),
		DistrictCode:   strings.TrimSpace(r.Get("district_code").String()),
		SalaryMinCent:  r.Get("salary_min_cent").Int64(),
		Experience:     firstQuery(r, "experience_level", "experience"),
		Education:      firstQuery(r, "education_level", "education"),
		CompanyID:      r.Get("company_id").Int64(),
		Page:           r.Get("page").Int(),
		PageSize:       r.Get("page_size").Int(),
		Sort:           strings.TrimSpace(r.Get("sort").String()),
		WithTotal:      withTotal(r),
	}
	if query := r.URL.Query(); query.Has("is_top") {
		value := r.Get("is_top").Bool()
		filter.IsTop = &value
	}
	if filter.EmploymentType != "" && filter.EmploymentType != "all" {
		if filter.EmploymentType != "full_time" && filter.EmploymentType != "part_time" && filter.EmploymentType != "internship" {
			return filter, errValidation([]jobposts.FieldError{{Field: "employment_type", Code: "invalid", Message: "雇佣类型不合法"}})
		}
	}
	return filter, nil
}

// firstQuery 返回第一个非空查询参数，兼容契约名与产品语言中的别名。
func firstQuery(r *ghttp.Request, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(r.Get(key).String()); value != "" {
			return value
		}
	}
	return ""
}

func withTotal(r *ghttp.Request) bool {
	value := r.Get("with_total")
	if value.IsNil() || value.String() == "" {
		return true
	}
	return value.Int() != 0
}
