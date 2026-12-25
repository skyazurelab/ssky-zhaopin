package dialect

import (
	"fmt"
	"strings"
)

// pgsqlDialect 覆盖 PostgreSQL 14+ / KingbaseES（PG 兼容模式）。
// OpenGauss 的差异（IDENTITY / TRUNCATE RESTART IDENTITY / DATE()）见 opengauss.go。
type pgsqlDialect struct{}

func (pgsqlDialect) Name() string { return "pgsql" }

func (pgsqlDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (pgsqlDialect) ShowTablesSQL() string {
	return "SELECT tablename FROM pg_tables WHERE schemaname = current_schema() ORDER BY tablename"
}

func (pgsqlDialect) DateAddMinutes(column, minutes string) string {
	return fmt.Sprintf("(%s + (%s) * interval '1 minute')", column, minutes)
}

func (pgsqlDialect) Like(column string) string { return column + " ILIKE ?" }

func (pgsqlDialect) TruncateSQL(table string) string {
	return "TRUNCATE TABLE " + pgsqlDialect{}.Quote(table) + " RESTART IDENTITY CASCADE"
}

func (pgsqlDialect) DateOf(column string) string { return "DATE(" + column + ")" }

func (pgsqlDialect) DateOfOffset(column string, offsetHours int) string {
	return fmt.Sprintf("DATE(%s + interval '%d hour')", column, offsetHours)
}

func init() { Register(pgsqlDialect{}) }
