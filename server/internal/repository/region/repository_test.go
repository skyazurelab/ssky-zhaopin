package region

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"

	tenantstore "recruit/server/internal/repository/tenant"
)

func setup(t *testing.T) gdb.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "region.db")
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", path)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	tenantstore.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantstore.SetDBProvider(nil) })

	if _, err = db.Exec(ctx, `CREATE TABLE region (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		level INTEGER NOT NULL DEFAULT 1,
		parent_code TEXT NOT NULL DEFAULT '',
		province_code TEXT NOT NULL DEFAULT '',
		city_code TEXT NOT NULL DEFAULT '',
		sort INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'enabled'
	)`); err != nil {
		t.Fatalf("create region: %v", err)
	}
	for _, row := range []gdb.Map{
		{"code": "310000", "name": "上海", "level": 1, "parent_code": "", "province_code": "310000", "city_code": "310000", "sort": 1},
		{"code": "310100", "name": "上海市", "level": 2, "parent_code": "310000", "province_code": "310000", "city_code": "310100", "sort": 1},
		{"code": "310115", "name": "浦东新区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100", "sort": 1},
		{"code": "310116", "name": "金山区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100", "sort": 2},
		{"code": "999999", "name": "停用区", "level": 3, "parent_code": "310100", "province_code": "310000", "city_code": "310100", "status": "disabled"},
	} {
		if _, err = db.Model("region").Data(row).Insert(); err != nil {
			t.Fatalf("seed region: %v", err)
		}
	}
	return db
}

func TestListByLevelAndParent(t *testing.T) {
	setup(t)
	ctx := context.Background()

	provinces, err := List(ctx, "", 1)
	if err != nil || len(provinces) != 1 || provinces[0].Code != "310000" {
		t.Fatalf("provinces = %+v err=%v", provinces, err)
	}
	districts, err := List(ctx, "310100", 0)
	if err != nil || len(districts) != 2 {
		t.Fatalf("districts = %+v err=%v", districts, err)
	}
	if districts[0].Code != "310115" || districts[1].Code != "310116" {
		t.Fatalf("district order = %+v", districts)
	}
}

func TestChildrenOfAndByCodes(t *testing.T) {
	setup(t)
	ctx := context.Background()

	children, err := ChildrenOf(ctx, []string{"310000", "310100", "999999"})
	if err != nil {
		t.Fatalf("children: %v", err)
	}
	if !children["310000"] || !children["310100"] || children["999999"] {
		t.Fatalf("children = %+v", children)
	}

	rows, err := ByCodes(ctx, []string{"310100", "310115", "310000", "999999"})
	if err != nil {
		t.Fatalf("by codes: %v", err)
	}
	// 省级 310000 被 level 过滤；停用区划仍可解析名称，因此保留。
	if len(rows) != 3 {
		t.Fatalf("by codes size = %d, rows=%+v", len(rows), rows)
	}
	if _, exists := rows["310000"]; exists {
		t.Fatalf("province should be filtered: %+v", rows)
	}
	if rows["310115"].Name != "浦东新区" || rows["310115"].ProvinceCode != "310000" {
		t.Fatalf("district = %+v", rows["310115"])
	}

	names := Names(ctx, []string{"310100", "310115", "310000"})
	if len(names) != 2 || names["310115"] != "浦东新区" {
		t.Fatalf("names = %+v", names)
	}
}
