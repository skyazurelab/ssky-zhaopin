package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
)

func (h *handler) adminLogin(r *ghttp.Request) {
	var req authapi.AdminLoginRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)

	var errs fieldErrors
	errs.required("username", req.Username)
	errs.maxLen("username", req.Username, 64)
	errs.required("password", req.Password)
	errs.password("password", req.Password, 8, 64)
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	account := normalizeAccount(req.Username)
	if retryAfter, locked := h.throttle.Locked(ctx, "admin", account); locked {
		failTooMany(r, newTooMany(retryAfter))
		return
	}

	admin, err := authrepo.FindAdminByUsername(ctx, req.Username)
	if err != nil {
		g.Log().Errorf(ctx, "find admin: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}
	if admin == nil || admin.Status != consts.AccountStatusActive {
		h.rejectLogin(r, "admin", account, "账号或密码错误")
		return
	}
	if !VerifyPassword(admin.PasswordHash, req.Password) {
		h.rejectLogin(r, "admin", account, "账号或密码错误")
		return
	}

	h.throttle.Reset(ctx, "admin", account)
	if err = authrepo.TouchAdminLogin(ctx, admin.ID, r.GetClientIp(), time.Now()); err != nil {
		g.Log().Warningf(ctx, "touch admin login: %v", err)
	}

	ver, err := h.tokens.Version(ctx, consts.ScopeAdmin, admin.ID)
	if err != nil {
		g.Log().Errorf(ctx, "read admin token version: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	result, err := h.issue(ctx, consts.ScopeAdmin, admin.ID, ver,
		userSummary(admin.ID, nonEmpty(admin.Name, admin.Username), admin.Avatar, admin.Phone))
	if err != nil {
		writeIssueFailure(r, err, "issue admin token", "login failed")
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyLogin(r *ghttp.Request) {
	var req authapi.CompanyLoginRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	errs.required("password", req.Password)
	errs.password("password", req.Password, 8, 64)
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	account := normalizeAccount(req.Mobile)
	if retryAfter, locked := h.throttle.Locked(ctx, "company", account); locked {
		failTooMany(r, newTooMany(retryAfter))
		return
	}

	member, err := authrepo.FindCompanyUserByMobile(ctx, req.Mobile)
	if err != nil {
		g.Log().Errorf(ctx, "find company user: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}
	if member == nil || member.Status != consts.AccountStatusActive {
		h.rejectLogin(r, "company", account, "账号或密码错误")
		return
	}
	if !VerifyPassword(member.PasswordHash, req.Password) {
		h.rejectLogin(r, "company", account, "账号或密码错误")
		return
	}

	company, err := authrepo.FindCompanyByID(ctx, member.CompanyID)
	if err != nil {
		g.Log().Errorf(ctx, "find company: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}
	if !companyUsable(company) {
		failUnauthorized(r, "企业已停用或注销")
		return
	}

	h.throttle.Reset(ctx, "company", account)
	if err = authrepo.TouchCompanyUserLogin(ctx, member.ID, time.Now()); err != nil {
		g.Log().Warningf(ctx, "touch company login: %v", err)
	}

	result, err := h.issue(ctx, consts.ScopeCompany, member.ID, member.TokenVersion,
		userSummary(member.ID, nonEmpty(member.Realname, member.Username), "", member.Mobile))
	if err != nil {
		writeIssueFailure(r, err, "issue company token", "login failed")
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyRegister(r *ghttp.Request) {
	var req authapi.CompanyRegisterRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.SmsCode = strings.TrimSpace(req.SmsCode)
	req.CompanyName = strings.TrimSpace(req.CompanyName)
	req.ContactName = strings.TrimSpace(req.ContactName)

	var errs fieldErrors
	errs.required("mobile", req.Mobile)
	errs.mobile("mobile", req.Mobile)
	errs.required("sms_code", req.SmsCode)
	errs.minLen("sms_code", req.SmsCode, 4)
	errs.maxLen("sms_code", req.SmsCode, 8)
	errs.required("password", req.Password)
	errs.password("password", req.Password, 8, 64)
	errs.required("company_name", req.CompanyName)
	errs.maxLen("company_name", req.CompanyName, 100)
	errs.required("contact_name", req.ContactName)
	errs.maxLen("contact_name", req.ContactName, 32)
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

	existing, err := authrepo.FindCompanyUserByMobile(ctx, req.Mobile)
	if err != nil {
		g.Log().Errorf(ctx, "find company user before register: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}
	if existing != nil {
		resp.Fail(r, consts.CodeConflict, "该手机号已注册企业账号")
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		g.Log().Errorf(ctx, "hash company password: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}

	companyID, ownerID, err := authrepo.CreateCompanyWithOwner(ctx,
		g.Map{
			"status":        "pending_review",
			"owner_user_id": 0,
			"name":          req.CompanyName,
			"short_name":    req.CompanyName,
		},
		g.Map{
			"username":      req.Mobile,
			"mobile":        req.Mobile,
			"password_hash": hash,
			"realname":      req.ContactName,
			"is_owner":      1,
			"status":        consts.AccountStatusActive,
			"token_version": 0,
		},
	)
	if err != nil {
		if isDuplicateError(err) {
			resp.Fail(r, consts.CodeConflict, "该手机号已注册企业账号")
			return
		}
		g.Log().Errorf(ctx, "create company with owner: %v", err)
		resp.Fail(r, consts.CodeInternal, "register failed")
		return
	}
	g.Log().Infof(ctx, "company registered: company_id=%d owner_id=%d", companyID, ownerID)

	result, err := h.issue(ctx, consts.ScopeCompany, ownerID, 0,
		userSummary(ownerID, req.ContactName, "", req.Mobile))
	if err != nil {
		writeIssueFailure(r, err, "issue company token after register", "register failed")
		return
	}
	resp.Created(r, result, "")
}

func (h *handler) platformLogin(r *ghttp.Request) {
	var req authapi.PlatformLoginRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.TotpCode = strings.TrimSpace(req.TotpCode)

	var errs fieldErrors
	errs.required("username", req.Username)
	errs.maxLen("username", req.Username, 64)
	errs.required("password", req.Password)
	errs.password("password", req.Password, 8, 64)
	if req.TotpCode != "" && len(req.TotpCode) != 6 {
		errs.add("totp_code", "invalid_format", "totp_code 必须为 6 位")
	}
	if flushValidation(r, errs) {
		return
	}
	// TODO(T2+): 平台账号强制二次验证，待 platform_admin 表补齐 totp_secret 后做真实验签；
	// 当前 schema 无密钥列，仅校验格式。

	ctx := r.Context()
	account := normalizeAccount(req.Username)
	if retryAfter, locked := h.throttle.Locked(ctx, "platform", account); locked {
		failTooMany(r, newTooMany(retryAfter))
		return
	}

	admin, err := authrepo.FindPlatformAdminByUsername(ctx, req.Username)
	if err != nil {
		g.Log().Errorf(ctx, "find platform admin: %v", err)
		resp.Fail(r, consts.CodeInternal, "login failed")
		return
	}
	if admin == nil || admin.Status != consts.AccountStatusActive {
		h.rejectLogin(r, "platform", account, "账号或密码错误")
		return
	}
	if !VerifyPassword(admin.PasswordHash, req.Password) {
		h.rejectLogin(r, "platform", account, "账号或密码错误")
		return
	}

	h.throttle.Reset(ctx, "platform", account)
	if err = authrepo.TouchPlatformAdminLogin(ctx, admin.ID, r.GetClientIp(), time.Now()); err != nil {
		g.Log().Warningf(ctx, "touch platform admin login: %v", err)
	}

	ver, err := h.tokens.Version(ctx, consts.ScopePlatform, admin.ID)
	if err != nil {
		g.Log().Errorf(ctx, "read platform token version: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "auth state unavailable", nil)
		return
	}
	result, err := h.issue(ctx, consts.ScopePlatform, admin.ID, ver,
		userSummary(admin.ID, nonEmpty(admin.Name, admin.Username), admin.Avatar, admin.Phone))
	if err != nil {
		writeIssueFailure(r, err, "issue platform token", "login failed")
		return
	}
	resp.Success(r, result)
}

// companyUsable 判断企业是否仍可登录：停用与注销不可用。
func companyUsable(company *model.Company) bool {
	if company == nil {
		return false
	}
	return company.Status != "disabled" && company.Status != "closed"
}
