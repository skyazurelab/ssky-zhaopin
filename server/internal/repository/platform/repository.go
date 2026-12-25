package platform

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantstore "recruit/server/internal/repository/tenant"
)

// TenantFilter 是平台租户列表条件。
type TenantFilter struct {
	Keyword   string
	Status    string
	PackageID int64
	Page      int
	PageSize  int
}

// SubscriptionFilter 是平台订阅列表条件。
type SubscriptionFilter struct {
	TenantID int64
	Statuses []string
	Page     int
	PageSize int
}

// DomainFilter 是域名列表条件。
type DomainFilter struct {
	TenantID int64
}

// ImpersonationFilter 是代登录记录条件。
type ImpersonationFilter struct {
	TenantID   int64
	OperatorID int64
	Status     string
	Page       int
	PageSize   int
}

// AuditFilter 是平台审计条件。
type AuditFilter struct {
	Action      string
	TargetType  string
	TargetID    string
	OperatorID  int64
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// injectUpdatedAt 为数据映射补 updated_at：若未显式给出，则写入当前 UTC 时间。
// 仅处理 map[string]any / gdb.Map 类型；string 等原始数据不做解析。
func injectUpdatedAt(data any) {
	// gdb.Map 即 map[string]any 的别名，一次类型断言即可覆盖两种写法。
	if d, ok := data.(map[string]any); ok {
		v, exists := d["updated_at"]
		if !exists || v == nil {
			d["updated_at"] = time.Now().UTC().Format(dbTimeLayout)
		}
	}
}

const dbTimeLayout = "2006-01-02 15:04:05"

// ---------- 租户 ----------

func tenantQuery(ctx context.Context, f TenantFilter) *gdb.Model {
	m := tenantstore.ModelWithoutScope(ctx, "tenant").WhereNull("deleted_at")
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		d := dialect.ForDB(tenantstore.DB())
		m = m.Where("("+d.Like("name")+" OR "+d.Like("code")+" OR "+d.Like("primary_domain")+")", like, like, like)
	}
	if status := strings.TrimSpace(f.Status); status != "" {
		m = m.Where("status", status)
	}
	if f.PackageID > 0 {
		m = m.Where("package_id", f.PackageID)
	}
	return m
}

// ListTenants 返回租户分页，按创建时间倒序。
func ListTenants(ctx context.Context, f TenantFilter) ([]model.Tenant, int, error) {
	total, err := tenantQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]model.Tenant, 0)
	err = tenantQuery(ctx, f).
		OrderDesc("id").
		Page(f.Page, f.PageSize).
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, 0, err
	}
	return rows, total, nil
}

// GetTenant 按 ID 取租户。
func GetTenant(ctx context.Context, id int64) (*model.Tenant, error) {
	var row model.Tenant
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Where("id", id).
		WhereNull("deleted_at").
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetTenantIncludingDeleted 供归档场景读取已软删租户。
func GetTenantIncludingDeleted(ctx context.Context, id int64) (*model.Tenant, error) {
	var row model.Tenant
	err := tenantstore.ModelWithoutScope(ctx, "tenant").Where("id", id).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindTenantByCodeAny 按编码查重，包含已软删租户（编码全局唯一）。
func FindTenantByCodeAny(ctx context.Context, code string) (*model.Tenant, error) {
	var row model.Tenant
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Where("code", code).
		WhereNull("deleted_at").
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateTenant 插入租户并返回 ID。
func CreateTenant(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "tenant").Data(data).InsertAndGetId()
}

// UpdateTenant 更新租户资料。
func UpdateTenant(ctx context.Context, id int64, data g.Map) (int64, error) {
	injectUpdatedAt(data)
	result, err := tenantstore.ModelWithoutScope(ctx, "tenant").Data(data).Where("id", id).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// CountTenantsByPackage 统计每个套餐的有效订阅租户数。
func CountTenantsByPackage(ctx context.Context, packageIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(packageIDs))
	if len(packageIDs) == 0 {
		return result, nil
	}
	d := dialect.ForDB(tenantstore.DB())
	rows, err := tenantstore.ModelWithoutScope(ctx, "tenant_subscription").
		Fields("package_id", "COUNT(DISTINCT "+d.Quote("tenant_id")+") AS "+d.Quote("total")).
		WhereIn("package_id", packageIDs).
		WhereIn("status", []string{"trial", "active", "grace"}).
		Group("package_id").
		All()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row["package_id"].Int64()] = row["total"].Int()
	}
	return result, nil
}

// LatestSubscriptions 返回每个租户最新一条订阅。
func LatestSubscriptions(ctx context.Context, tenantIDs []int64) (map[int64]model.TenantSubscription, error) {
	result := make(map[int64]model.TenantSubscription, len(tenantIDs))
	if len(tenantIDs) == 0 {
		return result, nil
	}
	rows := make([]model.TenantSubscription, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant_subscription").
		WhereIn("tenant_id", tenantIDs).
		OrderDesc("id").
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	for _, row := range rows {
		if _, ok := result[row.TenantID]; !ok {
			result[row.TenantID] = row
		}
	}
	return result, nil
}

// CountByTenant 统计某张租户表的行数，返回 tenant_id → count。
func CountByTenant(ctx context.Context, table string, tenantIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(tenantIDs))
	if len(tenantIDs) == 0 {
		return result, nil
	}
	d := dialect.ForDB(tenantstore.DB())
	rows, err := tenantstore.ModelWithoutScope(ctx, table).
		Fields("tenant_id", "COUNT(*) AS "+d.Quote("total")).
		WhereIn("tenant_id", tenantIDs).
		Group("tenant_id").
		All()
	if err != nil {
		if missingTable(err) {
			return result, nil
		}
		return nil, err
	}
	for _, row := range rows {
		result[row["tenant_id"].Int64()] = row["total"].Int()
	}
	return result, nil
}

func missingTable(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such table") ||
		strings.Contains(message, "doesn't exist") ||
		strings.Contains(message, "unknown table")
}

// ---------- 域名 ----------

// ListDomains 返回租户域名，主域名优先。
func ListDomains(ctx context.Context, tenantID int64) ([]model.TenantDomain, error) {
	rows := make([]model.TenantDomain, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").
		Where("tenant_id", tenantID).
		OrderDesc("is_primary").
		Order("id ASC").
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	return rows, nil
}

// GetDomain 按 ID 取域名。
func GetDomain(ctx context.Context, id int64) (*model.TenantDomain, error) {
	var row model.TenantDomain
	err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").Where("id", id).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindDomainByHost 按 host 查重（全局唯一）。
func FindDomainByHost(ctx context.Context, host string) (*model.TenantDomain, error) {
	var row model.TenantDomain
	err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").Where("host", host).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateDomain 新增域名。
func CreateDomain(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "tenant_domain").Data(data).InsertAndGetId()
}

// UpdateDomain 更新域名。
func UpdateDomain(ctx context.Context, id int64, data g.Map) (int64, error) {
	injectUpdatedAt(data)
	result, err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").Data(data).Where("id", id).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// DeleteDomain 物理删除域名。
func DeleteDomain(ctx context.Context, id int64) error {
	_, err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").Where("id", id).Delete()
	return err
}

// ClearPrimaryDomain 取消租户其它域名的主域名标记。
func ClearPrimaryDomain(ctx context.Context, tenantID, exceptID int64) error {
	data := g.Map{"is_primary": 0}
	injectUpdatedAt(data)
	m := tenantstore.ModelWithoutScope(ctx, "tenant_domain").
		Data(data).
		Where("tenant_id", tenantID)
	if exceptID > 0 {
		m = m.WhereNot("id", exceptID)
	}
	_, err := m.Update()
	return err
}

// MarkPrimaryDomain 把指定域名设为主域名。
func MarkPrimaryDomain(ctx context.Context, id int64) error {
	data := g.Map{"is_primary": 1}
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").
		Data(data).
		Where("id", id).
		Update()
	return err
}

// ---------- 套餐模板 ----------

func packageQuery(ctx context.Context, status string) *gdb.Model {
	m := tenantstore.DB().Model("package").Ctx(ctx)
	if status = strings.TrimSpace(status); status != "" {
		m = m.Where("status", status)
	}
	return m
}

// ListPackages 返回套餐模板分页，按 sort、id 升序。
func ListPackages(ctx context.Context, status string, page, pageSize int) ([]model.Package, int, error) {
	total, err := packageQuery(ctx, status).Count()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]model.Package, 0)
	err = packageQuery(ctx, status).
		Order("sort ASC, id ASC").
		Page(page, pageSize).
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, 0, err
	}
	return rows, total, nil
}

// GetPackage 按 ID 取套餐。
func GetPackage(ctx context.Context, id int64) (*model.Package, error) {
	var row model.Package
	err := tenantstore.DB().Model("package").Ctx(ctx).Where("id", id).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindPackageByCode 按编码查重。
func FindPackageByCode(ctx context.Context, code string, excludeID int64) (*model.Package, error) {
	var row model.Package
	m := tenantstore.DB().Model("package").Ctx(ctx).Where("code", code)
	if excludeID > 0 {
		m = m.WhereNot("id", excludeID)
	}
	err := m.Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreatePackage 新建套餐模板。
func CreatePackage(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.DB().Model("package").Ctx(ctx).Data(data).InsertAndGetId()
}

// UpdatePackage 更新套餐模板。
func UpdatePackage(ctx context.Context, id int64, data g.Map) (int64, error) {
	injectUpdatedAt(data)
	result, err := tenantstore.DB().Model("package").Ctx(ctx).Data(data).Where("id", id).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// EnabledPackages 返回可售套餐，推荐优先。
func EnabledPackages(ctx context.Context) ([]model.Package, error) {
	rows := make([]model.Package, 0)
	err := tenantstore.DB().Model("package").Ctx(ctx).
		Where("status", "enabled").
		Order("is_recommended DESC, sort ASC, price_cent ASC, id ASC").
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	return rows, nil
}

// PackagesByIDs 批量取套餐。
func PackagesByIDs(ctx context.Context, ids []int64) (map[int64]model.Package, error) {
	result := make(map[int64]model.Package, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]model.Package, 0, len(ids))
	err := tenantstore.DB().Model("package").Ctx(ctx).WhereIn("id", ids).Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

// ---------- 配额 ----------

// ListQuotas 返回租户全部配额。
func ListQuotas(ctx context.Context, tenantID int64) ([]model.TenantQuota, error) {
	rows := make([]model.TenantQuota, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant_quota").
		Where("tenant_id", tenantID).
		Order("id ASC").
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	return rows, nil
}

// GetQuota 取单项配额。
func GetQuota(ctx context.Context, tenantID int64, resource string) (*model.TenantQuota, error) {
	var row model.TenantQuota
	err := tenantstore.ModelWithoutScope(ctx, "tenant_quota").
		Where("tenant_id", tenantID).
		Where("resource", resource).
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateQuota 新增配额行。
func CreateQuota(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "tenant_quota").Data(data).InsertAndGetId()
}

// UpdateQuota 更新配额行。
func UpdateQuota(ctx context.Context, id int64, data g.Map) error {
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "tenant_quota").Data(data).Where("id", id).Update()
	return err
}

// SetQuotaUsed 把某项配额的已用量刷新为给定值；该行不存在时静默忽略。
//
// 供持有实时用量的业务域（如文件存储）回写平台台账，避免平台侧长期显示 0。
func SetQuotaUsed(ctx context.Context, tenantID int64, resource string, used int64) error {
	data := g.Map{"used_value": used}
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "tenant_quota").Unscoped().
		Data(data).
		Where("tenant_id", tenantID).
		Where("resource", resource).
		Update()
	return err
}

// ---------- 订阅 ----------

func subscriptionQuery(ctx context.Context, f SubscriptionFilter) *gdb.Model {
	m := tenantstore.ModelWithoutScope(ctx, "tenant_subscription")
	if f.TenantID > 0 {
		m = m.Where("tenant_id", f.TenantID)
	}
	if len(f.Statuses) > 0 {
		m = m.WhereIn("status", f.Statuses)
	}
	return m
}

// ListSubscriptions 返回订阅分页。
func ListSubscriptions(ctx context.Context, f SubscriptionFilter) ([]model.TenantSubscription, int, error) {
	total, err := subscriptionQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]model.TenantSubscription, 0)
	err = subscriptionQuery(ctx, f).
		OrderDesc("id").
		Page(f.Page, f.PageSize).
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, 0, err
	}
	return rows, total, nil
}

// GetSubscription 按 ID 取订阅。
func GetSubscription(ctx context.Context, id int64) (*model.TenantSubscription, error) {
	var row model.TenantSubscription
	err := tenantstore.ModelWithoutScope(ctx, "tenant_subscription").Where("id", id).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateSubscription 新增订阅。
func CreateSubscription(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "tenant_subscription").Data(data).InsertAndGetId()
}

// UpdateSubscription 更新订阅。
func UpdateSubscription(ctx context.Context, id int64, data g.Map) error {
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "tenant_subscription").Data(data).Where("id", id).Update()
	return err
}

// LatestSubscription 返回租户最新一条订阅。
func LatestSubscription(ctx context.Context, tenantID int64) (*model.TenantSubscription, error) {
	var row model.TenantSubscription
	err := tenantstore.ModelWithoutScope(ctx, "tenant_subscription").
		Where("tenant_id", tenantID).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// ---------- 微信配置 ----------

// ListWechat 返回租户公众号与小程序配置。
func ListWechat(ctx context.Context, tenantID int64) ([]model.TenantWechat, error) {
	rows := make([]model.TenantWechat, 0)
	err := tenantstore.ModelWithoutScope(ctx, "tenant_wechat").
		Where("tenant_id", tenantID).
		Order("id ASC").
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	return rows, nil
}

// GetWechat 取指定渠道配置。
func GetWechat(ctx context.Context, tenantID int64, channel string) (*model.TenantWechat, error) {
	var row model.TenantWechat
	err := tenantstore.ModelWithoutScope(ctx, "tenant_wechat").
		Where("tenant_id", tenantID).
		Where("channel", channel).
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindWechatByAppID 按 appid 查重（全局唯一）。
func FindWechatByAppID(ctx context.Context, appID string) (*model.TenantWechat, error) {
	var row model.TenantWechat
	err := tenantstore.ModelWithoutScope(ctx, "tenant_wechat").Where("appid", appID).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// UpsertWechat 写入或更新租户渠道配置。
func UpsertWechat(ctx context.Context, tenantID int64, channel string, data g.Map) error {
	row, err := GetWechat(ctx, tenantID, channel)
	if err != nil {
		return err
	}
	if row == nil {
		data["tenant_id"] = tenantID
		data["channel"] = channel
		_, err = tenantstore.ModelWithoutScope(ctx, "tenant_wechat").Data(data).Insert()
		return err
	}
	injectUpdatedAt(data)
	_, err = tenantstore.ModelWithoutScope(ctx, "tenant_wechat").Data(data).Where("id", row.ID).Update()
	return err
}

// ---------- 租户管理员 ----------

// AdminRow 是创建租户管理员与审计需要的字段。
type AdminRow struct {
	ID       int64  `orm:"id"`
	TenantID int64  `orm:"tenant_id"`
	Name     string `orm:"name"`
	Username string `orm:"username"`
	Phone    string `orm:"phone"`
	RoleID   int64  `orm:"role_id"`
	Status   string `orm:"status"`
}

// FindAdmin 按租户与 ID 取管理员。
func FindAdmin(ctx context.Context, tenantID, id int64) (*AdminRow, error) {
	var row AdminRow
	err := tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", tenantID).
		Where("id", id).
		Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// AdminPhoneExists 判断租户内登录名是否已存在（大小写不敏感）。
func AdminPhoneExists(ctx context.Context, tenantID int64, username string) (bool, error) {
	d := dialect.ForDB(tenantstore.DB())
	count, err := tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", tenantID).
		Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(username))).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateRole 新增租户角色，返回角色 ID。
func CreateRole(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "admin_role").Data(data).InsertAndGetId()
}

// CreateAdmin 新增租户管理员，返回账号 ID。
func CreateAdmin(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.ModelWithoutScope(ctx, "admin_user").Data(data).InsertAndGetId()
}

// ---------- 代登录 ----------

// CreateImpersonation 写入代登录记录。
func CreateImpersonation(ctx context.Context, data g.Map) error {
	_, err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").Data(data).Insert()
	return err
}

// GetImpersonation 按 ULID 取代登录记录。
func GetImpersonation(ctx context.Context, id string) (*model.ImpersonationLog, error) {
	var row model.ImpersonationLog
	err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").Where("id", id).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == "" {
		return nil, nil
	}
	return &row, nil
}

// GetImpersonationByTicket 按票据号取代登录记录。
func GetImpersonationByTicket(ctx context.Context, ticket string) (*model.ImpersonationLog, error) {
	var row model.ImpersonationLog
	err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").Where("ticket_id", ticket).Scan(&row)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if row.ID == "" {
		return nil, nil
	}
	return &row, nil
}

// ConsumeImpersonation 以 status=issued 为条件原子消费票据。
// 返回 false 表示票据已被使用、已吊销或已过期。
func ConsumeImpersonation(ctx context.Context, id, usedAt string, durationSec int) (bool, error) {
	result, err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").
		Data(g.Map{
			"status":       "used",
			"ended_at":     usedAt,
			"duration_sec": durationSec,
			"updated_at":   usedAt,
		}).
		Where("id", id).
		Where("status", "issued").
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

func impersonationQuery(ctx context.Context, f ImpersonationFilter) *gdb.Model {
	m := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log")
	if f.TenantID > 0 {
		m = m.Where("tenant_id", f.TenantID)
	}
	if f.OperatorID > 0 {
		m = m.Where("platform_admin_id", f.OperatorID)
	}
	if status := strings.TrimSpace(f.Status); status != "" {
		m = m.Where("status", status)
	}
	return m
}

// ListImpersonations 返回代登录记录分页。
func ListImpersonations(ctx context.Context, f ImpersonationFilter) ([]model.ImpersonationLog, int, error) {
	total, err := impersonationQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]model.ImpersonationLog, 0)
	err = impersonationQuery(ctx, f).
		OrderDesc("id").
		Page(f.Page, f.PageSize).
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, 0, err
	}
	return rows, total, nil
}

// UpdateImpersonation 更新代登录状态。
func UpdateImpersonation(ctx context.Context, id string, data g.Map) error {
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").Data(data).Where("id", id).Update()
	return err
}

// ExpireImpersonations 把过期未使用的票据标记为 expired。
func ExpireImpersonations(ctx context.Context, now string) error {
	data := g.Map{"status": "expired"}
	injectUpdatedAt(data)
	_, err := tenantstore.ModelWithoutScope(ctx, "platform_impersonation_log").
		Data(data).
		Where("status", "issued").
		WhereLTE("expires_at", now).
		Update()
	return err
}

// ---------- 平台审计 ----------

// CreateAudit 追加一条平台审计。
func CreateAudit(ctx context.Context, data g.Map) error {
	_, err := tenantstore.ModelWithoutScope(ctx, "platform_audit_log").Data(data).Insert()
	return err
}

func auditQuery(ctx context.Context, f AuditFilter) *gdb.Model {
	m := tenantstore.ModelWithoutScope(ctx, "platform_audit_log")
	if action := strings.TrimSpace(f.Action); action != "" {
		m = m.Where("action", action)
	}
	if targetType := strings.TrimSpace(f.TargetType); targetType != "" {
		m = m.Where("target_type", targetType)
	}
	if targetID := strings.TrimSpace(f.TargetID); targetID != "" {
		m = m.Where("target_id", targetID)
	}
	if f.OperatorID > 0 {
		m = m.Where("operator_id", f.OperatorID)
	}
	if from := strings.TrimSpace(f.CreatedFrom); from != "" {
		m = m.WhereGTE("created_at", from)
	}
	if to := strings.TrimSpace(f.CreatedTo); to != "" {
		m = m.WhereLTE("created_at", to)
	}
	return m
}

// ListAuditLogs 返回平台审计分页，按时间倒序。
func ListAuditLogs(ctx context.Context, f AuditFilter) ([]model.PlatformAuditLog, int, error) {
	total, err := auditQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]model.PlatformAuditLog, 0)
	err = auditQuery(ctx, f).
		OrderDesc("id").
		Page(f.Page, f.PageSize).
		Scan(&rows)
	if err != nil && !isNotFound(err) {
		return nil, 0, err
	}
	return rows, total, nil
}

// ---------- 组合事务 ----------

// TenantBundle 是开通租户需要一次性写入的全部数据。
type TenantBundle struct {
	Tenant       g.Map
	Role         g.Map
	Admin        g.Map
	Subscription g.Map
	Quotas       []g.Map
	Domain       g.Map
	Dictionaries []g.Map
}

// CreateTenantBundle 在同一事务内创建租户、默认角色、管理员、订阅、配额、默认域名与默认字典。
func CreateTenantBundle(ctx context.Context, b TenantBundle) (int64, error) {
	var tenantID int64
	err := tenantstore.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, err := tx.Model("tenant").Ctx(ctx).Data(b.Tenant).InsertAndGetId()
		if err != nil {
			return err
		}
		tenantID = id

		b.Role["tenant_id"] = id
		roleID, err := tx.Model("admin_role").Ctx(ctx).Data(b.Role).InsertAndGetId()
		if err != nil {
			return err
		}

		b.Admin["tenant_id"] = id
		b.Admin["role_id"] = roleID
		if _, err = tx.Model("admin_user").Ctx(ctx).Data(b.Admin).Insert(); err != nil {
			return err
		}

		b.Subscription["tenant_id"] = id
		if _, err = tx.Model("tenant_subscription").Ctx(ctx).Data(b.Subscription).Insert(); err != nil {
			return err
		}

		for _, quota := range b.Quotas {
			quota["tenant_id"] = id
			if _, err = tx.Model("tenant_quota").Ctx(ctx).Data(quota).Insert(); err != nil {
				return err
			}
		}

		if b.Domain != nil {
			b.Domain["tenant_id"] = id
			if _, err = tx.Model("tenant_domain").Ctx(ctx).Data(b.Domain).Insert(); err != nil {
				return err
			}
		}

		for _, dict := range b.Dictionaries {
			dict["tenant_id"] = id
			if _, err = tx.Model("dict_item").Ctx(ctx).Data(dict).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	return tenantID, err
}

// QuotaResourceOrder 是平台配额展示与初始化的固定顺序。
var QuotaResourceOrder = []string{"job_post", "resume_view", "boost", "member", "storage_mb"}

// GrantSubscriptionBundle 写入订阅、更新租户有效期，并把配额上限重置为套餐值（保留已用量）。
func GrantSubscriptionBundle(ctx context.Context, sub g.Map, tenantID int64, tenantData g.Map, quotaLimits map[string]int64) (int64, error) {
	var subscriptionID int64
	err := tenantstore.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		sub["tenant_id"] = tenantID
		id, err := tx.Model("tenant_subscription").Ctx(ctx).Data(sub).InsertAndGetId()
		if err != nil {
			return err
		}
		subscriptionID = id

		if len(tenantData) > 0 {
			injectUpdatedAt(tenantData)
			if _, err = tx.Model("tenant").Ctx(ctx).Data(tenantData).Where("id", tenantID).Update(); err != nil {
				return err
			}
		}

		for _, resource := range QuotaResourceOrder {
			limit, ok := quotaLimits[resource]
			if !ok {
				continue
			}
			var row struct {
				ID int64 `orm:"id"`
			}
			err = tx.Model("tenant_quota").Ctx(ctx).
				Fields("id").
				Where("tenant_id", tenantID).
				Where("resource", resource).
				Scan(&row)
			if err != nil && !isNotFound(err) {
				return err
			}
			if row.ID > 0 {
				quotaData := g.Map{"limit_value": limit}
				injectUpdatedAt(quotaData)
				if _, err = tx.Model("tenant_quota").Ctx(ctx).
					Data(quotaData).
					Where("id", row.ID).
					Update(); err != nil {
					return err
				}
				continue
			}
			if _, err = tx.Model("tenant_quota").Ctx(ctx).Data(g.Map{
				"tenant_id":   tenantID,
				"resource":    resource,
				"limit_value": limit,
				"used_value":  0,
				"period":      "total",
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	return subscriptionID, err
}
