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
			name:   "opengauss libpq keywords to gdb link",
			driver: "opengauss",
			link:   "opengauss:host=127.0.0.1 port=5432 user=recruit password=recruit dbname=recruit_test sslmode=disable timezone=UTC",
			want:   "opengauss:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable&timezone=UTC",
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
		{
			name:   "single-quoted password with spaces",
			driver: "pgsql",
			link:   "pgsql:host=127.0.0.1 user=u password='p a ss' dbname=recruit",
			want:   "pgsql:u:p a ss@tcp(127.0.0.1)/recruit",
		},
		{
			name:   "double-quoted password with spaces and equals",
			driver: "pgsql",
			link:   `pgsql:host=h user=u password="a=b c" dbname=db`,
			want:   "pgsql:u:a=b c@tcp(h)/db",
		},
		{
			name:   "missing dbname keeps link without trailing slash",
			driver: "pgsql",
			link:   "pgsql:host=db.local port=5432 user=u password=p",
			want:   "pgsql:u:p@tcp(db.local:5432)",
		},
		{
			name:   "multiple spaces between fields",
			driver: "pgsql",
			link:   "pgsql:host=127.0.0.1   port=5432    user=u   dbname=recruit_test",
			want:   "pgsql:u:@tcp(127.0.0.1:5432)/recruit_test",
		},
		{
			name:   "unquoted value containing equals",
			driver: "pgsql",
			link:   "pgsql:host=h user=u password=a=b dbname=db sslmode=disable",
			want:   "pgsql:u:a=b@tcp(h)/db?sslmode=disable",
		},
		{
			name:   "escaped quote inside quoted value",
			driver: "pgsql",
			link:   `pgsql:host=h user=u password='a\'b' dbname=db`,
			want:   "pgsql:u:a'b@tcp(h)/db",
		},
		{
			name:   "gdb link with equals in password untouched",
			driver: "pgsql",
			link:   "pgsql:u:p=ss@tcp(h:5432)/db",
			want:   "pgsql:u:p=ss@tcp(h:5432)/db",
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
