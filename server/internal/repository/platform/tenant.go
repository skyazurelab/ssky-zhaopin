// Package platform 访问平台级表（tenant / tenant_domain 等）。
// 这是唯一允许使用 tenant.ModelWithoutScope 的目录之一。
package platform

import (
	"database/sql"
	"errors"
	"context"

	tenantstore "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// Tenant 是租户解析所需的最小字段集。
type Tenant struct {
	ID     int64  `orm:"id"`
	Code   string `orm:"code"`
	Name   string `orm:"name"`
	Status string `orm:"status"`
}

// FindTenantByHost 按域名解析租户。找不到时返回 (nil, nil)。
func FindTenantByHost(ctx context.Context, host string) (*Tenant, error) {
	if host == "" {
		return nil, nil
	}
	var domain struct {
		TenantID int64 `orm:"tenant_id"`
	}
	err := tenantstore.ModelWithoutScope(ctx, "tenant_domain").
		Fields("tenant_id").
		Where("host", host).
		Scan(&domain)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if domain.TenantID <= 0 {
		return nil, nil
	}
	return FindTenantByID(ctx, domain.TenantID)
}

// FindTenantByCode 按租户码解析租户。找不到时返回 (nil, nil)。
func FindTenantByCode(ctx context.Context, code string) (*Tenant, error) {
	if code == "" {
		return nil, nil
	}
	var row Tenant
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Fields("id", "code", "name", "status").
		Where("code", code).
		WhereNull("deleted_at").
		Scan(&row)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.ID <= 0 {
		return nil, nil
	}
	return &row, nil
}

// FindTenantByID 按 ID 解析租户。找不到时返回 (nil, nil)。
func FindTenantByID(ctx context.Context, id int64) (*Tenant, error) {
	if id <= 0 {
		return nil, nil
	}
	var row Tenant
	err := tenantstore.ModelWithoutScope(ctx, "tenant").
		Fields("id", "code", "name", "status").
		Where("id", id).
		WhereNull("deleted_at").
		Scan(&row)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.ID <= 0 {
		return nil, nil
	}
	return &row, nil
}

// Ping 检查主库可用性，供 /readyz 使用。
func Ping(_ context.Context) error {
	return tenantstore.DB().PingMaster()
}

// Info 把平台租户记录转换为上下文信息。
func (t *Tenant) Info() tenantctx.Info {
	if t == nil {
		return tenantctx.Info{}
	}
	return tenantctx.Info{ID: t.ID, Code: t.Code, Name: t.Name, Status: t.Status}
}
