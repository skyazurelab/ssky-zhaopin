package dialect

import (
	"fmt"
	"strings"
)

// dmDialect 覆盖达梦 DM8（Oracle 兼容模式）。
// 标识符用双引号，大小写敏感；模糊查询区分大小写（同 Oracle）；
// 时间加减使用达梦内置函数 DATEADD；自增列通过 SEQUENCE + TRIGGER 实现。
type dmDialect struct{}

func (dmDialect) Name() string { return "dm" }

func (dmDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (dmDialect) ShowTablesSQL() string {
	// DM8 兼容 Oracle 数据字典视图。
	return "SELECT table_name FROM user_tables ORDER BY table_name"
}

func (dmDialect) DateAddMinutes(column, minutes string) string {
	// DM8 支持 DATEADD(单位, 数量, 日期)，也支持标准 SQL 的 interval 写法。
	// 这里用 DATEADD 保持与 Oracle 兼容性。
	return fmt.Sprintf("DATEADD(MINUTE, (%s), %s)", minutes, column)
}

func (dmDialect) Like(column string) string {
	// DM8 的 LIKE 区分大小写（与 Oracle 一致），而 MySQL 默认不区分大小写。
	// 用 LOWER(col) LIKE LOWER(?) 与 MySQL/PG/SQLite 对齐；占位符数量不变。
	// DDL 使用带引号小写标识符，未加引号的列名会被折成大写而找不到，
	// 因此这里按段引用（支持 alias.column）。
	parts := strings.Split(column, ".")
	for i, part := range parts {
		part = strings.Trim(strings.TrimSpace(part), `"`)
		parts[i] = dmDialect{}.Quote(part)
	}
	return "LOWER(" + strings.Join(parts, ".") + ") LIKE LOWER(?)"
}

func (dmDialect) TruncateSQL(table string) string {
	// DM8 的 TRUNCATE 不支持 RESTART IDENTITY（序列需单独处理）。
	return "TRUNCATE TABLE " + dmDialect{}.Quote(table)
}

func (dmDialect) DateOf(column string) string {
	// DM 不支持 DATE(col)（-2207 成员访问表达式[DATE]）；
	// TO_CHAR 统一返回 YYYY-MM-DD 字符串，避免 TRUNC 带出 00:00:00。
	return fmt.Sprintf("TO_CHAR(%s, 'YYYY-MM-DD')", column)
}

func (dmDialect) DateOfOffset(column string, offsetHours int) string {
	return fmt.Sprintf("TO_CHAR(DATEADD(HOUR, %d, %s), 'YYYY-MM-DD')", offsetHours, column)
}

func init() { Register(dmDialect{}) }
