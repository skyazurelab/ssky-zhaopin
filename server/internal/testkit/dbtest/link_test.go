package dbtest

// DSN 归一化的单测：CI 里 pgsql job 传的是 libpq 关键字式 DSN，而 gdb 只认
// type:user:pass@tcp(host:port)/dbname 形式，转换错了整批测试会在 gdb.New 处报
// "invalid link configuration"，一个测试都跑不起来（见 PLAN-MULTI-DB §7）。

import "testing"

func TestNormalizeLink(t *testing.T) {
	cases := []struct {
		name   string
		driver string
		link   string
		want   string
	}{
		{
			name:   "libpq keywords to gdb link",
			driver: "pgsql",
			link:   "pgsql:host=127.0.0.1 port=5432 user=recruit password=recruit dbname=recruit_test sslmode=disable",
			want:   "pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable",
		},
		{
			name:   "hostaddr and quoted password",
			driver: "pgsql",
			link:   "pgsql:hostaddr=10.0.0.5 user=u password='p@ss' dbname=recruit",
			want:   "pgsql:u:p@ss@tcp(10.0.0.5)/recruit",
		},
		{
			name:   "already gdb link untouched",
			driver: "pgsql",
			link:   "pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable",
			want:   "pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable",
		},
		{
			name:   "mysql gdb link untouched",
			driver: "mysql",
			link:   "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?charset=utf8mb4&parseTime=true",
			want:   "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?charset=utf8mb4&parseTime=true",
		},
		{
			name:   "invalid kept for gdb to report",
			driver: "pgsql",
			link:   "pgsql:garbage",
			want:   "pgsql:garbage",
		},
		{
			name:   "empty stays empty",
			driver: "pgsql",
			link:   "",
			want:   "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := normalizeLink(c.driver, c.link); got != c.want {
				t.Fatalf("normalizeLink(%q) = %q, want %q", c.link, got, c.want)
			}
		})
	}
}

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
}

func TestDriverNameAliases(t *testing.T) {
	cases := map[string]string{
		"":           "sqlite",
		"sqlite3":    "sqlite",
		"MySQL":      "mysql",
		"postgresql": "pgsql",
		"postgres":   "pgsql",
		"kingbase":   "pgsql",
		"opengauss":  "pgsql",
		"gaussdb":    "pgsql",
	}
	for input, want := range cases {
		t.Setenv(driverEnv, input)
		if got := DriverName(); got != want {
			t.Fatalf("DriverName(%q) = %q, want %q", input, got, want)
		}
	}
}
