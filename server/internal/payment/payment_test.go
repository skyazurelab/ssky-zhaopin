package payment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestMockRegistryCoversKnownChannels(t *testing.T) {
	t.Setenv("RECRUIT_PAY_PROVIDER", "")
	registry := NewRegistry()
	if registry.Mode() != "mock" {
		t.Fatalf("mode = %s", registry.Mode())
	}
	for _, channel := range []string{"wechat_native", "wechat_jsapi", "wechat_h5", "alipay_page", "alipay_wap", "wechat", "alipay"} {
		provider, err := registry.ForChannel(channel)
		if err != nil {
			t.Fatalf("channel %s: %v", channel, err)
		}
		if provider.Name() != "mock" {
			t.Fatalf("channel %s provider = %s", channel, provider.Name())
		}
	}
	if _, err := registry.ForChannel("paypal"); !errors.Is(err, ErrUnsupportedChannel) {
		t.Fatalf("unknown channel err = %v", err)
	}
}

func TestMockPrepareReturnsChannelPayload(t *testing.T) {
	provider := Mock{}
	cases := []string{"wechat_native", "wechat_jsapi", "wechat_h5", "alipay_page", "alipay_wap"}
	for _, channel := range cases {
		result, err := provider.Prepare(context.Background(), PrepareRequest{
			OrderNo: "P202611220001", AmountCent: 9900, Channel: channel,
		})
		if err != nil {
			t.Fatalf("%s prepare: %v", channel, err)
		}
		if len(result.Payload) == 0 || result.ExpiresAt.IsZero() {
			t.Fatalf("%s payload = %+v", channel, result)
		}
	}
	if _, err := provider.Prepare(context.Background(), PrepareRequest{OrderNo: "X", Channel: "paypal"}); !errors.Is(err, ErrUnsupportedChannel) {
		t.Fatalf("unsupported prepare err = %v", err)
	}
}

func TestMockNotifySignAndParse(t *testing.T) {
	t.Setenv("RECRUIT_PAY_SECRET", "unit-test-secret")
	body, err := json.Marshal(map[string]any{
		"out_trade_no":   "P202611220001",
		"transaction_id": "TX-1",
		"amount_cent":    9900,
		"status":         "SUCCESS",
	})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	header := http.Header{}
	header.Set("X-Pay-Signature", SignBody(body))

	provider := Mock{}
	if err = provider.VerifyNotify("wechat", header, body); err != nil {
		t.Fatalf("verify notify: %v", err)
	}
	notify, err := provider.ParseNotify("wechat", body)
	if err != nil {
		t.Fatalf("parse notify: %v", err)
	}
	if notify.OutTradeNo != "P202611220001" || notify.AmountCent != 9900 || notify.TransactionID != "TX-1" {
		t.Fatalf("notify = %+v", notify)
	}

	header.Set("X-Pay-Signature", "deadbeef")
	if err = provider.VerifyNotify("wechat", header, body); err == nil || !strings.Contains(err.Error(), "invalid signature") {
		t.Fatalf("tampered signature err = %v", err)
	}
	header.Set("X-Pay-Signature", SignBody(body))
	if err = provider.VerifyNotify("paypal", header, body); !errors.Is(err, ErrUnsupportedChannel) {
		t.Fatalf("unsupported notify err = %v", err)
	}
}

func TestRealProvidersFailClosedWithoutConfig(t *testing.T) {
	t.Setenv("RECRUIT_PAY_PROVIDER", "wechat")
	for _, key := range append(wechatConfigKeys, alipayConfigKeys...) {
		t.Setenv(key, "")
	}
	registry := NewRegistry()
	if registry.Mode() != "wechat" {
		t.Fatalf("mode = %s", registry.Mode())
	}

	wechat, err := registry.ForChannel("wechat_native")
	if err != nil || wechat.Name() != "wechat" {
		t.Fatalf("wechat provider = %v err=%v", wechat, err)
	}
	ready, missing := wechat.Readiness()
	if ready || len(missing) == 0 {
		t.Fatalf("wechat readiness = %v missing=%v", ready, missing)
	}
	if _, err = wechat.Prepare(context.Background(), PrepareRequest{OrderNo: "P1", Channel: "wechat_native"}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("wechat prepare err = %v", err)
	}
	if err = wechat.VerifyNotify("wechat", http.Header{}, nil); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("wechat verify err = %v", err)
	}

	alipay, err := registry.ForChannel("alipay_page")
	if err != nil || alipay.Name() != "alipay" {
		t.Fatalf("alipay provider = %v err=%v", alipay, err)
	}
	if _, err = alipay.Query(context.Background(), QueryRequest{OrderNo: "P1"}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("alipay query err = %v", err)
	}
}
