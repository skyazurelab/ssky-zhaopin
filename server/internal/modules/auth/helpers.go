package auth

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

var mobilePattern = regexp.MustCompile(`^1[3-9][0-9]{9}$`)

type fieldErrors []authapi.ErrorItem

func (e *fieldErrors) add(field, code, message string) {
	*e = append(*e, authapi.ErrorItem{Field: field, Code: code, Message: message})
}

func (e *fieldErrors) required(field, value string) {
	if strings.TrimSpace(value) == "" {
		e.add(field, "required", field+" 不能为空")
	}
}

func (e *fieldErrors) maxLen(field, value string, max int) {
	if len([]rune(value)) > max {
		e.add(field, "too_long", field+" 超出长度限制")
	}
}

func (e *fieldErrors) minLen(field, value string, min int) {
	if len([]rune(value)) < min {
		e.add(field, "too_short", field+" 长度不足")
	}
}

func (e *fieldErrors) mobile(field, value string) {
	if value != "" && !mobilePattern.MatchString(value) {
		e.add(field, "invalid_format", "手机号格式不正确")
	}
}

func (e *fieldErrors) password(field, value string, min, max int) {
	if value == "" {
		return
	}
	if len(value) < min {
		e.add(field, "too_short", "密码至少 "+strconv.Itoa(min)+" 位")
	}
	if max > 0 && len(value) > max {
		e.add(field, "too_long", "密码最多 "+strconv.Itoa(max)+" 位")
	}
}

func (e fieldErrors) empty() bool { return len(e) == 0 }

// flushValidation 有错误时写 422 并返回 true。
func flushValidation(r *ghttp.Request, errs fieldErrors) bool {
	if errs.empty() {
		return false
	}
	resp.FailData(r, consts.CodeUnprocessable, "字段校验失败", authapi.ValidationData{Errors: errs})
	return true
}

// parseJSON 解析请求体；失败时已写响应并返回 false。
func parseJSON(r *ghttp.Request, out any) bool {
	body := r.GetBody()
	if len(body) == 0 {
		resp.Fail(r, consts.CodeBadRequest, "request body required")
		return false
	}
	if err := json.Unmarshal(body, out); err != nil {
		resp.Fail(r, consts.CodeBadRequest, "invalid json body")
		return false
	}
	return true
}

func failTooMany(r *ghttp.Request, err *tooManyError) {
	setRetryAfter(r.Response.Header(), err.RetryAfter)
	resp.FailData(r, consts.CodeTooMany, "请求过于频繁", map[string]int{"retry_after": err.RetryAfter})
}

func failUnauthorized(r *ghttp.Request, msg string) {
	resp.Fail(r, consts.CodeUnauthorized, msg)
}

// requireScope 校验 token scope 与当前端一致；不通过时已写响应。
func requireScope(r *ghttp.Request, want string) (authn.Principal, bool) {
	principal, ok := authn.PrincipalFrom(r.Context())
	if !ok {
		failUnauthorized(r, "unauthorized")
		return authn.Principal{}, false
	}
	if principal.Scope != want {
		resp.Fail(r, consts.CodeForbidden, "permission scope mismatch")
		return authn.Principal{}, false
	}
	return principal, true
}

func subjectID(principal authn.Principal) int64 {
	id, _ := strconv.ParseInt(principal.Subject, 10, 64)
	return id
}

// contractScope 把 JWT scope（permissions.csv 口径）映射为契约枚举。
func contractScope(scope string) string {
	switch scope {
	case consts.ScopeApp:
		return "user"
	case consts.ScopeAdmin:
		return "tenant_admin"
	default:
		return scope
	}
}

// maskMobile 对手机号脱敏：138****0000。
func maskMobile(mobile string) string {
	if len(mobile) < 7 {
		return mobile
	}
	return mobile[:3] + "****" + mobile[len(mobile)-4:]
}

func nonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

var cstZone = time.FixedZone("CST", 8*3600)

// formatTime 输出 RFC3339 带 +08:00 时区。
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(cstZone).Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	value := formatTime(*t)
	return &value
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// permissionsByScope 返回权限码表中某个端的全部权限码，按字典序排列。
func permissionsByScope(scope string) []string {
	result := make([]string, 0, 32)
	for code, itemScope := range consts.PermissionScopes {
		if itemScope == scope {
			result = append(result, code)
		}
	}
	sort.Strings(result)
	return result
}

// parsePermissionJSON 解析 admin_role.permission_json，逻辑统一收敛到 authn。
func parsePermissionJSON(raw *string) []string { return authn.ParsePermissionJSON(raw) }
