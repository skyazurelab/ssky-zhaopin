package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
	"recruit/server/internal/session"
)

// Session 在 Auth 之后校验登录态是否仍然有效：
//   - access token 的 jti 已登出吊销 -> 401；
//   - token 的 ver 与账号当前登录态版本不一致 -> 401（改密/重置/企业端版本变更）；
//   - 共享状态读取失败 -> 503，让客户端重试而不是误判成“已登出”。
//
// 该中间件挂在全局链路而不是 auth 模块内部，保证登出吊销和改密失效对
// 所有业务域同时生效，不依赖模块注册顺序与路由注册先后。
// 无 principal 的匿名请求直接放行。
func Session(r *ghttp.Request) {
	principal, ok := authn.PrincipalFrom(r.Context())
	if !ok {
		r.Middleware.Next()
		return
	}

	ctx := r.Context()
	store := session.Default()
	revoked, err := store.IsRevoked(ctx, principal.JTI)
	if err != nil {
		g.Log().Errorf(ctx, "read session revocation state: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	if revoked {
		resp.Fail(r, consts.CodeUnauthorized, "token revoked")
		return
	}

	current, err := currentTokenVersion(ctx, principal)
	if err != nil {
		g.Log().Errorf(ctx, "read session version: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	if current < 0 || principal.Ver != current {
		resp.Fail(r, consts.CodeUnauthorized, "token expired, please login again")
		return
	}

	r.Middleware.Next()
}

// currentTokenVersion 返回账号当前登录态版本。
// 企业端版本落在 company_user.token_version（支持跨实例立即生效），其余端使用 session.Store。
func currentTokenVersion(ctx context.Context, principal authn.Principal) (int, error) {
	if principal.Scope == consts.ScopeCompany {
		subject, err := sessionSubjectID(principal.Subject)
		if err != nil {
			return 0, err
		}
		account, err := authrepo.FindCompanyUserByID(ctx, subject)
		if err != nil {
			return 0, err
		}
		if account == nil {
			return -1, nil
		}
		return account.TokenVersion, nil
	}
	subject, err := sessionSubjectID(principal.Subject)
	if err != nil {
		return 0, err
	}
	return session.Default().Version(ctx, principal.Scope, subject)
}

func sessionSubjectID(subject string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(subject), 10, 64)
}
