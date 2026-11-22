package middleware

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	permissionrepo "recruit/server/internal/repository/permission"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

// Auth 校验 Bearer JWT：
//   - 匿名路由（AllowAnonymous 注册）不强制登录，但若带了合法 token 仍解析身份，
//     供首页、职位详情等做登录态增强；非法 token 在匿名路由上被忽略；
//   - 非匿名路由：token 解析失败、缺失必需 claims 一律 401；
//   - token 的 tid 必须等于 Tenant 中间件解析出的租户，否则 401，防止换 Header 越权；
//   - admin / platform token 携带权限指纹 `pver`，与当前角色权限不一致时 401，
//     角色权限变更后无需等 token 过期即可失效（未带指纹的存量 token 放行到过期）。
func Auth(r *ghttp.Request) {
	if IsAnonymous(r.Method, r.URL.Path) {
		attachOptionalPrincipal(r)
		r.Middleware.Next()
		return
	}

	raw := bearerToken(r.Header.Get("Authorization"))
	if raw == "" {
		resp.Fail(r, consts.CodeUnauthorized, "missing bearer token")
		return
	}

	principal, ok := parsePrincipal(r, raw)
	if !ok {
		resp.Fail(r, consts.CodeUnauthorized, "invalid token")
		return
	}
	// 代登录票据换来的会话只读：安全方法放行，任何写操作一律 403。
	if principal.Readonly && !isSafeMethod(r.Method) {
		resp.Fail(r, consts.CodeForbidden, "impersonation session is read-only")
		return
	}
	if principal.PermVer != 0 {
		current, err := currentPermissionVersion(r, principal)
		if err != nil {
			resp.Fail(r, consts.CodeInternal, "auth check failed")
			return
		}
		if current != principal.PermVer {
			resp.Fail(r, consts.CodeUnauthorized, "permissions changed, please login again")
			return
		}
	}
	r.SetCtx(authn.WithPrincipal(r.Context(), principal))
	r.Middleware.Next()
}

// attachOptionalPrincipal 在匿名路由上尽力解析身份；任何异常都静默忽略。
func attachOptionalPrincipal(r *ghttp.Request) {
	raw := bearerToken(r.Header.Get("Authorization"))
	if raw == "" {
		return
	}
	if principal, ok := parsePrincipal(r, raw); ok {
		r.SetCtx(authn.WithPrincipal(r.Context(), principal))
	}
}

// parsePrincipal 校验 token 与其租户上下文，成功后返回登录主体。
func parsePrincipal(r *ghttp.Request, raw string) (authn.Principal, bool) {
	claims, err := authn.Parse(raw, authn.Secret(r.Context()))
	if err != nil || strings.TrimSpace(claims.Scope) == "" {
		return authn.Principal{}, false
	}
	info, ok := tenantctx.From(r.Context())
	if !ok || info.ID <= 0 || claims.TenantID != info.ID {
		return authn.Principal{}, false
	}
	return authn.Principal{
		TenantID:      claims.TenantID,
		Subject:       claims.Subject,
		Scope:         claims.Scope,
		Ver:           claims.Ver,
		PermVer:       claims.PermVer,
		JTI:           claims.ID,
		ExpiresAt:     claims.ExpiresAt.Time,
		ActBy:         claims.ActBy,
		Impersonation: claims.Imp,
		Readonly:      claims.Readonly,
	}, true
}

// currentPermissionVersion 读取账号当前的角色权限指纹。
// 只有 admin / platform 的 token 会带 pver，其余端不会进入本函数。
func currentPermissionVersion(r *ghttp.Request, principal authn.Principal) (int64, error) {
	subject, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || subject <= 0 {
		return 0, errInvalidSubject
	}
	return permissionrepo.VersionForPrincipal(r.Context(), subject, principal.Scope == consts.ScopePlatform)
}

var errInvalidSubject = errors.New("invalid subject")

func bearerToken(header string) string {
	header = strings.TrimSpace(header)
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

// isSafeMethod 判断 HTTP 方法是否为只读安全方法。
func isSafeMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "GET", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}
