package interview

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/api/v1/interviews"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/modules/application"
	"recruit/server/internal/modules/jobpost"
	"recruit/server/internal/modules/notification"
	repo "recruit/server/internal/repository/interview"
	resp "recruit/server/internal/response"
)

const (
	statusPending   = "pending"
	statusConfirmed = "confirmed"
	statusCompleted = "completed"
	statusCancelled = "cancelled"
	statusNoShow    = "no_show"

	typeOnsite = "onsite"
	typeVideo  = "video"
	typePhone  = "phone"

	roleApp     = "app"
	roleCompany = "company"
	roleAdmin   = "admin"

	dbTimeLayout = "2006-01-02 15:04:05"

	// 面试事件站内信文案与跳转口径，供 M3-T3 事件接线复用。
	noticeTitleInterviewInvite = "面试邀约"
	noticeTitleInterviewChange = "面试变更"

	noticeBizInterview  = "interview"
	noticeLinkInterview = "interview"
	noticeReceiverUser  = "user"
)

var (
	cst = time.FixedZone("CST", 8*3600)

	statusValues = map[string]bool{
		statusPending: true, statusConfirmed: true, statusCompleted: true,
		statusCancelled: true, statusNoShow: true,
	}

	typeValues = map[string]bool{
		typeOnsite: true, typeVideo: true, typePhone: true,
	}
)

// Service 承载面试域的校验、状态机与 DTO 组装逻辑。
type Service struct{}

// NewService 创建面试服务。
func NewService() *Service {
	return &Service{}
}

// ---------------------------------------------------------------------------
// 错误构造
// ---------------------------------------------------------------------------

func errNotFound() error { return resp.NewError(consts.CodeNotFound, "资源不存在") }
func errUnauthorized() error {
	return resp.NewError(consts.CodeUnauthorized, "未认证")
}
func errForbidden(message string) error {
	if message == "" {
		message = "无权执行该操作"
	}
	return resp.NewError(consts.CodeForbidden, message)
}
func errValidation(fields []interviews.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", map[string]any{"errors": fields})
}
func errConflict(message string) error {
	if message == "" {
		message = "当前状态不允许该操作"
	}
	return resp.NewError(consts.CodeConflict, message)
}
func errInternal(message string) error {
	return resp.NewError(consts.CodeInternal, message)
}

func errorCode(err error) int {
	var apiErr *resp.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code
	}
	return 0
}

func field(field, code, message string) interviews.FieldError {
	return interviews.FieldError{Field: field, Code: code, Message: message}
}

// ---------------------------------------------------------------------------
// 操作人解析
// ---------------------------------------------------------------------------

// appUserID 返回 scope=app 的登录用户 ID；非 app scope 一律 403。
func appUserID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, errUnauthorized()
	}
	if principal.Scope != consts.ScopeApp {
		return 0, errForbidden("仅求职者可操作面试")
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return 0, errForbidden("登录主体无效")
	}
	return id, nil
}

func requireAdmin(ctx context.Context) error {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return errUnauthorized()
	}
	if principal.Scope != consts.ScopeAdmin {
		return errForbidden("仅租户后台可访问")
	}
	return nil
}

func subjectID(subject string) (int64, error) {
	value := strings.TrimSpace(subject)
	if index := strings.LastIndexByte(value, ':'); index >= 0 {
		value = value[index+1:]
	}
	return parsePositiveID(value)
}

func parsePositiveID(value string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid subject id")
	}
	return id, nil
}

// ---------------------------------------------------------------------------
// 创建
// ---------------------------------------------------------------------------

// Create 校验投递、轮次、时间冲突后创建面试，并调用投递域 service 把投递
// 推进到 interviewing。
//
// 跨模块调用无法共用同一个数据库事务（application.Service 内部使用自己的
// DB 句柄），因此采用“先插入面试拿 id → 调用 MarkInterviewing → 失败则删除
// 该面试行”的补偿方式，保证不留下半条数据，也不直接 UPDATE job_apply。
func (s *Service) Create(ctx context.Context, req interviews.InterviewCreateRequest) (*interviews.Interview, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}

	normalized, scheduled, fields := normalizeCreate(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	applicationDetail, err := application.NewService().GetForCompany(ctx, normalized.ApplicationID, companyID)
	if err != nil {
		return nil, err
	}
	if applicationDetail.Status == "withdrawn" || applicationDetail.Status == "rejected" {
		return nil, errConflict("当前投递状态不允许安排面试")
	}

	exists, err := repo.ExistsRound(ctx, normalized.ApplicationID, normalized.Round)
	if err != nil {
		return nil, errInternal("面试轮次查询失败")
	}
	if exists {
		return nil, errConflict(fmt.Sprintf("第 %d 轮面试已存在，不能重复安排", normalized.Round))
	}

	if err = ensureNoConflict(ctx, companyID, 0, scheduled, normalized.DurationMinutes); err != nil {
		return nil, err
	}

	now := repo.NowString()
	id, err := repo.Create(ctx, g.Map{
		"job_apply_id":     normalized.ApplicationID,
		"job_id":           applicationDetail.Job.ID,
		"company_id":       companyID,
		"user_id":          applicationDetail.Candidate.UserID,
		"round":            normalized.Round,
		"type":             normalized.Type,
		"status":           statusPending,
		"scheduled_at":     scheduled.UTC().Format(dbTimeLayout),
		"location":         normalized.Location,
		"meeting_url":      normalized.MeetingURL,
		"contact_name":     "",
		"contact_mobile":   "",
		"remark":           normalized.Remark,
		"duration_minutes": normalized.DurationMinutes,
		"canceled_reason":  "",
		"created_at":       now,
		"updated_at":       now,
	})
	if err != nil {
		return nil, errInternal("面试创建失败")
	}

	if err = application.NewService().MarkInterviewing(ctx, normalized.ApplicationID, companyID); err != nil {
		_ = repo.Delete(ctx, id)
		if errorCode(err) != 0 {
			return nil, err
		}
		return nil, errInternal("推进投递状态失败")
	}

	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}

	// 面试与投递推进已提交：通知失败只记日志，不影响创建结果。
	if err = notification.NewService().Notify(ctx, notification.NotifyInput{
		ReceiverType: noticeReceiverUser,
		ReceiverID:   record.UserID,
		BizType:      noticeBizInterview,
		Title:        noticeTitleInterviewInvite,
		Content:      fmt.Sprintf("「%s」邀请你参加第 %d 轮面试", record.JobTitle, record.Round),
		LinkType:     noticeLinkInterview,
		LinkValue:    strconv.FormatInt(record.ID, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify user interview invite: %v", err)
	}
	return detailOf(record, roleCompany), nil
}

// normalizeCreate 清理输入并返回归一化后的请求与解析后的面试时间。
func normalizeCreate(req interviews.InterviewCreateRequest) (interviews.InterviewCreateRequest, time.Time, []interviews.FieldError) {
	var fields []interviews.FieldError

	req.Type = strings.TrimSpace(req.Type)
	req.Location = strings.TrimSpace(req.Location)
	req.MeetingURL = strings.TrimSpace(req.MeetingURL)
	req.Remark = strings.TrimSpace(req.Remark)

	if req.ApplicationID <= 0 {
		fields = append(fields, field("application_id", "required", "application_id 必须为正整数"))
	}
	if req.Round < 1 || req.Round > 10 {
		fields = append(fields, field("round", "invalid", "round 必须为 1-10"))
	}
	if !typeValues[req.Type] {
		fields = append(fields, field("type", "invalid", "type 只能是 onsite/video/phone"))
	}

	var scheduled time.Time
	if value := strings.TrimSpace(req.ScheduledAt); value == "" {
		fields = append(fields, field("scheduled_at", "required", "scheduled_at 必填"))
	} else {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			fields = append(fields, field("scheduled_at", "invalid_format", "scheduled_at 必须是 RFC3339 时间"))
		} else if !parsed.After(time.Now()) {
			fields = append(fields, field("scheduled_at", "must_be_future", "scheduled_at 必须在未来"))
		} else {
			scheduled = parsed
		}
	}

	if req.DurationMinutes < 15 || req.DurationMinutes > 480 {
		fields = append(fields, field("duration_minutes", "invalid", "duration_minutes 必须为 15-480"))
	}
	if utf8.RuneCountInString(req.Location) > 200 {
		fields = append(fields, field("location", "too_long", "location 最多 200 个字符"))
	}
	if req.Type == typeOnsite && req.Location == "" {
		fields = append(fields, field("location", "required", "现场面试必须填写 location"))
	}
	if req.MeetingURL != "" && !validURL(req.MeetingURL) {
		fields = append(fields, field("meeting_url", "invalid_url", "meeting_url 必须是合法 URL"))
	}
	if req.Type == typeVideo && req.MeetingURL == "" {
		fields = append(fields, field("meeting_url", "required", "视频面试必须填写 meeting_url"))
	}
	if utf8.RuneCountInString(req.Remark) > 500 {
		fields = append(fields, field("remark", "too_long", "remark 最多 500 个字符"))
	}
	return req, scheduled, fields
}

func validURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}

// ensureNoConflict 检查同企业 pending/confirmed 面试的时间重叠。
func ensureNoConflict(ctx context.Context, companyID, excludeID int64, start time.Time, duration int) error {
	end := start.Add(time.Duration(duration) * time.Minute)
	conflict, err := repo.FindConflict(ctx, companyID, excludeID, start, end)
	if err != nil {
		return errInternal("面试时间冲突查询失败")
	}
	if conflict == nil {
		return nil
	}
	conflictStart, ok := parseDBTime(conflict.ScheduledAt)
	if !ok {
		return errConflict("面试时间与已有面试冲突")
	}
	conflictEnd := conflictStart.Add(time.Duration(conflict.DurationMinutes) * time.Minute)
	return errConflict(fmt.Sprintf("面试时间与已有面试冲突：%s ~ %s",
		conflictStart.In(cst).Format(time.RFC3339),
		conflictEnd.In(cst).Format(time.RFC3339)))
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

// ListMine 返回本人面试列表。
func (s *Service) ListMine(ctx context.Context, status string, upcomingOnly bool, page, pageSize int) (*interviews.InterviewListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	status, err = normalizeStatus(status)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListForUser(ctx, userID, status, upcomingOnly, page, pageSize)
	if err != nil {
		return nil, errInternal("面试列表查询失败")
	}
	list := make([]interviews.InterviewSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleApp))
	}
	return &interviews.InterviewListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetMine 返回本人面试详情；跨用户/跨租户一律 404，且不返回 feedback。
func (s *Service) GetMine(ctx context.Context, id int64) (*interviews.Interview, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return detailOf(record, roleApp), nil
}

// Confirm 确认本人 pending 面试；已 confirmed 幂等返回 200。
func (s *Service) Confirm(ctx context.Context, id int64) (*interviews.InterviewAction, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if record.Status == statusConfirmed {
		return actionOf(record, statusConfirmed), nil
	}
	if record.Status != statusPending {
		return nil, errConflict("当前面试状态不允许确认")
	}
	if err = repo.Confirm(ctx, id, userID, repo.NowString()); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			latest, readErr := repo.GetForUser(ctx, id, userID)
			if readErr == nil && latest != nil && latest.Status == statusConfirmed {
				return actionOf(latest, statusConfirmed), nil
			}
			return nil, errConflict("当前面试状态不允许确认")
		}
		return nil, errInternal("确认面试失败")
	}
	record.Status = statusConfirmed
	return actionOf(record, statusConfirmed), nil
}

// CancelMine 取消本人面试；已 cancelled 幂等返回 200。
func (s *Service) CancelMine(ctx context.Context, id int64, reason string) (*interviews.InterviewAction, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.cancel(ctx, record, strings.TrimSpace(reason), false, userID)
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

// CompanyQuery 是企业端面试列表条件。
type CompanyQuery struct {
	Status        string
	JobID         int64
	ScheduledFrom string
	ScheduledTo   string
	Sort          string
	Page          int
	PageSize      int
}

// CompanyList 返回本企业面试列表，并附带忽略 status 的状态计数。
func (s *Service) CompanyList(ctx context.Context, q CompanyQuery) (*interviews.InterviewListResult, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	status, err := normalizeStatus(q.Status)
	if err != nil {
		return nil, err
	}
	scheduledFrom, err := parseQueryTime(q.ScheduledFrom, "scheduled_from")
	if err != nil {
		return nil, err
	}
	scheduledTo, err := parseQueryTime(q.ScheduledTo, "scheduled_to")
	if err != nil {
		return nil, err
	}
	sortField, sortDir, err := normalizeSort(q.Sort)
	if err != nil {
		return nil, err
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)

	filter := repo.CompanyFilter{
		CompanyID:     companyID,
		Status:        status,
		JobID:         q.JobID,
		ScheduledFrom: scheduledFrom,
		ScheduledTo:   scheduledTo,
		SortField:     sortField,
		SortDir:       sortDir,
		Page:          page,
		PageSize:      pageSize,
	}
	records, total, err := repo.ListForCompany(ctx, filter)
	if err != nil {
		return nil, errInternal("面试列表查询失败")
	}
	counts, err := repo.StatsForCompany(ctx, filter)
	if err != nil {
		return nil, errInternal("面试状态统计失败")
	}

	list := make([]interviews.InterviewSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleCompany))
	}
	return &interviews.InterviewListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Stats: &interviews.InterviewStats{
			Pending:   counts[statusPending],
			Confirmed: counts[statusConfirmed],
			Completed: counts[statusCompleted],
			Cancelled: counts[statusCancelled],
		},
	}, nil
}

// CompanyGet 返回企业端面试详情，跨企业/跨租户一律 404。
func (s *Service) CompanyGet(ctx context.Context, id int64) (*interviews.Interview, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return detailOf(record, roleCompany), nil
}

// CompanyComplete 标记 confirmed -> completed，feedback 必填 2-2000。
func (s *Service) CompanyComplete(ctx context.Context, id int64, feedback string) (*interviews.InterviewAction, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if record.Status != statusConfirmed {
		return nil, errConflict("仅已确认的面试可以标记完成")
	}
	feedback = strings.TrimSpace(feedback)
	if length := utf8.RuneCountInString(feedback); length < 2 || length > 2000 {
		return nil, errValidation([]interviews.FieldError{
			field("feedback", "invalid_length", "feedback 长度必须为 2-2000 个字符"),
		})
	}
	if err = repo.Complete(ctx, id, companyID, feedback, repo.NowString()); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			return nil, errConflict("仅已确认的面试可以标记完成")
		}
		return nil, errInternal("完成面试失败")
	}
	record.Status = statusCompleted
	return actionOf(record, statusCompleted), nil
}

// CompanyCancel 取消本企业面试；已 cancelled 幂等返回 200。
func (s *Service) CompanyCancel(ctx context.Context, id int64, reason string) (*interviews.InterviewAction, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.cancel(ctx, record, strings.TrimSpace(reason), true, companyID)
}

// CompanyUpdate 改期：事务内取消旧记录并新建同轮次 pending 记录，返回新记录。
func (s *Service) CompanyUpdate(ctx context.Context, id int64, req interviews.InterviewUpdateRequest) (*interviews.Interview, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if record.Status != statusPending && record.Status != statusConfirmed {
		return nil, errConflict("已完成或已取消的面试不能改期")
	}

	merged, scheduled, fields := normalizeUpdate(record, req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if err = ensureNoConflict(ctx, companyID, id, scheduled, merged.DurationMinutes); err != nil {
		return nil, err
	}

	now := repo.NowString()
	data := g.Map{
		"job_apply_id":     record.JobApplyID,
		"job_id":           record.JobID,
		"company_id":       record.CompanyID,
		"user_id":          record.UserID,
		"round":            record.Round,
		"type":             merged.Type,
		"status":           statusPending,
		"scheduled_at":     scheduled.UTC().Format(dbTimeLayout),
		"location":         merged.Location,
		"meeting_url":      merged.MeetingURL,
		"contact_name":     record.ContactName,
		"contact_mobile":   record.ContactMobile,
		"remark":           merged.Remark,
		"duration_minutes": merged.DurationMinutes,
		"canceled_reason":  "",
		"created_at":       now,
		"updated_at":       now,
	}
	newID, err := repo.Reschedule(ctx, id, companyID, data, now)
	if err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			return nil, errConflict("已完成或已取消的面试不能改期")
		}
		return nil, errInternal("面试改期失败")
	}

	newRecord, err := repo.GetForCompany(ctx, newID, companyID)
	if err != nil {
		return nil, errInternal("面试查询失败")
	}
	if newRecord == nil {
		return nil, errNotFound()
	}

	// 改期事务已提交：通知失败只记日志，不影响改期结果。
	if err = notification.NewService().Notify(ctx, notification.NotifyInput{
		ReceiverType: noticeReceiverUser,
		ReceiverID:   newRecord.UserID,
		BizType:      noticeBizInterview,
		Title:        noticeTitleInterviewChange,
		Content:      fmt.Sprintf("「%s」第 %d 轮面试时间已调整", newRecord.JobTitle, newRecord.Round),
		LinkType:     noticeLinkInterview,
		LinkValue:    strconv.FormatInt(newRecord.ID, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify user interview rescheduled: %v", err)
	}
	return detailOf(newRecord, roleCompany), nil
}

type mergedFields struct {
	Type            string
	Location        string
	MeetingURL      string
	Remark          string
	DurationMinutes int
}

// normalizeUpdate 合并未传字段并校验合并后的完整状态。
func normalizeUpdate(record *repo.Record, req interviews.InterviewUpdateRequest) (mergedFields, time.Time, []interviews.FieldError) {
	var fields []interviews.FieldError

	merged := mergedFields{
		Type:            record.Type,
		Location:        record.Location,
		MeetingURL:      record.MeetingURL,
		Remark:          record.Remark,
		DurationMinutes: record.DurationMinutes,
	}
	if req.Type != nil {
		merged.Type = strings.TrimSpace(*req.Type)
	}
	if req.Location != nil {
		merged.Location = strings.TrimSpace(*req.Location)
	}
	if req.MeetingURL != nil {
		merged.MeetingURL = strings.TrimSpace(*req.MeetingURL)
	}
	if req.Remark != nil {
		merged.Remark = strings.TrimSpace(*req.Remark)
	}
	if req.DurationMinutes != nil {
		merged.DurationMinutes = *req.DurationMinutes
	}

	scheduled, ok := parseDBTime(record.ScheduledAt)
	if !ok {
		fields = append(fields, field("scheduled_at", "invalid_format", "scheduled_at 数据不合法"))
	}
	if req.ScheduledAt != nil {
		value := strings.TrimSpace(*req.ScheduledAt)
		parsed, err := time.Parse(time.RFC3339, value)
		switch {
		case err != nil:
			fields = append(fields, field("scheduled_at", "invalid_format", "scheduled_at 必须是 RFC3339 时间"))
		case !parsed.After(time.Now()):
			fields = append(fields, field("scheduled_at", "must_be_future", "scheduled_at 必须在未来"))
		default:
			scheduled = parsed
		}
	}

	if !typeValues[merged.Type] {
		fields = append(fields, field("type", "invalid", "type 只能是 onsite/video/phone"))
	}
	if merged.DurationMinutes < 15 || merged.DurationMinutes > 480 {
		fields = append(fields, field("duration_minutes", "invalid", "duration_minutes 必须为 15-480"))
	}
	if utf8.RuneCountInString(merged.Location) > 200 {
		fields = append(fields, field("location", "too_long", "location 最多 200 个字符"))
	}
	if merged.Type == typeOnsite && merged.Location == "" {
		fields = append(fields, field("location", "required", "现场面试必须填写 location"))
	}
	if merged.MeetingURL != "" && !validURL(merged.MeetingURL) {
		fields = append(fields, field("meeting_url", "invalid_url", "meeting_url 必须是合法 URL"))
	}
	if merged.Type == typeVideo && merged.MeetingURL == "" {
		fields = append(fields, field("meeting_url", "required", "视频面试必须填写 meeting_url"))
	}
	if utf8.RuneCountInString(merged.Remark) > 500 {
		fields = append(fields, field("remark", "too_long", "remark 最多 500 个字符"))
	}
	return merged, scheduled, fields
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// AdminQuery 是后台面试列表条件。
type AdminQuery struct {
	CompanyID     int64
	Status        string
	ScheduledFrom string
	ScheduledTo   string
	Page          int
	PageSize      int
}

// AdminList 返回后台面试列表，只读、不带 stats，也不返回 feedback 正文。
func (s *Service) AdminList(ctx context.Context, q AdminQuery) (*interviews.InterviewListResult, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status, err := normalizeStatus(q.Status)
	if err != nil {
		return nil, err
	}
	scheduledFrom, err := parseQueryTime(q.ScheduledFrom, "scheduled_from")
	if err != nil {
		return nil, err
	}
	scheduledTo, err := parseQueryTime(q.ScheduledTo, "scheduled_to")
	if err != nil {
		return nil, err
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	records, total, err := repo.ListForAdmin(ctx, repo.AdminFilter{
		CompanyID:     q.CompanyID,
		Status:        status,
		ScheduledFrom: scheduledFrom,
		ScheduledTo:   scheduledTo,
		Page:          page,
		PageSize:      pageSize,
	})
	if err != nil {
		return nil, errInternal("后台面试查询失败")
	}
	list := make([]interviews.InterviewSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleAdmin))
	}
	return &interviews.InterviewListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ---------------------------------------------------------------------------
// 取消公共逻辑
// ---------------------------------------------------------------------------

func (s *Service) cancel(ctx context.Context, record *repo.Record, reason string, byCompany bool, ownerID int64) (*interviews.InterviewAction, error) {
	if record.Status == statusCancelled {
		return actionOf(record, statusCancelled), nil
	}
	if record.Status == statusCompleted {
		return nil, errConflict("已完成的面试不可取消")
	}
	if record.Status != statusPending && record.Status != statusConfirmed {
		return nil, errConflict("当前面试状态不允许取消")
	}
	if length := utf8.RuneCountInString(reason); length < 2 || length > 200 {
		return nil, errValidation([]interviews.FieldError{
			field("reason", "invalid_length", "reason 长度必须为 2-200 个字符"),
		})
	}

	var err error
	if byCompany {
		err = repo.CancelForCompany(ctx, record.ID, ownerID, reason, repo.NowString())
	} else {
		err = repo.CancelForUser(ctx, record.ID, ownerID, reason, repo.NowString())
	}
	if err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			var latest *repo.Record
			if byCompany {
				latest, err = repo.GetForCompany(ctx, record.ID, ownerID)
			} else {
				latest, err = repo.GetForUser(ctx, record.ID, ownerID)
			}
			if err == nil && latest != nil && latest.Status == statusCancelled {
				return actionOf(latest, statusCancelled), nil
			}
			return nil, errConflict("当前面试状态不允许取消")
		}
		return nil, errInternal("取消面试失败")
	}
	record.Status = statusCancelled

	// 取消事务已提交：通知对端失败只记日志，不影响取消结果。
	if byCompany {
		if err = notification.NewService().Notify(ctx, notification.NotifyInput{
			ReceiverType: noticeReceiverUser,
			ReceiverID:   record.UserID,
			BizType:      noticeBizInterview,
			Title:        noticeTitleInterviewChange,
			Content:      fmt.Sprintf("「%s」第 %d 轮面试已取消", record.JobTitle, record.Round),
			LinkType:     noticeLinkInterview,
			LinkValue:    strconv.FormatInt(record.ID, 10),
		}); err != nil {
			g.Log().Warningf(ctx, "notify user interview cancelled: %v", err)
		}
	} else if err = notification.NewService().NotifyCompanyOwner(ctx, notification.CompanyEventInput{
		CompanyID: record.CompanyID,
		BizType:   noticeBizInterview,
		Title:     noticeTitleInterviewChange,
		Content:   fmt.Sprintf("「%s」第 %d 轮面试已被求职者取消", record.JobTitle, record.Round),
		LinkType:  noticeLinkInterview,
		LinkValue: strconv.FormatInt(record.ID, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify company interview cancelled: %v", err)
	}
	return actionOf(record, statusCancelled), nil
}

// ---------------------------------------------------------------------------
// DTO 组装
// ---------------------------------------------------------------------------

func detailOf(record *repo.Record, role string) *interviews.Interview {
	detail := &interviews.Interview{
		InterviewSummary: summaryOf(*record, role),
		Remark:           nullableString(record.Remark),
		CreatedAt:        formatTime(record.CreatedAt),
		UpdatedAt:        formatTime(record.UpdatedAt),
	}
	if role == roleCompany || role == roleAdmin {
		detail.Feedback = nullableString(record.Feedback)
	}
	return detail
}

func summaryOf(record repo.Record, _ string) interviews.InterviewSummary {
	return interviews.InterviewSummary{
		ID:            record.ID,
		ApplicationID: record.JobApplyID,
		Job: interviews.JobRef{
			ID:     record.JobID,
			Title:  record.JobTitle,
			Status: record.JobStatus,
		},
		Company: interviews.CompanyBrief{
			ID:        record.CompanyID,
			Name:      record.CompanyName,
			ShortName: record.CompanyShort,
		},
		Candidate: interviews.CandidateBrief{
			UserID:       record.UserID,
			Nickname:     record.CandidateNickname,
			Realname:     nullableString(record.CandidateRealname),
			MobileMasked: maskMobile(record.CandidateMobile),
		},
		Round:           record.Round,
		Type:            record.Type,
		ScheduledAt:     formatTime(record.ScheduledAt),
		DurationMinutes: record.DurationMinutes,
		Status:          record.Status,
		Location:        nullableString(record.Location),
		MeetingURL:      nullableString(record.MeetingURL),
		ConfirmedAt:     optionalTime(record.ConfirmedAt),
		CanceledReason:  nullableString(record.CanceledReason),
	}
}

func actionOf(record *repo.Record, status string) *interviews.InterviewAction {
	return &interviews.InterviewAction{
		ID:          record.ID,
		Status:      status,
		ScheduledAt: formatTime(record.ScheduledAt),
	}
}

// ---------------------------------------------------------------------------
// 查询参数与时间辅助
// ---------------------------------------------------------------------------

func normalizeStatus(raw string) (string, error) {
	status := strings.TrimSpace(raw)
	if status != "" && !statusValues[status] {
		return "", errValidation([]interviews.FieldError{
			field("status", "invalid", "status 取值不合法"),
		})
	}
	return status, nil
}

func parseQueryTime(raw, name string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02", value, time.UTC)
		if err != nil {
			return "", errValidation([]interviews.FieldError{
				field(name, "invalid_format", name+" 必须是 RFC3339 时间"),
			})
		}
	}
	return parsed.UTC().Format(dbTimeLayout), nil
}

// normalizeSort 只接受 scheduled_at / created_at 与 asc/desc，默认 scheduled_at asc。
func normalizeSort(raw string) (string, string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "scheduled_at", "ASC", nil
	}
	direction := "ASC"
	if strings.HasPrefix(value, "-") {
		value = strings.TrimSpace(strings.TrimPrefix(value, "-"))
		direction = "DESC"
	} else if index := strings.IndexByte(value, ','); index >= 0 {
		if dir := strings.TrimSpace(value[index+1:]); dir != "" {
			switch strings.ToLower(dir) {
			case "asc":
				direction = "ASC"
			case "desc":
				direction = "DESC"
			default:
				return "", "", errValidation([]interviews.FieldError{
					field("sort", "invalid", "sort 方向只能是 asc 或 desc"),
				})
			}
		}
		value = strings.TrimSpace(value[:index])
	} else {
		parts := strings.Fields(value)
		if len(parts) > 1 {
			switch strings.ToLower(parts[1]) {
			case "asc":
				direction = "ASC"
			case "desc":
				direction = "DESC"
			default:
				return "", "", errValidation([]interviews.FieldError{
					field("sort", "invalid", "sort 方向只能是 asc 或 desc"),
				})
			}
			value = parts[0]
		}
	}
	switch value {
	case "scheduled_at", "created_at":
		return value, direction, nil
	default:
		return "", "", errValidation([]interviews.FieldError{
			field("sort", "invalid", "sort 只支持 scheduled_at 或 created_at"),
		})
	}
}

func parseDBTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	if parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC); err == nil {
		return parsed, true
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, true
	}
	return time.Time{}, false
}

func formatTime(value string) string {
	parsed, ok := parseDBTime(value)
	if !ok {
		return ""
	}
	return parsed.In(cst).Format(time.RFC3339)
}

func optionalTime(value string) *string {
	formatted := formatTime(value)
	if formatted == "" {
		return nil
	}
	return &formatted
}

func nullableString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func maskMobile(mobile string) *string {
	mobile = strings.TrimSpace(mobile)
	if mobile == "" {
		return nil
	}
	runes := []rune(mobile)
	if len(runes) <= 7 {
		masked := strings.Repeat("*", len(runes))
		return &masked
	}
	masked := string(runes[:3]) + "****" + string(runes[len(runes)-4:])
	return &masked
}
