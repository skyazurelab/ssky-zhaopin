package auth

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/consts"
	"recruit/server/internal/secretbox"
	"recruit/server/internal/testkit/dbtest"
)

const tenantWechatDDL = `CREATE TABLE tenant_wechat (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL,
	channel TEXT NOT NULL,
	appid TEXT NOT NULL,
	appsecret_enc TEXT NOT NULL DEFAULT '',
	token TEXT NOT NULL DEFAULT '',
	aes_key_enc TEXT NOT NULL DEFAULT '',
	mch_id TEXT NOT NULL DEFAULT '',
	mch_key_enc TEXT NOT NULL DEFAULT '',
	cert_path TEXT NOT NULL DEFAULT '',
	template_ids_json TEXT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	open_platform_appid TEXT NOT NULL DEFAULT '',
	unionid_ready INTEGER NOT NULL DEFAULT 0,
	key_version INTEGER NOT NULL DEFAULT 1,
	verified_at DATETIME NULL,
	last_error TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

type captureWechatGateway struct {
	sessionCfg WechatConfig
	phoneCfg   WechatConfig
	openid     string
	mobile     string
}

func (g *captureWechatGateway) Code2Session(_ context.Context, cfg WechatConfig, _ string) (string, error) {
	g.sessionCfg = cfg
	return g.openid, nil
}

func (g *captureWechatGateway) Code2Phone(_ context.Context, cfg WechatConfig, _ string) (string, error) {
	g.phoneCfg = cfg
	return g.mobile, nil
}

func useCaptureGateway(t *testing.T, gateway *captureWechatGateway) {
	t.Helper()
	SetWechatGateway(gateway)
	t.Cleanup(func() { SetWechatGateway(nil) })
}

func TestWechatLiveUsesTenantCredentials(t *testing.T) {
	t.Setenv("RECRUIT_WECHAT_MODE", "live")
	gateway := &captureWechatGateway{openid: "openid-live", mobile: "13800000088"}
	useCaptureGateway(t, gateway)

	base, db := setup(t)
	dbtest.ApplySchema(t, db, tenantWechatDDL)

	encrypted, version, err := secretbox.Encrypt("tenant-secret")
	if err != nil {
		t.Fatalf("encrypt secret: %v", err)
	}
	if _, err = db.Model("tenant_wechat").Data(g.Map{
		"tenant_id":     1,
		"channel":       "mini",
		"appid":         "wx-mini-a",
		"appsecret_enc": encrypted,
		"key_version":   version,
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed tenant_wechat: %v", err)
	}

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "code-live", "phone_code": "phone-live"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wechat login status=%d env=%+v", response.StatusCode, env)
	}

	want := WechatConfig{AppID: "wx-mini-a", AppSecret: "tenant-secret"}
	if gateway.sessionCfg != want {
		t.Fatalf("session cfg = %+v, want %+v", gateway.sessionCfg, want)
	}
	if gateway.phoneCfg != want {
		t.Fatalf("phone cfg = %+v, want %+v", gateway.phoneCfg, want)
	}
}

func TestWechatLiveRejectsTenantWithoutConfig(t *testing.T) {
	t.Setenv("RECRUIT_WECHAT_MODE", "live")
	useCaptureGateway(t, &captureWechatGateway{openid: "openid-live"})

	base, db := setup(t)
	dbtest.ApplySchema(t, db, tenantWechatDDL)

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "code-live"})
	if response.StatusCode != http.StatusServiceUnavailable || env.Code != consts.CodeInternal {
		t.Fatalf("missing config status=%d code=%d msg=%s", response.StatusCode, env.Code, env.Msg)
	}
}

func TestWechatLiveRejectsInactiveTenantConfig(t *testing.T) {
	t.Setenv("RECRUIT_WECHAT_MODE", "live")
	useCaptureGateway(t, &captureWechatGateway{openid: "openid-live"})

	base, db := setup(t)
	dbtest.ApplySchema(t, db, tenantWechatDDL)
	if _, err := db.Model("tenant_wechat").Data(g.Map{
		"tenant_id":     1,
		"channel":       "mini",
		"appid":         "wx-mini-pending",
		"appsecret_enc": "x",
		"key_version":   secretbox.CurrentVersion,
		"status":        "pending",
	}).Insert(); err != nil {
		t.Fatalf("seed tenant_wechat: %v", err)
	}

	response, env := request(t, base, "a", http.MethodPost, "/api/v1/auth/wechat-login", "",
		map[string]string{"code": "code-live"})
	if response.StatusCode != http.StatusServiceUnavailable || env.Code != consts.CodeInternal {
		t.Fatalf("inactive config status=%d code=%d msg=%s", response.StatusCode, env.Code, env.Msg)
	}
}
