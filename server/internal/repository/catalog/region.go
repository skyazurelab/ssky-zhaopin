// 行政区划已收敛到 repository/region；本文件保留目录域既有入口，避免上层改动。
package catalog

import (
	"context"

	"recruit/server/internal/model"
	regionrepo "recruit/server/internal/repository/region"
)

// ListRegions 按上级区划或层级读取启用的行政区划。
func ListRegions(ctx context.Context, parentCode string, level int) ([]model.Region, error) {
	return regionrepo.List(ctx, parentCode, level)
}

// ChildrenOf 批量判断给定区划中哪些存在启用的直接下级。
func ChildrenOf(ctx context.Context, codes []string) (map[string]bool, error) {
	return regionrepo.ChildrenOf(ctx, codes)
}
