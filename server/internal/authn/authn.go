// Package authn 定义 JWT claims 与认证主体上下文，供 auth 中间件与后续登录模块共用。
package authn

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"
)

// Claims 是访问令牌的载荷。权限码不入 token，放 /auth/me。
type Claims struct {
	TenantID int64  `json:"tid"`
	Scope    string `json:"scope"`
	Ver      int    `json:"ver"`
	PermVer  int64  `json:"pver,omitempty"`     // 角色权限指纹，角色或权限变更后旧 token 失效
	ActBy    int64  `json:"act_by,omitempty"`   // impersonate：真实平台操作人
	Imp      string `json:"imp,omitempty"`      // impersonate 票据号
	Readonly bool   `json:"readonly,omitempty"` // impersonate 只读
	jwt.RegisteredClaims
}

// Principal 是认证通过后的当前操作人。
type Principal struct {
	TenantID      int64
	Subject       string
	Scope         string
	Ver           int
	PermVer       int64
	JTI           string
	ExpiresAt     time.Time
	ActBy         int64
	Impersonation string
	Readonly      bool
}

type principalKey struct{}

// WithPrincipal 把操作人写入上下文。
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom 读取当前操作人。
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// Secret 返回 JWT 签名密钥。环境变量优先，便于测试与部署。
func Secret(ctx context.Context) []byte {
	if v := os.Getenv("RECRUIT_JWT_SECRET"); v != "" {
		return []byte(v)
	}
	value, err := g.Cfg().Get(ctx, "jwt.secret", "")
	if err != nil || value == nil || value.IsNil() {
		return nil
	}
	return []byte(value.String())
}

// Parse 解析并校验 access token。过期、签名、算法、必需 claims 任一不合法都返回错误。
func Parse(raw string, secret []byte) (*Claims, error) {
	if raw == "" {
		return nil, errors.New("empty token")
	}
	if len(secret) == 0 {
		return nil, errors.New("jwt secret not configured")
	}
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.TenantID <= 0 {
		return nil, errors.New("missing tid claim")
	}
	if claims.Subject == "" {
		return nil, errors.New("missing sub claim")
	}
	if claims.ID == "" {
		return nil, errors.New("missing jti claim")
	}
	if claims.Scope == "" {
		return nil, errors.New("missing scope claim")
	}
	return claims, nil
}

// Issue 签发 token。登录模块直接复用，避免各处自行拼 claims。
func Issue(claims Claims, secret []byte) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("jwt secret not configured")
	}
	if claims.TenantID <= 0 || claims.Subject == "" || claims.Scope == "" || claims.ID == "" {
		return "", errors.New("incomplete claims")
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

// NewClaims 构造普通 access token claims，exp 为过期时间；不含权限指纹。
func NewClaims(tenantID int64, subject, scope, jti string, version int, exp time.Time) Claims {
	return NewClaimsWithPermissions(tenantID, subject, scope, jti, version, 0, exp)
}

// NewClaimsWithPermissions 构造带权限指纹的 claims。
// permVer 是账号当前角色与权限集合的指纹，角色权限变更后中间件据此拒绝旧 token。
func NewClaimsWithPermissions(tenantID int64, subject, scope, jti string, version int, permVer int64, exp time.Time) Claims {
	return NewClaimsWithImpersonation(tenantID, subject, scope, jti, version, permVer, exp, 0, "", false)
}

// NewClaimsWithImpersonation 构造代登录会话的 access token claims。
// actBy 是发起代登录的平台管理员 ID，imp 是代登录记录 ID，readonly 表示只读会话。
func NewClaimsWithImpersonation(tenantID int64, subject, scope, jti string, version int, permVer int64, exp time.Time, actBy int64, imp string, readonly bool) Claims {
	return Claims{
		TenantID: tenantID,
		Scope:    scope,
		Ver:      version,
		PermVer:  permVer,
		ActBy:    actBy,
		Imp:      imp,
		Readonly: readonly,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
}
