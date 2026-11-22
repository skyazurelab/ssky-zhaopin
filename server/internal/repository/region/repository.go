// Package region 是行政区划全局表的数据访问层。
//
// region 属于 §5.1 全局表：没有 tenant_id，必须直接使用 tenant.DB() 读取，
// 不能走 tenant.Model（会自动追加租户条件）。所有需要区划的域统一走本包，
// 避免各 repository 重复拼 SQL、遗漏 status / level 约束。
package region

import (
	"context"

	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// List 按上级区划或层级读取启用的行政区划。
//
// parentCode 非空时按 parent_code 过滤并忽略 level；否则按 level 过滤。
// 排序固定为 sort ASC, code ASC。
func List(ctx context.Context, parentCode string, level int) ([]model.Region, error) {
	query := tenantrepo.DB().Model("region").Ctx(ctx).
		Fields("code", "name", "level", "parent_code", "province_code", "city_code", "sort").
		Where("status", "enabled")
	if parentCode != "" {
		query = query.Where("parent_code", parentCode)
	} else {
		query = query.Where("level", level)
	}

	rows := make([]model.Region, 0)
	if err := query.Order("sort ASC, code ASC").Scan(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// ChildrenOf 批量判断给定区划中哪些存在启用的直接下级。
func ChildrenOf(ctx context.Context, codes []string) (map[string]bool, error) {
	result := make(map[string]bool, len(codes))
	if len(codes) == 0 {
		return result, nil
	}

	rows := make([]model.Region, 0)
	err := tenantrepo.DB().Model("region").Ctx(ctx).
		Fields("parent_code").
		WhereIn("parent_code", codes).
		Where("status", "enabled").
		Group("parent_code").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ParentCode] = true
	}
	return result, nil
}

// ByCodes 批量读取市/区县区划，键为 code。
// 不过滤 status：历史订单/职位可能引用已停用区划，展示时仍需解析名称。
func ByCodes(ctx context.Context, codes []string) (map[string]model.Region, error) {
	result := make(map[string]model.Region, len(codes))
	if len(codes) == 0 {
		return result, nil
	}
	rows := make([]model.Region, 0)
	err := tenantrepo.DB().Model("region").Ctx(ctx).
		Fields("code", "name", "level", "province_code", "city_code").
		WhereIn("code", codes).
		WhereIn("level", []int{2, 3}).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.Code] = row
	}
	return result, nil
}

// Names 批量读取市/区县名称，键为 code；表缺失或查询失败时返回空 map，调用方回退为编码本身。
func Names(ctx context.Context, codes []string) map[string]string {
	result := make(map[string]string, len(codes))
	rows, err := ByCodes(ctx, codes)
	if err != nil {
		return result
	}
	for code, row := range rows {
		result[code] = row.Name
	}
	return result
}
