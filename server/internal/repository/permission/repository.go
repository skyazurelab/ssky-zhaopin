// Package permission 读取管理员角色权限，供权限中间件按 permission_json 判定。
//
// 所有查询都走 repository/tenant 的作用域模型：租户账号自动带 tenant_id，
// 平台账号（admin_user.tenant_id = 0）显式使用 ModelWithoutScope。
package permission

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/authn"
	tenantstore "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const (
	// permissionCacheTTL 是权限码集合的缓存时间。
	permissionCacheTTL = 60 * time.Second

	scopeTenant   = 1
	scopePlatform = 2
)

// codesCache 仅在本包内使用，key 带租户前缀，避免跨租户串读。
var codesCache = gcache.New()

// cacheEntry 同时缓存解析结果、权限指纹与是否成功解析，负结果也缓存以避免击穿。
type cacheEntry struct {
	Codes    []string
	Version  int64
	Resolved bool
}

type adminRow struct {
	ID     int64  `orm:"id"`
	RoleID int64  `orm:"role_id"`
	Status string `orm:"status"`
}

type roleRow struct {
	ID             int64   `orm:"id"`
	PermissionJSON *string `orm:"permission_json"`
}

// CodesForPrincipal 返回管理员全部角色的权限码并集。
//   - platform=true 时按 admin_user.tenant_id=0 查询平台账号；
//   - 账号不存在或已停用、无角色、角色不存在或已停用均返回 resolved=false；
//   - permission_json 为空时返回 resolved=true、空集合，由调用方按 fail closed 拒绝。
func CodesForPrincipal(ctx context.Context, adminUserID int64, platform bool) (codes []string, resolved bool, err error) {
	entry, err := resolveEntry(ctx, adminUserID, platform)
	if err != nil {
		return nil, false, err
	}
	return cloneCodes(entry.Codes), entry.Resolved, nil
}

// VersionForPrincipal 返回账号角色与权限集合的指纹。
// 指纹变化即代表权限发生变更，中间件用它拒绝旧的 access token。
// 解析失败或账号无有效角色时返回 0，与登录时写入 token 的值一致。
func VersionForPrincipal(ctx context.Context, adminUserID int64, platform bool) (int64, error) {
	entry, err := resolveEntry(ctx, adminUserID, platform)
	if err != nil {
		return 0, err
	}
	return entry.Version, nil
}

// resolveEntry 读取或填充权限缓存；缓存 key 已带租户前缀。
func resolveEntry(ctx context.Context, adminUserID int64, platform bool) (cacheEntry, error) {
	if adminUserID <= 0 {
		return cacheEntry{}, nil
	}

	scopeFlag := scopeTenant
	if platform {
		scopeFlag = scopePlatform
	}
	key := tenantctx.Key(ctx, fmt.Sprintf("perm:%d:%d", scopeFlag, adminUserID))
	if entry, ok := loadCached(ctx, key); ok {
		return entry, nil
	}

	roleIDs, found, err := roleIDsFor(ctx, adminUserID, platform)
	if err != nil {
		return cacheEntry{}, err
	}
	if !found {
		storeCached(ctx, key, cacheEntry{})
		return cacheEntry{}, nil
	}

	roles, err := findEnabledRoles(ctx, roleIDs, platform)
	if err != nil {
		return cacheEntry{}, err
	}
	if len(roles) == 0 {
		storeCached(ctx, key, cacheEntry{})
		return cacheEntry{}, nil
	}

	seen := map[string]struct{}{}
	merged := make([]string, 0, len(roles)*4)
	for _, role := range roles {
		for _, code := range authn.ParsePermissionJSON(role.PermissionJSON) {
			if _, ok := seen[code]; ok {
				continue
			}
			seen[code] = struct{}{}
			merged = append(merged, code)
		}
	}
	sort.Strings(merged)
	entry := cacheEntry{Codes: merged, Version: fingerprint(roles), Resolved: true}
	storeCached(ctx, key, entry)
	return entry, nil
}

// fingerprint 对「角色 ID + 权限 JSON」排序后取 FNV-1a 64 位哈希。
// 只依赖稳定输入，不依赖数据库返回顺序；新增/移除角色、改权限都会改变结果。
func fingerprint(roles []roleRow) int64 {
	sorted := make([]roleRow, len(roles))
	copy(sorted, roles)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	h := fnv.New64a()
	for _, role := range sorted {
		permissions := ""
		if role.PermissionJSON != nil {
			permissions = *role.PermissionJSON
		}
		_, _ = fmt.Fprintf(h, "%d:%s\n", role.ID, permissions)
	}
	return int64(h.Sum64())
}

// IsBootstrapRole 判断平台账号是否为未配置角色的引导账号（role_id=0）。
// 账号不存在时返回 false，避免删除账号后仍被当作引导账号放行。
func IsBootstrapRole(ctx context.Context, adminUserID int64) (bool, error) {
	if adminUserID <= 0 {
		return false, nil
	}
	row, found, err := scanAdmin(ctx, adminUserID, true)
	if err != nil {
		return false, err
	}
	return found && row.RoleID == 0, nil
}

// InvalidateCache 清空权限缓存，账号或角色变更后调用。
func InvalidateCache(ctx context.Context) {
	_ = codesCache.Clear(ctx)
}

func roleIDsFor(ctx context.Context, adminUserID int64, platform bool) ([]int64, bool, error) {
	row, found, err := scanAdmin(ctx, adminUserID, platform)
	if err != nil || !found {
		return nil, false, err
	}
	if status := strings.TrimSpace(row.Status); status != "" && status != "active" {
		return nil, false, nil
	}

	query := tenantstore.Model(ctx, "admin_user_role").Unscoped().
		Fields("role_id").Where("admin_user_id", adminUserID)
	if platform {
		query = tenantstore.ModelWithoutScope(ctx, "admin_user_role").
			Where("tenant_id", 0).Where("admin_user_id", adminUserID)
	}
	ids := make([]int64, 0, 2)
	rows, err := query.All()
	if err != nil {
		if !missingTable(err) {
			return nil, false, err
		}
	} else {
		for _, item := range rows {
			if id := item["role_id"].Int64(); id > 0 {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 && row.RoleID > 0 {
		ids = append(ids, row.RoleID)
	}
	if len(ids) == 0 {
		return nil, false, nil
	}
	return ids, true, nil
}

func scanAdmin(ctx context.Context, adminUserID int64, platform bool) (adminRow, bool, error) {
	query := tenantstore.Model(ctx, "admin_user").Where("id", adminUserID)
	if platform {
		query = tenantstore.ModelWithoutScope(ctx, "admin_user").
			Where("tenant_id", 0).
			Where("id", adminUserID)
	}
	var row adminRow
	if err := query.Fields("id", "role_id", "status").Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return adminRow{}, false, nil
		}
		return adminRow{}, false, err
	}
	if row.ID == 0 {
		return adminRow{}, false, nil
	}
	return row, true, nil
}

func findEnabledRoles(ctx context.Context, roleIDs []int64, platform bool) ([]roleRow, error) {
	query := tenantstore.Model(ctx, "admin_role").
		WhereIn("id", roleIDs).Where("status", "enabled")
	if platform {
		query = tenantstore.ModelWithoutScope(ctx, "admin_role").
			Where("tenant_id", 0).
			WhereIn("id", roleIDs).
			Where("status", "enabled")
	}
	var rows []roleRow
	if err := query.Fields("id", "permission_json").Scan(&rows); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rows, nil
}

func missingTable(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such table") ||
		strings.Contains(message, "doesn't exist") ||
		strings.Contains(message, "unknown table")
}

func loadCached(ctx context.Context, key string) (cacheEntry, bool) {
	value, err := codesCache.Get(ctx, key)
	if err != nil || value == nil || value.IsNil() {
		return cacheEntry{}, false
	}
	entry, ok := value.Interface().(cacheEntry)
	if !ok {
		return cacheEntry{}, false
	}
	return entry, true
}

func storeCached(ctx context.Context, key string, entry cacheEntry) {
	_ = codesCache.Set(ctx, key, entry, permissionCacheTTL)
}

func cloneCodes(codes []string) []string {
	if codes == nil {
		return nil
	}
	out := make([]string, len(codes))
	copy(out, codes)
	return out
}
