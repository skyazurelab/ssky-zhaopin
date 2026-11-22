// Package secretbox 用 AES-256-GCM 加密平台侧保存的第三方密钥。
//
// 只存密文与 key_version；密钥来自环境变量 RECRUIT_SECRET_KEY，
// 未配置时使用开发密钥。生产必须配置，并在轮换时保留旧版本解密能力。
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
	"strings"
)

// CurrentVersion 是新密文写入的密钥版本。
const CurrentVersion = 1

// ErrUnsupportedVersion 表示密文版本无法识别。
var ErrUnsupportedVersion = errors.New("unsupported secret version")

func key() []byte {
	raw := strings.TrimSpace(os.Getenv("RECRUIT_SECRET_KEY"))
	if raw == "" {
		raw = "recruit-dev-secret-key-please-override"
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// Encrypt 加密明文；空串返回空密文，便于“只写不读”的字段保持未配置状态。
func Encrypt(plain string) (string, int, error) {
	if plain == "" {
		return "", CurrentVersion, nil
	}
	block, err := aes.NewCipher(key())
	if err != nil {
		return "", 0, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", 0, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", 0, err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.RawStdEncoding.EncodeToString(sealed), CurrentVersion, nil
}

// Decrypt 解密 Encrypt 的产物。
func Decrypt(encoded string, version int) (string, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return "", nil
	}
	if version != CurrentVersion {
		return "", ErrUnsupportedVersion
	}
	raw, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Mask 对密钥做展示脱敏：abcd****wxyz；过短时全部隐藏。
func Mask(plain string) string {
	runes := []rune(strings.TrimSpace(plain))
	if len(runes) == 0 {
		return ""
	}
	if len(runes) <= 8 {
		return "****"
	}
	return string(runes[:4]) + "****" + string(runes[len(runes)-4:])
}
