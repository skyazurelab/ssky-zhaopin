package jobpost

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/api/v1/jobposts"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	"recruit/server/internal/model"
	applicationrepo "recruit/server/internal/repository/application"
	catalogrepo "recruit/server/internal/repository/catalog"
	repo "recruit/server/internal/repository/jobpost"
	quotarepo "recruit/server/internal/repository/quota"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

// Service 承载职位域的状态机与聚合逻辑，handler 只做参数解析与响应写出。
type Service struct {
	// refreshCache 保存刷新动作的幂等结果，key 含租户与职位，TTL 24h。
	refreshCache *gcache.Cache
}

// NewService 创建服务。
func NewService() *Service {
	return &Service{refreshCache: gcache.New()}
}

var (
	cityCodePattern = regexp.MustCompile(`^[0-9]{6}$`)
	cst             = time.FixedZone("CST", 8*3600)
	dbTimeLayout    = "2006-01-02 15:04:05"
)

// ---------------------------------------------------------------------------
// 错误构造
// ---------------------------------------------------------------------------

func errNotFound() error { return resp.NewError(consts.CodeNotFound, "资源不存在") }
func errConflict(msg string) error {
	if msg == "" {
		msg = "当前状态不允许该操作"
	}
	return resp.NewError(consts.CodeConflict, msg)
}
func errUnauthorized() error { return resp.NewError(consts.CodeUnauthorized, "未认证") }
func errForbidden(msg string) error {
	if msg == "" {
		msg = "无权执行该操作"
	}
	return resp.NewError(consts.CodeForbidden, msg)
}
func errValidation(fields []jobposts.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}

// errQuotaExceeded 按契约返回 422 + data.errors[0].code=quota_exceeded。
// 仅用于企业侧可自助升级套餐的动作；后台审核等无 422 契约的端点仍用 409。
func errQuotaExceeded(field, message string) error {
	return errValidation([]jobposts.FieldError{{Field: field, Code: "quota_exceeded", Message: message}})
}

// ---------------------------------------------------------------------------
// 操作人解析
// ---------------------------------------------------------------------------

// CompanyActor 返回当前企业账号及其所属企业。
func (s *Service) CompanyActor(ctx context.Context) (companyID, companyUserID int64, err error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, 0, errUnauthorized()
	}
	subject := principal.Subject
	// 兼容两种登录主体格式：company:{company_id} 与 company_user:{id}/username。
	if strings.HasPrefix(subject, "company:") {
		companyID, parseErr := strconv.ParseInt(strings.TrimPrefix(subject, "company:"), 10, 64)
		if parseErr != nil || companyID <= 0 {
			return 0, 0, errForbidden("企业身份无效")
		}
		if err = ensureCompanyUsable(ctx, companyID); err != nil {
			return 0, 0, err
		}
		return companyID, 0, nil
	}
	if idx := strings.LastIndex(subject, ":"); idx >= 0 && idx < len(subject)-1 {
		subject = subject[idx+1:]
	}
	user, lookupErr := repo.LookupCompanyUser(ctx, subject)
	if lookupErr != nil {
		return 0, 0, resp.NewError(consts.CodeInternal, "企业账号查询失败")
	}
	if user == nil || user.CompanyID <= 0 {
		return 0, 0, errForbidden("企业身份无效")
	}
	if user.Status == consts.AccountStatusDisabled {
		return 0, 0, errForbidden("企业账号已停用")
	}
	if err = ensureCompanyUsable(ctx, user.CompanyID); err != nil {
		return 0, 0, err
	}
	return user.CompanyID, user.ID, nil
}

func ensureCompanyUsable(ctx context.Context, companyID int64) error {
	company, err := repo.GetCompany(ctx, companyID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if company == nil {
		return errForbidden("企业不存在")
	}
	switch company.Status {
	case "disabled", "closed", "rejected":
		return errForbidden("企业当前不可发布职位")
	}
	return nil
}

// ensureJobPostQuota 在进入审核前做一次只读预检，最终扣减仍以审核通过时的条件更新为准。
func ensureJobPostQuota(ctx context.Context, companyID int64) error {
	result, err := quotarepo.Check(ctx, companyID, quotarepo.JobPost)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "套餐配额查询失败")
	}
	if result.Managed && !result.Allowed {
		incrementQuotaMetric(ctx, quotarepo.JobPost)
		return errQuotaExceeded("job_post", "职位发布配额已用完，请升级套餐")
	}
	return nil
}

func incrementQuotaMetric(ctx context.Context, kind quotarepo.Kind) {
	tenantCode := ""
	if info, ok := tenantctx.From(ctx); ok {
		tenantCode = info.Code
	}
	metrics.IncPackageQuotaExhausted(tenantCode, string(kind))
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

// appUserID 返回 scope=app 的登录用户 ID。非求职者或主体不是正整数时返回 0，
// 按匿名处理，避免后台/企业账号在 C 端详情上拿到误导性的用户态。
func appUserID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok || principal.Scope != consts.ScopeApp {
		return 0
	}
	subject := strings.TrimSpace(principal.Subject)
	if idx := strings.LastIndex(subject, ":"); idx >= 0 {
		subject = subject[idx+1:]
	}
	id, err := strconv.ParseInt(strings.TrimSpace(subject), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

// ---------------------------------------------------------------------------
// 列表与详情
// ---------------------------------------------------------------------------

// ListFilter 是服务层列表条件。
type ListFilter struct {
	CompanyID      int64
	Status         string
	Keyword        string
	CategoryID     int64
	IndustryID     int64
	EmploymentType string
	CityCode       string
	DistrictCode   string
	SalaryMinCent  int64
	Experience     string
	Education      string
	IsTop          *bool
	Public         bool
	WithTotal      bool
	IncludeStats   bool
	Page           int
	PageSize       int
	Sort           string
}

// List 返回组装后的列表结果。
func (s *Service) List(ctx context.Context, f ListFilter) (*jobposts.ListResult, error) {
	if f.Status != "" && !model.IsJobStatus(f.Status) {
		return nil, errValidation([]jobposts.FieldError{{Field: "status", Code: "invalid", Message: "状态取值不合法"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	jobs, total, err := repo.List(ctx, repo.ListFilter{
		CompanyID:      f.CompanyID,
		Status:         f.Status,
		Keyword:        f.Keyword,
		CategoryID:     f.CategoryID,
		IndustryID:     f.IndustryID,
		EmploymentType: f.EmploymentType,
		CityCode:       f.CityCode,
		DistrictCode:   f.DistrictCode,
		SalaryMinCent:  f.SalaryMinCent,
		Experience:     f.Experience,
		Education:      f.Education,
		IsTop:          f.IsTop,
		Public:         f.Public,
		Page:           page,
		PageSize:       pageSize,
		Sort:           f.Sort,
		WithTotal:      f.WithTotal,
	})
	if err != nil {
		g.Log().Errorf(ctx, "jobpost list: %v", err)
		return nil, resp.NewError(consts.CodeInternal, "职位列表查询失败")
	}
	summaries, err := s.summaries(ctx, jobs)
	if err != nil {
		return nil, err
	}
	result := &jobposts.ListResult{
		List:     summaries,
		Page:     page,
		PageSize: pageSize,
	}
	if f.WithTotal {
		result.Total = &total
	}
	if f.IncludeStats {
		pending, published, rejected, statsErr := repo.Stats(ctx)
		if statsErr == nil {
			result.Stats = &jobposts.Stats{
				PendingReview: pending,
				Published:     published,
				Rejected:      rejected,
			}
		}
	}
	return result, nil
}

// Detail C 端聚合详情。只允许读取已发布、未过期且企业正常的职位。
func (s *Service) Detail(ctx context.Context, id int64) (*jobposts.JobDetail, error) {
	job, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil || !visibleToPublic(job) {
		return nil, errNotFound()
	}
	summary, err := s.summary(ctx, job)
	if err != nil {
		return nil, err
	}
	company, err := repo.GetCompany(ctx, job.CompanyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	if company == nil || company.Status != "active" {
		return nil, errNotFound()
	}
	companyBrief := s.companyBrief(ctx, *company, s.verifiedSet(ctx, []int64{company.ID}))

	jobCount, err := repo.CountCompanyJobs(ctx, job.CompanyID)
	if err != nil {
		jobCount = 0
	}
	similar, err := repo.SimilarJobIDs(ctx, job.CategoryID, job.ID, 10)
	if err != nil {
		similar = []int64{}
	}

	detail := &jobposts.JobDetail{
		Job:             summary,
		Description:     job.Description,
		Requirement:     job.Requirement,
		BenefitTags:     parseTags(job.BenefitTags),
		Company:         companyBrief,
		CompanyJobCount: jobCount,
		SimilarJobIDs:   similar,
	}
	if userID := appUserID(ctx); userID > 0 {
		favorite, err := catalogrepo.FavoriteExists(ctx, userID, job.ID)
		if err != nil {
			// 用户态是详情页的附加信息，查询失败时降级为未收藏，不影响公开内容。
			g.Log().Warningf(ctx, "job detail favorite lookup failed: user_id=%d job_id=%d err=%v", userID, job.ID, err)
			favorite = false
		}
		detail.IsFavorite = &favorite

		if status, found, err := applicationrepo.LatestStatusByJobUser(ctx, job.ID, userID); err != nil {
			g.Log().Warningf(ctx, "job detail application lookup failed: user_id=%d job_id=%d err=%v", userID, job.ID, err)
		} else if found {
			detail.ApplicationStatus = &status
		}
	}
	return detail, nil
}

func visibleToPublic(job *model.Job) bool {
	if job.Status != model.JobStatusPublished {
		return false
	}
	if job.ExpiresAt != "" && job.ExpiresAt <= repo.NowString() {
		return false
	}
	return true
}

// GetForCompany 企业视角详情。
func (s *Service) GetForCompany(ctx context.Context, id, companyID int64) (*jobposts.Job, error) {
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	return s.full(ctx, job)
}

// GetForAdmin 后台详情。
func (s *Service) GetForAdmin(ctx context.Context, id int64) (*jobposts.Job, error) {
	job, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	return s.full(ctx, job)
}

// ---------------------------------------------------------------------------
// 创建与编辑
// ---------------------------------------------------------------------------

// Create 创建职位，submit=true 时直接进入待审核。
func (s *Service) Create(ctx context.Context, companyID, companyUserID int64, req jobposts.CreateRequest) (*jobposts.Job, error) {
	fields := validateCreate(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	status := model.JobStatusDraft
	if req.Submit {
		if err := ensureJobPostQuota(ctx, companyID); err != nil {
			return nil, err
		}
		status = model.JobStatusPendingReview
	}
	now := repo.NowString()
	employment := req.EmploymentType
	if employment == "" {
		employment = model.EmploymentFullTime
	}
	experience := req.ExperienceLevel
	if experience == "" {
		experience = "none"
	}
	education := req.EducationLevel
	if education == "" {
		education = "none"
	}
	headcount := req.Headcount
	if headcount == 0 {
		headcount = 1
	}
	months := req.Salary.Months
	if months == 0 {
		months = 12
	}
	data := g.Map{
		"status":                    status,
		"company_id":                companyID,
		"publisher_company_user_id": companyUserID,
		"title":                     strings.TrimSpace(req.Title),
		"category_id":               req.CategoryID,
		"employment_type":           employment,
		"experience_level":          experience,
		"education_level":           education,
		"salary_min_cent":           req.Salary.MinCent,
		"salary_max_cent":           req.Salary.MaxCent,
		"salary_months":             months,
		"headcount":                 headcount,
		"city_code":                 req.CityCode,
		"district_code":             req.DistrictCode,
		"address":                   req.Address,
		"longitude":                 req.Longitude,
		"latitude":                  req.Latitude,
		"description":               req.Description,
		"requirement":               req.Requirement,
		"benefit_tags":              encodeTags(req.BenefitTags),
		"is_top":                    0,
		"view_count":                0,
		"apply_count":               0,
		"offline_reason":            "",
		"created_at":                now,
		"updated_at":                now,
	}
	id, err := repo.Create(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位创建失败")
	}
	if status == model.JobStatusPendingReview {
		_ = repo.CreateAuditLog(ctx, id, model.JobStatusPendingReview, "", adminActorID(ctx))
	}
	job, err := repo.Get(ctx, id)
	if err != nil || job == nil {
		return nil, resp.NewError(consts.CodeInternal, "职位创建后读取失败")
	}
	return s.full(ctx, job)
}

// UpdateForCompany 企业编辑。published 编辑后回到 pending_review。
func (s *Service) UpdateForCompany(ctx context.Context, id, companyID int64, req jobposts.UpdateRequest) (*jobposts.Job, error) {
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	switch job.Status {
	case model.JobStatusPendingReview:
		return nil, errConflict("审核中的职位不可编辑")
	case model.JobStatusClosed, model.JobStatusExpired:
		return nil, errConflict("当前状态不允许编辑")
	}
	fields := validateUpdate(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	data, err := updateData(req)
	if err != nil {
		return nil, err
	}
	now := repo.NowString()
	data["updated_at"] = now
	if job.Status == model.JobStatusPublished {
		data["status"] = model.JobStatusPendingReview
	}
	if _, err = repo.Update(ctx, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位更新失败")
	}
	if job.Status == model.JobStatusPublished {
		_ = repo.CreateAuditLog(ctx, id, model.JobStatusPendingReview, "编辑已发布职位，重新进入审核", adminActorID(ctx))
	}
	updated, err := repo.Get(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "职位更新后读取失败")
	}
	return s.full(ctx, updated)
}

// UpdateForAdmin 后台编辑内容字段，不改状态。
func (s *Service) UpdateForAdmin(ctx context.Context, id int64, req jobposts.UpdateRequest) (*jobposts.Job, error) {
	job, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	fields := validateUpdate(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	data, err := updateData(req)
	if err != nil {
		return nil, err
	}
	data["updated_at"] = repo.NowString()
	if _, err = repo.Update(ctx, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位更新失败")
	}
	_ = repo.CreateAuditLog(ctx, id, "updated", "后台修改职位内容", adminActorID(ctx))
	updated, err := repo.Get(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "职位更新后读取失败")
	}
	return s.full(ctx, updated)
}

func updateData(req jobposts.UpdateRequest) (g.Map, error) {
	data := g.Map{}
	if req.Title != nil {
		data["title"] = strings.TrimSpace(*req.Title)
	}
	if req.CategoryID != nil {
		data["category_id"] = *req.CategoryID
	}
	if req.EmploymentType != nil {
		data["employment_type"] = *req.EmploymentType
	}
	if req.ExperienceLevel != nil {
		data["experience_level"] = *req.ExperienceLevel
	}
	if req.EducationLevel != nil {
		data["education_level"] = *req.EducationLevel
	}
	if req.Salary != nil {
		months := req.Salary.Months
		if months == 0 {
			months = 12
		}
		data["salary_min_cent"] = req.Salary.MinCent
		data["salary_max_cent"] = req.Salary.MaxCent
		data["salary_months"] = months
	}
	if req.Headcount != nil {
		data["headcount"] = *req.Headcount
	}
	if req.CityCode != nil {
		data["city_code"] = *req.CityCode
	}
	if req.DistrictCode != nil {
		data["district_code"] = *req.DistrictCode
	}
	if req.Address != nil {
		data["address"] = *req.Address
	}
	if req.Longitude != nil {
		data["longitude"] = *req.Longitude
	}
	if req.Latitude != nil {
		data["latitude"] = *req.Latitude
	}
	if req.Description != nil {
		data["description"] = *req.Description
	}
	if req.Requirement != nil {
		data["requirement"] = *req.Requirement
	}
	if req.BenefitTags != nil {
		data["benefit_tags"] = encodeTags(*req.BenefitTags)
	}
	if req.ExpiresAt != nil {
		expiresAt, err := parseExpiresAt(*req.ExpiresAt)
		if err != nil {
			return nil, err
		}
		data["expires_at"] = expiresAt
	}
	return data, nil
}

func parseExpiresAt(value string) (any, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", errValidation([]jobposts.FieldError{{Field: "expires_at", Code: "invalid_format", Message: "时间格式应为 RFC3339"}})
	}
	now := time.Now()
	if t.Before(now) {
		return "", errValidation([]jobposts.FieldError{{Field: "expires_at", Code: "out_of_range", Message: "到期时间必须晚于当前时间"}})
	}
	if t.After(now.AddDate(0, 0, 90)) {
		return "", errValidation([]jobposts.FieldError{{Field: "expires_at", Code: "out_of_range", Message: "到期时间最长 90 天"}})
	}
	return t.UTC().Format(dbTimeLayout), nil
}

// ---------------------------------------------------------------------------
// 状态动作
// ---------------------------------------------------------------------------

// Submit 提交审核：draft/rejected/offline → pending_review。
func (s *Service) Submit(ctx context.Context, id, companyID int64) (*jobposts.ActionResult, error) {
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	switch job.Status {
	case model.JobStatusDraft, model.JobStatusRejected, model.JobStatusOffline:
	default:
		return nil, errConflict("当前状态不允许提交审核")
	}
	if err = ensureJobPostQuota(ctx, companyID); err != nil {
		return nil, err
	}
	if _, err = repo.Update(ctx, id, g.Map{
		"status":     model.JobStatusPendingReview,
		"updated_at": repo.NowString(),
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "提交审核失败")
	}
	_ = repo.CreateAuditLog(ctx, id, model.JobStatusPendingReview, "企业提交审核", adminActorID(ctx))
	return &jobposts.ActionResult{ID: id, Status: model.JobStatusPendingReview}, nil
}

// Close 企业关闭职位：published → closed。
func (s *Service) Close(ctx context.Context, id, companyID int64, reason string) (*jobposts.ActionResult, error) {
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	if job.Status != model.JobStatusPublished {
		return nil, errConflict("仅已发布职位可关闭")
	}
	if _, err = repo.Update(ctx, id, g.Map{
		"status":         model.JobStatusClosed,
		"offline_reason": truncate(reason, 255),
		"updated_at":     repo.NowString(),
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "关闭职位失败")
	}
	_ = repo.CreateAuditLog(ctx, id, model.JobStatusClosed, reason, adminActorID(ctx))
	return &jobposts.ActionResult{ID: id, Status: model.JobStatusClosed}, nil
}

// Refresh 刷新已发布职位，按 Idempotency-Key + 24h 缓存保证幂等。
func (s *Service) Refresh(ctx context.Context, id, companyID int64, idempotencyKey string) (*jobposts.ActionResult, error) {
	// 先做企业归属校验，再命中幂等缓存，避免同租户内跨企业复用 key。
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}

	idempotencyKey = strings.ToLower(strings.TrimSpace(idempotencyKey))
	cacheKey := ""
	if idempotencyKey != "" {
		cacheKey = tenantctx.Key(ctx, fmt.Sprintf("jobpost:refresh:%d:%s", id, idempotencyKey))
		if cached, cacheErr := s.refreshCache.Get(ctx, cacheKey); cacheErr == nil && !cached.IsNil() {
			var result jobposts.ActionResult
			if structErr := cached.Struct(&result); structErr == nil && result.ID > 0 {
				return &result, nil
			}
		}
	}
	if job.Status != model.JobStatusPublished {
		return nil, errConflict("仅已发布职位可刷新")
	}
	if job.RefreshedAt != "" {
		if last, parseErr := time.ParseInLocation(dbTimeLayout, job.RefreshedAt, time.UTC); parseErr == nil {
			if time.Since(last) < 24*time.Hour {
				return nil, errConflict("24 小时内已刷新，请稍后再试")
			}
		}
	}
	now := repo.NowString()
	allowed, err := repo.UpdateWithQuota(ctx, id, g.Map{"refreshed_at": now, "updated_at": now},
		companyID, quotarepo.JobRefresh, true)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "刷新职位失败")
	}
	if !allowed {
		incrementQuotaMetric(ctx, quotarepo.JobRefresh)
		return nil, errQuotaExceeded("job_refresh", "职位刷新次数已用完，请升级套餐")
	}
	refreshedAt := formatDBTime(now)
	result := &jobposts.ActionResult{ID: id, Status: model.JobStatusPublished, RefreshedAt: refreshedAt}
	if cacheKey != "" {
		_ = s.refreshCache.Set(ctx, cacheKey, *result, 24*time.Hour)
	}
	return result, nil
}

// Duplicate 复制为新草稿。
func (s *Service) Duplicate(ctx context.Context, id, companyID, companyUserID int64) (*jobposts.Job, error) {
	source, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if source == nil {
		return nil, errNotFound()
	}
	now := repo.NowString()
	data := g.Map{
		"status":                    model.JobStatusDraft,
		"company_id":                companyID,
		"publisher_company_user_id": companyUserID,
		"title":                     truncate(source.Title+"（副本）", 60),
		"category_id":               source.CategoryID,
		"employment_type":           source.EmploymentType,
		"experience_level":          source.ExperienceLevel,
		"education_level":           source.EducationLevel,
		"salary_min_cent":           source.SalaryMinCent,
		"salary_max_cent":           source.SalaryMaxCent,
		"salary_months":             source.SalaryMonths,
		"headcount":                 source.Headcount,
		"city_code":                 source.CityCode,
		"district_code":             source.DistrictCode,
		"address":                   source.Address,
		"longitude":                 source.Longitude,
		"latitude":                  source.Latitude,
		"description":               source.Description,
		"requirement":               source.Requirement,
		"benefit_tags":              source.BenefitTags,
		"is_top":                    0,
		"view_count":                0,
		"apply_count":               0,
		"offline_reason":            "",
		"created_at":                now,
		"updated_at":                now,
	}
	newID, err := repo.Create(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "复制职位失败")
	}
	created, err := repo.Get(ctx, newID)
	if err != nil || created == nil {
		return nil, resp.NewError(consts.CodeInternal, "复制职位后读取失败")
	}
	return s.full(ctx, created)
}

// Approve 审核通过：pending_review → published。
func (s *Service) Approve(ctx context.Context, id int64, remark string) (*jobposts.ActionResult, error) {
	status, err := s.applyApprove(ctx, id, remark)
	if err != nil {
		return nil, err
	}
	return &jobposts.ActionResult{ID: id, Status: status}, nil
}

// Reject 审核驳回：pending_review → rejected。
func (s *Service) Reject(ctx context.Context, id int64, remark string) (*jobposts.ActionResult, error) {
	status, err := s.applyReject(ctx, id, remark)
	if err != nil {
		return nil, err
	}
	return &jobposts.ActionResult{ID: id, Status: status}, nil
}

// Offline 平台下架：published → offline。
func (s *Service) Offline(ctx context.Context, id int64, reason string) (*jobposts.ActionResult, error) {
	if fields := validateText("reason", reason, 2, 200); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	job, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return nil, errNotFound()
	}
	if job.Status != model.JobStatusPublished {
		return nil, errConflict("仅已发布职位可下架")
	}
	if _, err = repo.Update(ctx, id, g.Map{
		"status":         model.JobStatusOffline,
		"offline_reason": truncate(reason, 255),
		"updated_at":     repo.NowString(),
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "下架职位失败")
	}
	_ = repo.CreateAuditLog(ctx, id, model.JobStatusOffline, reason, adminActorID(ctx))
	return &jobposts.ActionResult{ID: id, Status: model.JobStatusOffline}, nil
}

func (s *Service) applyApprove(ctx context.Context, id int64, remark string) (string, error) {
	if fields := validateOptionalText("remark", remark, 200); len(fields) > 0 {
		return "", errValidation(fields)
	}
	job, err := repo.Get(ctx, id)
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return "", errNotFound()
	}
	if job.Status != model.JobStatusPendingReview {
		return "", errConflict("仅待审核职位可通过审核")
	}
	now := repo.NowString()
	data := g.Map{
		"status":       model.JobStatusPublished,
		"refreshed_at": now,
		"updated_at":   now,
	}
	if job.PublishedAt == "" {
		data["published_at"] = now
	}
	// 首次发布才占用职位发布额度；已发布职位编辑后重新审核不重复扣减。
	charge := job.PublishedAt == ""
	allowed, err := repo.UpdateWithQuota(ctx, id, data, job.CompanyID, quotarepo.JobPost, charge)
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "审核通过失败")
	}
	if !allowed {
		incrementQuotaMetric(ctx, quotarepo.JobPost)
		return "", errConflict("职位发布配额已用完，无法通过审核")
	}
	_ = repo.CreateAuditLog(ctx, id, model.AuditStatusApproved, remark, adminActorID(ctx))
	return model.JobStatusPublished, nil
}

func (s *Service) applyReject(ctx context.Context, id int64, remark string) (string, error) {
	if fields := validateText("remark", remark, 2, 200); len(fields) > 0 {
		return "", errValidation(fields)
	}
	job, err := repo.Get(ctx, id)
	if err != nil {
		return "", resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return "", errNotFound()
	}
	if job.Status != model.JobStatusPendingReview {
		return "", errConflict("仅待审核职位可驳回")
	}
	if _, err = repo.Update(ctx, id, g.Map{
		"status":         model.JobStatusRejected,
		"offline_reason": truncate(remark, 255),
		"updated_at":     repo.NowString(),
	}); err != nil {
		return "", resp.NewError(consts.CodeInternal, "审核驳回失败")
	}
	_ = repo.CreateAuditLog(ctx, id, model.AuditStatusRejected, remark, adminActorID(ctx))
	return model.JobStatusRejected, nil
}

// BatchReview 批量审核，逐条返回结果，部分失败不影响其它条目。
func (s *Service) BatchReview(ctx context.Context, req jobposts.BatchReviewRequest) (*jobposts.BatchReviewResult, error) {
	var fields []jobposts.FieldError
	if req.Action != "approve" && req.Action != "reject" {
		fields = append(fields, jobposts.FieldError{Field: "action", Code: "invalid", Message: "action 只能为 approve 或 reject"})
	}
	if len(req.JobIDs) == 0 {
		fields = append(fields, jobposts.FieldError{Field: "job_ids", Code: "required", Message: "至少选择一条职位"})
	}
	if len(req.JobIDs) > 100 {
		fields = append(fields, jobposts.FieldError{Field: "job_ids", Code: "out_of_range", Message: "单次最多 100 条"})
	}
	if req.Action == "reject" {
		fields = append(fields, validateText("remark", req.Remark, 2, 200)...)
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	result := &jobposts.BatchReviewResult{Results: make([]jobposts.BatchReviewResultItem, 0, len(req.JobIDs))}
	for _, jobID := range req.JobIDs {
		item := jobposts.BatchReviewResultItem{JobID: jobID}
		var (
			status string
			err    error
		)
		if req.Action == "approve" {
			status, err = s.applyApprove(ctx, jobID, req.Remark)
		} else {
			status, err = s.applyReject(ctx, jobID, req.Remark)
		}
		if err != nil {
			item.OK = false
			item.Msg = err.Error()
			if apiErr, ok := err.(*resp.Error); ok {
				item.Code = apiErr.Code
				item.Msg = apiErr.Msg
			} else {
				item.Code = consts.CodeInternal
			}
			result.Failed++
		} else {
			item.OK = true
			item.Code = consts.CodeOK
			item.Msg = "ok"
			item.Status = status
			result.Succeeded++
		}
		result.Results = append(result.Results, item)
	}
	return result, nil
}

// DeleteForCompany 企业删除：仅 draft/rejected/closed，reason 必填。
func (s *Service) DeleteForCompany(ctx context.Context, id, companyID int64, reason string) error {
	if fields := validateText("reason", reason, 2, 200); len(fields) > 0 {
		return errValidation(fields)
	}
	job, err := repo.GetForCompany(ctx, id, companyID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return errNotFound()
	}
	switch job.Status {
	case model.JobStatusDraft, model.JobStatusRejected, model.JobStatusClosed:
	default:
		return errConflict("当前状态不允许删除")
	}
	if _, err = repo.SoftDelete(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "删除职位失败")
	}
	_ = repo.CreateAuditLog(ctx, id, "deleted", reason, adminActorID(ctx))
	return nil
}

// DeleteForAdmin 后台违规删除，reason 来自 query。
func (s *Service) DeleteForAdmin(ctx context.Context, id int64, reason string) error {
	if fields := validateText("reason", reason, 2, 200); len(fields) > 0 {
		return errValidation(fields)
	}
	job, err := repo.Get(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if job == nil {
		return errNotFound()
	}
	if _, err = repo.SoftDelete(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "删除职位失败")
	}
	_ = repo.CreateAuditLog(ctx, id, "deleted", reason, adminActorID(ctx))
	return nil
}

// ---------------------------------------------------------------------------
// DTO 组装
// ---------------------------------------------------------------------------

func (s *Service) summaries(ctx context.Context, jobs []model.Job) ([]jobposts.JobSummary, error) {
	result := make([]jobposts.JobSummary, 0, len(jobs))
	if len(jobs) == 0 {
		return result, nil
	}
	companyIDs := make([]int64, 0, len(jobs))
	categoryIDs := make([]int64, 0, len(jobs))
	cityCodes := make([]string, 0, len(jobs)*2)
	for _, job := range jobs {
		companyIDs = appendUniqueInt64(companyIDs, job.CompanyID)
		categoryIDs = appendUniqueInt64(categoryIDs, job.CategoryID)
		if job.CityCode != "" {
			cityCodes = appendUniqueString(cityCodes, job.CityCode)
		}
		if job.DistrictCode != "" {
			cityCodes = appendUniqueString(cityCodes, job.DistrictCode)
		}
	}
	companies, err := repo.CompaniesByIDs(ctx, companyIDs)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	verified := s.verifiedSet(ctx, companyIDs)
	categories := repo.CategoriesByIDs(ctx, categoryIDs)
	cities := repo.CitiesByCodes(ctx, cityCodes)
	for _, job := range jobs {
		company := companies[job.CompanyID]
		result = append(result, jobSummary(job, company, verified[job.CompanyID], categories, cities))
	}
	return result, nil
}

// SummariesByIDs 批量返回职位摘要（含 company），不含软删职位。
// 空入参直接返回空 map 且不查库；查询不限 status，供收藏/浏览历史展示下线职位。
func (s *Service) SummariesByIDs(ctx context.Context, ids []int64) (map[int64]jobposts.JobSummary, error) {
	result := make(map[int64]jobposts.JobSummary, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	jobs, err := repo.FindByIDsIncludingAllStatus(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	summaries, err := s.summaries(ctx, jobs)
	if err != nil {
		return nil, err
	}
	for _, summary := range summaries {
		result[summary.ID] = summary
	}
	return result, nil
}

func (s *Service) summary(ctx context.Context, job *model.Job) (jobposts.JobSummary, error) {
	companies, err := repo.CompaniesByIDs(ctx, []int64{job.CompanyID})
	if err != nil {
		return jobposts.JobSummary{}, resp.NewError(consts.CodeInternal, "企业信息查询失败")
	}
	verified := s.verifiedSet(ctx, []int64{job.CompanyID})
	categories := repo.CategoriesByIDs(ctx, []int64{job.CategoryID})
	codes := []string{}
	if job.CityCode != "" {
		codes = append(codes, job.CityCode)
	}
	if job.DistrictCode != "" {
		codes = append(codes, job.DistrictCode)
	}
	cities := repo.CitiesByCodes(ctx, codes)
	return jobSummary(*job, companies[job.CompanyID], verified[job.CompanyID], categories, cities), nil
}

func (s *Service) full(ctx context.Context, job *model.Job) (*jobposts.Job, error) {
	summary, err := s.summary(ctx, job)
	if err != nil {
		return nil, err
	}
	result := &jobposts.Job{
		JobSummary:    summary,
		Address:       job.Address,
		Longitude:     job.Longitude,
		Latitude:      job.Latitude,
		Description:   job.Description,
		Requirement:   job.Requirement,
		BenefitTags:   parseTags(job.BenefitTags),
		CreatedAt:     derefString(formatDBTime(job.CreatedAt)),
		UpdatedAt:     derefString(formatDBTime(job.UpdatedAt)),
		OfflineReason: job.OfflineReason,
	}
	if job.PublisherCompanyUserID > 0 {
		if user, userErr := repo.FindCompanyUser(ctx, job.PublisherCompanyUserID); userErr == nil && user != nil {
			result.Publisher = &jobposts.Publisher{
				ID:           user.ID,
				Name:         firstNonEmpty(user.Realname, user.Username),
				MobileMasked: maskMobile(user.Mobile),
			}
		}
	}
	if audit, auditErr := repo.LatestAuditLog(ctx, job.ID); auditErr == nil && audit != nil {
		status := audit.Status
		switch status {
		case model.AuditStatusApproved:
			status = model.JobStatusPublished
		}
		remark := audit.Remark
		reviewedAt := formatDBTime(audit.CreatedAt)
		result.Audit = &jobposts.AuditRecord{
			Status:     status,
			Remark:     &remark,
			ReviewedAt: reviewedAt,
		}
	}
	return result, nil
}

func (s *Service) verifiedSet(ctx context.Context, companyIDs []int64) map[int64]bool {
	return repo.VerifiedCompanyIDs(ctx, companyIDs)
}

func (s *Service) companyBrief(ctx context.Context, company model.JobCompany, verified map[int64]bool) jobposts.CompanyBrief {
	brief := jobposts.CompanyBrief{
		ID:        company.ID,
		Name:      company.Name,
		ShortName: company.ShortName,
		LogoURL:   company.Logo,
		Scale:     company.Scale,
		Verified:  verified[company.ID],
	}
	if company.IndustryID > 0 {
		if industries := repo.IndustriesByIDs(ctx, []int64{company.IndustryID}); len(industries) > 0 {
			if industry, ok := industries[company.IndustryID]; ok {
				brief.Industry = &jobposts.IndustryBrief{ID: industry.ID, Name: industry.Name}
			}
		}
	}
	if company.CityCode != "" {
		cities := repo.CitiesByCodes(ctx, []string{company.CityCode})
		code := company.CityCode
		name := company.CityCode
		province := company.ProvinceCode
		if city, ok := cities[company.CityCode]; ok {
			name = city.Name
			if city.ProvinceCode != "" {
				province = city.ProvinceCode
			}
		}
		brief.City = &jobposts.CityBrief{Code: code, Name: name}
		if province != "" {
			brief.City.ProvinceCode = &province
		}
	}
	return brief
}

func jobSummary(job model.Job, company model.JobCompany, verified bool, categories map[int64]model.JobCategory, cities map[string]model.JobCity) jobposts.JobSummary {
	summary := jobposts.JobSummary{
		ID:    job.ID,
		Title: job.Title,
		Company: jobposts.CompanyBrief{
			ID:        job.CompanyID,
			Name:      company.Name,
			ShortName: company.ShortName,
			LogoURL:   company.Logo,
			Scale:     company.Scale,
			Verified:  verified,
		},
		EmploymentType:   job.EmploymentType,
		Salary:           jobposts.SalaryRange{MinCent: job.SalaryMinCent, MaxCent: job.SalaryMaxCent, Months: job.SalaryMonths, Negotiable: job.SalaryMinCent == 0 && job.SalaryMaxCent == 0},
		ExperienceLevel:  job.ExperienceLevel,
		EducationLevel:   job.EducationLevel,
		Headcount:        job.Headcount,
		Status:           job.Status,
		IsTop:            job.IsTop == 1,
		PublishedAt:      formatDBTime(job.PublishedAt),
		RefreshedAt:      derefString(formatDBTime(job.RefreshedAt)),
		ExpiresAt:        formatDBTime(job.ExpiresAt),
		ViewCount:        job.ViewCount,
		ApplicationCount: job.ApplyCount,
	}
	if company.CityCode != "" {
		name := company.CityCode
		if city, ok := cities[company.CityCode]; ok && city.Name != "" {
			name = city.Name
		}
		summary.Company.City = &jobposts.CityBrief{Code: company.CityCode, Name: name}
	}
	if category, ok := categories[job.CategoryID]; ok {
		summary.Category = &jobposts.CategoryBrief{ID: category.ID, Name: category.Name}
	} else if job.CategoryID > 0 {
		summary.Category = &jobposts.CategoryBrief{ID: job.CategoryID}
	}
	if job.CityCode != "" {
		cityBrief := &jobposts.CityBrief{Code: job.CityCode, Name: job.CityCode}
		if city, ok := cities[job.CityCode]; ok && city.Name != "" {
			cityBrief.Name = city.Name
		}
		if job.DistrictCode != "" {
			districtCode := job.DistrictCode
			cityBrief.DistrictCode = &districtCode
			districtName := job.DistrictCode
			if district, ok := cities[job.DistrictCode]; ok && district.Name != "" {
				districtName = district.Name
			}
			cityBrief.DistrictName = &districtName
		}
		summary.City = cityBrief
	}
	return summary
}

// ---------------------------------------------------------------------------
// 校验与工具
// ---------------------------------------------------------------------------

var (
	experienceLevels = map[string]bool{"none": true, "under_1": true, "one_to_3": true, "three_to_5": true, "five_to_10": true, "over_10": true}
	educationLevels  = map[string]bool{"none": true, "high_school": true, "associate": true, "bachelor": true, "master": true, "doctor": true}
)

func validateCreate(req jobposts.CreateRequest) []jobposts.FieldError {
	var fields []jobposts.FieldError
	fields = append(fields, validateText("title", req.Title, 2, 60)...)
	if req.CategoryID < 1 {
		fields = append(fields, jobposts.FieldError{Field: "category_id", Code: "required", Message: "请选择职位分类"})
	}
	if !model.IsEmploymentType(req.EmploymentType) {
		fields = append(fields, jobposts.FieldError{Field: "employment_type", Code: "invalid", Message: "雇佣类型不合法"})
	}
	if req.ExperienceLevel != "" && !experienceLevels[req.ExperienceLevel] {
		fields = append(fields, jobposts.FieldError{Field: "experience_level", Code: "invalid", Message: "经验档位不合法"})
	}
	if req.EducationLevel != "" && !educationLevels[req.EducationLevel] {
		fields = append(fields, jobposts.FieldError{Field: "education_level", Code: "invalid", Message: "学历档位不合法"})
	}
	fields = append(fields, validateSalary(req.Salary)...)
	if req.Headcount < 0 || req.Headcount > 999 {
		fields = append(fields, jobposts.FieldError{Field: "headcount", Code: "out_of_range", Message: "招聘人数为 1-999"})
	}
	if !cityCodePattern.MatchString(req.CityCode) {
		fields = append(fields, jobposts.FieldError{Field: "city_code", Code: "invalid_format", Message: "城市编码为 6 位数字"})
	}
	if req.DistrictCode != "" && !cityCodePattern.MatchString(req.DistrictCode) {
		fields = append(fields, jobposts.FieldError{Field: "district_code", Code: "invalid_format", Message: "区域编码为 6 位数字"})
	}
	if utf8.RuneCountInString(req.Description) < 10 {
		fields = append(fields, jobposts.FieldError{Field: "description", Code: "too_short", Message: "职位描述至少 10 个字符"})
	}
	if utf8.RuneCountInString(req.Description) > 20000 {
		fields = append(fields, jobposts.FieldError{Field: "description", Code: "too_long", Message: "职位描述过长"})
	}
	fields = append(fields, validateText("requirement", req.Requirement, 2, 20000)...)
	fields = append(fields, validateTags(req.BenefitTags)...)
	return fields
}

func validateUpdate(req jobposts.UpdateRequest) []jobposts.FieldError {
	var fields []jobposts.FieldError
	if req.Title != nil {
		fields = append(fields, validateText("title", *req.Title, 2, 60)...)
	}
	if req.CategoryID != nil && *req.CategoryID < 1 {
		fields = append(fields, jobposts.FieldError{Field: "category_id", Code: "required", Message: "请选择职位分类"})
	}
	if req.EmploymentType != nil && !model.IsEmploymentType(*req.EmploymentType) {
		fields = append(fields, jobposts.FieldError{Field: "employment_type", Code: "invalid", Message: "雇佣类型不合法"})
	}
	if req.ExperienceLevel != nil && *req.ExperienceLevel != "" && !experienceLevels[*req.ExperienceLevel] {
		fields = append(fields, jobposts.FieldError{Field: "experience_level", Code: "invalid", Message: "经验档位不合法"})
	}
	if req.EducationLevel != nil && *req.EducationLevel != "" && !educationLevels[*req.EducationLevel] {
		fields = append(fields, jobposts.FieldError{Field: "education_level", Code: "invalid", Message: "学历档位不合法"})
	}
	if req.Salary != nil {
		fields = append(fields, validateSalary(*req.Salary)...)
	}
	if req.Headcount != nil && (*req.Headcount < 1 || *req.Headcount > 999) {
		fields = append(fields, jobposts.FieldError{Field: "headcount", Code: "out_of_range", Message: "招聘人数为 1-999"})
	}
	if req.CityCode != nil && !cityCodePattern.MatchString(*req.CityCode) {
		fields = append(fields, jobposts.FieldError{Field: "city_code", Code: "invalid_format", Message: "城市编码为 6 位数字"})
	}
	if req.DistrictCode != nil && *req.DistrictCode != "" && !cityCodePattern.MatchString(*req.DistrictCode) {
		fields = append(fields, jobposts.FieldError{Field: "district_code", Code: "invalid_format", Message: "区域编码为 6 位数字"})
	}
	if req.Description != nil && utf8.RuneCountInString(*req.Description) > 20000 {
		fields = append(fields, jobposts.FieldError{Field: "description", Code: "too_long", Message: "职位描述过长"})
	}
	if req.BenefitTags != nil {
		fields = append(fields, validateTags(*req.BenefitTags)...)
	}
	return fields
}

func validateSalary(salary jobposts.SalaryRange) []jobposts.FieldError {
	var fields []jobposts.FieldError
	if salary.MinCent < 0 || salary.MaxCent < 0 {
		fields = append(fields, jobposts.FieldError{Field: "salary", Code: "invalid", Message: "薪资不能为负数"})
	}
	if !salary.Negotiable && salary.MaxCent > 0 && salary.MaxCent < salary.MinCent {
		fields = append(fields, jobposts.FieldError{Field: "salary", Code: "invalid_range", Message: "最高薪资不能低于最低薪资"})
	}
	if salary.Months != 0 && (salary.Months < 12 || salary.Months > 24) {
		fields = append(fields, jobposts.FieldError{Field: "salary.months", Code: "out_of_range", Message: "年薪月数为 12-24"})
	}
	return fields
}

func validateTags(tags []string) []jobposts.FieldError {
	var fields []jobposts.FieldError
	if len(tags) > 10 {
		fields = append(fields, jobposts.FieldError{Field: "benefit_tags", Code: "too_many", Message: "福利标签最多 10 个"})
	}
	for _, tag := range tags {
		if utf8.RuneCountInString(tag) > 20 {
			fields = append(fields, jobposts.FieldError{Field: "benefit_tags", Code: "too_long", Message: "单个福利标签最多 20 个字符"})
			break
		}
	}
	return fields
}

func validateOptionalText(field, value string, max int) []jobposts.FieldError {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	if utf8.RuneCountInString(value) > max {
		return []jobposts.FieldError{{Field: field, Code: "too_long", Message: fmt.Sprintf("最多 %d 个字符", max)}}
	}
	return nil
}

func validateText(field, value string, min, max int) []jobposts.FieldError {
	length := utf8.RuneCountInString(strings.TrimSpace(value))
	if length == 0 {
		return []jobposts.FieldError{{Field: field, Code: "required", Message: "该字段必填"}}
	}
	if length < min {
		return []jobposts.FieldError{{Field: field, Code: "too_short", Message: fmt.Sprintf("至少 %d 个字符", min)}}
	}
	if length > max {
		return []jobposts.FieldError{{Field: field, Code: "too_long", Message: fmt.Sprintf("最多 %d 个字符", max)}}
	}
	return nil
}

func parseTags(raw string) []string {
	if strings.TrimSpace(raw) == "" || raw == "null" {
		return []string{}
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return []string{}
	}
	if tags == nil {
		return []string{}
	}
	return tags
}

func encodeTags(tags []string) string {
	if tags == nil {
		tags = []string{}
	}
	payload, err := json.Marshal(tags)
	if err != nil {
		return "[]"
	}
	return string(payload)
}

func formatDBTime(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	t, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		if parsed, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			t = parsed
		} else {
			return nil
		}
	}
	formatted := t.In(cst).Format(time.RFC3339)
	return &formatted
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func appendUniqueInt64(values []int64, value int64) []int64 {
	if value <= 0 {
		return values
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func appendUniqueString(values []string, value string) []string {
	if value == "" {
		return values
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func maskMobile(mobile string) string {
	if len(mobile) < 7 {
		return mobile
	}
	return mobile[:3] + "****" + mobile[len(mobile)-4:]
}
