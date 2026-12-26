package dbcfg

import (
	"context"
	"path/filepath"
	"testing"

	_ "recruit/server/internal/dbcfg/drivers"
)

func TestNormalizeDriver(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "mysql"},
		{"mysql", "mysql"},
		{"TIDB", "mysql"},
		{"oceanbase", "mysql"},
		{"pgsql", "pgsql"},
		{"postgres", "pgsql"},
		{"PostgreSQL", "pgsql"},
		{"kingbase", "pgsql"},
		{"kingbasees", "pgsql"},
		{"opengauss", "opengauss"},
		{"GaussDB", "opengauss"},
		{"sqlite", "sqlite"},
		{"sqlite3", "sqlite"},
		{"dm", "dm"},
		{"dameng", "dm"},
		{"DM8", "dm"},
		{"custom", "custom"},
	}
	for _, c := range cases {
		if got := NormalizeDriver(c.in); got != c.want {
			t.Errorf("NormalizeDriver(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDriverFromDSN(t *testing.T) {
	cases := []struct {
		dsn  string
		want string
	}{
		{"", "mysql"},
		{"no-colon", "mysql"},
		{"mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test", "mysql"},
		{"pgsql:host=127.0.0.1 dbname=recruit_test", "pgsql"},
		{"opengauss:host=127.0.0.1 dbname=recruit_test", "opengauss"},
		{"sqlite::@file(test.db)", "sqlite"},
		{"dm:SYSDBA:pw@tcp(127.0.0.1:5236)/SYSDBA?charset=utf8&timezone=UTC", "dm"},
		{"  pgsql:host=127.0.0.1", "pgsql"},
		{"unknown:garbage", "unknown"},
	}
	for _, c := range cases {
		if got := DriverFromDSN(c.dsn); got != c.want {
			t.Errorf("DriverFromDSN(%q) = %q, want %q", c.dsn, got, c.want)
		}
	}
}

func TestDSNConfigNode(t *testing.T) {
	cases := []struct {
		name     string
		dsn      string
		wantType string
		wantLink string
		wantTZ   string
	}{
		{
			name:     "mysql keeps gdb link and sets UTC",
			dsn:      "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?charset=utf8mb4&parseTime=true&loc=UTC&time_zone=%27%2B00%3A00%27",
			wantType: "mysql",
			wantLink: "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?charset=utf8mb4&parseTime=true&loc=UTC&time_zone=%27%2B00%3A00%27",
			wantTZ:   "UTC",
		},
		{
			name:     "pgsql libpq normalized and UTC",
			dsn:      "pgsql:host=127.0.0.1 port=5432 user=recruit password=pw dbname=recruit_test sslmode=disable timezone=UTC",
			wantType: "pgsql",
			wantLink: "pgsql:recruit:pw@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable&timezone=UTC",
			wantTZ:   "UTC",
		},
		{
			name:     "opengauss libpq normalized and UTC",
			dsn:      "opengauss:host=127.0.0.1 port=5432 user=recruit password=pw dbname=recruit_test sslmode=disable timezone=UTC",
			wantType: "opengauss",
			wantLink: "opengauss:recruit:pw@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable&timezone=UTC",
			wantTZ:   "UTC",
		},
		{
			name:     "dm keeps link and sets UTC",
			dsn:      "dm:SYSDBA:pw@tcp(127.0.0.1:5236)/SYSDBA?charset=utf8&timezone=UTC",
			wantType: "dm",
			wantLink: "dm:SYSDBA:pw@tcp(127.0.0.1:5236)/SYSDBA?charset=utf8&timezone=UTC",
			wantTZ:   "UTC",
		},
		{
			name:     "sqlite keeps link and does not force timezone",
			dsn:      "sqlite::@file(test.db)",
			wantType: "sqlite",
			wantLink: "sqlite::@file(test.db)",
			wantTZ:   "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			node := DSNConfigNode(c.dsn)
			if node.Type != c.wantType || node.Link != c.wantLink || node.Timezone != c.wantTZ {
				t.Fatalf("DSNConfigNode(%q) = {Type:%q Link:%q Timezone:%q}, want {Type:%q Link:%q Timezone:%q}",
					c.dsn, node.Type, node.Link, node.Timezone, c.wantType, c.wantLink, c.wantTZ)
			}
		})
	}
}

func TestOpenDSNSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "open.db")
	db, err := OpenDSN("sqlite::@file(" + filepath.ToSlash(path) + ")")
	if err != nil {
		t.Fatalf("OpenDSN sqlite: %v", err)
	}
	defer func() { _ = db.Close(context.Background()) }()
	value, err := db.GetValue(context.Background(), "SELECT 1")
	if err != nil {
		t.Fatalf("query sqlite: %v", err)
	}
	if value.Int() != 1 {
		t.Fatalf("SELECT 1 = %v, want 1", value)
	}
}
