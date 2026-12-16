package jobfair

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	apijf "recruit/server/api/v1/jobfair"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/jobfair"
	regionrepo "recruit/server/internal/repository/region"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var types = map[string]bool{"online": true, "offline": true, "hybrid": true}

var statuses = map[string]bool{"draft": true, "published": true, "ended": true, "cancelled": true}

var signupStatuses = map[string]bool{"pending": true, "confirmed": true, "checked_in": true, "cancelled": true, "rejected": true}

var mobilePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

// Service 是招聘会域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// AdminFilter 是后台列表入参。
type AdminFilter struct {
	Status   string
	Type     string
	Keyword  string
	Page     int
	PageSize int
}

// SignupFilter 是报名名单入参。
type SignupFilter struct {
	Status   string
	Source   string
	Keyword  string
	Page     int
	PageSize int
}

// ListPublished 返回 C 端可见场次（published/ended）。
func (s *Service) ListPublished(ctx context.Context, fairType, city string, upcoming bool, page, pageSize int) (*apijf.Page, error) {
	if fairType != "" && !types[fairType] {
		return nil, errValidation([]apijf.FieldError{{Field: "type", Code: "invalid_enum", Message: "type 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListFairs(ctx, repo.FairFilter{
		Statuses:     []string{"published", "ended"},
		Type:         fairType,
		City:         strings.TrimSpace(city),
		Upcoming:     upcoming,
		OrderByStart: upcoming,
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	list := make([]apijf.Summary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toSummary(row))
	}
	return &apijf.Page{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetDetail 返回 C 端详情，登录态下补充 my_signup。
func (s *Service) GetDetail(ctx context.Context, id int64) (*apijf.Detail, error) {
	row, err := repo.GetFair(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if row == nil || (row.Status != "published" && row.Status != "ended") {
		return nil, resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	fair, err := buildFair(ctx, *row)
	if err != nil {
		return nil, err
	}
	detail := &apijf.Detail{Fair: *fair}
	if principal, ok := authn.PrincipalFrom(ctx); ok && principal.Scope == consts.ScopeApp {
		userID := subjectID(principal.Subject)
		if userID > 0 {
			signup, err := repo.GetSignup(ctx, id, userID)
			if err != nil {
				return nil, resp.NewError(consts.CodeInternal, "报名记录查询失败")
			}
			if signup != nil && signup.Status != "cancelled" {
				item, err := toSignup(ctx, *signup)
				if err != nil {
					return nil, err
				}
				detail.MySignup = item
			}
		}
	}
	return detail, nil
}

// Signup 报名参加招聘会，重复报名返回已有记录。
func (s *Service) Signup(ctx context.Context, fairID int64, req apijf.SignupRequest) (*apijf.Signup, bool, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return nil, false, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	if principal.Scope != consts.ScopeApp {
		return nil, false, resp.NewError(consts.CodeForbidden, "只有求职者可以报名")
	}
	userID := subjectID(principal.Subject)
	if userID <= 0 {
		return nil, false, resp.NewError(consts.CodeUnauthorized, "invalid subject")
	}

	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	phone := ""
	if req.Phone != nil {
		phone = strings.TrimSpace(*req.Phone)
	}
	var fields []apijf.FieldError
	if n := len([]rune(name)); n < 1 || n > 30 {
		fields = append(fields, apijf.FieldError{Field: "name", Code: "out_of_range", Message: "name 需在 1 到 30 字之间"})
	}
	if !mobilePattern.MatchString(phone) {
		fields = append(fields, apijf.FieldError{Field: "phone", Code: "invalid_format", Message: "phone 需为 11 位手机号"})
	}
	if len(fields) > 0 {
		return nil, false, errValidation(fields)
	}
	if req.ResumeID != nil && *req.ResumeID > 0 {
		owned, err := repo.ResumeOwned(ctx, userID, *req.ResumeID)
		if err != nil {
			return nil, false, resp.NewError(consts.CodeInternal, "简历查询失败")
		}
		if !owned {
			return nil, false, errValidation([]apijf.FieldError{{Field: "resume_id", Code: "not_found", Message: "简历不存在"}})
		}
	}

	fair, err := repo.GetFair(ctx, fairID)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if fair == nil {
		return nil, false, resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	if fair.Status != "published" {
		return nil, false, errValidation([]apijf.FieldError{{Field: "status", Code: "not_signable", Message: "该场次当前不可报名"}})
	}
	if fair.SignupEnabled == 0 {
		return nil, false, errValidation([]apijf.FieldError{{Field: "signup_enabled", Code: "not_signable", Message: "该场次未开放报名"}})
	}
	deadline := fair.EndAt
	if fair.SignupDeadline != nil && strings.TrimSpace(*fair.SignupDeadline) != "" {
		deadline = fair.SignupDeadline
	}
	if deadline != nil && strings.TrimSpace(*deadline) != "" {
		if parsed, err := time.ParseInLocation(dbTimeLayout, *deadline, time.UTC); err == nil && parsed.Before(time.Now().UTC()) {
			return nil, false, errValidation([]apijf.FieldError{{Field: "signup_deadline", Code: "expired", Message: "报名已截止"}})
		}
	}

	existing, err := repo.GetSignup(ctx, fairID, userID)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "报名记录查询失败")
	}
	if existing != nil && existing.Status != "cancelled" {
		item, err := toSignup(ctx, *existing)
		if err != nil {
			return nil, false, err
		}
		return item, false, nil
	}

	if fair.Capacity > 0 {
		count, err := repo.CountSignups(ctx, fairID)
		if err != nil {
			return nil, false, resp.NewError(consts.CodeInternal, "报名人数统计失败")
		}
		if count >= fair.Capacity {
			return nil, false, errValidation([]apijf.FieldError{{Field: "capacity", Code: "full", Message: "名额已满"}})
		}
	}

	data := map[string]any{
		"target_type": "job_fair",
		"target_id":   fairID,
		"user_id":     userID,
		"name":        name,
		"phone":       phone,
		"status":      "pending",
		"source":      "app",
	}
	if req.ResumeID != nil && *req.ResumeID > 0 {
		data["resume_id"] = *req.ResumeID
	}

	if existing != nil {
		if err := repo.UpdateSignup(ctx, existing.ID, data); err != nil {
			return nil, false, resp.NewError(consts.CodeInternal, "报名失败")
		}
	} else {
		if _, err := repo.CreateSignup(ctx, data); err != nil {
			return nil, false, resp.NewError(consts.CodeInternal, "报名失败")
		}
	}

	created, err := repo.GetSignup(ctx, fairID, userID)
	if err != nil || created == nil {
		return nil, false, resp.NewError(consts.CodeInternal, "报名记录读取失败")
	}
	item, err := toSignup(ctx, *created)
	if err != nil {
		return nil, false, err
	}
	return item, existing == nil, nil
}

// CancelSignup 取消报名，幂等。
func (s *Service) CancelSignup(ctx context.Context, fairID int64) error {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	if principal.Scope != consts.ScopeApp {
		return resp.NewError(consts.CodeForbidden, "只有求职者可以取消报名")
	}
	userID := subjectID(principal.Subject)
	if userID <= 0 {
		return resp.NewError(consts.CodeUnauthorized, "invalid subject")
	}
	fair, err := repo.GetFair(ctx, fairID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if fair == nil {
		return resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	signup, err := repo.GetSignup(ctx, fairID, userID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "报名记录查询失败")
	}
	if signup == nil || signup.Status == "cancelled" {
		return nil
	}
	if err := repo.UpdateSignup(ctx, signup.ID, map[string]any{"status": "cancelled"}); err != nil {
		return resp.NewError(consts.CodeInternal, "取消报名失败")
	}
	return nil
}

// AdminList 返回后台招聘会分页。
func (s *Service) AdminList(ctx context.Context, f AdminFilter) (*apijf.Page, error) {
	if f.Status != "" && !statuses[f.Status] {
		return nil, errValidation([]apijf.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	if f.Type != "" && !types[f.Type] {
		return nil, errValidation([]apijf.FieldError{{Field: "type", Code: "invalid_enum", Message: "type 取值不合法"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.ListFairs(ctx, repo.FairFilter{
		Statuses: statusOnly(f.Status),
		Type:     f.Type,
		Keyword:  strings.TrimSpace(f.Keyword),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	list := make([]apijf.Summary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toSummary(row))
	}
	return &apijf.Page{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台详情。
func (s *Service) AdminGet(ctx context.Context, id int64) (*apijf.Fair, error) {
	row, err := repo.GetFair(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	return buildFair(ctx, *row)
}

// Create 新建招聘会。
func (s *Service) Create(ctx context.Context, req apijf.UpsertRequest) (*apijf.Fair, error) {
	data := map[string]any{
		"status":         "draft",
		"type":           "offline",
		"signup_enabled": 1,
		"capacity":       0,
		"sort":           0,
	}
	var fields []apijf.FieldError
	fields = applyUpsert(data, req, fields)
	if req.Title == nil {
		fields = append(fields, apijf.FieldError{Field: "title", Code: "required", Message: "title 必填"})
	}
	if req.StartAt == nil {
		fields = append(fields, apijf.FieldError{Field: "start_at", Code: "required", Message: "start_at 必填"})
	}
	if req.EndAt == nil {
		fields = append(fields, apijf.FieldError{Field: "end_at", Code: "required", Message: "end_at 必填"})
	}
	if len(fields) == 0 {
		fields = appendRangeError(data, fields)
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	id, err := repo.CreateFair(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会写入失败")
	}
	row, err := repo.GetFair(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会读取失败")
	}
	return buildFair(ctx, *row)
}

// Update 修改招聘会。
func (s *Service) Update(ctx context.Context, id int64, req apijf.UpsertRequest) (*apijf.Fair, error) {
	row, err := repo.GetFair(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	data := map[string]any{}
	var fields []apijf.FieldError
	fields = applyUpsert(data, req, fields)
	if len(fields) == 0 {
		merged := map[string]any{
			"start_at": firstNonEmpty(row.StartAt, nil),
			"end_at":   firstNonEmpty(row.EndAt, nil),
		}
		for key, value := range data {
			merged[key] = value
		}
		fields = appendRangeError(merged, fields)
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if len(data) > 0 {
		if err := repo.UpdateFair(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "招聘会更新失败")
		}
	}
	updated, err := repo.GetFair(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "招聘会读取失败")
	}
	return buildFair(ctx, *updated)
}

// ListSignups 返回报名名单。
func (s *Service) ListSignups(ctx context.Context, fairID int64, f SignupFilter) (*apijf.SignupPage, error) {
	if err := validateSignupQuery(ctx, fairID, f); err != nil {
		return nil, err
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	f.Page, f.PageSize = page, pageSize
	rows, total, err := repo.ListSignups(ctx, repoSignupFilter(fairID, f))
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "报名名单查询失败")
	}
	list := make([]apijf.Signup, 0, len(rows))
	for _, row := range rows {
		item, err := toSignup(ctx, row)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	return &apijf.SignupPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ExportSignups 返回某场次全部报名记录，筛选与排序口径同 ListSignups。
func (s *Service) ExportSignups(ctx context.Context, fairID int64, f SignupFilter) ([]model.EventSignup, error) {
	if err := validateSignupQuery(ctx, fairID, f); err != nil {
		return nil, err
	}
	rows, err := repo.ListSignupsForExport(ctx, repoSignupFilter(fairID, f))
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "报名名单查询失败")
	}
	return rows, nil
}

func validateSignupQuery(ctx context.Context, fairID int64, f SignupFilter) error {
	fair, err := repo.GetFair(ctx, fairID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}
	if fair == nil {
		return resp.NewError(consts.CodeNotFound, "招聘会不存在")
	}
	if f.Status != "" && !signupStatuses[f.Status] {
		return errValidation([]apijf.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	if f.Source != "" && f.Source != "user" && f.Source != "admin" {
		return errValidation([]apijf.FieldError{{Field: "source", Code: "invalid_enum", Message: "source 取值不合法"}})
	}
	return nil
}

func repoSignupFilter(fairID int64, f SignupFilter) repo.SignupFilter {
	return repo.SignupFilter{
		FairID:   fairID,
		Status:   f.Status,
		Source:   f.Source,
		Keyword:  strings.TrimSpace(f.Keyword),
		Page:     f.Page,
		PageSize: f.PageSize,
	}
}

// ---------------------------------------------------------------------------
// 内部工具
// ---------------------------------------------------------------------------

func applyUpsert(data map[string]any, req apijf.UpsertRequest, fields []apijf.FieldError) []apijf.FieldError {
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if n := len([]rune(title)); n < 2 || n > 100 {
			fields = append(fields, apijf.FieldError{Field: "title", Code: "out_of_range", Message: "title 需在 2 到 100 字之间"})
		} else {
			data["title"] = title
		}
	}
	if req.Type != nil {
		value := strings.TrimSpace(*req.Type)
		if !types[value] {
			fields = append(fields, apijf.FieldError{Field: "type", Code: "invalid_enum", Message: "type 取值不合法"})
		} else {
			data["type"] = value
		}
	}
	if req.City != nil {
		city := strings.TrimSpace(*req.City)
		if len([]rune(city)) > 30 {
			fields = append(fields, apijf.FieldError{Field: "city", Code: "too_long", Message: "city 最多 30 字"})
		} else {
			data["city_code"] = city
		}
	}
	if req.Venue != nil {
		venue := strings.TrimSpace(*req.Venue)
		if len([]rune(venue)) > 200 {
			fields = append(fields, apijf.FieldError{Field: "venue", Code: "too_long", Message: "venue 最多 200 字"})
		} else {
			data["venue"] = venue
		}
	}
	if req.StartAt != nil {
		value, err := parseInputTime(*req.StartAt)
		if err != nil {
			fields = append(fields, apijf.FieldError{Field: "start_at", Code: "invalid_format", Message: "start_at 需为 RFC3339 时间"})
		} else {
			data["start_at"] = value
		}
	}
	if req.EndAt != nil {
		value, err := parseInputTime(*req.EndAt)
		if err != nil {
			fields = append(fields, apijf.FieldError{Field: "end_at", Code: "invalid_format", Message: "end_at 需为 RFC3339 时间"})
		} else {
			data["end_at"] = value
		}
	}
	if req.SignupDeadline != nil {
		if strings.TrimSpace(*req.SignupDeadline) == "" {
			data["signup_deadline"] = nil
		} else if value, err := parseInputTime(*req.SignupDeadline); err != nil {
			fields = append(fields, apijf.FieldError{Field: "signup_deadline", Code: "invalid_format", Message: "signup_deadline 需为 RFC3339 时间"})
		} else {
			data["signup_deadline"] = value
		}
	}
	if req.Capacity != nil {
		if *req.Capacity < 1 {
			fields = append(fields, apijf.FieldError{Field: "capacity", Code: "out_of_range", Message: "capacity 需大于 0"})
		} else {
			data["capacity"] = *req.Capacity
		}
	}
	if req.CoverURL != nil {
		cover := strings.TrimSpace(*req.CoverURL)
		if cover != "" && !strings.HasPrefix(cover, "https://") {
			fields = append(fields, apijf.FieldError{Field: "cover_url", Code: "invalid_format", Message: "cover_url 必须是 https 地址"})
		} else {
			data["cover_image"] = cover
		}
	}
	if req.Description != nil {
		if len([]rune(*req.Description)) > 50000 {
			fields = append(fields, apijf.FieldError{Field: "description", Code: "too_long", Message: "description 最多 50000 字"})
		} else {
			data["content"] = *req.Description
		}
	}
	if req.Status != nil {
		value := strings.TrimSpace(*req.Status)
		if !statuses[value] {
			fields = append(fields, apijf.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
		} else {
			data["status"] = value
		}
	}
	return fields
}

func appendRangeError(data map[string]any, fields []apijf.FieldError) []apijf.FieldError {
	start, startOK := data["start_at"].(string)
	end, endOK := data["end_at"].(string)
	if startOK && endOK && start != "" && end != "" && end <= start {
		fields = append(fields, apijf.FieldError{Field: "end_at", Code: "invalid_range", Message: "end_at 必须晚于 start_at"})
	}
	return fields
}

func statusOnly(status string) []string {
	if status == "" {
		return nil
	}
	return []string{status}
}

func buildFair(ctx context.Context, row model.JobFair) (*apijf.Fair, error) {
	count, err := repo.CountSignups(ctx, row.ID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "报名人数统计失败")
	}
	fair := &apijf.Fair{
		Summary:     toSummary(row),
		Description: deref(row.Content),
		Capacity:    capacityOf(row.Capacity),
		SignupCount: count,
		CreatedAt:   formatDBTime(row.CreatedAt),
		UpdatedAt:   formatDBTime(row.UpdatedAt),
	}
	return fair, nil
}

func toSummary(row model.JobFair) apijf.Summary {
	return apijf.Summary{
		ID:             row.ID,
		Title:          row.Title,
		Type:           row.Type,
		City:           resolveCityName(context.Background(), row.CityCode),
		Venue:          optionalString(row.Venue),
		StartAt:        formatDBTimePtr(row.StartAt),
		EndAt:          formatDBTimePtr(row.EndAt),
		SignupDeadline: formatDBTimePtr(row.SignupDeadline),
		CoverURL:       optionalString(row.CoverImage),
		Status:         row.Status,
	}
}

func resolveCityName(ctx context.Context, code string) *string {
	if code == "" {
		return nil
	}
	rows, err := regionrepo.ByCodes(ctx, []string{code})
	if err != nil || len(rows) == 0 {
		return &code
	}
	if r, ok := rows[code]; ok && r.Name != "" {
		return &r.Name
	}
	return &code
}

func toSignup(ctx context.Context, row model.EventSignup) (*apijf.Signup, error) {
	item := &apijf.Signup{
		ID:        row.ID,
		FairID:    row.TargetID,
		Name:      row.Name,
		Phone:     row.Phone,
		Status:    row.Status,
		Source:    signupSource(row.Source),
		CreatedAt: formatDBTime(row.CreatedAt),
	}
	if row.ResumeID > 0 {
		resumeID := row.ResumeID
		item.ResumeID = &resumeID
	}
	if row.UserID > 0 {
		briefs, err := repo.UserBriefs(ctx, []int64{row.UserID})
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "报名人信息读取失败")
		}
		if brief, ok := briefs[row.UserID]; ok {
			item.User = &apijf.UserBrief{
				ID:           brief.ID,
				Nickname:     brief.Nickname,
				MobileMasked: maskMobile(brief.Mobile),
			}
		}
	}
	return item, nil
}

func signupSource(source string) string {
	if source == "admin" {
		return "admin"
	}
	return "user"
}

func capacityOf(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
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

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func firstNonEmpty(value *string, fallback any) any {
	if value == nil {
		return fallback
	}
	return *value
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func maskMobile(phone string) *string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return nil
	}
	masked := phone[:3] + "****" + phone[len(phone)-4:]
	return &masked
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

func errValidation(fields []apijf.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}
