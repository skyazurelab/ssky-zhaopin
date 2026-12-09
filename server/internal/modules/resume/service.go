package resume

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apiresumes "recruit/server/api/v1/resumes"
	"recruit/server/internal/authn"
	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	"recruit/server/internal/modules/moderation"
	filerepo "recruit/server/internal/repository/file"
	quotarepo "recruit/server/internal/repository/quota"
	repo "recruit/server/internal/repository/resume"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

const (
	statusActive  = "active"
	statusBlocked = "blocked"

	purposeResumeAttachment = "resume_attachment"
	ownerTypeUser           = "user"

	maxResumesPerUser = 10
	maxAttachments    = 5

	talentListRateLimit   = 30
	talentDetailRateLimit = 60

	dbTimeLayout = "2006-01-02 15:04:05"
)

var (
	cst           = time.FixedZone("CST", 8*3600)
	mobilePattern = regexp.MustCompile(`^1[3-9][0-9]{9}$`)
	cityPattern   = regexp.MustCompile(`^[0-9]{6}$`)

	genderValues    = map[string]bool{"male": true, "female": true, "undisclosed": true}
	educationValues = map[string]bool{
		"none": true, "high_school": true, "associate": true,
		"bachelor": true, "master": true, "doctor": true,
	}
	jobStatusValues = map[string]bool{"looking": true, "open": true, "not_looking": true}
)

// Service 承载简历域的校验、状态与 DTO 组装逻辑。
type Service struct{}

// NewService 创建简历服务。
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
func errValidation(fields []apiresumes.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", map[string]any{"errors": fields})
}
func errConflict(message string) error {
	if message == "" {
		message = "当前状态不允许该操作"
	}
	return resp.NewError(consts.CodeConflict, message)
}

// errQuotaExceeded 按契约返回 422 + data.errors[0].code=quota_exceeded。
func errQuotaExceeded(field, message string) error {
	return errValidation([]apiresumes.FieldError{{Field: field, Code: "quota_exceeded", Message: message}})
}
func errInternal(message string) error {
	return resp.NewError(consts.CodeInternal, message)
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
		return 0, errForbidden("仅求职者可操作简历")
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return 0, errForbidden("登录主体无效")
	}
	return id, nil
}

// companyActor 返回企业 ID 与企业账号 ID。
//
// 兼容登录域可能签发的三种 subject：
//   - company:{company_id}
//   - company_user:{company_id}:{company_user_id}
//   - 纯数字（企业主账号/子账号 ID，没有 company_user 表可查时 company_id 取同值）
//
// 额度系统与 company_user 映射接入前，这个约定作为已知限制记录。
func companyActor(ctx context.Context) (companyID, companyUserID int64, err error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, 0, errUnauthorized()
	}
	if principal.Scope != consts.ScopeCompany {
		return 0, 0, errForbidden("仅企业账号可访问人才库")
	}
	subject := strings.TrimSpace(principal.Subject)
	if strings.HasPrefix(subject, "company_user:") {
		parts := strings.Split(strings.TrimPrefix(subject, "company_user:"), ":")
		if len(parts) == 2 {
			companyID, err = parsePositiveID(parts[0])
			if err != nil {
				return 0, 0, errForbidden("企业身份无效")
			}
			companyUserID, err = parsePositiveID(parts[1])
			if err != nil {
				return 0, 0, errForbidden("企业身份无效")
			}
			return companyID, companyUserID, nil
		}
		id, parseErr := parsePositiveID(parts[len(parts)-1])
		if parseErr != nil {
			return 0, 0, errForbidden("企业身份无效")
		}
		return id, id, nil
	}
	if strings.HasPrefix(subject, "company:") {
		id, parseErr := parsePositiveID(strings.TrimPrefix(subject, "company:"))
		if parseErr != nil {
			return 0, 0, errForbidden("企业身份无效")
		}
		return id, 0, nil
	}
	id, parseErr := parsePositiveID(subject)
	if parseErr != nil {
		return 0, 0, errForbidden("企业身份无效")
	}
	return id, id, nil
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
// C 端列表 / 详情
// ---------------------------------------------------------------------------

// ListMine 返回本人简历列表。
func (s *Service) ListMine(ctx context.Context, keyword string, page, pageSize int) (*apiresumes.ResumeListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListByUser(ctx, userID, keyword, page, pageSize)
	if err != nil {
		return nil, errInternal("简历列表查询失败")
	}
	now := time.Now()
	list := make([]apiresumes.ResumeSummary, 0, len(rows))
	for i := range rows {
		list = append(list, summaryOf(rows[i], now))
	}
	return &apiresumes.ResumeListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetMine 返回本人简历详情；跨用户/跨租户一律 404。
func (s *Service) GetMine(ctx context.Context, id int64) (*apiresumes.Resume, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	return s.getForUser(ctx, id, userID)
}

func (s *Service) getForUser(ctx context.Context, id, userID int64) (*apiresumes.Resume, error) {
	row, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	return s.buildResume(ctx, row)
}

// Create 新建简历及子表；首份简历自动设为默认。
func (s *Service) Create(ctx context.Context, req apiresumes.ResumeUpsertRequest) (*apiresumes.Resume, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	if fields := validateUpsert(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if err = ensureContentAllowed(ctx, req); err != nil {
		return nil, err
	}
	count, err := repo.CountByUser(ctx, userID)
	if err != nil {
		return nil, errInternal("简历数量查询失败")
	}
	if count >= maxResumesPerUser {
		return nil, errConflict("每个账号最多创建 10 份简历")
	}

	now := repo.NowString()
	isDefault := 0
	if count == 0 {
		isDefault = 1
	}
	data := resumeData(req, now)
	data["user_id"] = userID
	data["status"] = statusActive
	data["is_default"] = isDefault
	data["is_public"] = boolInt(publicValue(req.IsPublic))
	data["created_at"] = now
	data["updated_at"] = now

	id, err := repo.Create(ctx, data)
	if err != nil {
		return nil, errInternal("简历创建失败")
	}
	if err = repo.ReplaceChildren(ctx, id, educationRows(req.Educations), workRows(req.Works), projectRows(req.Projects)); err != nil {
		_ = repo.DeleteWithChildren(ctx, id)
		return nil, errInternal("简历子表写入失败")
	}
	return s.getForUser(ctx, id, userID)
}

// Update 全量替换简历主表与三张子表。
func (s *Service) Update(ctx context.Context, id int64, req apiresumes.ResumeUpsertRequest) (*apiresumes.Resume, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if fields := validateUpsert(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if err = ensureContentAllowed(ctx, req); err != nil {
		return nil, err
	}

	now := repo.NowString()
	data := resumeData(req, now)
	data["is_public"] = boolInt(publicValue(req.IsPublic))
	data["updated_at"] = now
	if _, err = repo.Update(ctx, id, data); err != nil {
		return nil, errInternal("简历更新失败")
	}
	if err = repo.ReplaceChildren(ctx, id, educationRows(req.Educations), workRows(req.Works), projectRows(req.Projects)); err != nil {
		return nil, errInternal("简历子表写入失败")
	}
	return s.getForUser(ctx, id, userID)
}

// RecordCompanyView 记录企业查看简历并扣减 resume_view 额度。
// 同一企业同一简历只扣一次；额度耗尽时按契约返回 422 quota_exceeded。
// 供人才库详情与投递详情共用，避免两条入口各自扣费。
func (s *Service) RecordCompanyView(ctx context.Context, companyID, companyUserID, resumeID int64) (repo.ViewResult, error) {
	view, err := repo.RecordView(ctx, companyID, companyUserID, resumeID)
	if err == nil {
		return view, nil
	}
	if errors.Is(err, quotarepo.ErrExhausted) {
		tenantCode := ""
		if info, ok := tenantctx.From(ctx); ok {
			tenantCode = info.Code
		}
		metrics.IncPackageQuotaExhausted(tenantCode, string(quotarepo.ResumeView))
		return repo.ViewResult{}, errQuotaExceeded("resume_view", "简历查看次数已用完，请升级套餐")
	}
	return repo.ViewResult{}, errInternal("记录简历查看失败")
}

// Delete 删除简历；存在非终态投递时返回 409。
func (s *Service) Delete(ctx context.Context, id int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	row, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return errInternal("简历查询失败")
	}
	if row == nil {
		return errNotFound()
	}
	active, err := repo.HasActiveApplication(ctx, id)
	if err != nil {
		return errInternal("投递引用检查失败")
	}
	if active {
		return errConflict("简历存在进行中的投递，请先撤回或等待流程结束")
	}
	if err = repo.DeleteWithChildren(ctx, id); err != nil {
		return errInternal("删除简历失败")
	}
	return nil
}

// SetDefault 把简历设为当前用户唯一默认。
func (s *Service) SetDefault(ctx context.Context, id int64) (*apiresumes.Resume, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if err = repo.SetDefault(ctx, userID, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, errNotFound()
		}
		return nil, errInternal("设置默认简历失败")
	}
	return s.getForUser(ctx, id, userID)
}

// SetVisibility 切换简历公开状态。
func (s *Service) SetVisibility(ctx context.Context, id int64, isPublic bool) (*apiresumes.Resume, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if _, err = repo.Update(ctx, id, map[string]any{
		"is_public":  boolInt(isPublic),
		"updated_at": repo.NowString(),
	}); err != nil {
		return nil, errInternal("更新简历可见性失败")
	}
	return s.getForUser(ctx, id, userID)
}

// ---------------------------------------------------------------------------
// 附件
// ---------------------------------------------------------------------------

// AddAttachment 把本人上传的 resume_attachment 文件挂到简历。
func (s *Service) AddAttachment(ctx context.Context, id int64, req apiresumes.AddAttachmentRequest) (*apiresumes.ResumeAttachment, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	resumeRow, err := repo.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if resumeRow == nil {
		return nil, errNotFound()
	}
	if req.FileID <= 0 {
		return nil, errValidation([]apiresumes.FieldError{{Field: "file_id", Code: "required", Message: "file_id 必须为正整数"}})
	}
	file, err := filerepo.Get(ctx, req.FileID)
	if err != nil {
		return nil, errInternal("文件查询失败")
	}
	if file == nil ||
		file.Purpose != purposeResumeAttachment ||
		file.OwnerType != ownerTypeUser ||
		file.OwnerID != userID {
		return nil, errNotFound()
	}
	existing, err := repo.FindAttachmentByFile(ctx, id, req.FileID)
	if err != nil {
		return nil, errInternal("附件查重失败")
	}
	if existing != nil {
		return nil, errConflict("该文件已挂到当前简历")
	}
	count, err := repo.CountAttachments(ctx, id)
	if err != nil {
		return nil, errInternal("附件数量查询失败")
	}
	if count >= maxAttachments {
		return nil, errConflict("每份简历最多 5 个附件")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errValidation([]apiresumes.FieldError{{Field: "name", Code: "required", Message: "附件名称必填"}})
	}
	if utf8.RuneCountInString(name) > 100 {
		return nil, errValidation([]apiresumes.FieldError{{Field: "name", Code: "too_long", Message: "附件名称最多 100 个字符"}})
	}
	now := repo.NowString()
	attachmentID, err := repo.CreateAttachment(ctx, map[string]any{
		"resume_id":  id,
		"url":        file.URL,
		"name":       name,
		"size":       file.SizeBytes,
		"status":     "enabled",
		"file_id":    file.ID,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return nil, errInternal("添加附件失败")
	}
	attachment, err := repo.AttachmentByID(ctx, id, attachmentID)
	if err != nil || attachment == nil {
		return nil, errInternal("读取附件失败")
	}
	return attachmentOut(*attachment), nil
}

// DeleteAttachment 删除本人简历下的附件。
func (s *Service) DeleteAttachment(ctx context.Context, resumeID, attachmentID int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	resumeRow, err := repo.GetForUser(ctx, resumeID, userID)
	if err != nil {
		return errInternal("简历查询失败")
	}
	if resumeRow == nil {
		return errNotFound()
	}
	affected, err := repo.DeleteAttachment(ctx, resumeID, attachmentID)
	if err != nil {
		return errInternal("删除附件失败")
	}
	if affected == 0 {
		return errNotFound()
	}
	return nil
}

// ---------------------------------------------------------------------------
// 企业人才库
// ---------------------------------------------------------------------------

// TalentQuery 是人才库列表的查询条件。
type TalentQuery struct {
	Keyword        string
	CityCode       string
	EducationLevel string
	WorkYearsMin   float64
	Gender         string
	JobStatus      string
	Sort           string
	Page           int
	PageSize       int
}

// AdminQuery 是后台简历列表的查询条件。
type AdminQuery struct {
	Keyword  string
	Status   string
	IsPublic *bool
	Page     int
	PageSize int
}

// ListTalents 返回人才库列表。企业身份校验在 service 内完成。
func (s *Service) ListTalents(ctx context.Context, q TalentQuery) (*apiresumes.TalentListResult, error) {
	companyID, companyUserID, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkTalentRateLimit(ctx, companyID, companyUserID, "list", talentListRateLimit, time.Now()); err != nil {
		return nil, err
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	rows, total, err := repo.ListTalents(ctx, repo.TalentFilter{
		Keyword:        q.Keyword,
		CityCode:       q.CityCode,
		EducationLevel: q.EducationLevel,
		WorkYearsMin:   q.WorkYearsMin,
		Gender:         q.Gender,
		JobStatus:      q.JobStatus,
		Sort:           q.Sort,
		Page:           page,
		PageSize:       pageSize,
	})
	if err != nil {
		return nil, errInternal("人才库查询失败")
	}
	now := time.Now()
	list := make([]apiresumes.TalentSummary, 0, len(rows))
	for i := range rows {
		summary := summaryOf(rows[i], now)
		list = append(list, apiresumes.TalentSummary{
			ID:             summary.ID,
			Title:          summary.Title,
			IsPublic:       summary.IsPublic,
			NameMasked:     maskName(summary.Name),
			Gender:         summary.Gender,
			Age:            summary.Age,
			WorkYears:      summary.WorkYears,
			EducationLevel: summary.EducationLevel,
			CurrentCity:    summary.CurrentCity,
			Expect:         summary.Expect,
			JobStatus:      rows[i].JobStatus,
			IsTop:          summary.IsTop,
			UpdatedAt:      summary.UpdatedAt,
		})
	}
	return &apiresumes.TalentListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Quota:    &apiresumes.TalentListQuota{Remain: nil, Total: nil},
	}, nil
}

// GetTalent 返回人才详情并写 company_resume_view；首次查看按套餐额度扣减。
func (s *Service) GetTalent(ctx context.Context, id int64) (*apiresumes.Talent, error) {
	companyID, companyUserID, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkTalentRateLimit(ctx, companyID, companyUserID, "detail", talentDetailRateLimit, time.Now()); err != nil {
		return nil, err
	}
	row, err := repo.GetTalent(ctx, id)
	if err != nil {
		return nil, errInternal("人才查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	view, err := s.RecordCompanyView(ctx, companyID, companyUserID, id)
	if err != nil {
		return nil, err
	}
	resume, err := s.buildResume(ctx, row)
	if err != nil {
		return nil, err
	}
	return &apiresumes.Talent{
		TalentSummary: apiresumes.TalentSummary{
			ID:             resume.ID,
			Title:          resume.Title,
			IsPublic:       resume.IsPublic,
			NameMasked:     maskName(resume.Name),
			Gender:         resume.Gender,
			Age:            resume.Age,
			WorkYears:      resume.WorkYears,
			EducationLevel: resume.EducationLevel,
			CurrentCity:    resume.CurrentCity,
			Expect:         resume.Expect,
			JobStatus:      resume.JobStatus,
			IsTop:          resume.IsTop,
			UpdatedAt:      resume.UpdatedAt,
		},
		Name:        resume.Name,
		Mobile:      resume.Mobile,
		Email:       resume.Email,
		SelfIntro:   resume.SelfIntro,
		Educations:  resume.Educations,
		Works:       resume.Works,
		Projects:    resume.Projects,
		Attachments: resume.Attachments,
		Quota:       apiresumes.TalentQuota{Charged: view.Created && view.Managed, Remain: view.Remaining},
	}, nil
}

// checkTalentRateLimit 按「企业 + 操作人 + 动作 + 分钟」做固定窗口计数。
// 上限内放行；超限返回 429，并带 Retry-After 与 data.retry_after。
func checkTalentRateLimit(ctx context.Context, companyID, companyUserID int64, action string, limit int64, now time.Time) error {
	bucket := now.Unix() / 60
	key := fmt.Sprintf("talent:rate:%s:%d:%d:%d", action, companyID, companyUserID, bucket)
	count, err := cachex.Increment(ctx, cachex.Shared(ctx), key, 1, 2*time.Minute)
	if err != nil {
		return errInternal("限流检查失败")
	}
	if count <= limit {
		return nil
	}
	retryAfter := int(60 - now.Unix()%60)
	if retryAfter <= 0 {
		retryAfter = 1
	}
	return resp.NewErrorData(consts.CodeTooMany, "操作过于频繁，请稍后重试",
		map[string]int{"retry_after": retryAfter}).
		Header("Retry-After", strconv.Itoa(retryAfter))
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// AdminList 返回后台简历列表，可见 blocked。
func (s *Service) AdminList(ctx context.Context, q AdminQuery) (*apiresumes.ResumeListResult, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	if q.Status != "" && q.Status != statusActive && q.Status != statusBlocked {
		return nil, errValidation([]apiresumes.FieldError{{Field: "status", Code: "invalid", Message: "status 只能是 active 或 blocked"}})
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	rows, total, err := repo.ListForAdmin(ctx, repo.AdminFilter{
		Keyword:  q.Keyword,
		Status:   q.Status,
		IsPublic: q.IsPublic,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, errInternal("后台简历查询失败")
	}
	now := time.Now()
	list := make([]apiresumes.ResumeSummary, 0, len(rows))
	for i := range rows {
		list = append(list, summaryOf(rows[i], now))
	}
	return &apiresumes.ResumeListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台简历详情。
func (s *Service) AdminGet(ctx context.Context, id int64) (*apiresumes.Resume, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	return s.buildResume(ctx, row)
}

// AdminUpdateStatus 只修改 status，其余字段忽略；reason 必填，2-200 字符。
//
// reason 目前只写入结构化日志（审计表属 M6），不落库——resume 表没有对应列。
func (s *Service) AdminUpdateStatus(ctx context.Context, id int64, status, reason string) (*apiresumes.Resume, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != statusActive && status != statusBlocked {
		return nil, errValidation([]apiresumes.FieldError{{Field: "status", Code: "invalid", Message: "status 只能是 active 或 blocked"}})
	}
	reason = strings.TrimSpace(reason)
	if count := utf8.RuneCountInString(reason); count < 2 || count > 200 {
		return nil, errValidation([]apiresumes.FieldError{{Field: "reason", Code: "invalid", Message: "reason 必须是 2-200 个字符"}})
	}
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, errInternal("简历查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if _, err = repo.Update(ctx, id, map[string]any{
		"status":     status,
		"updated_at": repo.NowString(),
	}); err != nil {
		return nil, errInternal("更新简历状态失败")
	}
	if principal, ok := authn.PrincipalFrom(ctx); ok {
		g.Log().Infof(ctx, "resume.status_change resume_id=%d tenant_id=%d status=%s operator=%s reason=%s",
			id, principal.TenantID, status, principal.Subject, reason)
	}
	return s.AdminGet(ctx, id)
}

// ensureContentAllowed 在落库前拦截高危敏感词；命中时整个请求不写入。
func ensureContentAllowed(ctx context.Context, req apiresumes.ResumeUpsertRequest) error {
	hits, err := moderation.BlockedHits(ctx, resumeTexts(req)...)
	if err != nil {
		return errInternal("敏感词校验失败")
	}
	if len(hits) == 0 {
		return nil
	}
	return errValidation([]apiresumes.FieldError{{
		Field:   "content",
		Code:    "sensitive_word",
		Message: "内容包含敏感词：" + strings.Join(hits, "、"),
	}})
}

// resumeTexts 收集需要做敏感词校验的自由文本字段。
func resumeTexts(req apiresumes.ResumeUpsertRequest) []string {
	texts := []string{req.Title, req.Name, req.SelfIntro}
	for _, item := range req.Educations {
		texts = append(texts, item.School, stringValue(item.Major))
	}
	for _, item := range req.Works {
		texts = append(texts, item.CompanyName, item.Position, stringValue(item.Description))
	}
	for _, item := range req.Projects {
		texts = append(texts, item.Name, stringValue(item.Role), stringValue(item.Description))
	}
	return texts
}

// ---------------------------------------------------------------------------
// 主表字段映射
// ---------------------------------------------------------------------------

func resumeData(req apiresumes.ResumeUpsertRequest, now string) map[string]any {
	jobStatus := strings.TrimSpace(req.JobStatus)
	if jobStatus == "" && req.Expect != nil {
		jobStatus = strings.TrimSpace(req.Expect.JobStatus)
	}
	if jobStatus == "" {
		jobStatus = "looking"
	}
	gender := strings.TrimSpace(req.Gender)
	if gender == "" {
		gender = "undisclosed"
	}
	education := strings.TrimSpace(req.EducationLevel)
	if education == "" {
		education = "none"
	}

	var birthDate any
	if req.BirthYear != nil {
		birthDate = fmt.Sprintf("%04d-01-01", *req.BirthYear)
	}
	var selfIntro any
	if value := strings.TrimSpace(req.SelfIntro); value != "" {
		selfIntro = value
	}

	expectCity := ""
	expectCategory := int64(0)
	expectMin := int64(0)
	expectMax := int64(0)
	if req.Expect != nil {
		if req.Expect.CityCode != nil {
			expectCity = strings.TrimSpace(*req.Expect.CityCode)
		}
		if req.Expect.CategoryID != nil {
			expectCategory = *req.Expect.CategoryID
		}
		if req.Expect.SalaryMinCent != nil {
			expectMin = *req.Expect.SalaryMinCent
		}
		if req.Expect.SalaryMaxCent != nil {
			expectMax = *req.Expect.SalaryMaxCent
		}
	}

	return map[string]any{
		"title":                  strings.TrimSpace(req.Title),
		"name":                   strings.TrimSpace(req.Name),
		"gender":                 gender,
		"birth_date":             birthDate,
		"mobile":                 strings.TrimSpace(req.Mobile),
		"email":                  strings.TrimSpace(req.Email),
		"education_level":        education,
		"work_years":             int(req.WorkYears),
		"current_city_code":      strings.TrimSpace(req.CurrentCityCode),
		"job_status":             jobStatus,
		"self_intro":             selfIntro,
		"expect_city_code":       expectCity,
		"expect_category_id":     expectCategory,
		"expect_salary_min_cent": expectMin,
		"expect_salary_max_cent": expectMax,
		"updated_at":             now,
	}
}

func educationRows(items []apiresumes.ResumeEducation) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		isFullTime := true
		if item.IsFullTime != nil {
			isFullTime = *item.IsFullTime
		}
		rows = append(rows, map[string]any{
			"school":       strings.TrimSpace(item.School),
			"major":        stringValue(item.Major),
			"degree":       strings.TrimSpace(item.Degree),
			"start_on":     optionalValue(item.StartOn),
			"end_on":       optionalValue(item.EndOn),
			"is_full_time": boolInt(isFullTime),
		})
	}
	return rows
}

func workRows(items []apiresumes.ResumeWork) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		rows = append(rows, map[string]any{
			"company_name": strings.TrimSpace(item.CompanyName),
			"position":     strings.TrimSpace(item.Position),
			"start_on":     optionalValue(item.StartOn),
			"end_on":       optionalValue(item.EndOn),
			"is_current":   boolInt(item.IsCurrent),
			"description":  optionalValue(item.Description),
		})
	}
	return rows
}

func projectRows(items []apiresumes.ResumeProject) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		rows = append(rows, map[string]any{
			"name":        strings.TrimSpace(item.Name),
			"role":        stringValue(item.Role),
			"start_on":    optionalValue(item.StartOn),
			"end_on":      optionalValue(item.EndOn),
			"description": optionalValue(item.Description),
			"link_url":    optionalValue(item.LinkURL),
		})
	}
	return rows
}

// ---------------------------------------------------------------------------
// DTO 组装
// ---------------------------------------------------------------------------

func (s *Service) buildResume(ctx context.Context, row *repo.Resume) (*apiresumes.Resume, error) {
	educations, err := repo.Educations(ctx, row.ID)
	if err != nil {
		return nil, errInternal("教育经历查询失败")
	}
	works, err := repo.Works(ctx, row.ID)
	if err != nil {
		return nil, errInternal("工作经历查询失败")
	}
	projects, err := repo.Projects(ctx, row.ID)
	if err != nil {
		return nil, errInternal("项目经历查询失败")
	}
	attachments, err := repo.Attachments(ctx, row.ID)
	if err != nil {
		return nil, errInternal("附件查询失败")
	}

	result := &apiresumes.Resume{
		ResumeSummary: summaryOf(*row, time.Now()),
		Mobile:        nullableString(row.Mobile),
		Email:         nullableString(row.Email),
		BirthYear:     birthYear(row.BirthDate),
		JobStatus:     row.JobStatus,
		SelfIntro:     nullableString(row.SelfIntro),
		Educations:    make([]apiresumes.ResumeEducation, 0, len(educations)),
		Works:         make([]apiresumes.ResumeWork, 0, len(works)),
		Projects:      make([]apiresumes.ResumeProject, 0, len(projects)),
		Attachments:   make([]apiresumes.ResumeAttachment, 0, len(attachments)),
		CreatedAt:     formatTime(row.CreatedAt),
	}
	for _, item := range educations {
		isFullTime := item.IsFullTime == 1
		result.Educations = append(result.Educations, apiresumes.ResumeEducation{
			ID:         item.ID,
			School:     item.School,
			Major:      nullableString(item.Major),
			Degree:     item.Degree,
			StartOn:    dateString(item.StartOn),
			EndOn:      dateString(item.EndOn),
			IsFullTime: &isFullTime,
		})
	}
	for _, item := range works {
		result.Works = append(result.Works, apiresumes.ResumeWork{
			ID:          item.ID,
			CompanyName: item.CompanyName,
			Position:    item.Position,
			StartOn:     dateString(item.StartOn),
			EndOn:       dateString(item.EndOn),
			IsCurrent:   item.IsCurrent == 1,
			Description: nullableString(item.Description),
		})
	}
	for _, item := range projects {
		result.Projects = append(result.Projects, apiresumes.ResumeProject{
			ID:          item.ID,
			Name:        item.Name,
			Role:        nullableString(item.Role),
			StartOn:     dateString(item.StartOn),
			EndOn:       dateString(item.EndOn),
			Description: nullableString(item.Description),
			LinkURL:     nullableString(item.LinkURL),
		})
	}
	for _, item := range attachments {
		result.Attachments = append(result.Attachments, *attachmentOut(item))
	}
	return result, nil
}

func summaryOf(row repo.Resume, now time.Time) apiresumes.ResumeSummary {
	workYears := float64(row.WorkYears)
	return apiresumes.ResumeSummary{
		ID:             row.ID,
		Title:          row.Title,
		Status:         row.Status,
		IsPublic:       row.IsPublic == 1,
		IsDefault:      row.IsDefault == 1,
		Name:           row.Name,
		Gender:         row.Gender,
		Age:            ageOf(row.BirthDate, now),
		WorkYears:      &workYears,
		EducationLevel: row.EducationLevel,
		CurrentCity:    nil,
		Expect:         expectOf(row),
		IsTop:          isTop(row.TopExpireAt, now),
		TopExpireAt:    optionalTime(row.TopExpireAt),
		UpdatedAt:      formatTime(row.UpdatedAt),
	}
}

func attachmentOut(row repo.Attachment) *apiresumes.ResumeAttachment {
	return &apiresumes.ResumeAttachment{
		ID:        row.ID,
		FileID:    row.FileID,
		Name:      row.Name,
		URL:       row.URL,
		Size:      row.Size,
		CreatedAt: formatTime(row.CreatedAt),
	}
}

func expectOf(row repo.Resume) *apiresumes.ResumeExpectation {
	city := strings.TrimSpace(row.ExpectCityCode)
	if city == "" && row.ExpectCategoryID == 0 && row.ExpectSalaryMinCent == 0 && row.ExpectSalaryMaxCent == 0 {
		return nil
	}
	expect := &apiresumes.ResumeExpectation{JobStatus: row.JobStatus}
	if city != "" {
		value := city
		expect.CityCode = &value
	}
	if row.ExpectCategoryID > 0 {
		value := row.ExpectCategoryID
		expect.CategoryID = &value
	}
	if row.ExpectSalaryMinCent > 0 {
		value := row.ExpectSalaryMinCent
		expect.SalaryMinCent = &value
	}
	if row.ExpectSalaryMaxCent > 0 {
		value := row.ExpectSalaryMaxCent
		expect.SalaryMaxCent = &value
	}
	return expect
}

func birthYear(birthDate string) *int {
	value := strings.TrimSpace(birthDate)
	if len(value) < 4 {
		return nil
	}
	year, err := strconv.Atoi(value[:4])
	if err != nil || year <= 0 {
		return nil
	}
	return &year
}

func ageOf(birthDate string, now time.Time) *int {
	year := birthYear(birthDate)
	if year == nil {
		return nil
	}
	age := now.Year() - *year
	if age < 0 {
		return nil
	}
	return &age
}

func isTop(topExpireAt string, now time.Time) bool {
	value := strings.TrimSpace(topExpireAt)
	if value == "" {
		return false
	}
	expire, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		return false
	}
	return expire.After(now.UTC())
}

func optionalTime(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	formatted := formatTime(value)
	if formatted == "" {
		return nil
	}
	return &formatted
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

func dateString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if len(value) >= 10 {
		value = value[:10]
	}
	return &value
}

func nullableString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func optionalValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// stringValue 把可空字符串落到非空列时转为空串，避免 MySQL 严格模式拒绝 NULL。
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func publicValue(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}

func maskName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	runes := []rune(name)
	if len(runes) == 1 {
		return string(runes[0]) + "*"
	}
	return string(runes[0]) + "*"
}

// ---------------------------------------------------------------------------
// 校验
// ---------------------------------------------------------------------------

func validateUpsert(req apiresumes.ResumeUpsertRequest) []apiresumes.FieldError {
	var fields []apiresumes.FieldError
	fields = append(fields, validateText("title", req.Title, 2, 60)...)
	fields = append(fields, validateText("name", req.Name, 2, 50)...)

	if req.Gender != "" && !genderValues[req.Gender] {
		fields = append(fields, apiresumes.FieldError{Field: "gender", Code: "invalid", Message: "性别取值不合法"})
	}
	if req.BirthYear != nil && (*req.BirthYear < 1940 || *req.BirthYear > 2010) {
		fields = append(fields, apiresumes.FieldError{Field: "birth_year", Code: "out_of_range", Message: "出生年份为 1940-2010"})
	}
	if req.Mobile != "" && !mobilePattern.MatchString(req.Mobile) {
		fields = append(fields, apiresumes.FieldError{Field: "mobile", Code: "invalid_format", Message: "手机号格式不正确"})
	}
	if req.Email != "" {
		if utf8.RuneCountInString(req.Email) > 100 || !strings.Contains(req.Email, "@") {
			fields = append(fields, apiresumes.FieldError{Field: "email", Code: "invalid_format", Message: "邮箱格式不正确"})
		}
	}
	if req.CurrentCityCode != "" && !cityPattern.MatchString(req.CurrentCityCode) {
		fields = append(fields, apiresumes.FieldError{Field: "current_city_code", Code: "invalid_format", Message: "城市编码为 6 位数字"})
	}
	if req.WorkYears < 0 || req.WorkYears > 60 {
		fields = append(fields, apiresumes.FieldError{Field: "work_years", Code: "out_of_range", Message: "工作年限为 0-60"})
	}
	if req.EducationLevel == "" {
		fields = append(fields, apiresumes.FieldError{Field: "education_level", Code: "required", Message: "请选择最高学历"})
	} else if !educationValues[req.EducationLevel] {
		fields = append(fields, apiresumes.FieldError{Field: "education_level", Code: "invalid", Message: "学历取值不合法"})
	}
	if req.JobStatus != "" && !jobStatusValues[req.JobStatus] {
		fields = append(fields, apiresumes.FieldError{Field: "job_status", Code: "invalid", Message: "求职状态取值不合法"})
	}
	if utf8.RuneCountInString(req.SelfIntro) > 2000 {
		fields = append(fields, apiresumes.FieldError{Field: "self_intro", Code: "too_long", Message: "自我介绍最多 2000 个字符"})
	}
	if req.Expect != nil {
		if req.Expect.JobStatus != "" && !jobStatusValues[req.Expect.JobStatus] {
			fields = append(fields, apiresumes.FieldError{Field: "expect.job_status", Code: "invalid", Message: "求职状态取值不合法"})
		}
		if req.Expect.CityCode != nil && *req.Expect.CityCode != "" && !cityPattern.MatchString(*req.Expect.CityCode) {
			fields = append(fields, apiresumes.FieldError{Field: "expect.city_code", Code: "invalid_format", Message: "城市编码为 6 位数字"})
		}
		if req.Expect.CategoryID != nil && *req.Expect.CategoryID < 0 {
			fields = append(fields, apiresumes.FieldError{Field: "expect.category_id", Code: "invalid", Message: "职位分类不能为负数"})
		}
		if req.Expect.SalaryMinCent != nil && *req.Expect.SalaryMinCent < 0 {
			fields = append(fields, apiresumes.FieldError{Field: "expect.salary_min_cent", Code: "invalid", Message: "薪资不能为负数"})
		}
		if req.Expect.SalaryMaxCent != nil && *req.Expect.SalaryMaxCent < 0 {
			fields = append(fields, apiresumes.FieldError{Field: "expect.salary_max_cent", Code: "invalid", Message: "薪资不能为负数"})
		}
		if req.Expect.SalaryMinCent != nil && req.Expect.SalaryMaxCent != nil &&
			*req.Expect.SalaryMaxCent > 0 && *req.Expect.SalaryMaxCent < *req.Expect.SalaryMinCent {
			fields = append(fields, apiresumes.FieldError{Field: "expect.salary_max_cent", Code: "invalid_range", Message: "最高薪资不能低于最低薪资"})
		}
	}
	if len(req.Educations) > 20 {
		fields = append(fields, apiresumes.FieldError{Field: "educations", Code: "too_many", Message: "教育经历最多 20 条"})
	}
	for _, item := range req.Educations {
		fields = append(fields, validateText("educations.school", item.School, 1, 100)...)
		if item.Degree == "" || !educationValues[item.Degree] {
			fields = append(fields, apiresumes.FieldError{Field: "educations.degree", Code: "required", Message: "学历取值不合法"})
		}
		if item.Major != nil && utf8.RuneCountInString(*item.Major) > 100 {
			fields = append(fields, apiresumes.FieldError{Field: "educations.major", Code: "too_long", Message: "专业最多 100 个字符"})
		}
	}
	if len(req.Works) > 20 {
		fields = append(fields, apiresumes.FieldError{Field: "works", Code: "too_many", Message: "工作经历最多 20 条"})
	}
	for _, item := range req.Works {
		fields = append(fields, validateText("works.company_name", item.CompanyName, 1, 100)...)
		fields = append(fields, validateText("works.position", item.Position, 1, 100)...)
		if item.Description != nil && utf8.RuneCountInString(*item.Description) > 5000 {
			fields = append(fields, apiresumes.FieldError{Field: "works.description", Code: "too_long", Message: "工作描述最多 5000 个字符"})
		}
	}
	if len(req.Projects) > 20 {
		fields = append(fields, apiresumes.FieldError{Field: "projects", Code: "too_many", Message: "项目经历最多 20 条"})
	}
	for _, item := range req.Projects {
		fields = append(fields, validateText("projects.name", item.Name, 1, 100)...)
		if item.Role != nil && utf8.RuneCountInString(*item.Role) > 100 {
			fields = append(fields, apiresumes.FieldError{Field: "projects.role", Code: "too_long", Message: "角色最多 100 个字符"})
		}
		if item.Description != nil && utf8.RuneCountInString(*item.Description) > 5000 {
			fields = append(fields, apiresumes.FieldError{Field: "projects.description", Code: "too_long", Message: "项目描述最多 5000 个字符"})
		}
		if item.LinkURL != nil && utf8.RuneCountInString(*item.LinkURL) > 500 {
			fields = append(fields, apiresumes.FieldError{Field: "projects.link_url", Code: "too_long", Message: "项目链接最多 500 个字符"})
		}
	}
	return fields
}

func validateText(field, value string, min, max int) []apiresumes.FieldError {
	length := utf8.RuneCountInString(strings.TrimSpace(value))
	if length == 0 {
		return []apiresumes.FieldError{{Field: field, Code: "required", Message: "该字段必填"}}
	}
	if length < min {
		return []apiresumes.FieldError{{Field: field, Code: "too_short", Message: fmt.Sprintf("至少 %d 个字符", min)}}
	}
	if length > max {
		return []apiresumes.FieldError{{Field: field, Code: "too_long", Message: fmt.Sprintf("最多 %d 个字符", max)}}
	}
	return nil
}
