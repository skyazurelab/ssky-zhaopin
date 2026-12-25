package dialect

import (
	"fmt"
	"strings"
)

// opengaussDialect 覆盖 OpenGauss 6.0（PG 兼容模式）。
//
// 与 PostgreSQL 的差异（已在 OpenGauss 6.0.0 实测）：
//   - DDL 不支持 GENERATED ... AS IDENTITY，自增列使用 bigserial（独立序列）；
//   - TRUNCATE 不支持 RESTART IDENTITY，需去掉该子句并在清表后单独复位序列；
//   - 没有 DATE(expr) 函数（语法错误），日期截断改用 TO_CHAR(..., 'YYYY-MM-DD')。
//
// 标识符引用、ILIKE、pg_tables、interval 运算与 PostgreSQL 一致。
type opengaussDialect struct{}

func (opengaussDialect) Name() string { return "opengauss" }

func (opengaussDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func (opengaussDialect) ShowTablesSQL() string {
	return "SELECT tablename FROM pg_tables WHERE schemaname = current_schema() ORDER BY tablename"
}

func (opengaussDialect) DateAddMinutes(column, minutes string) string {
	return fmt.Sprintf("(%s + (%s) * interval '1 minute')", column, minutes)
}

func (opengaussDialect) Like(column string) string { return column + " ILIKE ?" }

func (opengaussDialect) TruncateSQL(table string) string {
	// OpenGauss 的 TRUNCATE 不支持 RESTART IDENTITY（报 PGXC does not support
	// RESTART IDENTITY yet），序列需由调用方在清表后单独复位。
	return "TRUNCATE TABLE " + opengaussDialect{}.Quote(table) + " CASCADE"
}

func (opengaussDialect) DateOf(column string) string {
	// OpenGauss 没有 DATE(expr) 函数（syntax error at or near "("）；
	// TO_CHAR 返回 YYYY-MM-DD 字符串，与其它方言读回类型一致。
	return fmt.Sprintf("TO_CHAR(%s, 'YYYY-MM-DD')", column)
}

func (opengaussDialect) DateOfOffset(column string, offsetHours int) string {
	return fmt.Sprintf("TO_CHAR(%s + interval '%d hour', 'YYYY-MM-DD')", column, offsetHours)
}

func init() { Register(opengaussDialect{}) }
