package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"math/big"
	"os"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/cachex"
	tenantctx "recruit/server/internal/tenant"
)

// 验证码策略：5 分钟有效、60 秒内不可重发、连续失败 5 次锁定 10 分钟。
const (
	smsCodeTTL       = 5 * time.Minute
	smsCooldown      = 60 * time.Second
	smsMaxAttempts   = 5
	smsLockDuration  = 10 * time.Minute
	smsCodeExpiresIn = 300
	devSmsCode       = "123456"
)

// ErrInvalidSmsCode 表示验证码错误、过期或未发送。
var ErrInvalidSmsCode = errors.New("invalid sms code")

// tooManyError 表示触发频率限制，RetryAfter 单位为秒。
type tooManyError struct {
	RetryAfter int
}

func (e *tooManyError) Error() string { return "too many requests" }

func newTooMany(seconds int) *tooManyError { return &tooManyError{RetryAfter: seconds} }

// smsService 用 gcache 保存验证码、发送冷却与失败锁定。
// key 统一走 tenantctx.Key，天然带 t{tid}: 前缀，租户之间互不可见。
// 失败计数通过 cachex.Increment 原子递增，Redis 后端下多实例共享。
type smsService struct {
	cache *gcache.Cache
}

func newSmsService(cache *gcache.Cache) *smsService {
	return &smsService{cache: cache}
}

func smsCodeKey(ctx context.Context, scene, mobile string) string {
	return tenantctx.Key(ctx, "auth:sms:"+scene+":"+mobile)
}

func smsCooldownKey(ctx context.Context, scene, mobile string) string {
	return tenantctx.Key(ctx, "auth:sms:cooldown:"+scene+":"+mobile)
}

func smsAttemptsKey(ctx context.Context, scene, mobile string) string {
	return tenantctx.Key(ctx, "auth:sms:attempts:"+scene+":"+mobile)
}

func smsLockKey(ctx context.Context, scene, mobile string) string {
	return tenantctx.Key(ctx, "auth:sms:lock:"+scene+":"+mobile)
}

// devSmsEnabled 判断是否启用开发固定验证码。
// 环境变量优先，便于测试与临时联调；其次读 auth.devSmsCode 配置。
func devSmsEnabled(ctx context.Context) bool {
	if raw := os.Getenv("RECRUIT_AUTH_DEV_SMS_CODE"); raw != "" {
		if value, err := strconv.ParseBool(raw); err == nil {
			return value
		}
	}
	value, err := g.Cfg().Get(ctx, "auth.devSmsCode", false)
	if err != nil || value == nil || value.IsNil() {
		return false
	}
	return value.Bool()
}

// Send 生成并保存验证码，返回有效期秒数。
func (s *smsService) Send(ctx context.Context, mobile, scene string) (int, error) {
	if _, locked := s.locked(ctx, scene, mobile); locked {
		return 0, newTooMany(int(smsLockDuration.Seconds()))
	}

	// 原子租约占位：Redis 用单条 SET NX PX，内存用 SetIfNotExist，
	// 不会在两条命令之间留下无 TTL 的冷却 key。
	ok, err := cachex.Acquire(ctx, s.cache, smsCooldownKey(ctx, scene, mobile), smsCooldown)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, newTooMany(int(smsCooldown.Seconds()))
	}

	code := devSmsCode
	if !devSmsEnabled(ctx) {
		code, err = randomDigits(6)
		if err != nil {
			return 0, err
		}
	}
	if err = s.cache.Set(ctx, smsCodeKey(ctx, scene, mobile), code, smsCodeTTL); err != nil {
		return 0, err
	}
	// 新验证码重置失败计数，但保留锁定状态（锁定期间不允许发送）。
	s.cache.Remove(ctx, smsAttemptsKey(ctx, scene, mobile))

	if err = defaultSmsSender.Send(ctx, mobile, scene, code); err != nil {
		return 0, err
	}
	return smsCodeExpiresIn, nil
}

// Verify 校验验证码。成功后一次性失效；失败累计，达到阈值锁定 10 分钟。
func (s *smsService) Verify(ctx context.Context, mobile, scene, code string) error {
	if retryAfter, locked := s.locked(ctx, scene, mobile); locked {
		return newTooMany(retryAfter)
	}

	// 开发模式固定码可直接通过，便于本地与自动化测试。
	if devSmsEnabled(ctx) && subtle.ConstantTimeCompare([]byte(code), []byte(devSmsCode)) == 1 {
		s.cache.Remove(ctx, smsCodeKey(ctx, scene, mobile), smsAttemptsKey(ctx, scene, mobile))
		return nil
	}

	value, err := s.cache.Get(ctx, smsCodeKey(ctx, scene, mobile))
	if err != nil {
		return err
	}
	if value == nil || value.IsNil() || value.String() == "" {
		return ErrInvalidSmsCode
	}
	if subtle.ConstantTimeCompare([]byte(value.String()), []byte(code)) != 1 {
		return s.recordFailure(ctx, scene, mobile)
	}

	s.cache.Remove(ctx, smsCodeKey(ctx, scene, mobile), smsAttemptsKey(ctx, scene, mobile))
	return nil
}

func (s *smsService) locked(ctx context.Context, scene, mobile string) (int, bool) {
	value, err := s.cache.Get(ctx, smsLockKey(ctx, scene, mobile))
	if err != nil || value == nil || value.IsNil() {
		return 0, false
	}
	retry := value.Int()
	if retry <= 0 {
		retry = int(smsLockDuration.Seconds())
	}
	return retry, true
}

func (s *smsService) recordFailure(ctx context.Context, scene, mobile string) error {
	key := smsAttemptsKey(ctx, scene, mobile)
	attempts, err := cachex.Increment(ctx, s.cache, key, 1, smsCodeTTL)
	if err != nil {
		return err
	}

	if attempts >= smsMaxAttempts {
		seconds := int(smsLockDuration.Seconds())
		s.cache.Set(ctx, smsLockKey(ctx, scene, mobile), seconds, smsLockDuration)
		s.cache.Remove(ctx, key, smsCodeKey(ctx, scene, mobile))
		return newTooMany(seconds)
	}
	return ErrInvalidSmsCode
}

// SmsSender 是短信发送网关抽象。生产实现留 TODO，本期使用日志 Mock。
type SmsSender interface {
	Send(ctx context.Context, mobile, scene, code string) error
}

type logSmsSender struct{}

func (logSmsSender) Send(ctx context.Context, mobile, scene, code string) error {
	// TODO(T2+): 接入真实短信服务商，按租户配额与模板发送。
	if devSmsEnabled(ctx) {
		g.Log().Infof(ctx, "sms mock(dev): mobile=%s scene=%s code=%s", mobile, scene, code)
		return nil
	}
	// 非开发环境不回显验证码，仅记录已尝试下发。
	g.Log().Infof(ctx, "sms mock: mobile=%s scene=%s code sent", maskMobile(mobile), scene)
	return nil
}

var defaultSmsSender SmsSender = logSmsSender{}

// SetSmsSender 仅供测试替换短信网关。
func SetSmsSender(sender SmsSender) {
	if sender == nil {
		defaultSmsSender = logSmsSender{}
		return
	}
	defaultSmsSender = sender
}

func randomDigits(n int) (string, error) {
	max := big.NewInt(10)
	out := make([]byte, n)
	for i := range out {
		value, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = byte('0' + value.Int64())
	}
	return string(out), nil
}
