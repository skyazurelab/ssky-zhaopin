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
	// DM8 默认区分大小写，与 Oracle 一致。如需不区分大小写，调用方应自行加 UPPER()。
	return column + " LIKE ?"
}

func (dmDialect) TruncateSQL(table string) string {
	// DM8 的 TRUNCATE 不支持 RESTART IDENTITY（序列需单独处理）。
	return "TRUNCATE TABLE " + dmDialect{}.Quote(table)
}

func init() { Register(dmDialect{}) }
