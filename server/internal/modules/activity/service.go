// Package activity 实现运营活动域：直播、红包与分销。
package activity

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	apiact "recruit/server/api/v1/activity"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var liveStatuses = map[string]bool{"scheduled": true, "live": true, "ended": true, "cancelled": true}

var packetStatuses = map[string]bool{"scheduled": true, "active": true, "ended": true, "disabled": true}

var commissionStatuses = map[string]bool{"pending": true, "settled": true, "cancelled": true}

var commissionScenes = map[string]bool{"invite_register": true, "invite_purchase": true, "activity": true}

// Service 是运营活动域的业务实现。
type Service struct{}

// NewService 构造服务。
func NewService() *Service { return &Service{} }

// requireApp 取 C 端用户 ID。
func requireApp(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	if principal.Scope != consts.ScopeApp {
		return 0, resp.NewError(consts.CodeForbidden, "仅求职者可用")
	}
	userID := subjectID(principal.Subject)
	if userID <= 0 {
		return 0, resp.NewError(consts.CodeUnauthorized, "invalid subject")
	}
	return userID, nil
}

// optionalUserID 返回登录用户 ID，匿名访问时为 0。
func optionalUserID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok || principal.Scope != consts.ScopeApp {
		return 0
	}
	return subjectID(principal.Subject)
}

func subjectID(subject string) int64 {
	subject = strings.TrimSpace(subject)
	if idx := strings.LastIndex(subject, ":"); idx >= 0 {
		subject = subject[idx+1:]
	}
	id, err := strconv.ParseInt(subject, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func parseInputTime(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("empty time")
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", value, cst); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02", value, cst); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	return "", fmt.Errorf("invalid time %q", value)
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, layout := range []string{dbTimeLayout, "2006-01-02T15:04:05Z07:00", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return parsed.In(cst).Format(time.RFC3339)
		}
	}
	return value
}

func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatDBTime(*value)
	return &formatted
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func maskName(name string) *string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return nil
	}
	masked := string(runes[0]) + "*"
	if len(runes) > 2 {
		masked += "*"
	}
	return &masked
}

func maskMobile(phone string) *string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return nil
	}
	masked := phone[:3] + "****" + phone[len(phone)-4:]
	return &masked
}

func errValidation(fields []apiact.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}

func statusIn(value string, allowed map[string]bool) bool {
	return allowed[value]
}

func normalizeStatuses(filter string, allowed []string) []string {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return allowed
	}
	for _, item := range allowed {
		if item == filter {
			return []string{filter}
		}
	}
	return []string{}
}

func formatSalary(minCent, maxCent int64) *string {
	const centPerK = 100000
	if minCent <= 0 && maxCent <= 0 {
		return nil
	}
	if maxCent <= 0 {
		text := strconv.FormatInt(minCent/centPerK, 10) + "K 起"
		return &text
	}
	if minCent <= 0 {
		text := strconv.FormatInt(maxCent/centPerK, 10) + "K 以内"
		return &text
	}
	text := strconv.FormatInt(minCent/centPerK, 10) + "-" + strconv.FormatInt(maxCent/centPerK, 10) + "K"
	return &text
}

func toJobRef(job model.Job, companyName, cityName string) apiact.LiveJobRef {
	return apiact.LiveJobRef{
		ID:          job.ID,
		Title:       job.Title,
		CompanyName: optionalString(companyName),
		CityName:    optionalString(cityName),
		SalaryText:  formatSalary(job.SalaryMinCent, job.SalaryMaxCent),
	}
}

func pageOf(page, pageSize int) (int, int) {
	return consts.NormalizePage(page, pageSize)
}

func repoTime(value string) string { return value }
