package dbcfg

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
)

// listSerialColumnsSQL 查询当前 schema 内以 nextval(...) 默认值实现自增的列。
//
// OpenGauss 不支持 GENERATED ... AS IDENTITY，DDL 使用 bigserial 生成独立序列，
// information_schema.columns.is_identity 始终为 NO，需要按 column_default 识别。
const listSerialColumnsSQL = `SELECT table_name, column_name
	FROM information_schema.columns
	WHERE table_schema = current_schema() AND column_default LIKE 'nextval(%'
	ORDER BY table_name, column_name`

// ListSerialColumns 返回当前 schema 内全部 bigserial / serial 自增列。
func ListSerialColumns(ctx context.Context, db gdb.DB) ([]IdentityColumn, error) {
	rows, err := db.GetAll(ctx, listSerialColumnsSQL)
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

// BuildResetSerialSQL 生成一个 DO $$ ... $$ 块，把每个 serial 序列复位到 1
// （下一次 nextval 返回 1）。
func BuildResetSerialSQL(columns []IdentityColumn) string {
	if len(columns) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("DO $$\nBEGIN\n")
	for _, column := range columns {
		table := QuoteIdent("opengauss", column.Table)
		fmt.Fprintf(&b,
			"  PERFORM setval(pg_get_serial_sequence(%s, %s), 1, false);\n",
			quoteLiteral(table), quoteLiteral(column.Column),
		)
	}
	b.WriteString("END $$;")
	return b.String()
}

// SyncOpenGaussIdentity 把当前 schema 内所有 bigserial 序列推进到 MAX(column)+1。
// 返回处理的列数；没有自增列时不执行 SQL。
//
// OpenGauss 的序列不会因为显式写 id 而推进（与 PostgreSQL identity 相同），
// 种子或测试夹具显式写主键后必须调用，否则下一条不带 id 的插入会撞主键。
// 复用 pg_get_serial_sequence + setval 的 DO 块，与 PostgreSQL 实现一致。
func SyncOpenGaussIdentity(ctx context.Context, db gdb.DB) (int, error) {
	columns, err := ListSerialColumns(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("list opengauss serial columns: %w", err)
	}
	if len(columns) == 0 {
		return 0, nil
	}
	if _, err = db.Exec(ctx, BuildSyncIdentitySQL(columns)); err != nil {
		return 0, fmt.Errorf("sync opengauss sequences: %w", err)
	}
	return len(columns), nil
}

// ResetOpenGaussSequences 把当前 schema 内全部 bigserial 序列复位为从 1 开始。
// 供 dbtest 在清空表数据后复位自增起点（OpenGauss 的 TRUNCATE 不支持 RESTART IDENTITY）。
func ResetOpenGaussSequences(ctx context.Context, db gdb.DB) error {
	columns, err := ListSerialColumns(ctx, db)
	if err != nil {
		return fmt.Errorf("list opengauss serial columns: %w", err)
	}
	if len(columns) == 0 {
		return nil
	}
	if _, err = db.Exec(ctx, BuildResetSerialSQL(columns)); err != nil {
		return fmt.Errorf("reset opengauss sequences: %w", err)
	}
	return nil
}
