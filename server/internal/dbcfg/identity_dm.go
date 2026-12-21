package dbcfg

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
)

const (
	// dmListSequencesSQL 查询当前 schema 下的全部序列（带引号小写标识符，结果保持小写）。
	dmListSequencesSQL = `SELECT sequence_name FROM all_sequences WHERE sequence_owner = SYS_CONTEXT('USERENV','CURRENT_SCHEMA') ORDER BY sequence_name`
	// dmListTablesSQL 查询当前 schema 下的用户表，排除 DM 内部临时表前缀 ##。
	dmListTablesSQL = `SELECT table_name FROM all_tables WHERE owner = SYS_CONTEXT('USERENV','CURRENT_SCHEMA') AND table_name NOT LIKE '##%' ORDER BY table_name`
)

// dmSequences 返回当前 DM schema 内的序列名列表。
func dmSequences(ctx context.Context, db gdb.DB) ([]string, error) {
	rows, err := db.GetAll(ctx, dmListSequencesSQL)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		for _, value := range row {
			if name := value.String(); name != "" {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// dmTables 返回当前 DM schema 内的表名列表。
func dmTables(ctx context.Context, db gdb.DB) ([]string, error) {
	rows, err := db.GetAll(ctx, dmListTablesSQL)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		for _, value := range row {
			if name := value.String(); name != "" {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// dmRecreateSequence 重建指定序列并从 start 开始递增。
// DM 不支持 ALTER SEQUENCE 修改起始值，因此用 DROP + CREATE 等价实现。
func dmRecreateSequence(ctx context.Context, db gdb.DB, name string, start int64) error {
	quoted := QuoteIdent("dm", name)
	if _, err := db.Exec(ctx, "DROP SEQUENCE "+quoted); err != nil {
		return err
	}
	_, err := db.Exec(ctx, fmt.Sprintf("CREATE SEQUENCE %s START WITH %d INCREMENT BY 1", quoted, start))
	return err
}

// SyncDMIdentity 把当前 DM schema 内与表同名的自增序列（seq_<表名>）推进到
// MAX("id")+1，返回重建的序列数量。
//
// DM 的自增列通过 DEFAULT "seq_xxx".NEXTVAL 实现，显式写入 id 时不会推进序列；
// 种子或测试夹具显式写主键后必须调用，否则下一条不带 id 的插入会撞主键。
func SyncDMIdentity(ctx context.Context, db gdb.DB) (int, error) {
	seqs, err := dmSequences(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("list dm sequences: %w", err)
	}
	seqSet := make(map[string]bool, len(seqs))
	for _, name := range seqs {
		seqSet[name] = true
	}
	tables, err := dmTables(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("list dm tables: %w", err)
	}
	synced := 0
	for _, table := range tables {
		seq := "seq_" + table
		if !seqSet[seq] {
			continue
		}
		maxID, err := db.GetValue(ctx, fmt.Sprintf(`SELECT NVL(MAX("id"), 0) FROM %s`, QuoteIdent("dm", table)))
		if err != nil {
			return synced, fmt.Errorf("query max id of %s: %w", table, err)
		}
		if err = dmRecreateSequence(ctx, db, seq, maxID.Int64()+1); err != nil {
			return synced, fmt.Errorf("recreate sequence %s: %w", seq, err)
		}
		synced++
	}
	return synced, nil
}

// ResetDMSequences 把当前 DM schema 内的全部序列重建为从 1 开始。
// 供 dbtest 在清空表数据后复位自增起点。
func ResetDMSequences(ctx context.Context, db gdb.DB) error {
	names, err := dmSequences(ctx, db)
	if err != nil {
		return fmt.Errorf("list dm sequences: %w", err)
	}
	for _, name := range names {
		if err := dmRecreateSequence(ctx, db, name, 1); err != nil {
			return fmt.Errorf("reset sequence %s: %w", name, err)
		}
	}
	return nil
}
