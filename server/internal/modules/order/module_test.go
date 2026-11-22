package order_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	"recruit/server/internal/middleware"
	ordermodule "recruit/server/internal/modules/order"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/testkit"
	"recruit/server/internal/trace"
)

const testSecret = "order-test-secret"
const paySecret = "order-pay-secret"

type testEnv struct {
	t    *testing.T
	base string
	db   gdb.DB
}

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

type packageItem struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	PriceCent    int64  `json:"price_cent"`
	DurationDays int    `json:"duration_days"`
	Quota        struct {
		JobPostLimit *int `json:"job_post_limit"`
	} `json:"quota"`
}

type packageList struct {
	List []packageItem `json:"list"`
}

type quotaUsage struct {
	Limit     *int `json:"limit"`
	Used      int  `json:"used"`
	Remaining *int `json:"remaining"`
}

type subscription struct {
	ID          int64  `json:"id"`
	PackageID   int64  `json:"package_id"`
	PackageName string `json:"package_name"`
	DaysLeft    int    `json:"days_left"`
	Quota       struct {
		JobPost quotaUsage `json:"job_post"`
		Boost   quotaUsage `json:"boost"`
		Member  quotaUsage `json:"member"`
	} `json:"quota"`
}

type orderItem struct {
	ID           int64   `json:"id"`
	OrderNo      string  `json:"order_no"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	Title        string  `json:"title"`
	AmountCent   int64   `json:"amount_cent"`
	DiscountCent int64   `json:"discount_cent"`
	PayableCent  int64   `json:"payable_cent"`
	PaidCent     *int64  `json:"paid_cent"`
	Channel      *string `json:"channel"`
	ExpiresAt    *string `json:"expires_at"`
	Package      *struct {
		PackageID int64 `json:"package_id"`
	} `json:"package"`
	Boost *struct {
		JobPostID int64 `json:"job_post_id"`
		Days      int   `json:"days"`
	} `json:"boost"`
}

type orderPage struct {
	List     []orderItem `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type orderAction struct {
	ID               int64  `json:"id"`
	Status           string `json:"status"`
	RefundAmountCent *int64 `json:"refund_amount_cent"`
}

type payParams struct {
	Channel   string            `json:"channel"`
	Payload   map[string]string `json:"payload"`
	ExpiresAt string            `json:"expires_at"`
}

type invoiceItem struct {
	ID         int64   `json:"id"`
	OrderIDs   []int64 `json:"order_ids"`
	AmountCent int64   `json:"amount_cent"`
	Status     string  `json:"status"`
	InvoiceNo  *string `json:"invoice_no"`
	FileURL    *string `json:"file_url"`
}

type invoicePage struct {
	List  []invoiceItem `json:"list"`
	Total int           `json:"total"`
}

type fakeResolver struct{}

func (fakeResolver) ResolveHost(context.Context, string) (tenantctx.Info, bool, error) {
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveCode(_ context.Context, code string) (tenantctx.Info, bool, error) {
	switch code {
	case "tenant-a":
		return tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive}, true, nil
	case "tenant-b":
		return tenantctx.Info{ID: 2, Code: "tenant-b", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)
	t.Setenv("RECRUIT_PAY_SECRET", paySecret)

	path := filepath.Join(t.TempDir(), "order.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	seedSchema(t, db)
	seedFixtures(t, db)
	testkit.SeedAdminPermission(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("order-test-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Permission,
		)
		bootstrap.Build(group)
	})
	if err = s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if s.GetListenedPort() <= 0 {
		t.Fatal("server did not listen")
	}
	return &testEnv{t: t, base: fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()), db: db}
}
func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	ddls := []string{
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT '', code TEXT NOT NULL DEFAULT '',
			price_cent INTEGER NOT NULL DEFAULT 0, duration_days INTEGER NOT NULL DEFAULT 30,
			job_post_limit INTEGER NOT NULL DEFAULT 0, job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0, description TEXT NULL,
			status TEXT NOT NULL DEFAULT 'enabled', sort INTEGER NOT NULL DEFAULT 0,
			original_price_cent INTEGER NOT NULL DEFAULT 0, features TEXT NULL,
			is_recommended INTEGER NOT NULL DEFAULT 0, boost_count INTEGER NOT NULL DEFAULT 0,
			member_limit INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			token_version INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'draft',
			is_top INTEGER NOT NULL DEFAULT 0,
			topped_until DATETIME NULL,
			deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE payment_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			order_no TEXT NOT NULL DEFAULT '',
			buyer_type TEXT NOT NULL DEFAULT '',
			buyer_id INTEGER NOT NULL DEFAULT 0,
			biz_type TEXT NOT NULL DEFAULT '',
			biz_id INTEGER NOT NULL DEFAULT 0,
			amount_cent INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_payment',
			paid_at DATETIME NULL,
			pay_channel TEXT NOT NULL DEFAULT '',
			pay_method TEXT NOT NULL DEFAULT '',
			transaction_no TEXT NOT NULL DEFAULT '',
			out_trade_no TEXT NOT NULL DEFAULT '',
			notify_status INTEGER NOT NULL DEFAULT 10,
			notify_payload TEXT NULL,
			notify_at DATETIME NULL,
			biz_synced_at DATETIME NULL,
			discount_cent INTEGER NOT NULL DEFAULT 0,
			payable_cent INTEGER NOT NULL DEFAULT 0,
			paid_cent INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			company_user_id INTEGER NOT NULL DEFAULT 0,
			expires_at DATETIME NULL,
			idempotency_key TEXT NULL,
			pay_payload TEXT NULL,
			pay_payload_expires_at DATETIME NULL,
			refund_amount_cent INTEGER NOT NULL DEFAULT 0,
			refunded_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_order_no ON payment_order (tenant_id, order_no)`,
		`CREATE UNIQUE INDEX uk_order_key ON payment_order (tenant_id, idempotency_key)`,
		`CREATE TABLE payment_refund (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			refund_no TEXT NOT NULL DEFAULT '',
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			amount_cent INTEGER NOT NULL DEFAULT 0,
			reason TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			channel_refund_no TEXT NOT NULL DEFAULT '',
			refunded_at DATETIME NULL,
			operator_admin_id INTEGER NOT NULL DEFAULT 0,
			idempotency_key TEXT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_refund_key ON payment_refund (tenant_id, idempotency_key)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0,
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_payment',
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			job_post_limit INTEGER NOT NULL DEFAULT 0,
			job_post_used INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0,
			job_refresh_used INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0,
			resume_view_used INTEGER NOT NULL DEFAULT 0,
			boost_limit INTEGER NOT NULL DEFAULT 0,
			boost_used INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE job_top_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			job_id INTEGER NOT NULL DEFAULT 0,
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			top_days INTEGER NOT NULL DEFAULT 1,
			unit_price_cent INTEGER NOT NULL DEFAULT 0,
			amount_cent INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_payment',
			start_at DATETIME NULL,
			end_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE invoice_request (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL DEFAULT 0,
			company_user_id INTEGER NOT NULL DEFAULT 0,
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			order_no TEXT NOT NULL DEFAULT '',
			biz_type TEXT NOT NULL DEFAULT '',
			amount_cent INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL DEFAULT 'company',
			title TEXT NOT NULL DEFAULT '',
			tax_no TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			invoice_no TEXT NOT NULL DEFAULT '',
			invoice_url TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			reject_reason TEXT NOT NULL DEFAULT '',
			handled_at DATETIME NULL,
			handled_by INTEGER NOT NULL DEFAULT 0,
			email_sent_at DATETIME NULL,
			idempotency_key TEXT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_invoice_key ON invoice_request (tenant_id, idempotency_key)`,
		`CREATE TABLE invoice_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			invoice_request_id INTEGER NOT NULL DEFAULT 0,
			payment_order_id INTEGER NOT NULL DEFAULT 0,
			order_no TEXT NOT NULL DEFAULT '',
			amount_cent INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_invoice_order ON invoice_order (tenant_id, payment_order_id)`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(context.Background(), ddl); err != nil {
			t.Fatalf("create schema: %v\n%s", err, ddl)
		}
	}
}

func seedFixtures(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	rows := []struct {
		table string
		data  g.Map
	}{
		{"package", g.Map{"id": 3, "name": "标准版 30 天", "code": "standard_30", "price_cent": 9900, "duration_days": 30, "job_post_limit": 20, "resume_view_limit": 200, "original_price_cent": 12900, "features": `["20 个在招职位","200 次简历查看"]`, "is_recommended": 1, "boost_count": 3, "member_limit": 5, "status": "enabled"}},
		{"package", g.Map{"id": 4, "name": "专业版 90 天", "code": "pro_90", "price_cent": 25900, "duration_days": 90, "job_post_limit": 60, "resume_view_limit": 800, "boost_count": 12, "member_limit": 15, "status": "enabled"}},
		{"company", g.Map{"id": 12, "tenant_id": 1, "name": "星辰科技有限公司", "status": "active"}},
		{"company", g.Map{"id": 22, "tenant_id": 2, "name": "远山贸易有限公司", "status": "active"}},
		{"company_user", g.Map{"id": 900, "tenant_id": 1, "company_id": 12, "username": "hr", "is_owner": 1, "status": "active"}},
		{"company_user", g.Map{"id": 902, "tenant_id": 1, "company_id": 12, "username": "hr-sub", "is_owner": 0, "status": "active"}},
		{"company_user", g.Map{"id": 903, "tenant_id": 1, "company_id": 12, "username": "hr-off", "is_owner": 0, "status": "disabled"}},
		{"company_user", g.Map{"id": 901, "tenant_id": 2, "company_id": 22, "username": "hr2", "is_owner": 1, "status": "active"}},
		{"job", g.Map{"id": 9001, "tenant_id": 1, "company_id": 12, "title": "Go 后端工程师", "status": "published"}},
		{"job", g.Map{"id": 9002, "tenant_id": 2, "company_id": 22, "title": "外贸业务员", "status": "published"}},
	}
	for _, row := range rows {
		if _, err := db.Model(row.table).Ctx(ctx).Unscoped().Data(row.data).Insert(); err != nil {
			t.Fatalf("seed %s: %v", row.table, err)
		}
	}
}
func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), 1, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

func (e *testEnv) do(method, path, tenant, token string, body any) (*http.Response, envelope) {
	e.t.Helper()
	return e.doH(method, path, tenant, token, body, nil)
}

func (e *testEnv) doH(method, path, tenant, token string, body any, headers map[string]string) (*http.Response, envelope) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, e.base+path, reader)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &env)
	}
	if env.Code == 0 && env.Msg == "" && len(raw) > 0 {
		e.t.Logf("non-envelope response %s %s: %s", method, path, string(raw))
	}
	return res, env
}

func (e *testEnv) doRaw(method, path, tenant string, headers map[string]string, body []byte) (int, map[string]any, string) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, bytes.NewReader(body))
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	payload := map[string]any{}
	_ = json.Unmarshal(raw, &payload)
	return res.StatusCode, payload, string(raw)
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if len(env.Data) == 0 {
		t.Fatalf("empty data, code=%d msg=%s", env.Code, env.Msg)
	}
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data: %v raw=%s", err, env.Data)
	}
	return value
}

func (e *testEnv) createOrder(tenant, token, key string, body map[string]any) orderItem {
	e.t.Helper()
	res, env := e.doH(http.MethodPost, "/company/v1/orders", tenant, token, body, map[string]string{"Idempotency-Key": key})
	if res.StatusCode != http.StatusCreated {
		e.t.Fatalf("create order status=%d code=%d msg=%s", res.StatusCode, env.Code, env.Msg)
	}
	return decodeData[orderItem](e.t, env)
}

func (e *testEnv) payCallback(tenant, orderNo string, amountCent int64, transactionID string) (int, map[string]any) {
	e.t.Helper()
	body, _ := json.Marshal(map[string]any{
		"out_trade_no":   orderNo,
		"transaction_id": transactionID,
		"amount_cent":    amountCent,
		"status":         "SUCCESS",
	})
	mac := hmac.New(sha256.New, []byte(paySecret))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))
	status, payload, _ := e.doRaw(http.MethodPost, "/payments/callback/wechat", tenant, map[string]string{"X-Pay-Signature": signature}, body)
	return status, payload
}

func (e *testEnv) createPaidPackageOrder(tenant, token, key string) orderItem {
	e.t.Helper()
	order := e.createOrder(tenant, token, key, map[string]any{"type": "package", "package_id": 3})
	status, _ := e.payCallback(tenant, order.OrderNo, order.PayableCent, "TX-"+key)
	if status != http.StatusOK {
		e.t.Fatalf("callback status = %d", status)
	}
	res, env := e.do(http.MethodGet, fmt.Sprintf("/company/v1/orders/%d", order.ID), tenant, token, nil)
	if res.StatusCode != http.StatusOK {
		e.t.Fatalf("get order status=%d msg=%s", res.StatusCode, env.Msg)
	}
	return decodeData[orderItem](e.t, env)
}
func TestPackagesAndSubscription(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)

	res, env := e.do(http.MethodGet, "/company/v1/packages", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("packages status=%d msg=%s", res.StatusCode, env.Msg)
	}
	list := decodeData[packageList](t, env)
	if len(list.List) != 2 || list.List[0].ID != 3 || list.List[0].PriceCent != 9900 {
		t.Fatalf("unexpected packages %+v", list.List)
	}
	if list.List[0].Quota.JobPostLimit == nil || *list.List[0].Quota.JobPostLimit != 20 {
		t.Fatalf("quota = %+v", list.List[0].Quota)
	}

	if _, err := e.db.Model("company_package_order").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id":      1,
		"company_id":     12,
		"package_id":     3,
		"status":         "active",
		"end_at":         "2020-01-01 00:00:00",
		"job_post_limit": 20,
	}).Insert(); err != nil {
		t.Fatalf("seed expired package: %v", err)
	}
	res, env = e.do(http.MethodGet, "/company/v1/subscriptions/current", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK || string(env.Data) != "null" {
		t.Fatalf("empty subscription status=%d data=%s", res.StatusCode, env.Data)
	}

	appToken := e.token(1, "1001", consts.ScopeApp)
	res, _ = e.do(http.MethodGet, "/company/v1/packages", "tenant-a", appToken, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("app scope should be 403, got %d", res.StatusCode)
	}
}

func TestCreateOrderIdempotentAndCancel(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)

	first := e.createOrder("tenant-a", companyToken, "idem-1", map[string]any{"type": "package", "package_id": 3})
	second := e.createOrder("tenant-a", companyToken, "idem-1", map[string]any{"type": "package", "package_id": 3})
	if first.ID != second.ID || first.OrderNo != second.OrderNo {
		t.Fatalf("idempotent create returned different orders: %+v %+v", first, second)
	}
	if first.AmountCent != 12900 || first.PayableCent != 9900 {
		t.Fatalf("amount/payable = %d/%d", first.AmountCent, first.PayableCent)
	}

	res, env := e.doH(http.MethodPost, "/company/v1/orders", "tenant-a", companyToken, map[string]any{"type": "package", "package_id": 3}, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("missing idempotency key should be 422, got %d msg=%s", res.StatusCode, env.Msg)
	}

	res, env = e.doH(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/pay", first.ID), "tenant-a", companyToken,
		map[string]any{"channel": "wechat_native"}, map[string]string{"Idempotency-Key": "pay-1"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("pay status=%d msg=%s", res.StatusCode, env.Msg)
	}
	params := decodeData[payParams](t, env)
	if params.Channel != "wechat_native" || !strings.Contains(params.Payload["code_url"], first.OrderNo) {
		t.Fatalf("pay params %+v", params)
	}
	res, env = e.doH(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/pay", first.ID), "tenant-a", companyToken,
		map[string]any{"channel": "wechat_native"}, map[string]string{"Idempotency-Key": "pay-2"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("pay again status=%d msg=%s", res.StatusCode, env.Msg)
	}
	if again := decodeData[payParams](t, env); again.Payload["code_url"] != params.Payload["code_url"] {
		t.Fatalf("pay params should be reused: %+v vs %+v", again, params)
	}

	res, env = e.do(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/cancel", first.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("cancel status=%d msg=%s", res.StatusCode, env.Msg)
	}
	action := decodeData[orderAction](t, env)
	if action.Status != "cancelled" {
		t.Fatalf("cancel status=%s", action.Status)
	}
	res, _ = e.doH(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/pay", first.ID), "tenant-a", companyToken,
		map[string]any{"channel": "wechat_native"}, map[string]string{"Idempotency-Key": "pay-3"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("pay cancelled should be 409, got %d", res.StatusCode)
	}
}

func TestCallbackSettlesPackageOnce(t *testing.T) {
	metrics.Reset()
	t.Cleanup(metrics.Reset)
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	paid := e.createPaidPackageOrder("tenant-a", companyToken, "pkg-1")
	if paid.Status != "paid" || paid.PaidCent == nil || *paid.PaidCent != 9900 {
		t.Fatalf("paid order = %+v", paid)
	}

	res, env := e.do(http.MethodGet, "/company/v1/subscriptions/current", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("subscription status=%d msg=%s", res.StatusCode, env.Msg)
	}
	sub := decodeData[subscription](t, env)
	if sub.Quota.Member.Limit == nil || *sub.Quota.Member.Limit != 5 || sub.Quota.Member.Used != 1 {
		t.Fatalf("member quota = %+v", sub.Quota.Member)
	}
	if sub.PackageID != 3 || sub.Quota.JobPost.Limit == nil || *sub.Quota.JobPost.Limit != 20 {
		t.Fatalf("subscription = %+v", sub)
	}
	text := metrics.Render()
	for _, want := range []string{
		`package_quota_usage_ratio{tenant="tenant-a",resource="job_post"} 0.0000`,
		`package_quota_usage_ratio{tenant="tenant-a",resource="member"} 0.2000`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("render missing %q\n%s", want, text)
		}
	}

	if status, _ := e.payCallback("tenant-a", paid.OrderNo, paid.PayableCent, "TX-dup"); status != http.StatusOK {
		t.Fatalf("duplicate callback status=%d", status)
	}
	count, err := e.db.Model("company_package_order").Ctx(context.Background()).Count()
	if err != nil || count != 1 {
		t.Fatalf("subscription count=%d err=%v", count, err)
	}

	other := e.createOrder("tenant-a", companyToken, "pkg-2", map[string]any{"type": "package", "package_id": 4})
	if status, _ := e.payCallback("tenant-a", other.OrderNo, other.PayableCent-1, "TX-bad"); status != http.StatusInternalServerError {
		t.Fatalf("amount mismatch should be 500, got %d", status)
	}
}

func TestBoostOrderActivatesJob(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	order := e.createOrder("tenant-a", companyToken, "boost-1", map[string]any{"type": "boost", "job_post_id": 9001, "boost_days": 7})
	if order.Type != "boost" || order.AmountCent != 6900 || order.Boost == nil || order.Boost.Days != 7 {
		t.Fatalf("boost order = %+v", order)
	}
	if status, payload := e.payCallback("tenant-a", order.OrderNo, order.PayableCent, "TX-boost"); status != http.StatusOK {
		t.Fatalf("callback status=%d payload=%+v", status, payload)
	}

	value, err := e.db.Model("job").Ctx(context.Background()).Where("id", 9001).Value("is_top")
	if err != nil || value.Int() != 1 {
		t.Fatalf("job is_top=%v err=%v", value, err)
	}
	until, err := e.db.Model("job").Ctx(context.Background()).Where("id", 9001).Value("topped_until")
	if err != nil || until.IsNil() || until.String() == "" {
		t.Fatalf("job topped_until=%v err=%v", until, err)
	}
	status, err := e.db.Model("job_top_order").Ctx(context.Background()).Where("payment_order_id", order.ID).Value("status")
	if err != nil || status.String() != "active" {
		t.Fatalf("top order status=%v err=%v", status, err)
	}
}

func TestBoostOrderConsumesPackageCredit(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	e.createPaidPackageOrder("tenant-a", companyToken, "pkg-credit")

	first := e.createOrder("tenant-a", companyToken, "boost-credit-1", map[string]any{
		"type": "boost", "job_post_id": 9001, "boost_days": 7,
	})
	if first.Status != "paid" || first.AmountCent != 6900 || first.DiscountCent != 6900 || first.PayableCent != 0 || first.PaidCent != nil {
		t.Fatalf("credit boost order = %+v", first)
	}
	if first.Boost == nil || first.Boost.JobPostID != 9001 || first.Boost.Days != 7 {
		t.Fatalf("credit boost info = %+v", first.Boost)
	}
	isTop, err := e.db.Model("job").Ctx(context.Background()).Where("id", 9001).Value("is_top")
	if err != nil || isTop.Int() != 1 {
		t.Fatalf("job is_top = %v err=%v", isTop, err)
	}
	until, err := e.db.Model("job").Ctx(context.Background()).Where("id", 9001).Value("topped_until")
	if err != nil || until.IsNil() || until.String() == "" {
		t.Fatalf("job topped_until = %v err=%v", until, err)
	}
	topStatus, err := e.db.Model("job_top_order").Ctx(context.Background()).Where("payment_order_id", first.ID).Value("status")
	if err != nil || topStatus.String() != "active" {
		t.Fatalf("top order status = %v err=%v", topStatus, err)
	}
	used, err := e.db.Model("company_package_order").Ctx(context.Background()).Where("company_id", 12).Value("boost_used")
	if err != nil || used.Int() != 1 {
		t.Fatalf("boost_used = %v err=%v", used, err)
	}

	dup := e.createOrder("tenant-a", companyToken, "boost-credit-1", map[string]any{
		"type": "boost", "job_post_id": 9001, "boost_days": 7,
	})
	if dup.ID != first.ID || dup.OrderNo != first.OrderNo {
		t.Fatalf("idempotent credit boost returned different orders: %+v %+v", first, dup)
	}
	used, err = e.db.Model("company_package_order").Ctx(context.Background()).Where("company_id", 12).Value("boost_used")
	if err != nil || used.Int() != 1 {
		t.Fatalf("boost_used after duplicate = %v err=%v", used, err)
	}

	res, env := e.do(http.MethodGet, "/company/v1/subscriptions/current", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("subscription status=%d msg=%s", res.StatusCode, env.Msg)
	}
	sub := decodeData[subscription](t, env)
	if sub.Quota.Boost.Limit == nil || *sub.Quota.Boost.Limit != 3 || sub.Quota.Boost.Used != 1 ||
		sub.Quota.Boost.Remaining == nil || *sub.Quota.Boost.Remaining != 2 {
		t.Fatalf("subscription boost quota = %+v", sub.Quota.Boost)
	}

	for i := 2; i <= 3; i++ {
		item := e.createOrder("tenant-a", companyToken, fmt.Sprintf("boost-credit-%d", i), map[string]any{
			"type": "boost", "job_post_id": 9001, "boost_days": 7,
		})
		if item.Status != "paid" || item.PayableCent != 0 {
			t.Fatalf("credit boost %d = %+v", i, item)
		}
	}
	used, err = e.db.Model("company_package_order").Ctx(context.Background()).Where("company_id", 12).Value("boost_used")
	if err != nil || used.Int() != 3 {
		t.Fatalf("boost_used after credits = %v err=%v", used, err)
	}

	paid := e.createOrder("tenant-a", companyToken, "boost-credit-4", map[string]any{
		"type": "boost", "job_post_id": 9001, "boost_days": 7,
	})
	if paid.Status != "pending_payment" || paid.PayableCent != 6900 || paid.PaidCent != nil {
		t.Fatalf("exhausted boost order = %+v", paid)
	}
	used, err = e.db.Model("company_package_order").Ctx(context.Background()).Where("company_id", 12).Value("boost_used")
	if err != nil || used.Int() != 3 {
		t.Fatalf("boost_used after fallback = %v err=%v", used, err)
	}
}
func TestRefundIsIdempotentAndTerminal(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	adminToken := e.token(1, "1", consts.ScopeAdmin)
	paid := e.createPaidPackageOrder("tenant-a", companyToken, "refund-order")

	res, env := e.doH(http.MethodPost, fmt.Sprintf("/admin/v1/orders/%d/refund", paid.ID), "tenant-a", adminToken,
		map[string]any{"amount_cent": 9900, "reason": "重复购买"}, map[string]string{"Idempotency-Key": "refund-1"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("refund status=%d msg=%s", res.StatusCode, env.Msg)
	}
	action := decodeData[orderAction](t, env)
	if action.Status != "refunded" || action.RefundAmountCent == nil || *action.RefundAmountCent != 9900 {
		t.Fatalf("refund action = %+v", action)
	}

	res, env = e.doH(http.MethodPost, fmt.Sprintf("/admin/v1/orders/%d/refund", paid.ID), "tenant-a", adminToken,
		map[string]any{"amount_cent": 9900, "reason": "重复购买"}, map[string]string{"Idempotency-Key": "refund-1"})
	if res.StatusCode != http.StatusOK || decodeData[orderAction](t, env).Status != "refunded" {
		t.Fatalf("idempotent refund status=%d msg=%s", res.StatusCode, env.Msg)
	}

	res, _ = e.doH(http.MethodPost, fmt.Sprintf("/admin/v1/orders/%d/refund", paid.ID), "tenant-a", adminToken,
		map[string]any{"amount_cent": 100, "reason": "再次退款"}, map[string]string{"Idempotency-Key": "refund-2"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("second refund should be 409, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodGet, "/admin/v1/orders", "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("company token on admin should be 403, got %d", res.StatusCode)
	}
}

func TestInvoiceMergeIssueAndReject(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	adminToken := e.token(1, "1", consts.ScopeAdmin)
	first := e.createPaidPackageOrder("tenant-a", companyToken, "inv-1")
	second := e.createPaidPackageOrder("tenant-a", companyToken, "inv-2")

	body := map[string]any{
		"order_ids": []int64{second.ID, first.ID},
		"type":      "company",
		"title":     "星辰科技有限公司",
		"tax_no":    "91330100MA2XXXXXXX",
		"email":     "finance@example.com",
	}
	res, env := e.doH(http.MethodPost, "/company/v1/invoices", "tenant-a", companyToken, body, map[string]string{"Idempotency-Key": "invoice-1"})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("invoice status=%d msg=%s", res.StatusCode, env.Msg)
	}
	invoice := decodeData[invoiceItem](t, env)
	if len(invoice.OrderIDs) != 2 || invoice.AmountCent != 19800 || invoice.Status != "pending" {
		t.Fatalf("invoice = %+v", invoice)
	}
	res, env = e.doH(http.MethodPost, "/company/v1/invoices", "tenant-a", companyToken, body, map[string]string{"Idempotency-Key": "invoice-1"})
	if res.StatusCode != http.StatusCreated || decodeData[invoiceItem](t, env).ID != invoice.ID {
		t.Fatalf("idempotent invoice status=%d msg=%s", res.StatusCode, env.Msg)
	}
	res, _ = e.doH(http.MethodPost, "/company/v1/invoices", "tenant-a", companyToken, body, map[string]string{"Idempotency-Key": "invoice-2"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("same orders invoice should be 409, got %d", res.StatusCode)
	}

	res, env = e.do(http.MethodGet, "/admin/v1/invoices", "tenant-a", adminToken, nil)
	if res.StatusCode != http.StatusOK || decodeData[invoicePage](t, env).Total != 1 {
		t.Fatalf("admin invoices status=%d msg=%s", res.StatusCode, env.Msg)
	}
	res, env = e.do(http.MethodPost, fmt.Sprintf("/admin/v1/invoices/%d/issue", invoice.ID), "tenant-a", adminToken,
		map[string]any{"invoice_no": "26330100000123456789", "file_url": "https://cdn.example.com/invoice/1.pdf"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("issue status=%d msg=%s", res.StatusCode, env.Msg)
	}
	issued := decodeData[invoiceItem](t, env)
	if issued.Status != "issued" || issued.FileURL == nil {
		t.Fatalf("issued = %+v", issued)
	}
	res, _ = e.do(http.MethodPost, fmt.Sprintf("/admin/v1/invoices/%d/reject", invoice.ID), "tenant-a", adminToken,
		map[string]any{"reason": "已开具"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("reject issued should be 409, got %d", res.StatusCode)
	}

	res, _ = e.do(http.MethodGet, fmt.Sprintf("/company/v1/invoices/%d", invoice.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("company invoice detail status=%d", res.StatusCode)
	}
	otherToken := e.token(2, "901", consts.ScopeCompany)
	res, _ = e.do(http.MethodGet, fmt.Sprintf("/company/v1/invoices/%d", invoice.ID), "tenant-b", otherToken, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-company invoice should be 404, got %d", res.StatusCode)
	}
}

func TestCrossTenantAndSyncThrottle(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	order := e.createOrder("tenant-a", companyToken, "tenant-order", map[string]any{"type": "package", "package_id": 3})

	otherToken := e.token(2, "901", consts.ScopeCompany)
	res, _ := e.do(http.MethodGet, fmt.Sprintf("/company/v1/orders/%d", order.ID), "tenant-b", otherToken, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant order should be 404, got %d", res.StatusCode)
	}

	res, env := e.do(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/sync-payment", order.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("first sync status=%d msg=%s", res.StatusCode, env.Msg)
	}
	res, _ = e.do(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/sync-payment", order.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("second sync should be 429, got %d", res.StatusCode)
	}
}

func TestExpiredOrderCannotPay(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	order := e.createOrder("tenant-a", companyToken, "expire-1", map[string]any{"type": "package", "package_id": 3})

	past := time.Now().Add(-time.Minute).UTC().Format("2006-01-02 15:04:05")
	if _, err := e.db.Model("payment_order").Ctx(context.Background()).Data(g.Map{"expires_at": past}).Where("id", order.ID).Update(); err != nil {
		t.Fatalf("expire order: %v", err)
	}
	res, env := e.doH(http.MethodPost, fmt.Sprintf("/company/v1/orders/%d/pay", order.ID), "tenant-a", companyToken,
		map[string]any{"channel": "wechat_native"}, map[string]string{"Idempotency-Key": "expire-pay"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("expired pay status=%d msg=%s", res.StatusCode, env.Msg)
	}
	res, env = e.do(http.MethodGet, fmt.Sprintf("/company/v1/orders/%d", order.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get expired status=%d msg=%s", res.StatusCode, env.Msg)
	}
	if got := decodeData[orderItem](t, env); got.Status != "expired" {
		t.Fatalf("order status=%s", got.Status)
	}
}

func TestSettleReconciledIsIdempotent(t *testing.T) {
	e := newEnv(t)
	companyToken := e.token(1, "900", consts.ScopeCompany)
	created := e.createOrder("tenant-a", companyToken, "reconcile-order", map[string]any{"type": "package", "package_id": 3})

	ctx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive})
	service := ordermodule.NewServiceWithRegistry(nil)
	if err := service.SettleReconciled(ctx, created.OrderNo, "TX-RECON", "wechat_native"); err != nil {
		t.Fatalf("settle reconciled: %v", err)
	}
	res, env := e.do(http.MethodGet, fmt.Sprintf("/company/v1/orders/%d", created.ID), "tenant-a", companyToken, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get order status=%d msg=%s", res.StatusCode, env.Msg)
	}
	got := decodeData[orderItem](t, env)
	if got.Status != "paid" {
		t.Fatalf("order status = %s", got.Status)
	}

	// 二次调用必须幂等：不重复发放套餐，也不报错。
	if err := service.SettleReconciled(ctx, created.OrderNo, "TX-RECON", "wechat_native"); err != nil {
		t.Fatalf("second settle: %v", err)
	}
}
