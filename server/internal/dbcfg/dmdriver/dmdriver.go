// Package dmdriver 包装 GoFrame 官方达梦 DM8 驱动，使 gdb 生成的 SQL 使用双引号
// 引用标识符且不折叠大小写，与 tools/db/gen_ddl.py 生成的带引号小写标识符 DDL 一致。
//
// 背景：contrib/drivers/dm 的 Driver.GetChars() 返回空字符串，gdb 不会给标识符加引号；
// DM 会把未加引号的标识符折叠为大写，而 DDL 创建的是带引号的小写对象（"job"），
// 于是查询落到 JOB 上报「无效的表或视图名」。同时未加引号的表名还会撞上 DM 保留字
// （如 RES_FIXED=Y 的 USER）。
//
// 这里把 "dm" 重新注册为带引号语义的驱动：import 本包即会先执行 contrib dm 的 init()，
// 再由本包 init() 覆盖注册。
package dmdriver

import (
	dm "github.com/gogf/gf/contrib/drivers/dm/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

// Driver 注册为 "dm" 驱动，覆盖 contrib/drivers/dm 默认注册。
type Driver struct {
	*dm.Driver
}

// New 返回使用带引号语义的 dm 数据库对象。
func (d *Driver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &db{Driver: &dm.Driver{Core: core}}, nil
}

// db 重写标识符引用与大小写折叠行为：
//   - GetChars 返回双引号，让 gdb 生成的 SQL 引用表名/列名；
//   - FoldIdentifier 原样返回，避免 gdb 把用户传入的标识符折成大写。
type db struct {
	*dm.Driver
}

func (d *db) GetChars() (string, string) { return `"`, `"` }

func (d *db) FoldIdentifier(name string) string { return name }

func init() {
	if err := gdb.Register("dm", &Driver{}); err != nil {
		panic(err)
	}
}
