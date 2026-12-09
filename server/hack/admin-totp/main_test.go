package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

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
