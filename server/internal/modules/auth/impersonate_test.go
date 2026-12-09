package auth

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	tenantstore "recruit/server/internal/repository/tenant"
	"recruit/server/internal/session"
	"recruit/server/internal/testkit/dbtest"
)

const (
	ticketAdmin    = "imp_11111111111111111111111111111111"
	ticketExpired  = "imp_22222222222222222222222222222222"
	ticketMismatch = "imp_33333333333333333333333333333333"
	ticketCross    = "imp_44444444444444444444444444444444"
	ticketCompany  = "imp_55555555555555555555555555555555"
)

func setupImpersonation(t *testing.T) (string, gdb.DB) {
	t.Helper()
	db := newTestDB(t)
	statements := []string{
		`CREATE TABLE platform_impersonation_log (
			id TEXT PRIMARY KEY,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			tenant_name TEXT NOT NULL DEFAULT '',
			platform_admin_id INTEGER NOT NULL DEFAULT 0,
			platform_admin_name TEXT NOT NULL DEFAULT '',
			ticket_id TEXT NOT NULL DEFAULT '',
			scope TEXT NOT NULL DEFAULT '',
			target TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'issued',
			reason TEXT NOT NULL DEFAULT '',
			started_at TEXT NOT NULL DEFAULT '',
			expires_at TEXT NULL,
			ended_at TEXT NULL,
			duration_sec INTEGER NOT NULL DEFAULT 0,
			ip TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE UNIQUE INDEX uk_impersonation_ticket ON platform_impersonation_log(ticket_id)`,
		`CREATE TABLE platform_audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			operator_id INTEGER NOT NULL DEFAULT 0,
			operator_name TEXT NOT NULL DEFAULT '',
			action TEXT NOT NULL DEFAULT '',
			target_type TEXT NOT NULL DEFAULT '',
			target_id TEXT NOT NULL DEFAULT '',
			detail_json TEXT NULL,
			ip TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE admin_operation_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			admin_id INTEGER NOT NULL DEFAULT 0,
			admin_name TEXT NOT NULL DEFAULT '',
			permission_code TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL DEFAULT '',
			path TEXT NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			summary TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL DEFAULT '',
			http_code INTEGER NOT NULL DEFAULT 0,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	ctx := context.Background()
	dbtest.ApplySchema(t, db, statements...)
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantstore.SetDBProvider(nil) })
	if err := authCache.Clear(ctx); err != nil {
		t.Fatalf("clear auth cache: %v", err)
	}
	if err := session.Default().Clear(ctx); err != nil {
		t.Fatalf("clear session state: %v", err)
	}
	return startServer(t), db
}

func seedTenantAdmin(t *testing.T, db gdb.DB, tenantID int64) int64 {
	t.Helper()
	roleID, err := db.Model("admin_role").Data(g.Map{
		"tenant_id":       tenantID,
		"name":            "超级管理员",
		"code":            "tenant_admin",
		"is_system":       1,
		"permission_json": `["*"]`,
		"status":          "enabled",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed admin role: %v", err)
	}
	adminID, err := db.Model("admin_user").Data(g.Map{
		"tenant_id":     tenantID,
		"username":      "admin",
		"password_hash": "x",
		"name":          "租户管理员",
		"role_id":       roleID,
		"status":        "active",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	return adminID
}

func seedCompanyOwner(t *testing.T, db gdb.DB, tenantID int64) int64 {
	t.Helper()
	companyID, err := db.Model("company").Data(g.Map{
		"tenant_id":  tenantID,
		"status":     "active",
		"name":       "星辰科技",
		"short_name": "星辰",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed company: %v", err)
	}
	ownerID, err := db.Model("company_user").Data(g.Map{
		"tenant_id":     tenantID,
		"company_id":    companyID,
		"username":      "owner",
		"mobile":        "13800000001",
		"password_hash": "x",
		"realname":      "企业主",
		"is_owner":      1,
		"status":        "active",
		"token_version": 0,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed company owner: %v", err)
	}
	return ownerID
}

func impersonationID(ticket string) string {
	id := "log_" + ticket
	if len(id) > 26 {
		return id[:26]
	}
	for len(id) < 26 {
		id += "0"
	}
	return id
}

func seedTicket(t *testing.T, db gdb.DB, ticket string, tenantID int64, target, status string, expires time.Time) {
	t.Helper()
	_, err := db.Model("platform_impersonation_log").Data(g.Map{
		"id":                  impersonationID(ticket),
		"tenant_id":           tenantID,
		"tenant_name":         "租户",
		"platform_admin_id":   9001,
		"platform_admin_name": "平台运营",
		"ticket_id":           ticket,
		"scope":               "readonly",
		"target":              target,
		"status":              status,
		"reason":              "测试进入",
		"started_at":          time.Now().UTC().Format(impersonationDBLayout),
		"expires_at":          expires.UTC().Format(impersonationDBLayout),
		"ip":                  "203.0.113.10",
		"user_agent":          "test",
	}).Insert()
	if err != nil {
		t.Fatalf("seed ticket: %v", err)
	}
}

func TestAdminImpersonateConsumesTicket(t *testing.T) {
	base, db := setupImpersonation(t)
	adminID := seedTenantAdmin(t, db, 1)
	seedTicket(t, db, ticketAdmin, 1, "admin", "issued", time.Now().Add(5*time.Minute))

	response, env := request(t, base, "a", http.MethodPost, "/admin/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketAdmin})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("impersonate status = %d, env=%+v", response.StatusCode, env)
	}
	result := decodeData[authapi.ImpersonationResult](t, env)
	if result.AccessToken == "" || result.TokenType != "Bearer" || result.ExpiresIn <= 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if !result.Readonly || result.Scope != "tenant_admin" {
		t.Fatalf("readonly/scope = %v/%s", result.Readonly, result.Scope)
	}
	if result.Tenant.ID != 1 || result.Tenant.Code != "a" {
		t.Fatalf("tenant = %+v", result.Tenant)
	}
	if result.Operator.ID != 9001 || result.Operator.Name != "平台运营" {
		t.Fatalf("operator = %+v", result.Operator)
	}
	if result.ImpersonationID != impersonationID(ticketAdmin) || result.TicketID != ticketAdmin {
		t.Fatalf("ticket echo = %+v", result)
	}

	claims, err := authn.Parse(result.AccessToken, []byte(testSecret))
	if err != nil {
		t.Fatalf("parse impersonation token: %v", err)
	}
	if claims.TenantID != 1 || claims.Subject != strconv.FormatInt(adminID, 10) {
		t.Fatalf("claims subject = %+v", claims)
	}
	if claims.ActBy != 9001 || claims.Imp != impersonationID(ticketAdmin) || !claims.Readonly {
		t.Fatalf("claims impersonation = act_by:%d imp:%s readonly:%v", claims.ActBy, claims.Imp, claims.Readonly)
	}

	row, err := db.Model("platform_impersonation_log").Where("ticket_id", ticketAdmin).One()
	if err != nil {
		t.Fatalf("reload ticket: %v", err)
	}
	if row["status"].String() != "used" || row["ended_at"].String() == "" {
		t.Fatalf("ticket status = %s ended_at=%s", row["status"].String(), row["ended_at"].String())
	}

	// 票据进入后可以读 /me，但写操作必须 403。
	meResp, meEnv := request(t, base, "a", http.MethodGet, "/admin/v1/auth/me", result.AccessToken, nil)
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d, env=%+v", meResp.StatusCode, meEnv)
	}
	me := decodeData[authapi.MeResult](t, meEnv)
	if len(me.Roles) != 1 || me.Roles[0] != "tenant_admin" {
		t.Fatalf("me roles = %+v", me.Roles)
	}

	logoutResp, logoutEnv := request(t, base, "a", http.MethodPost, "/admin/v1/auth/logout", result.AccessToken,
		map[string]string{"refresh_token": ""})
	if logoutResp.StatusCode != http.StatusForbidden || logoutEnv.Code != consts.CodeForbidden {
		t.Fatalf("readonly write status = %d env=%+v", logoutResp.StatusCode, logoutEnv)
	}

	// 同一票据二次兑换必须 409。
	reuseResp, reuseEnv := request(t, base, "a", http.MethodPost, "/admin/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketAdmin})
	if reuseResp.StatusCode != http.StatusConflict || reuseEnv.Code != consts.CodeConflict {
		t.Fatalf("reuse status = %d env=%+v", reuseResp.StatusCode, reuseEnv)
	}

	auditCount, err := db.Model("platform_audit_log").Where("action", "impersonation.use").Count()
	if err != nil || auditCount != 1 {
		t.Fatalf("platform audit count = %d err=%v", auditCount, err)
	}
	tenantAudit, err := db.Model("admin_operation_log").Where("permission_code", "platform.impersonate").Count()
	if err != nil || tenantAudit != 1 {
		t.Fatalf("tenant audit count = %d err=%v", tenantAudit, err)
	}
}

func TestImpersonationRefreshKeepsReadonly(t *testing.T) {
	base, db := setupImpersonation(t)
	seedTenantAdmin(t, db, 1)
	seedTicket(t, db, ticketAdmin, 1, "admin", "issued", time.Now().Add(5*time.Minute))

	_, env := request(t, base, "a", http.MethodPost, "/admin/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketAdmin})
	result := decodeData[authapi.ImpersonationResult](t, env)
	if result.RefreshToken == "" {
		t.Fatalf("impersonation should issue refresh token: %+v", result)
	}

	response, refreshEnv := request(t, base, "a", http.MethodPost, "/admin/v1/auth/refresh", "",
		map[string]string{"refresh_token": result.RefreshToken})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("refresh status = %d env=%+v", response.StatusCode, refreshEnv)
	}
	refreshed := decodeData[authapi.RefreshResult](t, refreshEnv)
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" || !refreshed.Readonly {
		t.Fatalf("unexpected refresh result: %+v", refreshed)
	}
	if refreshed.RefreshToken == result.RefreshToken {
		t.Fatalf("refresh token should rotate")
	}
	if refreshed.ImpersonationID != result.ImpersonationID || refreshed.ExpiresAt == "" {
		t.Fatalf("impersonation echo = %+v", refreshed)
	}
	claims, err := authn.Parse(refreshed.AccessToken, []byte(testSecret))
	if err != nil {
		t.Fatalf("parse refreshed token: %v", err)
	}
	if !claims.Readonly || claims.ActBy != 9001 || claims.Imp != result.ImpersonationID {
		t.Fatalf("refreshed claims lost impersonation = %+v", claims)
	}

	replay, _ := request(t, base, "a", http.MethodPost, "/admin/v1/auth/refresh", "",
		map[string]string{"refresh_token": result.RefreshToken})
	if replay.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed refresh should be 401, got %d", replay.StatusCode)
	}

	write, _ := request(t, base, "a", http.MethodPost, "/admin/v1/auth/logout", refreshed.AccessToken,
		map[string]string{"refresh_token": ""})
	if write.StatusCode != http.StatusForbidden {
		t.Fatalf("readonly write should be 403, got %d", write.StatusCode)
	}

	if _, err := db.Model("platform_impersonation_log").Data(g.Map{
		"status":     "revoked",
		"updated_at": time.Now().UTC().Format(impersonationDBLayout),
	}).
		Where("id", result.ImpersonationID).Update(); err != nil {
		t.Fatalf("revoke impersonation: %v", err)
	}
	revoked, _ := request(t, base, "a", http.MethodPost, "/admin/v1/auth/refresh", "",
		map[string]string{"refresh_token": refreshed.RefreshToken})
	if revoked.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked impersonation refresh should be 401, got %d", revoked.StatusCode)
	}
}

func TestAdminImpersonateViaQueryAndExpired(t *testing.T) {
	base, db := setupImpersonation(t)
	seedTenantAdmin(t, db, 1)
	seedTicket(t, db, ticketExpired, 1, "admin", "issued", time.Now().Add(-time.Minute))

	response, env := request(t, base, "a", http.MethodPost,
		"/admin/v1/auth/impersonate?ticket="+ticketExpired, "", nil)
	if response.StatusCode != http.StatusConflict || env.Code != consts.CodeConflict {
		t.Fatalf("expired status = %d env=%+v", response.StatusCode, env)
	}
	row, err := db.Model("platform_impersonation_log").Where("ticket_id", ticketExpired).One()
	if err != nil {
		t.Fatalf("reload expired ticket: %v", err)
	}
	if row["status"].String() != "expired" {
		t.Fatalf("expired ticket status = %s", row["status"].String())
	}
}

func TestAdminImpersonateTargetMismatchAndCrossTenant(t *testing.T) {
	base, db := setupImpersonation(t)
	seedTenantAdmin(t, db, 1)
	seedTicket(t, db, ticketMismatch, 1, "company", "issued", time.Now().Add(5*time.Minute))
	seedTicket(t, db, ticketCross, 2, "admin", "issued", time.Now().Add(5*time.Minute))

	mismatch, mismatchEnv := request(t, base, "a", http.MethodPost, "/admin/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketMismatch})
	if mismatch.StatusCode != http.StatusBadRequest || mismatchEnv.Code != consts.CodeBadRequest {
		t.Fatalf("mismatch status = %d env=%+v", mismatch.StatusCode, mismatchEnv)
	}

	cross, crossEnv := request(t, base, "a", http.MethodPost, "/admin/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketCross})
	if cross.StatusCode != http.StatusNotFound || crossEnv.Code != consts.CodeNotFound {
		t.Fatalf("cross tenant status = %d env=%+v", cross.StatusCode, crossEnv)
	}
}

func TestCompanyImpersonateReturnsReadonlyOwner(t *testing.T) {
	base, db := setupImpersonation(t)
	ownerID := seedCompanyOwner(t, db, 1)
	seedTicket(t, db, ticketCompany, 1, "company", "issued", time.Now().Add(5*time.Minute))

	response, env := request(t, base, "a", http.MethodPost, "/company/v1/auth/impersonate", "",
		map[string]string{"ticket": ticketCompany})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("company impersonate status = %d env=%+v", response.StatusCode, env)
	}
	result := decodeData[authapi.ImpersonationResult](t, env)
	if result.Scope != "company" || !result.Readonly || result.User.ID != ownerID {
		t.Fatalf("company result = %+v", result)
	}

	claims, err := authn.Parse(result.AccessToken, []byte(testSecret))
	if err != nil {
		t.Fatalf("parse company token: %v", err)
	}
	if claims.Scope != consts.ScopeCompany || !claims.Readonly || claims.ActBy != 9001 {
		t.Fatalf("company claims = %+v", claims)
	}

	writeResp, writeEnv := request(t, base, "a", http.MethodPost, "/company/v1/auth/logout", result.AccessToken, nil)
	if writeResp.StatusCode != http.StatusForbidden || writeEnv.Code != consts.CodeForbidden {
		t.Fatalf("company readonly write status = %d env=%+v", writeResp.StatusCode, writeEnv)
	}
}
