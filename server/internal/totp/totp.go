// Package totp 实现 RFC 6238 TOTP（SHA1 / 6 位 / 30 秒），用于平台账号二次验证。
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	// Period 是动态口令的有效时长（秒）。
	Period = 30
	// Digits 是动态口令位数。
	Digits = 6
	// secretBytes 是新密钥的随机字节数（160 bit，与 RFC 4226 建议一致）。
	secretBytes = 20
)

// ErrInvalidSecret 表示密钥不是合法的 Base32 或长度不足。
var ErrInvalidSecret = errors.New("totp: invalid secret")

// ErrInvalidCode 表示口令格式不合法（非 6 位数字）。
var ErrInvalidCode = errors.New("totp: invalid code")

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret 生成一个新的 Base32 密钥，输出不带填充。
func GenerateSecret() (string, error) {
	raw := make([]byte, secretBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return encoding.EncodeToString(raw), nil
}

// Step 返回时间对应的时间步。
func Step(at time.Time) int64 {
	return at.UTC().Unix() / Period
}

// Code 计算指定时间点的动态口令。
func Code(secret string, at time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	return hotp(key, Step(at)), nil
}

// Validate 校验口令，允许前后 skew 个时间步的时钟偏差。
// 命中时返回该口令所属的时间步，调用方应持久化该值以拒绝同周期重放。
func Validate(secret, code string, at time.Time, skew int) (int64, bool, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return 0, false, err
	}
	code = strings.TrimSpace(code)
	if len(code) != Digits {
		return 0, false, ErrInvalidCode
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return 0, false, ErrInvalidCode
		}
	}
	if skew < 0 {
		skew = 0
	}

	center := Step(at)
	var matched int64
	found := false
	for offset := -skew; offset <= skew; offset++ {
		step := center + int64(offset)
		if step < 0 {
			continue
		}
		expected := hotp(key, step)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 && !found {
			matched = step
			found = true
		}
	}
	return matched, found, nil
}

// URI 生成 otpauth:// 链接，供二维码或手工录入使用。
func URI(issuer, account, secret string) string {
	issuer = strings.TrimSpace(issuer)
	account = strings.TrimSpace(account)
	label := url.PathEscape(issuer + ":" + account)
	query := url.Values{}
	query.Set("secret", secret)
	query.Set("issuer", issuer)
	query.Set("algorithm", "SHA1")
	query.Set("digits", fmt.Sprint(Digits))
	query.Set("period", fmt.Sprint(Period))
	return "otpauth://totp/" + label + "?" + query.Encode()
}

func decodeSecret(secret string) ([]byte, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	normalized = strings.TrimRight(normalized, "=")
	if normalized == "" {
		return nil, ErrInvalidSecret
	}
	key, err := encoding.DecodeString(normalized)
	if err != nil || len(key) < 10 {
		return nil, ErrInvalidSecret
	}
	return key, nil
}

func hotp(key []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))

	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	value := (uint32(sum[offset])&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])

	mod := uint32(1)
	for i := 0; i < Digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", Digits, value%mod)
}
