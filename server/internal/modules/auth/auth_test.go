package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"recruit/server/internal/testkit/dbtest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/dialect"
	"recruit/server/internal/middleware"
	tenantstore "recruit/server/internal/repository/tenant"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const testSecret = "t2-auth-test-secret-0123456789"

func TestMain(m *testing.M) {
	os.Setenv("RECRUIT_JWT_SECRET", testSecret)
	os.Setenv("RECRUIT_AUTH_DEV_SMS_CODE", "true")
	middleware.SetTenantResolver(testResolver{})
	code := m.Run()
	middleware.SetTenantResolver(nil)
	os.Exit(code)
}

// testResolver 用固定租户表替代数据库解析，专注认证域行为。
type testResolver struct{}

func (testResolver) ResolveHost(context.Context, string) (tenantctx.Info, bool, error) {
	return tenantctx.Info{}, false, nil
}

func (testResolver) ResolveCode(_ context.Context, code string) (tenantctx.Info, bool, error) {
	tenants := map[string]tenantctx.Info{
		"a": {ID: 1, Code: "a", Name: "租户A", Status: consts.TenantStatusActive},
		"b": {ID: 2, Code: "b", Name: "租户B", Status: consts.TenantStatusActive},
	}
	info, ok := tenants[code]
	return info, ok, nil
}

func (testResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	if id == 1 {
		return tenantctx.Info{ID: 1, Code: "a", Name: "租户A", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{}, false, nil
}

func newTestDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	statements := []string{
		`CREATE TABLE user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			mobile TEXT NOT NULL,
			password_hash TEXT NOT NULL DEFAULT '',
			nickname TEXT NOT NULL DEFAULT '',
			avatar TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT 'undisclosed',
			wechat_openid TEXT NOT NULL DEFAULT '',
			wechat_unionid TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			last_login_at DATETIME NULL,
			email TEXT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_user_tenant_mobile ON user(tenant_id, mobile)`,
		`CREATE INDEX idx_user_tenant_openid ON user(tenant_id, wechat_openid)`,
		`CREATE TABLE admin_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL,
			password_hash TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			avatar TEXT NOT NULL DEFAULT '',
			role_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			last_login_at DATETIME NULL,
			last_login_ip TEXT NOT NULL DEFAULT '',
			phone TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			totp_secret TEXT NOT NULL DEFAULT '',
			totp_enabled INTEGER NOT NULL DEFAULT 0,
			totp_last_step INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_admin_tenant_username ON admin_user(tenant_id, username)`,
		`CREATE TABLE admin_role (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			code TEXT NOT NULL DEFAULT '',
			is_system INTEGER NOT NULL DEFAULT 0,
			permission_json TEXT NULL,
			status TEXT NOT NULL DEFAULT 'enabled',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending_review',
			owner_user_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			short_name TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL,
			username TEXT NOT NULL,
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL,
			realname TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			last_login_at DATETIME NULL,
			token_version INTEGER NOT NULL DEFAULT 0,
			last_password_change_at DATETIME NULL,
			settings TEXT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_company_user_username ON company_user(tenant_id, username)`,
		`CREATE UNIQUE INDEX uk_company_user_mobile ON company_user(tenant_id, mobile)`,
		`CREATE TABLE company_auth (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			company_id INTEGER NOT NULL,
			license_no TEXT NOT NULL DEFAULT '',
			license_image TEXT NOT NULL DEFAULT '',
			legal_person TEXT NOT NULL DEFAULT '',
			contact_name TEXT NOT NULL DEFAULT '',
			contact_mobile TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending_review',
			audit_remark TEXT NOT NULL DEFAULT '',
			audited_by INTEGER NOT NULL DEFAULT 0,
			audited_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX uk_company_auth_company ON company_auth(tenant_id, company_id)`,
		`CREATE TABLE resume (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT 'undisclosed',
			birth_date DATE NULL,
			mobile TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			education_level TEXT NOT NULL DEFAULT 'none',
			work_years INTEGER NOT NULL DEFAULT 0,
			current_city_code TEXT NOT NULL DEFAULT '',
			job_status TEXT NOT NULL DEFAULT 'looking',
			self_intro TEXT NULL,
			expect_city_code TEXT NOT NULL DEFAULT '',
			expect_category_id INTEGER NOT NULL DEFAULT 0,
			expect_salary_min_cent INTEGER NOT NULL DEFAULT 0,
			expect_salary_max_cent INTEGER NOT NULL DEFAULT 0,
			is_default INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			is_public INTEGER NOT NULL DEFAULT 1,
			top_expire_at DATETIME NULL,
			top_updated_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
	return db
}

func setup(t *testing.T) (string, gdb.DB) {
	t.Helper()
	db := newTestDB(t)
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantstore.SetDBProvider(nil) })
	if err := authCache.Clear(context.Background()); err != nil {
		t.Fatalf("clear auth cache: %v", err)
	}
	if err := session.Default().Clear(context.Background()); err != nil {
		t.Fatalf("clear session state: %v", err)
	}
	return startServer(t), db
}

func startServer(t *testing.T) string {
	t.Helper()
	server := g.Server("auth-test-" + trace.New())
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.CORS,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Session,
			middleware.Permission,
			middleware.Audit,
		)
		bootstrap.Build(group)
	})
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	deadline := time.Now().Add(10 * time.Second)
	for server.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	port := server.GetListenedPort()
	if port <= 0 {
		t.Fatal("server did not listen")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

func request(t *testing.T, base, tenant, method, path, token string, body any) (*http.Response, envelope) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, base+path, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var env envelope
	if len(payload) > 0 {
		if err = json.Unmarshal(payload, &env); err != nil {
			t.Fatalf("decode envelope %q: %v", payload, err)
		}
	}
	return response, env
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data %s: %v", env.Data, err)
	}
	return out
}

func mustHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return hash
}

func seedUser(t *testing.T, db gdb.DB, tenantID int64, mobile, password, nickname string) int64 {
	t.Helper()
	id, err := db.Model("user").Data(g.Map{
		"tenant_id":     tenantID,
		"mobile":        mobile,
		"password_hash": mustHash(t, password),
		"nickname":      nickname,
		"status":        "active",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return id
}

func loginUser(t *testing.T, base, tenant, mobile, password string) authapi.LoginResult {
	t.Helper()
	response, env := request(t, base, tenant, http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": mobile, "password": password})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login %s status = %d, env=%+v", mobile, response.StatusCode, env)
	}
	return decodeData[authapi.LoginResult](t, env)
}

func TestApiPasswordLoginAndMe(t *testing.T) {
	base, db := setup(t)
	userID := seedUser(t, db, 1, "13800000000", "pass1234", "张三")

	result := loginUser(t, base, "a", "13800000000", "pass1234")
	if result.Scope != "user" || result.TokenType != "Bearer" || result.AccessToken == "" || result.RefreshToken == "" {
		t.Fatalf("unexpected login result: %+v", result)
	}
	if result.Tenant.ID != 1 || result.Tenant.Code != "a" || result.Tenant.Name != "租户A" {
		t.Fatalf("tenant summary = %+v", result.Tenant)
	}
	if result.User.ID != userID || result.User.MobileMasked != "138****0000" {
		t.Fatalf("user summary = %+v", result.User)
	}

	claims, err := authn.Parse(result.AccessToken, []byte(testSecret))
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}
	if claims.TenantID != 1 || claims.Scope != consts.ScopeApp || claims.ID == "" || claims.Subject != fmt.Sprint(userID) {
		t.Fatalf("claims = %+v", claims)
	}

	response, env := request(t, base, "a", http.MethodGet, "/api/v1/auth/me", result.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d, env=%+v", response.StatusCode, env)
	}
	me := decodeData[authapi.MeResult](t, env)
	if me.Scope != "user" || me.User.ID != userID || len(me.Roles) != 1 || me.Roles[0] != "user" {
		t.Fatalf("me = %+v", me)
	}

	// 未带 token 访问 /me 必须 401。
	response, env = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", "", nil)
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized || env.TraceID == "" {
		t.Fatalf("anonymous me status=%d env=%+v", response.StatusCode, env)
	}
}

// TestLoginWritesUTCTimestamps 在非 UTC 进程时区下验证登录写入的
// last_login_at / updated_at 仍是 UTC 墙钟时间（Q2：全库统一存 UTC）。
func TestLoginWritesUTCTimestamps(t *testing.T) {
	base, db := setup(t)
	userID := seedUser(t, db, 1, "13800000009", "pass1234", "时区用户")

	origLocal := time.Local
	time.Local = time.FixedZone("CST", 8*3600)
	t.Cleanup(func() { time.Local = origLocal })

	loginUser(t, base, "a", "13800000009", "pass1234")

	d := dialect.ForDB(db)
	query := fmt.Sprintf("SELECT %s, %s FROM %s WHERE %s = ?",
		d.Quote("last_login_at"), d.Quote("updated_at"), d.Quote("user"), d.Quote("id"))
	rows, err := db.GetAll(context.Background(), query, userID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("read login timestamps: rows=%d err=%v", len(rows), err)
	}
	now := time.Now().UTC()
	for _, column := range []string{"last_login_at", "updated_at"} {
		value := rows[0][column]
		if value.IsNil() || value.IsEmpty() {
			t.Fatalf("%s not written", column)
		}
		raw := strings.TrimSpace(value.String())
		stored, ok := value.Val().(time.Time)
		if !ok {
			stored = parseStoredTimestamp(raw)
		}
		if stored.IsZero() {
			t.Fatalf("%s cannot parse stored value %q", column, raw)
		}
		if diff := now.Sub(stored.UTC()); diff < -2*time.Minute || diff > 2*time.Minute {
			t.Fatalf("%s stored %s, UTC now %s (diff %s)", column, stored.UTC(), now, diff)
		}
	}
}

func parseStoredTimestamp(raw string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func TestSmsCodeSendAndLogin(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000001", "pass1234", "短信用户")

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/sms-code", "",
		map[string]string{"mobile": "13800000001", "scene": "login"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("send sms status=%d env=%+v", response.StatusCode, env)
	}
	smsResult := decodeData[authapi.SmsCodeResult](t, env)
	if smsResult.ExpiresIn != 300 {
		t.Fatalf("expires_in = %d, want 300", smsResult.ExpiresIn)
	}

	// 60 秒内重发触发 429，并带 Retry-After。
	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/sms-code", "",
		map[string]string{"mobile": "13800000001", "scene": "login"})
	if response.StatusCode != http.StatusTooManyRequests || env.Code != consts.CodeTooMany {
		t.Fatalf("resend status=%d env=%+v", response.StatusCode, env)
	}
	if response.Header.Get("Retry-After") == "" {
		t.Fatal("429 must carry Retry-After")
	}

	// 开发固定码登录。
	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": "13800000001", "sms_code": "123456"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("sms login status=%d env=%+v", response.StatusCode, env)
	}
	if decodeData[authapi.LoginResult](t, env).Scope != "user" {
		t.Fatal("sms login scope mismatch")
	}

	// 错误验证码 401。
	response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": "13800000001", "sms_code": "000000"})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong sms code status=%d, want 401", response.StatusCode)
	}
}

func TestLoginFailuresLockAccount(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000003", "pass1234", "锁定用户")

	for i := 0; i < 5; i++ {
		response, _ := request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
			map[string]string{"mobile": "13800000003", "password": "wrong-pass"})
		want := http.StatusUnauthorized
		if i == 4 {
			want = http.StatusTooManyRequests
		}
		if response.StatusCode != want {
			t.Fatalf("attempt %d status=%d, want %d", i+1, response.StatusCode, want)
		}
	}

	// 锁定期间正确密码也拒绝。
	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": "13800000003", "password": "pass1234"})
	if response.StatusCode != http.StatusTooManyRequests || env.Code != consts.CodeTooMany {
		t.Fatalf("locked login status=%d env=%+v", response.StatusCode, env)
	}
	if response.Header.Get("Retry-After") == "" {
		t.Fatal("locked login must carry Retry-After")
	}
}

func TestCrossTenantSameMobileIsolation(t *testing.T) {
	base, db := setup(t)
	mobile := "13800000010"

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"mobile": mobile, "sms_code": "123456", "password": "pass1234", "nickname": "A用户"})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("register tenant a status=%d env=%+v", response.StatusCode, env)
	}
	resultA := decodeData[authapi.LoginResult](t, env)

	response, env = request(t, base, "b", http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"mobile": mobile, "sms_code": "123456", "password": "pass1234", "nickname": "B用户"})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("register tenant b status=%d env=%+v", response.StatusCode, env)
	}
	resultB := decodeData[authapi.LoginResult](t, env)

	if resultA.User.ID == resultB.User.ID {
		t.Fatalf("same mobile in two tenants must be two accounts, both id=%d", resultA.User.ID)
	}
	if resultA.Tenant.ID != 1 || resultB.Tenant.ID != 2 {
		t.Fatalf("tenant mismatch: %+v / %+v", resultA.Tenant, resultB.Tenant)
	}

	// 仓储层：同手机号在各自租户上下文只能查到自己。
	ctxA := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "a"})
	ctxB := tenantctx.With(context.Background(), tenantctx.Info{ID: 2, Code: "b"})
	userA, err := findUserForTest(ctxA, mobile)
	if err != nil || userA == nil || userA.ID != resultA.User.ID {
		t.Fatalf("tenant a user = %+v err=%v", userA, err)
	}
	userB, err := findUserForTest(ctxB, mobile)
	if err != nil || userB == nil || userB.ID != resultB.User.ID {
		t.Fatalf("tenant b user = %+v err=%v", userB, err)
	}
	if userA.ID == userB.ID {
		t.Fatal("repository leaked across tenants")
	}

	// A 的 token 访问 B 的上下文必须 401。
	response, env = request(t, base, "b", http.MethodGet, "/api/v1/auth/me", resultA.AccessToken, nil)
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("cross tenant token status=%d env=%+v", response.StatusCode, env)
	}

	// B 的 token 在 B 正常。
	response, _ = request(t, base, "b", http.MethodGet, "/api/v1/auth/me", resultB.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("tenant b own token status=%d", response.StatusCode)
	}

	// 同一手机号在两个租户各一条 user 记录。
	total, err := db.Model("user").Where("mobile", mobile).Count()
	if err != nil || total != 2 {
		t.Fatalf("user rows for %s = %d err=%v, want 2", mobile, total, err)
	}
}

func TestRefreshRotation(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000011", "pass1234", "刷新用户")
	login := loginUser(t, base, "a", "13800000011", "pass1234")

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refresh_token": login.RefreshToken})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("refresh status=%d env=%+v", response.StatusCode, env)
	}
	rotated := decodeData[authapi.LoginResult](t, env)
	if rotated.AccessToken == login.AccessToken || rotated.RefreshToken == login.RefreshToken {
		t.Fatal("refresh must rotate both tokens")
	}

	// 旧 refresh 二次使用 401。
	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refresh_token": login.RefreshToken})
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("reuse old refresh status=%d env=%+v", response.StatusCode, env)
	}

	// 新 refresh 到另一个租户上下文 401。
	response, _ = request(t, base, "b", http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refresh_token": rotated.RefreshToken})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cross tenant refresh status=%d, want 401", response.StatusCode)
	}
}

func TestLogoutRevokesAccessAndRefresh(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000012", "pass1234", "登出用户")
	login := loginUser(t, base, "a", "13800000012", "pass1234")

	response, env := request(t, base, "a", http.MethodGet, "/api/v1/auth/me", login.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("me before logout status=%d env=%+v", response.StatusCode, env)
	}

	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/logout", login.AccessToken,
		map[string]string{"refresh_token": login.RefreshToken})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status=%d env=%+v", response.StatusCode, env)
	}

	// access 的 jti 已吊销。
	response, env = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", login.AccessToken, nil)
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("me after logout status=%d env=%+v", response.StatusCode, env)
	}

	// refresh 已被吊销。
	response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refresh_token": login.RefreshToken})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status=%d, want 401", response.StatusCode)
	}
}

func TestWechatLoginCreatesTenantScopedAccount(t *testing.T) {
	base, _ := setup(t)

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "wx-code"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("wechat without phone status=%d env=%+v", response.StatusCode, env)
	}

	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "wx-code", "phone_code": "phone-code"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wechat login status=%d env=%+v", response.StatusCode, env)
	}
	first := decodeData[authapi.LoginResult](t, env)

	response, env = request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "wx-code"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second wechat login status=%d env=%+v", response.StatusCode, env)
	}
	if again := decodeData[authapi.LoginResult](t, env); again.User.ID != first.User.ID {
		t.Fatalf("same openid should reuse user: %d vs %d", again.User.ID, first.User.ID)
	}

	// 同一微信人在另一个租户是另一条账号。
	response, env = request(t, base, "b", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "wx-code", "phone_code": "phone-code"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wechat login tenant b status=%d env=%+v", response.StatusCode, env)
	}
	if other := decodeData[authapi.LoginResult](t, env); other.User.ID == first.User.ID {
		t.Fatal("wechat account must be isolated per tenant")
	}
}

func TestAdminCompanyPlatformLogins(t *testing.T) {
	base, db := setup(t)

	// 租户后台账号与角色。
	roleID, err := db.Model("admin_role").Data(g.Map{
		"tenant_id":       1,
		"name":            "租户管理员",
		"code":            "tenant_admin",
		"permission_json": `["job_post.read","job_post.audit"]`,
		"status":          "enabled",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}
	if _, err = db.Model("admin_user").Data(g.Map{
		"tenant_id":     1,
		"username":      "admin",
		"password_hash": mustHash(t, "adminpass1"),
		"name":          "管理员",
		"role_id":       roleID,
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	response, env := request(t, base, "a", http.MethodPost, "/admin/v1/auth/login", "",
		map[string]string{"username": "admin", "password": "adminpass1"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin login status=%d env=%+v", response.StatusCode, env)
	}
	adminLogin := decodeData[authapi.LoginResult](t, env)
	if adminLogin.Scope != "tenant_admin" {
		t.Fatalf("admin scope = %q", adminLogin.Scope)
	}
	// 登录名大小写不敏感，MySQL/PG/DM/SQLite 行为一致。
	response, env = request(t, base, "a", http.MethodPost, "/admin/v1/auth/login", "",
		map[string]string{"username": "ADMIN", "password": "adminpass1"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin login uppercase status=%d env=%+v", response.StatusCode, env)
	}
	response, env = request(t, base, "a", http.MethodGet, "/admin/v1/auth/me", adminLogin.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin me status=%d env=%+v", response.StatusCode, env)
	}
	adminMe := decodeData[authapi.MeResult](t, env)
	if len(adminMe.Roles) != 1 || adminMe.Roles[0] != "tenant_admin" ||
		len(adminMe.Permissions) != 2 || adminMe.Permissions[0] != "job_post.audit" {
		t.Fatalf("admin me = %+v", adminMe)
	}

	// 企业管理端注册 → 登录 → me。
	response, env = request(t, base, "a", http.MethodPost, "/company/v1/auth/register", "",
		map[string]string{
			"mobile": "13700000020", "sms_code": "123456", "password": "company123",
			"company_name": "Acme 科技", "contact_name": "王五",
		})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("company register status=%d env=%+v", response.StatusCode, env)
	}
	companyLogin := decodeData[authapi.LoginResult](t, env)
	if companyLogin.Scope != "company" {
		t.Fatalf("company scope = %q", companyLogin.Scope)
	}
	response, env = request(t, base, "a", http.MethodGet, "/company/v1/auth/me", companyLogin.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company me status=%d env=%+v", response.StatusCode, env)
	}
	companyMe := decodeData[authapi.MeResult](t, env)
	if len(companyMe.Roles) != 1 || companyMe.Roles[0] != "owner" {
		t.Fatalf("company roles = %v", companyMe.Roles)
	}

	// 平台账号（admin_user.tenant_id=0）。
	if _, err = db.Model("admin_user").Data(g.Map{
		"tenant_id":     0,
		"username":      "ops",
		"password_hash": mustHash(t, "opspass12"),
		"name":          "运营",
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed platform admin: %v", err)
	}
	response, env = request(t, base, "a", http.MethodPost, "/platform/v1/auth/login", "",
		map[string]string{"username": "ops", "password": "opspass12", "totp_code": "123456"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("platform login status=%d env=%+v", response.StatusCode, env)
	}
	platformLogin := decodeData[authapi.LoginResult](t, env)
	if platformLogin.Scope != "platform" {
		t.Fatalf("platform scope = %q", platformLogin.Scope)
	}
	response, env = request(t, base, "a", http.MethodPost, "/platform/v1/auth/login", "",
		map[string]string{"username": "OPS", "password": "opspass12", "totp_code": "123456"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("platform login uppercase status=%d env=%+v", response.StatusCode, env)
	}
	response, env = request(t, base, "a", http.MethodGet, "/platform/v1/auth/me", platformLogin.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("platform me status=%d env=%+v", response.StatusCode, env)
	}
	platformMe := decodeData[authapi.MeResult](t, env)
	if len(platformMe.Roles) != 1 || platformMe.Roles[0] != "platform_admin" {
		t.Fatalf("platform me = %+v", platformMe)
	}

	// 跨端 token 不能访问别的端。
	response, _ = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", adminLogin.AccessToken, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("admin token on C me status=%d, want 403", response.StatusCode)
	}
}

func TestPasswordResetInvalidatesOldToken(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000013", "pass1234", "重置用户")
	login := loginUser(t, base, "a", "13800000013", "pass1234")

	response, _ := request(t, base, "a", http.MethodPost, "/api/v1/auth/sms-code", "",
		map[string]string{"mobile": "13800000013", "scene": "reset"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("send reset code status=%d", response.StatusCode)
	}

	response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/password/reset", "",
		map[string]string{"mobile": "13800000013", "sms_code": "123456", "new_password": "newpass99"})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("reset status=%d", response.StatusCode)
	}

	// 旧 access token 的 ver 落后，被 guard 拒绝。
	response, _ = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", login.AccessToken, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old token after reset status=%d, want 401", response.StatusCode)
	}

	// 旧密码 401，新密码可登录。
	response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": "13800000013", "password": "pass1234"})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password status=%d, want 401", response.StatusCode)
	}
	fresh := loginUser(t, base, "a", "13800000013", "newpass99")
	response, _ = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", fresh.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("me after re-login status=%d, want 200", response.StatusCode)
	}
}

func TestCompanyAuthLifecycle(t *testing.T) {
	base, db := setup(t)

	response, env := request(t, base, "a", http.MethodPost, "/company/v1/auth/register", "",
		map[string]string{
			"mobile": "13700000030", "sms_code": "123456", "password": "company123",
			"company_name": "Beta 科技", "contact_name": "赵六",
		})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("company register status=%d env=%+v", response.StatusCode, env)
	}
	login := decodeData[authapi.LoginResult](t, env)

	// 未提交时 status=unsubmitted。
	response, env = request(t, base, "a", http.MethodGet, "/company/v1/company-auth", login.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get company auth status=%d env=%+v", response.StatusCode, env)
	}
	if info := decodeData[authapi.CompanyAuthInfo](t, env); info.Status != "unsubmitted" || info.LicenseNo != nil {
		t.Fatalf("initial company auth = %+v", info)
	}

	body := map[string]any{
		"license_no":              "91310115MA1K2XXXXX",
		"license_image_file_id":   201,
		"legal_person":            "李四",
		"company_type":            "limited",
		"registered_capital_cent": 100000000,
		"established_on":          "2018-06-01",
		"contact_name":            "王五",
		"contact_mobile":          "13800000000",
	}
	response, env = request(t, base, "a", http.MethodPut, "/company/v1/company-auth", login.AccessToken, body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("submit company auth status=%d env=%+v", response.StatusCode, env)
	}
	submitted := decodeData[authapi.CompanyAuthInfo](t, env)
	if submitted.Status != "pending_review" || submitted.LicenseNo == nil || *submitted.LicenseNo != body["license_no"] {
		t.Fatalf("submitted company auth = %+v", submitted)
	}

	// 审核中重复提交 409。
	response, env = request(t, base, "a", http.MethodPut, "/company/v1/company-auth", login.AccessToken, body)
	if response.StatusCode != http.StatusConflict || env.Code != consts.CodeConflict {
		t.Fatalf("pending resubmit status=%d env=%+v", response.StatusCode, env)
	}

	// 模拟后台驳回后允许重提，且清空审核备注。
	if _, err := db.Model("company_auth").Data(g.Map{
		"status":       "rejected",
		"audit_remark": "材料不清晰",
		"audited_by":   99,
		"audited_at":   time.Now(),
		"updated_at":   time.Now(),
	}).Where("tenant_id", 1).Where("company_id", 1).Update(); err != nil {
		t.Fatalf("mark rejected: %v", err)
	}
	response, env = request(t, base, "a", http.MethodPut, "/company/v1/company-auth", login.AccessToken, body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("resubmit after reject status=%d env=%+v", response.StatusCode, env)
	}
	after := decodeData[authapi.CompanyAuthInfo](t, env)
	if after.Status != "pending_review" || after.Remark != nil {
		t.Fatalf("after resubmit = %+v", after)
	}

	// 参数非法 422。
	bad := map[string]any{"license_no": "short", "license_image_file_id": 0, "legal_person": "李", "contact_name": "王", "contact_mobile": "123"}
	response, env = request(t, base, "a", http.MethodPut, "/company/v1/company-auth", login.AccessToken, bad)
	if response.StatusCode != http.StatusUnprocessableEntity || env.Code != consts.CodeUnprocessable {
		t.Fatalf("invalid submit status=%d env=%+v", response.StatusCode, env)
	}

	// C 端 token 无企业认证权限。
	seedUser(t, db, 1, "13800000031", "pass1234", "普通用户")
	cLogin := loginUser(t, base, "a", "13800000031", "pass1234")
	response, _ = request(t, base, "a", http.MethodGet, "/company/v1/company-auth", cLogin.AccessToken, nil)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("app token on company auth status=%d, want 403", response.StatusCode)
	}
}

func TestUpdateProfileRequiresAuthAndValidates(t *testing.T) {
	base, db := setup(t)

	// 未登录 401。
	response, env := request(t, base, "a", http.MethodPut, "/api/v1/profile", "",
		map[string]any{"nickname": "张三", "gender": "male", "job_status": "looking"})
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("anonymous profile status=%d env=%+v", response.StatusCode, env)
	}

	seedUser(t, db, 1, "13800000040", "userpass1", "资料用户")
	login := loginUser(t, base, "a", "13800000040", "userpass1")

	bad := map[string]any{
		"nickname":   "",
		"avatar_url": "not-a-url",
		"gender":     "unknown",
		"birthday":   "1996/04/18",
		"city":       map[string]any{"code": "1", "name": ""},
		"email":      "not-an-email",
		"job_status": "busy",
	}
	response, env = request(t, base, "a", http.MethodPut, "/api/v1/profile", login.AccessToken, bad)
	if response.StatusCode != http.StatusUnprocessableEntity || env.Code != consts.CodeUnprocessable {
		t.Fatalf("invalid profile status=%d env=%+v", response.StatusCode, env)
	}
	validation := decodeData[authapi.ValidationData](t, env)
	if len(validation.Errors) < 6 {
		t.Fatalf("validation errors = %+v, want at least 6", validation.Errors)
	}
}

func TestUpdateProfilePersistsAndClears(t *testing.T) {
	base, db := setup(t)
	userID := seedUser(t, db, 1, "13800000041", "userpass1", "资料用户")
	login := loginUser(t, base, "a", "13800000041", "userpass1")

	body := map[string]any{
		"nickname":   "张三",
		"avatar_url": "https://cdn.example.com/avatar/37.png",
		"gender":     "male",
		"birthday":   "1996-04-18",
		"city":       map[string]any{"code": "310100", "name": "上海", "province_code": "310000"},
		"email":      "zhangsan@example.com",
		"job_status": "looking",
	}
	response, env := request(t, base, "a", http.MethodPut, "/api/v1/profile", login.AccessToken, body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update profile status=%d env=%+v", response.StatusCode, env)
	}
	profile := decodeData[authapi.Profile](t, env)
	if profile.ID != userID || profile.Nickname != "张三" || profile.Gender != "male" || profile.JobStatus != "looking" {
		t.Fatalf("profile = %+v", profile)
	}
	if profile.AvatarURL == nil || *profile.AvatarURL != body["avatar_url"] {
		t.Fatalf("avatar = %v", profile.AvatarURL)
	}
	if profile.Birthday == nil || *profile.Birthday != "1996-04-18" {
		t.Fatalf("birthday = %v", profile.Birthday)
	}
	if profile.City == nil || profile.City.Code != "310100" || profile.City.Name != "上海" {
		t.Fatalf("city = %+v", profile.City)
	}
	if profile.Email == nil || *profile.Email != "zhangsan@example.com" {
		t.Fatalf("email = %v", profile.Email)
	}
	if profile.MobileMasked != "138****0041" || profile.UpdatedAt == "" {
		t.Fatalf("profile tail = %+v", profile)
	}

	// user 表落点。
	var userRow struct {
		Nickname string  `orm:"nickname"`
		Avatar   string  `orm:"avatar"`
		Gender   string  `orm:"gender"`
		Email    *string `orm:"email"`
	}
	if err := db.Model("user").Where("id", userID).Scan(&userRow); err != nil {
		t.Fatalf("scan user: %v", err)
	}
	if userRow.Nickname != "张三" || userRow.Avatar != "https://cdn.example.com/avatar/37.png" ||
		userRow.Gender != "male" || userRow.Email == nil || *userRow.Email != "zhangsan@example.com" {
		t.Fatalf("user row = %+v", userRow)
	}

	// resume 表落点。
	var resumeRow struct {
		CurrentCityCode string `orm:"current_city_code"`
		JobStatus       string `orm:"job_status"`
	}
	if err := db.Model("resume").Where("user_id", userID).Scan(&resumeRow); err != nil {
		t.Fatalf("scan resume: %v", err)
	}
	if resumeRow.CurrentCityCode != "310100" || resumeRow.JobStatus != "looking" {
		t.Fatalf("resume row = %+v", resumeRow)
	}
	birth, err := db.Model("resume").Where("user_id", userID).Fields("birth_date").Value()
	if err != nil || birth == nil || !strings.HasPrefix(birth.String(), "1996-04-18") {
		t.Fatalf("resume birth_date = %v err=%v", birth, err)
	}

	// 全量提交：未传字段视为清空。
	cleared := map[string]any{"nickname": "李四", "gender": "female", "job_status": "open"}
	response, env = request(t, base, "a", http.MethodPut, "/api/v1/profile", login.AccessToken, cleared)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("clear profile status=%d env=%+v", response.StatusCode, env)
	}
	clearedProfile := decodeData[authapi.Profile](t, env)
	if clearedProfile.AvatarURL != nil || clearedProfile.Birthday != nil || clearedProfile.City != nil || clearedProfile.Email != nil {
		t.Fatalf("cleared profile = %+v", clearedProfile)
	}
	if clearedProfile.Nickname != "李四" || clearedProfile.JobStatus != "open" {
		t.Fatalf("cleared profile = %+v", clearedProfile)
	}

	if err := db.Model("resume").Where("user_id", userID).Scan(&resumeRow); err != nil {
		t.Fatalf("scan resume after clear: %v", err)
	}
	if resumeRow.CurrentCityCode != "" || resumeRow.JobStatus != "open" {
		t.Fatalf("resume after clear = %+v", resumeRow)
	}
	birth, err = db.Model("resume").Where("user_id", userID).Fields("birth_date").Value()
	if err != nil || (birth != nil && !birth.IsNil() && birth.String() != "") {
		t.Fatalf("birth_date after clear = %v err=%v", birth, err)
	}
	avatar, _ := db.Model("user").Where("id", userID).Fields("avatar").Value()
	if avatar != nil && !avatar.IsNil() && avatar.String() != "" {
		t.Fatalf("avatar after clear = %v, want empty", avatar)
	}
	email, _ := db.Model("user").Where("id", userID).Fields("email").Value()
	if email != nil && !email.IsNil() && email.String() != "" {
		t.Fatalf("email after clear = %v, want null/empty", email)
	}
}

func TestChangePasswordRevokesRefreshKeepsAccess(t *testing.T) {
	base, db := setup(t)
	seedUser(t, db, 1, "13800000042", "userpass1", "改密用户")

	// 未登录 401。
	response, env := request(t, base, "a", http.MethodPut, "/api/v1/profile/password", "",
		map[string]string{"old_password": "", "new_password": "newpass123"})
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("anonymous password status=%d env=%+v", response.StatusCode, env)
	}

	loginA := loginUser(t, base, "a", "13800000042", "userpass1")
	loginB := loginUser(t, base, "a", "13800000042", "userpass1")

	// 新密码强度不足 422。
	response, env = request(t, base, "a", http.MethodPut, "/api/v1/profile/password", loginA.AccessToken,
		map[string]string{"old_password": "userpass1", "new_password": "short"})
	if response.StatusCode != http.StatusUnprocessableEntity || env.Code != consts.CodeUnprocessable {
		t.Fatalf("weak password status=%d env=%+v", response.StatusCode, env)
	}
	response, env = request(t, base, "a", http.MethodPut, "/api/v1/profile/password", loginA.AccessToken,
		map[string]string{"old_password": "userpass1", "new_password": "abcdefghij"})
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("password without digit status=%d env=%+v", response.StatusCode, env)
	}

	// 原密码错误 401。
	response, _ = request(t, base, "a", http.MethodPut, "/api/v1/profile/password", loginA.AccessToken,
		map[string]string{"old_password": "wrongpass1", "new_password": "newpass123"})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong old password status=%d, want 401", response.StatusCode)
	}

	// 改密成功 204。
	response, env = request(t, base, "a", http.MethodPut, "/api/v1/profile/password", loginA.AccessToken,
		map[string]string{"old_password": "userpass1", "new_password": "newpass123"})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("change password status=%d env=%+v", response.StatusCode, env)
	}

	// 当前 access 仍可用。
	response, _ = request(t, base, "a", http.MethodGet, "/api/v1/auth/me", loginA.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("current access after change status=%d, want 200", response.StatusCode)
	}

	// 两个会话的 refresh 全部失效。
	for _, refresh := range []string{loginA.RefreshToken, loginB.RefreshToken} {
		response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/refresh", "",
			map[string]string{"refresh_token": refresh})
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("refresh after change status=%d, want 401", response.StatusCode)
		}
	}

	// 旧密码不可登录，新密码可登录。
	response, _ = request(t, base, "a", http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"mobile": "13800000042", "password": "userpass1"})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password login status=%d, want 401", response.StatusCode)
	}
	loginUser(t, base, "a", "13800000042", "newpass123")
}

func TestChangePasswordFirstTimeForWechatUser(t *testing.T) {
	base, _ := setup(t)

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "wx-code", "phone_code": "phone-code"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wechat login status=%d env=%+v", response.StatusCode, env)
	}
	login := decodeData[authapi.LoginResult](t, env)

	// 微信账号初始无密码，old_password 传空字符串完成首次设置。
	response, _ = request(t, base, "a", http.MethodPut, "/api/v1/profile/password", login.AccessToken,
		map[string]string{"old_password": "", "new_password": "wxpass123"})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("first set password status=%d", response.StatusCode)
	}
	loginUser(t, base, "a", MockPhone, "wxpass123")
}

func TestAllAuthRoutesRegistered(t *testing.T) {
	server := g.Server("route-check-" + trace.New())
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.Group("/", func(group *ghttp.RouterGroup) {
		bootstrap.Build(group)
	})
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	want := []string{
		"POST /api/v1/auth/sms-code",
		"POST /api/v1/auth/login",
		"POST /api/v1/auth/register",
		"POST /api/v1/auth/wechat-login",
		"POST /api/v1/auth/password/reset",
		"POST /api/v1/auth/refresh",
		"POST /api/v1/auth/logout",
		"GET /api/v1/auth/me",
		"POST /admin/v1/auth/login",
		"POST /admin/v1/auth/refresh",
		"POST /admin/v1/auth/logout",
		"GET /admin/v1/auth/me",
		"POST /company/v1/auth/register",
		"POST /company/v1/auth/login",
		"POST /company/v1/auth/refresh",
		"POST /company/v1/auth/logout",
		"GET /company/v1/auth/me",
		"POST /platform/v1/auth/login",
		"POST /platform/v1/auth/refresh",
		"POST /platform/v1/auth/logout",
		"GET /platform/v1/auth/me",
		"PUT /api/v1/profile",
		"PUT /api/v1/profile/password",
		"GET /company/v1/company-auth",
		"PUT /company/v1/company-auth",
	}

	have := make(map[string]struct{})
	for _, route := range server.GetRoutes() {
		have[strings.ToUpper(route.Method)+" "+route.Route] = struct{}{}
	}
	for _, item := range want {
		if _, ok := have[item]; !ok {
			t.Errorf("route not registered: %s", item)
		}
	}
	if len(want) != 25 {
		t.Fatalf("expected 25 auth routes, list has %d", len(want))
	}
}

// findUserForTest 通过真实仓储读取，验证租户条件。
func findUserForTest(ctx context.Context, mobile string) (*userRow, error) {
	var row userRow
	err := tenantstore.Model(ctx, "user").
		Fields("id", "tenant_id", "mobile").
		Where("mobile", mobile).
		Scan(&row)
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

type userRow struct {
	ID       int64  `orm:"id"`
	TenantID int64  `orm:"tenant_id"`
	Mobile   string `orm:"mobile"`
}
