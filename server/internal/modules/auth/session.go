package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	authrepo "recruit/server/internal/repository/auth"
	platformrepo "recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

// sessionAccount 是刷新/me 所需的账号快照。
type sessionAccount struct {
	ID      int64
	Ver     int
	Status  string
	RoleID  int64
	IsOwner bool
	Summary authapi.UserSummary
}

// loadAccount 按端读取账号并返回当前登录态版本。
// 版本来源：企业端取 company_user.token_version，其余端取 gcache 中的版本号。
func (h *handler) loadAccount(ctx context.Context, scope string, id int64) (*sessionAccount, error) {
	switch scope {
	case consts.ScopeApp:
		user, err := authrepo.FindUserByID(ctx, id)
		if err != nil || user == nil {
			return nil, err
		}
		ver, err := h.tokens.Version(ctx, scope, id)
		if err != nil {
			return nil, err
		}
		return &sessionAccount{
			ID:      user.ID,
			Ver:     ver,
			Status:  user.Status,
			Summary: userSummary(user.ID, user.Nickname, user.Avatar, user.Mobile),
		}, nil

	case consts.ScopeAdmin:
		admin, err := authrepo.FindAdminByID(ctx, id)
		if err != nil || admin == nil {
			return nil, err
		}
		ver, err := h.tokens.Version(ctx, scope, id)
		if err != nil {
			return nil, err
		}
		return &sessionAccount{
			ID:      admin.ID,
			Ver:     ver,
			Status:  admin.Status,
			RoleID:  admin.RoleID,
			Summary: userSummary(admin.ID, nonEmpty(admin.Name, admin.Username), admin.Avatar, admin.Phone),
		}, nil

	case consts.ScopeCompany:
		account, err := authrepo.FindCompanyUserByID(ctx, id)
		if err != nil || account == nil {
			return nil, err
		}
		return &sessionAccount{
			ID:      account.ID,
			Ver:     account.TokenVersion,
			Status:  account.Status,
			IsOwner: account.IsOwner == 1,
			Summary: userSummary(account.ID, nonEmpty(account.Realname, account.Username), "", account.Mobile),
		}, nil

	case consts.ScopePlatform:
		admin, err := authrepo.FindPlatformAdminByID(ctx, id)
		if err != nil || admin == nil {
			return nil, err
		}
		ver, err := h.tokens.Version(ctx, scope, id)
		if err != nil {
			return nil, err
		}
		return &sessionAccount{
			ID:      admin.ID,
			Ver:     ver,
			Status:  admin.Status,
			Summary: userSummary(admin.ID, nonEmpty(admin.Name, admin.Username), admin.Avatar, admin.Phone),
		}, nil
	}
	return nil, nil
}

// refreshSession 是四个端共用的刷新逻辑：一次性消费 refresh token，重新签发 access + refresh。
func (h *handler) refreshSession(r *ghttp.Request, scope string) {
	var req authapi.RefreshRequest
	if !parseJSON(r, &req) {
		return
	}
	req.RefreshToken = strings.TrimSpace(req.RefreshToken)
	if req.RefreshToken == "" {
		var errs fieldErrors
		errs.required("refresh_token", req.RefreshToken)
		flushValidation(r, errs)
		return
	}

	ctx := r.Context()
	payload, err := h.tokens.Rotate(ctx, req.RefreshToken, scope)
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			failUnauthorized(r, "invalid refresh token")
			return
		}
		g.Log().Errorf(ctx, "rotate refresh token: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}

	account, err := h.loadAccount(ctx, scope, payload.Subject)
	if err != nil {
		writeIssueFailure(r, err, "load account on refresh", "refresh failed")
		return
	}
	if account == nil || account.Status != consts.AccountStatusActive || payload.Ver != account.Ver {
		failUnauthorized(r, "invalid refresh token")
		return
	}
	if payload.Readonly {
		h.refreshImpersonation(r, scope, payload, account)
		return
	}

	result, err := h.issue(ctx, scope, account.ID, account.Ver, account.Summary)
	if err != nil {
		writeIssueFailure(r, err, "issue token on refresh", "refresh failed")
		return
	}
	resp.Success(r, authapi.RefreshResult{LoginResult: *result})
}

// refreshImpersonation 轮换只读会话：沿用 readonly / act_by / imp 声明，
// 且新 access 与 refresh 都不超过原会话的 deadline。
func (h *handler) refreshImpersonation(r *ghttp.Request, scope string, payload *refreshPayload, account *sessionAccount) {
	ctx := r.Context()
	deadline := time.Unix(payload.Deadline, 0).UTC()
	if payload.ActBy <= 0 || payload.Imp == "" || payload.Deadline <= 0 || !deadline.After(time.Now().UTC()) {
		failUnauthorized(r, "invalid refresh token")
		return
	}
	row, err := platformrepo.GetImpersonation(ctx, payload.Imp)
	if err != nil {
		g.Log().Errorf(ctx, "load impersonation on refresh: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	if row == nil || row.TenantID != tenantctx.ID(ctx) || row.Status == "revoked" {
		failUnauthorized(r, "invalid refresh token")
		return
	}
	permVer, err := permissionVersion(ctx, scope, account.ID)
	if err != nil {
		g.Log().Errorf(ctx, "resolve impersonation permissions on refresh: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	pair, err := h.tokens.IssueImpersonation(ctx, scope, account.ID, account.Ver, permVer, payload.ActBy, payload.Imp, deadline)
	if err != nil {
		writeIssueFailure(r, err, "issue impersonation token on refresh", "refresh failed")
		return
	}
	resp.Success(r, authapi.RefreshResult{
		LoginResult: authapi.LoginResult{
			AccessToken:  pair.Access,
			RefreshToken: pair.Refresh,
			TokenType:    "Bearer",
			ExpiresIn:    pair.ExpiresIn,
			Scope:        contractScope(scope),
			Tenant:       tenantSummary(ctx),
			User:         account.Summary,
		},
		Readonly:        true,
		ImpersonationID: payload.Imp,
		ExpiresAt:       formatTime(deadline),
	})
}

// logoutSession 吊销当前 access 的 jti，并可选吊销请求体里的 refresh token。
func (h *handler) logoutSession(r *ghttp.Request, scope string) {
	principal, ok := requireScope(r, scope)
	if !ok {
		return
	}

	var req authapi.LogoutRequest
	if len(r.GetBody()) > 0 {
		if !parseJSON(r, &req) {
			return
		}
	}

	// 先吊销 refresh 再吊销 access：任一步失败都返回 503，客户端可带仍有效的 access 重试。
	if err := h.tokens.RevokeRefresh(r.Context(), req.RefreshToken); err != nil {
		g.Log().Errorf(r.Context(), "revoke refresh token on logout: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "logout failed", nil)
		return
	}
	if err := h.tokens.RevokeAccess(r.Context(), principal.JTI, principal.ExpiresAt); err != nil {
		g.Log().Errorf(r.Context(), "revoke access token on logout: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "logout failed", nil)
		return
	}
	h.throttle.Reset(r.Context(), surfaceOf(scope), principal.Subject)
	resp.NoContent(r)
}

// currentUser 组装 /me 的账号、租户、角色与权限。
func (h *handler) currentUser(r *ghttp.Request, scope string) {
	if _, ok := requireScope(r, scope); !ok {
		return
	}
	ctx := r.Context()
	principal, _ := authn.PrincipalFrom(ctx)
	account, err := h.loadAccount(ctx, scope, subjectID(principal))
	if err != nil {
		g.Log().Errorf(ctx, "load account for me: %v", err)
		resp.Fail(r, consts.CodeInternal, "load account failed")
		return
	}
	if account == nil || account.Status != consts.AccountStatusActive {
		failUnauthorized(r, "account unavailable")
		return
	}

	roles, permissions := h.rolesAndPermissions(ctx, scope, account)
	resp.Success(r, authapi.MeResult{
		User:        account.Summary,
		Tenant:      tenantSummary(ctx),
		Scope:       contractScope(scope),
		Roles:       roles,
		Permissions: permissions,
	})
}

func (h *handler) rolesAndPermissions(ctx context.Context, scope string, account *sessionAccount) ([]string, []string) {
	switch scope {
	case consts.ScopeApp:
		return []string{"user"}, []string{}

	case consts.ScopeAdmin:
		role, err := authrepo.FindAdminRoleByID(ctx, account.RoleID)
		if err != nil || role == nil {
			return []string{"tenant_admin"}, []string{}
		}
		code := nonEmpty(role.Code, "tenant_admin")
		return []string{code}, parsePermissionJSON(role.PermissionJSON)

	case consts.ScopeCompany:
		role := "member"
		if account.IsOwner {
			role = "owner"
		}
		return []string{role}, permissionsByScope(consts.ScopeCompany)

	case consts.ScopePlatform:
		return []string{"platform_admin"}, permissionsByScope(consts.ScopePlatform)
	}
	return []string{}, []string{}
}

// 以下 wrapper 让 21 个端点各自有明确的 handler 名称，便于路由表与审计排查。

func (h *handler) apiRefresh(r *ghttp.Request)     { h.refreshSession(r, consts.ScopeApp) }
func (h *handler) adminRefresh(r *ghttp.Request)   { h.refreshSession(r, consts.ScopeAdmin) }
func (h *handler) companyRefresh(r *ghttp.Request) { h.refreshSession(r, consts.ScopeCompany) }
func (h *handler) platformRefresh(r *ghttp.Request) {
	h.refreshSession(r, consts.ScopePlatform)
}

func (h *handler) apiLogout(r *ghttp.Request)     { h.logoutSession(r, consts.ScopeApp) }
func (h *handler) adminLogout(r *ghttp.Request)   { h.logoutSession(r, consts.ScopeAdmin) }
func (h *handler) companyLogout(r *ghttp.Request) { h.logoutSession(r, consts.ScopeCompany) }
func (h *handler) platformLogout(r *ghttp.Request) {
	h.logoutSession(r, consts.ScopePlatform)
}

func (h *handler) apiMe(r *ghttp.Request)     { h.currentUser(r, consts.ScopeApp) }
func (h *handler) adminMe(r *ghttp.Request)   { h.currentUser(r, consts.ScopeAdmin) }
func (h *handler) companyMe(r *ghttp.Request) { h.currentUser(r, consts.ScopeCompany) }
func (h *handler) platformMe(r *ghttp.Request) {
	h.currentUser(r, consts.ScopePlatform)
}

func surfaceOf(scope string) string {
	if scope == consts.ScopeApp {
		return "app"
	}
	return scope
}
