package wechat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gogf/gf/v2/os/gcache"
)

var testConfig = Config{AppID: "wx-test-app", AppSecret: "test-secret"}

func newGateway(t *testing.T, handler http.Handler) *Gateway {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return New(gcache.New(), WithBaseURL(server.URL))
}

func TestCode2SessionSuccess(t *testing.T) {
	gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sns/jscode2session" {
			t.Errorf("path = %s", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("appid") != testConfig.AppID || query.Get("secret") != testConfig.AppSecret {
			t.Errorf("credentials not forwarded: %v", query)
		}
		if query.Get("js_code") != "code-1" || query.Get("grant_type") != "authorization_code" {
			t.Errorf("session query = %v", query)
		}
		fmt.Fprint(w, `{"openid":"openid-1","session_key":"key"}`)
	}))

	openid, err := gateway.Code2Session(context.Background(), testConfig, "code-1")
	if err != nil || openid != "openid-1" {
		t.Fatalf("openid=%q err=%v", openid, err)
	}
}

func TestCode2SessionErrorCodes(t *testing.T) {
	cases := []struct {
		code int
		want error
	}{
		{40029, ErrInvalidCode},
		{40163, ErrInvalidCode},
		{40013, ErrConfig},
		{40125, ErrConfig},
		{45011, ErrRateLimited},
		{-1, ErrUpstream},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.code), func(t *testing.T) {
			gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"errcode":%d,"errmsg":"boom"}`, tc.code)
			}))
			_, err := gateway.Code2Session(context.Background(), testConfig, "code")
			if !errors.Is(err, tc.want) {
				t.Fatalf("errcode %d err=%v, want %v", tc.code, err, tc.want)
			}
		})
	}
}

func TestCode2SessionUpstreamFailures(t *testing.T) {
	t.Run("http 500", func(t *testing.T) {
		gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		if _, err := gateway.Code2Session(context.Background(), testConfig, "code"); !errors.Is(err, ErrUpstream) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{not-json`)
		}))
		if _, err := gateway.Code2Session(context.Background(), testConfig, "code"); !errors.Is(err, ErrUpstream) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("empty openid", func(t *testing.T) {
		gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"openid":""}`)
		}))
		if _, err := gateway.Code2Session(context.Background(), testConfig, "code"); !errors.Is(err, ErrUpstream) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestCode2PhoneCachesAccessToken(t *testing.T) {
	var tokenCalls, phoneCalls atomic.Int32
	gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/token":
			tokenCalls.Add(1)
			query := r.URL.Query()
			if query.Get("grant_type") != "client_credential" || query.Get("appid") != testConfig.AppID {
				t.Errorf("token query = %v", query)
			}
			fmt.Fprint(w, `{"access_token":"token-1","expires_in":7200}`)
		case "/wxa/business/getuserphonenumber":
			phoneCalls.Add(1)
			if r.URL.Query().Get("access_token") != "token-1" {
				t.Errorf("access_token = %q", r.URL.Query().Get("access_token"))
			}
			fmt.Fprint(w, `{"errcode":0,"errmsg":"ok","phone_info":{"phoneNumber":"13800000009","purePhoneNumber":"13800000009","countryCode":"86"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))

	for i := 0; i < 2; i++ {
		mobile, err := gateway.Code2Phone(context.Background(), testConfig, "phone-code")
		if err != nil || mobile != "13800000009" {
			t.Fatalf("mobile=%q err=%v", mobile, err)
		}
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("token calls = %d, want 1", tokenCalls.Load())
	}
	if phoneCalls.Load() != 2 {
		t.Fatalf("phone calls = %d, want 2", phoneCalls.Load())
	}
}

func TestCode2PhoneRefreshesRejectedToken(t *testing.T) {
	var tokenCalls, phoneCalls atomic.Int32
	gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/token":
			n := tokenCalls.Add(1)
			fmt.Fprintf(w, `{"access_token":"token-%d","expires_in":7200}`, n)
		case "/wxa/business/getuserphonenumber":
			phoneCalls.Add(1)
			if r.URL.Query().Get("access_token") == "token-1" {
				fmt.Fprint(w, `{"errcode":40001,"errmsg":"invalid credential"}`)
				return
			}
			fmt.Fprint(w, `{"errcode":0,"phone_info":{"phoneNumber":"13800000010"}}`)
		}
	}))

	mobile, err := gateway.Code2Phone(context.Background(), testConfig, "phone-code")
	if err != nil || mobile != "13800000010" {
		t.Fatalf("mobile=%q err=%v", mobile, err)
	}
	if tokenCalls.Load() != 2 || phoneCalls.Load() != 2 {
		t.Fatalf("token calls=%d phone calls=%d, want 2/2", tokenCalls.Load(), phoneCalls.Load())
	}
}

func TestCode2PhoneRejectsInvalidPhoneCode(t *testing.T) {
	gateway := newGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/token" {
			fmt.Fprint(w, `{"access_token":"token-1","expires_in":7200}`)
			return
		}
		fmt.Fprint(w, `{"errcode":40029,"errmsg":"invalid code"}`)
	}))

	_, err := gateway.Code2Phone(context.Background(), testConfig, "bad-code")
	if !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("err = %v", err)
	}
}

func TestConfigValidation(t *testing.T) {
	gateway := New(gcache.New(), WithBaseURL("http://127.0.0.1:1"))
	if _, err := gateway.Code2Session(context.Background(), Config{}, "code"); !errors.Is(err, ErrConfig) {
		t.Fatalf("err = %v", err)
	}
	if _, err := gateway.Code2Session(context.Background(), testConfig, " "); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("err = %v", err)
	}
}
