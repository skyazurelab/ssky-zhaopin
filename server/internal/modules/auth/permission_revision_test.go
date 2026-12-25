package auth

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	authapi "recruit/server/api/v1/auth"
	permissionrepo "recruit/server/internal/repository/permission"
	"recruit/server/internal/testkit/dbtest"
)

// TestAdminPermissionChangeRevokesOldToken 覆盖权限版本吊销：
// 角色权限变更后，旧 access token 立即 401，重新登录换发的新 token 正常。
func TestAdminPermissionChangeRevokesOldToken(t *testing.T) {
	base, db := setup(t)
	ctx := context.Background()
	permissionrepo.InvalidateCache(ctx)
	t.Cleanup(func() { permissionrepo.InvalidateCache(context.Background()) })

	roleID, err := db.Model("admin_role").Data(g.Map{
		"tenant_id":       1,
		"name":            "运营",
		"code":            "operator",
		"permission_json": `["job_post.read"]`,
		"status":          "enabled",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}
	if _, err = db.Model("admin_user").Data(g.Map{
		"tenant_id":     1,
		"username":      "operator",
		"password_hash": mustHash(t, "{{SECRET_perm9x2}}"),
		"name":          "运营",
		"role_id":       roleID,
		"status":        "active",
	}).Insert(); err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	response, env := request(t, base, "a", http.MethodPost, "/admin/v1/auth/login", "",
		map[string]string{"username": "operator", "password": "{{SECRET_perm9x2}}"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d env=%+v", response.StatusCode, env)
	}
	login := decodeData[authapi.LoginResult](t, env)

	response, _ = request(t, base, "a", http.MethodGet, "/admin/v1/auth/me", login.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("me before change status=%d", response.StatusCode)
	}

	if _, err = db.Exec(ctx,
		"UPDATE "+dbtest.Quote(db, "admin_role")+" SET "+dbtest.Quote(db, "permission_json")+" = ? WHERE "+dbtest.Quote(db, "id")+" = ?",
		`["job_post.read","job_post.audit"]`, roleID); err != nil {
		t.Fatalf("update role: %v", err)
	}
	permissionrepo.InvalidateCache(ctx)

	response, env = request(t, base, "a", http.MethodGet, "/admin/v1/auth/me", login.AccessToken, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old token status=%d env=%+v", response.StatusCode, env)
	}

	response, env = request(t, base, "a", http.MethodPost, "/admin/v1/auth/login", "",
		map[string]string{"username": "operator", "password": "{{SECRET_perm9x2}}"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("relogin status=%d env=%+v", response.StatusCode, env)
	}
	fresh := decodeData[authapi.LoginResult](t, env)
	response, _ = request(t, base, "a", http.MethodGet, "/admin/v1/auth/me", fresh.AccessToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("fresh token status=%d", response.StatusCode)
	}
}
