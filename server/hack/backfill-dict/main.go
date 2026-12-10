// Command backfill-dict 为存量租户回填默认数据字典。
//
// 用法（在 server/ 目录执行）：
//
//	go run ./hack/backfill-dict -dry-run
//	go run ./hack/backfill-dict -tenant 1
//	go run ./hack/backfill-dict -tenant 1 -dry-run
//
// 幂等：已存在的 (tenant_id, dict_key, code) 组合会被跳过，不会重复插入。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	"recruit/server/internal/modules/platform"
	tenantstore "recruit/server/internal/repository/tenant"
)

type tenantRow struct {
	ID   int64
	Code string
	Name string
}

type dictRow struct {
	DictKey string
	Code    string
}

func main() {
	tenantID := flag.Int64("tenant", 0, "只回填指定租户，0 表示全部")
	dryRun := flag.Bool("dry-run", false, "只报告缺失，不实际写入")
	flag.Parse()

	ctx := context.Background()

	// 查询所有租户（平台级查询，无租户作用域）
	m := tenantstore.ModelWithoutScope(ctx, "tenant").Fields("id", "code", "name")
	if *tenantID > 0 {
		m = m.Where("id", *tenantID)
	}
	var tenants []tenantRow
	if err := m.Scan(&tenants); err != nil {
		fmt.Fprintf(os.Stderr, "查询租户失败: %v\n", err)
		os.Exit(1)
	}
	if len(tenants) == 0 {
		fmt.Println("未找到租户")
		return
	}

	fmt.Printf("找到 %d 个租户\n", len(tenants))
	if *dryRun {
		fmt.Println("[dry-run 模式]")
	}

	defaultRows := platform.BuildDefaultDictionaryRows()
	totalInserted := 0

	for _, t := range tenants {
		fmt.Printf("\n租户 %d (%s - %s)\n", t.ID, t.Code, t.Name)

		// 查询该租户已有的字典（平台级查询，无租户作用域）
		var existing []dictRow
		if err := tenantstore.ModelWithoutScope(ctx, "dict_item").
			Fields("dict_key", "code").
			Where("tenant_id", t.ID).
			Scan(&existing); err != nil {
			fmt.Fprintf(os.Stderr, "  查询字典失败: %v\n", err)
			continue
		}

		existMap := make(map[string]bool)
		for _, e := range existing {
			key := e.DictKey + "|" + e.Code
			existMap[key] = true
		}

		// 计算需要插入的行
		toInsert := make([]map[string]any, 0)
		for _, row := range defaultRows {
			key := row["dict_key"].(string) + "|" + row["code"].(string)
			if !existMap[key] {
				row["tenant_id"] = t.ID
				toInsert = append(toInsert, row)
			}
		}

		if len(toInsert) == 0 {
			fmt.Printf("  已有 %d 条字典，无需回填\n", len(existing))
			continue
		}

		fmt.Printf("  已有 %d 条，需补充 %d 条\n", len(existing), len(toInsert))

		if *dryRun {
			for _, row := range toInsert {
				fmt.Printf("    [skip] %s / %s = %s\n", row["dict_key"], row["code"], row["label"])
			}
			continue
		}

		// 批量插入（直接操作数据库，绕过租户作用域）
		if _, err := tenantstore.DB().Model("dict_item").Ctx(ctx).Data(toInsert).Insert(); err != nil {
			fmt.Fprintf(os.Stderr, "  插入失败: %v\n", err)
			continue
		}
		totalInserted += len(toInsert)
		fmt.Printf("  ✓ 已插入 %d 条\n", len(toInsert))
	}

	if !*dryRun {
		fmt.Printf("\n总计插入 %d 条字典\n", totalInserted)
	}
}
