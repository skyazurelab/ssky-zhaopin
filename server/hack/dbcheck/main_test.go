package main

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeDriver(t *testing.T) {
	cases := map[string]string{
		"":            "mysql",
		"MySQL":       "mysql",
		"postgres":    "pgsql",
		"kingbase":    "pgsql",
		"kingbasees":  "pgsql",
		"opengauss":   "opengauss",
		"gaussdb":     "opengauss",
		"dm":          "dm",
		"dameng":      "dm",
		"dm8":         "dm",
		"sqlite":      "sqlite",
		"sqlite3":     "sqlite",
		" oracledb  ": "oracledb",
	}
	for input, want := range cases {
		if got := normalizeDriver(input); got != want {
			t.Fatalf("normalizeDriver(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDriverFromDSN(t *testing.T) {
	cases := map[string]string{
		"": "mysql",
		"mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test":                  "mysql",
		"pgsql:host=127.0.0.1 port=5432 user=recruit dbname=recruit_test":         "pgsql",
		"opengauss:host=127.0.0.1 port=5432 user=recruit dbname=recruit_test":     "opengauss",
		"dm:RECRUIT:secret@tcp(127.0.0.1:5236)/RECRUIT?charset=utf8&timezone=UTC": "dm",
		"sqlite::@file(tmp.db)": "sqlite",
		"no-prefix":             "mysql",
	}
	for dsn, want := range cases {
		if got := driverFromDSN(dsn); got != want {
			t.Fatalf("driverFromDSN(%q) = %q, want %q", dsn, got, want)
		}
	}
}

func TestResolveDriver(t *testing.T) {
	got, err := resolveDriver("opengauss", "")
	if err != nil || got != "opengauss" {
		t.Fatalf("resolveDriver(opengauss) = %q, %v", got, err)
	}
	got, err = resolveDriver("", "pgsql:host=127.0.0.1 dbname=recruit_test")
	if err != nil || got != "pgsql" {
		t.Fatalf("resolveDriver from DSN = %q, %v", got, err)
	}
	if _, err := resolveDriver("sqlite", ""); err == nil {
		t.Fatal("resolveDriver(sqlite) expected unsupported-driver error")
	}
	if _, err := resolveDriver("", "sqlite::@file(tmp.db)"); err == nil {
		t.Fatal("resolveDriver(sqlite DSN) expected unsupported-driver error")
	}
	if _, err := resolveDriver("oracle", ""); err == nil {
		t.Fatal("resolveDriver(oracle) expected unsupported-driver error")
	}
}

func TestIsUTCValue(t *testing.T) {
	utcValues := []string{"UTC", "utc", " Etc/UTC ", "UCT", "GMT", "+00:00", "+0:00", "00:00", "0", "UTC+00"}
	for _, value := range utcValues {
		if !isUTCValue(value) {
			t.Fatalf("isUTCValue(%q) = false, want true", value)
		}
	}
	nonUTC := []string{"SYSTEM", "Asia/Shanghai", "+08:00", "CST", "", "PRC"}
	for _, value := range nonUTC {
		if isUTCValue(value) {
			t.Fatalf("isUTCValue(%q) = true, want false", value)
		}
	}
}

func TestSettingsContainUTC(t *testing.T) {
	cases := map[string]bool{
		"":                                    false,
		"TimeZone=UTC":                        true,
		"statement_timeout=5000,TimeZone=UTC": true,
		"TimeZone=utc":                        true,
		"TimeZone=Etc/UTC":                    true,
		"TimeZone=Asia/Shanghai":              false,
		"search_path=recruit":                 false,
		"TimeZone=UTC2":                       false,
	}
	for input, want := range cases {
		if got := settingsContainUTC(input); got != want {
			t.Fatalf("settingsContainUTC(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestIsTrue(t *testing.T) {
	for _, value := range []string{"t", "true", "TRUE", "1", "yes", " on "} {
		if !isTrue(value) {
			t.Fatalf("isTrue(%q) = false, want true", value)
		}
	}
	for _, value := range []string{"f", "false", "0", "", "no", "off"} {
		if isTrue(value) {
			t.Fatalf("isTrue(%q) = true, want false", value)
		}
	}
}

func TestParseLicenseDate(t *testing.T) {
	want := time.Date(2027, 4, 14, 0, 0, 0, 0, time.UTC)
	for _, input := range []string{
		"2027-04-14",
		"2027-04-14 00:00:00",
		"2027-04-14 00:00:00.000000",
		" 2027-04-14 ",
	} {
		got, ok := parseLicenseDate(input)
		if !ok || !got.Equal(want) {
			t.Fatalf("parseLicenseDate(%q) = %v, %v; want %v", input, got, ok, want)
		}
	}
	for _, input := range []string{"", "invalid", "2027/04/14"} {
		if _, ok := parseLicenseDate(input); ok {
			t.Fatalf("parseLicenseDate(%q) ok = true, want false", input)
		}
	}
}

func TestMaskLinkPasswordAndTarget(t *testing.T) {
	cases := map[string]string{
		"opengauss:recruit:secret@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable": "opengauss:recruit:***@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable",
		"pgsql:recruit:a:b@tcp(127.0.0.1:5432)/recruit_test":                        "pgsql:recruit:***@tcp(127.0.0.1:5432)/recruit_test",
		"not-a-link": "not-a-link",
	}
	for input, want := range cases {
		if got := maskLinkPassword(input); got != want {
			t.Fatalf("maskLinkPassword(%q) = %q, want %q", input, got, want)
		}
	}
	dsn := "pgsql:host=127.0.0.1 port=5432 user=recruit password=topsecret dbname=recruit_test sslmode=disable timezone=UTC"
	target := connectionTarget(dsn, "pgsql")
	if strings.Contains(target, "topsecret") {
		t.Fatalf("connectionTarget leaked password: %q", target)
	}
	if target != "pgsql:recruit:***@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable&timezone=UTC" {
		t.Fatalf("connectionTarget = %q", target)
	}
	if got := connectionTarget("", "mysql"); got != "manifest database.default" {
		t.Fatalf("connectionTarget(empty) = %q", got)
	}
}

func TestCheckerCounts(t *testing.T) {
	c := &checker{}
	c.add("a", levelPass, "ok", "")
	c.add("b", levelWarn, "warn", "")
	c.add("c", levelFail, "fail", "")
	c.add("d", levelInfo, "info", "")
	if c.failCount() != 1 {
		t.Fatalf("failCount = %d, want 1", c.failCount())
	}
	counts := c.counts()
	if counts[levelPass] != 1 || counts[levelWarn] != 1 || counts[levelFail] != 1 || counts[levelInfo] != 1 {
		t.Fatalf("counts = %v", counts)
	}
}

func TestAbsDuration(t *testing.T) {
	if got := absDuration(-3 * time.Minute); got != 3*time.Minute {
		t.Fatalf("absDuration(-3m) = %v", got)
	}
	if got := absDuration(2 * time.Second); got != 2*time.Second {
		t.Fatalf("absDuration(2s) = %v", got)
	}
}
