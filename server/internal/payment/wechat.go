package payment

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Wechat 是微信支付 v3 适配器骨架。
//
// 结构与能力已按业务侧需求固定：预支付、回调验签解析、查单、退款。
// 当前未接入商户号与证书，所有方法 fail closed 返回 ErrNotConfigured；
// 补齐下列环境变量并实现 HTTP 调用后即可启用，上层状态机与幂等逻辑无需改动：
//
//	RECRUIT_WECHAT_PAY_MCHID
//	RECRUIT_WECHAT_PAY_APPID
//	RECRUIT_WECHAT_PAY_SERIAL_NO
//	RECRUIT_WECHAT_PAY_PRIVATE_KEY
//	RECRUIT_WECHAT_PAY_APIV3_KEY
//	RECRUIT_WECHAT_PAY_PLATFORM_PUBLIC_KEY
type Wechat struct{}

var wechatConfigKeys = []string{
	"RECRUIT_WECHAT_PAY_MCHID",
	"RECRUIT_WECHAT_PAY_APPID",
	"RECRUIT_WECHAT_PAY_SERIAL_NO",
	"RECRUIT_WECHAT_PAY_PRIVATE_KEY",
	"RECRUIT_WECHAT_PAY_APIV3_KEY",
	"RECRUIT_WECHAT_PAY_PLATFORM_PUBLIC_KEY",
}

func (Wechat) Name() string { return "wechat" }

func (Wechat) Supports(channel string) bool {
	return strings.HasPrefix(strings.ToLower(channel), "wechat")
}

func (p Wechat) Readiness() (bool, []string) { return readEnv(wechatConfigKeys) }

func (p Wechat) Prepare(_ context.Context, _ PrepareRequest) (PrepareResult, error) {
	return PrepareResult{}, p.notReady()
}

func (p Wechat) VerifyNotify(_ string, _ http.Header, _ []byte) error { return p.notReady() }

func (p Wechat) ParseNotify(_ string, _ []byte) (Notify, error) { return Notify{}, p.notReady() }

func (p Wechat) Query(_ context.Context, _ QueryRequest) (QueryResult, error) {
	return QueryResult{}, p.notReady()
}

func (p Wechat) Refund(_ context.Context, _ RefundRequest) (RefundResult, error) {
	return RefundResult{}, p.notReady()
}

func (p Wechat) notReady() error {
	missing := missingEnv(wechatConfigKeys)
	return fmt.Errorf("%w: 微信支付缺少配置 %s", ErrNotConfigured, strings.Join(missing, ", "))
}

func readEnv(keys []string) (bool, []string) {
	missing := missingEnv(keys)
	return len(missing) == 0, missing
}

func missingEnv(keys []string) []string {
	missing := make([]string, 0, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	return missing
}
