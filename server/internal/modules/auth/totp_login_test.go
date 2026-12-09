package auth

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/consts"
	"recruit/server/internal/totp"
)

const totpTestPassword = "OpsPass123"

func seedPlatformAdmin(t *testing.T, db gdb.DB, username string, secret string, enabled int) int64 {
	t.Helper()
	data := g.Map{
		"tenant_id":      0,
		"username":       username,
		"password_hash":  mustHash(t, totpTestPassword),
		"name":           "平台运营",
		"status":         "active",
		"totp_secret":    secret,
		"totp_enabled":   enabled,
		"totp_last_step": 0,
	}
	id, err := db.Model("admin_user").Data(data).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed platform admin: %v", err)
	}
	return id
}

func platformLogin(t *testing.T, base, username, code string) (*http.Response, envelope) {
	t.Helper()
	body := map[string]string{"username": username, "password": totpTestPassword}
	if code != "" {
		body["totp_code"] = code
	}
	return request(t, base, "a", http.MethodPost, "/platform/v1/auth/login", "", body)
}

func responseData(t *testing.T, env envelope) map[string]any {
	t.Helper()
	if len(env.Data) == 0 {
		return nil
	}
	var data map[string]any
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode response data: %v", err)
	}
	return data
}

func wrongTOTP(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.Code(secret, time.Now())
	if err != nil {
		t.Fatalf("build totp code: %v", err)
	}
	if code[0] == '9' {
		return "0" + code[1:]
	}
	return "9" + code[1:]
}

func TestPlatformLoginTOTPEnforced(t *testing.T) {
	base, db := setup(t)
	secret, err := totp.GenerateSecret()
	if err != nil {
		t.Fatalf("generate secret: %v", err)
	}
	seedPlatformAdmin(t, db, "ops-totp", secret, 1)

	response, env := platformLogin(t, base, "ops-totp", "")
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("missing code status=%d code=%d msg=%s", response.StatusCode, env.Code, env.Msg)
	}
	if data := responseData(t, env); data["totp_required"] != true {
		t.Fatalf("missing code data = %v, want totp_required", data)
	}

	response, env = platformLogin(t, base, "ops-totp", wrongTOTP(t, secret))
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong code status=%d env=%+v", response.StatusCode, env)
	}

	code, err := totp.Code(secret, time.Now())
	if err != nil {
		t.Fatalf("code: %v", err)
	}
	response, env = platformLogin(t, base, "ops-totp", code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("correct code status=%d env=%+v", response.StatusCode, env)
	}

	// 同一时间步重放必须被拒绝。
	response, env = platformLogin(t, base, "ops-totp", code)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay status=%d env=%+v", response.StatusCode, env)
	}

	// 下一个时间步可以继续登录。
	next, err := totp.Code(secret, time.Now().Add(totp.Period*time.Second))
	if err != nil {
		t.Fatalf("next code: %v", err)
	}
	response, env = platformLogin(t, base, "ops-totp", next)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("next step status=%d env=%+v", response.StatusCode, env)
	}
}

func TestPlatformLoginWithoutTOTPStillAllowedByDefault(t *testing.T) {
	base, db := setup(t)
	seedPlatformAdmin(t, db, "ops-plain", "", 0)

	response, env := platformLogin(t, base, "ops-plain", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unenrolled login status=%d env=%+v", response.StatusCode, env)
	}
}

func TestPlatformLoginRequiresEnrollmentWhenConfigured(t *testing.T) {
	t.Setenv("RECRUIT_AUTH_REQUIRE_PLATFORM_TOTP", "true")
	base, db := setup(t)
	seedPlatformAdmin(t, db, "ops-must", "", 0)

	response, env := platformLogin(t, base, "ops-must", "")
	if response.StatusCode != http.StatusUnauthorized || env.Code != consts.CodeUnauthorized {
		t.Fatalf("unenrolled enforced status=%d code=%d", response.StatusCode, env.Code)
	}
	if data := responseData(t, env); data["totp_enrollment_required"] != true {
		t.Fatalf("enrollment data = %v, want totp_enrollment_required", data)
	}
}
