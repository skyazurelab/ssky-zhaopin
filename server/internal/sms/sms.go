// Package sms 抽象验证码短信网关：开发默认日志输出，生产接入可配置的 HTTP 网关。
//
// 网关约定（服务商侧按此实现，或换成同签名的自建服务）：
//
//	POST {RECRUIT_SMS_GATEWAY_URL}
//	Content-Type: application/json
//	Authorization: Bearer {RECRUIT_SMS_GATEWAY_TOKEN}   // 配置了才带
//	{"mobile":"13800000000","template":"login","code":"123456","text":"..."}
//	2xx 视为送达；其他状态码视为失败并把响应体带进错误。
package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// ErrNotConfigured 表示短信网关已启用但缺少必需配置。
var ErrNotConfigured = errors.New("sms gateway not configured")

// Sender 是短信网关抽象。
type Sender interface {
	Send(ctx context.Context, mobile, scene, code string) error
	Readiness() (ready bool, missing []string)
	Mode() string
}

// Log 只写服务日志：本地开发与测试使用，生产不得依赖它下发真实短信。
type Log struct {
	// EchoCode 为 true 时在日志里回显验证码，仅限开发环境。
	EchoCode bool
	Logf     func(format string, args ...any)
}

func (l Log) Mode() string { return "log" }

func (Log) Readiness() (bool, []string) { return true, nil }

func (l Log) Send(_ context.Context, mobile, scene, code string) error {
	if l.Logf == nil {
		return nil
	}
	if l.EchoCode {
		l.Logf("sms mock(dev): mobile=%s scene=%s code=%s", mobile, scene, code)
		return nil
	}
	l.Logf("sms mock: mobile=%s scene=%s code sent", MaskMobile(mobile), scene)
	return nil
}

// Gateway 是 HTTP 短信网关适配器。
type Gateway struct {
	URL      string
	Token    string
	Template string
	// Text 用 {code} 占位生成正文；为空时只用模板码 + 校验码。
	Text   string
	Client *http.Client
}

func (g Gateway) Mode() string { return "gateway" }

func (g Gateway) Readiness() (bool, []string) {
	missing := make([]string, 0, 2)
	if strings.TrimSpace(g.URL) == "" {
		missing = append(missing, "RECRUIT_SMS_GATEWAY_URL")
	}
	if strings.TrimSpace(g.Template) == "" {
		missing = append(missing, "RECRUIT_SMS_TEMPLATE")
	}
	return len(missing) == 0, missing
}

func (g Gateway) Send(ctx context.Context, mobile, scene, code string) error {
	if ready, missing := g.Readiness(); !ready {
		return fmt.Errorf("%w: 缺少 %s", ErrNotConfigured, strings.Join(missing, ", "))
	}
	text := strings.ReplaceAll(g.Text, "{code}", code)
	text = strings.ReplaceAll(text, "{scene}", scene)
	payload, err := json.Marshal(map[string]string{
		"mobile":   mobile,
		"template": g.Template,
		"scene":    scene,
		"code":     code,
		"text":     text,
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token := strings.TrimSpace(g.Token); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := g.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("sms gateway: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("sms gateway status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// FromEnv 按环境变量决定网关：RECRUIT_SMS_PROVIDER=gateway 时走 HTTP 网关，缺配置直接报错；
// 默认返回日志实现。
func FromEnv(logf func(format string, args ...any), echoCode bool) Sender {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("RECRUIT_SMS_PROVIDER")), "gateway") {
		return Log{Logf: logf, EchoCode: echoCode}
	}
	return gatewayFromEnv()
}

func gatewayFromEnv() Sender {
	return Gateway{
		URL:      strings.TrimSpace(os.Getenv("RECRUIT_SMS_GATEWAY_URL")),
		Token:    strings.TrimSpace(os.Getenv("RECRUIT_SMS_GATEWAY_TOKEN")),
		Template: strings.TrimSpace(os.Getenv("RECRUIT_SMS_TEMPLATE")),
		Text:     os.Getenv("RECRUIT_SMS_TEXT"),
	}
}

// MaskMobile 只保留首 3 位与末 4 位。
func MaskMobile(mobile string) string {
	if len(mobile) <= 7 {
		return "***"
	}
	return mobile[:3] + "****" + mobile[len(mobile)-4:]
}

var (
	mu       sync.RWMutex
	resolved Sender
)

// Default 返回进程内短信发送实现；首次调用时按环境变量解析并缓存。
func Default(logf func(format string, args ...any), echoCode bool) Sender {
	mu.RLock()
	sender := resolved
	mu.RUnlock()
	if sender != nil {
		return sender
	}
	mu.Lock()
	defer mu.Unlock()
	if resolved == nil {
		resolved = FromEnv(logf, echoCode)
	}
	return resolved
}

// SetDefault 覆盖默认实现，供测试与运维脚本使用；传 nil 复位。
func SetDefault(sender Sender) {
	mu.Lock()
	resolved = sender
	mu.Unlock()
}
