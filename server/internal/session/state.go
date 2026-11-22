// Package session 保存认证会话的共享状态：access token 吊销集合与登录态版本号。
//
// 状态必须独立于具体业务模块：Auth 中间件在全局生效，登出/改密写入点却在 auth 模块，
// 因此两者共用同一个 Store。Store 只依赖 gcache，后端由 cachex 在启动期决定：
// 单实例默认进程内，多实例配置 cache.driver=redis 后自动共享。
//
// 读方法返回 error 是刻意设计：共享缓存不可用时必须失败关闭，不能把“读不到版本”
// 解释成版本 0，否则 Redis 故障期间带 ver=0 的 token 会被误放行。
package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/cachex"
	tenantctx "recruit/server/internal/tenant"
)

// defaultVersionTTL 与 jwt.refreshTTL 默认值保持一致（30 天）。
const defaultVersionTTL = 30 * 24 * time.Hour

// ErrStateUnavailable 表示共享缓存读写失败。
// 调用方必须失败关闭：不能把读取失败解释成“未吊销 / 版本 0”。
var ErrStateUnavailable = errors.New("session: state unavailable")

func stateError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrStateUnavailable, err)
}

// Store 是会话状态存储。所有 key 都带租户前缀，避免跨租户串读。
type Store struct {
	cache      *gcache.Cache
	versionTTL time.Duration
}

// NewStore 创建使用指定 cache 的存储，主要供测试隔离使用。
func NewStore(cache *gcache.Cache) *Store {
	if cache == nil {
		cache = gcache.New()
	}
	return &Store{cache: cache, versionTTL: defaultVersionTTL}
}

var defaultStore = NewStore(cachex.Memory())

// Default 返回进程级默认存储。auth 模块与全局中间件必须使用同一实例。
func Default() *Store {
	return defaultStore
}

// SetDefaultStore 替换进程级默认存储，只能在启动期、开始处理请求前调用。
func SetDefaultStore(store *Store) {
	if store != nil {
		defaultStore = store
	}
}

// RevokeAccess 把 access token 的 jti 加入吊销集合，TTL 到 token 自然过期为止。
func (s *Store) RevokeAccess(ctx context.Context, jti string, expiresAt time.Time) error {
	if jti == "" {
		return nil
	}
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}
	return stateError(s.cache.Set(ctx, revokedKey(ctx, jti), 1, ttl))
}

// IsRevoked 判断 access token 的 jti 是否已吊销；读取失败返回 error。
func (s *Store) IsRevoked(ctx context.Context, jti string) (bool, error) {
	if jti == "" {
		return false, nil
	}
	value, err := s.cache.Get(ctx, revokedKey(ctx, jti))
	if err != nil {
		return false, stateError(err)
	}
	return value != nil && !value.IsNil(), nil
}

// Version 返回账号当前登录态版本；未设置时为 0，读取失败返回 error。
func (s *Store) Version(ctx context.Context, scope string, subject int64) (int, error) {
	value, err := s.cache.Get(ctx, versionKey(ctx, scope, subject))
	if err != nil {
		return 0, stateError(err)
	}
	if value == nil || value.IsNil() {
		return 0, nil
	}
	return value.Int(), nil
}

// BumpVersion 提升登录态版本，使改密/重置前的 access 与 refresh 全部失效。
// Redis 后端使用原子自增，多实例同时提升不会丢失版本号。
// 返回错误时调用方必须失败关闭，不能假装失效成功。
func (s *Store) BumpVersion(ctx context.Context, scope string, subject int64) (int, error) {
	next, err := cachex.Increment(ctx, s.cache, versionKey(ctx, scope, subject), 1, s.versionTTL)
	if err != nil {
		return 0, stateError(err)
	}
	return int(next), nil
}

// RefreshVersion 返回账号当前 refresh 世代；未设置时为 0，读取失败返回 error。
// refresh token 签发时记录世代，轮换时比对，改密只需递增世代即可批量失效旧 refresh。
func (s *Store) RefreshVersion(ctx context.Context, scope string, subject int64) (int, error) {
	value, err := s.cache.Get(ctx, refreshVersionKey(ctx, scope, subject))
	if err != nil {
		return 0, stateError(err)
	}
	if value == nil || value.IsNil() {
		return 0, nil
	}
	return value.Int(), nil
}

// BumpRefreshVersion 提升 refresh 世代，使该账号已签发的 refresh token 全部失效。
// access token 不受影响，符合“改密保持当前会话、下次刷新强制重新登录”的契约。
func (s *Store) BumpRefreshVersion(ctx context.Context, scope string, subject int64) (int, error) {
	next, err := cachex.Increment(ctx, s.cache, refreshVersionKey(ctx, scope, subject), 1, s.versionTTL)
	if err != nil {
		return 0, stateError(err)
	}
	return int(next), nil
}

// Clear 清空全部会话状态，只用于测试或单实例运维重置。
// 共享 Redis 下拒绝执行，避免 FLUSHDB 影响同库其他数据。
func (s *Store) Clear(ctx context.Context) error {
	return cachex.Clear(ctx, s.cache)
}

func revokedKey(ctx context.Context, jti string) string {
	return tenantctx.Key(ctx, "auth:revoked:"+jti)
}

func versionKey(ctx context.Context, scope string, subject int64) string {
	return tenantctx.Key(ctx, "auth:ver:"+scope+":"+strconv.FormatInt(subject, 10))
}

func refreshVersionKey(ctx context.Context, scope string, subject int64) string {
	return tenantctx.Key(ctx, "auth:rver:"+scope+":"+strconv.FormatInt(subject, 10))
}
