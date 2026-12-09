package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/internal/authn"
	"recruit/server/internal/session"
	tenantctx "recruit/server/internal/tenant"
)

// 默认有效期，与 config.yaml 的 jwt.accessTTL / jwt.refreshTTL 对应。
const (
	defaultAccessTTL  = 2 * time.Hour
	defaultRefreshTTL = 30 * 24 * time.Hour
	refreshTokenBytes = 32
)

// ErrInvalidRefreshToken 表示 refresh token 不存在、已使用或与租户/端不符。
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// refreshPayload 是 refresh token 在 gcache 中的载荷。
// refresh token 本身是不透明随机串，不含可解密信息，服务端以哈希为 key 查找。
type refreshPayload struct {
	TenantID int64  `json:"tid"`
	Scope    string `json:"scope"`
	Subject  int64  `json:"sub"`
	Ver      int    `json:"ver"`
	// RVer 是签发时的 refresh 世代。改密只需递增世代即可让旧 token 全部失效，
	// 不必扫描并删除全部 refresh key（Redis 下 KEYS 代价极高）。
	RVer int `json:"rver"`
	// 以下字段仅代登录只读会话使用：刷新时必须沿用同样的只读声明，
	// 且总时长受 Deadline（Unix 秒）限制，刷新不会延长会话。
	ActBy    int64  `json:"act_by,omitempty"`
	Imp      string `json:"imp,omitempty"`
	Readonly bool   `json:"readonly,omitempty"`
	Deadline int64  `json:"deadline,omitempty"`
}

// issuedTokens 是一次签发的结果。
type issuedTokens struct {
	Access    string
	Refresh   string
	ExpiresIn int
	JTI       string
	ExpiresAt time.Time
}

// tokenStore 负责 access 签发、refresh 一次性轮换。
// jti 吊销与登录态版本号放在 session.Store，供全局中间件共享。
type tokenStore struct {
	cache *gcache.Cache
	state *session.Store
}

func newTokenStore(cache *gcache.Cache, state *session.Store) *tokenStore {
	if state == nil {
		state = session.Default()
	}
	return &tokenStore{cache: cache, state: state}
}

func accessTTL(ctx context.Context) time.Duration {
	value, err := g.Cfg().Get(ctx, "jwt.accessTTL", defaultAccessTTL.String())
	if err != nil || value == nil || value.IsNil() {
		return defaultAccessTTL
	}
	if ttl := value.Duration(); ttl > 0 {
		return ttl
	}
	return defaultAccessTTL
}

func refreshTTL(ctx context.Context) time.Duration {
	value, err := g.Cfg().Get(ctx, "jwt.refreshTTL", defaultRefreshTTL.String())
	if err != nil || value == nil || value.IsNil() {
		return defaultRefreshTTL
	}
	if ttl := value.Duration(); ttl > 0 {
		return ttl
	}
	return defaultRefreshTTL
}

// IssuePair 同时签发 access token 与 refresh token。
func (s *tokenStore) IssuePair(ctx context.Context, scope string, subject int64, ver int, permVer int64) (*issuedTokens, error) {
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return nil, errors.New("tenant context missing")
	}
	ttl := accessTTL(ctx)
	expiresAt := time.Now().Add(ttl)
	jti, err := randomHex(16)
	if err != nil {
		return nil, err
	}

	claims := authn.NewClaimsWithPermissions(tenantID, strconv.FormatInt(subject, 10), scope, jti, ver, permVer, expiresAt)
	access, err := authn.Issue(claims, authn.Secret(ctx))
	if err != nil {
		return nil, err
	}

	refresh, err := randomToken(refreshTokenBytes)
	if err != nil {
		return nil, err
	}
	rver, err := s.state.RefreshVersion(ctx, scope, subject)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(refreshPayload{
		TenantID: tenantID,
		Scope:    scope,
		Subject:  subject,
		Ver:      ver,
		RVer:     rver,
	})
	if err != nil {
		return nil, err
	}
	if err = s.cache.Set(ctx, refreshKey(ctx, refresh), payload, refreshTTL(ctx)); err != nil {
		return nil, fmt.Errorf("%w: store refresh token: %v", session.ErrStateUnavailable, err)
	}

	return &issuedTokens{
		Access:    access,
		Refresh:   refresh,
		ExpiresIn: int(ttl.Seconds()),
		JTI:       jti,
		ExpiresAt: expiresAt,
	}, nil
}

// IssueImpersonation 签发代登录只读会话的 access + refresh token。
// refresh 只允许在 deadline 前轮换，且每次签发的 access 不超过剩余时长，
// 因此刷新能让标签页重载后继续使用，但不会把只读会话变成长期凭证。
func (s *tokenStore) IssueImpersonation(ctx context.Context, scope string, subject int64, ver int, permVer int64, actBy int64, imp string, deadline time.Time) (*issuedTokens, error) {
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return nil, errors.New("tenant context missing")
	}
	ttl := accessTTL(ctx)
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, ErrInvalidRefreshToken
	}
	if remaining < ttl {
		ttl = remaining
	}
	expiresAt := time.Now().Add(ttl)
	jti, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	claims := authn.NewClaimsWithImpersonation(tenantID, strconv.FormatInt(subject, 10), scope, jti, ver, permVer, expiresAt, actBy, imp, true)
	access, err := authn.Issue(claims, authn.Secret(ctx))
	if err != nil {
		return nil, err
	}

	refresh, err := randomToken(refreshTokenBytes)
	if err != nil {
		return nil, err
	}
	rver, err := s.state.RefreshVersion(ctx, scope, subject)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(refreshPayload{
		TenantID: tenantID,
		Scope:    scope,
		Subject:  subject,
		Ver:      ver,
		RVer:     rver,
		ActBy:    actBy,
		Imp:      imp,
		Readonly: true,
		Deadline: deadline.Unix(),
	})
	if err != nil {
		return nil, err
	}
	if err = s.cache.Set(ctx, refreshKey(ctx, refresh), payload, remaining); err != nil {
		return nil, fmt.Errorf("%w: store refresh token: %v", session.ErrStateUnavailable, err)
	}
	return &issuedTokens{
		Access:    access,
		Refresh:   refresh,
		ExpiresIn: int(ttl.Seconds()),
		JTI:       jti,
		ExpiresAt: expiresAt,
	}, nil
}

// Rotate 原子消费一个 refresh token 并返回其载荷。
// 旧 token 在 Remove 后立即失效，二次使用会得到 ErrInvalidRefreshToken。
func (s *tokenStore) Rotate(ctx context.Context, raw, expectedScope string) (*refreshPayload, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrInvalidRefreshToken
	}
	value, err := s.cache.Remove(ctx, refreshKey(ctx, raw))
	if err != nil {
		return nil, fmt.Errorf("%w: load refresh token: %v", session.ErrStateUnavailable, err)
	}
	if value == nil || value.IsNil() || value.String() == "" {
		return nil, ErrInvalidRefreshToken
	}

	var payload refreshPayload
	if err = json.Unmarshal(value.Bytes(), &payload); err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if payload.TenantID != tenantctx.ID(ctx) || payload.Scope != expectedScope || payload.Subject <= 0 {
		return nil, ErrInvalidRefreshToken
	}
	// 改密后世代递增，旧 refresh 即使尚未过期也不能再换发 token。
	currentRVer, err := s.state.RefreshVersion(ctx, payload.Scope, payload.Subject)
	if err != nil {
		return nil, err
	}
	if payload.RVer != currentRVer {
		return nil, ErrInvalidRefreshToken
	}
	return &payload, nil
}

// RevokeRefresh 登出时吊销指定 refresh token；不存在时静默成功。
func (s *tokenStore) RevokeRefresh(ctx context.Context, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	_, err := s.cache.Remove(ctx, refreshKey(ctx, raw))
	if err != nil {
		return fmt.Errorf("%w: revoke refresh token: %v", session.ErrStateUnavailable, err)
	}
	return nil
}

// RevokeSubjectRefresh 吊销某账号在指定端的全部 refresh token。
// 改密使用：access token 不做 version bump，当前会话保持可用，只让 refresh 失效。
// 实现方式是递增 refresh 世代，旧 token 在 Rotate 时被拒绝，无需遍历全部 key；
// 旧 key 保留到自然过期，避免 Redis 上执行 KEYS 扫描。
func (s *tokenStore) RevokeSubjectRefresh(ctx context.Context, scope string, subject int64) error {
	_, err := s.state.BumpRefreshVersion(ctx, scope, subject)
	return err
}

// RevokeAccess 把 access token 的 jti 加入吊销集合，TTL 到 token 自然过期为止。
func (s *tokenStore) RevokeAccess(ctx context.Context, jti string, expiresAt time.Time) error {
	return s.state.RevokeAccess(ctx, jti, expiresAt)
}

// IsRevoked 判断 access token 的 jti 是否已吊销。
func (s *tokenStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	return s.state.IsRevoked(ctx, jti)
}

// Version 返回账号当前登录态版本；未设置时为 0，读取失败返回 error。
func (s *tokenStore) Version(ctx context.Context, scope string, subject int64) (int, error) {
	return s.state.Version(ctx, scope, subject)
}

// BumpVersion 提升登录态版本，使改密/重置前的 access 与 refresh 全部失效。
func (s *tokenStore) BumpVersion(ctx context.Context, scope string, subject int64) (int, error) {
	return s.state.BumpVersion(ctx, scope, subject)
}

func refreshKey(ctx context.Context, raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return tenantctx.Key(ctx, "auth:refresh:"+hex.EncodeToString(sum[:]))
}

func randomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomHex(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
