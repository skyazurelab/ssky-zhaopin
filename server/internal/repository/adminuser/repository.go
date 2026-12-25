// Package adminuser 访问 admin_user、admin_role 与 admin_user_role 三张表。
package adminuser

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

// UserFilter 是账号列表查询条件。
type UserFilter struct {
	Keyword  string
	RoleID   int64
	Status   string
	Page     int
	PageSize int
}

// ListUsers 返回账号分页。
func ListUsers(ctx context.Context, f UserFilter) ([]model.AdminUser, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "admin_user").Unscoped()
		if f.Keyword != "" {
			keyword := "%" + f.Keyword + "%"
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where("("+d.Like("username")+" OR "+d.Like("name")+" OR "+d.Like("phone")+")", keyword, keyword, keyword)
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		return m
	}
	if f.RoleID > 0 {
		d := dialect.ForDB(tenantrepo.DB())
		linked, err := userIDsForRole(ctx, f.RoleID)
		if err != nil {
			return nil, 0, err
		}
		if len(linked) > 0 {
			placeholders, args := placeholdersFor(linked)
			clause := "(" + d.Quote("role_id") + " = ? OR " + d.Quote("id") + " IN (" + placeholders + "))"
			inner := query
			query = func() *gdb.Model {
				all := append([]any{f.RoleID}, args...)
				return inner().Where(clause, all...)
			}
		} else {
			inner := query
			query = func() *gdb.Model { return inner().Where("role_id", f.RoleID) }
		}
	}
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.AdminUser{}, 0, nil
	}
	var rows []model.AdminUser
	if err = query().OrderAsc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.AdminUser{}
	}
	return rows, total, nil
}

// GetUser 按主键取账号。
func GetUser(ctx context.Context, id int64) (*model.AdminUser, error) {
	var row model.AdminUser
	err := tenantrepo.Model(ctx, "admin_user").Unscoped().Where("id", id).Scan(&row)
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

// UsernameExists 判断登录名是否已被占用（按小写比较，对齐 MySQL 不区分大小写语义）。
func UsernameExists(ctx context.Context, username string, excludeID int64) (bool, error) {
	d := dialect.ForDB(tenantrepo.DB())
	m := tenantrepo.Model(ctx, "admin_user").Unscoped().
		Where("LOWER("+d.Quote("username")+") = ?", strings.ToLower(strings.TrimSpace(username)))
	if excludeID > 0 {
		m = m.WhereNot("id", excludeID)
	}
	count, err := m.Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateUser 新增账号。
func CreateUser(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "admin_user", data)
}

// UpdateUser 按主键增量更新账号。
func UpdateUser(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "admin_user", data, "id", id)
	return err
}

// RolesForUsers 批量返回账号角色；无关联记录时回落到 admin_user.role_id。
func RolesForUsers(ctx context.Context, ids []int64) (map[int64][]model.AdminRole, error) {
	result := map[int64][]model.AdminRole{}
	if len(ids) == 0 {
		return result, nil
	}
	links, err := tenantrepo.Model(ctx, "admin_user_role").Unscoped().
		Fields("admin_user_id", "role_id").WhereIn("admin_user_id", ids).OrderAsc("id").All()
	if err != nil && !missingTable(err) {
		return nil, err
	}
	linkMap := map[int64][]int64{}
	roleIDs := []int64{}
	for _, link := range links {
		userID := link["admin_user_id"].Int64()
		roleID := link["role_id"].Int64()
		if userID <= 0 || roleID <= 0 {
			continue
		}
		linkMap[userID] = append(linkMap[userID], roleID)
		roleIDs = append(roleIDs, roleID)
	}

	needPrimary := []int64{}
	for _, id := range ids {
		if len(linkMap[id]) == 0 {
			needPrimary = append(needPrimary, id)
		}
	}
	if len(needPrimary) > 0 {
		rows, err := tenantrepo.Model(ctx, "admin_user").Unscoped().
			Fields("id", "role_id").WhereIn("id", needPrimary).All()
		if err != nil && !isNotFound(err) {
			return nil, err
		}
		for _, row := range rows {
			userID := row["id"].Int64()
			roleID := row["role_id"].Int64()
			if userID > 0 && roleID > 0 {
				linkMap[userID] = []int64{roleID}
				roleIDs = append(roleIDs, roleID)
			}
		}
	}
	if len(roleIDs) == 0 {
		return result, nil
	}

	roleRows, err := tenantrepo.Model(ctx, "admin_role").Unscoped().
		WhereIn("id", roleIDs).OrderAsc("id").All()
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	roleMap := map[int64]model.AdminRole{}
	for _, raw := range roleRows {
		var role model.AdminRole
		if err := raw.Struct(&role); err != nil {
			return nil, err
		}
		roleMap[role.ID] = role
	}
	for userID, ids := range linkMap {
		for _, roleID := range ids {
			if role, ok := roleMap[roleID]; ok {
				result[userID] = append(result[userID], role)
			}
		}
	}
	return result, nil
}

// ReplaceUserRoles 全量替换账号角色关联。
func ReplaceUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if _, err := tenantrepo.Model(ctx, "admin_user_role").Unscoped().
		Where("admin_user_id", userID).Delete(); err != nil && !missingTable(err) {
		return err
	}
	for _, roleID := range roleIDs {
		if _, err := tenantrepo.Create(ctx, "admin_user_role", map[string]any{
			"admin_user_id": userID,
			"role_id":       roleID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ListRoles 返回全部角色。
func ListRoles(ctx context.Context) ([]model.AdminRole, error) {
	var rows []model.AdminRole
	if err := tenantrepo.Model(ctx, "admin_role").Unscoped().OrderAsc("id").Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.AdminRole{}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []model.AdminRole{}
	}
	return rows, nil
}

// GetRole 按主键取角色。
func GetRole(ctx context.Context, id int64) (*model.AdminRole, error) {
	var row model.AdminRole
	err := tenantrepo.Model(ctx, "admin_role").Unscoped().Where("id", id).Scan(&row)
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

// RoleCodeExists 判断角色编码是否已被占用。
func RoleCodeExists(ctx context.Context, code string, excludeID int64) (bool, error) {
	m := tenantrepo.Model(ctx, "admin_role").Unscoped().Where("code", code)
	if excludeID > 0 {
		m = m.WhereNot("id", excludeID)
	}
	count, err := m.Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// RolesByIDs 批量取角色。
func RolesByIDs(ctx context.Context, ids []int64) ([]model.AdminRole, error) {
	if len(ids) == 0 {
		return []model.AdminRole{}, nil
	}
	var rows []model.AdminRole
	if err := tenantrepo.Model(ctx, "admin_role").Unscoped().WhereIn("id", ids).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.AdminRole{}, nil
		}
		return nil, err
	}
	return rows, nil
}

// CreateRole 新增角色。
func CreateRole(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "admin_role", data)
}

// UpdateRole 按主键增量更新角色。
func UpdateRole(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "admin_role", data, "id", id)
	return err
}

// RoleUserCount 统计仍绑定该角色的账号数（主角色 role_id 或关联表任一命中）。
func RoleUserCount(ctx context.Context, roleID int64) (int, error) {
	d := dialect.ForDB(tenantrepo.DB())
	clause := "(" + d.Quote("role_id") + " = ? OR " + d.Quote("id") + " IN (SELECT " + d.Quote("admin_user_id") + " FROM " + d.Quote("admin_user_role") + " WHERE " + d.Quote("role_id") + " = ?))"
	count, err := tenantrepo.Model(ctx, "admin_user").Unscoped().Where(clause, roleID, roleID).Count()
	if err != nil {
		if missingTable(err) || missingColumn(err) {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

// DeleteRole 在同一事务里删除角色与其账号关联记录。
func DeleteRole(ctx context.Context, id int64) error {
	tenantID := tenantctx.ID(ctx)
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("admin_user_role").Ctx(ctx).
			Where("tenant_id", tenantID).Where("role_id", id).Delete(); err != nil && !missingTable(err) {
			return err
		}
		_, err := tx.Model("admin_role").Ctx(ctx).
			Where("tenant_id", tenantID).Where("id", id).Delete()
		return err
	})
}

// RoleUserCounts 统计每个角色的账号数（含 role_id 主角色回落）。
func RoleUserCounts(ctx context.Context, roleIDs []int64) (map[int64]int, error) {
	counts := map[int64]int{}
	if len(roleIDs) == 0 {
		return counts, nil
	}
	links, err := tenantrepo.Model(ctx, "admin_user_role").Unscoped().
		Fields("admin_user_id", "role_id").All()
	if err != nil && !missingTable(err) {
		return nil, err
	}
	linkedUsers := map[int64]bool{}
	for _, link := range links {
		userID := link["admin_user_id"].Int64()
		roleID := link["role_id"].Int64()
		if userID <= 0 || roleID <= 0 {
			continue
		}
		linkedUsers[userID] = true
		for _, want := range roleIDs {
			if want == roleID {
				counts[roleID]++
			}
		}
	}
	rows, err := tenantrepo.Model(ctx, "admin_user").Unscoped().
		Fields("id", "role_id").WhereIn("role_id", roleIDs).All()
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	for _, row := range rows {
		userID := row["id"].Int64()
		roleID := row["role_id"].Int64()
		if linkedUsers[userID] {
			continue
		}
		for _, want := range roleIDs {
			if want == roleID {
				counts[roleID]++
			}
		}
	}
	return counts, nil
}

// ActiveSystemAdminCount 统计拥有系统角色且启用中的账号数。
func ActiveSystemAdminCount(ctx context.Context) (int, error) {
	rows, err := tenantrepo.Model(ctx, "admin_role").Unscoped().
		Fields("id").Where("is_system", 1).All()
	if err != nil {
		if missingColumn(err) {
			return 0, nil
		}
		if isNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if id := row["id"].Int64(); id > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders, args := placeholdersFor(ids)
	d := dialect.ForDB(tenantrepo.DB())
	clause := "(" + d.Quote("role_id") + " IN (" + placeholders + ") OR " + d.Quote("id") + " IN (SELECT " + d.Quote("admin_user_id") + " FROM " + d.Quote("admin_user_role") + " WHERE " + d.Quote("role_id") + " IN (" + placeholders + ")))"
	all := append(append([]any{}, args...), args...)
	count, err := tenantrepo.Model(ctx, "admin_user").Unscoped().
		Where("status", "active").Where(clause, all...).Count()
	if err != nil {
		if missingTable(err) || missingColumn(err) {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

func userIDsForRole(ctx context.Context, roleID int64) ([]int64, error) {
	rows, err := tenantrepo.Model(ctx, "admin_user_role").Unscoped().
		Fields("admin_user_id").Where("role_id", roleID).All()
	if err != nil {
		if missingTable(err) || isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if id := row["admin_user_id"].Int64(); id > 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func placeholdersFor(ids []int64) (string, []any) {
	parts := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, "?")
		args = append(args, id)
	}
	return strings.Join(parts, ","), args
}

func missingTable(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such table") ||
		strings.Contains(message, "doesn't exist") ||
		strings.Contains(message, "unknown table")
}

func missingColumn(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such column") ||
		strings.Contains(message, "unknown column")
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}
