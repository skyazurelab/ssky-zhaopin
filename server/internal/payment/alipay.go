package payment

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Alipay 是支付宝适配器骨架。
//
// 与 Wechat 一致：能力边界已固定，缺商户配置时 fail closed。
// 启用所需环境变量：
//
//	RECRUIT_ALIPAY_APPID
//	RECRUIT_ALIPAY_PRIVATE_KEY
//	RECRUIT_ALIPAY_PUBLIC_KEY
type Alipay struct{}

var alipayConfigKeys = []string{
	"RECRUIT_ALIPAY_APPID",
	"RECRUIT_ALIPAY_PRIVATE_KEY",
	"RECRUIT_ALIPAY_PUBLIC_KEY",
}

func (Alipay) Name() string { return "alipay" }

func (Alipay) Supports(channel string) bool {
	return strings.HasPrefix(strings.ToLower(channel), "alipay")
}

func (p Alipay) Readiness() (bool, []string) { return readEnv(alipayConfigKeys) }

func (p Alipay) Prepare(_ context.Context, _ PrepareRequest) (PrepareResult, error) {
	return PrepareResult{}, p.notReady()
}

func (p Alipay) VerifyNotify(_ string, _ http.Header, _ []byte) error { return p.notReady() }

func (p Alipay) ParseNotify(_ string, _ []byte) (Notify, error) { return Notify{}, p.notReady() }

func (p Alipay) Query(_ context.Context, _ QueryRequest) (QueryResult, error) {
	return QueryResult{}, p.notReady()
}

func (p Alipay) Refund(_ context.Context, _ RefundRequest) (RefundResult, error) {
	return RefundResult{}, p.notReady()
}

func (p Alipay) notReady() error {
	missing := missingEnv(alipayConfigKeys)
	return fmt.Errorf("%w: 支付宝缺少配置 %s", ErrNotConfigured, strings.Join(missing, ", "))
}
