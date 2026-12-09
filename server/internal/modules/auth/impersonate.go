package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authrepo "recruit/server/internal/repository/auth"
	platformrepo "recruit/server/internal/repository/platform"
	tenantstore "recruit/server/internal/repository/tenant"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

const impersonationDBLayout = "2006-01-02 15:04:05"

// adminImpersonate 兑换平台签发的进入票据，得到租户后台只读会话。
func (h *handler) adminImpersonate(r *ghttp.Request) {
	h.impersonate(r, consts.ScopeAdmin)
}

// companyImpersonate 兑换平台签发的进入票据，得到企业端只读会话。
func (h *handler) companyImpersonate(r *ghttp.Request) {
	h.impersonate(r, consts.ScopeCompany)
}

func (h *handler) impersonate(r *ghttp.Request, scope string) {
	ticket := strings.TrimSpace(r.URL.Query().Get("ticket"))
	if ticket == "" && len(r.GetBody()) > 0 {
		var req authapi.ImpersonationRequest
		if !parseJSON(r, &req) {
			return
		}
		ticket = strings.TrimSpace(req.Ticket)
	}
	if ticket == "" {
		flushValidation(r, fieldErrors{{Field: "ticket", Code: "required", Message: "ticket 不能为空"}})
		return
	}

	ctx := r.Context()
	info, ok := tenantctx.From(ctx)
	if !ok || info.ID <= 0 {
		resp.Fail(r, consts.CodeNotFound, "票据不存在")
		return
	}
	if consts.TenantDisabled(info.Status) {
		resp.Fail(r, consts.CodeConflict, "租户已停用或归档，不能进入")
		return
	}

	row, err := platformrepo.GetImpersonationByTicket(ctx, ticket)
	if err != nil {
		g.Log().Errorf(ctx, "find impersonation ticket: %v", err)
		resp.Fail(r, consts.CodeInternal, "票据校验失败")
		return
	}
	// 票据按租户隔离：不属于当前租户的票据一律视为不存在，避免探测其它租户。
	if row == nil || row.TenantID != info.ID {
		resp.Fail(r, consts.CodeNotFound, "票据不存在")
		return
	}
	if row.Target != targetOf(scope) {
		resp.Fail(r, consts.CodeBadRequest, "票据用途与当前端点不匹配")
		return
	}
	if row.Status != "issued" {
		resp.Fail(r, consts.CodeConflict, "票据已使用、已吊销或已过期")
		return
	}
	if expiresAt, valid := parseImpersonationTime(row.ExpiresAt); !valid || !expiresAt.After(time.Now().UTC()) {
		if updateErr := platformrepo.UpdateImpersonation(ctx, row.ID, g.Map{
			"status":     "expired",
			"updated_at": time.Now().UTC().Format(impersonationDBLayout),
		}); updateErr != nil {
			g.Log().Warningf(ctx, "mark impersonation expired: %v", updateErr)
		}
		resp.Fail(r, consts.CodeConflict, "票据已过期")
		return
	}

	account, summary, ver, failure, targetErr := h.impersonationTarget(ctx, scope)
	if targetErr != nil {
		g.Log().Errorf(ctx, "resolve impersonation target: %v", targetErr)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	if failure != "" {
		resp.Fail(r, consts.CodeConflict, failure)
		return
	}

	now := time.Now().UTC()
	consumed, err := platformrepo.ConsumeImpersonation(ctx, row.ID, now.Format(impersonationDBLayout), 0)
	if err != nil {
		g.Log().Errorf(ctx, "consume impersonation ticket: %v", err)
		resp.Fail(r, consts.CodeInternal, "票据兑换失败")
		return
	}
	if !consumed {
		resp.Fail(r, consts.CodeConflict, "票据已使用、已吊销或已过期")
		return
	}

	permVer, err := permissionVersion(ctx, scope, account)
	if err != nil {
		g.Log().Errorf(ctx, "resolve impersonation permissions: %v", err)
		resp.Fail(r, consts.CodeInternal, "票据兑换失败")
		return
	}
	// 只读会话整体时效与 access token 相同（默认 2h）：refresh 仅用于页面重载，
	// 不会把会话延长到票据之外。
	deadline := time.Now().UTC().Add(accessTTL(ctx))
	pair, err := h.tokens.IssueImpersonation(ctx, scope, account, ver, permVer, row.PlatformAdminID, row.ID, deadline)
	if err != nil {
		g.Log().Errorf(ctx, "issue impersonation token: %v", err)
		resp.Fail(r, consts.CodeInternal, "票据兑换失败")
		return
	}

	h.auditImpersonation(r, row, account, scope)

	resp.Success(r, authapi.ImpersonationResult{
		AccessToken:     pair.Access,
		RefreshToken:    pair.Refresh,
		TokenType:       "Bearer",
		ExpiresIn:       pair.ExpiresIn,
		Scope:           contractScope(scope),
		Tenant:          tenantSummary(ctx),
		User:            summary,
		Readonly:        true,
		ImpersonationID: row.ID,
		TicketID:        row.TicketID,
		Operator: authapi.ImpersonationOperator{
			ID:   row.PlatformAdminID,
			Name: row.PlatformAdminName,
		},
		ExpiresAt: formatTime(pair.ExpiresAt),
	})
}

// impersonationTarget 选择代登录落地的账号，并返回其当前登录态版本。
func (h *handler) impersonationTarget(ctx context.Context, scope string) (int64, authapi.UserSummary, int, string, error) {
	switch scope {
	case consts.ScopeCompany:
		owner, err := authrepo.FindCompanyOwner(ctx)
		if err != nil {
			g.Log().Errorf(ctx, "find company owner: %v", err)
			return 0, authapi.UserSummary{}, 0, "企业账号查询失败", nil
		}
		if owner == nil {
			return 0, authapi.UserSummary{}, 0, "租户下没有可用的企业主账号", nil
		}
		company, err := authrepo.FindCompanyByID(ctx, owner.CompanyID)
		if err != nil {
			g.Log().Errorf(ctx, "find company for impersonation: %v", err)
			return 0, authapi.UserSummary{}, 0, "企业信息查询失败", nil
		}
		if !companyUsable(company) {
			return 0, authapi.UserSummary{}, 0, "企业已停用或注销", nil
		}
		summary := userSummary(owner.ID, nonEmpty(owner.Realname, owner.Username), "", owner.Mobile)
		return owner.ID, summary, owner.TokenVersion, "", nil

	default:
		admin, err := authrepo.FindTenantSuperAdmin(ctx)
		if err != nil {
			g.Log().Errorf(ctx, "find tenant super admin: %v", err)
			return 0, authapi.UserSummary{}, 0, "管理员账号查询失败", nil
		}
		if admin == nil {
			return 0, authapi.UserSummary{}, 0, "租户下没有可用的后台管理员", nil
		}
		ver, err := h.tokens.Version(ctx, consts.ScopeAdmin, admin.ID)
		if err != nil {
			return 0, authapi.UserSummary{}, 0, "", err
		}
		summary := userSummary(admin.ID, nonEmpty(admin.Name, admin.Username), admin.Avatar, admin.Phone)
		return admin.ID, summary, ver, "", nil
	}
}

// auditImpersonation 同时写平台侧与租户侧审计，任一侧失败只记日志不阻断进入。
func (h *handler) auditImpersonation(r *ghttp.Request, row *model.ImpersonationLog, account int64, scope string) {
	ctx := r.Context()
	ip := r.GetClientIp()
	userAgent := clipText(r.UserAgent(), 255)

	if detail, err := json.Marshal(map[string]any{
		"ticket_id": row.TicketID,
		"tenant_id": row.TenantID,
		"target":    row.Target,
		"scope":     scope,
		"account":   account,
	}); err == nil {
		if err = platformrepo.CreateAudit(ctx, g.Map{
			"operator_id":   row.PlatformAdminID,
			"operator_name": row.PlatformAdminName,
			"action":        "impersonation.use",
			"target_type":   "tenant",
			"target_id":     strconv.FormatInt(row.TenantID, 10),
			"detail_json":   string(detail),
			"ip":            ip,
			"user_agent":    userAgent,
		}); err != nil {
			g.Log().Warningf(ctx, "write platform impersonation audit: %v", err)
		}
	}

	summary := ""
	if detail, err := json.Marshal(map[string]any{
		"ticket_id":           row.TicketID,
		"impersonation_id":    row.ID,
		"platform_admin_id":   row.PlatformAdminID,
		"platform_admin_name": row.PlatformAdminName,
		"readonly":            true,
	}); err == nil {
		summary = string(detail)
	}
	if _, err := tenantstore.Create(ctx, "admin_operation_log", g.Map{
		"admin_id":        account,
		"admin_name":      row.PlatformAdminName,
		"permission_code": "platform.impersonate",
		"method":          "POST",
		"path":            r.URL.Path,
		"target_id":       row.TenantID,
		"summary":         clipText(summary, 500),
		"result":          "success",
		"http_code":       200,
		"ip":              ip,
		"duration_ms":     0,
	}); err != nil {
		g.Log().Warningf(ctx, "write tenant impersonation audit: %v", err)
	}
}

func targetOf(scope string) string {
	if scope == consts.ScopeCompany {
		return "company"
	}
	return "admin"
}

func parseImpersonationTime(value *string) (time.Time, bool) {
	if value == nil {
		return time.Time{}, false
	}
	raw := strings.TrimSpace(*value)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{impersonationDBLayout, time.RFC3339Nano, time.RFC3339} {
		if parsed, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

func clipText(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
