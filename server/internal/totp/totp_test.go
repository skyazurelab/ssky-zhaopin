package totp

import (
	"strings"
	"testing"
	"time"
)

// RFC 6238 附录 B 的 SHA1 测试密钥（"12345678901234567890" 的 Base32）。
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestCodeMatchesRFC6238Vectors(t *testing.T) {
	cases := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, tc := range cases {
		got, err := Code(rfcSecret, time.Unix(tc.unix, 0))
		if err != nil {
			t.Fatalf("code at %d: %v", tc.unix, err)
		}
		if got != tc.want {
			t.Fatalf("code at %d = %s, want %s", tc.unix, got, tc.want)
		}
	}
}

func TestValidateAcceptsSkewAndReportsStep(t *testing.T) {
	now := time.Unix(1111111111, 0)
	code, err := Code(rfcSecret, now.Add(-Period*time.Second))
	if err != nil {
		t.Fatalf("code: %v", err)
	}
	step, ok, err := Validate(rfcSecret, code, now, 1)
	if err != nil || !ok {
		t.Fatalf("validate previous step: ok=%v err=%v", ok, err)
	}
	if step != Step(now)-1 {
		t.Fatalf("step = %d, want %d", step, Step(now)-1)
	}

	if _, ok, _ := Validate(rfcSecret, code, now.Add(2*Period*time.Second), 1); ok {
		t.Fatal("code outside skew window accepted")
	}
}

func TestValidateRejectsMalformedInput(t *testing.T) {
	now := time.Unix(1111111111, 0)
	for _, code := range []string{"", "12345", "1234567", "abcdef", "12 456"} {
		if _, ok, err := Validate(rfcSecret, code, now, 1); ok || err == nil {
			t.Fatalf("code %q accepted or missing error: ok=%v err=%v", code, ok, err)
		}
	}
	if _, _, err := Validate("not-base32!", "123456", now, 1); err == nil {
		t.Fatal("invalid secret accepted")
	}
}

func TestGenerateSecretIsUsable(t *testing.T) {
	secret, err := GenerateSecret()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(secret) != 32 {
		t.Fatalf("secret length = %d, want 32", len(secret))
	}
	now := time.Now()
	code, err := Code(secret, now)
	if err != nil {
		t.Fatalf("code: %v", err)
	}
	if _, ok, err := Validate(secret, code, now, 0); err != nil || !ok {
		t.Fatalf("validate generated: ok=%v err=%v", ok, err)
	}
}

func TestURI(t *testing.T) {
	uri := URI("招聘平台", "ops", rfcSecret)
	for _, part := range []string{"otpauth://totp/", "secret=" + rfcSecret, "issuer=", "digits=6", "period=30"} {
		if !strings.Contains(uri, part) {
			t.Fatalf("uri %q missing %q", uri, part)
		}
	}
}
