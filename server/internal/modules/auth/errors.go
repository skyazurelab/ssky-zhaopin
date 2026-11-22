package auth

import (
	"errors"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
	"recruit/server/internal/session"
)

// writeIssueFailure 统一处理签发/刷新链路的失败：
// 共享认证状态不可用时返回 503，其余内部错误保持 500，两者都不会签发 token。
func writeIssueFailure(r *ghttp.Request, err error, label, fallback string) {
	if errors.Is(err, session.ErrStateUnavailable) {
		g.Log().Errorf(r.Context(), "%s: auth state unavailable: %v", label, err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	g.Log().Errorf(r.Context(), "%s: %v", label, err)
	resp.Fail(r, consts.CodeInternal, fallback)
}
