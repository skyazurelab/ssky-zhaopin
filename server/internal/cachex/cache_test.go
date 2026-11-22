package cachex_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

func TestMemoryDriverAndClear(t *testing.T) {
	cache := cachex.Memory()
	if got := cachex.DriverOf(cache); got != cachex.DriverMemory {
		t.Fatalf("driver = %s, want memory", got)
	}
	ctx := context.Background()
	if err := cache.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := cachex.Clear(ctx, cache); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if value, err := cache.Get(ctx, "k"); err != nil || (value != nil && !value.IsNil()) {
		t.Fatalf("value after clear = %v, err = %v", value, err)
	}
}

func TestUnknownCacheIsTreatedAsMemory(t *testing.T) {
	if got := cachex.DriverOf(gcache.New()); got != cachex.DriverMemory {
		t.Fatalf("driver = %s, want memory", got)
	}
}

func TestIncrementIsMonotonicUnderConcurrency(t *testing.T) {
	cache := cachex.Memory()
	ctx := context.Background()

	const workers = 50
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			if _, err := cachex.Increment(ctx, cache, "counter", 1, time.Minute); err != nil {
				t.Errorf("increment: %v", err)
			}
		}()
	}
	wg.Wait()

	value, err := cache.Get(ctx, "counter")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value.Int() != workers {
		t.Fatalf("counter = %d, want %d", value.Int(), workers)
	}
}

// TestRedisBackendSharesStateAcrossWrappers 用 miniredis 验证真实 Redis 分支：
// 两个 gcache 包装共享同一 Redis 时，计数器、吊销与版本立即互相可见。
func TestRedisBackendSharesStateAcrossWrappers(t *testing.T) {
	server := miniredis.RunT(t)
	redis, err := gredis.New(&gredis.Config{Address: server.Addr()})
	if err != nil {
		t.Fatalf("new redis client: %v", err)
	}
	first := cachex.NewRedis(redis)
	second := cachex.NewRedis(redis)
	if cachex.DriverOf(first) != cachex.DriverRedis {
		t.Fatalf("driver = %s, want redis", cachex.DriverOf(first))
	}

	ctx := tenantctx.With(context.Background(), tenantctx.Info{ID: 1, Code: "a", Status: consts.TenantStatusActive})
	if value, err := cachex.Increment(ctx, first, "counter", 1, time.Minute); err != nil || value != 1 {
		t.Fatalf("first increment = %d, err = %v", value, err)
	}
	if value, err := cachex.Increment(ctx, second, "counter", 1, time.Minute); err != nil || value != 2 {
		t.Fatalf("second increment = %d, err = %v", value, err)
	}

	writer := session.NewStore(first)
	reader := session.NewStore(second)
	if err = writer.RevokeAccess(ctx, "jti-redis", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	revoked, err := reader.IsRevoked(ctx, "jti-redis")
	if err != nil || !revoked {
		t.Fatalf("revocation must be shared through redis, revoked=%v err=%v", revoked, err)
	}
	if _, err = writer.BumpVersion(ctx, consts.ScopeApp, 5); err != nil {
		t.Fatalf("bump version: %v", err)
	}
	if got, err := reader.Version(ctx, consts.ScopeApp, 5); err != nil || got != 1 {
		t.Fatalf("shared version = %d, err = %v, want 1", got, err)
	}
	if _, err = writer.BumpRefreshVersion(ctx, consts.ScopeApp, 5); err != nil {
		t.Fatalf("bump refresh version: %v", err)
	}
	if got, err := reader.RefreshVersion(ctx, consts.ScopeApp, 5); err != nil || got != 1 {
		t.Fatalf("shared refresh version = %d, err = %v, want 1", got, err)
	}

	if err = cachex.Ping(ctx, first); err != nil {
		t.Fatalf("ping healthy redis: %v", err)
	}
	if err = cachex.Clear(ctx, first); !errors.Is(err, cachex.ErrUnsafeClear) {
		t.Fatalf("clear redis err = %v, want ErrUnsafeClear", err)
	}

	server.SetError("LOADING Redis is loading the dataset in memory")
	if err = cachex.Ping(ctx, first); err == nil {
		t.Fatal("ping must surface redis errors")
	}
	if err = cachex.Ping(ctx, cachex.Memory()); err != nil {
		t.Fatalf("memory ping should always succeed: %v", err)
	}
}

// TestAcquireIsAtomicAcrossWrappers 锁定冷却租约语义：同一 Redis 上两个实例
// 只能有一个抢到租约；TTL 到期后可以再次获取。
func TestAcquireIsAtomicAcrossWrappers(t *testing.T) {
	server := miniredis.RunT(t)
	redis, err := gredis.New(&gredis.Config{Address: server.Addr()})
	if err != nil {
		t.Fatalf("new redis client: %v", err)
	}
	first := cachex.NewRedis(redis)
	second := cachex.NewRedis(redis)
	ctx := context.Background()

	ok, err := cachex.Acquire(ctx, first, "auth:sms:cooldown", 2*time.Second)
	if err != nil || !ok {
		t.Fatalf("first acquire = %v, err = %v, want true", ok, err)
	}
	ok, err = cachex.Acquire(ctx, second, "auth:sms:cooldown", 2*time.Second)
	if err != nil || ok {
		t.Fatalf("second acquire = %v, err = %v, want false", ok, err)
	}

	server.FastForward(3 * time.Second)
	ok, err = cachex.Acquire(ctx, second, "auth:sms:cooldown", 2*time.Second)
	if err != nil || !ok {
		t.Fatalf("acquire after expiry = %v, err = %v, want true", ok, err)
	}
}

func TestSharedDefaultsToMemorySingleton(t *testing.T) {
	ctx := context.Background()
	first := cachex.Shared(ctx)
	second := cachex.Shared(ctx)
	if first != second {
		t.Fatal("Shared must return the same cache instance")
	}
	if got := cachex.DriverOf(first); got != cachex.DriverMemory {
		t.Fatalf("driver = %s, want memory", got)
	}
}
