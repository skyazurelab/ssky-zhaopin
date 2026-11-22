package auth

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/cachex"
	tenantctx "recruit/server/internal/tenant"
)

// 登录失败策略：连续失败 5 次锁定 10 分钟。
const (
	loginMaxFailures = 5
	loginLock        = 10 * time.Minute
	loginFailTTL     = 10 * time.Minute
)

// loginThrottle 记录各端账号的密码/验证码登录失败次数。
//
// gcache 负责存储；计数通过 cachex.Increment 原子递增，Redis 后端下多实例共享。
// key 带 t{tid}: 前缀，同一手机号在不同租户的失败计数互不影响。
type loginThrottle struct {
	cache *gcache.Cache
}

func newLoginThrottle(cache *gcache.Cache) *loginThrottle {
	return &loginThrottle{cache: cache}
}

func (t *loginThrottle) failKey(ctx context.Context, surface, account string) string {
	return tenantctx.Key(ctx, "auth:fail:"+surface+":"+account)
}

func (t *loginThrottle) lockKey(ctx context.Context, surface, account string) string {
	return tenantctx.Key(ctx, "auth:lock:"+surface+":"+account)
}

func normalizeAccount(account string) string {
	return strings.ToLower(strings.TrimSpace(account))
}

// Locked 返回剩余锁定秒数；未锁定时 ok=false。
func (t *loginThrottle) Locked(ctx context.Context, surface, account string) (int, bool) {
	value, err := t.cache.Get(ctx, t.lockKey(ctx, surface, normalizeAccount(account)))
	if err != nil || value == nil || value.IsNil() {
		return 0, false
	}
	seconds := value.Int()
	if seconds <= 0 {
		seconds = int(loginLock.Seconds())
	}
	return seconds, true
}

// Fail 记录一次失败。达到阈值时返回 locked=true 与剩余秒数。
func (t *loginThrottle) Fail(ctx context.Context, surface, account string) (int, bool) {
	account = normalizeAccount(account)

	key := t.failKey(ctx, surface, account)
	failures, err := cachex.Increment(ctx, t.cache, key, 1, loginFailTTL)
	if err != nil {
		// 计数失败不应阻断登录，但必须留痕，便于发现共享缓存异常。
		g.Log().Warningf(ctx, "login failure counter unavailable surface=%s: %v", surface, err)
		return 0, false
	}

	if failures >= loginMaxFailures {
		seconds := int(loginLock.Seconds())
		t.cache.Set(ctx, t.lockKey(ctx, surface, account), seconds, loginLock)
		t.cache.Remove(ctx, key)
		return seconds, true
	}
	return 0, false
}

// Reset 在登录成功后清空失败计数与锁定。
func (t *loginThrottle) Reset(ctx context.Context, surface, account string) {
	account = normalizeAccount(account)
	t.cache.Remove(ctx, t.failKey(ctx, surface, account), t.lockKey(ctx, surface, account))
}

// setRetryAfter 把 retry_after 写入响应头，便于客户端退避。
func setRetryAfter(header http.Header, seconds int) {
	if seconds <= 0 {
		seconds = 1
	}
	header.Set("Retry-After", strconv.Itoa(seconds))
}
