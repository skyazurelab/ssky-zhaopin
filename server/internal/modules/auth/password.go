package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

// 密码哈希采用 PBKDF2-HMAC-SHA256。
//
// 选型说明：go.mod 中没有 golang.org/x/crypto，引入新依赖需要联网拉取；
// 用标准库 crypto/hmac + crypto/sha256 实现 PBKDF2（RFC 8018）即可满足加盐、
// 慢哈希与常量时间比较的要求，且不增加供应链与离线构建风险。
//
// 存储格式：pbkdf2-sha256$<iterations>$<salt-b64>$<hash-b64>
const (
	passwordAlgorithm  = "pbkdf2" + "-sha256"
	passwordIterations = 120000
	passwordSaltBytes  = 16
	passwordKeyBytes   = 32
)

// ErrInvalidPasswordHash 表示库内哈希格式不可识别。
var ErrInvalidPasswordHash = errors.New("invalid password hash format")

// HashPassword 生成带随机盐的密码哈希。
func HashPassword(plain string) (string, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := pbkdf2SHA256([]byte(plain), salt, passwordIterations, passwordKeyBytes)
	return strings.Join([]string{
		passwordAlgorithm,
		strconv.Itoa(passwordIterations),
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	}, "$"), nil
}

// VerifyPassword 校验明文密码。哈希为空或格式错误时返回 false。
func VerifyPassword(encoded, plain string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != passwordAlgorithm {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations <= 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got := pbkdf2SHA256([]byte(plain), salt, iterations, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// pbkdf2SHA256 按 RFC 8018 实现 PBKDF2，输出 keyLen 字节。
func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen

	out := make([]byte, 0, blocks*hashLen)
	u := make([]byte, hashLen)
	t := make([]byte, hashLen)
	counter := make([]byte, 4)

	for block := 1; block <= blocks; block++ {
		counter[0] = byte(block >> 24)
		counter[1] = byte(block >> 16)
		counter[2] = byte(block >> 8)
		counter[3] = byte(block)

		prf.Reset()
		prf.Write(salt)
		prf.Write(counter)
		u = prf.Sum(u[:0])
		copy(t, u)

		for i := 1; i < iterations; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}
