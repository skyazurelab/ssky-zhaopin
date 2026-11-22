package middleware

import (
	"context"
	"strings"
	"sync"

	"recruit/server/internal/consts"
)

// 路由规则注册表。
//
// 模块在自己的 init() 里调用 AllowAnonymous / BindPermission，不需要修改本包文件：
//
//	middleware.AllowAnonymous("GET", "/api/v1/job-posts")
//	middleware.BindPermission("POST", "/admin/v1/job-posts/:id/approve", consts.PermJobPostApprove)
//
// 路径模式支持 :param 匹配单段、* 匹配剩余段。
var (
	rulesMu          sync.RWMutex
	anonymousRoutes  = make(map[string]struct{})
	permissionRoutes = make(map[string]string)
)

func init() {
	// 健康检查与登录/回调类端点默认匿名。
	AllowAnonymous("GET", "/healthz")
	AllowAnonymous("GET", "/readyz")
	AllowAnonymous("GET", "/metrics")
	AllowAnonymous("POST", "/api/v1/auth/sms-code")
	AllowAnonymous("POST", "/api/v1/auth/login")
	AllowAnonymous("POST", "/api/v1/auth/wechat-login")
	AllowAnonymous("POST", "/api/v1/auth/refresh")
	AllowAnonymous("POST", "/company/v1/auth/login")
	AllowAnonymous("POST", "/platform/v1/auth/login")
	AllowAnonymous("GET", "/webhooks/wechat/message")
	AllowAnonymous("POST", "/webhooks/wechat/message")
	AllowAnonymous("GET", "/api/v1/job-posts")
	AllowAnonymous("GET", "/api/v1/job-posts/:id")
}

// AllowAnonymous 声明匿名可访问的路由。
func AllowAnonymous(method, pattern string) {
	key := routeKey(method, pattern)
	rulesMu.Lock()
	anonymousRoutes[key] = struct{}{}
	rulesMu.Unlock()
}

// BindPermission 声明路由所需权限码。权限码必须存在于 permissions.csv，否则 panic（启动期快速失败）。
func BindPermission(method, pattern, code string) {
	if !consts.IsKnownPermission(code) {
		panic("middleware: unknown permission code " + code + " for " + method + " " + pattern)
	}
	key := routeKey(method, pattern)
	rulesMu.Lock()
	permissionRoutes[key] = code
	rulesMu.Unlock()
}

// IsAnonymous 判断请求是否匿名可访问。
func IsAnonymous(method, path string) bool {
	rulesMu.RLock()
	defer rulesMu.RUnlock()
	for key := range anonymousRoutes {
		ruleMethod, pattern := splitRouteKey(key)
		if methodMatches(ruleMethod, method) && matchPath(pattern, path) {
			return true
		}
	}
	return false
}

// RequiredPermission 返回路由绑定的权限码；未绑定返回空串。
func RequiredPermission(method, path string) string {
	rulesMu.RLock()
	defer rulesMu.RUnlock()
	for key, code := range permissionRoutes {
		ruleMethod, pattern := splitRouteKey(key)
		if methodMatches(ruleMethod, method) && matchPath(pattern, path) {
			return code
		}
	}
	return ""
}

type permissionCodeKey struct{}

// WithPermissionCode 把命中的权限码写入上下文，供审计中间件记录。
func WithPermissionCode(ctx context.Context, code string) context.Context {
	return context.WithValue(ctx, permissionCodeKey{}, code)
}

// PermissionCode 读取当前请求命中的权限码。
func PermissionCode(ctx context.Context) string {
	code, _ := ctx.Value(permissionCodeKey{}).(string)
	return code
}

func routeKey(method, pattern string) string {
	return strings.ToUpper(method) + " " + pattern
}

func splitRouteKey(key string) (method, pattern string) {
	if index := strings.IndexByte(key, ' '); index >= 0 {
		return key[:index], key[index+1:]
	}
	return "", key
}

func methodMatches(ruleMethod, method string) bool {
	return ruleMethod == "" || ruleMethod == "*" || strings.EqualFold(ruleMethod, method)
}

func matchPath(pattern, path string) bool {
	patternParts := splitPath(pattern)
	pathParts := splitPath(path)
	for i, part := range patternParts {
		if part == "*" {
			return true
		}
		if i >= len(pathParts) {
			return false
		}
		if strings.HasPrefix(part, ":") {
			if pathParts[i] == "" {
				return false
			}
			continue
		}
		if part != pathParts[i] {
			return false
		}
	}
	return len(pathParts) == len(patternParts)
}

func splitPath(value string) []string {
	value = strings.Trim(value, "/")
	if value == "" {
		return nil
	}
	return strings.Split(value, "/")
}
