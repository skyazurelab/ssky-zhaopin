// Package order 访问交易域的表：套餐、支付订单、权益、退款与发票。
package order

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/metrics"
	"recruit/server/internal/model"
	"recruit/server/internal/repository/quota"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

// errNoBoostCredit 表示套餐没有可用的赠送置顶次数。
var errNoBoostCredit = errors.New("no boost credit")

// OrderFilter 是订单查询条件。
type OrderFilter struct {
	CompanyID   int64
	Type        string
	Status      string
	Statuses    []string
	Keyword     string
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// InvoiceFilter 是发票查询条件。
type InvoiceFilter struct {
	CompanyID int64
	Status    string
	Page      int
	PageSize  int
}

// SubscriptionFilter 是订阅查询条件。
type SubscriptionFilter struct {
	CompanyID int64
	Status    string
	Page      int
	PageSize  int
}

// JobRow 是置顶业务需要的职位字段。
type JobRow struct {
	ID          int64   `orm:"id"`
	Title       string  `orm:"title"`
	CompanyID   int64   `orm:"company_id"`
	Status      string  `orm:"status"`
	ToppedUntil *string `orm:"topped_until"`
}

// ListPackages 返回平台已上架套餐，按价格升序。
func ListPackages(ctx context.Context) ([]model.Package, error) {
	rows := make([]model.Package, 0)
	err := tenantrepo.DB().Model("package").Ctx(ctx).
		Where("status", "enabled").
		Order("price_cent ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// GetPackage 按主键取套餐。
func GetPackage(ctx context.Context, id int64) (*model.Package, error) {
	var row model.Package
	err := tenantrepo.DB().Model("package").Ctx(ctx).Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// PackagesByIDs 批量取套餐，返回 id → 套餐。
func PackagesByIDs(ctx context.Context, ids []int64) (map[int64]model.Package, error) {
	result := make(map[int64]model.Package, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]model.Package, 0, len(ids))
	err := tenantrepo.DB().Model("package").Ctx(ctx).WhereIn("id", ids).Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

// ListOrders 返回订单分页。
func ListOrders(ctx context.Context, f OrderFilter) ([]model.PaymentOrder, int, error) {
	tid := tenantctx.ID(ctx)
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "payment_order").Unscoped()
		if f.CompanyID > 0 {
			m = m.Where("buyer_type", "company").Where("buyer_id", f.CompanyID)
		}
		if f.Type != "" {
			m = m.Where("biz_type", f.Type)
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		if len(f.Statuses) > 0 {
			m = m.WhereIn("status", f.Statuses)
		}
		if f.CreatedFrom != "" {
			m = m.WhereGTE("created_at", f.CreatedFrom)
		}
		if f.CreatedTo != "" {
			m = m.WhereLTE("created_at", f.CreatedTo)
		}
		if f.Keyword != "" {
			kw := "%" + f.Keyword + "%"
			d := dialect.ForDB(tenantrepo.DB())
			q := d.Quote
			m = m.Where("("+d.Like("order_no")+" OR "+q("buyer_id")+" IN (SELECT "+q("id")+" FROM "+q("company")+" WHERE "+q("tenant_id")+" = ? AND "+d.Like("name")+"))", kw, tid, kw)
		}
		return m
	}

	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.PaymentOrder{}, 0, nil
	}

	rows := make([]model.PaymentOrder, 0)
	if err = query().OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.PaymentOrder{}, total, nil
		}
		return nil, 0, err
	}
	return rows, total, nil
}

// GetOrder 按主键取订单。
func GetOrder(ctx context.Context, id int64) (*model.PaymentOrder, error) {
	var row model.PaymentOrder
	err := tenantrepo.Model(ctx, "payment_order").Unscoped().Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetOrderByNo 按订单号取订单。
func GetOrderByNo(ctx context.Context, orderNo string) (*model.PaymentOrder, error) {
	var row model.PaymentOrder
	err := tenantrepo.Model(ctx, "payment_order").Unscoped().Where("order_no", orderNo).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetOrderByKey 按幂等键取订单。
func GetOrderByKey(ctx context.Context, key string) (*model.PaymentOrder, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil
	}
	var row model.PaymentOrder
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "payment_order").Unscoped().
		Where("LOWER("+d.Quote("idempotency_key")+") = ?", strings.ToLower(strings.TrimSpace(key))).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateOrder 新增订单。
func CreateOrder(ctx context.Context, data g.Map) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "payment_order", data)
}

// UpdateOrder 增量更新订单。
func UpdateOrder(ctx context.Context, id int64, data g.Map) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "payment_order", data, "id", id)
	return err
}

// ExpireDue 把已过支付截止时间且未支付的订单置为 expired。
func ExpireDue(ctx context.Context, now string) (int64, error) {
	result, err := tenantrepo.Model(ctx, "payment_order").Unscoped().
		Where("status", "pending_payment").
		WhereNotNull("expires_at").
		WhereLTE("expires_at", now).
		Data(g.Map{"status": "expired", "updated_at": now}).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// GetActiveSubscription 取企业当前生效套餐。
func GetActiveSubscription(ctx context.Context, companyID int64) (*model.CompanyPackageOrder, error) {
	var row model.CompanyPackageOrder
	err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Where("company_id", companyID).
		Where("status", "active").
		Where("("+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" IS NULL OR "+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" > ?)", time.Now().UTC().Format(timeLayout)).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CountActiveBoost 统计企业当前生效的置顶单数。
func CountActiveBoost(ctx context.Context, companyID int64, now string) (int, error) {
	return tenantrepo.Model(ctx, "job_top_order").Unscoped().
		Where("company_id", companyID).
		Where("status", "active").
		WhereGT("end_at", now).
		Count()
}

// CountActiveMembers 统计企业在用子账号数（不含主账号）。
func CountActiveMembers(ctx context.Context, companyID int64) (int, error) {
	return tenantrepo.Model(ctx, "company_user").Unscoped().
		Where("company_id", companyID).
		Where("is_owner", 0).
		Where("status", "active").
		Count()
}

// CountActiveMembersByCompanies 批量统计企业在用子账号数，返回 company_id → 数量。
func CountActiveMembersByCompanies(ctx context.Context, companyIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(companyIDs))
	if len(companyIDs) == 0 {
		return result, nil
	}
	type row struct {
		CompanyID int64 `orm:"company_id"`
		Cnt       int   `orm:"cnt"`
	}
	rows := make([]row, 0, len(companyIDs))
	err := tenantrepo.Model(ctx, "company_user").Unscoped().
		Fields("company_id", "COUNT(*) AS "+dialect.ForDB(tenantrepo.DB()).Quote("cnt")).
		WhereIn("company_id", companyIDs).
		Where("is_owner", 0).
		Where("status", "active").
		Group("company_id").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.CompanyID] = r.Cnt
	}
	return result, nil
}

// ListSubscriptions 返回本租户企业的套餐订阅分页。
func ListSubscriptions(ctx context.Context, f SubscriptionFilter) ([]model.CompanyPackageOrder, int, error) {
	m := tenantrepo.Model(ctx, "company_package_order").Unscoped()
	if f.CompanyID > 0 {
		m = m.Where("company_id", f.CompanyID)
	}
	if f.Status != "" {
		// 过期状态由 expiry 任务落库；任务未开启或刚到期时这里仍按 end_at 兜底，
		// 筛选口径与配额判定保持一致。
		d := dialect.ForDB(tenantrepo.DB())
		endAt := d.Quote("end_at")
		switch f.Status {
		case "active":
			m = m.Where("status", "active").Where("("+endAt+" IS NULL OR "+endAt+" > ?)", time.Now().UTC().Format(timeLayout))
		case "expired":
			now := time.Now().UTC().Format(timeLayout)
			m = m.Where("("+d.Quote("status")+" = ? OR ("+d.Quote("status")+" = ? AND "+endAt+" IS NOT NULL AND "+endAt+" <= ?))", "expired", "active", now)
		default:
			m = m.Where("status", f.Status)
		}
	}
	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.CompanyPackageOrder{}, 0, nil
	}
	rows := make([]model.CompanyPackageOrder, 0)
	if err = m.OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.CompanyPackageOrder{}, total, nil
		}
		return nil, 0, err
	}
	return rows, total, nil
}

// GetSubscription 取本租户的订阅记录。
func GetSubscription(ctx context.Context, id int64) (*model.CompanyPackageOrder, error) {
	var row model.CompanyPackageOrder
	err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Where("id", id).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// SubscriptionQuotaUsage 是一个企业当前生效订阅的配额快照。
type SubscriptionQuotaUsage struct {
	CompanyID       int64
	JobPostLimit    int
	JobPostUsed     int
	JobRefreshLimit int
	JobRefreshUsed  int
	ResumeViewLimit int
	ResumeViewUsed  int
	BoostLimit      int
	BoostUsed       int
	MemberLimit     int
}

// ListActiveSubscriptionUsage 返回每个企业最新一条生效订阅的配额快照（end_at 未过）。
// 同一企业续费后可能同时存在多条未到期记录，配额判定始终取 id 最大的一条。
func ListActiveSubscriptionUsage(ctx context.Context, now string) ([]SubscriptionQuotaUsage, error) {
	rows := make([]model.CompanyPackageOrder, 0)
	err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Where("status", "active").
		Where("("+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" IS NULL OR "+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" > ?)", now).
		OrderDesc("company_id").
		OrderDesc("id").
		Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return []SubscriptionQuotaUsage{}, nil
		}
		return nil, err
	}
	result := make([]SubscriptionQuotaUsage, 0, len(rows))
	seen := make(map[int64]bool, len(rows))
	packageIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if seen[row.CompanyID] {
			continue
		}
		seen[row.CompanyID] = true
		packageIDs = append(packageIDs, row.PackageID)
		result = append(result, SubscriptionQuotaUsage{
			CompanyID:       row.CompanyID,
			JobPostLimit:    row.JobPostLimit,
			JobPostUsed:     row.JobPostUsed,
			JobRefreshLimit: row.JobRefreshLimit,
			JobRefreshUsed:  row.JobRefreshUsed,
			ResumeViewLimit: row.ResumeViewLimit,
			ResumeViewUsed:  row.ResumeViewUsed,
			BoostLimit:      row.BoostLimit,
			BoostUsed:       row.BoostUsed,
		})
	}
	packages, err := PackagesByIDs(ctx, packageIDs)
	if err != nil {
		return nil, err
	}
	for i := range result {
		if pkg, ok := packages[packageIDs[i]]; ok {
			result[i].MemberLimit = pkg.MemberLimit
		}
	}
	return result, nil
}

// GetSubscriptionByPaymentOrder 取由某笔支付订单开通的订阅。
func GetSubscriptionByPaymentOrder(ctx context.Context, paymentOrderID int64) (*model.CompanyPackageOrder, error) {
	var row model.CompanyPackageOrder
	err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Where("payment_order_id", paymentOrderID).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetCompanyOwnerUserID 取企业在用主账号 ID，供后台代下单记录操作人与接收提醒。
func GetCompanyOwnerUserID(ctx context.Context, companyID int64) (int64, error) {
	var row struct {
		ID int64 `orm:"id"`
	}
	err := tenantrepo.Model(ctx, "company_user").Unscoped().
		Fields("id").
		Where("company_id", companyID).
		Where("is_owner", 1).
		Where("status", "active").
		Order("id ASC").
		Limit(1).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.ID, nil
}

// CancelSubscription 把生效中且未到期的订阅置为已取消，返回受影响行数。
func CancelSubscription(ctx context.Context, id int64, now string) (int64, error) {
	result, err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Data(g.Map{"status": "cancelled"}).
		Where("id", id).
		Where("status", "active").
		Where("("+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" IS NULL OR "+dialect.ForDB(tenantrepo.DB()).Quote("end_at")+" > ?)", now).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ExpiringSubscription 是到期提醒需要的最小订阅信息。
type ExpiringSubscription struct {
	ID        int64
	CompanyID int64
	PackageID int64
	EndAt     string
}

// ListSubscriptionsEndingOn 返回 end_at 落在指定日期（UTC）的生效中订阅。
// end_at 为空的订阅不参与到期提醒。
func ListSubscriptionsEndingOn(ctx context.Context, day string) ([]ExpiringSubscription, error) {
	d := dialect.ForDB(tenantrepo.DB())
	rows, err := tenantrepo.Model(ctx, "company_package_order").Unscoped().
		Fields("id", "company_id", "package_id", "end_at").
		Where("status", "active").
		WhereNotNull("end_at").
		Where(d.DateOf(d.Quote("end_at"))+" = ?", day).
		Order("id ASC").
		All()
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	list := make([]ExpiringSubscription, 0, len(rows))
	for _, row := range rows {
		list = append(list, ExpiringSubscription{
			ID:        row["id"].Int64(),
			CompanyID: row["company_id"].Int64(),
			PackageID: row["package_id"].Int64(),
			EndAt:     row["end_at"].String(),
		})
	}
	return list, nil
}

// GetJob 取本租户未删除的职位。
func GetJob(ctx context.Context, jobID int64) (*JobRow, error) {
	var row JobRow
	err := tenantrepo.Model(ctx, "job").Unscoped().
		Fields("id", "title", "company_id", "status", "topped_until").
		Where("id", jobID).
		WhereNull("deleted_at").
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// JobsByIDs 批量取职位标题。
func JobsByIDs(ctx context.Context, ids []int64) (map[int64]JobRow, error) {
	result := make(map[int64]JobRow, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]JobRow, 0, len(ids))
	err := tenantrepo.Model(ctx, "job").Unscoped().
		Fields("id", "title", "company_id", "status", "topped_until").
		WhereIn("id", ids).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

// GetCompanyName 取企业名称。
func GetCompanyName(ctx context.Context, companyID int64) (string, error) {
	value, err := tenantrepo.Model(ctx, "company").Unscoped().Where("id", companyID).Value("name")
	if err != nil {
		if isNotFound(err) {
			return "", nil
		}
		return "", err
	}
	if value == nil {
		return "", nil
	}
	return value.String(), nil
}

// CompanyNames 批量取企业名称。
func CompanyNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	result := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	type row struct {
		ID   int64  `orm:"id"`
		Name string `orm:"name"`
	}
	rows := make([]row, 0, len(ids))
	if err := tenantrepo.Model(ctx, "company").Unscoped().Fields("id", "name").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.ID] = item.Name
	}
	return result, nil
}

// GetCompanyUser 取企业账号。
func GetCompanyUser(ctx context.Context, id int64) (*model.CompanyUser, error) {
	var row model.CompanyUser
	err := tenantrepo.Model(ctx, "company_user").Unscoped().Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GrantPackage 在支付成功后发放套餐订阅。返回是否实际发放。
func GrantPackage(ctx context.Context, order *model.PaymentOrder, now string) (bool, error) {
	granted := false
	var grantedLimits struct {
		jobPost    int
		jobRefresh int
		resumeView int
		boost      int
		member     int
	}
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, "payment_order").TX(tx).
			Data(g.Map{"biz_synced_at": now}).
			Where("id", order.ID).
			WhereNull("biz_synced_at").
			Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return nil
		}

		var pkg model.Package
		if err = tx.Model("package").Ctx(ctx).Where("id", order.BizID).Scan(&pkg); err != nil {
			if isNotFound(err) {
				return errors.New("package not found")
			}
			return err
		}
		if pkg.ID == 0 {
			return errors.New("package not found")
		}
		grantedLimits.jobPost = pkg.JobPostLimit
		grantedLimits.jobRefresh = pkg.JobRefreshLimit
		grantedLimits.resumeView = pkg.ResumeViewLimit
		grantedLimits.boost = pkg.BoostCount
		grantedLimits.member = pkg.MemberLimit

		startTime, err := time.ParseInLocation(timeLayout, now, time.UTC)
		if err != nil {
			return err
		}
		var current model.CompanyPackageOrder
		err = tenantrepo.Model(ctx, "company_package_order").TX(tx).
			Where("company_id", order.BuyerID).
			Where("status", "active").
			OrderDesc("id").
			Limit(1).
			Scan(&current)
		if err != nil && !isNotFound(err) {
			return err
		}
		if current.ID != 0 && current.EndAt != nil {
			if end, parseErr := time.ParseInLocation(timeLayout, *current.EndAt, time.UTC); parseErr == nil && end.After(startTime) {
				startTime = end
			}
		}
		endTime := startTime.AddDate(0, 0, pkg.DurationDays)

		_, err = tenantrepo.Model(ctx, "company_package_order").TX(tx).Data(g.Map{
			"company_id":        order.BuyerID,
			"company_user_id":   order.CompanyUserID,
			"package_id":        pkg.ID,
			"payment_order_id":  order.ID,
			"status":            "active",
			"start_at":          startTime.Format(timeLayout),
			"end_at":            endTime.Format(timeLayout),
			"job_post_limit":    pkg.JobPostLimit,
			"job_post_used":     0,
			"job_refresh_limit": pkg.JobRefreshLimit,
			"job_refresh_used":  0,
			"resume_view_limit": pkg.ResumeViewLimit,
			"resume_view_used":  0,
			"boost_limit":       pkg.BoostCount,
			"boost_used":        0,
		}).Insert()
		if err != nil {
			return err
		}
		granted = true
		return nil
	})
	if err == nil && granted {
		code := ""
		if info, ok := tenantctx.From(ctx); ok {
			code = info.Code
		}
		metrics.SetPackageQuotaUsage(code, "job_post", 0, grantedLimits.jobPost)
		metrics.SetPackageQuotaUsage(code, "job_refresh", 0, grantedLimits.jobRefresh)
		metrics.SetPackageQuotaUsage(code, "resume_view", 0, grantedLimits.resumeView)
		metrics.SetPackageQuotaUsage(code, "boost", 0, grantedLimits.boost)
		memberUsed, _ := CountActiveMembers(ctx, order.BuyerID)
		metrics.SetPackageQuotaUsage(code, "member", memberUsed, grantedLimits.member)
	}
	return granted, err
}

// topWindowTX 计算置顶生效区间：职位已在置顶中时从原结束时间顺延。
func topWindowTX(ctx context.Context, tx gdb.TX, jobID int64, topDays int, now string) (string, string, error) {
	startTime, err := time.ParseInLocation(timeLayout, now, time.UTC)
	if err != nil {
		return "", "", err
	}
	var job model.Job
	if err = tenantrepo.Model(ctx, "job").TX(tx).Where("id", jobID).Scan(&job); err != nil && !isNotFound(err) {
		return "", "", err
	}
	if job.ID != 0 && job.ToppedUntil != "" {
		if end, parseErr := time.ParseInLocation(timeLayout, job.ToppedUntil, time.UTC); parseErr == nil && end.After(startTime) {
			startTime = end
		}
	}
	return startTime.Format(timeLayout), startTime.AddDate(0, 0, topDays).Format(timeLayout), nil
}

// RedeemBoostCredit 在同一事务内创建已支付的赠送到量订单并立即生效。
// data 需包含 payment_order 的写入字段；used=false 表示套餐无可用赠送次数，未写入任何数据。
func RedeemBoostCredit(ctx context.Context, data g.Map, companyID, jobID int64, topDays int, amountCent int64, now string) (int64, bool, error) {
	var orderID int64
	used := false
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		orderID = 0
		used = false
		id, err := tenantrepo.Model(ctx, "payment_order").TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		startAt, endAt, err := topWindowTX(ctx, tx, jobID, topDays, now)
		if err != nil {
			return err
		}
		unitPrice := int64(0)
		if topDays > 0 {
			unitPrice = amountCent / int64(topDays)
		}
		if _, err = tenantrepo.Model(ctx, "job_top_order").TX(tx).Data(g.Map{
			"company_id":       companyID,
			"company_user_id":  data["company_user_id"],
			"job_id":           jobID,
			"payment_order_id": id,
			"top_days":         topDays,
			"unit_price_cent":  unitPrice,
			"amount_cent":      amountCent,
			"status":           "active",
			"start_at":         startAt,
			"end_at":           endAt,
		}).Insert(); err != nil {
			return err
		}
		if _, err = tenantrepo.Model(ctx, "job").TX(tx).Where("id", jobID).Data(g.Map{
			"is_top":       1,
			"topped_until": endAt,
		}).Update(); err != nil {
			return err
		}
		// 扣减放在最后：任一步失败都会整体回滚，避免赠送次数与权益不一致。
		decision, err := quota.ConsumeTX(ctx, tx, companyID, quota.Boost)
		if err != nil {
			return err
		}
		if !decision.Managed || !decision.Allowed {
			return errNoBoostCredit
		}
		orderID = id
		used = true
		return nil
	})
	if errors.Is(err, errNoBoostCredit) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return orderID, used, nil
}

// GrantBoost 在支付成功后发放职位置顶。
func GrantBoost(ctx context.Context, order *model.PaymentOrder, now string) (bool, error) {
	granted := false
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, "payment_order").TX(tx).
			Data(g.Map{"biz_synced_at": now}).
			Where("id", order.ID).
			WhereNull("biz_synced_at").
			Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return nil
		}

		// biz_id 存职位 ID；置顶天数在下单时已写入 job_top_order 待生效行。

		var top model.JobTopOrder
		err = tenantrepo.Model(ctx, "job_top_order").TX(tx).
			Where("payment_order_id", order.ID).
			OrderDesc("id").
			Limit(1).
			Scan(&top)
		if err != nil && !isNotFound(err) {
			return err
		}
		if top.ID == 0 {
			return errors.New("boost order not found")
		}

		startAt, endAt, err := topWindowTX(ctx, tx, order.BizID, top.TopDays, now)
		if err != nil {
			return err
		}
		if _, err = tenantrepo.Model(ctx, "job_top_order").TX(tx).Where("id", top.ID).Data(g.Map{
			"status":   "active",
			"start_at": startAt,
			"end_at":   endAt,
		}).Update(); err != nil {
			return err
		}
		if _, err = tenantrepo.Model(ctx, "job").TX(tx).Where("id", order.BizID).Data(g.Map{
			"is_top":       1,
			"topped_until": endAt,
		}).Update(); err != nil {
			return err
		}
		granted = true
		return nil
	})

	return granted, err
}

// CreateTopOrder 创建待生效的置顶单（下单时写入，支付后激活）。
func CreateTopOrder(ctx context.Context, data g.Map) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "job_top_order", data)
}

// GetRefundByKey 按幂等键取退款单。
func GetRefundByKey(ctx context.Context, key string) (*model.PaymentRefund, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil
	}
	var row model.PaymentRefund
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "payment_refund").Unscoped().
		Where("LOWER("+d.Quote("idempotency_key")+") = ?", strings.ToLower(strings.TrimSpace(key))).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateRefund 新增退款单。
func CreateRefund(ctx context.Context, data g.Map) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "payment_refund", data)
}

// UpdateRefund 增量更新退款单。
func UpdateRefund(ctx context.Context, id int64, data g.Map) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "payment_refund", data, "id", id)
	return err
}

// ListInvoices 返回发票分页。
func ListInvoices(ctx context.Context, f InvoiceFilter) ([]model.InvoiceRequest, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "invoice_request").Unscoped()
		if f.CompanyID > 0 {
			m = m.Where("company_id", f.CompanyID)
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		return m
	}
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.InvoiceRequest{}, 0, nil
	}
	rows := make([]model.InvoiceRequest, 0)
	if err = query().OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.InvoiceRequest{}, total, nil
		}
		return nil, 0, err
	}
	return rows, total, nil
}

// GetInvoice 按主键取发票申请。
func GetInvoice(ctx context.Context, id int64) (*model.InvoiceRequest, error) {
	var row model.InvoiceRequest
	err := tenantrepo.Model(ctx, "invoice_request").Unscoped().Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// OrdersByIDs 取指定订单，companyID>0 时限定企业。
func OrdersByIDs(ctx context.Context, ids []int64, companyID int64) ([]model.PaymentOrder, error) {
	rows := make([]model.PaymentOrder, 0, len(ids))
	if len(ids) == 0 {
		return rows, nil
	}
	m := tenantrepo.Model(ctx, "payment_order").Unscoped().WhereIn("id", ids)
	if companyID > 0 {
		m = m.Where("buyer_type", "company").Where("buyer_id", companyID)
	}
	if err := m.Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.PaymentOrder{}, nil
		}
		return nil, err
	}
	return rows, nil
}

// InvoicedOrderIDs 返回已开票（未被驳回/取消）的订单 ID。
func InvoicedOrderIDs(ctx context.Context, orderIDs []int64) ([]int64, error) {
	if len(orderIDs) == 0 {
		return []int64{}, nil
	}
	type row struct {
		ID     int64  `orm:"id"`
		Status string `orm:"status"`
	}
	type line struct {
		InvoiceRequestID int64 `orm:"invoice_request_id"`
		PaymentOrderID   int64 `orm:"payment_order_id"`
	}
	lines := make([]line, 0)
	if err := tenantrepo.Model(ctx, "invoice_order").Unscoped().
		Fields("invoice_request_id", "payment_order_id").
		WhereIn("payment_order_id", orderIDs).
		Scan(&lines); err != nil {
		if isNotFound(err) {
			return []int64{}, nil
		}
		return nil, err
	}
	if len(lines) == 0 {
		return []int64{}, nil
	}
	requestIDs := make([]int64, 0, len(lines))
	for _, item := range lines {
		requestIDs = append(requestIDs, item.InvoiceRequestID)
	}
	statusRows := make([]row, 0)
	if err := tenantrepo.Model(ctx, "invoice_request").Unscoped().
		Fields("id", "status").
		WhereIn("id", requestIDs).
		Scan(&statusRows); err != nil && !isNotFound(err) {
		return nil, err
	}
	active := make(map[int64]bool, len(statusRows))
	for _, item := range statusRows {
		if item.Status != "rejected" && item.Status != "cancelled" {
			active[item.ID] = true
		}
	}
	result := make([]int64, 0, len(lines))
	for _, item := range lines {
		if active[item.InvoiceRequestID] {
			result = append(result, item.PaymentOrderID)
		}
	}
	return result, nil
}

// CreateInvoice 创建发票申请并写入订单关联。
func CreateInvoice(ctx context.Context, data g.Map, lines []g.Map) (int64, error) {
	var invoiceID int64
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, err := tenantrepo.Model(ctx, "invoice_request").TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		invoiceID = id
		for _, line := range lines {
			line["invoice_request_id"] = id
			if _, err = tenantrepo.Model(ctx, "invoice_order").TX(tx).Data(line).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	return invoiceID, err
}

// UpdateInvoice 增量更新发票申请。
func UpdateInvoice(ctx context.Context, id int64, data g.Map) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "invoice_request", data, "id", id)
	return err
}

// InvoiceOrderIDs 返回一张发票申请包含的订单 ID。
func InvoiceOrderIDs(ctx context.Context, invoiceID int64) ([]int64, error) {
	type row struct {
		PaymentOrderID int64 `orm:"payment_order_id"`
	}
	rows := make([]row, 0)
	err := tenantrepo.Model(ctx, "invoice_order").Unscoped().
		Fields("payment_order_id").
		Where("invoice_request_id", invoiceID).
		OrderAsc("payment_order_id").
		Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return []int64{}, nil
		}
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, item := range rows {
		ids = append(ids, item.PaymentOrderID)
	}
	return ids, nil
}

// InvoiceOrderIDsBatch 批量返回发票 → 订单 ID。
func InvoiceOrderIDsBatch(ctx context.Context, invoiceIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(invoiceIDs))
	if len(invoiceIDs) == 0 {
		return result, nil
	}
	type row struct {
		InvoiceRequestID int64 `orm:"invoice_request_id"`
		PaymentOrderID   int64 `orm:"payment_order_id"`
	}
	rows := make([]row, 0)
	err := tenantrepo.Model(ctx, "invoice_order").Unscoped().
		Fields("invoice_request_id", "payment_order_id").
		WhereIn("invoice_request_id", invoiceIDs).
		OrderAsc("payment_order_id").
		Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, item := range rows {
		result[item.InvoiceRequestID] = append(result[item.InvoiceRequestID], item.PaymentOrderID)
	}
	return result, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}

// MarkPaid 把待支付订单推进为已支付，返回是否由本次调用完成状态迁移。
func MarkPaid(ctx context.Context, id int64, transactionNo, channel, method, payload, now string, paidCent int64) (bool, error) {
	result, err := tenantrepo.Model(ctx, "payment_order").Unscoped().
		Data(g.Map{
			"status":         "paid",
			"paid_at":        now,
			"paid_cent":      paidCent,
			"transaction_no": transactionNo,
			"pay_channel":    channel,
			"pay_method":     method,
			"notify_status":  20,
			"notify_payload": payload,
			"notify_at":      now,
		}).
		Where("id", id).
		Where("status", "pending_payment").
		Update()
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// RecordNotify 记录收到但未推进状态的支付回调报文。
func RecordNotify(ctx context.Context, id int64, payload, now string, status int) error {
	_, err := tenantrepo.Model(ctx, "payment_order").Unscoped().
		Data(g.Map{"notify_status": status, "notify_payload": payload, "notify_at": now}).
		Where("id", id).
		Update()
	return err
}

// ClosePendingTopOrder 关闭与订单关联的待生效置顶单。
func ClosePendingTopOrder(ctx context.Context, paymentOrderID int64) error {
	_, err := tenantrepo.Model(ctx, "job_top_order").Unscoped().
		Data(g.Map{"status": "closed"}).
		Where("payment_order_id", paymentOrderID).
		Where("status", "pending_payment").
		Update()
	return err
}

// GetInvoiceByKey 按幂等键取发票申请。
func GetInvoiceByKey(ctx context.Context, key string) (*model.InvoiceRequest, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil
	}
	var row model.InvoiceRequest
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "invoice_request").Unscoped().
		Where("LOWER("+d.Quote("idempotency_key")+") = ?", strings.ToLower(strings.TrimSpace(key))).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// TopDaysByOrderIDs 批量返回支付订单对应的置顶天数。
func TopDaysByOrderIDs(ctx context.Context, orderIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(orderIDs))
	if len(orderIDs) == 0 {
		return result, nil
	}
	type row struct {
		PaymentOrderID int64 `orm:"payment_order_id"`
		TopDays        int   `orm:"top_days"`
	}
	rows := make([]row, 0, len(orderIDs))
	err := tenantrepo.Model(ctx, "job_top_order").Unscoped().
		Fields("payment_order_id", "top_days").
		WhereIn("payment_order_id", orderIDs).
		Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, item := range rows {
		result[item.PaymentOrderID] = item.TopDays
	}
	return result, nil
}
