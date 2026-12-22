package dialect

import (
	"fmt"
	"strings"
)

// mysqlDialect 覆盖 MySQL 8 / TiDB / OceanBase(MySQL 模式)。
type mysqlDialect struct{}

func (mysqlDialect) Name() string { return "mysql" }

func (mysqlDialect) Quote(identifier string) string {
	return "`" + strings.ReplaceAll(identifier, "`", "``") + "`"
}

func (mysqlDialect) ShowTablesSQL() string { return "SHOW TABLES" }

func (mysqlDialect) DateAddMinutes(column, minutes string) string {
	return fmt.Sprintf("DATE_ADD(%s, INTERVAL %s MINUTE)", column, minutes)
}

func (mysqlDialect) Like(column string) string { return column + " LIKE ?" }

func (mysqlDialect) TruncateSQL(table string) string {
	return "TRUNCATE TABLE " + mysqlDialect{}.Quote(table)
}

func (mysqlDialect) DateOf(column string) string { return "DATE(" + column + ")" }

func (mysqlDialect) DateOfOffset(column string, offsetHours int) string {
	return fmt.Sprintf("DATE(DATE_ADD(%s, INTERVAL %d HOUR))", column, offsetHours)
}

func init() { Register(mysqlDialect{}) }
