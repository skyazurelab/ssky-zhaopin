package auth

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
	"recruit/server/internal/totp"
)

// requirePlatformTOTP 判断是否拒绝未绑定二次验证的平台账号登录。
// 环境变量优先，便于测试与临时联调；其次读 auth.requirePlatformTotp。
func requirePlatformTOTP(ctx context.Context) bool {
	if raw := strings.TrimSpace(os.Getenv("RECRUIT_AUTH_REQUIRE_PLATFORM_TOTP")); raw != "" {
		if value, err := strconv.ParseBool(raw); err == nil {
			return value
		}
	}
	value, err := g.Cfg().Get(ctx, "auth.requirePlatformTotp", false)
	if err != nil || value == nil || value.IsNil() {
		return false
	}
	return value.Bool()
}

// verifyPlatformTOTP 在密码校验通过后执行二次验证，返回 false 表示已写响应。
func (h *handler) verifyPlatformTOTP(r *ghttp.Request, admin *model.AdminUser, account, code string) bool {
	ctx := r.Context()
	enrolled := admin.TotpEnabled == 1 && admin.TotpSecret != ""
	if !enrolled {
		if !requirePlatformTOTP(ctx) {
			return true
		}
		g.Log().Warningf(ctx, "platform admin %d (%s) login rejected: TOTP not enrolled", admin.ID, admin.Username)
		resp.FailData(r, consts.CodeUnauthorized, "平台账号未绑定二次验证，请联系运维绑定",
			g.Map{"totp_enrollment_required": true})
		return false
	}

	code = strings.TrimSpace(code)
	if code == "" {
		resp.FailData(r, consts.CodeUnauthorized, "请输入二次验证码", g.Map{"totp_required": true})
		return false
	}

	step, ok, err := totp.Validate(admin.TotpSecret, code, time.Now().UTC(), 1)
	if err != nil {
		// 密钥损坏或格式异常时失败关闭，不能退化为仅密码登录。
		g.Log().Errorf(ctx, "validate platform totp for admin %d: %v", admin.ID, err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return false
	}
	if !ok {
		h.rejectLogin(r, "platform", account, "二次验证码错误")
		return false
	}

	consumed, err := authrepo.ConsumePlatformTOTPStep(ctx, admin.ID, step)
	if err != nil {
		g.Log().Errorf(ctx, "consume platform totp step for admin %d: %v", admin.ID, err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return false
	}
	if !consumed {
		h.rejectLogin(r, "platform", account, "二次验证码已使用，请等待下一次刷新")
		return false
	}
	return true
}
