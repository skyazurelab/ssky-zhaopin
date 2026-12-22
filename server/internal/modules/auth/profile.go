package auth

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/consts"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
)

var (
	emailPattern  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	letterPattern = regexp.MustCompile(`[A-Za-z]`)
	digitPattern  = regexp.MustCompile(`[0-9]`)
	cityPattern   = regexp.MustCompile(`^[0-9]{6}$`)
)

// updateProfile 全量更新 C 端资料。
//
// 字段落点：nickname / avatar / gender / email 写 user；
// birthday / city / job_status 写默认 resume（user 表没有对应列）。
func (h *handler) updateProfile(r *ghttp.Request) {
	principal, ok := requireScope(r, consts.ScopeApp)
	if !ok {
		return
	}
	var req authapi.ProfileUpdateRequest
	if !parseJSON(r, &req) {
		return
	}
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Gender = strings.TrimSpace(req.Gender)
	req.JobStatus = strings.TrimSpace(req.JobStatus)

	var errs fieldErrors
	errs.required("nickname", req.Nickname)
	if req.Nickname != "" {
		errs.minLen("nickname", req.Nickname, 1)
		errs.maxLen("nickname", req.Nickname, 20)
	}
	if !validGender(req.Gender) {
		errs.add("gender", "invalid_enum", "gender 只能是 male / female / undisclosed")
	}
	if !validJobStatus(req.JobStatus) {
		errs.add("job_status", "invalid_enum", "job_status 只能是 looking / open / not_looking")
	}

	avatar, avatarSet := optionalString(req.AvatarURL)
	if avatarSet && avatar != "" {
		if len(avatar) > 500 {
			errs.add("avatar_url", "too_long", "avatar_url 超出长度限制")
		} else if !validHTTPURL(avatar) {
			errs.add("avatar_url", "invalid_format", "avatar_url 必须是 http(s) 地址")
		}
	}

	birthday, birthdaySet := optionalString(req.Birthday)
	if birthdaySet && birthday != "" && !validDate(birthday) {
		errs.add("birthday", "invalid_format", "birthday 需为 YYYY-MM-DD")
	}

	var cityCode string
	if req.City != nil {
		req.City.Code = strings.TrimSpace(req.City.Code)
		req.City.Name = strings.TrimSpace(req.City.Name)
		cityCode = req.City.Code
		if !cityPattern.MatchString(cityCode) {
			errs.add("city.code", "invalid_format", "city.code 需为 6 位行政区划码")
		}
		if req.City.Name == "" {
			errs.add("city.name", "required", "city.name 不能为空")
		}
		if req.City.ProvinceCode != nil {
			province := strings.TrimSpace(*req.City.ProvinceCode)
			if province != "" && !cityPattern.MatchString(province) {
				errs.add("city.province_code", "invalid_format", "city.province_code 需为 6 位行政区划码")
			}
		}
	}

	email, emailSet := optionalString(req.Email)
	if emailSet && email != "" {
		if len(email) > 100 {
			errs.add("email", "too_long", "email 超出长度限制")
		} else if !emailPattern.MatchString(email) {
			errs.add("email", "invalid_format", "邮箱格式不正确")
		}
	}
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	userID := subjectID(principal)
	user, err := authrepo.FindUserByID(ctx, userID)
	if err != nil {
		g.Log().Errorf(ctx, "find user for profile: %v", err)
		resp.Fail(r, consts.CodeInternal, "update profile failed")
		return
	}
	if user == nil || user.Status != consts.AccountStatusActive {
		failUnauthorized(r, "account unavailable")
		return
	}

	now := time.Now().UTC()
	var emailValue any
	if emailSet && email != "" {
		emailValue = email
	}
	if err = authrepo.UpdateUser(ctx, user.ID, g.Map{
		"nickname":   req.Nickname,
		"avatar":     avatar,
		"gender":     req.Gender,
		"email":      emailValue,
		"updated_at": now,
	}); err != nil {
		g.Log().Errorf(ctx, "update user profile: %v", err)
		resp.Fail(r, consts.CodeInternal, "update profile failed")
		return
	}

	var birthValue any
	if birthdaySet && birthday != "" {
		birthValue = birthday
	}
	resumeID, err := authrepo.FindDefaultResumeID(ctx, user.ID)
	if err != nil {
		g.Log().Errorf(ctx, "find default resume: %v", err)
		resp.Fail(r, consts.CodeInternal, "update profile failed")
		return
	}
	resumeData := g.Map{
		"gender":            req.Gender,
		"birth_date":        birthValue,
		"current_city_code": cityCode,
		"job_status":        req.JobStatus,
		"updated_at":        now,
	}
	if resumeID > 0 {
		err = authrepo.UpdateResume(ctx, resumeID, resumeData)
	} else {
		resumeData["user_id"] = user.ID
		resumeData["title"] = "我的简历"
		resumeData["name"] = req.Nickname
		resumeData["mobile"] = user.Mobile
		resumeData["is_default"] = 1
		resumeData["status"] = "active"
		resumeData["is_public"] = 1
		_, err = authrepo.CreateDefaultResume(ctx, resumeData)
	}
	if err != nil {
		g.Log().Errorf(ctx, "save profile resume fields: %v", err)
		resp.Fail(r, consts.CodeInternal, "update profile failed")
		return
	}

	var avatarOut *string
	if avatarSet && avatar != "" {
		avatarOut = &avatar
	}
	var birthdayOut *string
	if birthdaySet && birthday != "" {
		birthdayOut = &birthday
	}
	var emailOut *string
	if emailSet && email != "" {
		emailOut = &email
	}

	resp.Success(r, authapi.Profile{
		ID:           user.ID,
		Nickname:     req.Nickname,
		AvatarURL:    avatarOut,
		Gender:       req.Gender,
		Birthday:     birthdayOut,
		City:         req.City,
		Email:        emailOut,
		JobStatus:    req.JobStatus,
		MobileMasked: maskMobile(user.Mobile),
		UpdatedAt:    formatTime(now),
	})
}

// changePassword 设置或修改密码。
//
// 成功后吊销该账号全部 refresh token；不提升 version，因此当前 access 仍然可用
// （契约只要求 refresh 失效，页面在 401 时再走 refresh 会得到 401 并重新登录）。
func (h *handler) changePassword(r *ghttp.Request) {
	principal, ok := requireScope(r, consts.ScopeApp)
	if !ok {
		return
	}
	var req authapi.PasswordChangeRequest
	if !parseJSON(r, &req) {
		return
	}

	var errs fieldErrors
	if len(req.OldPassword) > 64 {
		errs.add("old_password", "too_long", "old_password 超出长度限制")
	}
	errs.required("new_password", req.NewPassword)
	if req.NewPassword != "" {
		if len(req.NewPassword) < 8 {
			errs.add("new_password", "too_short", "新密码至少 8 位")
		}
		if len(req.NewPassword) > 32 {
			errs.add("new_password", "too_long", "新密码最多 32 位")
		}
		if !letterPattern.MatchString(req.NewPassword) || !digitPattern.MatchString(req.NewPassword) {
			errs.add("new_password", "invalid_format", "新密码需同时包含字母与数字")
		}
	}
	if flushValidation(r, errs) {
		return
	}

	ctx := r.Context()
	user, err := authrepo.FindUserByID(ctx, subjectID(principal))
	if err != nil {
		g.Log().Errorf(ctx, "find user for password change: %v", err)
		resp.Fail(r, consts.CodeInternal, "change password failed")
		return
	}
	if user == nil || user.Status != consts.AccountStatusActive {
		failUnauthorized(r, "account unavailable")
		return
	}

	if user.PasswordHash == "" {
		// 验证码/微信注册账号首次设置密码，old_password 必须为空。
		if req.OldPassword != "" {
			failUnauthorized(r, "原密码错误")
			return
		}
	} else if req.OldPassword == "" || !VerifyPassword(user.PasswordHash, req.OldPassword) {
		failUnauthorized(r, "原密码错误")
		return
	}

	hash, err := HashPassword(req.NewPassword)
	if err != nil {
		g.Log().Errorf(ctx, "hash new password: %v", err)
		resp.Fail(r, consts.CodeInternal, "change password failed")
		return
	}
	// 先失效 refresh 世代再写密码：即使写库失败，也只会要求重新登录，
	// 不会出现“密码已改但旧 refresh 仍能换发 token”的窗口。
	if err = h.tokens.RevokeSubjectRefresh(ctx, consts.ScopeApp, user.ID); err != nil {
		g.Log().Errorf(ctx, "revoke refresh tokens: %v", err)
		resp.Fail(r, consts.CodeInternal, "change password failed")
		return
	}
	if err = authrepo.UpdateUser(ctx, user.ID, g.Map{
		"password_hash": hash,
		"updated_at":    time.Now().UTC(),
	}); err != nil {
		g.Log().Errorf(ctx, "update password: %v", err)
		resp.Fail(r, consts.CodeInternal, "change password failed")
		return
	}
	h.throttle.Reset(ctx, "app", normalizeAccount(user.Mobile))
	resp.NoContent(r)
}

// optionalString 把 [string,null] 字段归一化：nil 表示清空，非 nil 返回去空格后的值。
func optionalString(value *string) (string, bool) {
	if value == nil {
		return "", false
	}
	return strings.TrimSpace(*value), true
}

func validGender(value string) bool {
	switch value {
	case "male", "female", "undisclosed":
		return true
	}
	return false
}

func validJobStatus(value string) bool {
	switch value {
	case "looking", "open", "not_looking":
		return true
	}
	return false
}

func validHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
