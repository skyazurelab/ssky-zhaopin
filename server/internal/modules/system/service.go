package system

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	apisys "recruit/server/api/v1/system"
	"recruit/server/internal/biztime"
	"recruit/server/internal/consts"
	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/system"
	tenantrepo "recruit/server/internal/repository/tenant"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var resumeVisibilityOptions = map[string]bool{"public": true, "applied_only": true, "private": true}

// Service 是系统支撑域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// AuditLogFilter 是审计日志入参。
type AuditLogFilter struct {
	Action      string
	TargetType  string
	TargetID    string
	OperatorID  int64
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ---------------------------------------------------------------------------
// 租户配置
// ---------------------------------------------------------------------------

// GetSettings 返回租户配置，未配置项回退服务端默认值。
func (s *Service) GetSettings(ctx context.Context) (*apisys.TenantSettings, error) {
	rows, err := repo.ListSettings(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "配置查询失败")
	}
	result := defaultSettings()
	applySettings(&result, rows)
	if updated := latestUpdatedAt(rows); updated != "" {
		formatted := formatDBTime(updated)
		result.UpdatedAt = &formatted
	}
	return &result, nil
}

// UpdateSettings 对配置做部分更新，未出现的字段保持不变。
func (s *Service) UpdateSettings(ctx context.Context, req apisys.SettingsUpdateRequest) (*apisys.TenantSettings, error) {
	writes := make([]settingWrite, 0, 24)
	var fields []apisys.FieldError

	if req.Site != nil {
		fields = appendText(&writes, &fields, "site", "name", req.Site.Name, 100)
		fields = appendText(&writes, &fields, "site", "logo_url", req.Site.LogoURL, 500)
		fields = appendText(&writes, &fields, "site", "favicon_url", req.Site.FaviconURL, 500)
		fields = appendText(&writes, &fields, "site", "seo_title", req.Site.SEOTitle, 200)
		fields = appendText(&writes, &fields, "site", "seo_keywords", req.Site.SEOKeywords, 300)
		fields = appendText(&writes, &fields, "site", "seo_description", req.Site.SEODescription, 500)
	}
	if req.Contact != nil {
		fields = appendText(&writes, &fields, "contact", "service_phone", req.Contact.ServicePhone, 40)
		fields = appendText(&writes, &fields, "contact", "service_wechat", req.Contact.ServiceWechat, 100)
		fields = appendText(&writes, &fields, "contact", "service_email", req.Contact.ServiceEmail, 100)
		fields = appendText(&writes, &fields, "contact", "work_time", req.Contact.WorkTime, 50)
		fields = appendText(&writes, &fields, "contact", "address", req.Contact.Address, 255)
		if req.Contact.Longitude != nil {
			if *req.Contact.Longitude < -180 || *req.Contact.Longitude > 180 {
				fields = append(fields, apisys.FieldError{Field: "longitude", Code: "out_of_range", Message: "longitude 需在 -180 到 180 之间"})
			} else {
				writes = append(writes, settingWrite{group: "contact", key: "longitude", value: strconv.FormatFloat(*req.Contact.Longitude, 'f', 6, 64), valueType: "number"})
			}
		}
		if req.Contact.Latitude != nil {
			if *req.Contact.Latitude < -90 || *req.Contact.Latitude > 90 {
				fields = append(fields, apisys.FieldError{Field: "latitude", Code: "out_of_range", Message: "latitude 需在 -90 到 90 之间"})
			} else {
				writes = append(writes, settingWrite{group: "contact", key: "latitude", value: strconv.FormatFloat(*req.Contact.Latitude, 'f', 6, 64), valueType: "number"})
			}
		}
	}
	if req.Recruit != nil {
		if req.Recruit.JobReviewRequired != nil {
			writes = append(writes, boolWrite("recruit", "job_review_required", *req.Recruit.JobReviewRequired))
		}
		if req.Recruit.JobExpireDays != nil {
			if *req.Recruit.JobExpireDays < 1 || *req.Recruit.JobExpireDays > 365 {
				fields = append(fields, apisys.FieldError{Field: "job_expire_days", Code: "out_of_range", Message: "job_expire_days 需在 1 到 365 之间"})
			} else {
				writes = append(writes, intWrite("recruit", "job_expire_days", *req.Recruit.JobExpireDays))
			}
		}
		if req.Recruit.ResumeVisibilityDefault != nil {
			value := strings.TrimSpace(*req.Recruit.ResumeVisibilityDefault)
			if !resumeVisibilityOptions[value] {
				fields = append(fields, apisys.FieldError{Field: "resume_visibility_default", Code: "invalid_enum", Message: "resume_visibility_default 取值不合法"})
			} else {
				writes = append(writes, settingWrite{group: "recruit", key: "resume_visibility_default", value: value, valueType: "string"})
			}
		}
		if req.Recruit.AllowAnonymousApply != nil {
			writes = append(writes, boolWrite("recruit", "allow_anonymous_apply", *req.Recruit.AllowAnonymousApply))
		}
		if req.Recruit.MaxJobPostsPerCompany != nil {
			if *req.Recruit.MaxJobPostsPerCompany < 1 || *req.Recruit.MaxJobPostsPerCompany > 10000 {
				fields = append(fields, apisys.FieldError{Field: "max_job_posts_per_company", Code: "out_of_range", Message: "max_job_posts_per_company 需在 1 到 10000 之间"})
			} else {
				writes = append(writes, intWrite("recruit", "max_job_posts_per_company", *req.Recruit.MaxJobPostsPerCompany))
			}
		}
	}
	if req.Notify != nil {
		if req.Notify.SMSEnabled != nil {
			writes = append(writes, boolWrite("notify", "sms_enabled", *req.Notify.SMSEnabled))
		}
		if req.Notify.EmailEnabled != nil {
			writes = append(writes, boolWrite("notify", "email_enabled", *req.Notify.EmailEnabled))
		}
		if req.Notify.WechatSubscribeEnabled != nil {
			writes = append(writes, boolWrite("notify", "wechat_subscribe_enabled", *req.Notify.WechatSubscribeEnabled))
		}
		if req.Notify.DailySMSLimit != nil {
			if *req.Notify.DailySMSLimit < 0 || *req.Notify.DailySMSLimit > 1000000 {
				fields = append(fields, apisys.FieldError{Field: "daily_sms_limit", Code: "out_of_range", Message: "daily_sms_limit 需在 0 到 1000000 之间"})
			} else {
				writes = append(writes, intWrite("notify", "daily_sms_limit", *req.Notify.DailySMSLimit))
			}
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	for _, write := range writes {
		if err := repo.UpsertSetting(ctx, write.group, write.key, write.value, write.valueType, false); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "配置保存失败")
		}
	}
	return s.GetSettings(ctx)
}

// ---------------------------------------------------------------------------
// C 端应用配置
// ---------------------------------------------------------------------------

// AppConfig 返回 C 端启动配置，只下发 is_public=1 的配置项。
func (s *Service) AppConfig(ctx context.Context) (*apisys.AppConfig, error) {
	rows, err := repo.ListSettings(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "配置查询失败")
	}
	result := apisys.AppConfig{
		AppName:  "招聘平台",
		Download: apisys.AppDownload{},
		Share:    apisys.AppShare{},
		Features: apisys.AppFeatures{Live: true, RedPacket: true, Distribution: false, JobFair: true},
		Agreements: []apisys.AgreementRef{
			{Code: "user_agreement", Title: "用户服务协议", Version: 1},
			{Code: "privacy_policy", Title: "隐私政策", Version: 1},
		},
	}
	updated := ""
	for _, row := range rows {
		if row.IsPublic != 1 || row.ItemValue == nil {
			continue
		}
		value := strings.TrimSpace(*row.ItemValue)
		switch row.GroupKey + "." + row.ItemKey {
		case "app.app_name":
			result.AppName = value
		case "app.company_name":
			result.CompanyName = value
		case "app.icp_no":
			result.ICPNo = optionalString(value)
		case "app.customer_service_phone":
			result.CustomerServicePhone = optionalString(value)
		case "app.customer_service_wechat":
			result.CustomerServiceWechat = optionalString(value)
		case "app.work_time":
			result.WorkTime = optionalString(value)
		case "app.download_ios_url":
			result.Download.IOSURL = optionalString(value)
		case "app.download_android_url":
			result.Download.AndroidURL = optionalString(value)
		case "app.share_title":
			result.Share.Title = optionalString(value)
		case "app.share_description":
			result.Share.Description = optionalString(value)
		case "app.share_url":
			result.Share.URL = optionalString(value)
		case "app.feature_live":
			result.Features.Live = parseBoolValue(value, true)
		case "app.feature_red_packet":
			result.Features.RedPacket = parseBoolValue(value, true)
		case "app.feature_distribution":
			result.Features.Distribution = parseBoolValue(value, false)
		case "app.feature_job_fair":
			result.Features.JobFair = parseBoolValue(value, true)
		}
		if row.UpdatedAt > updated {
			updated = row.UpdatedAt
		}
	}
	if updated == "" {
		updated = time.Now().UTC().Format(dbTimeLayout)
	}
	result.UpdatedAt = formatDBTime(updated)
	return &result, nil
}

// ---------------------------------------------------------------------------
// 工作台
// ---------------------------------------------------------------------------

// dashboardDays 是可选的趋势窗口（自然日，含今天）。
var dashboardDays = map[int]bool{7: true, 30: true, 90: true}

// Dashboard 汇总待办、关键指标与最近 days 天趋势；days 为空时按 7 天。
func (s *Service) Dashboard(ctx context.Context, days int) (*apisys.AdminDashboard, error) {
	if days == 0 {
		days = 7
	}
	if !dashboardDays[days] {
		return nil, errValidation([]apisys.FieldError{{Field: "days", Code: "invalid_enum", Message: "days 仅支持 7、30、90"}})
	}
	counts, err := dashboardCounts(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	today := now.In(cst)
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, biztime.CST)
	startUTC := todayStart.AddDate(0, 0, -(days - 1)).UTC().Format(dbTimeLayout)
	applications, err := repo.Trend(ctx, "job_apply", startUTC)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "工作台查询失败")
	}
	companies, err := repo.Trend(ctx, "company", startUTC)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "工作台查询失败")
	}

	todos := make([]apisys.DashboardTodo, 0, 4)
	if counts.PendingJobPosts > 0 {
		todos = append(todos, apisys.DashboardTodo{Type: "job_review", Title: "职位待审核", Count: counts.PendingJobPosts, Path: "/job-posts/review", Priority: "high"})
	}
	if counts.PendingCompanies > 0 {
		todos = append(todos, apisys.DashboardTodo{Type: "company_review", Title: "企业待审核", Count: counts.PendingCompanies, Path: "/companies/review", Priority: "high"})
	}
	if counts.PendingComplaints > 0 {
		todos = append(todos, apisys.DashboardTodo{Type: "complaint", Title: "投诉待处理", Count: counts.PendingComplaints, Path: "/complaints", Priority: "normal"})
	}
	if counts.OpenFeedback > 0 {
		todos = append(todos, apisys.DashboardTodo{Type: "feedback", Title: "反馈待回复", Count: counts.OpenFeedback, Path: "/feedback", Priority: "normal"})
	}

	return &apisys.AdminDashboard{
		Days:              days,
		Counts:            counts,
		Todos:             todos,
		ApplicationsTrend: buildTrend(today, days, applications),
		NewCompaniesTrend: buildTrend(today, days, companies),
		GeneratedAt:       time.Now().In(cst).Format(time.RFC3339),
	}, nil
}

func dashboardCounts(ctx context.Context) (apisys.DashboardCounts, error) {
	var counts apisys.DashboardCounts
	d := dialect.ForDB(tenantrepo.DB())
	q := func(identifier string) string { return d.Quote(identifier) }
	defs := []struct {
		target *int
		table  string
		where  string
		args   []any
	}{
		{&counts.PendingJobPosts, "job", q("status") + " = ?", []any{"pending_review"}},
		{&counts.PendingCompanies, "company", q("status") + " = ?", []any{"pending_review"}},
		{&counts.PendingComplaints, "report", q("status") + " = ?", []any{"pending"}},
		{&counts.OpenFeedback, "feedback", q("status") + " IN (?, ?)", []any{"pending", "processing"}},
		{&counts.ApplicationsToday, "job_apply", q("created_at") + " >= ?", []any{biztime.DayStartUTC(time.Now()).Format(dbTimeLayout)}},
		{&counts.ActiveJobPosts, "job", q("status") + " = ? AND " + q("deleted_at") + " IS NULL", []any{"published"}},
		{&counts.ActiveCompanies, "company", q("status") + " = ?", []any{"active"}},
	}
	for _, def := range defs {
		value, err := repo.Count(ctx, def.table, def.where, def.args...)
		if err != nil {
			return counts, resp.NewError(consts.CodeInternal, "工作台查询失败")
		}
		*def.target = value
	}
	return counts, nil
}

func buildTrend(today time.Time, days int, data map[string]int) []apisys.TrendPoint {
	points := make([]apisys.TrendPoint, 0, days)
	for offset := days - 1; offset >= 0; offset-- {
		date := today.AddDate(0, 0, -offset).Format("2006-01-02")
		points = append(points, apisys.TrendPoint{Date: date, Count: data[date]})
	}
	return points
}

// ---------------------------------------------------------------------------
// 审计日志与异步任务
// ---------------------------------------------------------------------------

// ListAuditLogs 返回租户审计日志。
func (s *Service) ListAuditLogs(ctx context.Context, f AuditLogFilter) (*apisys.AuditLogPage, error) {
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	fields := validateDateRange(f.CreatedFrom, f.CreatedTo)
	f.Action = strings.TrimSpace(f.Action)
	f.TargetType = strings.TrimSpace(f.TargetType)
	f.TargetID = strings.TrimSpace(f.TargetID)
	if len(f.Action) > 60 {
		fields = append(fields, apisys.FieldError{Field: "action", Code: "too_long", Message: "action 最长 60 字"})
	}
	if len(f.TargetType) > 40 {
		fields = append(fields, apisys.FieldError{Field: "target_type", Code: "too_long", Message: "target_type 最长 40 字"})
	}
	var targetID int64
	if f.TargetID != "" {
		parsed, err := strconv.ParseInt(f.TargetID, 10, 64)
		if err != nil || parsed <= 0 {
			fields = append(fields, apisys.FieldError{Field: "target_id", Code: "invalid_id", Message: "target_id 必须为正整数"})
		} else {
			targetID = parsed
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	filter := repo.OperationLogFilter{
		PermissionCode: f.Action,
		TargetID:       targetID,
		OperatorID:     f.OperatorID,
		CreatedFrom:    normalizeDate(f.CreatedFrom),
		CreatedTo:      normalizeDate(f.CreatedTo),
		Page:           page,
		PageSize:       pageSize,
	}
	if f.TargetType != "" {
		filter.PermissionLike = f.TargetType + "."
	}
	rows, total, err := repo.ListOperationLogs(ctx, filter)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "日志查询失败")
	}
	list := make([]apisys.TenantAuditLog, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAuditLog(row))
	}
	return &apisys.AuditLogPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetTask 返回异步任务状态，不存在按 404 处理。
func (s *Service) GetTask(ctx context.Context, id string) (*apisys.AsyncTask, error) {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 40 {
		return nil, resp.NewError(consts.CodeBadRequest, "任务 ID 不合法")
	}
	row, err := repo.GetTask(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "任务查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "任务不存在")
	}
	return toTask(*row), nil
}

// ---------------------------------------------------------------------------
// 转换与校验
// ---------------------------------------------------------------------------

type settingWrite struct {
	group     string
	key       string
	value     string
	valueType string
}

func defaultSettings() apisys.TenantSettings {
	return apisys.TenantSettings{
		Recruit: apisys.RecruitSettings{
			JobReviewRequired:       true,
			JobExpireDays:           60,
			ResumeVisibilityDefault: "public",
			MaxJobPostsPerCompany:   200,
		},
		Notify: apisys.NotifySettings{
			SMSEnabled:             true,
			EmailEnabled:           false,
			WechatSubscribeEnabled: true,
			DailySMSLimit:          3000,
		},
	}
}

func applySettings(target *apisys.TenantSettings, rows []model.Setting) {
	for _, row := range rows {
		if row.ItemValue == nil {
			continue
		}
		value := strings.TrimSpace(*row.ItemValue)
		switch row.GroupKey + "." + row.ItemKey {
		case "site.name":
			target.Site.Name = value
		case "site.logo_url":
			target.Site.LogoURL = value
		case "site.favicon_url":
			target.Site.FaviconURL = value
		case "site.seo_title":
			target.Site.SEOTitle = value
		case "site.seo_keywords":
			target.Site.SEOKeywords = value
		case "site.seo_description":
			target.Site.SEODescription = value
		case "contact.service_phone":
			target.Contact.ServicePhone = value
		case "contact.service_wechat":
			target.Contact.ServiceWechat = value
		case "contact.service_email":
			target.Contact.ServiceEmail = value
		case "contact.work_time":
			target.Contact.WorkTime = value
		case "contact.address":
			target.Contact.Address = value
		case "contact.longitude":
			if parsed, err := strconv.ParseFloat(value, 64); err == nil {
				target.Contact.Longitude = &parsed
			}
		case "contact.latitude":
			if parsed, err := strconv.ParseFloat(value, 64); err == nil {
				target.Contact.Latitude = &parsed
			}
		case "recruit.job_review_required":
			target.Recruit.JobReviewRequired = parseBoolValue(value, target.Recruit.JobReviewRequired)
		case "recruit.job_expire_days":
			if parsed, err := strconv.Atoi(value); err == nil {
				target.Recruit.JobExpireDays = parsed
			}
		case "recruit.resume_visibility_default":
			target.Recruit.ResumeVisibilityDefault = value
		case "recruit.allow_anonymous_apply":
			target.Recruit.AllowAnonymousApply = parseBoolValue(value, false)
		case "recruit.max_job_posts_per_company":
			if parsed, err := strconv.Atoi(value); err == nil {
				target.Recruit.MaxJobPostsPerCompany = parsed
			}
		case "notify.sms_enabled":
			target.Notify.SMSEnabled = parseBoolValue(value, target.Notify.SMSEnabled)
		case "notify.email_enabled":
			target.Notify.EmailEnabled = parseBoolValue(value, false)
		case "notify.wechat_subscribe_enabled":
			target.Notify.WechatSubscribeEnabled = parseBoolValue(value, true)
		case "notify.daily_sms_limit":
			if parsed, err := strconv.Atoi(value); err == nil {
				target.Notify.DailySMSLimit = parsed
			}
		}
	}
}

func appendText(writes *[]settingWrite, fields *[]apisys.FieldError, group, key string, value *string, max int) []apisys.FieldError {
	if value == nil {
		return *fields
	}
	trimmed := strings.TrimSpace(*value)
	if len([]rune(trimmed)) > max {
		return append(*fields, apisys.FieldError{Field: key, Code: "too_long", Message: key + " 超出长度限制"})
	}
	*writes = append(*writes, settingWrite{group: group, key: key, value: trimmed, valueType: "string"})
	return *fields
}

func boolWrite(group, key string, value bool) settingWrite {
	return settingWrite{group: group, key: key, value: strconv.FormatBool(value), valueType: "bool"}
}

func intWrite(group, key string, value int) settingWrite {
	return settingWrite{group: group, key: key, value: strconv.Itoa(value), valueType: "number"}
}

func toAuditLog(row model.AdminOperationLog) apisys.TenantAuditLog {
	item := apisys.TenantAuditLog{
		ID:         row.ID,
		Action:     row.PermissionCode,
		TargetType: targetTypeOf(row.PermissionCode),
		Detail:     parseDetail(row.Summary),
		CreatedAt:  formatDBTime(row.CreatedAt),
	}
	if row.AdminID > 0 || row.AdminName != "" {
		item.Operator = &apisys.UserSummary{ID: row.AdminID, Nickname: row.AdminName}
	}
	if row.TargetID > 0 {
		value := strconv.FormatInt(row.TargetID, 10)
		item.TargetID = &value
	}
	if strings.TrimSpace(row.IP) != "" {
		value := strings.TrimSpace(row.IP)
		item.IP = &value
	}
	return item
}

func targetTypeOf(permission string) string {
	if index := strings.IndexByte(permission, '.'); index > 0 {
		return permission[:index]
	}
	return permission
}

func parseDetail(summary string) map[string]any {
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return map[string]any{}
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(summary), &detail); err == nil && detail != nil {
		return detail
	}
	return map[string]any{"summary": summary}
}

func toTask(row model.AsyncTask) *apisys.AsyncTask {
	item := &apisys.AsyncTask{
		ID:        row.ID,
		Type:      row.Type,
		Status:    row.Status,
		Progress:  row.Progress,
		Retryable: row.Retryable == 1,
		CreatedAt: formatDBTime(row.CreatedAt),
	}
	if strings.TrimSpace(row.ResultURL) != "" {
		value := strings.TrimSpace(row.ResultURL)
		item.ResultURL = &value
	}
	if strings.TrimSpace(row.Error) != "" {
		value := strings.TrimSpace(row.Error)
		item.Error = &value
	}
	item.StartedAt = formatDBTimePtr(row.StartedAt)
	item.FinishedAt = formatDBTimePtr(row.FinishedAt)
	return item
}

func latestUpdatedAt(rows []model.Setting) string {
	latest := ""
	for _, row := range rows {
		if row.UpdatedAt > latest {
			latest = row.UpdatedAt
		}
	}
	return latest
}

func parseBoolValue(value string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1":
		return true
	case "false", "0":
		return false
	default:
		return fallback
	}
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		if fallback, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			parsed = fallback
		} else {
			return value
		}
	}
	return parsed.In(cst).Format(time.RFC3339)
}

func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatDBTime(*value)
	return &formatted
}

func normalizeDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return ""
	}
	return parsed.Format("2006-01-02")
}

func validateDateRange(from, to string) []apisys.FieldError {
	var fields []apisys.FieldError
	if strings.TrimSpace(from) != "" && normalizeDate(from) == "" {
		fields = append(fields, apisys.FieldError{Field: "created_from", Code: "invalid_date", Message: "created_from 需为 YYYY-MM-DD"})
	}
	if strings.TrimSpace(to) != "" && normalizeDate(to) == "" {
		fields = append(fields, apisys.FieldError{Field: "created_to", Code: "invalid_date", Message: "created_to 需为 YYYY-MM-DD"})
	}
	return fields
}

func errValidation(fields []apisys.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", map[string]any{"errors": fields})
}
