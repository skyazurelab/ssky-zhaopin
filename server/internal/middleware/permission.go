package middleware

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	permissionrepo "recruit/server/internal/repository/permission"
	resp "recruit/server/internal/response"
)

// PermissionResolver 解析当前操作人的权限码集合。
// resolved=false 表示角色未配置或已停用，调用方应按 fail closed 拒绝；err 非空同样拒绝。
type PermissionResolver func(ctx context.Context, principal authn.Principal) (codes []string, resolved bool, err error)

var (
	permissionResolverMu sync.RWMutex
	permissionResolver   PermissionResolver = defaultPermissionResolver
)

// SetPermissionResolver 注入权限解析器；传 nil 恢复默认的数据库实现。
// 测试用它避免连库。
func SetPermissionResolver(fn PermissionResolver) {
	permissionResolverMu.Lock()
	if fn == nil {
		permissionResolver = defaultPermissionResolver
	} else {
		permissionResolver = fn
	}
	permissionResolverMu.Unlock()
}

// Permission 校验路由绑定的权限码：
//   - 未绑定权限码直接放行；
//   - 未认证返回 401；
//   - 权限码必须存在于 permissions.csv，token scope 必须与权限码所属端一致；
//   - admin / platform 还需按 admin_role.permission_json 命中权限码或通配 "*"；
//   - company / app 保持只做 scope 比对。
func Permission(r *ghttp.Request) {
	code := RequiredPermission(r.Method, r.URL.Path)
	if code == "" {
		r.Middleware.Next()
		return
	}

	principal, ok := authn.PrincipalFrom(r.Context())
	if !ok {
		resp.Fail(r, consts.CodeUnauthorized, "unauthorized")
		return
	}
	if !consts.IsKnownPermission(code) {
		g.Log().Errorf(r.Context(), "route permission code %q is not declared in permissions.csv", code)
		resp.Fail(r, consts.CodeForbidden, "permission configuration invalid")
		return
	}
	if scope := consts.PermissionScope(code); scope != "" && principal.Scope != "" && principal.Scope != scope {
		resp.Fail(r, consts.CodeForbidden, "permission scope mismatch")
		return
	}

	switch principal.Scope {
	case consts.ScopeAdmin, consts.ScopePlatform:
		if !roleAllows(r.Context(), principal, code) {
			resp.Fail(r, consts.CodeForbidden, "permission denied")
			return
		}
	}

	ctx := WithPermissionCode(r.Context(), code)
	r.SetCtx(ctx)
	r.Middleware.Next()
}

// roleAllows 按角色权限码判定；任何解析异常都按拒绝处理并记录 Warning。
func roleAllows(ctx context.Context, principal authn.Principal, code string) bool {
	resolver := currentPermissionResolver()
	codes, resolved, err := resolver(ctx, principal)
	if err != nil {
		g.Log().Warningf(ctx, "resolve permission for %s subject %q: %v", principal.Scope, principal.Subject, err)
		return false
	}
	if !resolved {
		g.Log().Warningf(ctx, "role permission unresolved for %s subject %q", principal.Scope, principal.Subject)
		return false
	}
	for _, granted := range codes {
		if granted == "*" || granted == code {
			return true
		}
	}
	return false
}

func currentPermissionResolver() PermissionResolver {
	permissionResolverMu.RLock()
	defer permissionResolverMu.RUnlock()
	return permissionResolver
}

// defaultPermissionResolver 走 repository/permission 查询角色权限。
// 平台引导账号（role_id=0）没有角色配置入口，放行全部平台权限码并记录 Warning。
func defaultPermissionResolver(ctx context.Context, principal authn.Principal) ([]string, bool, error) {
	adminUserID, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || adminUserID <= 0 {
		return nil, false, fmt.Errorf("invalid admin subject %q", principal.Subject)
	}

	platform := principal.Scope == consts.ScopePlatform
	codes, resolved, err := permissionrepo.CodesForPrincipal(ctx, adminUserID, platform)
	if err != nil {
		return nil, false, err
	}
	if resolved || !platform {
		return codes, resolved, nil
	}

	bootstrap, err := permissionrepo.IsBootstrapRole(ctx, adminUserID)
	if err != nil {
		return nil, false, err
	}
	if !bootstrap {
		return nil, false, nil
	}
	g.Log().Warningf(ctx, "platform admin %d has role_id=0; granting all platform permissions", adminUserID)
	return []string{"*"}, true, nil
}
