// Package opengaussdriver 把 OpenGauss 注册为独立的 gdb 驱动 "opengauss"。
//
// OpenGauss 复用 GoFrame 官方 pgsql 驱动（lib/pq 线协议兼容）建立连接，
// 但 SQL 方言与 PostgreSQL 存在差异：不支持 GENERATED ... AS IDENTITY、
// TRUNCATE ... RESTART IDENTITY 与 DATE(expr) 函数，自增列需使用 bigserial
// 并单独同步序列。为了让 dialect.ForDB、dbtest、hack/migrate 能从连接的驱动
// 类型直接区分出 OpenGauss，这里以独立驱动名 "opengauss" 注册，DSN 前缀与
// database.default.type 使用 opengauss（见 dialect/opengauss.go、dbtest）。
package opengaussdriver

import (
	pgsql "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

// Driver 注册为 "opengauss" 驱动，底层复用 pgsql 驱动。
type Driver struct {
	*pgsql.Driver
}

// New 返回复用 pgsql 实现的 OpenGauss 数据库对象。
func (d *Driver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &pgsql.Driver{Core: core}, nil
}

func init() {
	if err := gdb.Register("opengauss", &Driver{}); err != nil {
		panic(err)
	}
}
