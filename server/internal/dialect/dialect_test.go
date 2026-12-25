package dialect

import (
	"strings"
	"testing"
)

func TestGetByAlias(t *testing.T) {
	cases := map[string]string{
		"mysql":      "mysql",
		"tidb":       "mysql",
		"oceanbase":  "mysql",
		"pgsql":      "pgsql",
		"postgresql": "pgsql",
		"kingbase":   "pgsql",
		"opengauss":  "opengauss",
		"gaussdb":    "opengauss",
		"sqlite3":    "sqlite",
		"dm":         "dm",
		"dameng":     "dm",
	}
	for alias, want := range cases {
		if got, _ := Get(alias); got == nil || got.Name() != want {
			t.Fatalf("Get(%q) = %v, want %q", alias, got, want)
		}
	}
}

func TestGetUnknownFallsBackToMySQL(t *testing.T) {
	got, ok := Get("unknown-db")
	if ok {
		t.Fatal("unknown driver should report ok=false")
	}
	if got == nil || got.Name() != "mysql" {
		t.Fatalf("fallback = %v, want mysql", got)
	}
}

func TestForDSN(t *testing.T) {
	cases := map[string]string{
		"mysql:root:root@tcp(127.0.0.1:3306)/recruit": "mysql",
		"pgsql:host=127.0.0.1 user=recruit":           "pgsql",
		"opengauss:host=127.0.0.1 user=recruit":       "opengauss",
		"sqlite::@file(./data/recruit.db)":            "sqlite",
	}
	for link, want := range cases {
		if got := ForDSN(link); got.Name() != want {
			t.Fatalf("ForDSN(%q) = %q, want %q", link, got.Name(), want)
		}
	}
}

func TestQuoteEscapes(t *testing.T) {
	mysql, _ := Get("mysql")
	if got := mysql.Quote("a`b"); got != "`a``b`" {
		t.Fatalf("mysql quote = %q", got)
	}
	pg, _ := Get("pgsql")
	if got := pg.Quote(`a"b`); got != `"a""b"` {
		t.Fatalf("pgsql quote = %q", got)
	}
}

func TestDialectFragments(t *testing.T) {
	mysql, _ := Get("mysql")
	if got := mysql.DateAddMinutes("scheduled_at", "120"); !strings.Contains(got, "INTERVAL") {
		t.Fatalf("mysql date add = %q", got)
	}
	if got := mysql.Like("title"); got != "title LIKE ?" {
		t.Fatalf("mysql like = %q", got)
	}

	pg, _ := Get("pgsql")
	if got := pg.DateAddMinutes("scheduled_at", "120"); !strings.Contains(got, "interval '1 minute'") {
		t.Fatalf("pgsql date add = %q", got)
	}
	if got := pg.Like("title"); got != "title ILIKE ?" {
		t.Fatalf("pgsql like = %q", got)
	}
	if got := pg.ShowTablesSQL(); !strings.Contains(got, "pg_tables") {
		t.Fatalf("pgsql show tables = %q", got)
	}
	if got := pg.TruncateSQL("job"); !strings.Contains(got, "RESTART IDENTITY") {
		t.Fatalf("pgsql truncate = %q", got)
	}

	sq, _ := Get("sqlite")
	if got := sq.TruncateSQL("job"); got != `DELETE FROM "job"` {
		t.Fatalf("sqlite truncate = %q", got)
	}
	for _, item := range []Dialect{mysql, pg, sq} {
		if got := item.DateOf("created_at"); got != "DATE(created_at)" {
			t.Fatalf("%s DateOf = %q", item.Name(), got)
		}
	}
	if got := mysql.DateOfOffset("created_at", 8); got != "DATE(DATE_ADD(created_at, INTERVAL 8 HOUR))" {
		t.Fatalf("mysql DateOfOffset = %q", got)
	}
	if got := pg.DateOfOffset("created_at", 8); got != "DATE(created_at + interval '8 hour')" {
		t.Fatalf("pgsql DateOfOffset = %q", got)
	}
	if got := sq.DateOfOffset("created_at", 8); got != "DATE(created_at, '+8 hours')" {
		t.Fatalf("sqlite DateOfOffset = %q", got)
	}

	dm, _ := Get("dm")
	if got := dm.DateOf(`"created_at"`); got != `TO_CHAR("created_at", 'YYYY-MM-DD')` {
		t.Fatalf("dm DateOf = %q", got)
	}
	if got := dm.DateOfOffset(`"created_at"`, 8); got != `TO_CHAR(DATEADD(HOUR, 8, "created_at"), 'YYYY-MM-DD')` {
		t.Fatalf("dm DateOfOffset = %q", got)
	}
	if got := dm.Like("lr.mobile"); got != `LOWER("lr"."mobile") LIKE LOWER(?)` {
		t.Fatalf("dm Like alias = %q", got)
	}
	if got := dm.Quote("job"); got != `"job"` {
		t.Fatalf("dm Quote = %q", got)
	}

	og, _ := Get("opengauss")
	if got := og.Quote("job"); got != `"job"` {
		t.Fatalf("opengauss Quote = %q", got)
	}
	if got := og.TruncateSQL("job"); got != `TRUNCATE TABLE "job" CASCADE` || strings.Contains(got, "RESTART IDENTITY") {
		t.Fatalf("opengauss truncate = %q", got)
	}
	if got := og.DateOf(`"created_at"`); got != `TO_CHAR("created_at", 'YYYY-MM-DD')` {
		t.Fatalf("opengauss DateOf = %q", got)
	}
	if got := og.DateOfOffset(`"created_at"`, 8); got != `TO_CHAR("created_at" + interval '8 hour', 'YYYY-MM-DD')` {
		t.Fatalf("opengauss DateOfOffset = %q", got)
	}
	if got := og.Like("title"); got != "title ILIKE ?" {
		t.Fatalf("opengauss like = %q", got)
	}
	if got := og.DateAddMinutes("scheduled_at", "120"); !strings.Contains(got, "interval '1 minute'") {
		t.Fatalf("opengauss date add = %q", got)
	}
	if got := og.ShowTablesSQL(); !strings.Contains(got, "pg_tables") {
		t.Fatalf("opengauss show tables = %q", got)
	}
}
