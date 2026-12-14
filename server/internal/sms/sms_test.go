package sms

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLogSendDoesNotFail(t *testing.T) {
	var logged string
	sender := Log{EchoCode: true, Logf: func(format string, args ...any) { logged = format }}
	err := sender.Send(context.Background(), "13800001234", "login", "654321")
	if err != nil {
		t.Fatalf("log send: %v", err)
	}
	if !strings.Contains(logged, "sms mock(dev)") {
		t.Fatalf("log mismatch: %s", logged)
	}
}

func TestGatewayReadinessMissingURL(t *testing.T) {
	g := Gateway{Template: "login"}
	ok, missing := g.Readiness()
	if ok || len(missing) == 0 {
		t.Fatalf("expected missing URL")
	}
}

func TestGatewaySendSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()
	g := Gateway{URL: ts.URL, Template: "login", Text: "验证码 {code}", Client: ts.Client()}
	err := g.Send(context.Background(), "13800001234", "login", "999999")
	if err != nil {
		t.Fatalf("gateway send: %v", err)
	}
}

func TestGatewaySendFailureReturnsStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("rate limited"))
	}))
	defer ts.Close()
	g := Gateway{URL: ts.URL, Template: "login", Client: ts.Client()}
	err := g.Send(context.Background(), "13800001234", "login", "111111")
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("expected 429 error, got: %v", err)
	}
}

func TestFromEnvDefaultsToLog(t *testing.T) {
	os.Unsetenv("RECRUIT_SMS_PROVIDER")
	sender := FromEnv(nil, false)
	if sender.Mode() != "log" {
		t.Fatalf("mode = %s", sender.Mode())
	}
}

func TestFromEnvGatewayWithMissingConfigErrors(t *testing.T) {
	t.Setenv("RECRUIT_SMS_PROVIDER", "gateway")
	t.Setenv("RECRUIT_SMS_GATEWAY_URL", "")
	t.Setenv("RECRUIT_SMS_TEMPLATE", "")
	sender := FromEnv(nil, false)
	ok, missing := sender.Readiness()
	if ok || len(missing) < 2 {
		t.Fatalf("expected missing config, ready=%v missing=%v", ok, missing)
	}
}

func TestMaskMobile(t *testing.T) {
	cases := map[string]string{
		"13800001234": "138****1234",
		"1234567":     "***",
		"":            "***",
	}
	for input, want := range cases {
		if MaskMobile(input) != want {
			t.Fatalf("mask(%q) = %q, want %q", input, MaskMobile(input), want)
		}
	}
}

func TestDefaultCachesSender(t *testing.T) {
	SetDefault(nil)
	s1 := Default(nil, false)
	s2 := Default(nil, false)
	if s1.Mode() != "log" || s2.Mode() != "log" {
		t.Fatalf("default should be log sender, got %s / %s", s1.Mode(), s2.Mode())
	}
}
