package dbcfg

import (
	"strings"
	"testing"
)

func TestBuildSyncIdentitySQL(t *testing.T) {
	columns := []IdentityColumn{
		{Table: "agreement", Column: "id"},
		{Table: "user", Column: "id"},
	}
	stmt := BuildSyncIdentitySQL(columns)
	if !strings.HasPrefix(stmt, "DO $$") || !strings.HasSuffix(stmt, "END $$;") {
		t.Fatalf("statement should be a single DO block:\n%s", stmt)
	}
	for _, want := range []string{
		`pg_get_serial_sequence('"agreement"', 'id')`,
		`COALESCE((SELECT MAX("id") FROM "agreement"), 0) + 1, false`,
		`pg_get_serial_sequence('"user"', 'id')`,
	} {
		if !strings.Contains(stmt, want) {
			t.Fatalf("statement missing %q:\n%s", want, stmt)
		}
	}
	// 一个 DO 块内完成，不能按列拆成多条语句。
	if got := strings.Count(stmt, "PERFORM setval("); got != len(columns) {
		t.Fatalf("PERFORM count = %d, want %d", got, len(columns))
	}
	if empty := BuildSyncIdentitySQL(nil); empty != "" {
		t.Fatalf("empty columns should return empty SQL, got %q", empty)
	}
}

func TestQuoteIdent(t *testing.T) {
	if got := QuoteIdent("mysql", "user"); got != "`user`" {
		t.Fatalf("mysql quote = %q", got)
	}
	if got := QuoteIdent("pgsql", `we"ird`); got != `"we""ird"` {
		t.Fatalf("pgsql quote = %q", got)
	}
}

func TestBuildResetSerialSQL(t *testing.T) {
	columns := []IdentityColumn{
		{Table: "agreement", Column: "id"},
		{Table: "user", Column: "id"},
	}
	stmt := BuildResetSerialSQL(columns)
	if !strings.HasPrefix(stmt, "DO $$") || !strings.HasSuffix(stmt, "END $$;") {
		t.Fatalf("statement should be a single DO block:\n%s", stmt)
	}
	for _, want := range []string{
		`pg_get_serial_sequence('"agreement"', 'id'), 1, false`,
		`pg_get_serial_sequence('"user"', 'id'), 1, false`,
	} {
		if !strings.Contains(stmt, want) {
			t.Fatalf("statement missing %q:\n%s", want, stmt)
		}
	}
	if got := strings.Count(stmt, "PERFORM setval("); got != len(columns) {
		t.Fatalf("PERFORM count = %d, want %d", got, len(columns))
	}
	if empty := BuildResetSerialSQL(nil); empty != "" {
		t.Fatalf("empty columns should return empty SQL, got %q", empty)
	}
}
