package dialect

import (
	"fmt"
	"strings"
)

// sqliteDialect 覆盖测试用 SQLite（modernc 驱动）。
type sqliteDialect struct{}

func (sqliteDialect) Name() string { return "sqlite" }

func (sqliteDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (sqliteDialect) ShowTablesSQL() string {
	return "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
}

func (sqliteDialect) DateAddMinutes(column, minutes string) string {
	return fmt.Sprintf("datetime(%s, '+' || (%s) || ' minutes')", column, minutes)
}

func (sqliteDialect) Like(column string) string { return column + " LIKE ?" }

func (sqliteDialect) TruncateSQL(table string) string {
	return "DELETE FROM " + sqliteDialect{}.Quote(table)
}

func (sqliteDialect) DateOf(column string) string { return "DATE(" + column + ")" }

func (sqliteDialect) DateOfOffset(column string, offsetHours int) string {
	return fmt.Sprintf("DATE(%s, '%+d hours')", column, offsetHours)
}

func init() { Register(sqliteDialect{}) }
