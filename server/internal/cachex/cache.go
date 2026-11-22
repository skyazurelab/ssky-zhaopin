// Package cachex 选择认证与会话共享状态的缓存后端。
//
// 单实例默认使用进程内 gcache；多实例部署把 cache.driver 设为 redis，
// 验证码、失败计数、refresh token、jti 吊销和登录态版本即可跨实例共享。
// 后端只在启动期构造一次，运行期只做查找，避免每次请求读配置。
package cachex

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
)

const (
	// DriverMemory 是进程内缓存，默认值，适合单实例与测试。
	DriverMemory = "memory"
	// DriverRedis 是共享缓存，多实例部署必须使用。
	DriverRedis = "redis"
)

// ErrUnsafeClear 表示拒绝对共享 Redis 执行清空。
// gcache 的 Redis 适配器 Clear 会执行 FLUSHDB，可能清掉同库其他系统的数据。
var ErrUnsafeClear = errors.New("cachex: refusing to clear shared redis cache")

type backend struct {
	driver string
	redis  *gredis.Redis
}

var (
	mu       sync.RWMutex
	backends = make(map[*gcache.Cache]backend)
	shared   *gcache.Cache
	incrMu   sync.Mutex
)

// Shared 返回进程级共享缓存，首次调用时按 cache.driver 构造。
// 未知驱动直接 panic，让配置错误在启动期暴露，而不是静默退化为单实例。
func Shared(ctx context.Context) *gcache.Cache {
	mu.RLock()
	current := shared
	mu.RUnlock()
	if current != nil {
		return current
	}

	driver := DriverMemory
	if value, err := g.Cfg().Get(ctx, "cache.driver", DriverMemory); err == nil && value != nil && !value.IsNil() {
		if configured := value.String(); configured != "" {
			driver = configured
		}
	}

	var cache *gcache.Cache
	switch driver {
	case DriverMemory:
		cache = gcache.New()
	case DriverRedis:
		cache = NewRedis(g.Redis())
	default:
		panic("cachex: unsupported cache.driver " + driver + ", want memory or redis")
	}

	mu.Lock()
	if shared == nil {
		if driver == DriverMemory {
			backends[cache] = backend{driver: DriverMemory}
		}
		shared = cache
	}
	result := shared
	mu.Unlock()
	return result
}

// NewRedis 包装指定 Redis 客户端并登记为共享后端，供多实例与测试使用。
func NewRedis(redis *gredis.Redis) *gcache.Cache {
	cache := gcache.NewWithAdapter(gcache.NewAdapterRedis(redis))
	mu.Lock()
	backends[cache] = backend{driver: DriverRedis, redis: redis}
	mu.Unlock()
	return cache
}

// Memory 返回新的进程内缓存，主要供测试隔离使用。
func Memory() *gcache.Cache {
	cache := gcache.New()
	mu.Lock()
	backends[cache] = backend{driver: DriverMemory}
	mu.Unlock()
	return cache
}

// DriverOf 返回缓存后端类型；未登记的缓存按 memory 处理。
func DriverOf(cache *gcache.Cache) string {
	if cache == nil {
		return DriverMemory
	}
	mu.RLock()
	item, ok := backends[cache]
	mu.RUnlock()
	if !ok {
		return DriverMemory
	}
	return item.driver
}

// Clear 清空缓存。共享 Redis 明确拒绝，避免误发 FLUSHDB。
func Clear(ctx context.Context, cache *gcache.Cache) error {
	if cache == nil {
		return nil
	}
	if DriverOf(cache) == DriverRedis {
		return ErrUnsafeClear
	}
	return cache.Clear(ctx)
}

// Ping 检查后端连通性。内存后端恒为可用；Redis 后端执行一次 PING。
func Ping(ctx context.Context, cache *gcache.Cache) error {
	if cache == nil {
		return errors.New("cachex: nil cache")
	}
	item, ok := lookup(cache)
	if !ok || item.redis == nil {
		return nil
	}
	_, err := item.redis.Do(ctx, "PING")
	return err
}

// Acquire 尝试获取一个带 TTL 的租约。Redis 后端用单条 SET NX PX，
// 避免 SETNX + PEXPIRE 两步之间崩溃留下无 TTL 的 key；内存后端用 SetIfNotExist。
// 返回 true 表示本次抢到租约；false 表示已被占用。
func Acquire(ctx context.Context, cache *gcache.Cache, key string, ttl time.Duration) (bool, error) {
	if cache == nil {
		return false, errors.New("cachex: nil cache")
	}
	if key == "" {
		return false, errors.New("cachex: empty acquire key")
	}
	if ttl <= 0 {
		return false, errors.New("cachex: acquire requires positive ttl")
	}
	if item, ok := lookup(cache); ok && item.redis != nil {
		result, err := item.redis.Do(ctx, "SET", key, 1, "NX", "PX", ttl.Milliseconds())
		if err != nil {
			return false, err
		}
		if result == nil || result.IsNil() {
			return false, nil
		}
		return strings.EqualFold(strings.TrimSpace(result.String()), "OK"), nil
	}
	return cache.SetIfNotExist(ctx, key, 1, ttl)
}

// Increment 原子递增整数计数器，并在每次调用时刷新 TTL。
//
// Redis 后端使用 INCRBY + PEXPIRE，多实例并发不会丢计数；
// 进程内后端使用包级互斥锁保护 Get+Set 的读改写。
func Increment(ctx context.Context, cache *gcache.Cache, key string, delta int64, ttl time.Duration) (int64, error) {
	if cache == nil {
		return 0, errors.New("cachex: nil cache")
	}

	if item, ok := lookup(cache); ok && item.redis != nil {
		next, err := item.redis.IncrBy(ctx, key, delta)
		if err != nil {
			return 0, err
		}
		if ttl > 0 {
			if _, err = item.redis.PExpire(ctx, key, ttl.Milliseconds()); err != nil {
				return next, err
			}
		}
		return next, nil
	}

	incrMu.Lock()
	defer incrMu.Unlock()

	var current int64
	if value, err := cache.Get(ctx, key); err == nil && value != nil && !value.IsNil() {
		current = value.Int64()
	}
	next := current + delta
	if err := cache.Set(ctx, key, next, ttl); err != nil {
		return 0, err
	}
	return next, nil
}

func lookup(cache *gcache.Cache) (backend, bool) {
	mu.RLock()
	defer mu.RUnlock()
	item, ok := backends[cache]
	return item, ok
}
