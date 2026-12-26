package dbcfg

import (
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
)

// NormalizeDriver 把驱动名或方言别名归一化为 gdb 注册的驱动名。
// 空值按既有默认回退 mysql；无法识别的名称原样返回，由 gdb 报出明确错误。
func NormalizeDriver(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees":
		return "pgsql"
	case "opengauss", "gaussdb":
		return "opengauss"
	case "sqlite", "sqlite3":
		return "sqlite"
	case "dm", "dameng", "dm8":
		return "dm"
	default:
		return name
	}
}

// DriverFromDSN 从连接串前缀推断驱动类型，例如 "pgsql:host=..." / "mysql:..." /
// "sqlite::@file(...)" / "opengauss:host=..." / "dm:SYSDBA:...@tcp(...)/SCHEMA"。
// 无法识别时回退 mysql（与既有默认一致）。
func DriverFromDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	idx := strings.Index(dsn, ":")
	if idx <= 0 {
		return "mysql"
	}
	return NormalizeDriver(dsn[:idx])
}

// DSNConfigNode 根据 DSN 构造 gdb 连接配置：
//   - 按 DSN 前缀选择驱动类型，并把 libpq 关键字式 link 归一化为 gdb link；
//   - 非 sqlite 连接设置 Timezone = "UTC"，与 hack/migrate、dbtest 保持一致，
//     避免驱动把 time.Time 参数或会话时区按进程本地时区解释（见 docs/db/deploy-timezone.md）。
func DSNConfigNode(dsn string) gdb.ConfigNode {
	dsn = strings.TrimSpace(dsn)
	driver := DriverFromDSN(dsn)
	node := gdb.ConfigNode{Type: driver}
	if driver == "sqlite" {
		node.Link = dsn
		return node
	}
	node.Link = NormalizeLink(driver, dsn)
	node.Timezone = "UTC"
	return node
}

// OpenDSN 按 DSN 前缀创建 gdb.DB，供运维命令复用。调用方需先注册对应驱动
// （见 recruit/server/internal/dbcfg/drivers 包）。
func OpenDSN(dsn string) (gdb.DB, error) {
	return gdb.New(DSNConfigNode(dsn))
}
