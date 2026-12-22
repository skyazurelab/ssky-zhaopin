package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/api/v1/applications"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/modules/jobpost"
	"recruit/server/internal/modules/notification"
	"recruit/server/internal/modules/resume"
	repo "recruit/server/internal/repository/application"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

const (
	statusSubmitted     = "submitted"
	statusViewed        = "viewed"
	statusCommunicating = "communicating"
	statusInterviewing  = "interviewing"
	statusOffered       = "offered"
	statusRejected      = "rejected"
	statusWithdrawn     = "withdrawn"

	sourceMiniapp = "miniapp"

	roleApp     = "app"
	roleCompany = "company"
	roleAdmin   = "admin"

	dbTimeLayout = "2006-01-02 15:04:05"

	// 投递事件站内信文案与跳转口径，供 M3-T3 事件接线复用。
	noticeTitleApplyReceived = "收到新的投递"
	noticeTitleApplyStatus   = "投递状态更新"

	noticeBizApplication  = "application"
	noticeLinkApplication = "application"
	noticeReceiverUser    = "user"
)

var (
	cst = time.FixedZone("CST", 8*3600)

	statusValues = map[string]bool{
		statusSubmitted: true, statusViewed: true, statusCommunicating: true,
		statusInterviewing: true, statusOffered: true, statusRejected: true,
		statusWithdrawn: true,
	}

	// 站内信面向求职者，状态需转成中文文案，避免出现 submitted/withdrawn 之类枚举值。
	statusLabels = map[string]string{
		statusSubmitted:     "已投递",
		statusViewed:        "已查看",
		statusCommunicating: "沟通中",
		statusInterviewing:  "面试中",
		statusOffered:       "已录用",
		statusRejected:      "不合适",
		statusWithdrawn:     "已撤回",
	}

	// 企业端可提交的目标状态。
	companyTargets = map[string]bool{
		statusViewed: true, statusCommunicating: true, statusInterviewing: true,
		statusOffered: true, statusRejected: true,
	}

	// 状态机允许的正向迁移。
	transitions = map[string]map[string]bool{
		statusSubmitted: {
			statusViewed:        true,
			statusCommunicating: true,
		},
		statusViewed: {
			statusCommunicating: true,
			statusRejected:      true,
		},
		statusCommunicating: {
			statusInterviewing: true,
			statusRejected:     true,
		},
		statusInterviewing: {
			statusOffered:  true,
			statusRejected: true,
		},
	}

	// 求职者可撤回的状态。
	withdrawable = map[string]bool{
		statusSubmitted: true, statusViewed: true, statusCommunicating: true,
	}
)

// Service 承载投递域的校验、状态机与 DTO 组装逻辑。
type Service struct {
	// createCache 保存投递创建的幂等结果，key 含租户、用户与 Idempotency-Key，TTL 24h。
	createCache *gcache.Cache
}

// NewService 创建投递服务。
func NewService() *Service {
	return &Service{createCache: gcache.New()}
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
func errValidation(fields []applications.FieldError) error {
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
		return 0, errForbidden("仅求职者可操作投递")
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

// Create 校验简历与职位后创建投递；同 Idempotency-Key 24h 内返回首次结果。
func (s *Service) Create(ctx context.Context, req applications.ApplicationCreateRequest, idempotencyKey string) (*applications.ApplicationDetail, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	if fields := validateCreate(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}

	idempotencyKey = strings.ToLower(strings.TrimSpace(idempotencyKey))
	cacheKey := tenantctx.Key(ctx, fmt.Sprintf("application:create:%d:%s", userID, idempotencyKey))
	if cached, cacheErr := s.createCache.Get(ctx, cacheKey); cacheErr == nil && !cached.IsNil() {
		var result applications.ApplicationDetail
		if structErr := cached.Struct(&result); structErr == nil && result.ID > 0 {
			return &result, nil
		}
	}

	resumeObject, err := resume.NewService().GetMine(ctx, req.ResumeID)
	if err != nil {
		return nil, err
	}
	if resumeObject.Status != "active" {
		return nil, errValidation([]applications.FieldError{{
			Field: "resume_id", Code: "invalid", Message: "简历已封禁，不能用于投递",
		}})
	}

	jobDetail, err := jobpost.NewService().Detail(ctx, req.JobID)
	if err != nil {
		if errorCode(err) == consts.CodeNotFound {
			return nil, errValidation([]applications.FieldError{{
				Field: "job_id", Code: "invalid", Message: "职位已下线、已过期或企业停用",
			}})
		}
		return nil, err
	}
	companyID := jobDetail.Job.Company.ID

	exists, err := repo.ExistsByJobUser(ctx, req.JobID, userID)
	if err != nil {
		return nil, errInternal("投递查重失败")
	}
	if exists {
		return nil, errConflict("已投递过该职位")
	}

	now := repo.NowString()
	id, err := repo.CreateWithLog(ctx,
		g.Map{
			"job_id":         req.JobID,
			"company_id":     companyID,
			"user_id":        userID,
			"resume_id":      req.ResumeID,
			"source":         sourceMiniapp,
			"status":         statusSubmitted,
			"last_action_at": now,
			"company_remark": "",
			"user_remark":    strings.TrimSpace(req.Remark),
			"created_at":     now,
			"updated_at":     now,
		},
		g.Map{
			"from_status":   "",
			"to_status":     statusSubmitted,
			"operator_type": "user",
			"operator_id":   userID,
			"remark":        "提交投递",
			"created_at":    now,
			"updated_at":    now,
		},
	)
	if err != nil {
		if errors.Is(err, repo.ErrDuplicate) {
			return nil, errConflict("已投递过该职位")
		}
		return nil, errInternal("投递创建失败")
	}

	detail, err := s.getForUser(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	_ = s.createCache.Set(ctx, cacheKey, *detail, 24*time.Hour)

	// 主业务已提交：通知失败只记日志，不影响投递创建结果。
	if err = notification.NewService().NotifyCompanyOwner(ctx, notification.CompanyEventInput{
		CompanyID: companyID,
		BizType:   noticeBizApplication,
		Title:     noticeTitleApplyReceived,
		Content:   fmt.Sprintf("「%s」收到新的投递", jobDetail.Job.Title),
		LinkType:  noticeLinkApplication,
		LinkValue: strconv.FormatInt(detail.ID, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify company new application: %v", err)
	}
	return detail, nil
}

func validateCreate(req applications.ApplicationCreateRequest) []applications.FieldError {
	var fields []applications.FieldError
	if req.JobID <= 0 {
		fields = append(fields, applications.FieldError{Field: "job_id", Code: "required", Message: "job_id 必须为正整数"})
	}
	if req.ResumeID <= 0 {
		fields = append(fields, applications.FieldError{Field: "resume_id", Code: "required", Message: "resume_id 必须为正整数"})
	}
	if utf8.RuneCountInString(req.Remark) > 200 {
		fields = append(fields, applications.FieldError{Field: "remark", Code: "too_long", Message: "投递留言最多 200 个字符"})
	}
	return fields
}

// ValidateIdempotencyKey 校验创建投递所需的 Idempotency-Key（8-64 字符，按小写规范化后比较）。
func ValidateIdempotencyKey(key string) error {
	length := utf8.RuneCountInString(strings.ToLower(strings.TrimSpace(key)))
	if length < 8 || length > 64 {
		return errValidation([]applications.FieldError{{
			Field: "Idempotency-Key", Code: "invalid_length", Message: "Idempotency-Key 长度必须为 8-64 个字符",
		}})
	}
	return nil
}

// ---------------------------------------------------------------------------
// C 端查询
// ---------------------------------------------------------------------------

// ListMine 返回本人投递列表。
func (s *Service) ListMine(ctx context.Context, status string, page, pageSize int) (*applications.ApplicationListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !statusValues[status] {
		return nil, errValidation([]applications.FieldError{{
			Field: "status", Code: "invalid", Message: "status 取值不合法",
		}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListMine(ctx, userID, status, page, pageSize)
	if err != nil {
		return nil, errInternal("投递列表查询失败")
	}
	list := make([]applications.ApplicationSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleApp))
	}
	return &applications.ApplicationListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetMine 返回本人投递详情；跨用户/跨租户一律 404。
func (s *Service) GetMine(ctx context.Context, id int64) (*applications.ApplicationDetail, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	return s.getForUser(ctx, id, userID)
}

func (s *Service) getForUser(ctx context.Context, id, userID int64) (*applications.ApplicationDetail, error) {
	record, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.detailOf(ctx, record, roleApp)
}

// Withdraw 撤回本人投递。
func (s *Service) Withdraw(ctx context.Context, id int64, reason string) (*applications.ApplicationActionResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > 200 {
		return nil, errValidation([]applications.FieldError{{
			Field: "reason", Code: "too_long", Message: "撤回原因最多 200 个字符",
		}})
	}
	record, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if !withdrawable[record.Status] {
		return nil, errConflict("当前状态不允许撤回")
	}
	now := repo.NowString()
	if err = repo.Withdraw(ctx, id, userID, record.Status, reason, now); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			return nil, errConflict("当前状态不允许撤回")
		}
		return nil, errInternal("撤回投递失败")
	}

	// 撤回事务已提交：通知失败只记日志，不影响撤回结果。
	if err = notification.NewService().Notify(ctx, notification.NotifyInput{
		ReceiverType: noticeReceiverUser,
		ReceiverID:   record.UserID,
		BizType:      noticeBizApplication,
		Title:        noticeTitleApplyStatus,
		Content:      fmt.Sprintf("投递「%s」状态更新为 %s", record.JobTitle, statusLabel(statusWithdrawn)),
		LinkType:     noticeLinkApplication,
		LinkValue:    strconv.FormatInt(id, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify user application withdrawn: %v", err)
	}
	return &applications.ApplicationActionResult{
		ID:           id,
		Status:       statusWithdrawn,
		LastActionAt: formatTime(now),
	}, nil
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

// CompanyQuery 是企业端投递列表条件。
type CompanyQuery struct {
	Status      string
	JobID       int64
	Keyword     string
	UnreadOnly  bool
	AppliedFrom string
	AppliedTo   string
	Sort        string
	Page        int
	PageSize    int
}

// CompanyList 返回本企业投递列表，并附带忽略 status 的状态计数。
func (s *Service) CompanyList(ctx context.Context, q CompanyQuery) (*applications.ApplicationListResult, error) {
	companyID, _, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(q.Status)
	if status != "" && !statusValues[status] {
		return nil, errValidation([]applications.FieldError{{
			Field: "status", Code: "invalid", Message: "status 取值不合法",
		}})
	}
	appliedFrom, err := parseQueryTime(q.AppliedFrom, "applied_from")
	if err != nil {
		return nil, err
	}
	appliedTo, err := parseQueryTime(q.AppliedTo, "applied_to")
	if err != nil {
		return nil, err
	}
	sortField, sortDir := normalizeSort(q.Sort)
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)

	records, total, err := repo.ListForCompany(ctx, repo.CompanyFilter{
		CompanyID:   companyID,
		Status:      status,
		JobID:       q.JobID,
		Keyword:     q.Keyword,
		UnreadOnly:  q.UnreadOnly,
		AppliedFrom: appliedFrom,
		AppliedTo:   appliedTo,
		SortField:   sortField,
		SortDir:     sortDir,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return nil, errInternal("投递列表查询失败")
	}
	counts, err := repo.StatsForCompany(ctx, companyID)
	if err != nil {
		return nil, errInternal("投递状态统计失败")
	}

	list := make([]applications.ApplicationSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleCompany))
	}
	return &applications.ApplicationListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Stats: &applications.ApplicationStats{
			Submitted:     counts[statusSubmitted],
			Viewed:        counts[statusViewed],
			Communicating: counts[statusCommunicating],
			Interviewing:  counts[statusInterviewing],
			Offered:       counts[statusOffered],
			Rejected:      counts[statusRejected],
		},
	}, nil
}

// GetForCompany 纯读企业可见的投递详情：按 tenant_id + id + company_id 查询，
// 跨企业/跨租户返回 404。不触发隐式 viewed、不写日志、不改时间，供面试域等
// 跨域调用复用与企业端详情一致的 DTO。
func (s *Service) GetForCompany(ctx context.Context, id, companyID int64) (*applications.ApplicationDetail, error) {
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.detailOf(ctx, record, roleCompany)
}

// CompanyGet 返回企业端详情，首次查看隐式推进 submitted -> viewed。
//
// 首次查看会扣减简历查看额度；额度不足返回 422，且不推进状态。
func (s *Service) CompanyGet(ctx context.Context, id int64) (*applications.ApplicationDetail, error) {
	companyID, companyUserID, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	// 首次查看该简历消耗套餐额度；额度不足时返回 422，且不推进 submitted -> viewed。
	if _, err = resume.NewService().RecordCompanyView(ctx, companyID, companyUserID, record.ResumeID); err != nil {
		return nil, err
	}
	if record.Status == statusSubmitted {
		now := repo.NowString()
		if err = repo.MarkViewed(ctx, id, companyID, companyUserID, now); err != nil {
			return nil, errInternal("更新投递查看状态失败")
		}
		// 重新读取：并发推进时以库内状态为准，未被本请求推进则 last_action_at 不变。
		record, err = repo.GetForCompany(ctx, id, companyID)
		if err != nil {
			return nil, errInternal("投递查询失败")
		}
		if record == nil {
			return nil, errNotFound()
		}
	}
	return s.detailOf(ctx, record, roleCompany)
}

// CompanyUpdateStatus 按状态机推进投递状态，并在同一事务内写日志。
func (s *Service) CompanyUpdateStatus(ctx context.Context, id int64, status, remark string) (*applications.ApplicationActionResult, error) {
	companyID, companyUserID, err := jobpost.NewService().CompanyActor(ctx)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if !companyTargets[status] {
		return nil, errValidation([]applications.FieldError{{
			Field: "status", Code: "invalid", Message: "status 只能是 viewed/communicating/interviewing/offered/rejected",
		}})
	}
	remark = strings.TrimSpace(remark)
	if utf8.RuneCountInString(remark) > 500 {
		return nil, errValidation([]applications.FieldError{{
			Field: "remark", Code: "too_long", Message: "备注最多 500 个字符",
		}})
	}
	if status == statusRejected && remark == "" {
		return nil, errValidation([]applications.FieldError{{
			Field: "remark", Code: "required", Message: "淘汰时必须填写备注",
		}})
	}

	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if !transitions[record.Status][status] {
		return nil, errConflict("当前状态不允许该操作")
	}

	now := repo.NowString()
	if err = repo.Transition(ctx, id, companyID, record.Status, status, remark, companyUserID, now); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			return nil, errConflict("当前状态不允许该操作")
		}
		return nil, errInternal("更新投递状态失败")
	}

	// 状态迁移事务已提交：通知失败只记日志，不影响状态更新结果。
	if err = notification.NewService().Notify(ctx, notification.NotifyInput{
		ReceiverType: noticeReceiverUser,
		ReceiverID:   record.UserID,
		BizType:      noticeBizApplication,
		Title:        noticeTitleApplyStatus,
		Content:      fmt.Sprintf("投递「%s」状态更新为 %s", record.JobTitle, statusLabel(status)),
		LinkType:     noticeLinkApplication,
		LinkValue:    strconv.FormatInt(id, 10),
	}); err != nil {
		g.Log().Warningf(ctx, "notify user application status: %v", err)
	}
	return &applications.ApplicationActionResult{
		ID:           id,
		Status:       status,
		LastActionAt: formatTime(now),
	}, nil
}

// MarkInterviewing 将投递推进到 interviewing，供面试域在创建面试时调用。
//
// submitted/viewed/communicating -> interviewing 走与 CompanyUpdateStatus 相同的
// 条件更新 + 单条日志路径（operator_type=company，remark=已安排面试）；
// 已经是 interviewing 时幂等返回 nil；其余状态返回 409。
func (s *Service) MarkInterviewing(ctx context.Context, id, companyID int64) error {
	record, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return errInternal("投递查询失败")
	}
	if record == nil {
		return errNotFound()
	}
	if record.Status == statusInterviewing {
		return nil
	}
	// 状态机约定「任意状态 → interviewing」，只要投递未结束即可安排面试。
	if record.Status == statusWithdrawn || record.Status == statusRejected || record.Status == statusOffered {
		return errConflict("当前状态不允许安排面试")
	}

	now := repo.NowString()
	if err = repo.Transition(ctx, id, companyID, record.Status, statusInterviewing, "已安排面试", 0, now); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			// 并发下若目标状态已达成则不报错，保持幂等语义。
			latest, readErr := repo.GetForCompany(ctx, id, companyID)
			if readErr == nil && latest != nil && latest.Status == statusInterviewing {
				return nil
			}
			return errConflict("当前状态不允许安排面试")
		}
		return errInternal("更新投递状态失败")
	}
	return nil
}

// MarkCommunicatingInput 是首次企业回复推进投递的入参。
type MarkCommunicatingInput struct {
	ApplicationID int64
	CompanyID     int64
}

// MarkCommunicating 将投递推进到 communicating，供会话域首次企业回复时调用。
//
// submitted/viewed -> communicating 走条件更新 + 单条日志；已经是
// communicating 时幂等返回 nil；interviewing/offered/rejected/withdrawn 等其他
// 状态不改状态、不写日志，同样返回 nil。跨企业/跨租户返回 404。
func (s *Service) MarkCommunicating(ctx context.Context, in MarkCommunicatingInput) error {
	status, found, err := repo.GetStatusForCompany(ctx, in.ApplicationID, in.CompanyID)
	if err != nil {
		return errInternal("投递查询失败")
	}
	if !found {
		return errNotFound()
	}
	if status == statusCommunicating {
		return nil
	}
	if status != statusSubmitted && status != statusViewed {
		return nil
	}

	now := repo.NowString()
	if err = repo.AdvanceToCommunicating(ctx, in.ApplicationID, in.CompanyID, status, now); err != nil {
		if errors.Is(err, repo.ErrStateConflict) {
			// 并发下状态可能已被别的请求推进：读回后按幂等语义处理。
			_, latestFound, readErr := repo.GetStatusForCompany(ctx, in.ApplicationID, in.CompanyID)
			if readErr != nil {
				return errInternal("投递查询失败")
			}
			if !latestFound {
				return errNotFound()
			}
			return nil
		}
		return errInternal("更新投递状态失败")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// AdminQuery 是后台投递列表条件。
type AdminQuery struct {
	CompanyID int64
	JobID     int64
	Status    string
	Keyword   string
	Page      int
	PageSize  int
}

// AdminList 返回后台投递列表，只读，不带 stats。
func (s *Service) AdminList(ctx context.Context, q AdminQuery) (*applications.ApplicationListResult, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(q.Status)
	if status != "" && !statusValues[status] {
		return nil, errValidation([]applications.FieldError{{
			Field: "status", Code: "invalid", Message: "status 取值不合法",
		}})
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	records, total, err := repo.ListForAdmin(ctx, repo.AdminFilter{
		CompanyID: q.CompanyID,
		JobID:     q.JobID,
		Status:    status,
		Keyword:   q.Keyword,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, errInternal("后台投递查询失败")
	}
	list := make([]applications.ApplicationSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], roleAdmin))
	}
	return &applications.ApplicationListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台投递详情；不扣额度、不改状态、不写日志。
func (s *Service) AdminGet(ctx context.Context, id int64) (*applications.ApplicationDetail, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	record, err := repo.Get(ctx, id)
	if err != nil {
		return nil, errInternal("投递查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.detailOf(ctx, record, roleAdmin)
}

// ---------------------------------------------------------------------------
// DTO 组装
// ---------------------------------------------------------------------------

func (s *Service) detailOf(ctx context.Context, record *repo.Record, role string) (*applications.ApplicationDetail, error) {
	logs, err := repo.Logs(ctx, record.ID)
	if err != nil {
		return nil, errInternal("投递时间线查询失败")
	}
	detail := &applications.ApplicationDetail{
		ApplicationSummary: summaryOf(*record, role),
		ResumeID:           record.ResumeID,
		UserRemark:         nullableString(record.UserRemark),
		Resume:             resumeSnapshot(*record, role == roleApp || role == roleAdmin || record.Status != statusSubmitted),
		Events:             make([]applications.ApplicationEvent, 0, len(logs)),
	}
	if role == roleCompany || role == roleAdmin {
		detail.CompanyRemark = nullableString(record.CompanyRemark)
	}
	for i := range logs {
		detail.Events = append(detail.Events, eventOf(logs[i]))
	}
	return detail, nil
}

func summaryOf(record repo.Record, role string) applications.ApplicationSummary {
	candidate := applications.Candidate{
		UserID:       record.UserID,
		Nickname:     record.UserNickname,
		AvatarURL:    nullableString(record.UserAvatar),
		MobileMasked: maskMobile(record.ResumeMobile),
	}
	if role == roleCompany || role == roleAdmin {
		candidate.Realname = nullableString(record.ResumeName)
	}
	return applications.ApplicationSummary{
		ID: record.ID,
		Job: applications.JobRef{
			ID:     record.JobID,
			Title:  record.JobTitle,
			Status: record.JobStatus,
		},
		Company: applications.CompanyBrief{
			ID:        record.CompanyID,
			Name:      record.CompanyName,
			ShortName: record.CompanyShort,
		},
		Status:       record.Status,
		Source:       record.Source,
		Candidate:    candidate,
		IsUnread:     role != roleApp && record.Status == statusSubmitted,
		LastActionAt: optionalTime(record.LastActionAt),
		CreatedAt:    formatTime(record.CreatedAt),
	}
}

func resumeSnapshot(record repo.Record, full bool) *applications.ResumeSnapshot {
	snapshot := &applications.ResumeSnapshot{ID: record.ResumeID, Title: record.ResumeTitle}
	if !full {
		return snapshot
	}
	years := float64(record.ResumeWorkYears)
	snapshot.Name = nullableString(record.ResumeName)
	snapshot.Gender = nullableString(record.ResumeGender)
	snapshot.Age = ageOf(record.ResumeBirthDate, time.Now())
	snapshot.EducationLevel = nullableString(record.ResumeEducationLevel)
	snapshot.ExperienceYears = &years
	return snapshot
}

func eventOf(row repo.Log) applications.ApplicationEvent {
	event := applications.ApplicationEvent{
		ID:           row.ID,
		ToStatus:     row.ToStatus,
		OperatorType: row.OperatorType,
		Remark:       nullableString(row.Remark),
		CreatedAt:    formatTime(row.CreatedAt),
	}
	if row.FromStatus != "" {
		from := row.FromStatus
		event.FromStatus = &from
	}
	return event
}

// ---------------------------------------------------------------------------
// 查询参数与时间辅助
// ---------------------------------------------------------------------------

func parseQueryTime(raw, field string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02", value, time.UTC)
		if err != nil {
			return "", errValidation([]applications.FieldError{{
				Field: field, Code: "invalid_format", Message: field + " 必须是 RFC3339 时间",
			}})
		}
	}
	return parsed.UTC().Format(dbTimeLayout), nil
}

// normalizeSort 只接受 created_at / last_action_at 两列与 asc/desc，非法值回落到默认。
func normalizeSort(raw string) (string, string) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "created_at", "DESC"
	}
	if index := strings.IndexByte(value, ','); index >= 0 {
		value = strings.TrimSpace(value[:index])
	}
	direction := "DESC"
	if strings.HasPrefix(value, "-") {
		value = strings.TrimSpace(strings.TrimPrefix(value, "-"))
	} else {
		parts := strings.Fields(value)
		if len(parts) == 0 {
			return "created_at", "DESC"
		}
		if len(parts) > 1 {
			switch strings.ToLower(parts[1]) {
			case "asc":
				direction = "ASC"
			case "desc":
				direction = "DESC"
			default:
				return "created_at", "DESC"
			}
		}
	}
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return "created_at", "DESC"
	}
	field := parts[0]
	if field != "created_at" && field != "last_action_at" {
		return "created_at", "DESC"
	}
	return field, direction
}

func formatTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, value)
	}
	if err != nil {
		return ""
	}
	return parsed.In(cst).Format(time.RFC3339)
}

// statusLabel 把投递状态码转成面向求职者的中文文案，未知状态原样返回。
func statusLabel(status string) string {
	if label, ok := statusLabels[status]; ok {
		return label
	}
	return status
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

func ageOf(birthDate string, now time.Time) *int {
	value := strings.TrimSpace(birthDate)
	if len(value) < 10 {
		return nil
	}
	birth, err := time.ParseInLocation("2006-01-02", value[:10], time.UTC)
	if err != nil {
		return nil
	}
	age := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		age--
	}
	if age < 0 {
		return nil
	}
	return &age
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
