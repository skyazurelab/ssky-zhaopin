package catalog

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// dbTimeLayout 是租户表时间列的库内格式（UTC，秒级）。
const dbTimeLayout = "2006-01-02 15:04:05"

// DictItem 是 dict_item 表的读取行。
//
// 契约字段与库列不同名：code→value、extra_json→extra，映射在 service 完成。
type DictItem struct {
	ID        int64  `orm:"id"`
	DictKey   string `orm:"dict_key"`
	Code      string `orm:"code"`
	Label     string `orm:"label"`
	Sort      int    `orm:"sort"`
	ExtraJSON string `orm:"extra_json"`
	Status    string `orm:"status"`
}

// DictionaryItemInput 是全量替换字典时的单条入库数据。
// ExtraJSON 为 nil 表示 extra 为空；否则是已经序列化好的 JSON 文本。
type DictionaryItemInput struct {
	Value     string
	Label     string
	Sort      int
	ExtraJSON any
}

// ListDictionaryItems 读取某租户某分组的启用字典项，按 sort 升序。
// dict_item 有 tenant_id，必须走 tenantrepo.Model 保证租户隔离。
func ListDictionaryItems(ctx context.Context, group string) ([]DictItem, error) {
	rows := make([]DictItem, 0)
	err := tenantrepo.Model(ctx, "dict_item").Ctx(ctx).
		Fields("id", "dict_key", "code", "label", "sort", "extra_json", "status").
		Where("dict_key", group).
		Where("status", "enabled").
		Order("sort ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ReplaceDictionary 在单个事务内全量替换分组：先删除旧项，再批量插入新项。
// tenant_id 由事务内显式条件/写入保证，避免绕过租户作用域。
func ReplaceDictionary(ctx context.Context, group string, items []DictionaryItemInput) error {
	tenantID := tenantctx.ID(ctx)
	now := time.Now().UTC().Format(dbTimeLayout)

	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("dict_item").Ctx(ctx).
			Where("tenant_id", tenantID).
			Where("dict_key", group).
			Delete(); err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}

		rows := make([]g.Map, 0, len(items))
		for _, item := range items {
			rows = append(rows, g.Map{
				"tenant_id":  tenantID,
				"dict_key":   group,
				"code":       item.Value,
				"label":      item.Label,
				"sort":       item.Sort,
				"status":     "enabled",
				"value_type": "string",
				"extra_json": item.ExtraJSON,
				"is_system":  0,
				"remark":     "",
				"created_at": now,
				"updated_at": now,
			})
		}
		_, err := tx.Model("dict_item").Ctx(ctx).Data(rows).Insert()
		return err
	})
}
