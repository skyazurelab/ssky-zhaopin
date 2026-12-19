package dbcfg

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
)

// IdentityColumn 是 PostgreSQL 当前 schema 内的一条 identity 列。
type IdentityColumn struct {
	Table  string
	Column string
}

const listIdentityColumnsSQL = `SELECT table_name, column_name
	FROM information_schema.columns
	WHERE table_schema = current_schema() AND is_identity = 'YES'
	ORDER BY table_name, column_name`

// ListIdentityColumns 返回当前 schema 内全部 identity 列。
func ListIdentityColumns(ctx context.Context, db gdb.DB) ([]IdentityColumn, error) {
	rows, err := db.GetAll(ctx, listIdentityColumnsSQL)
	if err != nil {
		return nil, err
	}
	columns := make([]IdentityColumn, 0, len(rows))
	for _, row := range rows {
		columns = append(columns, IdentityColumn{
			Table:  row["table_name"].String(),
			Column: row["column_name"].String(),
		})
	}
	return columns, nil
}

// BuildSyncIdentitySQL 生成一个 DO $$ ... $$ 块，把所有 identity 序列推进到
// 当前最大值之后（空表的下一次 nextval 为 1）。
//
// 生成单条语句，避免 dbtest / migrate 原先「每列一次往返」（约 67 次）的开销。
// 标识符统一走 QuoteIdent，表名还要作为 pg_get_serial_sequence 的文本参数，
// 因此再经 quoteLiteral 转成字符串字面量。
func BuildSyncIdentitySQL(columns []IdentityColumn) string {
	if len(columns) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("DO $$\nBEGIN\n")
	for _, column := range columns {
		table := QuoteIdent("pgsql", column.Table)
		columnIdent := QuoteIdent("pgsql", column.Column)
		fmt.Fprintf(&b,
			"  PERFORM setval(pg_get_serial_sequence(%s, %s), COALESCE((SELECT MAX(%s) FROM %s), 0) + 1, false);\n",
			quoteLiteral(table), quoteLiteral(column.Column), columnIdent, table,
		)
	}
	b.WriteString("END $$;")
	return b.String()
}

// SyncIdentity 把当前 schema 内所有 identity 序列推进到 MAX(column)+1。
// 返回处理的列数；没有 identity 列时不执行 SQL。
func SyncIdentity(ctx context.Context, db gdb.DB) (int, error) {
	columns, err := ListIdentityColumns(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("list identity columns: %w", err)
	}
	if len(columns) == 0 {
		return 0, nil
	}
	if _, err = db.Exec(ctx, BuildSyncIdentitySQL(columns)); err != nil {
		return 0, fmt.Errorf("sync identity sequences: %w", err)
	}
	return len(columns), nil
}

// QuoteIdent 按方言引用标识符（MySQL 反引号，其余双引号）。
func QuoteIdent(driver, identifier string) string {
	if strings.EqualFold(strings.TrimSpace(driver), "mysql") {
		return "`" + strings.ReplaceAll(identifier, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

// quoteLiteral 把值转成 SQL 字符串字面量（单引号内的单引号翻倍）。
func quoteLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
