// Package jobpost 是职位域的唯一数据访问层。
//
// 租户表的读写统一走 repository/tenant 的 Model/Create/Update/Delete，租户条件由
// 上下文注入；job_category、industry、city 属于全局字典，没有 tenant_id 列，
// 因此这里直接通过 tenant.DB() 读取（仅限本 repository 内部）。
package jobpost

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	quotarepo "recruit/server/internal/repository/quota"
	regionrepo "recruit/server/internal/repository/region"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// 数据库时间格式：库内 UTC，秒级精度。
const dbTimeLayout = "2006-01-02 15:04:05"

// scopedModel 返回带租户作用域、且关闭 GoFrame 自动软时间维护的模型。
// 自动软时间会把 sqlite 的 TEXT 时间列写成 0，并在无字段信息时注入 NULL，
// 因此本域统一自行维护 created_at/updated_at/deleted_at，行为在 sqlite/MySQL 一致。
func scopedModel(ctx context.Context, table string) *gdb.Model {
	return tenantrepo.Model(ctx, table).Unscoped()
}

// isNoRows 把“查无此行”归一化为 (nil, nil)，让上层统一返回 404。
func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// job.deleted_at 在当前 DDL 中尚未建列（docs/db/ddl/003_tenant.sql）。
// 这里按实际表结构自适应：有列走软删除，无列退化为硬删除，保证上线前 DDL
// 未跟进的租户仍可用；补列后无需改代码即自动切换为软删除。
var softDeleteSupport sync.Map

func jobHasDeletedAt(ctx context.Context) bool {
	db := tenantrepo.DB()
	if cached, ok := softDeleteSupport.Load(db); ok {
		return cached.(bool)
	}
	fields, err := db.TableFields(ctx, "job")
	supported := false
	if err == nil {
		for name := range fields {
			if strings.EqualFold(name, "deleted_at") {
				supported = true
				break
			}
		}
	}
	softDeleteSupport.Store(db, supported)
	return supported
}

func notDeleted(ctx context.Context, m *gdb.Model) *gdb.Model {
	if jobHasDeletedAt(ctx) {
		return m.WhereNull("deleted_at")
	}
	return m
}

func jobUpdateWhere(ctx context.Context, id int64) (string, []any) {
	d := dialect.ForDB(tenantrepo.DB())
	if jobHasDeletedAt(ctx) {
		return d.Quote("id") + " = ? AND " + d.Quote("deleted_at") + " IS NULL", []any{id}
	}
	return d.Quote("id") + " = ?", []any{id}
}

// NowString 返回当前 UTC 时间的库内格式。
func NowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

// NowPlusDaysString 返回 now+n 天的库内格式。
func NowPlusDaysString(days int) string {
	return time.Now().UTC().AddDate(0, 0, days).Format(dbTimeLayout)
}

// ListFilter 是职位列表查询条件。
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
	// Public 为 true 时只返回 published、未过期、企业状态正常的职位（C 端）。
	Public    bool
	Page      int
	PageSize  int
	Sort      string
	WithTotal bool
}

// List 返回职位行与总数。with_total=false 时 total 为 0。
func List(ctx context.Context, f ListFilter) ([]model.Job, int, error) {
	total := 0
	if f.WithTotal {
		count, err := applyListFilter(scopedModel(ctx, "job"), ctx, f).Count()
		if err != nil {
			return nil, 0, err
		}
		total = count
	}
	result, err := applyListFilter(scopedModel(ctx, "job"), ctx, f).
		Page(f.Page, f.PageSize).
		Order(orderClause(f.Sort)).
		All()
	if err != nil {
		return nil, 0, err
	}
	var jobs []model.Job
	if err = result.Structs(&jobs); err != nil {
		return nil, 0, err
	}
	return jobs, total, nil
}

func applyListFilter(m *gdb.Model, ctx context.Context, f ListFilter) *gdb.Model {
	m = notDeleted(ctx, m)
	if f.CompanyID > 0 {
		m = m.Where("company_id", f.CompanyID)
	}
	if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if f.CategoryID > 0 {
		m = m.Where("category_id", f.CategoryID)
	}
	if f.IndustryID > 0 {
		d := dialect.ForDB(tenantrepo.DB())
		q := d.Quote
		m = m.Where(q("company_id")+" IN (SELECT "+q("id")+" FROM "+q("company")+" WHERE "+q("tenant_id")+" = ? AND "+q("industry_id")+" = ?)", tenantctx.ID(ctx), f.IndustryID)
	}
	if f.EmploymentType != "" {
		m = m.Where("employment_type", f.EmploymentType)
	}
	if f.CityCode != "" {
		m = m.Where("city_code", f.CityCode)
	}
	if f.DistrictCode != "" {
		m = m.Where("district_code", f.DistrictCode)
	}
	if f.SalaryMinCent > 0 {
		// 与职位薪资区间求交集：职位上限不低于筛选下限。
		m = m.WhereGTE("salary_max_cent", f.SalaryMinCent)
	}
	if f.Experience != "" {
		m = m.Where("experience_level", f.Experience)
	}
	if f.Education != "" {
		m = m.Where("education_level", f.Education)
	}
	if f.IsTop != nil {
		if *f.IsTop {
			m = m.Where("is_top", 1)
		} else {
			m = m.Where("is_top", 0)
		}
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		d := dialect.ForDB(tenantrepo.DB())
		q := d.Quote
		m = m.Where(
			"("+d.Like("title")+" OR "+q("company_id")+" IN (SELECT "+q("id")+" FROM "+q("company")+" WHERE "+q("tenant_id")+" = ? AND ("+d.Like("name")+" OR "+d.Like("short_name")+")))",
			like, tenantctx.ID(ctx), like, like,
		)
	}
	if f.Public {
		d := dialect.ForDB(tenantrepo.DB())
		q := d.Quote
		expiresAt := q("expires_at")
		m = m.Where("status", model.JobStatusPublished).
			Where("("+expiresAt+" IS NULL OR "+expiresAt+" > ?)", NowString()).
			Where(q("company_id")+" IN (SELECT "+q("id")+" FROM "+q("company")+" WHERE "+q("tenant_id")+" = ? AND "+q("status")+" = ?)", tenantctx.ID(ctx), "active")
	}
	return m
}

// orderClause 把契约 sort 参数限制在白名单内，杜绝 SQL 注入。
func orderClause(sort string) string {
	d := dialect.ForDB(tenantrepo.DB())
	q := d.Quote
	fallback := q("is_top") + " DESC, " + q("refreshed_at") + " DESC, " + q("id") + " DESC"
	if strings.TrimSpace(sort) == "" {
		return fallback
	}
	allowed := map[string]string{
		"id":              q("id"),
		"published_at":    q("published_at"),
		"refreshed_at":    q("refreshed_at"),
		"created_at":      q("created_at"),
		"updated_at":      q("updated_at"),
		"salary_min_cent": q("salary_min_cent"),
		"salary_max_cent": q("salary_max_cent"),
		"view_count":      q("view_count"),
		"apply_count":     q("apply_count"),
		"is_top":          q("is_top"),
	}
	var parts []string
	for _, item := range strings.Split(sort, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		direction := "ASC"
		field := item
		if strings.HasPrefix(item, "-") {
			direction = "DESC"
			field = item[1:]
		}
		column, ok := allowed[field]
		if !ok {
			continue
		}
		parts = append(parts, column+" "+direction)
	}
	if len(parts) == 0 {
		return fallback
	}
	return strings.Join(parts, ", ") + ", " + q("id") + " DESC"
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "%", `\%`)
	value = strings.ReplaceAll(value, "_", `\_`)
	return value
}

// Get 按主键读取当前租户的未删除职位；不存在返回 (nil, nil)。
func Get(ctx context.Context, id int64) (*model.Job, error) {
	var job model.Job
	if err := notDeleted(ctx, scopedModel(ctx, "job")).
		Where("id", id).
		Scan(&job); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if job.ID == 0 {
		return nil, nil
	}
	return &job, nil
}

// GetForCompany 读取本企业名下的职位。
func GetForCompany(ctx context.Context, id, companyID int64) (*model.Job, error) {
	var job model.Job
	if err := notDeleted(ctx, scopedModel(ctx, "job")).
		Where("id", id).
		Where("company_id", companyID).
		Scan(&job); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if job.ID == 0 {
		return nil, nil
	}
	return &job, nil
}

// FindByIDsIncludingAllStatus 按 ID 批量读取当前租户未删除的职位，不限状态。
//
// 收藏与浏览历史需要展示已下线/已关闭职位（前端置灰），因此不能复用只返回
// published 的列表查询；deleted_at 非空的职位仍排除。空入参不发送 SQL。
func FindByIDsIncludingAllStatus(ctx context.Context, ids []int64) ([]model.Job, error) {
	if len(ids) == 0 {
		return []model.Job{}, nil
	}
	rows := make([]model.Job, 0, len(ids))
	err := notDeleted(ctx, scopedModel(ctx, "job")).
		WhereIn("id", ids).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// Create 插入职位，tenant_id 由租户 hook 注入。
func Create(ctx context.Context, data g.Map) (int64, error) {
	return scopedModel(ctx, "job").Data(data).InsertAndGetId()
}

// Update 局部更新职位，返回受影响行数。
func Update(ctx context.Context, id int64, data g.Map) (int64, error) {
	where, args := jobUpdateWhere(ctx, id)
	result, err := scopedModel(ctx, "job").Data(data).Where(where, args...).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// UpdateWithQuota 在同一事务内扣减套餐配额并更新职位。
//
// charge=false 时只更新职位（用于已发布职位的重新审核，避免重复扣减）。
// 返回 allowed=false 表示套餐额度已用完，事务已回滚。
func UpdateWithQuota(ctx context.Context, id int64, data g.Map, companyID int64, kind quotarepo.Kind, charge bool) (bool, error) {
	allowed := true
	where, args := jobUpdateWhere(ctx, id)
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if charge {
			result, err := quotarepo.ConsumeTX(ctx, tx, companyID, kind)
			if err != nil {
				return err
			}
			if result.Managed && !result.Allowed {
				allowed = false
				return quotarepo.ErrExhausted
			}
		}
		_, err := scopedModel(ctx, "job").TX(tx).Data(data).Where(where, args...).Update()
		return err
	})
	if err != nil && !errors.Is(err, quotarepo.ErrExhausted) {
		return false, err
	}
	return allowed, nil
}

// SoftDelete 软删除职位。
func SoftDelete(ctx context.Context, id int64) (int64, error) {
	if !jobHasDeletedAt(ctx) {
		// DDL 尚未提供 deleted_at 时的兼容路径：保留审核日志，物理删除职位行。
		return tenantrepo.Delete(ctx, "job", "id", id)
	}
	now := NowString()
	return Update(ctx, id, g.Map{"deleted_at": now, "updated_at": now})
}

// CountCompanyJobs 统计企业当前在招（published 且未过期）的职位数。
func CountCompanyJobs(ctx context.Context, companyID int64) (int, error) {
	d := dialect.ForDB(tenantrepo.DB())
	expiresAt := d.Quote("expires_at")
	return notDeleted(ctx, scopedModel(ctx, "job")).
		Where("company_id", companyID).
		Where("status", model.JobStatusPublished).
		Where("("+expiresAt+" IS NULL OR "+expiresAt+" > ?)", NowString()).
		Count()
}

// SimilarJobIDs 返回同分类下最多 limit 条已发布职位的 id。
func SimilarJobIDs(ctx context.Context, categoryID, excludeID int64, limit int) ([]int64, error) {
	if categoryID <= 0 {
		return []int64{}, nil
	}
	rows, err := notDeleted(ctx, scopedModel(ctx, "job")).
		Fields("id").
		Where("category_id", categoryID).
		Where("status", model.JobStatusPublished).
		WhereNot("id", excludeID).
		Order("is_top DESC, refreshed_at DESC, id DESC").
		Limit(limit).
		Array()
	if err != nil {
		return []int64{}, err
	}
	return rows.Int64s(), nil
}

// Stats 返回后台列表的待办计数（本租户全量）。
func Stats(ctx context.Context) (pending, published, rejected int, err error) {
	base := func() *gdb.Model { return notDeleted(ctx, scopedModel(ctx, "job")) }
	if pending, err = base().Where("status", model.JobStatusPendingReview).Count(); err != nil {
		return
	}
	if published, err = base().Where("status", model.JobStatusPublished).Count(); err != nil {
		return
	}
	if rejected, err = base().Where("status", model.JobStatusRejected).Count(); err != nil {
		return
	}
	return
}

// CompaniesByIDs 批量读取企业行。
func CompaniesByIDs(ctx context.Context, ids []int64) (map[int64]model.JobCompany, error) {
	result := make(map[int64]model.JobCompany, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []model.JobCompany
	if err := scopedModel(ctx, "company").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

// GetCompany 读取单个企业（用于 C 端详情）。
func GetCompany(ctx context.Context, id int64) (*model.JobCompany, error) {
	var row model.JobCompany
	if err := scopedModel(ctx, "company").Where("id", id).Scan(&row); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// VerifiedCompanyIDs 返回已完成认证（company_auth.status=approved）的企业 id 集合。
// 认证表缺失时返回空集合，不影响主流程。
func VerifiedCompanyIDs(ctx context.Context, ids []int64) map[int64]bool {
	result := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return result
	}
	var rows []struct {
		CompanyID int64 `orm:"company_id"`
	}
	err := scopedModel(ctx, "company_auth").
		Fields("company_id").
		WhereIn("company_id", ids).
		Where("status", "approved").
		Scan(&rows)
	if err != nil {
		return result
	}
	for _, row := range rows {
		result[row.CompanyID] = true
	}
	return result
}

// FindCompanyUser 按企业账号 id 读取 company_user（租户隔离）。
func FindCompanyUser(ctx context.Context, id int64) (*model.JobCompanyUser, error) {
	var row model.JobCompanyUser
	if err := scopedModel(ctx, "company_user").Where("id", id).Scan(&row); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// LookupCompanyUser 按 id 或 username 读取企业账号，便于不同登录域复用。
func LookupCompanyUser(ctx context.Context, idOrUsername string) (*model.JobCompanyUser, error) {
	var row model.JobCompanyUser
	m := scopedModel(ctx, "company_user")
	if isNumeric(idOrUsername) {
		m = m.Where("id", idOrUsername)
	} else {
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(idOrUsername)))
	}
	if err := m.Scan(&row); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateAuditLog 写入审核/状态变更记录。
func CreateAuditLog(ctx context.Context, jobID int64, status, remark string, adminID int64) error {
	now := NowString()
	_, err := scopedModel(ctx, "job_audit_log").Data(g.Map{
		"job_id":            jobID,
		"status":            status,
		"remark":            remark,
		"operator_admin_id": adminID,
		"created_at":        now,
		"updated_at":        now,
	}).Insert()
	return err
}

// LatestAuditLog 读取职位最近一条审核记录；不存在返回 nil。
func LatestAuditLog(ctx context.Context, jobID int64) (*model.JobAuditLog, error) {
	var row model.JobAuditLog
	err := scopedModel(ctx, "job_audit_log").
		Where("job_id", jobID).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

func isNumeric(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// 全局字典：没有 tenant_id，直接通过 tenant.DB() 读取。
// ---------------------------------------------------------------------------

// CategoriesByIDs 批量读取职位分类；表缺失时静默返回空集合。
func CategoriesByIDs(ctx context.Context, ids []int64) map[int64]model.JobCategory {
	result := make(map[int64]model.JobCategory, len(ids))
	if len(ids) == 0 {
		return result
	}
	var rows []model.JobCategory
	if err := tenantrepo.DB().Model("job_category").Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return result
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result
}

// IndustriesByIDs 批量读取行业；表缺失时静默返回空集合。
func IndustriesByIDs(ctx context.Context, ids []int64) map[int64]model.JobIndustry {
	result := make(map[int64]model.JobIndustry, len(ids))
	if len(ids) == 0 {
		return result
	}
	var rows []model.JobIndustry
	if err := tenantrepo.DB().Model("industry").Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return result
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result
}

// CitiesByCodes 从全局 region 表批量读取市/区县行政区划；表缺失时返回空集合，调用方回退为编码本身。
func CitiesByCodes(ctx context.Context, codes []string) map[string]model.JobCity {
	result := make(map[string]model.JobCity, len(codes))
	rows, err := regionrepo.ByCodes(ctx, codes)
	if err != nil {
		return result
	}
	for code, row := range rows {
		result[code] = model.JobCity{Code: row.Code, Name: row.Name, ProvinceCode: row.ProvinceCode}
	}
	return result
}
