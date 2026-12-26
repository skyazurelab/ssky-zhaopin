package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/testkit/dbtest"
	"recruit/server/internal/totp"
)

const adminDDL = `CREATE TABLE admin_user (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	username TEXT NOT NULL,
	password_hash TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active',
	totp_secret TEXT NOT NULL DEFAULT '',
	totp_enabled INTEGER NOT NULL DEFAULT 0,
	totp_last_step INTEGER NOT NULL DEFAULT 0,
	last_login_at DATETIME NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

func TestRunGenerateThenDisable(t *testing.T) {
	db := dbtest.Open(t)
	dbtest.ApplySchema(t, db, adminDDL)
	ctx := context.Background()
	if _, err := db.Model("admin_user").Ctx(ctx).Data(g.Map{
		"tenant_id":     0,
		"username":      "ops",
		"password_hash": "x",
		"name":          "平台运营",
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	var out bytes.Buffer
	if err := run(ctx, db, options{Username: "ops", Issuer: "测试", Generate: true}, &out); err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(out.String(), "otpauth://totp/") {
		t.Fatalf("generate output missing otpauth: %s", out.String())
	}

	var row struct {
		TotpSecret  string `orm:"totp_secret"`
		TotpEnabled int    `orm:"totp_enabled"`
	}
	if err := db.Model("admin_user").Ctx(ctx).Where("username", "ops").Scan(&row); err != nil {
		t.Fatalf("read admin: %v", err)
	}
	if row.TotpEnabled != 1 || row.TotpSecret == "" {
		t.Fatalf("admin not enabled: %+v", row)
	}
	now := time.Now()
	code, err := totp.Code(row.TotpSecret, now)
	if err != nil {
		t.Fatalf("code: %v", err)
	}
	if _, ok, err := totp.Validate(row.TotpSecret, code, now, 0); err != nil || !ok {
		t.Fatalf("generated secret unusable: ok=%v err=%v", ok, err)
	}

	out.Reset()
	if err = run(ctx, db, options{Username: "ops", Disable: true}, &out); err != nil {
		t.Fatalf("disable: %v", err)
	}
	row = struct {
		TotpSecret  string `orm:"totp_secret"`
		TotpEnabled int    `orm:"totp_enabled"`
	}{}
	if err = db.Model("admin_user").Ctx(ctx).Where("username", "ops").Scan(&row); err != nil {
		t.Fatalf("read admin: %v", err)
	}
	if row.TotpEnabled != 0 || row.TotpSecret != "" {
		t.Fatalf("admin not disabled: %+v", row)
	}
}

func TestRunRejectsMissingAdmin(t *testing.T) {
	db := dbtest.Open(t)
	dbtest.ApplySchema(t, db, adminDDL)
	if err := run(context.Background(), db, options{Username: "nobody"}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing admin should fail")
	}
}

func TestRunWritesUTCUpdatedAt(t *testing.T) {
	db := dbtest.Open(t)
	dbtest.ApplySchema(t, db, adminDDL)
	ctx := context.Background()
	if _, err := db.Model("admin_user").Ctx(ctx).Data(g.Map{
		"tenant_id":     0,
		"username":      "ops",
		"password_hash": "x",
		"name":          "平台运营",
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	origLocal := time.Local
	time.Local = time.FixedZone("CST", 8*3600)
	t.Cleanup(func() { time.Local = origLocal })

	before := time.Now().UTC()
	if err := run(ctx, db, options{Username: "ops", Issuer: "测试", Generate: true}, &bytes.Buffer{}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	d := dialect.ForDB(db)
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?",
		d.Quote("updated_at"), d.Quote("admin_user"), d.Quote("username"))
	rows, err := db.GetAll(ctx, query, "ops")
	if err != nil || len(rows) != 1 {
		t.Fatalf("read updated_at: rows=%d err=%v", len(rows), err)
	}
	value := rows[0]["updated_at"]
	if value.IsNil() || value.IsEmpty() {
		t.Fatal("updated_at not written")
	}
	raw := strings.TrimSpace(value.String())
	stored, ok := value.Val().(time.Time)
	if !ok {
		stored = parseStoredTimestamp(raw)
	}
	if stored.IsZero() {
		t.Fatalf("updated_at cannot parse stored value %q", raw)
	}
	if diff := before.Sub(stored.UTC()); diff < -2*time.Minute || diff > 2*time.Minute {
		t.Fatalf("updated_at stored %s, UTC now %s (diff %s)", stored.UTC(), before, diff)
	}
}

func parseStoredTimestamp(raw string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
