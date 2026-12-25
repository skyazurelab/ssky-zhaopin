// Package dialect 收敛各数据库方言差异，避免业务层散落 if driver == "mysql" 判断。
//
// 设计约束：
//  1. 只暴露"必须"按库区分的少量片段（标识符引用、元数据查询、时间加减、模糊匹配）；
//  2. 其余 SQL 一律走 GoFrame gdb 的 ORM 能力，保持跨库一致；
//  3. 新增一种数据库时，只需实现 Dialect 接口并在 init() 注册。
package dialect

import (
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
)

// Dialect 描述一种数据库方言。实现应保持无状态，可被并发调用。
type Dialect interface {
	// Name 返回方言名称（mysql / pgsql / sqlite / dameng ...）。
	Name() string
	// Quote 引用标识符，例如 table 或 column。
	Quote(identifier string) string
	// ShowTablesSQL 返回列出当前 schema 全部表名的 SQL。
	ShowTablesSQL() string
	// DateAddMinutes 返回把 column 加 minutes 分钟再比较的表达式，用于 < or > 筛选。
	// 调用方负责拼接操作符与参数。
	DateAddMinutes(column, minutes string) string
	// Like 返回大小写不敏感（或按库默认）的模糊匹配表达式，左值 column，右值占位符。
	Like(column string) string
	// TruncateSQL 返回清空表并重置自增的语句。
	TruncateSQL(table string) string
	// DateOf 返回取 column 日期部分的表达式，结果读回为 YYYY-MM-DD 字符串。
	// 调用方负责拼接比较操作符、别名（AS）等。
	DateOf(column string) string
	// DateOfOffset 返回把 column 偏移 offsetHours 小时后再取日期部分的表达式，
	// 结果读回为 YYYY-MM-DD。用于 UTC 存储时间按业务时区（如 CST = +8）分日。
	DateOfOffset(column string, offsetHours int) string
}

var registry = map[string]Dialect{}

// Register 注册方言实现，同名后注册覆盖先注册。
func Register(d Dialect) {
	if d == nil {
		return
	}
	registry[normalize(d.Name())] = d
}

// Get 按名称取方言；未知名称回退到 MySQL 兼容实现并返回 false。
func Get(name string) (Dialect, bool) {
	d, ok := registry[normalize(name)]
	if ok {
		return d, true
	}
	return registry["mysql"], false
}

// ForDB 按已建立连接的驱动类型取方言。
func ForDB(db gdb.DB) Dialect {
	if db == nil {
		return registry["mysql"]
	}
	if d, ok := Get(db.GetConfig().Type); ok {
		return d
	}
	return registry["mysql"]
}

// ForDSN 按 DSN 前缀推断方言，例如 "mysql:..." / "pgsql:..." / "sqlite::@file(...)"。
func ForDSN(link string) Dialect {
	prefix := link
	if idx := strings.Index(link, ":"); idx >= 0 {
		prefix = link[:idx]
	}
	if d, ok := Get(prefix); ok {
		return d
	}
	return registry["mysql"]
}

// Names 返回已注册方言名称，供启动日志使用。
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}

func normalize(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "", "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees":
		return "pgsql"
	case "opengauss", "gaussdb":
		return "opengauss"
	case "sqlite", "sqlite3":
		return "sqlite"
	case "dm", "dameng":
		return "dm"
	default:
		return name
	}
}
