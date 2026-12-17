package dialect

import (
	"strings"
)

// dmDialect 覆盖达梦 DM8（Oracle 兼容模式）。
// 时间加减使用达梦支持的 DATEADD；标识符用双引号，与 Oracle 一致。
type dmDialect struct{}

func (dmDialect) Name() string { return "dm" }

func (dmDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (dmDialect) ShowTablesSQL() string {
	return "SELECT table_name FROM user_tables ORDER BY table_name"
}

func (dmDialect) DateAddMinutes(column, minutes string) string {
	return "DATEADD(MINUTE, (" + minutes + "), " + column + ")"
}

func (dmDialect) Like(column string) string { return column + " LIKE ?" }

func (dmDialect) TruncateSQL(table string) string {
	return "TRUNCATE TABLE " + dmDialect{}.Quote(table)
}

func init() { Register(dmDialect{}) }
