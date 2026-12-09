package platform

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apip "recruit/server/api/v1/platform"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler { return &handler{svc: NewService()} }

func (h *handler) listTenants(r *ghttp.Request) {
	result, err := h.svc.ListTenants(
		r.Context(),
		strings.TrimSpace(r.Get("keyword").String()),
		strings.TrimSpace(r.Get("status").String()),
		r.Get("package_id").Int64(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createTenant(r *ghttp.Request) {
	var req apip.TenantCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateTenant(r.Context(), req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/platform/v1/tenants/"+strconv.FormatInt(result.ID, 10))
}

func (h *handler) getTenant(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetTenant(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) updateTenant(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.TenantUpdateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateTenant(r.Context(), id, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

type reasonRequest struct {
	Reason string `json:"reason"`
}

func (h *handler) disableTenant(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req reasonRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.DisableTenant(r.Context(), id, req.Reason, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) enableTenant(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.EnableTenant(r.Context(), id, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) listDomains(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListDomains(r.Context(), tenantID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createDomain(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.DomainCreateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateDomain(r.Context(), tenantID, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/platform/v1/domains/"+strconv.FormatInt(result.ID, 10))
}

func (h *handler) verifyDomain(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.VerifyDomain(r.Context(), id, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) setPrimaryDomain(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.SetPrimaryDomain(r.Context(), id, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) deleteDomain(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.DeleteDomain(r.Context(), id, r.GetClientIp(), r.Header.Get("User-Agent")); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) listPackages(r *ghttp.Request) {
	result, err := h.svc.ListPackages(
		r.Context(),
		strings.TrimSpace(r.Get("status").String()),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createPackage(r *ghttp.Request) {
	var req apip.PackageUpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreatePackage(r.Context(), req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/platform/v1/packages/"+strconv.FormatInt(result.ID, 10))
}

func (h *handler) getPackage(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetPackage(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) updatePackage(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.PackageUpsertRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdatePackage(r.Context(), id, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) getQuotas(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetQuotas(r.Context(), tenantID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) updateQuotas(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.QuotaUpdateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateQuotas(r.Context(), tenantID, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) listSubscriptions(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListSubscriptions(
		r.Context(), tenantID,
		strings.TrimSpace(r.Get("status").String()),
		r.Get("page").Int(), r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) grantSubscription(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.SubscriptionGrantRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GrantSubscription(r.Context(), tenantID, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/platform/v1/tenants/"+strconv.FormatInt(tenantID, 10)+"/subscriptions")
}

func (h *handler) cancelSubscription(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req reasonRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CancelSubscription(r.Context(), id, req.Reason, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) getWechat(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetWechatConfig(r.Context(), tenantID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) updateWechat(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.WechatConfigUpdateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateWechatConfig(r.Context(), tenantID, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) verifyWechat(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.VerifyWechatConfig(r.Context(), tenantID, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createImpersonation(r *ghttp.Request) {
	tenantID, err := parseID(r.Get("tenant_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apip.ImpersonationCreateRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateImpersonation(r.Context(), tenantID, req, r.GetClientIp(), r.Header.Get("User-Agent"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "")
}

func (h *handler) listImpersonations(r *ghttp.Request) {
	result, err := h.svc.ListImpersonations(
		r.Context(),
		r.Get("tenant_id").Int64(),
		r.Get("operator_id").Int64(),
		strings.TrimSpace(r.Get("status").String()),
		r.Get("page").Int(), r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) revokeImpersonation(r *ghttp.Request) {
	id := strings.TrimSpace(r.Get("id").String())
	if id == "" {
		r.SetError(resp.NewError(consts.CodeNotFound, "代登录记录不存在"))
		return
	}
	if err := h.svc.RevokeImpersonation(r.Context(), id, r.GetClientIp(), r.Header.Get("User-Agent")); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) listAuditLogs(r *ghttp.Request) {
	result, err := h.svc.ListAuditLogs(
		r.Context(),
		strings.TrimSpace(r.Get("action").String()),
		strings.TrimSpace(r.Get("target_type").String()),
		strings.TrimSpace(r.Get("target_id").String()),
		r.Get("operator_id").Int64(),
		strings.TrimSpace(r.Get("created_from").String()),
		strings.TrimSpace(r.Get("created_to").String()),
		r.Get("page").Int(), r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) webhookVerify(r *ghttp.Request) {
	query := r.URL.Query()
	value, err := h.svc.VerifyWechatURL(
		r.Context(),
		query.Get("signature"),
		query.Get("timestamp"),
		query.Get("nonce"),
		query.Get("echostr"),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	writePlain(r, value)
}

func (h *handler) webhookMessage(r *ghttp.Request) {
	query := r.URL.Query()
	if err := h.svc.HandleWechatMessage(
		r.Context(),
		query.Get("signature"),
		query.Get("timestamp"),
		query.Get("nonce"),
	); err != nil {
		r.SetError(err)
		return
	}
	writePlain(r, "success")
}

func writePlain(r *ghttp.Request, value string) {
	r.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	r.Response.WriteHeader(http.StatusOK)
	r.Response.Write(value)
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

// menus 处理 GET /platform/v1/menus，返回当前平台账号可见菜单。
func (h *handler) menus(r *ghttp.Request) {
	result, err := h.svc.Menus(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}
