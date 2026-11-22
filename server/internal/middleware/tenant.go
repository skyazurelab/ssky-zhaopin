package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	"recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

// TenantResolver 解析租户来源，测试可替换。
type TenantResolver interface {
	ResolveHost(ctx context.Context, host string) (tenantctx.Info, bool, error)
	ResolveCode(ctx context.Context, code string) (tenantctx.Info, bool, error)
	ResolveID(ctx context.Context, id int64) (tenantctx.Info, bool, error)
}

type dbTenantResolver struct{}

func (dbTenantResolver) ResolveHost(ctx context.Context, host string) (tenantctx.Info, bool, error) {
	row, err := platform.FindTenantByHost(ctx, host)
	if err != nil || row == nil {
		return tenantctx.Info{}, false, err
	}
	return row.Info(), true, nil
}

func (dbTenantResolver) ResolveCode(ctx context.Context, code string) (tenantctx.Info, bool, error) {
	row, err := platform.FindTenantByCode(ctx, code)
	if err != nil || row == nil {
		return tenantctx.Info{}, false, err
	}
	return row.Info(), true, nil
}

func (dbTenantResolver) ResolveID(ctx context.Context, id int64) (tenantctx.Info, bool, error) {
	row, err := platform.FindTenantByID(ctx, id)
	if err != nil || row == nil {
		return tenantctx.Info{}, false, err
	}
	return row.Info(), true, nil
}

var tenantResolver TenantResolver = dbTenantResolver{}

// SetTenantResolver 仅用于测试注入，生产不要调用。
func SetTenantResolver(resolver TenantResolver) {
	if resolver == nil {
		tenantResolver = dbTenantResolver{}
		return
	}
	tenantResolver = resolver
}

// Tenant 解析租户优先级：Host -> tenant_domain.host > X-Tenant code > /t/{code}（仅 debug）> 默认租户。
// 解析结果写入上下文，后续 auth 中间件校验 token 的 tid 必须与之一致。
func Tenant(r *ghttp.Request) {
	if isOperationalPath(r.URL.Path) {
		// 健康检查不依赖数据库，固定使用默认租户上下文，保证进程存活探测可用。
		r.SetCtx(tenantctx.With(r.Context(), defaultTenantInfo()))
		r.Middleware.Next()
		return
	}

	ctx := r.Context()
	host := normalizeHost(r.Host)
	headerCode := strings.TrimSpace(r.Header.Get("X-Tenant"))

	var (
		info  tenantctx.Info
		found bool
		err   error
	)
	if host != "" {
		info, found, err = tenantResolver.ResolveHost(ctx, host)
	}
	if !found && err == nil && headerCode != "" {
		info, found, err = tenantResolver.ResolveCode(ctx, headerCode)
	}
	if !found && err == nil && debugPathEnabled(ctx) {
		if code := tenantCodeFromPath(r.URL.Path); code != "" {
			info, found, err = tenantResolver.ResolveCode(ctx, code)
		}
	}
	if !found && err == nil {
		info, found, err = tenantResolver.ResolveID(ctx, defaultTenantID(ctx))
	}

	if err != nil {
		g.Log().Errorf(ctx, "resolve tenant failed: %+v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "tenant resolution failed", nil)
		return
	}
	if !found {
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "tenant not found", nil)
		return
	}
	if consts.TenantDisabled(info.Status) {
		resp.Fail(r, consts.CodeForbidden, "tenant disabled")
		return
	}

	r.SetCtx(tenantctx.With(ctx, info))
	r.Middleware.Next()
}

func defaultTenantID(ctx context.Context) int64 {
	id := configInt64(ctx, "tenant.defaultId", consts.DefaultTenantID)
	if id <= 0 {
		return consts.DefaultTenantID
	}
	return id
}

func defaultTenantInfo() tenantctx.Info {
	return tenantctx.Info{ID: consts.DefaultTenantID, Code: "default", Name: "Default", Status: consts.TenantStatusActive}
}

func debugPathEnabled(ctx context.Context) bool {
	return configBool(ctx, "tenant.debugPath", false)
}

// configBool / configInt64 在缺少配置文件时返回默认值，避免中间件因配置缺失而 panic。
func configBool(ctx context.Context, key string, def bool) bool {
	value, err := g.Cfg().Get(ctx, key, def)
	if err != nil || value == nil || value.IsNil() {
		return def
	}
	return value.Bool()
}

func configInt64(ctx context.Context, key string, def int64) int64 {
	value, err := g.Cfg().Get(ctx, key, def)
	if err != nil || value == nil || value.IsNil() {
		return def
	}
	return value.Int64()
}

func isOperationalPath(path string) bool {
	return path == "/healthz" || path == "/readyz" || path == "/metrics"
}

// normalizeHost 统一小写、去端口、去尾部点。
func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if value, _, err := net.SplitHostPort(host); err == nil {
		host = value
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return host
}

// tenantCodeFromPath 从 /t/{code}/... 提取租户码，仅 debug 模式使用。
func tenantCodeFromPath(path string) string {
	parts := splitPath(path)
	if len(parts) < 2 || parts[0] != "t" {
		return ""
	}
	code := parts[1]
	if !validTenantCode(code) {
		return ""
	}
	return code
}

func validTenantCode(code string) bool {
	if len(code) < 3 || len(code) > 32 {
		return false
	}
	if code[0] < 'a' || code[0] > 'z' {
		return false
	}
	for i := 1; i < len(code); i++ {
		c := code[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			continue
		}
		return false
	}
	return true
}
