package dbcfg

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
			if got := NormalizeLink(c.driver, c.link); got != c.want {
				t.Fatalf("NormalizeLink(%q) = %q, want %q", c.link, got, c.want)
			}
		})
	}
}
