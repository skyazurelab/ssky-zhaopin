package auth

import (
	"context"
	"errors"
	"testing"

	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

// TestRefreshGenerationRejectsOldTokens 锁定改密语义：
// 递增 refresh 世代后旧 token 立即失效，但新登录签发的 token 不受影响。
func TestRefreshGenerationRejectsOldTokens(t *testing.T) {
	t.Setenv("RECRUIT_JWT_SECRET", "{{SECRET_r9k4m2p7}}generation")
	ctx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "a", Status: consts.TenantStatusActive})

	cache := cachex.Memory()
	store := newTokenStore(cache, session.NewStore(cache))

	first, err := store.IssuePair(ctx, consts.ScopeApp, 42, 0, 0)
	if err != nil {
		t.Fatalf("issue first: %v", err)
	}
	if err = store.RevokeSubjectRefresh(ctx, consts.ScopeApp, 42); err != nil {
		t.Fatalf("revoke subject refresh: %v", err)
	}
	if _, err = store.Rotate(ctx, first.Refresh, consts.ScopeApp); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("old refresh rotate err = %v, want ErrInvalidRefreshToken", err)
	}

	fresh, err := store.IssuePair(ctx, consts.ScopeApp, 42, 0, 0)
	if err != nil {
		t.Fatalf("issue fresh: %v", err)
	}
	if _, err = store.Rotate(ctx, fresh.Refresh, consts.ScopeApp); err != nil {
		t.Fatalf("fresh refresh rotate: %v", err)
	}
}
