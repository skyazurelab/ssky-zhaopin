package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/consts"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
)

func (h *handler) sendSmsCode(r *ghttp.Request) {
	var req authapi.SmsCodeRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.Scene = strings.TrimSpace(req.Scene)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	errs.required("scene", req.Scene)
	if req.Scene != "" && req.Scene != "login" && req.Scene != "register" && req.Scene != "reset" {
		errs.add("scene", "invalid_enum", "scene 只能是 login / register / reset")
	}
	if flushValidation(r, errs) {
		return
	}

	expiresIn, err := h.sms.Send(r.Context(), req.Mobile, req.Scene)
	if err != nil {
		if tooMany, ok := err.(*tooManyError); ok {
			failTooMany(r, tooMany)
			return
		}
		g.Log().Errorf(r.Context(), "send sms code: %v", err)
		resp.Fail(r, consts.CodeInternal, "send sms code failed")
		return
	}
	resp.Success(r, authapi.SmsCodeResult{ExpiresIn: expiresIn})
}

func (h *handler) apiLogin(r *ghttp.Request) {
	var req authapi.MobileLoginRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.SmsCode = strings.TrimSpace(req.SmsCode)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	if req.Password == "" && req.SmsCode == "" {
		errs.add("password", "required", "password 与 sms_code 至少填写一个")
	}
	if req.Password != "" {
		errs.password("password", req.Password, 8, 64)
	}
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	account := normalizeAccount(req.Mobile)
	if retryAfter, locked := h.throttle.Locked(ctx, "app", account); locked {
		failTooMany(r, newTooMany(retryAfter))
		return
	}

	user, err := authrepo.FindUserByMobile(ctx, req.Mobile)
	if err != nil {
		g.Log().Errorf(ctx, "find user by mobile: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}
	if user == nil || user.Status != consts.AccountStatusActive {
		h.rejectLogin(r, "app", account, "账号或密码错误")
		return
	}

	if req.Password != "" {
		if !VerifyPassword(user.PasswordHash, req.Password) {
			h.rejectLogin(r, "app", account, "账号或密码错误")
			return
		}
	} else {
		if err = h.sms.Verify(ctx, req.Mobile, "login", req.SmsCode); err != nil {
			if tooMany, ok := err.(*tooManyError); ok {
				failTooMany(r, tooMany)
				return
			}
			h.rejectLogin(r, "app", account, "验证码错误或已过期")
			return
		}
	}

	h.throttle.Reset(ctx, "app", account)
	if err = authrepo.UpdateUser(ctx, user.ID, g.Map{"last_login_at": time.Now().UTC(), "updated_at": time.Now().UTC()}); err != nil {
		g.Log().Warningf(ctx, "touch user login: %v", err)
	}

	ver, err := h.tokens.Version(ctx, consts.ScopeApp, user.ID)
	if err != nil {
		g.Log().Errorf(ctx, "read app token version: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	result, err := h.issue(ctx, consts.ScopeApp, user.ID, ver, userSummary(user.ID, user.Nickname, user.Avatar, user.Mobile))
	if err != nil {
		writeIssueFailure(r, err, "issue app token", "login failed")
		return
	}
	resp.Success(r, result)
}

func (h *handler) apiRegister(r *ghttp.Request) {
	var req authapi.RegisterRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.SmsCode = strings.TrimSpace(req.SmsCode)
	req.Nickname = strings.TrimSpace(req.Nickname)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	errs.required("sms_code", req.SmsCode)
	errs.minLen("sms_code", req.SmsCode, 4)
	errs.maxLen("sms_code", req.SmsCode, 8)
	errs.required("password", req.Password)
	errs.password("password", req.Password, 8, 64)
	errs.maxLen("nickname", req.Nickname, 32)
	errs.maxLen("invite_code", req.InviteCode, 32)
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	if err := h.sms.Verify(ctx, req.Mobile, "register", req.SmsCode); err != nil {
		if tooMany, ok := err.(*tooManyError); ok {
			failTooMany(r, tooMany)
			return
		}
		resp.Fail(r, consts.CodeUnprocessable, "验证码错误或已过期")
		return
	}

	existing, err := authrepo.FindUserByMobile(ctx, req.Mobile)
	if err != nil {
		g.Log().Errorf(ctx, "find user before register: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}
	if existing != nil {
		resp.Fail(r, consts.CodeConflict, "该手机号已注册")
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		g.Log().Errorf(ctx, "hash password: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}

	// invite_code 本期只做格式校验：分销关系表不在 T2 范围内。
	userID, err := authrepo.CreateUser(ctx, g.Map{
		"mobile":        req.Mobile,
		"password_hash": hash,
		"nickname":      req.Nickname,
		"gender":        "undisclosed",
		"status":        consts.AccountStatusActive,
	})
	if err != nil {
		if isDuplicateError(err) {
			resp.Fail(r, consts.CodeConflict, "该手机号已注册")
			return
		}
		g.Log().Errorf(ctx, "create user: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}

	result, err := h.issue(ctx, consts.ScopeApp, userID, 0, userSummary(userID, req.Nickname, "", req.Mobile))
	if err != nil {
		writeIssueFailure(r, err, "issue token after register", "register failed")
		return
	}
	resp.Created(r, result, "")
}

func (h *handler) wechatLogin(r *ghttp.Request) {
	var req authapi.WechatLoginRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.PhoneCode = strings.TrimSpace(req.PhoneCode)

	var errs fieldErrors
	errs.required("code", req.Code)
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	gateway := wechatGatewayFor(ctx)
	var cfg WechatConfig
	if wechatLive(ctx) {
		resolved, resolveErr := wechatCredentials(ctx)
		if resolveErr != nil {
			writeWechatLoginError(r, resolveErr, "微信登录凭证无效", "微信登录暂不可用")
			return
		}
		cfg = resolved
	}
	openid, err := gateway.Code2Session(ctx, cfg, req.Code)
	if err != nil {
		writeWechatLoginError(r, err, "微信登录凭证无效", "微信登录暂不可用")
		return
	}

	user, err := authrepo.FindUserByOpenID(ctx, openid)
	if err != nil {
		g.Log().Errorf(ctx, "find user by openid: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}

	if user == nil {
		if req.PhoneCode == "" {
			resp.Fail(r, consts.CodeUnprocessable, "请先授权手机号完成注册")
			return
		}
		mobile, phoneErr := gateway.Code2Phone(ctx, cfg, req.PhoneCode)
		if phoneErr != nil {
			writeWechatLoginError(r, phoneErr, "手机号授权凭证无效", "手机号授权暂不可用")
			return
		}
		if !mobilePattern.MatchString(mobile) {
			resp.Fail(r, consts.CodeUnprocessable, "手机号授权凭证无效")
			return
		}

		existing, findErr := authrepo.FindUserByMobile(ctx, mobile)
		if findErr != nil {
			g.Log().Errorf(ctx, "find user by mobile: %v", findErr)
			resp.Fail(r, consts.CodeInternal, "login failed")
			return
		}
		if existing != nil {
			if existing.WechatOpenID != "" && existing.WechatOpenID != openid {
				resp.Fail(r, consts.CodeConflict, "该手机号已绑定其他微信")
				return
			}
			if existing.WechatOpenID == "" {
				if updateErr := authrepo.UpdateUser(ctx, existing.ID, g.Map{
					"wechat_openid": openid,
					"updated_at":    time.Now().UTC(),
				}); updateErr != nil {
					g.Log().Errorf(ctx, "bind wechat openid: %v", updateErr)
					resp.Fail(r, consts.CodeInternal, "login failed")
					return
				}
			}
			user = existing
		} else {
			userID, createErr := authrepo.CreateUser(ctx, g.Map{
				"mobile":        mobile,
				"password_hash": "",
				"nickname":      "微信用户" + last4(mobile),
				"gender":        "undisclosed",
				"wechat_openid": openid,
				"status":        consts.AccountStatusActive,
			})
			if createErr != nil {
				g.Log().Errorf(ctx, "create wechat user: %v", createErr)
				resp.Fail(r, consts.CodeInternal, "login failed")
				return
			}
			user, findErr = authrepo.FindUserByID(ctx, userID)
			if findErr != nil || user == nil {
				g.Log().Errorf(ctx, "reload wechat user: %v", findErr)
				resp.Fail(r, consts.CodeInternal, "login failed")
				return
			}
		}
	}

	if user.Status != consts.AccountStatusActive {
		failUnauthorized(r, "账号已停用")
		return
	}
	_ = authrepo.UpdateUser(ctx, user.ID, g.Map{"last_login_at": time.Now().UTC(), "updated_at": time.Now().UTC()})

	ver, err := h.tokens.Version(ctx, consts.ScopeApp, user.ID)
	if err != nil {
		g.Log().Errorf(ctx, "read app token version: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	result, err := h.issue(ctx, consts.ScopeApp, user.ID, ver, userSummary(user.ID, user.Nickname, user.Avatar, user.Mobile))
	if err != nil {
		writeIssueFailure(r, err, "issue wechat token", "login failed")
		return
	}
	resp.Success(r, result)
}

func (h *handler) resetPassword(r *ghttp.Request) {
	var req authapi.PasswordResetRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.SmsCode = strings.TrimSpace(req.SmsCode)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	errs.required("sms_code", req.SmsCode)
	errs.minLen("sms_code", req.SmsCode, 4)
	errs.maxLen("sms_code", req.SmsCode, 8)
	errs.required("new_password", req.NewPassword)
	errs.password("new_password", req.NewPassword, 8, 64)
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	if err := h.sms.Verify(ctx, req.Mobile, "reset", req.SmsCode); err != nil {
		if tooMany, ok := err.(*tooManyError); ok {
			failTooMany(r, tooMany)
			return
		}
		resp.Fail(r, consts.CodeUnprocessable, "验证码错误或已过期")
		return
	}

	// 不暴露手机号是否存在：未注册也返回 204。
	user, err := authrepo.FindUserByMobile(ctx, req.Mobile)
	if err != nil {
		g.Log().Errorf(ctx, "find user for reset: %v", err)
		resp.Fail(r, consts.CodeInternal, "reset password failed")
		return
	}
	if user == nil {
		resp.NoContent(r)
		return
	}

	hash, err := HashPassword(req.NewPassword)
	if err != nil {
		g.Log().Errorf(ctx, "hash new password: %v", err)
		resp.Fail(r, consts.CodeInternal, "reset password failed")
		return
	}
	// 先提升版本再写密码：即使写库失败，也只会让会话提前失效，
	// 不会出现“密码已改但旧 token 仍可用”的窗口。
	if _, err = h.tokens.BumpVersion(ctx, consts.ScopeApp, user.ID); err != nil {
		g.Log().Errorf(ctx, "bump token version on reset: %v", err)
		resp.Fail(r, consts.CodeInternal, "reset password failed")
		return
	}
	if err = authrepo.UpdateUser(ctx, user.ID, g.Map{
		"password_hash": hash,
		"updated_at":    time.Now().UTC(),
	}); err != nil {
		g.Log().Errorf(ctx, "update password: %v", err)
		resp.Fail(r, consts.CodeInternal, "reset password failed")
		return
	}
	h.throttle.Reset(ctx, "app", normalizeAccount(req.Mobile))
	resp.NoContent(r)
}

// rejectLogin 记录失败次数；达到阈值返回 429，否则统一 401，避免账号枚举。
func (h *handler) rejectLogin(r *ghttp.Request, surface, account, message string) {
	if retryAfter, locked := h.throttle.Fail(r.Context(), surface, account); locked {
		failTooMany(r, newTooMany(retryAfter))
		return
	}
	failUnauthorized(r, message)
}

func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "unique") || strings.Contains(text, "duplicate")
}
