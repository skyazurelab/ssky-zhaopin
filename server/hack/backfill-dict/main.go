// Command backfill-dict 为存量租户回填默认数据字典。
//
// 用法（在 server/ 目录执行）：
//
//	go run ./hack/backfill-dict -dry-run
//	go run ./hack/backfill-dict -tenant 1
//	go run ./hack/backfill-dict -tenant 1 -dry-run
//	go run ./hack/backfill-dict -tenant 1 -prune-custom -dry-run
//	go run ./hack/backfill-dict -tenant 1 -prune-custom -force
//	go run ./hack/backfill-dict -tenant 1 -dsn "pgsql:host=..." -dry-run
//
// -dsn 支持 mysql: / pgsql: / opengauss: / dm: / sqlite: 前缀；非 sqlite 连接固定使用 UTC 会话时区。
//
// 幂等：已存在的 (tenant_id, dict_key, code) 组合会被跳过，不会重复插入。
//
// -prune-custom 会删除该租户 is_system=0 的自定义字典项，只保留系统内置字典，
// 用于清理历史上手工录入、与内置字典语义重复的项。该操作不可逆，因此：
//   - 必须同时指定 -tenant（不允许在全部租户上批量执行）；
//   - 非 -dry-run 时必须加 -force 才会真正删除；
//   - 删除前把待删数据写成 INSERT 脚本备份（-backup 指定路径，默认当前目录）。
//
// 删除后会在同一次运行中补齐缺失的系统字典项，因此不需要再跑一次。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dbcfg"
	_ "recruit/server/internal/dbcfg/drivers"
	"recruit/server/internal/modules/platform"
	tenantstore "recruit/server/internal/repository/tenant"
)

type tenantRow struct {
	ID   int64
	Code string
	Name string
}

var dictColumns = []string{
	"id", "tenant_id", "dict_key", "code", "label", "sort", "status",
	"value_type", "extra_json", "is_system", "remark", "created_at", "updated_at",
}

// dictFields 返回 Fields() 需要的可变参数形式。
func dictFields() []any {
	out := make([]any, 0, len(dictColumns))
	for _, column := range dictColumns {
		out = append(out, column)
	}
	return out
}

func main() {
	tenantID := flag.Int64("tenant", 0, "只处理指定租户，0 表示全部")
	dryRun := flag.Bool("dry-run", false, "只报告缺失与待清理项，不实际写入")
	pruneCustom := flag.Bool("prune-custom", false, "删除 is_system=0 的自定义字典项，只保留系统字典")
	force := flag.Bool("force", false, "与 -prune-custom 搭配，确认执行删除")
	backup := flag.String("backup", "", "自定义字典备份文件路径，默认当前目录下自动命名")
	dsn := flag.String("dsn", "", "数据库连接串，默认使用 manifest/config 的 database.default")
	flag.Parse()

	if *pruneCustom {
		if *tenantID <= 0 {
			fatal("-prune-custom 必须同时指定 -tenant，禁止在全部租户上批量删除")
		}
		if !*dryRun && !*force {
			fatal("-prune-custom 会删除数据，确认执行请加 -force（或先加 -dry-run 预览）")
		}
	}

	ctx := context.Background()

	db, err := openDB(*dsn)
	if err != nil {
		fatal("连接数据库失败: %v", err)
	}
	if strings.TrimSpace(*dsn) != "" {
		defer func() { _ = db.Close(ctx) }()
	}
	tenantstore.SetDBProvider(func() gdb.DB { return db })

	m := tenantstore.ModelWithoutScope(ctx, "tenant").Fields("id", "code", "name")
	if *tenantID > 0 {
		m = m.Where("id", *tenantID)
	}
	var tenants []tenantRow
	if err := m.Scan(&tenants); err != nil {
		fatal("查询租户失败: %v", err)
	}
	if len(tenants) == 0 {
		fmt.Println("未找到租户")
		return
	}

	fmt.Printf("找到 %d 个租户\n", len(tenants))
	if *dryRun {
		fmt.Println("[dry-run 模式]")
	}
	if *pruneCustom {
		fmt.Println("[prune-custom：将删除 is_system=0 的自定义字典项]")
	}

	defaultRows := platform.BuildDefaultDictionaryRows()
	totalInserted, totalPruned := 0, 0

	for _, t := range tenants {
		fmt.Printf("\n租户 %d (%s - %s)\n", t.ID, t.Code, t.Name)

		records, err := tenantstore.ModelWithoutScope(ctx, "dict_item").
			Fields(dictFields()...).
			Where("tenant_id", t.ID).
			OrderAsc("dict_key").OrderAsc("sort").OrderAsc("id").
			All()
		if err != nil {
			fmt.Fprintf(os.Stderr, "  查询字典失败: %v\n", err)
			continue
		}

		custom := make([]gdb.Record, 0)
		for _, r := range records {
			if r["is_system"].Int() == 0 {
				custom = append(custom, r)
			}
		}

		kept := records
		if len(custom) > 0 {
			fmt.Printf("  自定义字典 %d 条（is_system=0）\n", len(custom))
			for _, r := range custom {
				fmt.Printf("    %s / %s = %s\n", r["dict_key"], r["code"], r["label"])
			}
			if *pruneCustom {
				kept = make([]gdb.Record, 0, len(records)-len(custom))
				for _, r := range records {
					if r["is_system"].Int() != 0 {
						kept = append(kept, r)
					}
				}
				if *dryRun {
					fmt.Printf("    [dry-run] 将删除以上 %d 条\n", len(custom))
				} else {
					path := *backup
					if path == "" {
						path = fmt.Sprintf("dict_custom_backup_tenant%d_%s.sql", t.ID, time.Now().Format("20060102_150405"))
					}
					if err = writeBackup(path, custom); err != nil {
						fmt.Fprintf(os.Stderr, "  备份失败，跳过删除: %v\n", err)
						kept = records
					} else {
						ids := make([]int64, 0, len(custom))
						for _, r := range custom {
							ids = append(ids, r["id"].Int64())
						}
						if _, err = tenantstore.DB().Model("dict_item").Ctx(ctx).
							Where("tenant_id", t.ID).
							WhereIn("id", ids).
							Delete(); err != nil {
							fmt.Fprintf(os.Stderr, "  删除失败: %v\n", err)
							kept = records
						} else {
							totalPruned += len(custom)
							fmt.Printf("    ✓ 已删除 %d 条，备份在 %s\n", len(custom), path)
						}
					}
				}
			}
		}

		existMap := make(map[string]bool, len(kept))
		for _, r := range kept {
			existMap[r["dict_key"].String()+"|"+r["code"].String()] = true
		}

		toInsert := make([]map[string]any, 0)
		for _, row := range defaultRows {
			key := row["dict_key"].(string) + "|" + row["code"].(string)
			if !existMap[key] {
				row["tenant_id"] = t.ID
				toInsert = append(toInsert, row)
			}
		}

		if len(toInsert) == 0 {
			fmt.Printf("  已有 %d 条系统字典，无需回填\n", len(kept))
			continue
		}

		fmt.Printf("  现有 %d 条，需补充 %d 条系统字典\n", len(kept), len(toInsert))
		if *dryRun {
			for _, row := range toInsert {
				fmt.Printf("    [skip] %s / %s = %s\n", row["dict_key"], row["code"], row["label"])
			}
			continue
		}

		if _, err = tenantstore.DB().Model("dict_item").Ctx(ctx).Data(toInsert).Insert(); err != nil {
			fmt.Fprintf(os.Stderr, "  插入失败: %v\n", err)
			continue
		}
		totalInserted += len(toInsert)
		fmt.Printf("  ✓ 已插入 %d 条\n", len(toInsert))
	}

	if !*dryRun {
		fmt.Printf("\n总计插入 %d 条，删除自定义 %d 条\n", totalInserted, totalPruned)
	}
}

func openDB(dsn string) (gdb.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return g.DB(), nil
	}
	return dbcfg.OpenDSN(dsn)
}

// writeBackup 把待删除的自定义字典写成可回放的 INSERT 脚本。
func writeBackup(path string, records []gdb.Record) error {
	var b strings.Builder
	b.WriteString("-- dict_item 自定义字典备份（由 hack/backfill-dict 生成）\n")
	b.WriteString("-- 恢复：逐条执行下列 INSERT 即可\n")
	for _, r := range records {
		values := make([]string, 0, len(dictColumns))
		for _, col := range dictColumns {
			values = append(values, sqlLiteral(col, r[col]))
		}
		fmt.Fprintf(&b, "INSERT INTO dict_item (%s) VALUES (%s);\n",
			strings.Join(dictColumns, ", "), strings.Join(values, ", "))
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// numericColumns 是 dict_item 的整数列，备份时按裸数字输出，避免回放时类型隐患。
var numericColumns = map[string]bool{
	"id": true, "tenant_id": true, "sort": true, "is_system": true,
}

// sqlLiteral 把列值转成 SQL 字面量：空值输出 NULL，整数列输出裸数字，其余输出转义后的字符串。
func sqlLiteral(column string, v *gvar.Var) string {
	if v == nil || v.IsNil() {
		return "NULL"
	}
	if numericColumns[column] {
		return v.String()
	}
	raw := v.String()
	escaped := strings.ReplaceAll(raw, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "'", "''")
	return "'" + escaped + "'"
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
