// Package order 实现套餐订阅、支付订单、退款与发票。
package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apio "recruit/server/api/v1/orders"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/invoice"
	"recruit/server/internal/metrics"
	"recruit/server/internal/model"
	"recruit/server/internal/payment"
	repo "recruit/server/internal/repository/order"
	quotarepo "recruit/server/internal/repository/quota"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const dbTimeLayout = "2006-01-02 15:04:05"

const orderTTL = 30 * time.Minute

var cst = time.FixedZone("CST", 8*3600)

// normalizeIdempotencyKey 统一幂等键为小写去空白，避免 MySQL ai_ci 与 PG/DM/SQLite 精确比较的分叉。
func normalizeIdempotencyKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}

// boostPrices 是置顶档位价格（分）。生产环境应改为平台配置，当前按产品定价固化。
var boostPrices = map[int]int64{7: 6900, 15: 12900, 30: 19900}

var payChannels = map[string]bool{
	"wechat_jsapi":  true,
	"wechat_native": true,
	"wechat_h5":     true,
	"alipay_page":   true,
	"alipay_wap":    true,
}

// Service 是交易域业务实现。
type Service struct {
	pay  *payment.Registry
	docs *invoice.Store
}

// NewService 构造服务。
func NewService() *Service { return &Service{pay: payment.NewRegistry(), docs: invoice.NewStore()} }

// NewServiceWithRegistry 允许对账任务与测试注入自定义渠道注册表。
func NewServiceWithRegistry(registry *payment.Registry) *Service {
	if registry == nil {
		registry = payment.NewRegistry()
	}
	return &Service{pay: registry, docs: invoice.NewStore()}
}

// SetInvoiceStore 允许测试注入开票文件存储。
func (s *Service) SetInvoiceStore(store *invoice.Store) {
	if store != nil {
		s.docs = store
	}
}

var (
	syncMu   sync.Mutex
	lastSync = map[int64]time.Time{}
)

func requireCompanyActor(ctx context.Context) (companyID, companyUserID int64, err error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, 0, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	if principal.Scope != consts.ScopeCompany {
		return 0, 0, resp.NewError(consts.CodeForbidden, "仅企业账号可访问")
	}
	subject := strings.TrimSpace(principal.Subject)
	if idx := strings.LastIndex(subject, ":"); idx >= 0 {
		subject = subject[idx+1:]
	}
	userID, parseErr := strconv.ParseInt(subject, 10, 64)
	if parseErr != nil || userID <= 0 {
		return 0, 0, resp.NewError(consts.CodeForbidden, "企业身份无效")
	}
	user, lookupErr := repo.GetCompanyUser(ctx, userID)
	if lookupErr != nil {
		return 0, 0, resp.NewError(consts.CodeInternal, "企业账号查询失败")
	}
	if user == nil || user.CompanyID <= 0 {
		return 0, 0, resp.NewError(consts.CodeForbidden, "企业身份无效")
	}
	if user.Status == consts.AccountStatusDisabled {
		return 0, 0, resp.NewError(consts.CodeForbidden, "企业账号已停用")
	}
	return user.CompanyID, user.ID, nil
}

func requireAdminActor(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	if principal.Scope != consts.ScopeAdmin {
		return 0, resp.NewError(consts.CodeForbidden, "仅租户后台可访问")
	}
	subject := strings.TrimSpace(principal.Subject)
	if idx := strings.LastIndex(subject, ":"); idx >= 0 {
		subject = subject[idx+1:]
	}
	id, err := strconv.ParseInt(subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeUnauthorized, "invalid admin subject")
	}
	return id, nil
}

func nowDB() string { return time.Now().UTC().Format(dbTimeLayout) }

func formatOut(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, layout := range []string{dbTimeLayout, time.RFC3339, "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return parsed.In(cst).Format(time.RFC3339)
		}
	}
	return value
}

func formatOutPtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatOut(*value)
	return &formatted
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func intPtrOrNil(value int) *int {
	if value <= 0 {
		return nil
	}
	v := value
	return &v
}

func int64PtrOrNil(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	v := value
	return &v
}

func isPast(value *string, now time.Time) bool {
	if value == nil || strings.TrimSpace(*value) == "" {
		return false
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, *value, time.UTC)
	if err != nil {
		return false
	}
	return !parsed.After(now)
}

func errValidation(fields []apio.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}

func newOrderNo() string {
	suffix := trace.New()
	if len(suffix) > 6 {
		suffix = suffix[len(suffix)-6:]
	}
	return "PO" + time.Now().In(cst).Format("20060102150405") + strings.ToUpper(suffix)
}

func newRefundNo() string {
	value := trace.New()
	if len(value) > 20 {
		value = value[:20]
	}
	return "RF" + strings.ToUpper(value)
}

func pageOf(page, pageSize int) (int, int) {
	return consts.NormalizePage(page, pageSize)
}

// ListPackages 返回可购套餐。
func (s *Service) ListPackages(ctx context.Context, includeQuota bool) (apio.PackageList, error) {
	if _, _, err := requireCompanyActor(ctx); err != nil {
		return apio.PackageList{}, err
	}
	rows, err := repo.ListPackages(ctx)
	if err != nil {
		return apio.PackageList{}, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	return mapPackages(rows, includeQuota), nil
}

// CurrentSubscription 返回企业当前生效订阅，未购买返回 nil。
func (s *Service) CurrentSubscription(ctx context.Context) (*apio.Subscription, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetActiveSubscription(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	if row == nil {
		return nil, nil
	}
	pkg, err := repo.GetPackage(ctx, row.PackageID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	if pkg == nil {
		return nil, nil
	}
	now := time.Now().UTC()
	memberUsed, err := repo.CountActiveMembers(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "成员用量统计失败")
	}

	daysLeft := 0
	if row.EndAt != nil {
		if end, parseErr := time.ParseInLocation(dbTimeLayout, *row.EndAt, time.UTC); parseErr == nil {
			daysLeft = int(math.Ceil(end.Sub(now).Hours() / 24))
			if daysLeft < 0 {
				daysLeft = 0
			}
		}
	}

	return &apio.Subscription{
		ID:          row.ID,
		PackageID:   row.PackageID,
		PackageName: pkg.Name,
		Status:      row.Status,
		StartAt:     formatOut(deref(row.StartAt)),
		EndAt:       formatOut(deref(row.EndAt)),
		AutoRenew:   false,
		DaysLeft:    daysLeft,
		Quota: apio.SubscriptionQuota{
			JobPost:    quotaUsage(row.JobPostLimit, row.JobPostUsed),
			ResumeView: quotaUsage(row.ResumeViewLimit, row.ResumeViewUsed),
			Boost:      quotaUsage(row.BoostLimit, row.BoostUsed),
			Member:     quotaUsage(pkg.MemberLimit, memberUsed),
		},
	}, nil
}

func quotaUsage(limit, used int) apio.QuotaUsage {
	item := apio.QuotaUsage{Used: used}
	if limit > 0 {
		item.Limit = intPtrOrNil(limit)
		remaining := limit - used
		if remaining < 0 {
			remaining = 0
		}
		item.Remaining = &remaining
	}
	return item
}

func decodeFeatures(raw *string) []string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(*raw), &items); err != nil {
		return []string{}
	}
	if items == nil {
		return []string{}
	}
	return items
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ListCompanyOrders 返回本企业订单分页。
func (s *Service) ListCompanyOrders(ctx context.Context, filter repo.OrderFilter) (apio.OrderPage, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.OrderPage{}, err
	}
	filter.CompanyID = companyID
	filter.Page, filter.PageSize = pageOf(filter.Page, filter.PageSize)
	if err = s.expireCompanyOrders(ctx); err != nil {
		return apio.OrderPage{}, err
	}
	rows, total, err := repo.ListOrders(ctx, filter)
	if err != nil {
		return apio.OrderPage{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	list, err := s.mapOrders(ctx, rows)
	if err != nil {
		return apio.OrderPage{}, err
	}
	return apio.OrderPage{List: list, Total: total, Page: filter.Page, PageSize: filter.PageSize}, nil
}

func (s *Service) expireCompanyOrders(ctx context.Context) error {
	_, err := repo.ExpireDue(ctx, nowDB())
	if err != nil {
		return resp.NewError(consts.CodeInternal, "订单状态刷新失败")
	}
	return nil
}

// CreateOrder 创建订单；同一幂等键重复提交返回首次订单。
func (s *Service) CreateOrder(ctx context.Context, req apio.OrderCreateRequest, idempotencyKey string) (apio.Order, bool, error) {
	companyID, companyUserID, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.Order{}, false, err
	}
	fields := make([]apio.FieldError, 0, 4)
	key := normalizeIdempotencyKey(idempotencyKey)
	if key == "" {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "required", Message: "缺少幂等键"})
	}
	if utf8.RuneCountInString(key) > 64 {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度不能超过 64 个字符"})
	}
	if len(fields) > 0 {
		return apio.Order{}, false, errValidation(fields)
	}
	if existing, lookupErr := repo.GetOrderByKey(ctx, key); lookupErr != nil {
		return apio.Order{}, false, resp.NewError(consts.CodeInternal, "订单查询失败")
	} else if existing != nil {
		order, mapErr := s.mapOrder(ctx, *existing)
		return order, false, mapErr
	}

	req.Type = strings.TrimSpace(req.Type)
	var (
		title        string
		amountCent   int64
		discountCent int64
		bizID        int64
		topDays      int
	)
	switch req.Type {
	case "package":
		if req.PackageID == nil || *req.PackageID <= 0 {
			fields = append(fields, apio.FieldError{Field: "package_id", Code: "required", Message: "购买套餐时必填"})
			break
		}
		pkg, lookupErr := repo.GetPackage(ctx, *req.PackageID)
		if lookupErr != nil {
			return apio.Order{}, false, resp.NewError(consts.CodeInternal, "套餐查询失败")
		}
		if pkg == nil || pkg.Status != "enabled" {
			fields = append(fields, apio.FieldError{Field: "package_id", Code: "invalid", Message: "套餐不存在或已下架"})
			break
		}
		bizID = pkg.ID
		title = pkg.Name
		amountCent = pkg.PriceCent
		if pkg.OriginalPriceCent > pkg.PriceCent {
			amountCent = pkg.OriginalPriceCent
			discountCent = pkg.OriginalPriceCent - pkg.PriceCent
		}
	case "boost":
		if req.JobPostID == nil || *req.JobPostID <= 0 {
			fields = append(fields, apio.FieldError{Field: "job_post_id", Code: "required", Message: "置顶职位时必填"})
			break
		}
		if req.BoostDays == nil || boostPrices[*req.BoostDays] == 0 {
			fields = append(fields, apio.FieldError{Field: "boost_days", Code: "invalid", Message: "置顶天数只支持 7/15/30"})
			break
		}
		job, lookupErr := repo.GetJob(ctx, *req.JobPostID)
		if lookupErr != nil {
			return apio.Order{}, false, resp.NewError(consts.CodeInternal, "职位查询失败")
		}
		if job == nil || job.CompanyID != companyID {
			fields = append(fields, apio.FieldError{Field: "job_post_id", Code: "not_found", Message: "职位不存在"})
			break
		}
		if job.Status != model.JobStatusPublished {
			fields = append(fields, apio.FieldError{Field: "job_post_id", Code: "invalid", Message: "只有已发布职位可以置顶"})
			break
		}
		bizID = job.ID
		title = job.Title + " 职位置顶"
		amountCent = boostPrices[*req.BoostDays]
		topDays = *req.BoostDays
	default:
		fields = append(fields, apio.FieldError{Field: "type", Code: "invalid", Message: "type 只支持 package/boost"})
	}
	if len(fields) > 0 {
		return apio.Order{}, false, errValidation(fields)
	}

	now := time.Now().UTC()
	if req.Type == "boost" {
		credit, checkErr := quotarepo.Check(ctx, companyID, quotarepo.Boost)
		if checkErr != nil {
			return apio.Order{}, false, resp.NewError(consts.CodeInternal, "套餐额度查询失败")
		}
		if credit.Managed && credit.Allowed {
			nowText := now.Format(dbTimeLayout)
			orderID, used, redeemErr := repo.RedeemBoostCredit(ctx, map[string]any{
				"order_no":        newOrderNo(),
				"buyer_type":      "company",
				"buyer_id":        companyID,
				"biz_type":        "boost",
				"biz_id":          bizID,
				"amount_cent":     amountCent,
				"discount_cent":   amountCent,
				"payable_cent":    0,
				"paid_cent":       0,
				"status":          "paid",
				"paid_at":         nowText,
				"biz_synced_at":   nowText,
				"title":           title + "（套餐赠送）",
				"company_user_id": companyUserID,
				"notify_status":   20,
				"idempotency_key": key,
			}, companyID, bizID, topDays, amountCent, nowText)
			if redeemErr != nil {
				if isDuplicate(redeemErr) {
					if existing, lookupErr := repo.GetOrderByKey(ctx, key); lookupErr == nil && existing != nil {
						order, mapErr := s.mapOrder(ctx, *existing)
						return order, false, mapErr
					}
				}
				return apio.Order{}, false, resp.NewError(consts.CodeInternal, "订单创建失败")
			}
			if used {
				order, getErr := repo.GetOrder(ctx, orderID)
				if getErr != nil || order == nil {
					return apio.Order{}, false, resp.NewError(consts.CodeInternal, "订单读取失败")
				}
				mapped, mapErr := s.mapOrder(ctx, *order)
				return mapped, true, mapErr
			}
		}
	}
	expires := now.Add(orderTTL)
	orderNo := newOrderNo()
	orderID, err := repo.CreateOrder(ctx, map[string]any{
		"order_no":        orderNo,
		"buyer_type":      "company",
		"buyer_id":        companyID,
		"biz_type":        req.Type,
		"biz_id":          bizID,
		"amount_cent":     amountCent,
		"status":          "pending_payment",
		"payable_cent":    amountCent - discountCent,
		"discount_cent":   discountCent,
		"title":           title,
		"company_user_id": companyUserID,
		"expires_at":      expires.Format(dbTimeLayout),
		"idempotency_key": key,
		"notify_status":   10,
		"biz_synced_at":   nil,
	})
	if err != nil {
		if isDuplicate(err) {
			if existing, lookupErr := repo.GetOrderByKey(ctx, key); lookupErr == nil && existing != nil {
				order, mapErr := s.mapOrder(ctx, *existing)
				return order, false, mapErr
			}
		}
		return apio.Order{}, false, resp.NewError(consts.CodeInternal, "订单创建失败")
	}

	if req.Type == "boost" {
		if _, err = repo.CreateTopOrder(ctx, map[string]any{
			"company_id":       companyID,
			"company_user_id":  companyUserID,
			"job_id":           bizID,
			"payment_order_id": orderID,
			"top_days":         topDays,
			"unit_price_cent":  amountCent / int64(topDays),
			"amount_cent":      amountCent,
			"status":           "pending_payment",
		}); err != nil {
			_ = repo.UpdateOrder(ctx, orderID, map[string]any{"status": "cancelled"})
			return apio.Order{}, false, resp.NewError(consts.CodeInternal, "置顶单创建失败")
		}
	}

	order, err := repo.GetOrder(ctx, orderID)
	if err != nil || order == nil {
		return apio.Order{}, false, resp.NewError(consts.CodeInternal, "订单读取失败")
	}
	mapped, err := s.mapOrder(ctx, *order)
	return mapped, true, err
}

// GetOrder 返回企业自己的订单详情。
func (s *Service) GetOrder(ctx context.Context, id int64) (apio.Order, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.Order{}, err
	}
	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil || order.BuyerType != "company" || order.BuyerID != companyID {
		return apio.Order{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	s.refreshExpired(ctx, order)
	return s.mapOrder(ctx, *order)
}

func (s *Service) refreshExpired(ctx context.Context, order *model.PaymentOrder) {
	if order == nil || order.Status != "pending_payment" || !isPast(order.ExpiresAt, time.Now().UTC()) {
		return
	}
	_ = repo.UpdateOrder(ctx, order.ID, map[string]any{"status": "expired"})
	order.Status = "expired"
}

// PayOrder 生成或复用渠道预支付参数。
func (s *Service) PayOrder(ctx context.Context, id int64, req apio.PayRequest, idempotencyKey string) (apio.PayParams, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.PayParams{}, err
	}
	fields := make([]apio.FieldError, 0, 2)
	key := normalizeIdempotencyKey(idempotencyKey)
	if key == "" {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "required", Message: "缺少幂等键"})
	}
	if utf8.RuneCountInString(key) > 64 {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度不能超过 64 个字符"})
	}
	channel := strings.TrimSpace(req.Channel)
	if !payChannels[channel] {
		fields = append(fields, apio.FieldError{Field: "channel", Code: "invalid", Message: "不支持的支付渠道"})
	}
	if len(fields) > 0 {
		return apio.PayParams{}, errValidation(fields)
	}
	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.PayParams{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil || order.BuyerType != "company" || order.BuyerID != companyID {
		return apio.PayParams{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	s.refreshExpired(ctx, order)
	if order.Status != "pending_payment" {
		return apio.PayParams{}, resp.NewError(consts.CodeConflict, "订单当前状态不可支付")
	}

	now := time.Now().UTC()
	if order.PayPayload != nil && order.PayPayloadExpiresAt != nil && order.PayChannel == channel && !isPast(order.PayPayloadExpiresAt, now) {
		payload := map[string]string{}
		if json.Unmarshal([]byte(*order.PayPayload), &payload) == nil {
			return apio.PayParams{Channel: channel, Payload: payload, ExpiresAt: formatOut(*order.PayPayloadExpiresAt)}, nil
		}
	}

	provider, err := s.pay.ForChannel(channel)
	if err != nil {
		return apio.PayParams{}, resp.NewError(consts.CodeBadRequest, "支付渠道暂不可用")
	}
	prepared, err := provider.Prepare(ctx, payment.PrepareRequest{
		OrderNo:    order.OrderNo,
		Title:      order.Title,
		AmountCent: order.PayableCent,
		Channel:    channel,
		ReturnURL:  deref(req.ReturnURL),
	})
	if err != nil {
		return apio.PayParams{}, resp.NewError(consts.CodeBadRequest, "支付渠道暂不可用")
	}
	payload, expires := prepared.Payload, prepared.ExpiresAt
	raw, _ := json.Marshal(payload)
	method := "native"
	if idx := strings.Index(channel, "_"); idx >= 0 {
		method = channel[idx+1:]
	}
	if err = repo.UpdateOrder(ctx, order.ID, map[string]any{
		"pay_channel":            channel,
		"pay_method":             method,
		"pay_payload":            string(raw),
		"pay_payload_expires_at": expires.UTC().Format(dbTimeLayout),
	}); err != nil {
		return apio.PayParams{}, resp.NewError(consts.CodeInternal, "支付参数保存失败")
	}
	return apio.PayParams{Channel: channel, Payload: payload, ExpiresAt: expires.In(cst).Format(time.RFC3339)}, nil
}

// CancelOrder 取消待支付订单。
func (s *Service) CancelOrder(ctx context.Context, id int64) (apio.OrderAction, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.OrderAction{}, err
	}
	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil || order.BuyerType != "company" || order.BuyerID != companyID {
		return apio.OrderAction{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	s.refreshExpired(ctx, order)
	if order.Status != "pending_payment" {
		return apio.OrderAction{}, resp.NewError(consts.CodeConflict, "只有待支付订单可以取消")
	}
	if err = repo.UpdateOrder(ctx, order.ID, map[string]any{"status": "cancelled"}); err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单取消失败")
	}
	result := apio.OrderAction{ID: order.ID, Status: "cancelled"}
	if order.BizType == "boost" {
		_ = repo.ClosePendingTopOrder(ctx, order.ID)
	}
	return result, nil
}

// SyncPayment 主动查单，同一订单 5 秒内只允许一次。
func (s *Service) SyncPayment(ctx context.Context, id int64) (apio.Order, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.Order{}, err
	}
	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil || order.BuyerType != "company" || order.BuyerID != companyID {
		return apio.Order{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	syncMu.Lock()
	if last, ok := lastSync[order.ID]; ok && time.Since(last) < 5*time.Second {
		syncMu.Unlock()
		return apio.Order{}, resp.NewError(consts.CodeTooMany, "查单过于频繁，请 5 秒后重试")
	}
	lastSync[order.ID] = time.Now()
	syncMu.Unlock()

	queryChannel := order.PayChannel
	if strings.TrimSpace(queryChannel) == "" {
		queryChannel = "wechat_native"
	}
	provider, err := s.pay.ForChannel(queryChannel)
	if err != nil {
		return apio.Order{}, resp.NewError(consts.CodeBadRequest, "支付渠道暂不可用")
	}
	result, err := provider.Query(ctx, payment.QueryRequest{
		OrderNo:       order.OrderNo,
		TransactionNo: order.TransactionNo,
		Channel:       queryChannel,
		AmountCent:    order.PayableCent,
		LocalStatus:   order.Status,
	})
	if err != nil {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "渠道查单失败")
	}
	if result.Paid {
		if err = s.settle(ctx, order, result.TransactionNo, ""); err != nil {
			return apio.Order{}, resp.NewError(consts.CodeInternal, "支付结果同步失败")
		}
	}
	latest, err := repo.GetOrder(ctx, order.ID)
	if err != nil || latest == nil {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "订单读取失败")
	}
	return s.mapOrder(ctx, *latest)
}

func (s *Service) settle(ctx context.Context, order *model.PaymentOrder, transactionNo, pathChannel string) error {
	now := nowDB()
	channel := order.PayChannel
	if strings.TrimSpace(channel) == "" {
		channel = pathChannel
		switch channel {
		case "wechat":
			channel = "wechat_native"
		case "alipay":
			channel = "alipay_page"
		}
	}
	method := ""
	if idx := strings.Index(channel, "_"); idx >= 0 {
		method = channel[idx+1:]
	}
	paid, err := repo.MarkPaid(ctx, order.ID, transactionNo, channel, method, "", now, order.PayableCent)
	if err != nil {
		return err
	}
	if !paid {
		latest, lookupErr := repo.GetOrder(ctx, order.ID)
		if lookupErr != nil {
			return lookupErr
		}
		if latest == nil || latest.Status == "cancelled" || latest.Status == "expired" {
			return errors.New("order is not payable")
		}
		order = latest
	}
	if order.BizSyncedAt != nil {
		return nil
	}
	switch order.BizType {
	case "package":
		_, err = repo.GrantPackage(ctx, order, now)
	case "boost":
		_, err = repo.GrantBoost(ctx, order, now)
	default:
		err = fmt.Errorf("unknown biz type %q", order.BizType)
	}
	return err
}

// SettleReconciled 供对账任务使用：按订单号幂等补齐结算。
func (s *Service) SettleReconciled(ctx context.Context, orderNo, transactionNo, channel string) error {
	order, err := repo.GetOrderByNo(ctx, orderNo)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}
	if order.Status == "paid" {
		return nil
	}
	if order.Status != "pending_payment" {
		return errors.New("order is not payable")
	}
	return s.settle(ctx, order, transactionNo, channel)
}

// Callback 验签并处理渠道异步回调，返回渠道要求的响应体。
func (s *Service) Callback(ctx context.Context, channel string, header http.Header, body []byte) (int, map[string]any) {
	provider, err := s.pay.ForChannel(channel)
	if err != nil {
		recordPaymentNotify(ctx, channel, "invalid")
		return 500, map[string]any{"code": "FAIL", "message": "unsupported channel"}
	}
	if err = provider.VerifyNotify(channel, header, body); err != nil {
		recordPaymentNotify(ctx, channel, "invalid")
		return 500, map[string]any{"code": "FAIL", "message": err.Error()}
	}
	payload, err := provider.ParseNotify(channel, body)
	if err != nil {
		recordPaymentNotify(ctx, channel, "invalid")
		return 500, map[string]any{"code": "FAIL", "message": "invalid payload"}
	}
	return s.handleCallback(ctx, channel, payload, body)
}

// recordPaymentNotify 记录支付回调结果；channel 归并为 wechat / alipay / unknown，
// 避免把任意路径参数写进指标造成高基数。
func recordPaymentNotify(ctx context.Context, channel, result string) {
	info, _ := tenantctx.From(ctx)
	metrics.IncPaymentNotify(info.Code, paymentMetricChannel(channel), result)
}

func paymentMetricChannel(channel string) string {
	switch {
	case strings.HasPrefix(channel, "wechat"):
		return "wechat"
	case strings.HasPrefix(channel, "alipay"):
		return "alipay"
	default:
		return "unknown"
	}
}

func (s *Service) handleCallback(ctx context.Context, channel string, payload payment.Notify, body []byte) (int, map[string]any) {
	order, err := repo.GetOrderByNo(ctx, payload.OutTradeNo)
	if err != nil {
		recordPaymentNotify(ctx, channel, "failed")
		return 500, map[string]any{"code": "FAIL", "message": "order lookup failed"}
	}
	if order == nil {
		recordPaymentNotify(ctx, channel, "failed")
		return 500, map[string]any{"code": "FAIL", "message": "order not found"}
	}
	if payload.AmountCent != order.PayableCent {
		_ = repo.RecordNotify(ctx, order.ID, string(body), nowDB(), 30)
		recordPaymentNotify(ctx, channel, "invalid")
		return 500, map[string]any{"code": "FAIL", "message": "amount mismatch"}
	}
	if order.Status == "cancelled" || order.Status == "expired" {
		_ = repo.RecordNotify(ctx, order.ID, string(body), nowDB(), 30)
		recordPaymentNotify(ctx, channel, "ignored")
		return 200, map[string]any{"code": "SUCCESS", "message": "成功"}
	}
	if err = s.settle(ctx, order, payload.TransactionID, channel); err != nil {
		recordPaymentNotify(ctx, channel, "failed")
		return 500, map[string]any{"code": "FAIL", "message": "settle failed"}
	}
	recordPaymentNotify(ctx, channel, "success")
	return 200, map[string]any{"code": "SUCCESS", "message": "成功"}
}

// AdminListOrders 返回租户内全量订单。
func (s *Service) AdminListOrders(ctx context.Context, filter repo.OrderFilter) (apio.OrderPage, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.OrderPage{}, err
	}
	filter.Page, filter.PageSize = pageOf(filter.Page, filter.PageSize)
	if _, err := repo.ExpireDue(ctx, nowDB()); err != nil {
		return apio.OrderPage{}, resp.NewError(consts.CodeInternal, "订单状态刷新失败")
	}
	rows, total, err := repo.ListOrders(ctx, filter)
	if err != nil {
		return apio.OrderPage{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	list, err := s.mapOrders(ctx, rows)
	if err != nil {
		return apio.OrderPage{}, err
	}
	return apio.OrderPage{List: list, Total: total, Page: filter.Page, PageSize: filter.PageSize}, nil
}

// AdminGetOrder 返回任意租户内订单详情。
func (s *Service) AdminGetOrder(ctx context.Context, id int64) (apio.Order, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.Order{}, err
	}
	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil {
		return apio.Order{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	s.refreshExpired(ctx, order)
	return s.mapOrder(ctx, *order)
}

// AdminRefund 发起退款；同一幂等键返回首次结果。
func (s *Service) AdminRefund(ctx context.Context, id int64, req apio.RefundRequest, idempotencyKey string) (apio.OrderAction, error) {
	adminID, err := requireAdminActor(ctx)
	if err != nil {
		return apio.OrderAction{}, err
	}
	fields := make([]apio.FieldError, 0, 4)
	key := normalizeIdempotencyKey(idempotencyKey)
	if key == "" {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "required", Message: "缺少幂等键"})
	}
	if utf8.RuneCountInString(key) > 64 {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度不能超过 64 个字符"})
	}
	if req.AmountCent <= 0 {
		fields = append(fields, apio.FieldError{Field: "amount_cent", Code: "min", Message: "退款金额必须大于 0"})
	}
	reason := strings.TrimSpace(req.Reason)
	if len([]rune(reason)) < 2 {
		fields = append(fields, apio.FieldError{Field: "reason", Code: "length", Message: "退款原因至少 2 个字"})
	}
	if len(fields) > 0 {
		return apio.OrderAction{}, errValidation(fields)
	}

	if existing, lookupErr := repo.GetRefundByKey(ctx, key); lookupErr != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "退款单查询失败")
	} else if existing != nil {
		order, getErr := repo.GetOrder(ctx, existing.PaymentOrderID)
		if getErr != nil || order == nil {
			return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单读取失败")
		}
		return apio.OrderAction{ID: order.ID, Status: order.Status, RefundAmountCent: int64PtrOrNil(order.RefundAmountCent)}, nil
	}

	order, err := repo.GetOrder(ctx, id)
	if err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if order == nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeNotFound, "订单不存在")
	}
	if order.Status != "paid" {
		return apio.OrderAction{}, resp.NewError(consts.CodeConflict, "只有已支付订单可以退款")
	}
	remaining := order.PaidCent - order.RefundAmountCent
	if req.AmountCent > remaining {
		return apio.OrderAction{}, resp.NewError(consts.CodeUnprocessable, "退款金额超过可退余额")
	}

	refundNo := newRefundNo()
	refundID, err := repo.CreateRefund(ctx, map[string]any{
		"refund_no":         refundNo,
		"payment_order_id":  order.ID,
		"amount_cent":       req.AmountCent,
		"reason":            reason,
		"status":            "pending",
		"operator_admin_id": adminID,
		"idempotency_key":   key,
	})
	if err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "退款单创建失败")
	}
	if err = repo.UpdateOrder(ctx, order.ID, map[string]any{
		"status":             "refunding",
		"refund_amount_cent": order.RefundAmountCent + req.AmountCent,
	}); err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单状态更新失败")
	}

	provider, err := s.pay.ForChannel(order.PayChannel)
	if err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeBadRequest, "支付渠道暂不可用")
	}
	refundResult, err := provider.Refund(ctx, payment.RefundRequest{
		RefundNo:      refundNo,
		OrderNo:       order.OrderNo,
		TransactionNo: order.TransactionNo,
		Channel:       order.PayChannel,
		AmountCent:    req.AmountCent,
		Reason:        req.Reason,
	})
	channelRefundNo, succeeded := refundResult.ChannelRefundNo, refundResult.Succeeded
	if err != nil {
		_ = repo.UpdateRefund(ctx, refundID, map[string]any{"status": "failed"})
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "渠道退款失败")
	}
	if !succeeded {
		return apio.OrderAction{ID: order.ID, Status: "refunding", RefundAmountCent: int64PtrOrNil(order.RefundAmountCent + req.AmountCent)}, nil
	}
	now := nowDB()
	_ = repo.UpdateRefund(ctx, refundID, map[string]any{
		"status":            "succeeded",
		"channel_refund_no": channelRefundNo,
		"refunded_at":       now,
	})
	if err = repo.UpdateOrder(ctx, order.ID, map[string]any{
		"status":      "refunded",
		"refunded_at": now,
	}); err != nil {
		return apio.OrderAction{}, resp.NewError(consts.CodeInternal, "订单状态更新失败")
	}
	return apio.OrderAction{ID: order.ID, Status: "refunded", RefundAmountCent: int64PtrOrNil(order.RefundAmountCent + req.AmountCent)}, nil
}

// ListCompanyInvoices 返回本企业发票申请。
func (s *Service) ListCompanyInvoices(ctx context.Context, status string, page, pageSize int) (apio.InvoicePage, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.InvoicePage{}, err
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListInvoices(ctx, repo.InvoiceFilter{CompanyID: companyID, Status: status, Page: page, PageSize: pageSize})
	if err != nil {
		return apio.InvoicePage{}, resp.NewError(consts.CodeInternal, "发票查询失败")
	}
	list, err := s.mapInvoices(ctx, rows)
	if err != nil {
		return apio.InvoicePage{}, err
	}
	return apio.InvoicePage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// CreateCompanyInvoice 申请开票，可合并最多 20 笔已支付订单。
func (s *Service) CreateCompanyInvoice(ctx context.Context, req apio.InvoiceCreateRequest, idempotencyKey string) (apio.Invoice, bool, error) {
	companyID, companyUserID, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.Invoice{}, false, err
	}
	fields := make([]apio.FieldError, 0, 6)
	key := normalizeIdempotencyKey(idempotencyKey)
	if key == "" {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "required", Message: "缺少幂等键"})
	}
	if utf8.RuneCountInString(key) > 64 {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度不能超过 64 个字符"})
	}
	ids := uniqueIDs(req.OrderIDs)
	if len(ids) == 0 || len(ids) > 20 {
		fields = append(fields, apio.FieldError{Field: "order_ids", Code: "size", Message: "订单数量需在 1~20 之间"})
	}
	req.Type = strings.TrimSpace(req.Type)
	if req.Type != "personal" && req.Type != "company" {
		fields = append(fields, apio.FieldError{Field: "type", Code: "invalid", Message: "type 只支持 personal/company"})
	}
	title := strings.TrimSpace(req.Title)
	if len([]rune(title)) < 2 {
		fields = append(fields, apio.FieldError{Field: "title", Code: "length", Message: "发票抬头至少 2 个字"})
	}
	taxNo := strings.TrimSpace(deref(req.TaxNo))
	if req.Type == "company" && taxNo == "" {
		fields = append(fields, apio.FieldError{Field: "tax_no", Code: "required", Message: "企业抬头必须填写税号"})
	}
	email := strings.TrimSpace(req.Email)
	if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		fields = append(fields, apio.FieldError{Field: "email", Code: "format", Message: "邮箱格式不正确"})
	}
	if len(fields) > 0 {
		return apio.Invoice{}, false, errValidation(fields)
	}

	if existing, lookupErr := repo.GetInvoiceByKey(ctx, key); lookupErr != nil {
		return apio.Invoice{}, false, resp.NewError(consts.CodeInternal, "发票查询失败")
	} else if existing != nil {
		invoice, mapErr := s.mapInvoice(ctx, *existing)
		return invoice, false, mapErr
	}

	orders, err := repo.OrdersByIDs(ctx, ids, companyID)
	if err != nil {
		return apio.Invoice{}, false, resp.NewError(consts.CodeInternal, "订单查询失败")
	}
	if len(orders) != len(ids) {
		return apio.Invoice{}, false, resp.NewError(consts.CodeUnprocessable, "存在不属于本企业的订单")
	}
	invoiced, err := repo.InvoicedOrderIDs(ctx, ids)
	if err != nil {
		return apio.Invoice{}, false, resp.NewError(consts.CodeInternal, "开票状态查询失败")
	}
	if len(invoiced) > 0 {
		return apio.Invoice{}, false, resp.NewError(consts.CodeConflict, "订单已申请过发票")
	}

	var amountCent int64
	lines := make([]map[string]any, 0, len(orders))
	for _, item := range orders {
		if item.Status != "paid" {
			return apio.Invoice{}, false, resp.NewError(consts.CodeConflict, "只有已支付订单可以开票")
		}
		lineAmount := item.PaidCent
		if lineAmount <= 0 {
			lineAmount = item.PayableCent
		}
		if lineAmount <= 0 {
			return apio.Invoice{}, false, resp.NewError(consts.CodeConflict, "赠送订单无需开票")
		}
		amountCent += lineAmount
		lines = append(lines, map[string]any{
			"payment_order_id": item.ID,
			"order_no":         item.OrderNo,
			"amount_cent":      lineAmount,
		})
	}

	invoiceID, err := repo.CreateInvoice(ctx, map[string]any{
		"company_id":       companyID,
		"company_user_id":  companyUserID,
		"payment_order_id": 0,
		"order_no":         "",
		"biz_type":         "",
		"amount_cent":      amountCent,
		"type":             req.Type,
		"title":            title,
		"tax_no":           taxNo,
		"email":            email,
		"status":           "pending",
		"remark":           strings.TrimSpace(deref(req.Remark)),
		"idempotency_key":  key,
	}, lines)
	if err != nil {
		if isDuplicate(err) {
			if existing, lookupErr := repo.GetInvoiceByKey(ctx, key); lookupErr == nil && existing != nil {
				invoice, mapErr := s.mapInvoice(ctx, *existing)
				return invoice, false, mapErr
			}
		}
		return apio.Invoice{}, false, resp.NewError(consts.CodeInternal, "发票申请创建失败")
	}
	row, err := repo.GetInvoice(ctx, invoiceID)
	if err != nil || row == nil {
		return apio.Invoice{}, false, resp.NewError(consts.CodeInternal, "发票读取失败")
	}
	invoice, err := s.mapInvoice(ctx, *row)
	return invoice, true, err
}

// GetCompanyInvoice 返回本企业发票详情。
func (s *Service) GetCompanyInvoice(ctx context.Context, id int64) (apio.Invoice, error) {
	companyID, _, err := requireCompanyActor(ctx)
	if err != nil {
		return apio.Invoice{}, err
	}
	row, err := repo.GetInvoice(ctx, id)
	if err != nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票查询失败")
	}
	if row == nil || row.CompanyID != companyID {
		return apio.Invoice{}, resp.NewError(consts.CodeNotFound, "发票不存在")
	}
	return s.mapInvoice(ctx, *row)
}

// AdminListInvoices 返回租户后台发票列表。
func (s *Service) AdminListInvoices(ctx context.Context, companyID int64, status string, page, pageSize int) (apio.InvoicePage, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.InvoicePage{}, err
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListInvoices(ctx, repo.InvoiceFilter{CompanyID: companyID, Status: status, Page: page, PageSize: pageSize})
	if err != nil {
		return apio.InvoicePage{}, resp.NewError(consts.CodeInternal, "发票查询失败")
	}
	list, err := s.mapInvoices(ctx, rows)
	if err != nil {
		return apio.InvoicePage{}, err
	}
	return apio.InvoicePage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminListPackages 返回平台在售套餐（租户侧只读）。
func (s *Service) AdminListPackages(ctx context.Context, includeQuota bool) (apio.PackageList, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.PackageList{}, err
	}
	rows, err := repo.ListPackages(ctx)
	if err != nil {
		return apio.PackageList{}, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	return mapPackages(rows, includeQuota), nil
}

// AdminListSubscriptions 返回本租户企业的套餐订阅分页。
func (s *Service) AdminListSubscriptions(ctx context.Context, filter repo.SubscriptionFilter) (apio.AdminSubscriptionPage, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.AdminSubscriptionPage{}, err
	}
	filter.Page, filter.PageSize = pageOf(filter.Page, filter.PageSize)
	rows, total, err := repo.ListSubscriptions(ctx, filter)
	if err != nil {
		return apio.AdminSubscriptionPage{}, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	list, err := s.mapAdminSubscriptions(ctx, rows)
	if err != nil {
		return apio.AdminSubscriptionPage{}, err
	}
	return apio.AdminSubscriptionPage{List: list, Total: total, Page: filter.Page, PageSize: filter.PageSize}, nil
}

// AdminCancelSubscription 取消生效中的企业订阅，配额立即停止扣减。
func (s *Service) AdminCancelSubscription(ctx context.Context, id int64) (apio.AdminSubscriptionAction, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.AdminSubscriptionAction{}, err
	}
	row, err := repo.GetSubscription(ctx, id)
	if err != nil {
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	if row == nil {
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeNotFound, "订阅不存在")
	}
	now := time.Now().UTC()
	switch {
	case row.Status == "cancelled":
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeConflict, "订阅已取消")
	case row.Status != "active":
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeConflict, "当前订阅不可取消")
	case isPast(row.EndAt, now):
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeConflict, "订阅已到期，无需取消")
	}
	affected, err := repo.CancelSubscription(ctx, id, now.Format(dbTimeLayout))
	if err != nil {
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeInternal, "订阅取消失败")
	}
	if affected == 0 {
		return apio.AdminSubscriptionAction{}, resp.NewError(consts.CodeConflict, "订阅状态已变更，请刷新后重试")
	}
	if info, ok := tenantctx.From(ctx); ok {
		for _, kind := range []string{"job_post", "job_refresh", "resume_view", "boost", "member"} {
			metrics.DeletePackageQuotaUsage(info.Code, kind)
		}
	}
	return apio.AdminSubscriptionAction{ID: id, Status: "cancelled"}, nil
}

// AdminCreatePackageOrder 由租户后台代企业购买套餐：记一笔线下已支付订单并立即开通订阅。
// 同一幂等键重复提交返回首次结果，不会重复收款或重复顺延。
func (s *Service) AdminCreatePackageOrder(ctx context.Context, companyID int64, req apio.AdminPackageOrderRequest, idempotencyKey string) (apio.AdminPackageOrderResult, bool, error) {
	if _, err := requireAdminActor(ctx); err != nil {
		return apio.AdminPackageOrderResult{}, false, err
	}
	fields := make([]apio.FieldError, 0, 3)
	key := normalizeIdempotencyKey(idempotencyKey)
	if key == "" {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "required", Message: "缺少幂等键"})
	}
	if utf8.RuneCountInString(key) > 64 {
		fields = append(fields, apio.FieldError{Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度不能超过 64 个字符"})
	}
	if companyID <= 0 {
		fields = append(fields, apio.FieldError{Field: "company_id", Code: "invalid", Message: "企业 ID 非法"})
	}
	if req.PackageID <= 0 {
		fields = append(fields, apio.FieldError{Field: "package_id", Code: "required", Message: "套餐 ID 必填"})
	}
	if len(fields) > 0 {
		return apio.AdminPackageOrderResult{}, false, errValidation(fields)
	}

	names, err := repo.CompanyNames(ctx, []int64{companyID})
	if err != nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "企业查询失败")
	}
	if names[companyID] == "" {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeNotFound, "企业不存在")
	}

	if existing, lookupErr := repo.GetOrderByKey(ctx, key); lookupErr != nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "订单查询失败")
	} else if existing != nil {
		result, err := s.adminPackageOrderResult(ctx, existing)
		return result, false, err
	}

	pkg, err := repo.GetPackage(ctx, req.PackageID)
	if err != nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	if pkg == nil || pkg.Status != "enabled" {
		return apio.AdminPackageOrderResult{}, false, errValidation([]apio.FieldError{{Field: "package_id", Code: "invalid", Message: "套餐不存在或已下架"}})
	}

	ownerID, err := repo.GetCompanyOwnerUserID(ctx, companyID)
	if err != nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "企业账号查询失败")
	}

	now := time.Now().UTC()
	amountCent := pkg.PriceCent
	discountCent := int64(0)
	if pkg.OriginalPriceCent > pkg.PriceCent {
		amountCent = pkg.OriginalPriceCent
		discountCent = pkg.OriginalPriceCent - pkg.PriceCent
	}
	orderID, err := repo.CreateOrder(ctx, map[string]any{
		"order_no":        newOrderNo(),
		"buyer_type":      "company",
		"buyer_id":        companyID,
		"biz_type":        "package",
		"biz_id":          pkg.ID,
		"amount_cent":     amountCent,
		"status":          "pending_payment",
		"payable_cent":    amountCent - discountCent,
		"discount_cent":   discountCent,
		"title":           pkg.Name,
		"company_user_id": ownerID,
		"expires_at":      now.Add(orderTTL).Format(dbTimeLayout),
		"idempotency_key": key,
		"notify_status":   10,
		"biz_synced_at":   nil,
	})
	if err != nil {
		if isDuplicate(err) {
			if existing, lookupErr := repo.GetOrderByKey(ctx, key); lookupErr == nil && existing != nil {
				result, mapErr := s.adminPackageOrderResult(ctx, existing)
				return result, false, mapErr
			}
		}
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "订单创建失败")
	}

	order, err := repo.GetOrder(ctx, orderID)
	if err != nil || order == nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "订单读取失败")
	}
	transactionNo := "OFFLINE-" + order.OrderNo
	if err = s.settle(ctx, order, transactionNo, "offline"); err != nil {
		_ = repo.UpdateOrder(ctx, orderID, map[string]any{"status": "cancelled"})
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "订阅开通失败")
	}
	latest, err := repo.GetOrder(ctx, orderID)
	if err != nil || latest == nil {
		return apio.AdminPackageOrderResult{}, false, resp.NewError(consts.CodeInternal, "订单读取失败")
	}
	result, err := s.adminPackageOrderResult(ctx, latest)
	return result, true, err
}

func (s *Service) adminPackageOrderResult(ctx context.Context, order *model.PaymentOrder) (apio.AdminPackageOrderResult, error) {
	mapped, err := s.mapOrder(ctx, *order)
	if err != nil {
		return apio.AdminPackageOrderResult{}, err
	}
	sub, err := repo.GetSubscriptionByPaymentOrder(ctx, order.ID)
	if err != nil {
		return apio.AdminPackageOrderResult{}, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	if sub == nil {
		return apio.AdminPackageOrderResult{}, resp.NewError(consts.CodeInternal, "订阅不存在")
	}
	list, err := s.mapAdminSubscriptions(ctx, []model.CompanyPackageOrder{*sub})
	if err != nil || len(list) == 0 {
		return apio.AdminPackageOrderResult{}, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	return apio.AdminPackageOrderResult{Order: mapped, Subscription: list[0]}, nil
}

func mapPackages(rows []model.Package, includeQuota bool) apio.PackageList {
	list := make([]apio.Package, 0, len(rows))
	for _, row := range rows {
		item := apio.Package{
			ID:                row.ID,
			Code:              row.Code,
			Name:              row.Name,
			Description:       row.Description,
			DurationDays:      row.DurationDays,
			PriceCent:         row.PriceCent,
			OriginalPriceCent: int64PtrOrNil(row.OriginalPriceCent),
			Features:          decodeFeatures(row.Features),
			Recommended:       row.IsRecommended == 1,
		}
		if includeQuota {
			item.Quota = apio.PackageQuota{
				JobPostLimit:    intPtrOrNil(row.JobPostLimit),
				ResumeViewLimit: intPtrOrNil(row.ResumeViewLimit),
				BoostCount:      intPtrOrNil(row.BoostCount),
				MemberLimit:     intPtrOrNil(row.MemberLimit),
			}
		}
		list = append(list, item)
	}
	return apio.PackageList{List: list}
}

func (s *Service) mapAdminSubscriptions(ctx context.Context, rows []model.CompanyPackageOrder) ([]apio.AdminSubscription, error) {
	if len(rows) == 0 {
		return []apio.AdminSubscription{}, nil
	}
	packageIDs := make([]int64, 0, len(rows))
	companyIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		packageIDs = append(packageIDs, row.PackageID)
		companyIDs = append(companyIDs, row.CompanyID)
	}
	packages, err := repo.PackagesByIDs(ctx, packageIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	companyNames, err := repo.CompanyNames(ctx, companyIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业名称查询失败")
	}
	memberCounts, err := repo.CountActiveMembersByCompanies(ctx, companyIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "成员用量统计失败")
	}
	now := time.Now().UTC()
	list := make([]apio.AdminSubscription, 0, len(rows))
	for _, row := range rows {
		pkg := packages[row.PackageID]
		daysLeft := 0
		if row.EndAt != nil {
			if end, parseErr := time.ParseInLocation(dbTimeLayout, *row.EndAt, time.UTC); parseErr == nil {
				daysLeft = int(math.Ceil(end.Sub(now).Hours() / 24))
				if daysLeft < 0 {
					daysLeft = 0
				}
			}
		}
		memberUsed := memberCounts[row.CompanyID]
		status := row.Status
		if status == "active" && isPast(row.EndAt, now) {
			status = "expired"
		}
		list = append(list, apio.AdminSubscription{
			ID:          row.ID,
			CompanyID:   row.CompanyID,
			CompanyName: companyNames[row.CompanyID],
			PackageID:   row.PackageID,
			PackageName: pkg.Name,
			Status:      status,
			StartAt:     formatOut(deref(row.StartAt)),
			EndAt:       formatOut(deref(row.EndAt)),
			DaysLeft:    daysLeft,
			Quota: apio.SubscriptionQuota{
				JobPost:    quotaUsage(row.JobPostLimit, row.JobPostUsed),
				ResumeView: quotaUsage(row.ResumeViewLimit, row.ResumeViewUsed),
				Boost:      quotaUsage(row.BoostLimit, row.BoostUsed),
				Member:     quotaUsage(pkg.MemberLimit, memberUsed),
			},
		})
	}
	return list, nil
}

// AdminIssueInvoice 开具发票。
func (s *Service) AdminIssueInvoice(ctx context.Context, id int64, req apio.InvoiceIssueRequest) (apio.Invoice, error) {
	adminID, err := requireAdminActor(ctx)
	if err != nil {
		return apio.Invoice{}, err
	}
	fields := make([]apio.FieldError, 0, 2)
	if len(strings.TrimSpace(req.InvoiceNo)) < 4 {
		fields = append(fields, apio.FieldError{Field: "invoice_no", Code: "length", Message: "发票号至少 4 位"})
	}
	if len(fields) > 0 {
		return apio.Invoice{}, errValidation(fields)
	}
	row, err := repo.GetInvoice(ctx, id)
	if err != nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票查询失败")
	}
	if row == nil {
		return apio.Invoice{}, resp.NewError(consts.CodeNotFound, "发票不存在")
	}
	if row.Status != "pending" && row.Status != "issuing" {
		return apio.Invoice{}, resp.NewError(consts.CodeConflict, "当前状态不可开具")
	}
	now := nowDB()
	issuedAt := now
	if req.IssuedAt != nil && strings.TrimSpace(*req.IssuedAt) != "" {
		parsed, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(*req.IssuedAt))
		if parseErr != nil {
			return apio.Invoice{}, resp.NewError(consts.CodeUnprocessable, "issued_at 格式不正确")
		}
		issuedAt = parsed.UTC().Format(dbTimeLayout)
	}
	invoiceNo := strings.TrimSpace(req.InvoiceNo)
	fileURL := strings.TrimSpace(req.FileURL)
	if fileURL == "" {
		generated, genErr := s.renderInvoiceFile(ctx, *row, invoiceNo, issuedAt)
		if genErr != nil {
			return apio.Invoice{}, genErr
		}
		fileURL = generated
	}
	if err = repo.UpdateInvoice(ctx, row.ID, map[string]any{
		"status":        "issued",
		"invoice_no":    invoiceNo,
		"invoice_url":   fileURL,
		"handled_at":    issuedAt,
		"handled_by":    adminID,
		"email_sent_at": now,
		"reject_reason": "",
	}); err != nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票状态更新失败")
	}
	latest, err := repo.GetInvoice(ctx, row.ID)
	if err != nil || latest == nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票读取失败")
	}
	return s.mapInvoice(ctx, *latest)
}

// renderInvoiceFile 生成系统开票凭证并返回访问地址。
// 未配置外部服务商时由本地渲染器兜底；接入服务商后可只替换这里。
func (s *Service) renderInvoiceFile(ctx context.Context, row model.InvoiceRequest, invoiceNo, issuedAt string) (string, error) {
	if s.docs == nil {
		return "", resp.NewError(consts.CodeInternal, "开票文件存储未初始化")
	}
	orderIDs, err := repo.InvoiceOrderIDsBatch(ctx, []int64{row.ID})
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "开票订单查询失败")
	}
	companyName, err := repo.GetCompanyName(ctx, row.CompanyID)
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "企业查询失败")
	}
	pdf, err := invoice.Render(invoice.Document{
		InvoiceNo:   invoiceNo,
		Title:       row.Title,
		TaxNo:       row.TaxNo,
		Email:       row.Email,
		Type:        row.Type,
		CompanyName: companyName,
		AmountCent:  row.AmountCent,
		OrderIDs:    orderIDs[row.ID],
		IssuedAt:    issuedAt,
		Remark:      row.Remark,
	})
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "开票文件生成失败")
	}
	fileURL, err := s.docs.Save(ctx, row.ID, pdf)
	if err != nil {
		g.Log().Errorf(ctx, "save invoice file %d: %v", row.ID, err)
		return "", resp.NewError(consts.CodeInternal, "开票文件保存失败")
	}
	return fileURL, nil
}

// AdminRejectInvoice 驳回开票申请。
func (s *Service) AdminRejectInvoice(ctx context.Context, id int64, req apio.InvoiceRejectRequest) (apio.Invoice, error) {
	adminID, err := requireAdminActor(ctx)
	if err != nil {
		return apio.Invoice{}, err
	}
	reason := strings.TrimSpace(req.Reason)
	if len([]rune(reason)) < 2 {
		return apio.Invoice{}, errValidation([]apio.FieldError{{Field: "reason", Code: "length", Message: "驳回原因至少 2 个字"}})
	}
	row, err := repo.GetInvoice(ctx, id)
	if err != nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票查询失败")
	}
	if row == nil {
		return apio.Invoice{}, resp.NewError(consts.CodeNotFound, "发票不存在")
	}
	if row.Status != "pending" && row.Status != "issuing" {
		return apio.Invoice{}, resp.NewError(consts.CodeConflict, "当前状态不可驳回")
	}
	now := nowDB()
	if err = repo.UpdateInvoice(ctx, row.ID, map[string]any{
		"status":        "rejected",
		"reject_reason": reason,
		"handled_at":    now,
		"handled_by":    adminID,
	}); err != nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票状态更新失败")
	}
	latest, err := repo.GetInvoice(ctx, row.ID)
	if err != nil || latest == nil {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票读取失败")
	}
	return s.mapInvoice(ctx, *latest)
}

func uniqueIDs(values []int64) []int64 {
	seen := make(map[int64]bool, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value <= 0 || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "duplicate") || strings.Contains(text, "unique constraint") || strings.Contains(text, "1062")
}
func (s *Service) mapOrder(ctx context.Context, row model.PaymentOrder) (apio.Order, error) {
	list, err := s.mapOrders(ctx, []model.PaymentOrder{row})
	if err != nil {
		return apio.Order{}, err
	}
	if len(list) == 0 {
		return apio.Order{}, resp.NewError(consts.CodeInternal, "订单映射失败")
	}
	return list[0], nil
}

func (s *Service) mapOrders(ctx context.Context, rows []model.PaymentOrder) ([]apio.Order, error) {
	pkgIDs := make([]int64, 0, len(rows))
	jobIDs := make([]int64, 0, len(rows))
	companyIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		switch row.BizType {
		case "package":
			pkgIDs = append(pkgIDs, row.BizID)
		case "boost":
			jobIDs = append(jobIDs, row.BizID)
		}
		if row.BuyerID > 0 {
			companyIDs = append(companyIDs, row.BuyerID)
		}
	}
	packages, err := repo.PackagesByIDs(ctx, pkgIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	jobs, err := repo.JobsByIDs(ctx, jobIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	orderIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.BizType == "boost" {
			orderIDs = append(orderIDs, row.ID)
		}
	}
	topDays, err := repo.TopDaysByOrderIDs(ctx, orderIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "置顶单查询失败")
	}
	companies, err := repo.CompanyNames(ctx, companyIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业查询失败")
	}

	list := make([]apio.Order, 0, len(rows))
	for _, row := range rows {
		item := apio.Order{
			ID:               row.ID,
			OrderNo:          row.OrderNo,
			Type:             row.BizType,
			Status:           row.Status,
			Title:            row.Title,
			AmountCent:       row.AmountCent,
			DiscountCent:     row.DiscountCent,
			PayableCent:      row.PayableCent,
			PaidCent:         int64PtrOrNil(row.PaidCent),
			Channel:          optionalString(row.PayChannel),
			CompanyID:        row.BuyerID,
			CompanyName:      optionalString(companies[row.BuyerID]),
			ExpiresAt:        formatOutPtr(row.ExpiresAt),
			PaidAt:           formatOutPtr(row.PaidAt),
			RefundAmountCent: int64PtrOrNil(row.RefundAmountCent),
			RefundedAt:       formatOutPtr(row.RefundedAt),
			CreatedAt:        formatOut(row.CreatedAt),
			UpdatedAt:        formatOut(row.UpdatedAt),
		}
		if row.BizType == "package" {
			if pkg, ok := packages[row.BizID]; ok {
				item.Package = &apio.OrderPackageInfo{PackageID: pkg.ID, Name: pkg.Name, DurationDays: pkg.DurationDays}
			}
		}
		if row.BizType == "boost" {
			if job, ok := jobs[row.BizID]; ok {
				days := topDays[row.ID]
				if days <= 0 {
					days = 1
				}
				item.Boost = &apio.OrderBoostInfo{JobPostID: job.ID, JobTitle: optionalString(job.Title), Days: days}
			}
		}
		list = append(list, item)
	}
	return list, nil
}

func (s *Service) mapInvoice(ctx context.Context, row model.InvoiceRequest) (apio.Invoice, error) {
	list, err := s.mapInvoices(ctx, []model.InvoiceRequest{row})
	if err != nil {
		return apio.Invoice{}, err
	}
	if len(list) == 0 {
		return apio.Invoice{}, resp.NewError(consts.CodeInternal, "发票映射失败")
	}
	return list[0], nil
}

func (s *Service) mapInvoices(ctx context.Context, rows []model.InvoiceRequest) ([]apio.Invoice, error) {
	invoiceIDs := make([]int64, 0, len(rows))
	companyIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		invoiceIDs = append(invoiceIDs, row.ID)
		if row.CompanyID > 0 {
			companyIDs = append(companyIDs, row.CompanyID)
		}
	}
	orderIDs, err := repo.InvoiceOrderIDsBatch(ctx, invoiceIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "开票订单查询失败")
	}
	companies, err := repo.CompanyNames(ctx, companyIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业查询失败")
	}
	list := make([]apio.Invoice, 0, len(rows))
	for _, row := range rows {
		ids := orderIDs[row.ID]
		if ids == nil {
			ids = []int64{}
		}
		list = append(list, apio.Invoice{
			ID:           row.ID,
			CompanyID:    row.CompanyID,
			CompanyName:  optionalString(companies[row.CompanyID]),
			OrderIDs:     ids,
			AmountCent:   row.AmountCent,
			Type:         row.Type,
			Title:        row.Title,
			TaxNo:        optionalString(row.TaxNo),
			Email:        row.Email,
			Status:       row.Status,
			InvoiceNo:    optionalString(row.InvoiceNo),
			FileURL:      optionalString(row.InvoiceURL),
			RejectReason: optionalString(row.RejectReason),
			Remark:       optionalString(row.Remark),
			IssuedAt:     formatOutPtr(row.HandledAt),
			CreatedAt:    formatOut(row.CreatedAt),
		})
	}
	return list, nil
}
