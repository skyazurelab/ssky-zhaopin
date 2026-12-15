// Package jobseeker 实现后台求职者（C 端 user）管理。
package jobseeker

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	apijs "recruit/server/api/v1/jobseeker"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	repo "recruit/server/internal/repository/jobseeker"
	resp "recruit/server/internal/response"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

const (
	statusActive   = "active"
	statusDisabled = "disabled"
)

var (
	mobilePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)
	emailPattern  = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

// ListQuery 是列表查询参数。
type ListQuery struct {
	Keyword   string
	Status    string
	HasResume string
	Page      int
	PageSize  int
}

// Service 承载求职者管理的查询与状态变更。
type Service struct{}

// NewService 创建服务。
func NewService() *Service { return &Service{} }

// List 返回求职者分页。
func (s *Service) List(ctx context.Context, q ListQuery) (*apijs.Page, error) {
	if err := requireTenantAdmin(ctx); err != nil {
		return nil, err
	}
	if q.Status != "" && q.Status != statusActive && q.Status != statusDisabled {
		return nil, errValidation([]apijs.FieldError{{Field: "status", Code: "invalid", Message: "status 只能是 active 或 disabled"}})
	}
	var hasResume *bool
	switch strings.TrimSpace(q.HasResume) {
	case "":
	case "true", "1":
		value := true
		hasResume = &value
	case "false", "0":
		value := false
		hasResume = &value
	default:
		return nil, errValidation([]apijs.FieldError{{Field: "has_resume", Code: "invalid", Message: "has_resume 只能是 true 或 false"}})
	}

	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	tenantID := tenantctx.ID(ctx)
	rows, total, counts, err := repo.List(ctx, repo.Filter{
		Keyword:   strings.TrimSpace(q.Keyword),
		Status:    q.Status,
		HasResume: hasResume,
		Page:      page,
		PageSize:  pageSize,
		TenantID:  tenantID,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "求职者查询失败")
	}
	list := make([]apijs.JobSeeker, 0, len(rows))
	for i := range rows {
		list = append(list, toJobSeeker(rows[i]))
	}
	return &apijs.Page{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Counts: apijs.Counts{
			Total:      counts.Total,
			Active:     counts.Active,
			Disabled:   counts.Disabled,
			WithResume: counts.WithResume,
		},
	}, nil
}

// Detail 返回求职者详情与简历数量。
func (s *Service) Detail(ctx context.Context, id int64) (*apijs.Detail, error) {
	if err := requireTenantAdmin(ctx); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, errNotFound()
	}
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "求职者查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	count, err := repo.ResumeCount(ctx, id)
	if err != nil {
		count = 0
	}
	return &apijs.Detail{JobSeeker: toJobSeeker(*row), ResumeCount: count}, nil
}

// Update 修改求职者资料；部分更新，未传字段保持不变。
func (s *Service) Update(ctx context.Context, id int64, req apijs.UpdateRequest) (*apijs.JobSeeker, error) {
	if err := requireTenantAdmin(ctx); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, errNotFound()
	}

	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "求职者查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}

	data := map[string]any{}
	var fields []apijs.FieldError

	if req.Nickname != nil {
		nick := strings.TrimSpace(*req.Nickname)
		if n := utf8.RuneCountInString(nick); n < 2 || n > 40 {
			fields = append(fields, apijs.FieldError{Field: "nickname", Code: "out_of_range", Message: "nickname 需在 2 到 40 字之间"})
		} else {
			data["nickname"] = nick
		}
	}

	if req.Mobile != nil {
		mobile := strings.TrimSpace(*req.Mobile)
		if !mobilePattern.MatchString(mobile) {
			fields = append(fields, apijs.FieldError{Field: "mobile", Code: "invalid_format", Message: "mobile 需为 11 位手机号"})
		} else {
			data["mobile"] = mobile
		}
	}

	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if email != "" && !emailPattern.MatchString(email) {
			fields = append(fields, apijs.FieldError{Field: "email", Code: "invalid_format", Message: "email 格式不正确"})
		} else {
			data["email"] = email
		}
	}

	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	if len(data) > 0 {
		if err := repo.UpdateProfile(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "资料更新失败")
		}
	}

	updated, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "求职者查询失败")
	}
	if updated == nil {
		return nil, errNotFound()
	}
	out := toJobSeeker(*updated)
	return &out, nil
}

// SetStatus 封禁或解封求职者账号；封禁时 reason 必填并写日志、踢下线。
func (s *Service) SetStatus(ctx context.Context, id int64, req apijs.StatusRequest) (*apijs.JobSeeker, error) {
	principal, err := requireTenantAdminPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, errNotFound()
	}
	status := strings.TrimSpace(req.Status)
	if status != statusActive && status != statusDisabled {
		return nil, errValidation([]apijs.FieldError{{Field: "status", Code: "invalid", Message: "status 只能是 active 或 disabled"}})
	}

	reason := ""
	if req.Reason != nil {
		reason = strings.TrimSpace(*req.Reason)
	}
	if status == statusDisabled {
		if count := utf8.RuneCountInString(reason); count < 2 || count > 200 {
			return nil, errValidation([]apijs.FieldError{{Field: "reason", Code: "invalid", Message: "封禁时 reason 需为 2-200 个字符"}})
		}
	}

	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "求职者查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	oldStatus := row.Status
	if oldStatus == status {
		return nil, resp.NewError(consts.CodeConflict, "账号已是该状态")
	}

	tenantID := tenantctx.ID(ctx)
	// 封禁先注销会话再改状态：缓存故障时直接失败，避免出现“状态已禁用但 token 仍可用”。
	// enable 不需要踢下线，只有 disable 递增版本。
	if status == statusDisabled {
		if _, bumpErr := session.Default().BumpVersion(ctx, consts.ScopeApp, id); bumpErr != nil {
			g.Log().Errorf(ctx, "bump session version on disable user %d: %v", id, bumpErr)
			return nil, resp.NewError(consts.CodeInternal, "会话注销失败，请稍后重试")
		}
	}

	// 条件更新兜住并发：另一请求已抢先改成目标状态时这里影响 0 行，同样回 409。
	affected, err := repo.UpdateStatus(ctx, id, oldStatus, status)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "状态更新失败")
	}
	if affected == 0 {
		return nil, resp.NewError(consts.CodeConflict, "账号状态已被其他操作修改，请刷新后重试")
	}

	// 写状态变更日志供审计追溯。
	// 日志失败不回滚状态变更，但必须落到服务日志，否则封禁原因彻底丢失且无人知晓。
	if logErr := repo.LogStatusChange(ctx, tenantID, id, parseSubjectID(principal.Subject), oldStatus, status, reason); logErr != nil {
		g.Log().Errorf(ctx, "write user_status_log for user %d (%s -> %s): %v", id, oldStatus, status, logErr)
	}

	row.Status = status
	out := toJobSeeker(*row)
	return &out, nil
}

func requireTenantAdmin(ctx context.Context) error {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return resp.NewError(consts.CodeUnauthorized, "请先登录")
	}
	if principal.Scope != consts.ScopeAdmin {
		return resp.NewError(consts.CodeForbidden, "仅租户后台可访问")
	}
	return nil
}

func requireTenantAdminPrincipal(ctx context.Context) (authn.Principal, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return authn.Principal{}, resp.NewError(consts.CodeUnauthorized, "请先登录")
	}
	if principal.Scope != consts.ScopeAdmin {
		return authn.Principal{}, resp.NewError(consts.CodeForbidden, "仅租户后台可访问")
	}
	return principal, nil
}

func toJobSeeker(row repo.Row) apijs.JobSeeker {
	out := apijs.JobSeeker{
		ID:          row.ID,
		Mobile:      row.Mobile,
		Nickname:    row.Nickname,
		Gender:      row.Gender,
		Status:      row.Status,
		LastLoginAt: trimPtr(row.LastLoginAt),
		CreatedAt:   trimString(row.CreatedAt),
	}
	if avatar := trimString(row.Avatar); avatar != "" {
		out.Avatar = &avatar
	}
	out.Email = trimPtr(row.Email)
	out.ResumeID = row.ResumeID
	out.ResumeName = trimPtr(row.ResumeTitle)
	out.EducationLevel = row.EducationLevel
	out.JobStatus = row.JobStatus
	out.ExpectCityCode = row.ExpectCityCode
	out.ResumeStatus = row.ResumeStatus
	out.ResumeUpdatedAt = trimPtr(row.ResumeUpdatedAt)
	if row.WorkYears != nil {
		years := gconv.Int(*row.WorkYears)
		out.WorkYears = &years
	}
	return out
}

func trimString(value string) string {
	return strings.TrimSpace(value)
}

// trimPtr 把空字符串指针折叠为 nil，避免前端渲染空值。
func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func errValidation(fields []apijs.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}

func errNotFound() error { return resp.NewError(consts.CodeNotFound, "求职者不存在") }

func parseSubjectID(s string) int64 {
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
	}
	result, _ := strconv.ParseInt(s, 10, 64)
	return result
}
