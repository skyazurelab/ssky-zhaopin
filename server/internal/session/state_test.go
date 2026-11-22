package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"

	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

func tenantCtx(id int64) context.Context {
	return tenantctx.With(context.Background(), tenantctx.Info{ID: id, Code: "t", Status: consts.TenantStatusActive})
}

func TestAccessRevocationIsTenantScoped(t *testing.T) {
	store := session.NewStore(nil)
	ctxA := tenantCtx(1)
	ctxB := tenantCtx(2)

	if err := store.RevokeAccess(ctxA, "jti-1", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	revoked, err := store.IsRevoked(ctxA, "jti-1")
	if err != nil || !revoked {
		t.Fatalf("jti should be revoked in tenant A, revoked=%v err=%v", revoked, err)
	}
	revoked, err = store.IsRevoked(ctxB, "jti-1")
	if err != nil || revoked {
		t.Fatalf("same jti must remain valid in tenant B, revoked=%v err=%v", revoked, err)
	}
	revoked, err = store.IsRevoked(ctxA, "jti-2")
	if err != nil || revoked {
		t.Fatalf("unknown jti should not be revoked, revoked=%v err=%v", revoked, err)
	}
}

func TestRevocationSkipsExpiredToken(t *testing.T) {
	store := session.NewStore(nil)
	ctx := tenantCtx(1)
	if err := store.RevokeAccess(ctx, "expired", time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("revoke expired: %v", err)
	}
	revoked, err := store.IsRevoked(ctx, "expired")
	if err != nil || revoked {
		t.Fatalf("expired token does not need a revocation entry, revoked=%v err=%v", revoked, err)
	}
}

func TestVersionBumpIsMonotonicAndTenantScoped(t *testing.T) {
	store := session.NewStore(nil)
	ctxA := tenantCtx(1)
	ctxB := tenantCtx(2)

	if got, err := store.Version(ctxA, consts.ScopeApp, 7); err != nil || got != 0 {
		t.Fatalf("initial version = %d, err = %v, want 0", got, err)
	}
	if got, err := store.BumpVersion(ctxA, consts.ScopeApp, 7); err != nil || got != 1 {
		t.Fatalf("first bump = %d, err = %v, want 1", got, err)
	}
	if got, err := store.BumpVersion(ctxA, consts.ScopeApp, 7); err != nil || got != 2 {
		t.Fatalf("second bump = %d, err = %v, want 2", got, err)
	}
	if got, err := store.Version(ctxA, consts.ScopeApp, 7); err != nil || got != 2 {
		t.Fatalf("version after bumps = %d, err = %v, want 2", got, err)
	}
	if got, err := store.Version(ctxB, consts.ScopeApp, 7); err != nil || got != 0 {
		t.Fatalf("tenant B version = %d, err = %v, want 0", got, err)
	}
	if got, err := store.Version(ctxA, consts.ScopeAdmin, 7); err != nil || got != 0 {
		t.Fatalf("different scope version = %d, err = %v, want 0", got, err)
	}
}

func TestClearResetsState(t *testing.T) {
	store := session.NewStore(nil)
	ctx := tenantCtx(1)
	if err := store.RevokeAccess(ctx, "jti", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := store.BumpVersion(ctx, consts.ScopeApp, 1); err != nil {
		t.Fatalf("bump: %v", err)
	}

	if err := store.Clear(ctx); err != nil {
		t.Fatalf("clear: %v", err)
	}
	revoked, err := store.IsRevoked(ctx, "jti")
	if err != nil || revoked {
		t.Fatalf("revocation should be cleared, revoked=%v err=%v", revoked, err)
	}
	if got, err := store.Version(ctx, consts.ScopeApp, 1); err != nil || got != 0 {
		t.Fatalf("version after clear = %d, err = %v, want 0", got, err)
	}
}

func TestStoresSharingCacheSeeRevocationAndVersions(t *testing.T) {
	shared := cachex.Memory()
	writer := session.NewStore(shared)
	reader := session.NewStore(shared)
	ctx := tenantCtx(1)

	if err := writer.RevokeAccess(ctx, "jti-shared", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	revoked, err := reader.IsRevoked(ctx, "jti-shared")
	if err != nil || !revoked {
		t.Fatalf("revocation must be visible through another store, revoked=%v err=%v", revoked, err)
	}

	if got, err := writer.BumpVersion(ctx, consts.ScopeApp, 9); err != nil || got != 1 {
		t.Fatalf("bump = %d, err = %v, want 1", got, err)
	}
	if got, err := reader.Version(ctx, consts.ScopeApp, 9); err != nil || got != 1 {
		t.Fatalf("shared version = %d, err = %v, want 1", got, err)
	}

	if got, err := writer.BumpRefreshVersion(ctx, consts.ScopeApp, 9); err != nil || got != 1 {
		t.Fatalf("refresh bump = %d, err = %v, want 1", got, err)
	}
	if got, err := reader.RefreshVersion(ctx, consts.ScopeApp, 9); err != nil || got != 1 {
		t.Fatalf("shared refresh version = %d, err = %v, want 1", got, err)
	}
}

// TestStoreReportsBackendFailure 锁定故障语义：Redis 不可用时读方法必须返回 error，
// 不能把“读不到”当成版本 0 或未吊销。
func TestStoreReportsBackendFailure(t *testing.T) {
	server := miniredis.RunT(t)
	redis, err := gredis.New(&gredis.Config{
		Address:      server.Addr(),
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("new redis client: %v", err)
	}
	store := session.NewStore(cachex.NewRedis(redis))
	ctx := tenantCtx(1)
	if _, err = store.BumpVersion(ctx, consts.ScopeApp, 3); err != nil {
		t.Fatalf("seed version: %v", err)
	}

	server.SetError("LOADING Redis is loading the dataset in memory")

	if _, err = store.Version(ctx, consts.ScopeApp, 3); !errors.Is(err, session.ErrStateUnavailable) {
		t.Fatalf("Version error = %v, want ErrStateUnavailable", err)
	}
	if _, err = store.RefreshVersion(ctx, consts.ScopeApp, 3); !errors.Is(err, session.ErrStateUnavailable) {
		t.Fatalf("RefreshVersion error = %v, want ErrStateUnavailable", err)
	}
	if _, err = store.IsRevoked(ctx, "jti"); !errors.Is(err, session.ErrStateUnavailable) {
		t.Fatalf("IsRevoked error = %v, want ErrStateUnavailable", err)
	}
	if err = store.RevokeAccess(ctx, "jti", time.Now().Add(time.Hour)); !errors.Is(err, session.ErrStateUnavailable) {
		t.Fatalf("RevokeAccess error = %v, want ErrStateUnavailable", err)
	}
	if _, err = store.BumpRefreshVersion(ctx, consts.ScopeApp, 3); !errors.Is(err, session.ErrStateUnavailable) {
		t.Fatalf("BumpRefreshVersion error = %v, want ErrStateUnavailable", err)
	}
}
