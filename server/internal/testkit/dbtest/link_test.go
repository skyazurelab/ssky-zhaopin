package dbtest

// DSN 归一化的单测在 internal/dbcfg（dbtest 与 hack/migrate 共用）。

import "testing"

func TestConfigNodeIsolation(t *testing.T) {
	const pgLink = "pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable"

	pg := configNode("pgsql", pgLink, "recruit_t_abc")
	if pg.Link != pgLink {
		t.Fatalf("pgsql should keep database in link, got %q", pg.Link)
	}
	if pg.Namespace != "recruit_t_abc" {
		t.Fatalf("pgsql should isolate by namespace, got %q", pg.Namespace)
	}

	const myLink = "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?parseTime=true"
	my := configNode("mysql", myLink, "recruit_t_abc")
	if my.Link != "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_t_abc?parseTime=true" {
		t.Fatalf("mysql should switch database, got %q", my.Link)
	}
	if my.Namespace != "" {
		t.Fatalf("mysql namespace should stay empty, got %q", my.Namespace)
	}

	const dmLink = "dm:SYSDBA:SYSDBA001@tcp(127.0.0.1:5236)/SYSDBA?charset=utf8"
	dm := configNode("dm", dmLink, "recruit_t_abc")
	wantDMLink := `dm:SYSDBA:SYSDBA001@tcp(127.0.0.1:5236)/recruit_t_abc?charset=utf8`
	if dm.Link != wantDMLink {
		t.Fatalf("dm should switch to unquoted schema, got %q", dm.Link)
	}
	if dm.Namespace != "" {
		t.Fatalf("dm namespace should stay empty, got %q", dm.Namespace)
	}
	if admin := configNode("dm", dmLink, ""); admin.Link != dmLink {
		t.Fatalf("dm admin connection should keep link, got %q", admin.Link)
	}

	const ogLink = "opengauss:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable"
	og := configNode("opengauss", ogLink, "recruit_t_abc")
	if og.Type != "opengauss" {
		t.Fatalf("opengauss config type = %q", og.Type)
	}
	wantOGLink := "opengauss:recruit:recruit@tcp(127.0.0.1:5432)/recruit_t_abc?sslmode=disable"
	if og.Link != wantOGLink {
		t.Fatalf("opengauss should switch database, got %q", og.Link)
	}
	if og.Namespace != "recruit_t_abc" {
		t.Fatalf("opengauss should isolate by namespace, got %q", og.Namespace)
	}
}

func TestDriverNameAliases(t *testing.T) {
	cases := map[string]string{
		"":           "sqlite",
		"sqlite3":    "sqlite",
		"MySQL":      "mysql",
		"postgresql": "pgsql",
		"postgres":   "pgsql",
		"kingbase":   "pgsql",
		"opengauss":  "opengauss",
		"gaussdb":    "opengauss",
		"dm":         "dm",
		"dameng":     "dm",
	}
	for input, want := range cases {
		t.Setenv(driverEnv, input)
		if got := DriverName(); got != want {
			t.Fatalf("DriverName(%q) = %q, want %q", input, got, want)
		}
		if err := driverError(); err != nil {
			t.Fatalf("driverError(%q) = %v, want nil", input, err)
		}
	}
}

func TestDatabaseFromLink(t *testing.T) {
	cases := map[string]string{
		"pgsql:u:p@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable": "recruit_test",
		"mysql:u:p@tcp(127.0.0.1:3306)/recruit_test?parseTime=true":  "recruit_test",
		"pgsql:u:p@tcp(127.0.0.1:5432)/recruit":                      "recruit",
		"pgsql:u:p@tcp(127.0.0.1:5432)":                              "",
	}
	for link, want := range cases {
		if got := databaseFromLink(link); got != want {
			t.Fatalf("databaseFromLink(%q) = %q, want %q", link, got, want)
		}
	}
}

func TestUnknownDriverFailsAtEntry(t *testing.T) {
	t.Setenv(driverEnv, "oracle")
	if err := driverError(); err == nil {
		t.Fatal("driverError() = nil, want explicit unsupported-driver error")
	}
	if DriverName() != "oracle" {
		t.Fatalf("DriverName() = %q, want raw unknown value for the error message", DriverName())
	}
}
