// Package auth 是认证域的数据访问层。
//
// 所有租户表读写通过 repository/tenant 的 Model/Create/Update 入口，
// tenant_id 由上下文注入，避免业务代码自行拼租户条件。
package auth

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
	tenantctx "recruit/server/internal/tenant"
)

func notFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// FindUserByMobile 按手机号查 C 端用户，租户由上下文限定。
func FindUserByMobile(ctx context.Context, mobile string) (*model.User, error) {
	var row model.User
	if err := tenantstore.Model(ctx, "user").Where("mobile", mobile).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindUserByOpenID 按微信 openid 查 C 端用户；openid 按租户隔离。
func FindUserByOpenID(ctx context.Context, openid string) (*model.User, error) {
	if openid == "" {
		return nil, nil
	}
	var row model.User
	if err := tenantstore.Model(ctx, "user").Where("wechat_openid", openid).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindUserByID 按主键查 C 端用户。
func FindUserByID(ctx context.Context, id int64) (*model.User, error) {
	if id <= 0 {
		return nil, nil
	}
	var row model.User
	if err := tenantstore.Model(ctx, "user").Where("id", id).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateUser 创建 C 端用户。
func CreateUser(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.Create(ctx, "user", data)
}

// UpdateUser 更新 C 端用户。
func UpdateUser(ctx context.Context, id int64, data g.Map) error {
	_, err := tenantstore.Update(ctx, "user", data, "id", id)
	return err
}

// FindDefaultResumeID 返回用户默认简历 ID；没有简历时返回 0。
//
// 契约中的 Profile 把生日、城市、求职状态聚合在资料页返回，而 user 表没有这些列，
// 现有 schema 里对应的落点是 resume.birth_date / current_city_code / job_status。
// 这里只取 ID，资料更新时全量覆盖这些列。
func FindDefaultResumeID(ctx context.Context, userID int64) (int64, error) {
	if userID <= 0 {
		return 0, nil
	}
	var row struct {
		ID int64 `orm:"id"`
	}
	err := tenantstore.Model(ctx, "resume").
		Fields("id").
		Where("user_id", userID).
		OrderDesc("is_default").
		OrderAsc("id").
		Limit(1).
		Scan(&row)
	if err != nil {
		if notFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.ID, nil
}

// CreateDefaultResume 创建一条默认简历，作为资料页字段的持久化载体。
func CreateDefaultResume(ctx context.Context, data g.Map) (int64, error) {
	return tenantstore.Create(ctx, "resume", data)
}

// UpdateResume 更新简历。
func UpdateResume(ctx context.Context, id int64, data g.Map) error {
	_, err := tenantstore.Update(ctx, "resume", data, "id", id)
	return err
}

// FindAdminByUsername 按登录名查租户后台管理员。
//
// 登录名按大小写不敏感匹配：MySQL 默认大小写不敏感 collation，而 PG/DM/SQLite
// 为精确比较；用 LOWER(...) 对齐各库行为（并兼容人工创建的历史混合大小写账号）。
func FindAdminByUsername(ctx context.Context, username string) (*model.AdminUser, error) {
	d := dialect.ForDB(tenantstore.DB())
	return scanAdmin(ctx, tenantstore.Model(ctx, "admin_user").
		Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(username))))
}

// FindAdminByID 按主键查租户后台管理员。
func FindAdminByID(ctx context.Context, id int64) (*model.AdminUser, error) {
	if id <= 0 {
		return nil, nil
	}
	return scanAdmin(ctx, tenantstore.Model(ctx, "admin_user").Where("id", id))
}

// FindPlatformAdminByUsername 查平台级账号（admin_user.tenant_id = 0）。
//
// schema 中没有独立的 platform_admin 表，平台运营账号按约定存放在 admin_user 且 tenant_id=0。
// 这是本包唯一使用 ModelWithoutScope 的地方，仅用于读取全局账号。
func FindPlatformAdminByUsername(ctx context.Context, username string) (*model.AdminUser, error) {
	d := dialect.ForDB(tenantstore.DB())
	return scanAdmin(ctx, tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", 0).
		Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(username))))
}

// FindPlatformAdminByID 按主键查平台级账号（tenant_id=0）。
func FindPlatformAdminByID(ctx context.Context, id int64) (*model.AdminUser, error) {
	if id <= 0 {
		return nil, nil
	}
	return scanAdmin(ctx, tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", 0).
		Where("id", id))
}

func scanAdmin(_ context.Context, m *gdb.Model) (*model.AdminUser, error) {
	var row model.AdminUser
	if err := m.Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindAdminRoleByID 查租户后台角色，用于 /me 返回角色与权限码。
func FindAdminRoleByID(ctx context.Context, id int64) (*model.AdminRole, error) {
	if id <= 0 {
		return nil, nil
	}
	var row model.AdminRole
	if err := tenantstore.Model(ctx, "admin_role").Where("id", id).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// TouchAdminLogin 记录管理员登录时间与 IP。
func TouchAdminLogin(ctx context.Context, id int64, ip string, at time.Time) error {
	at = at.UTC()
	data := g.Map{"last_login_at": at, "last_login_ip": ip, "updated_at": at}
	_, err := tenantstore.Update(ctx, "admin_user", data, "id", id)
	return err
}

// TouchPlatformAdminLogin 记录平台级账号（tenant_id=0）的登录时间与 IP。
func TouchPlatformAdminLogin(ctx context.Context, id int64, ip string, at time.Time) error {
	at = at.UTC()
	data := g.Map{"last_login_at": at, "last_login_ip": ip, "updated_at": at}
	_, err := tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", 0).
		Where("id", id).
		Data(data).
		Update()
	return err
}

// ConsumePlatformTOTPStep 以条件更新消费一个 TOTP 时间步，返回是否成功消费。
// 同一时间步重复提交会因 totp_last_step 已前进而返回 false，用于防重放。
func ConsumePlatformTOTPStep(ctx context.Context, adminID, step int64) (bool, error) {
	if adminID <= 0 || step <= 0 {
		return false, nil
	}
	result, err := tenantstore.ModelWithoutScope(ctx, "admin_user").
		Where("tenant_id", 0).
		Where("id", adminID).
		Where("totp_enabled", 1).
		WhereLT("totp_last_step", step).
		Data(g.Map{"totp_last_step": step, "updated_at": time.Now().UTC()}).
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

// FindCompanyUserByMobile 按手机号查企业账号。
func FindCompanyUserByMobile(ctx context.Context, mobile string) (*model.CompanyUser, error) {
	return scanCompanyUser(tenantstore.Model(ctx, "company_user").Where("mobile", mobile))
}

// FindCompanyUserByID 按主键查企业账号。
func FindCompanyUserByID(ctx context.Context, id int64) (*model.CompanyUser, error) {
	if id <= 0 {
		return nil, nil
	}
	return scanCompanyUser(tenantstore.Model(ctx, "company_user").Where("id", id))
}

func scanCompanyUser(m *gdb.Model) (*model.CompanyUser, error) {
	var row model.CompanyUser
	if err := m.Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// TouchCompanyUserLogin 记录企业账号登录时间。
func TouchCompanyUserLogin(ctx context.Context, id int64, at time.Time) error {
	at = at.UTC()
	_, err := tenantstore.Update(ctx, "company_user",
		g.Map{"last_login_at": at, "updated_at": at}, "id", id)
	return err
}

// FindCompanyByID 查企业主体。
func FindCompanyByID(ctx context.Context, id int64) (*model.Company, error) {
	if id <= 0 {
		return nil, nil
	}
	var row model.Company
	if err := tenantstore.Model(ctx, "company").Where("id", id).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// CreateCompanyWithOwner 在同一事务内创建企业与主账号，并回填 owner_user_id。
// 企业注册是跨表写入，必须原子化，避免出现无主账号的企业。
func CreateCompanyWithOwner(ctx context.Context, companyData, ownerData g.Map) (companyID, ownerID int64, err error) {
	tenantID := tenantctx.ID(ctx)
	companyData["tenant_id"] = tenantID
	ownerData["tenant_id"] = tenantID

	err = tenantstore.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		companyID, err = tenantstore.Model(ctx, "company").TX(tx).Data(companyData).InsertAndGetId()
		if err != nil {
			return err
		}
		ownerData["company_id"] = companyID
		ownerID, err = tenantstore.Model(ctx, "company_user").TX(tx).Data(ownerData).InsertAndGetId()
		if err != nil {
			return err
		}
		_, err = tenantstore.Model(ctx, "company").TX(tx).
			Data(g.Map{"owner_user_id": ownerID, "updated_at": time.Now().UTC()}).
			Where("id", companyID).
			Update()
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	return companyID, ownerID, nil
}

// FindCompanyAuthByCompanyID 查企业认证记录，未提交时返回 (nil, nil)。
func FindCompanyAuthByCompanyID(ctx context.Context, companyID int64) (*model.CompanyAuth, error) {
	if companyID <= 0 {
		return nil, nil
	}
	var row model.CompanyAuth
	if err := tenantstore.Model(ctx, "company_auth").Where("company_id", companyID).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// SaveCompanyAuth 全量写入企业认证材料：
//   - 无记录则新建；
//   - 有记录则覆盖全部可编辑字段，并把状态重置为 pending_review、清空上次审核结论。
//
// 调用方负责在 pending_review 时拒绝提交（409）。
func SaveCompanyAuth(ctx context.Context, companyID int64, data g.Map) error {
	now := time.Now().UTC()
	data["status"] = "pending_review"
	data["audit_remark"] = ""
	data["audited_by"] = 0
	data["audited_at"] = nil
	data["updated_at"] = now

	existing, err := FindCompanyAuthByCompanyID(ctx, companyID)
	if err != nil {
		return err
	}
	if existing == nil {
		data["company_id"] = companyID
		data["created_at"] = now
		_, err = tenantstore.Create(ctx, "company_auth", data)
		return err
	}
	_, err = tenantstore.Update(ctx, "company_auth", data, "company_id", companyID)
	return err
}

// ResetCompanyAuthForRename 供企业改名流程调用：把认证状态退回 pending_review，
// 清空审核结论，防止「先过审再改名」绕过审核（docs/domain/state-machines.md §4）。
//
// T2 不实现 PATCH /company/v1/profile，此函数作为该流程的接入点保留。
func ResetCompanyAuthForRename(ctx context.Context, companyID int64) error {
	now := time.Now().UTC()
	_, err := tenantstore.Update(ctx, "company_auth", g.Map{
		"status":       "pending_review",
		"audit_remark": "",
		"audited_by":   0,
		"audited_at":   nil,
		"updated_at":   now,
	}, "company_id", companyID)
	return err
}

// FindTenantSuperAdmin 返回当前租户的超级管理员账号：优先 admin_role.code=tenant_admin，
// 找不到内置角色时回退到最早创建的启用管理员，保证代登录总能落到一个有权限的账号。
func FindTenantSuperAdmin(ctx context.Context) (*model.AdminUser, error) {
	var role model.AdminRole
	if err := tenantstore.Model(ctx, "admin_role").
		Where("code", "tenant_admin").
		Where("is_system", 1).
		Scan(&role); err != nil && !notFound(err) {
		return nil, err
	}

	m := tenantstore.Model(ctx, "admin_user").Where("status", "active")
	if role.ID > 0 {
		m = m.Where("role_id", role.ID)
	}
	var row model.AdminUser
	if err := m.OrderAsc("id").Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// FindCompanyOwner 返回当前租户最早创建的启用企业主账号。
func FindCompanyOwner(ctx context.Context) (*model.CompanyUser, error) {
	var row model.CompanyUser
	err := tenantstore.Model(ctx, "company_user").
		Where("is_owner", 1).
		Where("status", "active").
		OrderAsc("id").
		Scan(&row)
	if err != nil && !notFound(err) {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}
