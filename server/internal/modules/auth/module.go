// Package auth 实现认证域：四个端的登录、刷新、登出、当前用户，
// 以及企业端认证材料的提交与查询。
//
// 路由通过 bootstrap.Register 自注册，cmd 只做空导入；
// 匿名路由与权限码在 init() 中声明，启动期即可校验配置。
package auth

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcache"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	permissionrepo "recruit/server/internal/repository/permission"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

// authCache 是认证域唯一的 gcache 实例：验证码、失败计数、refresh。
// 会话吊销与版本号在 session.Store，两者启动期由 cmd 切换到同一个共享缓存。
var authCache = cachex.Memory()

// SetCache 替换认证状态缓存，必须在 Register 之前调用（启动期）。
func SetCache(cache *gcache.Cache) {
	if cache != nil {
		authCache = cache
		liveWechatGateway = newLiveWechatGateway()
	}
}

func init() {
	// 匿名端点：登录、注册、验证码、刷新。
	anonymous := [][2]string{
		{"POST", "/api/v1/auth/sms-code"},
		{"POST", "/api/v1/auth/login"},
		{"POST", "/api/v1/auth/register"},
		{"POST", "/api/v1/auth/wechat-login"},
		{"POST", "/api/v1/auth/password/reset"},
		{"POST", "/api/v1/auth/refresh"},
		{"POST", "/admin/v1/auth/login"},
		{"POST", "/admin/v1/auth/impersonate"},
		{"POST", "/admin/v1/auth/refresh"},
		{"POST", "/company/v1/auth/register"},
		{"POST", "/company/v1/auth/login"},
		{"POST", "/company/v1/auth/impersonate"},
		{"POST", "/company/v1/auth/refresh"},
		{"POST", "/platform/v1/auth/login"},
		{"POST", "/platform/v1/auth/refresh"},
	}
	for _, item := range anonymous {
		middleware.AllowAnonymous(item[0], item[1])
	}

	// 企业认证提交绑定权限码；GET 仅要求已认证。
	middleware.BindPermission("PUT", "/company/v1/company-auth", consts.PermCompanyAuthSubmit)

	bootstrap.Register("auth", Register)
}

// Register 绑定 21 个认证端点、2 个 C 端资料端点与 2 个企业认证端点。
//
// guard 挂在根路由组上，对本模块之后绑定的所有路由生效：
// 认证模块自身的受保护端点，以及后续模块（如职位域）在此之后注册的路由，
// 都会校验 jti 吊销与登录态版本。无 principal 的匿名端点直接放行。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	// C 端
	r.POST("/api/v1/auth/sms-code", h.sendSmsCode)
	r.POST("/api/v1/auth/login", h.apiLogin)
	r.POST("/api/v1/auth/register", h.apiRegister)
	r.POST("/api/v1/auth/wechat-login", h.wechatLogin)
	r.POST("/api/v1/auth/password/reset", h.resetPassword)
	r.POST("/api/v1/auth/refresh", h.apiRefresh)
	r.POST("/api/v1/auth/logout", h.apiLogout)
	r.GET("/api/v1/auth/me", h.apiMe)

	// 租户后台
	r.POST("/admin/v1/auth/login", h.adminLogin)
	r.POST("/admin/v1/auth/impersonate", h.adminImpersonate)
	r.POST("/admin/v1/auth/refresh", h.adminRefresh)
	r.POST("/admin/v1/auth/logout", h.adminLogout)
	r.GET("/admin/v1/auth/me", h.adminMe)

	// 企业端
	r.POST("/company/v1/auth/register", h.companyRegister)
	r.POST("/company/v1/auth/login", h.companyLogin)
	r.POST("/company/v1/auth/impersonate", h.companyImpersonate)
	r.POST("/company/v1/auth/refresh", h.companyRefresh)
	r.POST("/company/v1/auth/logout", h.companyLogout)
	r.GET("/company/v1/auth/me", h.companyMe)

	// 平台后台
	r.POST("/platform/v1/auth/login", h.platformLogin)
	r.POST("/platform/v1/auth/refresh", h.platformRefresh)
	r.POST("/platform/v1/auth/logout", h.platformLogout)
	r.GET("/platform/v1/auth/me", h.platformMe)

	// C 端资料
	r.PUT("/api/v1/profile", h.updateProfile)
	r.PUT("/api/v1/profile/password", h.changePassword)

	// 企业认证材料
	r.GET("/company/v1/company-auth", h.getCompanyAuth)
	r.PUT("/company/v1/company-auth", h.submitCompanyAuth)
}

type handler struct {
	tokens   *tokenStore
	sms      *smsService
	throttle *loginThrottle
}

func newHandler() *handler {
	return &handler{
		tokens:   newTokenStore(authCache, session.Default()),
		sms:      newSmsService(authCache),
		throttle: newLoginThrottle(authCache),
	}
}

// permissionVersion 返回角色权限指纹；只有 admin / platform 有角色权限，其余端固定为 0。
func permissionVersion(ctx context.Context, scope string, subject int64) (int64, error) {
	switch scope {
	case consts.ScopeAdmin:
		return permissionrepo.VersionForPrincipal(ctx, subject, false)
	case consts.ScopePlatform:
		return permissionrepo.VersionForPrincipal(ctx, subject, true)
	default:
		return 0, nil
	}
}

// issue 签发 token 并组装契约 LoginResult。
func (h *handler) issue(ctx context.Context, scope string, subject int64, ver int, user authapi.UserSummary) (*authapi.LoginResult, error) {
	permVer, err := permissionVersion(ctx, scope, subject)
	if err != nil {
		return nil, err
	}
	pair, err := h.tokens.IssuePair(ctx, scope, subject, ver, permVer)
	if err != nil {
		return nil, err
	}
	return &authapi.LoginResult{
		AccessToken:  pair.Access,
		RefreshToken: pair.Refresh,
		TokenType:    "Bearer",
		ExpiresIn:    pair.ExpiresIn,
		Scope:        contractScope(scope),
		Tenant:       tenantSummary(ctx),
		User:         user,
	}, nil
}

func tenantSummary(ctx context.Context) authapi.TenantSummary {
	info, _ := tenantctx.From(ctx)
	return authapi.TenantSummary{ID: info.ID, Code: info.Code, Name: info.Name}
}

func userSummary(id int64, nickname, avatar, mobile string) authapi.UserSummary {
	if nickname == "" {
		nickname = "用户" + last4(mobile)
	}
	return authapi.UserSummary{
		ID:           id,
		Nickname:     nickname,
		AvatarURL:    avatar,
		MobileMasked: maskMobile(mobile),
	}
}

func last4(value string) string {
	if len(value) <= 4 {
		return value
	}
	return value[len(value)-4:]
}
