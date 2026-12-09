package order

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	apio "recruit/server/api/v1/orders"
	"recruit/server/internal/consts"
	repo "recruit/server/internal/repository/order"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler { return &handler{svc: NewService()} }

func (h *handler) listPackages(r *ghttp.Request) {
	includeQuota := true
	if raw := strings.TrimSpace(r.Get("include_quota").String()); raw != "" {
		includeQuota = raw == "true" || raw == "1"
	}
	result, err := h.svc.ListPackages(r.Context(), includeQuota)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) currentSubscription(r *ghttp.Request) {
	result, err := h.svc.CurrentSubscription(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) listOrders(r *ghttp.Request) {
	filter := repo.OrderFilter{
		Type:        strings.TrimSpace(r.Get("type").String()),
		Statuses:    splitStatuses(r.Get("status").String()),
		CreatedFrom: parseTimeFilter(r, r.Get("created_from").String()),
		CreatedTo:   parseTimeFilter(r, r.Get("created_to").String()),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	}
	result, err := h.svc.ListCompanyOrders(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createOrder(r *ghttp.Request) {
	var req apio.OrderCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, created, err := h.svc.CreateOrder(r.Context(), req, r.Header.Get("Idempotency-Key"))
	if err != nil {
		r.SetError(err)
		return
	}
	_ = created
	resp.Created(r, result, "/company/v1/orders/"+strconv.FormatInt(result.ID, 10))
}

func (h *handler) getOrder(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetOrder(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) payOrder(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apio.PayRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.PayOrder(r.Context(), id, req, r.Header.Get("Idempotency-Key"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) cancelOrder(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CancelOrder(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) syncPayment(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.SyncPayment(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) listInvoices(r *ghttp.Request) {
	result, err := h.svc.ListCompanyInvoices(r.Context(), strings.TrimSpace(r.Get("status").String()), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) createInvoice(r *ghttp.Request) {
	var req apio.InvoiceCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, created, err := h.svc.CreateCompanyInvoice(r.Context(), req, r.Header.Get("Idempotency-Key"))
	if err != nil {
		r.SetError(err)
		return
	}
	_ = created
	resp.Created(r, result, "/company/v1/invoices/"+strconv.FormatInt(result.ID, 10))
}

func (h *handler) getInvoice(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetCompanyInvoice(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminListOrders(r *ghttp.Request) {
	filter := repo.OrderFilter{
		CompanyID:   r.Get("company_id").Int64(),
		Type:        strings.TrimSpace(r.Get("type").String()),
		Status:      strings.TrimSpace(r.Get("status").String()),
		Keyword:     strings.TrimSpace(r.Get("keyword").String()),
		CreatedFrom: parseTimeFilter(r, r.Get("created_from").String()),
		CreatedTo:   parseTimeFilter(r, r.Get("created_to").String()),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	}
	result, err := h.svc.AdminListOrders(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminGetOrder(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminGetOrder(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminRefundOrder(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apio.RefundRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminRefund(r.Context(), id, req, r.Header.Get("Idempotency-Key"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminListInvoices(r *ghttp.Request) {
	result, err := h.svc.AdminListInvoices(r.Context(), r.Get("company_id").Int64(), strings.TrimSpace(r.Get("status").String()), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminListPackages(r *ghttp.Request) {
	includeQuota := true
	if raw := strings.TrimSpace(r.Get("include_quota").String()); raw != "" {
		includeQuota = raw == "true" || raw == "1"
	}
	result, err := h.svc.AdminListPackages(r.Context(), includeQuota)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminListSubscriptions(r *ghttp.Request) {
	filter := repo.SubscriptionFilter{
		CompanyID: r.Get("company_id").Int64(),
		Status:    strings.TrimSpace(r.Get("status").String()),
		Page:      r.Get("page").Int(),
		PageSize:  r.Get("page_size").Int(),
	}
	result, err := h.svc.AdminListSubscriptions(r.Context(), filter)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminCancelSubscription(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminCancelSubscription(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminCreatePackageOrder(r *ghttp.Request) {
	companyID, err := parseID(r.Get("company_id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apio.AdminPackageOrderRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, _, err := h.svc.AdminCreatePackageOrder(r.Context(), companyID, req, r.Header.Get("Idempotency-Key"))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminIssueInvoice(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apio.InvoiceIssueRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminIssueInvoice(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminRejectInvoice(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apio.InvoiceRejectRequest
	if err = decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminRejectInvoice(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// paymentCallback 按渠道协议直接写响应体，不使用统一信封。
func (h *handler) paymentCallback(r *ghttp.Request) {
	channel := strings.TrimSpace(r.Get("channel").String())
	body := r.GetBody()
	status, payload := h.svc.Callback(r.Context(), channel, r.Header, body)
	r.Response.Header().Set("Content-Type", "application/json; charset=utf-8")
	r.Response.WriteHeader(status)
	r.Response.WriteJson(payload)
	_ = http.StatusOK
}

func splitStatuses(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	items := strings.Split(raw, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func parseTimeFilter(r *ghttp.Request, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return ""
	}
	return parsed.UTC().Format(dbTimeLayout)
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
