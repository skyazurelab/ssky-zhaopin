// Package company 是企业域的唯一数据访问层。
//
// 租户表（company / company_user / company_auth / company_image /
// company_package_order / job / job_apply / interview / chat_*）统一走
// repository/tenant 的 Model；industry、region、package 属于全局表，没有
// tenant_id 列，因此通过 tenant.DB() 直接读取（仅限本 repository 内部）。
package company

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/biztime"
	"recruit/server/internal/dialect"
	"recruit/server/internal/metrics"
	"recruit/server/internal/model"
	regionrepo "recruit/server/internal/repository/region"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// dbTimeLayout 与库内 datetime 列一致：UTC、秒级。
const dbTimeLayout = "2006-01-02 15:04:05"

// NowString 返回当前 UTC 时间的库内格式。
func NowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

// scopedModel 返回带租户作用域、且关闭 GoFrame 自动软时间维护的模型。
func scopedModel(ctx context.Context, table string) *gdb.Model {
	return tenantrepo.Model(ctx, table).Unscoped()
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// job 表的 deleted_at 由 M4-T3 补列；未跟进的库退化为不按软删过滤，
// 与 repository/jobpost 的自适应策略保持一致。
var jobSoftDelete sync.Map

func jobHasDeletedAt(ctx context.Context) bool {
	db := tenantrepo.DB()
	if cached, ok := jobSoftDelete.Load(db); ok {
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
	jobSoftDelete.Store(db, supported)
	return supported
}

func publishedJobWhere(ctx context.Context, alias string) string {
	d := dialect.ForDB(tenantrepo.DB())
	prefix := d.Quote(alias) + "."
	status := prefix + d.Quote("status")
	if !jobHasDeletedAt(ctx) {
		return status + " = 'published'"
	}
	return status + " = 'published' AND " + prefix + d.Quote("deleted_at") + " IS NULL"
}

// ---------------------------------------------------------------------------
// 查询条件
// ---------------------------------------------------------------------------

// ListFilter 是企业列表条件（C 端与后台共用，PublicOnly 区分）。
type ListFilter struct {
	Keyword    string
	IndustryID int64
	Scale      string
	CityCode   string
	Verified   *bool
	HasJobs    bool
	Status     string
	PublicOnly bool
	Page       int
	PageSize   int
	Sort       string
	WithTotal  bool
}

// List 返回企业行与总数。
func List(ctx context.Context, f ListFilter) ([]model.Company, int, error) {
	total := 0
	if f.WithTotal {
		count, err := applyFilter(scopedModel(ctx, "company"), ctx, f).Count()
		if err != nil {
			return nil, 0, err
		}
		total = count
	}
	rows := make([]model.Company, 0, f.PageSize)
	err := applyFilter(scopedModel(ctx, "company"), ctx, f).
		Page(f.Page, f.PageSize).
		Order(orderClause(ctx, f)).
		Scan(&rows)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func applyFilter(m *gdb.Model, ctx context.Context, f ListFilter) *gdb.Model {
	if f.PublicOnly {
		m = m.Where("status", "active")
	} else if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where("("+d.Like("name")+" OR "+d.Like("short_name")+")", like, like)
	}
	if f.IndustryID > 0 {
		m = m.Where("industry_id", f.IndustryID)
	}
	if f.Scale != "" {
		m = m.Where("scale", f.Scale)
	}
	if f.CityCode != "" {
		m = m.Where("city_code", f.CityCode)
	}
	d := dialect.ForDB(tenantrepo.DB())
	q := d.Quote
	if f.Verified != nil {
		companyID := q("company") + "." + q("id")
		companyTenant := q("company") + "." + q("tenant_id")
		sub := "SELECT 1 FROM " + q("company_auth") + " " + q("ca") +
			" WHERE " + q("ca") + "." + q("tenant_id") + " = " + companyTenant +
			" AND " + q("ca") + "." + q("company_id") + " = " + companyID +
			" AND " + q("ca") + "." + q("status") + " = 'approved'"
		if *f.Verified {
			m = m.Where("EXISTS (" + sub + ")")
		} else {
			m = m.Where("NOT EXISTS (" + sub + ")")
		}
	}
	if f.HasJobs {
		sub := "SELECT 1 FROM " + q("job") + " " + q("j") +
			" WHERE " + q("j") + "." + q("tenant_id") + " = " + q("company") + "." + q("tenant_id") +
			" AND " + q("j") + "." + q("company_id") + " = " + q("company") + "." + q("id") +
			" AND " + publishedJobWhere(ctx, "j")
		m = m.Where("EXISTS (" + sub + ")")
	}
	return m
}

// orderClause 把契约里的 "-field,field" 排序串映射为白名单 SQL。
func orderClause(ctx context.Context, f ListFilter) string {
	d := dialect.ForDB(tenantrepo.DB())
	q := d.Quote
	jobCount := "(SELECT COUNT(*) FROM " + q("job") + " " + q("j") +
		" WHERE " + q("j") + "." + q("tenant_id") + " = " + q("company") + "." + q("tenant_id") +
		" AND " + q("j") + "." + q("company_id") + " = " + q("company") + "." + q("id") +
		" AND " + publishedJobWhere(ctx, "j") + ")"
	columns := map[string]string{
		"id":         q("id"),
		"name":       q("name"),
		"created_at": q("created_at"),
		"status":     q("status"),
		"job_count":  jobCount,
	}
	if sort := strings.TrimSpace(f.Sort); sort != "" {
		parts := make([]string, 0, 3)
		for _, item := range strings.Split(sort, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			direction := "ASC"
			if strings.HasPrefix(item, "-") {
				direction = "DESC"
				item = strings.TrimPrefix(item, "-")
			}
			column, ok := columns[item]
			if !ok {
				continue
			}
			parts = append(parts, column+" "+direction)
		}
		if len(parts) > 0 {
			return strings.Join(parts, ", ")
		}
	}
	// 默认：认证企业优先，其次在招职位多的靠前，最后按 id 稳定排序。
	verified := "CASE WHEN EXISTS (SELECT 1 FROM " + q("company_auth") + " " + q("ca") +
		" WHERE " + q("ca") + "." + q("tenant_id") + " = " + q("company") + "." + q("tenant_id") +
		" AND " + q("ca") + "." + q("company_id") + " = " + q("company") + "." + q("id") +
		" AND " + q("ca") + "." + q("status") + " = 'approved') THEN 0 ELSE 1 END"
	return verified + " ASC, " + jobCount + " DESC, " + q("id") + " ASC"
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")
	return replacer.Replace(value)
}

// Get 读取单个企业；不存在返回 (nil, nil)。
func Get(ctx context.Context, id int64) (*model.Company, error) {
	var row model.Company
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

// Update 更新企业资料。
func Update(ctx context.Context, id int64, data g.Map) error {
	_, err := scopedModel(ctx, "company").Data(data).Where("id", id).Update()
	return err
}

// ---------------------------------------------------------------------------
// 认证与企业相册
// ---------------------------------------------------------------------------

// AuthsByCompanyIDs 批量读取认证记录。
func AuthsByCompanyIDs(ctx context.Context, ids []int64) (map[int64]model.CompanyAuth, error) {
	result := make(map[int64]model.CompanyAuth, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []model.CompanyAuth
	if err := scopedModel(ctx, "company_auth").WhereIn("company_id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.CompanyID] = row
	}
	return result, nil
}

// AuthByCompanyID 读取单条认证记录；不存在返回 (nil, nil)。
func AuthByCompanyID(ctx context.Context, companyID int64) (*model.CompanyAuth, error) {
	var row model.CompanyAuth
	if err := scopedModel(ctx, "company_auth").Where("company_id", companyID).Scan(&row); err != nil {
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

// ImagesByCompanyIDs 批量读取企业相册，按公司分组。
func ImagesByCompanyIDs(ctx context.Context, ids []int64) (map[int64][]model.CompanyImage, error) {
	result := make(map[int64][]model.CompanyImage, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []model.CompanyImage
	if err := scopedModel(ctx, "company_image").
		WhereIn("company_id", ids).
		Where("status", "enabled").
		Order("sort ASC, id ASC").
		Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.CompanyID] = append(result[row.CompanyID], row)
	}
	return result, nil
}

// ImageInput 是相册全量覆盖的入参。
type ImageInput struct {
	FileID int64
	URL    string
	Sort   int
}

// ReplaceImages 在一个事务内全量覆盖企业相册。
func ReplaceImages(ctx context.Context, companyID int64, images []ImageInput) error {
	now := NowString()
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("company_image").Ctx(ctx).
			Where("tenant_id", tenantctx.ID(ctx)).
			Where("company_id", companyID).
			Delete(); err != nil {
			return err
		}
		for _, image := range images {
			if _, err := tx.Model("company_image").Ctx(ctx).Unscoped().Data(g.Map{
				"tenant_id":  tenantctx.ID(ctx),
				"company_id": companyID,
				"file_id":    image.FileID,
				"url":        image.URL,
				"sort":       image.Sort,
				"status":     "enabled",
				"created_at": now,
				"updated_at": now,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------------------------------------------------------------------------
// 企业账号
// ---------------------------------------------------------------------------

// MembersByCompanyID 返回企业全部子账号：主账号优先、id 升序。
func MembersByCompanyID(ctx context.Context, companyID int64) ([]model.CompanyUser, error) {
	rows := make([]model.CompanyUser, 0, 8)
	err := scopedModel(ctx, "company_user").
		Where("company_id", companyID).
		Order("is_owner DESC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// GetMember 读取企业下的某个子账号；不存在返回 (nil, nil)。
func GetMember(ctx context.Context, companyID, id int64) (*model.CompanyUser, error) {
	var row model.CompanyUser
	if err := scopedModel(ctx, "company_user").
		Where("company_id", companyID).
		Where("id", id).
		Scan(&row); err != nil {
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

// GetOwner 读取企业主账号；不存在返回 (nil, nil)。
func GetOwner(ctx context.Context, companyID int64) (*model.CompanyUser, error) {
	var row model.CompanyUser
	if err := scopedModel(ctx, "company_user").
		Where("company_id", companyID).
		Where("is_owner", 1).
		Order("id ASC").
		Scan(&row); err != nil {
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

// GetOwnerOfCompanyIDs 批量读取主账号，用于后台列表。
func GetOwnerOfCompanyIDs(ctx context.Context, ids []int64) (map[int64]model.CompanyUser, error) {
	result := make(map[int64]model.CompanyUser, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []model.CompanyUser
	if err := scopedModel(ctx, "company_user").
		WhereIn("company_id", ids).
		Where("is_owner", 1).
		Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if _, exists := result[row.CompanyID]; !exists {
			result[row.CompanyID] = row
		}
	}
	return result, nil
}

// CountUsername 判断账号在本租户内是否已被占用（大小写不敏感）。
func CountUsername(ctx context.Context, username string) (int, error) {
	d := dialect.ForDB(tenantrepo.DB())
	return scopedModel(ctx, "company_user").
		Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(username))).Count()
}

// CountMobile 判断手机号在本租户内是否已被占用。
func CountMobile(ctx context.Context, mobile string) (int, error) {
	return scopedModel(ctx, "company_user").Where("mobile", mobile).Count()
}

// ErrMemberLimit 表示套餐子账号席位已用完。
var ErrMemberLimit = errors.New("member limit reached")

// memberSeatLocks 串行化同一实例内的席位分配。
//
// MySQL 下还会通过 SELECT ... FOR UPDATE 锁定套餐订单行，覆盖多实例并发；
// SQLite 没有行锁语法，只能依赖这里的进程内互斥，测试与单实例部署同样安全。
var memberSeatLocks [64]sync.Mutex

func lockMemberSeat(companyID int64) func() {
	index := companyID % int64(len(memberSeatLocks))
	if index < 0 {
		index = -index
	}
	mu := &memberSeatLocks[index]
	mu.Lock()
	return mu.Unlock
}

func mysqlDialect() bool {
	config := tenantrepo.DB().GetConfig()
	return config != nil && strings.EqualFold(strings.TrimSpace(config.Type), "mysql")
}

// memberSeatUsage 在事务内锁住生效套餐并统计活跃非主账号席位。
// managed=false 表示当前没有有效套餐，调用方不应限制席位。
func memberSeatUsage(ctx context.Context, tx gdb.TX, companyID int64) (managed bool, used, limit int, err error) {
	var order struct {
		ID        int64 `orm:"id"`
		PackageID int64 `orm:"package_id"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	endAt := d.Quote("end_at")
	query := scopedModel(ctx, "company_package_order").TX(tx).
		Fields("id", "package_id").
		Where("company_id", companyID).
		Where("status", "active").
		Where("("+endAt+" IS NULL OR "+endAt+" > ?)", NowString())
	if mysqlDialect() {
		query = query.LockUpdate()
	}
	err = query.OrderDesc("id").Limit(1).Scan(&order)
	if err != nil && !isNoRows(err) {
		return false, 0, 0, err
	}
	if order.ID == 0 {
		return false, 0, 0, nil
	}
	var pkg struct {
		MemberLimit int `orm:"member_limit"`
	}
	err = tenantrepo.DB().Model("package").Ctx(ctx).TX(tx).
		Fields("member_limit").
		Where("id", order.PackageID).
		Scan(&pkg)
	if err != nil && !isNoRows(err) {
		return false, 0, 0, err
	}
	current, err := scopedModel(ctx, "company_user").TX(tx).
		Where("company_id", companyID).
		Where("is_owner", 0).
		Where("status", "active").
		Count()
	if err != nil {
		return false, 0, 0, err
	}
	return true, current, pkg.MemberLimit, nil
}

func reportMemberQuota(ctx context.Context, managed bool, err error, used, limit int) {
	code := ""
	if info, ok := tenantctx.From(ctx); ok {
		code = info.Code
	}
	switch {
	case managed:
		metrics.SetPackageQuotaUsage(code, "member", used, limit)
	case err == nil:
		metrics.DeletePackageQuotaUsage(code, "member")
	}
}

// CreateMemberWithQuota 在事务内校验套餐子账号上限并创建子账号。
//
// 没有有效套餐或 member_limit=0 时不限制；席位按活跃非主账号统计。
// 并发创建时先串行化，再在 MySQL 上锁住套餐订单行，避免多个请求同时
// 通过上限校验造成超卖。
func CreateMemberWithQuota(ctx context.Context, companyID int64, data g.Map) (int64, error) {
	unlock := lockMemberSeat(companyID)
	defer unlock()

	var id int64
	managed := false
	used, limit := 0, 0
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		managed, used, limit = false, 0, 0
		var seatErr error
		managed, used, limit, seatErr = memberSeatUsage(ctx, tx, companyID)
		if seatErr != nil {
			return seatErr
		}
		if managed && limit > 0 && used >= limit {
			return ErrMemberLimit
		}
		newID, err := tenantrepo.Model(ctx, "company_user").TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		id = newID
		if managed {
			used++
		}
		return nil
	})
	reportMemberQuota(ctx, managed, err, used, limit)
	return id, err
}

// CreateMember 写入子账号并返回自增 id（不做配额校验）。
func CreateMember(ctx context.Context, data g.Map) (int64, error) {
	return tenantrepo.Create(ctx, "company_user", data)
}

// UpdateMember 更新企业下的子账号。
func UpdateMember(ctx context.Context, companyID, id int64, data g.Map) (int64, error) {
	result, err := scopedModel(ctx, "company_user").
		Data(data).
		Where("company_id", companyID).
		Where("id", id).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// EnableMemberWithQuota 在事务内校验席位后重新启用子账号。
//
// 仅在目标状态为 active 且当前不是 active 时校验，避免改姓名等更新误触上限；
// 并发路径与创建一致：实例内串行化 + MySQL 订单行锁。
func EnableMemberWithQuota(ctx context.Context, companyID, id int64, data g.Map) (int64, error) {
	unlock := lockMemberSeat(companyID)
	defer unlock()

	var affected int64
	managed := false
	used, limit := 0, 0
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		managed, used, limit = false, 0, 0
		var row struct {
			ID     int64  `orm:"id"`
			Status string `orm:"status"`
		}
		err := scopedModel(ctx, "company_user").TX(tx).
			Fields("id", "status").
			Where("company_id", companyID).
			Where("id", id).
			Scan(&row)
		if err != nil && !isNoRows(err) {
			return err
		}
		if row.ID == 0 {
			return nil
		}
		target, _ := data["status"].(string)
		if row.Status != "active" && target == "active" {
			var seatErr error
			managed, used, limit, seatErr = memberSeatUsage(ctx, tx, companyID)
			if seatErr != nil {
				return seatErr
			}
			if managed && limit > 0 && used >= limit {
				return ErrMemberLimit
			}
		}
		result, err := scopedModel(ctx, "company_user").TX(tx).Data(data).
			Where("company_id", companyID).
			Where("id", id).
			Update()
		if err != nil {
			return err
		}
		affected, err = result.RowsAffected()
		if err != nil {
			return err
		}
		if managed {
			used++
		}
		return nil
	})
	reportMemberQuota(ctx, managed, err, used, limit)
	return affected, err
}

// ---------------------------------------------------------------------------
// 职位、投递、面试、会话计数
// ---------------------------------------------------------------------------

// JobStats 是企业在招/待审职位计数。
type JobStats struct {
	Total         int
	Published     int
	PendingReview int
	Offline       int
}

// JobCounts 批量统计各企业已发布且未删除的职位数。
func JobCounts(ctx context.Context, ids []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []struct {
		CompanyID int64 `orm:"company_id"`
		Total     int   `orm:"total"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	err := scopedModel(ctx, "job").
		Fields("company_id", "COUNT(*) AS "+d.Quote("total")).
		WhereIn("company_id", ids).
		Where("status", "published").
		Group("company_id").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.CompanyID] = row.Total
	}
	return result, nil
}

// JobStatsByCompanyIDs 批量统计后台列表需要的职位分布。
func JobStatsByCompanyIDs(ctx context.Context, ids []int64) (map[int64]JobStats, error) {
	result := make(map[int64]JobStats, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []struct {
		CompanyID int64  `orm:"company_id"`
		Status    string `orm:"status"`
		Total     int    `orm:"total"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	err := scopedModel(ctx, "job").
		Fields("company_id", "status", "COUNT(*) AS "+d.Quote("total")).
		WhereIn("company_id", ids).
		Group("company_id", "status").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		stats := result[row.CompanyID]
		stats.Total += row.Total
		switch row.Status {
		case "published":
			stats.Published += row.Total
		case "pending_review":
			stats.PendingReview += row.Total
		case "offline":
			stats.Offline += row.Total
		}
		result[row.CompanyID] = stats
	}
	return result, nil
}

// CompanyJobStats 统计单个企业。
func CompanyJobStats(ctx context.Context, companyID int64) (JobStats, error) {
	stats, err := JobStatsByCompanyIDs(ctx, []int64{companyID})
	if err != nil {
		return JobStats{}, err
	}
	return stats[companyID], nil
}

// ApplicationCounts 返回今日投递数与待处理投递数。
func ApplicationCounts(ctx context.Context, companyID int64) (today, pending int, err error) {
	// created_at 存 UTC，业务「今日」按 CST 自然日：把 CST 零点换算成 UTC 存储值再比较。
	todayStart := biztime.DayStartUTC(time.Now()).Format(dbTimeLayout)
	if today, err = scopedModel(ctx, "job_apply").
		Where("company_id", companyID).
		WhereGTE("created_at", todayStart).
		Count(); err != nil {
		return 0, 0, err
	}
	pending, err = scopedModel(ctx, "job_apply").
		Where("company_id", companyID).
		WhereIn("status", []string{"submitted", "viewed", "communicating"}).
		Count()
	return today, pending, err
}

// PendingInterviewCount 返回待确认的面试邀约数。
func PendingInterviewCount(ctx context.Context, companyID int64) (int, error) {
	return scopedModel(ctx, "interview").
		Where("company_id", companyID).
		Where("status", "pending").
		Count()
}

// UnreadMessageCount 汇总企业侧未读消息数。
func UnreadMessageCount(ctx context.Context, companyID int64) (int, error) {
	var row struct {
		Total int `orm:"total"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	err := scopedModel(ctx, "chat_conversation").
		Fields("COALESCE(SUM("+d.Quote("company_unread")+"), 0) AS "+d.Quote("total")).
		Where("company_id", companyID).
		Scan(&row)
	if err != nil {
		if isNoRows(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.Total, nil
}

// ---------------------------------------------------------------------------
// 套餐
// ---------------------------------------------------------------------------

// ActivePackage 读取企业当前有效套餐；无有效套餐返回 (nil, nil)。
func ActivePackage(ctx context.Context, companyID int64) (*model.CompanyPackage, error) {
	var row model.CompanyPackage
	d := dialect.ForDB(tenantrepo.DB())
	endAt := d.Quote("end_at")
	err := scopedModel(ctx, "company_package_order").
		Fields(d.Quote("id")+" AS "+d.Quote("order_id"), "package_id", "start_at", "end_at",
			"job_post_limit", "job_post_used", "job_refresh_limit", "job_refresh_used",
			"resume_view_limit", "resume_view_used", "boost_limit", "boost_used").
		Where("company_id", companyID).
		Where("status", "active").
		Where("("+endAt+" IS NULL OR "+endAt+" > ?)", NowString()).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.OrderID == 0 {
		return nil, nil
	}
	var pkg struct {
		Name string `orm:"name"`
	}
	if err = tenantrepo.DB().Model("package").Ctx(ctx).
		Fields("name").
		Where("id", row.PackageID).
		Scan(&pkg); err != nil && !isNoRows(err) {
		return nil, err
	}
	row.Name = pkg.Name
	return &row, nil
}

// ActivePackagesByCompanyIDs 批量读取有效套餐，用于后台列表。
func ActivePackagesByCompanyIDs(ctx context.Context, ids []int64) (map[int64]model.CompanyPackage, error) {
	result := make(map[int64]model.CompanyPackage, len(ids))
	for _, id := range ids {
		row, err := ActivePackage(ctx, id)
		if err != nil {
			return nil, err
		}
		if row != nil {
			result[id] = *row
		}
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// 收藏
// ---------------------------------------------------------------------------

// IsFavorite 判断用户是否收藏了该企业。
func IsFavorite(ctx context.Context, userID, companyID int64) bool {
	if userID <= 0 || companyID <= 0 {
		return false
	}
	count, err := scopedModel(ctx, "favorite").
		Where("user_id", userID).
		Where("favorite_type", "company").
		Where("target_id", companyID).
		Count()
	return err == nil && count > 0
}

// ---------------------------------------------------------------------------
// 全局字典（无 tenant_id）
// ---------------------------------------------------------------------------

// IndustryNames 批量读取行业名称。
func IndustryNames(ctx context.Context, ids []int64) map[int64]string {
	result := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return result
	}
	var rows []struct {
		ID   int64  `orm:"id"`
		Name string `orm:"name"`
	}
	if err := tenantrepo.DB().Model("industry").Ctx(ctx).Fields("id", "name").WhereIn("id", ids).Scan(&rows); err != nil {
		return result
	}
	for _, row := range rows {
		result[row.ID] = row.Name
	}
	return result
}

// CityNames 批量读取市/区县名称；区划读取统一走 repository/region。
func CityNames(ctx context.Context, codes []string) map[string]string {
	return regionrepo.Names(ctx, codes)
}

// ---------------------------------------------------------------------------
// 补充查询
// ---------------------------------------------------------------------------

// GetUserByID 按 id 读取企业端账号（不限 company_id，用于登录主体解析）。
func GetUserByID(ctx context.Context, id int64) (*model.CompanyUser, error) {
	var row model.CompanyUser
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

// ResetAuthForRename 在企业全称变更后把认证记录退回待审核。
func ResetAuthForRename(ctx context.Context, companyID int64) error {
	_, err := scopedModel(ctx, "company_auth").
		Data(g.Map{
			"status":       "pending_review",
			"audit_remark": "",
			"audited_by":   0,
			"audited_at":   nil,
			"updated_at":   NowString(),
		}).
		Where("company_id", companyID).
		Update()
	return err
}

// MarkAuthReviewed 写入审核结论；认证记录不存在时不报错。
func MarkAuthReviewed(ctx context.Context, companyID int64, status, remark string, adminID int64, at string) error {
	_, err := scopedModel(ctx, "company_auth").
		Data(g.Map{
			"status":       status,
			"audit_remark": remark,
			"audited_by":   adminID,
			"audited_at":   at,
			"updated_at":   at,
		}).
		Where("company_id", companyID).
		Update()
	return err
}

// CountByStatus 统计本租户企业数；status 为空表示全部。
func CountByStatus(ctx context.Context, status string) (int, error) {
	m := scopedModel(ctx, "company")
	if status != "" {
		m = m.Where("status", status)
	}
	return m.Count()
}

// GetAdminName 读取审核管理员名称，用于详情展示。
func GetAdminName(ctx context.Context, id int64) (string, error) {
	var row struct {
		Name     string `orm:"name"`
		Username string `orm:"username"`
	}
	err := tenantrepo.DB().Model("admin_user").Ctx(ctx).
		Fields("name", "username").
		Where("id", id).
		Scan(&row)
	if err != nil {
		// 精简库可能没有 name 列，退化为只取 username。
		if fallback := tenantrepo.DB().Model("admin_user").Ctx(ctx).
			Fields("username").
			Where("id", id).
			Scan(&row); fallback != nil {
			if isNoRows(fallback) {
				return "", nil
			}
			return "", fallback
		}
	}
	if strings.TrimSpace(row.Name) != "" {
		return row.Name, nil
	}
	return row.Username, nil
}
