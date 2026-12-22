package company

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/api/v1/companies"
	jobposts "recruit/server/api/v1/jobposts"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	"recruit/server/internal/model"
	authmodule "recruit/server/internal/modules/auth"
	"recruit/server/internal/modules/jobpost"
	"recruit/server/internal/modules/notification"
	repo "recruit/server/internal/repository/company"
	filerepo "recruit/server/internal/repository/file"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

var (
	cityCodePattern = regexp.MustCompile(`^[0-9]{6}$`)
	usernamePattern = regexp.MustCompile(`^[a-z0-9_]{4,20}$`)
	mobilePattern   = regexp.MustCompile(`^1[3-9][0-9]{9}$`)
	cst             = time.FixedZone("CST", 8*3600)

	validScales    = map[string]bool{"under_20": true, "20_99": true, "100_499": true, "500_999": true, "1000_9999": true, "over_10000": true}
	validFinancing = map[string]bool{"none": true, "angel": true, "seed": true, "series_a": true, "series_b": true, "series_c": true, "ipo": true}
	validStatuses  = map[string]bool{"pending_review": true, "active": true, "rejected": true, "disabled": true, "closed": true}
)

// Service 承载企业域的资料、子账号、工作台与审核逻辑。
type Service struct {
	jobPosts *jobpost.Service
	notify   *notification.Service
}

// NewService 创建服务。
func NewService() *Service {
	return &Service{jobPosts: jobpost.NewService(), notify: notification.NewService()}
}

// ---------------------------------------------------------------------------
// 错误构造
// ---------------------------------------------------------------------------

func errNotFound() error     { return resp.NewError(consts.CodeNotFound, "资源不存在") }
func errUnauthorized() error { return resp.NewError(consts.CodeUnauthorized, "未认证") }
func errForbidden(msg string) error {
	if msg == "" {
		msg = "无权执行该操作"
	}
	return resp.NewError(consts.CodeForbidden, msg)
}
func errConflict(msg string) error {
	if msg == "" {
		msg = "当前状态不允许该操作"
	}
	return resp.NewError(consts.CodeConflict, msg)
}
func errValidation(fields []companies.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}

// errQuotaExceeded 按契约返回 422 + data.errors[0].code=quota_exceeded。
func errQuotaExceeded(field, message string) error {
	return errValidation([]companies.FieldError{{Field: field, Code: "quota_exceeded", Message: message}})
}

// ---------------------------------------------------------------------------
// 操作人解析
// ---------------------------------------------------------------------------

// actor 是企业端请求的操作人。
type actor struct {
	Company *model.Company
	User    *model.CompanyUser
	IsOwner bool
}

// companyActor 解析企业端登录主体，返回所属企业与账号。
func (s *Service) companyActor(ctx context.Context) (*actor, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return nil, errUnauthorized()
	}
	if principal.Scope != consts.ScopeCompany {
		return nil, errForbidden("仅企业端账号可访问")
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || id <= 0 {
		return nil, errUnauthorized()
	}
	user, err := repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业账号查询失败")
	}
	if user == nil || user.Status != consts.AccountStatusActive {
		return nil, errForbidden("企业账号已停用或不存在")
	}
	company, err := repo.Get(ctx, user.CompanyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if company == nil {
		return nil, errNotFound()
	}
	return &actor{Company: company, User: user, IsOwner: user.IsOwner == 1}, nil
}

// requireWritable 拒绝已停用/注销企业的写操作；驳回状态仍允许修改资料后重新提交。
func (a *actor) requireWritable() error {
	switch a.Company.Status {
	case "disabled", "closed":
		return errForbidden("企业当前状态不可修改资料")
	}
	return nil
}

// appUserID 返回 C 端登录用户 id；未登录返回 0（不报错）。
func appUserID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok || principal.Scope != consts.ScopeApp {
		return 0
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func adminActorID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok || principal.Scope != consts.ScopeAdmin {
		return 0
	}
	subject := principal.Subject
	if idx := strings.LastIndex(subject, ":"); idx >= 0 && idx < len(subject)-1 {
		subject = subject[idx+1:]
	}
	id, _ := strconv.ParseInt(subject, 10, 64)
	return id
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

// PublicListFilter 是 C 端企业列表条件。
type PublicListFilter struct {
	Keyword    string
	IndustryID int64
	Scale      string
	CityCode   string
	Verified   *bool
	HasJobs    bool
	Page       int
	PageSize   int
	Sort       string
}

// ListPublic 返回只含 active 企业的分页列表。
func (s *Service) ListPublic(ctx context.Context, f PublicListFilter) (*companies.CompanyListResult, error) {
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.List(ctx, repo.ListFilter{
		Keyword:    f.Keyword,
		IndustryID: f.IndustryID,
		Scale:      f.Scale,
		CityCode:   f.CityCode,
		Verified:   f.Verified,
		HasJobs:    f.HasJobs,
		PublicOnly: true,
		Page:       page,
		PageSize:   pageSize,
		Sort:       f.Sort,
		WithTotal:  true,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业列表查询失败")
	}
	list, err := s.summaries(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &companies.CompanyListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// Detail 返回 C 端企业主页聚合结果。
func (s *Service) Detail(ctx context.Context, id int64, jobLimit int) (*companies.CompanyDetail, error) {
	if jobLimit < 1 || jobLimit > 50 {
		jobLimit = 10
	}
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if row == nil || row.Status != "active" {
		return nil, errNotFound()
	}
	auth, err := repo.AuthByCompanyID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	images, err := repo.ImagesByCompanyIDs(ctx, []int64{id})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业相册查询失败")
	}
	jobs, err := s.jobPosts.List(ctx, jobpost.ListFilter{
		CompanyID: id,
		Public:    true,
		Page:      1,
		PageSize:  jobLimit,
		WithTotal: true,
	})
	if err != nil {
		return nil, err
	}
	summaries, err := s.summaries(ctx, []model.Company{*row})
	if err != nil {
		return nil, err
	}
	activeJobs := 0
	if jobs.Total != nil {
		activeJobs = *jobs.Total
	}
	jobList := jobs.List
	if jobList == nil {
		jobList = []jobposts.JobSummary{}
	}
	detail := &companies.CompanyDetail{
		Company:        profileOf(summaries[0], *row, auth, images[id]),
		ActiveJobCount: activeJobs,
		Jobs:           jobList,
	}
	if userID := appUserID(ctx); userID > 0 {
		favorite := repo.IsFavorite(ctx, userID, id)
		detail.IsFavorite = &favorite
	}
	return detail, nil
}

// ---------------------------------------------------------------------------
// 企业端资料
// ---------------------------------------------------------------------------

// GetProfile 返回本企业资料。
func (s *Service) GetProfile(ctx context.Context) (*companies.CompanyProfile, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	return s.profileOfCompany(ctx, current.Company)
}

func (s *Service) profileOfCompany(ctx context.Context, row *model.Company) (*companies.CompanyProfile, error) {
	auth, err := repo.AuthByCompanyID(ctx, row.ID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	images, err := repo.ImagesByCompanyIDs(ctx, []int64{row.ID})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业相册查询失败")
	}
	summaries, err := s.summaries(ctx, []model.Company{*row})
	if err != nil {
		return nil, err
	}
	profile := profileOf(summaries[0], *row, auth, images[row.ID])
	return &profile, nil
}

// UpdateProfile 局部更新企业资料；改名会触发重新审核。
func (s *Service) UpdateProfile(ctx context.Context, req companies.CompanyProfileUpdateRequest) (*companies.CompanyProfile, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if !current.IsOwner {
		return nil, errForbidden("仅主账号可修改企业资料")
	}
	if err = current.requireWritable(); err != nil {
		return nil, err
	}
	if fields := validateProfileUpdate(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}

	data := g.Map{}
	renamed := false
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name != current.Company.Name {
			renamed = true
		}
		data["name"] = name
	}
	if req.ShortName != nil {
		data["short_name"] = strings.TrimSpace(*req.ShortName)
	}
	if req.LogoFileID != nil {
		file, ferr := filerepo.Get(ctx, *req.LogoFileID)
		if ferr != nil {
			return nil, resp.NewError(consts.CodeInternal, "文件查询失败")
		}
		if file == nil {
			return nil, errValidation([]companies.FieldError{{Field: "logo_file_id", Code: "not_found", Message: "文件不存在"}})
		}
		data["logo"] = file.URL
	}
	if req.IndustryID != nil {
		data["industry_id"] = *req.IndustryID
	}
	if req.Scale != nil {
		data["scale"] = *req.Scale
	}
	if req.FinancingStage != nil {
		data["financing_stage"] = *req.FinancingStage
	}
	if req.CityCode != nil {
		data["city_code"] = *req.CityCode
	}
	if req.DistrictCode != nil {
		data["district_code"] = *req.DistrictCode
	}
	if req.Address != nil {
		data["address"] = strings.TrimSpace(*req.Address)
	}
	if req.Longitude != nil {
		data["longitude"] = *req.Longitude
	}
	if req.Latitude != nil {
		data["latitude"] = *req.Latitude
	}
	if req.Description != nil {
		data["description"] = strings.TrimSpace(*req.Description)
	}
	if req.BenefitTags != nil {
		payload, _ := json.Marshal(*req.BenefitTags)
		data["benefit_tags"] = string(payload)
	}
	if renamed {
		data["status"] = "pending_review"
	}
	data["updated_at"] = repo.NowString()
	if err = repo.Update(ctx, current.Company.ID, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业资料更新失败")
	}
	if renamed {
		if err = repo.ResetAuthForRename(ctx, current.Company.ID); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "认证状态重置失败")
		}
	}
	if req.ImageFileIDs != nil {
		if err = s.replaceImages(ctx, current.Company.ID, *req.ImageFileIDs); err != nil {
			return nil, err
		}
	}
	row, err := repo.Get(ctx, current.Company.ID)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	return s.profileOfCompany(ctx, row)
}

func (s *Service) replaceImages(ctx context.Context, companyID int64, fileIDs []int64) error {
	images := make([]repo.ImageInput, 0, len(fileIDs))
	for index, fileID := range fileIDs {
		file, err := filerepo.Get(ctx, fileID)
		if err != nil {
			return resp.NewError(consts.CodeInternal, "文件查询失败")
		}
		if file == nil {
			message := fmt.Sprintf("文件不存在：%d", fileID)
			return errValidation([]companies.FieldError{{Field: "image_file_ids", Code: "not_found", Message: message}})
		}
		images = append(images, repo.ImageInput{FileID: fileID, URL: file.URL, Sort: index})
	}
	if err := repo.ReplaceImages(ctx, companyID, images); err != nil {
		return resp.NewError(consts.CodeInternal, "企业相册更新失败")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 子账号
// ---------------------------------------------------------------------------

// ListMembers 返回本企业子账号列表（仅主账号）。
func (s *Service) ListMembers(ctx context.Context) (*companies.MemberListResult, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if !current.IsOwner {
		return nil, errForbidden("仅主账号可查看子账号")
	}
	rows, err := repo.MembersByCompanyID(ctx, current.Company.ID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	list := make([]companies.Member, 0, len(rows))
	for _, row := range rows {
		list = append(list, memberOf(row))
	}
	return &companies.MemberListResult{List: list, Total: len(list)}, nil
}

// CreateMember 新增子账号（仅主账号）。
func (s *Service) CreateMember(ctx context.Context, req companies.MemberCreateRequest) (*companies.Member, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if !current.IsOwner {
		return nil, errForbidden("仅主账号可添加子账号")
	}
	if err = current.requireWritable(); err != nil {
		return nil, err
	}
	// 登录账号统一按小写保存与比较，避免 MySQL（ai_ci）与 PG/DM/SQLite 在唯一约束上行为不一致。
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.Realname = strings.TrimSpace(req.Realname)
	if fields := validateMemberCreate(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if count, cerr := repo.CountUsername(ctx, req.Username); cerr != nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	} else if count > 0 {
		return nil, errConflict("登录账号已被占用")
	}
	if count, cerr := repo.CountMobile(ctx, req.Mobile); cerr != nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	} else if count > 0 {
		return nil, errConflict("手机号已被占用")
	}
	hash, herr := authmodule.HashPassword(req.Password)
	if herr != nil {
		return nil, resp.NewError(consts.CodeInternal, "密码处理失败")
	}
	now := repo.NowString()
	id, err := repo.CreateMemberWithQuota(ctx, current.Company.ID, g.Map{
		"company_id":    current.Company.ID,
		"username":      req.Username,
		"mobile":        req.Mobile,
		"password_hash": hash,
		"realname":      req.Realname,
		"is_owner":      0,
		"status":        consts.AccountStatusActive,
		"created_at":    now,
		"updated_at":    now,
	})
	if err != nil {
		if errors.Is(err, repo.ErrMemberLimit) {
			tenantCode := ""
			if info, ok := tenantctx.From(ctx); ok {
				tenantCode = info.Code
			}
			metrics.IncPackageQuotaExhausted(tenantCode, "member")
			return nil, errQuotaExceeded("member", "子账号数量已达套餐上限，请升级套餐")
		}
		return nil, resp.NewError(consts.CodeInternal, "子账号创建失败")
	}
	row, err := repo.GetMember(ctx, current.Company.ID, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	member := memberOf(*row)
	return &member, nil
}

// UpdateMember 修改子账号姓名或启停状态（仅主账号）。
func (s *Service) UpdateMember(ctx context.Context, id int64, req companies.MemberUpdateRequest) (*companies.Member, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if !current.IsOwner {
		return nil, errForbidden("仅主账号可修改子账号")
	}
	row, err := repo.GetMember(ctx, current.Company.ID, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if row.IsOwner == 1 {
		return nil, errForbidden("主账号不可通过该接口修改")
	}
	if fields := validateMemberUpdate(req); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	data := g.Map{"updated_at": repo.NowString()}
	if req.Realname != nil {
		data["realname"] = strings.TrimSpace(*req.Realname)
	}
	if req.Status != nil && *req.Status != row.Status {
		data["status"] = *req.Status
		// 停用即让现有 token 失效。
		data["token_version"] = row.TokenVersion + 1
	}
	if req.Status != nil && *req.Status == consts.AccountStatusActive && row.Status != consts.AccountStatusActive {
		if _, err = repo.EnableMemberWithQuota(ctx, current.Company.ID, id, data); err != nil {
			if errors.Is(err, repo.ErrMemberLimit) {
				tenantCode := ""
				if info, ok := tenantctx.From(ctx); ok {
					tenantCode = info.Code
				}
				metrics.IncPackageQuotaExhausted(tenantCode, "member")
				return nil, errQuotaExceeded("member", "子账号数量已达套餐上限，请升级套餐")
			}
			return nil, resp.NewError(consts.CodeInternal, "子账号更新失败")
		}
	} else if _, err = repo.UpdateMember(ctx, current.Company.ID, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号更新失败")
	}
	updated, err := repo.GetMember(ctx, current.Company.ID, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	member := memberOf(*updated)
	return &member, nil
}

// DisableMember 软停用子账号（仅主账号）。
func (s *Service) DisableMember(ctx context.Context, id int64) error {
	current, err := s.companyActor(ctx)
	if err != nil {
		return err
	}
	if !current.IsOwner {
		return errForbidden("仅主账号可停用子账号")
	}
	row, err := repo.GetMember(ctx, current.Company.ID, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	if row == nil {
		return errNotFound()
	}
	if row.IsOwner == 1 {
		return errForbidden("主账号不可停用")
	}
	if _, err = repo.UpdateMember(ctx, current.Company.ID, id, g.Map{
		"status":        consts.AccountStatusDisabled,
		"token_version": row.TokenVersion + 1,
		"updated_at":    repo.NowString(),
	}); err != nil {
		return resp.NewError(consts.CodeInternal, "子账号停用失败")
	}
	return nil
}

// ResetMemberPassword 重置子账号密码并使其 token 失效（仅主账号）。
func (s *Service) ResetMemberPassword(ctx context.Context, id int64, req companies.ResetPasswordRequest) error {
	current, err := s.companyActor(ctx)
	if err != nil {
		return err
	}
	if !current.IsOwner {
		return errForbidden("仅主账号可重置子账号密码")
	}
	if fields := validatePassword(req.Password); len(fields) > 0 {
		return errValidation(fields)
	}
	row, err := repo.GetMember(ctx, current.Company.ID, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "子账号查询失败")
	}
	if row == nil {
		return errNotFound()
	}
	if row.IsOwner == 1 {
		return errForbidden("主账号请使用修改密码接口")
	}
	hash, herr := authmodule.HashPassword(req.Password)
	if herr != nil {
		return resp.NewError(consts.CodeInternal, "密码处理失败")
	}
	if _, err = repo.UpdateMember(ctx, current.Company.ID, id, g.Map{
		"password_hash":           hash,
		"token_version":           row.TokenVersion + 1,
		"last_password_change_at": repo.NowString(),
		"updated_at":              repo.NowString(),
	}); err != nil {
		return resp.NewError(consts.CodeInternal, "密码重置失败")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 工作台
// ---------------------------------------------------------------------------

// Dashboard 返回企业工作台计数。
func (s *Service) Dashboard(ctx context.Context) (*companies.Dashboard, error) {
	current, err := s.companyActor(ctx)
	if err != nil {
		return nil, err
	}
	companyID := current.Company.ID
	stats, err := repo.CompanyJobStats(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位统计失败")
	}
	today, pending, err := repo.ApplicationCounts(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投递统计失败")
	}
	interviews, err := repo.PendingInterviewCount(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "面试统计失败")
	}
	unread, err := repo.UnreadMessageCount(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "消息统计失败")
	}
	pkg, err := repo.ActivePackage(ctx, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	return &companies.Dashboard{
		RecruitingJobCount:    stats.Published,
		TodayApplyCount:       today,
		PendingApplyCount:     pending,
		PendingInterviewCount: interviews,
		UnreadMessageCount:    unread,
		Package:               packageBrief(pkg),
		Todos: []companies.Todo{
			{Code: "apply_pending", Label: "待处理投递", Count: pending, Path: "/applications?status=pending"},
			{Code: "interview_pending", Label: "待确认面试", Count: interviews, Path: "/interviews?status=pending"},
			{Code: "message_unread", Label: "未读消息", Count: unread, Path: "/messages"},
			{Code: "job_pending_review", Label: "待审职位", Count: stats.PendingReview, Path: "/job-posts?status=pending_review"},
		},
	}, nil
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// AdminListFilter 是后台企业列表条件。
type AdminListFilter struct {
	Keyword    string
	Status     string
	IndustryID int64
	WithTotal  bool
	Page       int
	PageSize   int
	Sort       string
}

// AdminList 返回本租户全部企业。
func (s *Service) AdminList(ctx context.Context, f AdminListFilter) (*companies.AdminCompanyListResult, error) {
	if f.Status != "" && !validStatuses[f.Status] {
		return nil, errValidation([]companies.FieldError{{Field: "status", Code: "invalid_enum", Message: "状态取值不合法"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.List(ctx, repo.ListFilter{
		Keyword:    f.Keyword,
		IndustryID: f.IndustryID,
		Status:     f.Status,
		Page:       page,
		PageSize:   pageSize,
		Sort:       f.Sort,
		WithTotal:  f.WithTotal,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业列表查询失败")
	}
	summaries, err := s.summaries(ctx, rows)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	auths, err := repo.AuthsByCompanyIDs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	owners, err := repo.GetOwnerOfCompanyIDs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "主账号查询失败")
	}
	jobStats, err := repo.JobStatsByCompanyIDs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位统计失败")
	}
	packages, err := repo.ActivePackagesByCompanyIDs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}

	list := make([]companies.AdminCompany, 0, len(summaries))
	for index, summary := range summaries {
		id := rows[index].ID
		auth, hasAuth := auths[id]
		item := companies.AdminCompany{
			CompanySummary: summary,
			AuthStatus:     authStatusOf(hasAuth, auth),
			LicenseNo:      optionalString(auth.LicenseNo),
			JobStats:       jobStatsBrief(jobStats[id]),
		}
		if owner, ok := owners[id]; ok {
			brief := ownerBrief(owner)
			item.Owner = &brief
		}
		if pkg, ok := packages[id]; ok {
			copied := pkg
			item.Package = packageBrief(&copied)
		}
		list = append(list, item)
	}

	result := &companies.AdminCompanyListResult{List: list, Total: total, Page: page, PageSize: pageSize}
	if f.WithTotal {
		stats := &companies.AdminCompanyListStats{}
		if stats.Total, err = repo.CountByStatus(ctx, ""); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "企业统计失败")
		}
		if stats.Active, err = repo.CountByStatus(ctx, "active"); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "企业统计失败")
		}
		if stats.PendingReview, err = repo.CountByStatus(ctx, "pending_review"); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "企业统计失败")
		}
		result.Stats = stats
	}
	return result, nil
}

// AdminGet 返回后台企业详情。
func (s *Service) AdminGet(ctx context.Context, id int64) (*companies.AdminCompanyDetail, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	profile, err := s.profileOfCompany(ctx, row)
	if err != nil {
		return nil, err
	}
	auth, err := repo.AuthByCompanyID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	owner, err := repo.GetOwner(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "主账号查询失败")
	}
	stats, err := repo.CompanyJobStats(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位统计失败")
	}
	pkg, err := repo.ActivePackage(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}

	detail := &companies.AdminCompanyDetail{
		Profile:   *profile,
		Auth:      authInfo(ctx, auth),
		JobStats:  jobStatsBrief(stats),
		Package:   packageBrief(pkg),
		CreatedAt: formatTime(row.CreatedAt),
	}
	if owner != nil {
		brief := ownerBrief(*owner)
		detail.Owner = &brief
	}
	return detail, nil
}

// AdminUpdate 只允许 active ⇄ disabled 与备注。
func (s *Service) AdminUpdate(ctx context.Context, id int64, req companies.AdminCompanyUpdateRequest) (*companies.ActionResult, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	status := strings.TrimSpace(req.Status)
	if status != "active" && status != "disabled" {
		return nil, errValidation([]companies.FieldError{{Field: "status", Code: "invalid_enum", Message: "只允许 active 或 disabled"}})
	}
	if err = validateOptionalText("remark", req.Remark, 200); err != nil {
		return nil, err
	}
	switch row.Status {
	case "closed":
		return nil, errConflict("已注销企业不可变更状态")
	case "pending_review", "rejected":
		return nil, errConflict("认证未通过的企业请使用审核接口")
	}
	data := g.Map{"status": status, "updated_at": repo.NowString()}
	if strings.TrimSpace(req.Remark) != "" {
		data["admin_remark"] = strings.TrimSpace(req.Remark)
	}
	if row.Status != status || len(data) > 2 {
		if err = repo.Update(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "企业状态更新失败")
		}
	}
	auth, err := repo.AuthByCompanyID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	authStatus := "unsubmitted"
	if auth != nil {
		authStatus = auth.Status
	}
	return &companies.ActionResult{ID: id, Status: status, AuthStatus: authStatus}, nil
}

// Approve 认证审核通过：pending_review → active。
func (s *Service) Approve(ctx context.Context, id int64, remark string) (*companies.ActionResult, error) {
	return s.review(ctx, id, "approve", remark)
}

// Reject 认证审核驳回：pending_review → rejected。
func (s *Service) Reject(ctx context.Context, id int64, remark string) (*companies.ActionResult, error) {
	if len([]rune(strings.TrimSpace(remark))) < 2 {
		return nil, errValidation([]companies.FieldError{{Field: "remark", Code: "required", Message: "驳回原因必填"}})
	}
	return s.review(ctx, id, "reject", remark)
}

func (s *Service) review(ctx context.Context, id int64, action, remark string) (*companies.ActionResult, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	if row.Status != "pending_review" {
		return nil, errConflict("只有待审核企业可以审核")
	}
	status := "active"
	authStatus := "approved"
	if action == "reject" {
		status = "rejected"
		authStatus = "rejected"
	}
	now := repo.NowString()
	adminID := adminActorID(ctx)
	if err = repo.Update(ctx, id, g.Map{"status": status, "updated_at": now}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业状态更新失败")
	}
	if err = repo.MarkAuthReviewed(ctx, id, authStatus, strings.TrimSpace(remark), adminID, now); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "认证状态更新失败")
	}
	if s.notify != nil {
		title := "企业认证已通过"
		content := "您的企业认证已通过审核，可以开始发布职位了。"
		if action == "reject" {
			title = "企业认证未通过"
			content = "您的企业认证未通过：" + strings.TrimSpace(remark)
		}
		_ = s.notify.NotifyCompanyOwner(ctx, notification.CompanyEventInput{
			CompanyID: id,
			BizType:   "company_auth",
			Title:     title,
			Content:   content,
			LinkType:  "company_auth",
			LinkValue: strconv.FormatInt(id, 10),
		})
	}
	return &companies.ActionResult{ID: id, Status: status, AuthStatus: authStatus}, nil
}

// BatchReview 批量审核，逐条返回结果。
func (s *Service) BatchReview(ctx context.Context, req companies.BatchReviewRequest) (*companies.BatchReviewResult, error) {
	action := strings.TrimSpace(req.Action)
	if action != "approve" && action != "reject" {
		return nil, errValidation([]companies.FieldError{{Field: "action", Code: "invalid_enum", Message: "action 只允许 approve 或 reject"}})
	}
	if len(req.CompanyIDs) == 0 || len(req.CompanyIDs) > 100 {
		return nil, errValidation([]companies.FieldError{{Field: "company_ids", Code: "invalid", Message: "company_ids 数量需为 1-100"}})
	}
	if action == "reject" && len([]rune(strings.TrimSpace(req.Remark))) < 2 {
		return nil, errValidation([]companies.FieldError{{Field: "remark", Code: "required", Message: "驳回原因必填"}})
	}
	result := &companies.BatchReviewResult{Results: make([]companies.BatchReviewItem, 0, len(req.CompanyIDs))}
	for _, id := range req.CompanyIDs {
		var actionErr error
		if action == "approve" {
			_, actionErr = s.Approve(ctx, id, req.Remark)
		} else {
			_, actionErr = s.Reject(ctx, id, req.Remark)
		}
		item := companies.BatchReviewItem{ID: id}
		if actionErr == nil {
			item.OK = true
			item.Msg = "ok"
		} else {
			item.Msg = actionErr.Error()
			if bizErr, ok := actionErr.(*resp.Error); ok {
				item.Code = bizErr.Code
			} else {
				item.Code = consts.CodeInternal
			}
		}
		if row, _ := repo.Get(ctx, id); row != nil {
			item.Status = row.Status
		}
		if item.OK {
			result.Succeeded++
		} else {
			result.Failed++
		}
		result.Results = append(result.Results, item)
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// 组装
// ---------------------------------------------------------------------------

func (s *Service) summaries(ctx context.Context, rows []model.Company) ([]companies.CompanySummary, error) {
	ids := make([]int64, 0, len(rows))
	industryIDs := make([]int64, 0, len(rows))
	cityCodes := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		if row.IndustryID > 0 {
			industryIDs = append(industryIDs, row.IndustryID)
		}
		if row.CityCode != "" {
			cityCodes = append(cityCodes, row.CityCode)
		}
	}
	auths, err := repo.AuthsByCompanyIDs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业认证查询失败")
	}
	counts, err := repo.JobCounts(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位统计失败")
	}
	industries := repo.IndustryNames(ctx, industryIDs)
	cities := repo.CityNames(ctx, cityCodes)

	list := make([]companies.CompanySummary, 0, len(rows))
	for _, row := range rows {
		auth, hasAuth := auths[row.ID]
		summary := companies.CompanySummary{
			ID:             row.ID,
			Name:           row.Name,
			ShortName:      row.ShortName,
			LogoURL:        optionalString(row.Logo),
			Verified:       hasAuth && auth.Status == "approved",
			Status:         row.Status,
			JobCount:       counts[row.ID],
			CreatedAt:      formatTime(row.CreatedAt),
			Scale:          row.Scale,
			FinancingStage: row.FinancingStage,
		}
		if row.IndustryID > 0 {
			if name, ok := industries[row.IndustryID]; ok {
				summary.Industry = &companies.IndustryBrief{ID: row.IndustryID, Name: name}
			}
		}
		if row.CityCode != "" {
			if name, ok := cities[row.CityCode]; ok {
				summary.City = &companies.CityBrief{Code: row.CityCode, Name: name}
			}
		}
		list = append(list, summary)
	}
	return list, nil
}

func profileOf(brief companies.CompanySummary, row model.Company, auth *model.CompanyAuth, images []model.CompanyImage) companies.CompanyProfile {
	authStatus := "unsubmitted"
	if auth != nil {
		authStatus = auth.Status
	}
	profile := companies.CompanyProfile{
		CompanySummary: brief,
		Address:        optionalString(row.Address),
		Description:    optionalStringPtr(row.Description),
		BenefitTags:    parseTags(row.BenefitTags),
		Images:         make([]companies.CompanyImage, 0, len(images)),
		AuthStatus:     authStatus,
		UpdatedAt:      formatTime(row.UpdatedAt),
	}
	if row.Longitude != 0 || row.Latitude != 0 {
		longitude := row.Longitude
		latitude := row.Latitude
		profile.Geo = &companies.Geo{Longitude: &longitude, Latitude: &latitude}
	}
	for _, image := range images {
		profile.Images = append(profile.Images, companies.CompanyImage{FileID: image.FileID, URL: image.URL, Sort: image.Sort})
	}
	return profile
}

func memberOf(row model.CompanyUser) companies.Member {
	return companies.Member{
		ID:           row.ID,
		Username:     row.Username,
		Realname:     row.Realname,
		MobileMasked: maskMobile(row.Mobile),
		IsOwner:      row.IsOwner == 1,
		Status:       row.Status,
		LastLoginAt:  formatTimePtr(row.LastLoginAt),
		CreatedAt:    formatTime(row.CreatedAt),
	}
}

func ownerBrief(row model.CompanyUser) companies.OwnerBrief {
	return companies.OwnerBrief{
		ID:           row.ID,
		Username:     row.Username,
		Realname:     row.Realname,
		MobileMasked: maskMobile(row.Mobile),
		LastLoginAt:  formatTimePtr(row.LastLoginAt),
	}
}

func authInfo(ctx context.Context, record *model.CompanyAuth) companies.AuthInfo {
	if record == nil {
		return companies.AuthInfo{Status: "unsubmitted"}
	}
	info := companies.AuthInfo{
		Status:          record.Status,
		LicenseNo:       optionalString(record.LicenseNo),
		LicenseImageURL: optionalString(record.LicenseImage),
		LegalPerson:     optionalString(record.LegalPerson),
		CompanyType:     optionalString(record.CompanyType),
		ContactName:     optionalString(record.ContactName),
		ContactMobile:   optionalString(record.ContactMobile),
		Remark:          optionalString(record.AuditRemark),
		SubmittedAt:     formatTimePtr(&record.UpdatedAt),
		ReviewedAt:      formatTimePtr(record.AuditedAt),
		EstablishedOn:   record.EstablishedOn,
	}
	if record.RegisteredCapitalCent > 0 {
		capital := record.RegisteredCapitalCent
		info.RegisteredCapitalCent = &capital
	}
	if record.AuditedBy > 0 {
		if reviewer, err := repo.GetAdminName(ctx, record.AuditedBy); err == nil && reviewer != "" {
			name := reviewer
			info.ReviewerName = &name
		}
	}
	return info
}

func packageBrief(pkg *model.CompanyPackage) *companies.PackageBrief {
	if pkg == nil {
		return nil
	}
	brief := &companies.PackageBrief{Name: pkg.Name, EndAt: formatDBTimePtr(pkg.EndAt)}
	brief.JobPostRemain = remain(pkg.JobPostLimit, pkg.JobPostUsed)
	brief.JobRefreshRemain = remain(pkg.JobRefreshLimit, pkg.JobRefreshUsed)
	brief.ResumeViewRemain = remain(pkg.ResumeViewLimit, pkg.ResumeViewUsed)
	return brief
}

// remain 把 limit=0 视为不限并返回 null。
func remain(limit, used int) *int {
	if limit <= 0 {
		return nil
	}
	value := limit - used
	if value < 0 {
		value = 0
	}
	return &value
}

func jobStatsBrief(stats repo.JobStats) *companies.JobStats {
	return &companies.JobStats{
		Total:         stats.Total,
		Published:     stats.Published,
		PendingReview: stats.PendingReview,
		Offline:       stats.Offline,
	}
}

func authStatusOf(hasAuth bool, record model.CompanyAuth) string {
	if !hasAuth {
		return "unsubmitted"
	}
	return record.Status
}

// ---------------------------------------------------------------------------
// 校验
// ---------------------------------------------------------------------------

func validateProfileUpdate(req companies.CompanyProfileUpdateRequest) []companies.FieldError {
	fields := make([]companies.FieldError, 0, 4)
	if req.Name != nil {
		fields = appendText(fields, "name", strings.TrimSpace(*req.Name), 2, 200)
	}
	if req.ShortName != nil {
		fields = appendText(fields, "short_name", strings.TrimSpace(*req.ShortName), 0, 50)
	}
	if req.IndustryID != nil && *req.IndustryID < 1 {
		fields = append(fields, companies.FieldError{Field: "industry_id", Code: "invalid", Message: "industry_id 必须为正整数"})
	}
	if req.Scale != nil && !validScales[*req.Scale] {
		fields = append(fields, companies.FieldError{Field: "scale", Code: "invalid_enum", Message: "scale 取值不合法"})
	}
	if req.FinancingStage != nil && !validFinancing[*req.FinancingStage] {
		fields = append(fields, companies.FieldError{Field: "financing_stage", Code: "invalid_enum", Message: "financing_stage 取值不合法"})
	}
	if req.CityCode != nil && !cityCodePattern.MatchString(*req.CityCode) {
		fields = append(fields, companies.FieldError{Field: "city_code", Code: "invalid_format", Message: "city_code 需为 6 位数字"})
	}
	if req.DistrictCode != nil && !cityCodePattern.MatchString(*req.DistrictCode) {
		fields = append(fields, companies.FieldError{Field: "district_code", Code: "invalid_format", Message: "district_code 需为 6 位数字"})
	}
	if req.Address != nil {
		fields = appendText(fields, "address", *req.Address, 0, 200)
	}
	if req.Description != nil {
		fields = appendText(fields, "description", *req.Description, 0, 5000)
	}
	if req.BenefitTags != nil {
		if len(*req.BenefitTags) > 10 {
			fields = append(fields, companies.FieldError{Field: "benefit_tags", Code: "too_many", Message: "benefit_tags 最多 10 个"})
		}
		for _, tag := range *req.BenefitTags {
			if utf8.RuneCountInString(tag) > 20 {
				fields = append(fields, companies.FieldError{Field: "benefit_tags", Code: "too_long", Message: "单个标签不超过 20 字"})
				break
			}
		}
	}
	if req.ImageFileIDs != nil {
		if len(*req.ImageFileIDs) > 20 {
			fields = append(fields, companies.FieldError{Field: "image_file_ids", Code: "too_many", Message: "image_file_ids 最多 20 个"})
		}
	}
	return fields
}

func validateMemberCreate(req companies.MemberCreateRequest) []companies.FieldError {
	fields := make([]companies.FieldError, 0, 4)
	if !usernamePattern.MatchString(req.Username) {
		fields = append(fields, companies.FieldError{Field: "username", Code: "invalid_format", Message: "username 需为 4-20 位字母、数字或下划线"})
	}
	if !mobilePattern.MatchString(req.Mobile) {
		fields = append(fields, companies.FieldError{Field: "mobile", Code: "invalid_format", Message: "mobile 格式不正确"})
	}
	fields = append(fields, validatePassword(req.Password)...)
	fields = appendText(fields, "realname", req.Realname, 0, 100)
	return fields
}

func validateMemberUpdate(req companies.MemberUpdateRequest) []companies.FieldError {
	fields := make([]companies.FieldError, 0, 2)
	if req.Realname != nil {
		fields = appendText(fields, "realname", strings.TrimSpace(*req.Realname), 0, 100)
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "disabled" {
		fields = append(fields, companies.FieldError{Field: "status", Code: "invalid_enum", Message: "status 只允许 active 或 disabled"})
	}
	return fields
}

func validatePassword(password string) []companies.FieldError {
	if len(password) < 8 || len(password) > 32 {
		return []companies.FieldError{{Field: "password", Code: "invalid_length", Message: "密码长度需为 8-32 位"}}
	}
	return nil
}

func validateOptionalText(field, value string, max int) error {
	if utf8.RuneCountInString(strings.TrimSpace(value)) > max {
		return errValidation([]companies.FieldError{{Field: field, Code: "too_long", Message: field + " 超出长度限制"}})
	}
	return nil
}

func appendText(fields []companies.FieldError, field, value string, min, max int) []companies.FieldError {
	length := utf8.RuneCountInString(value)
	if length < min {
		return append(fields, companies.FieldError{Field: field, Code: "too_short", Message: field + " 长度不足"})
	}
	if length > max {
		return append(fields, companies.FieldError{Field: field, Code: "too_long", Message: field + " 超出长度限制"})
	}
	return fields
}

// ---------------------------------------------------------------------------
// 通用小工具
// ---------------------------------------------------------------------------

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.In(cst).Format(time.RFC3339)
}

// formatDBTimePtr 把库内 UTC 时间字符串转换为 RFC3339（+08:00）。
func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(*value), time.UTC)
	if err != nil {
		if parsed, err = time.Parse(time.RFC3339, strings.TrimSpace(*value)); err != nil {
			return nil
		}
	}
	formatted := parsed.In(cst).Format(time.RFC3339)
	return &formatted
}

func formatTimePtr(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	formatted := value.In(cst).Format(time.RFC3339)
	return &formatted
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func optionalStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	return optionalString(*value)
}

func parseTags(raw *string) []string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return []string{}
	}
	var tags []string
	if err := json.Unmarshal([]byte(*raw), &tags); err != nil {
		return []string{}
	}
	if tags == nil {
		return []string{}
	}
	return tags
}

func maskMobile(mobile string) string {
	if len(mobile) != 11 {
		return mobile
	}
	return mobile[:3] + "****" + mobile[7:]
}
