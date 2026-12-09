// Package wechat 实现微信小程序登录网关（jscode2session / getuserphonenumber）。
//
// 凭据按租户独立：调用方从 tenant_wechat 解密 appid/appsecret 后传入，
// 本包只负责 HTTP 调用、access_token 缓存与错误归类，不读写数据库。
package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gcache"
)

const (
	defaultBaseURL = "https://api.weixin.qq.com"
	defaultTimeout = 8 * time.Second
	maxBodyBytes   = 64 << 10
	tokenSafeGuard = 5 * time.Minute
)

var (
	// ErrInvalidCode 表示 code 无效、已使用或已过期（40029 / 40163）。
	ErrInvalidCode = errors.New("wechat: invalid code")
	// ErrConfig 表示租户 appid/appsecret 配置错误（40013 / 40125 / 41004）。
	ErrConfig = errors.New("wechat: invalid credentials")
	// ErrRateLimited 表示微信侧频率限制（45011 / 45009）。
	ErrRateLimited = errors.New("wechat: rate limited")
	// ErrUpstream 表示网络、HTTP 状态或响应结构异常。
	ErrUpstream = errors.New("wechat: upstream failure")

	errTokenInvalid = errors.New("wechat: access token invalid")
)

// Config 是单个租户小程序的凭据。
type Config struct {
	AppID     string
	AppSecret string
}

// Gateway 调用微信开放接口，access_token 按 appid 缓存在共享缓存中。
type Gateway struct {
	baseURL string
	client  *http.Client
	cache   *gcache.Cache
}

// Option 用于测试替换地址与 HTTP 客户端。
type Option func(*Gateway)

// WithBaseURL 替换微信接口根地址。
func WithBaseURL(base string) Option {
	return func(g *Gateway) {
		if base = strings.TrimRight(strings.TrimSpace(base), "/"); base != "" {
			g.baseURL = base
		}
	}
}

// WithHTTPClient 替换 HTTP 客户端。
func WithHTTPClient(client *http.Client) Option {
	return func(g *Gateway) {
		if client != nil {
			g.client = client
		}
	}
}

// New 创建网关。cache 为 nil 时使用进程内缓存。
func New(cache *gcache.Cache, opts ...Option) *Gateway {
	if cache == nil {
		cache = gcache.New()
	}
	gateway := &Gateway{
		baseURL: defaultBaseURL,
		client:  &http.Client{Timeout: defaultTimeout},
		cache:   cache,
	}
	for _, opt := range opts {
		opt(gateway)
	}
	return gateway
}

type sessionResponse struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

type phoneResponse struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	PhoneInfo struct {
		PhoneNumber     string `json:"phoneNumber"`
		PurePhoneNumber string `json:"purePhoneNumber"`
		CountryCode     string `json:"countryCode"`
	} `json:"phone_info"`
}

// Code2Session 用 wx.login 的 code 换 openid。
func (g *Gateway) Code2Session(ctx context.Context, cfg Config, code string) (string, error) {
	if err := cfg.validate(); err != nil {
		return "", err
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", ErrInvalidCode
	}

	var out sessionResponse
	query := url.Values{
		"appid":      {cfg.AppID},
		"secret":     {cfg.AppSecret},
		"js_code":    {code},
		"grant_type": {"authorization_code"},
	}
	if err := g.getJSON(ctx, "/sns/jscode2session", query, &out); err != nil {
		return "", err
	}
	if err := mapErrCode(out.ErrCode, out.ErrMsg); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.OpenID) == "" {
		return "", fmt.Errorf("%w: empty openid", ErrUpstream)
	}
	return out.OpenID, nil
}

// Code2Phone 用 getPhoneNumber 的 code 换手机号。
func (g *Gateway) Code2Phone(ctx context.Context, cfg Config, phoneCode string) (string, error) {
	phoneCode = strings.TrimSpace(phoneCode)
	if phoneCode == "" {
		return "", ErrInvalidCode
	}
	if err := cfg.validate(); err != nil {
		return "", err
	}

	token, err := g.accessToken(ctx, cfg)
	if err != nil {
		return "", err
	}
	mobile, err := g.phoneWithToken(ctx, token, phoneCode)
	if !errors.Is(err, errTokenInvalid) {
		return mobile, err
	}

	// token 被微信侧判定失效时清缓存并重试一次。
	_, _ = g.cache.Remove(ctx, tokenKey(cfg.AppID))
	if token, err = g.accessToken(ctx, cfg); err != nil {
		return "", err
	}
	mobile, err = g.phoneWithToken(ctx, token, phoneCode)
	if errors.Is(err, errTokenInvalid) {
		return "", fmt.Errorf("%w: access token rejected after refresh", ErrUpstream)
	}
	return mobile, err
}

func (g *Gateway) accessToken(ctx context.Context, cfg Config) (string, error) {
	key := tokenKey(cfg.AppID)
	if value, err := g.cache.Get(ctx, key); err == nil && value != nil && !value.IsNil() {
		if token := strings.TrimSpace(value.String()); token != "" {
			return token, nil
		}
	}

	var out tokenResponse
	query := url.Values{
		"grant_type": {"client_credential"},
		"appid":      {cfg.AppID},
		"secret":     {cfg.AppSecret},
	}
	if err := g.getJSON(ctx, "/cgi-bin/token", query, &out); err != nil {
		return "", err
	}
	if err := mapErrCode(out.ErrCode, out.ErrMsg); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("%w: empty access_token", ErrUpstream)
	}

	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 2 * time.Hour
	}
	ttl -= tokenSafeGuard
	if ttl < time.Minute {
		ttl = time.Minute
	}
	if err := g.cache.Set(ctx, key, out.AccessToken, ttl); err != nil {
		return "", fmt.Errorf("%w: cache access token: %v", ErrUpstream, err)
	}
	return out.AccessToken, nil
}

func (g *Gateway) phoneWithToken(ctx context.Context, token, phoneCode string) (string, error) {
	var out phoneResponse
	endpoint := "/wxa/business/getuserphonenumber?access_token=" + url.QueryEscape(token)
	payload := map[string]string{"code": phoneCode}
	if err := g.postJSON(ctx, endpoint, payload, &out); err != nil {
		return "", err
	}
	if err := mapErrCode(out.ErrCode, out.ErrMsg); err != nil {
		return "", err
	}
	mobile := strings.TrimSpace(out.PhoneInfo.PhoneNumber)
	if mobile == "" {
		mobile = strings.TrimSpace(out.PhoneInfo.PurePhoneNumber)
	}
	if mobile == "" {
		return "", fmt.Errorf("%w: empty phone number", ErrUpstream)
	}
	return mobile, nil
}

func (g *Gateway) getJSON(ctx context.Context, endpoint string, query url.Values, out any) error {
	target := g.baseURL + endpoint
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrUpstream, err)
	}
	return g.do(req, out)
}

func (g *Gateway) postJSON(ctx context.Context, endpoint string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("%w: encode body: %v", ErrUpstream, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+endpoint, strings.NewReader(string(payload)))
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrUpstream, err)
	}
	req.Header.Set("Content-Type", "application/json")
	return g.do(req, out)
}

func (g *Gateway) do(req *http.Request, out any) error {
	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: request: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return fmt.Errorf("%w: read body: %v", ErrUpstream, err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: http %d", ErrUpstream, resp.StatusCode)
	}
	if err = json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: decode body: %v", ErrUpstream, err)
	}
	return nil
}

// mapErrCode 把微信 errcode 归类为稳定的错误类型。
func mapErrCode(code int, msg string) error {
	switch code {
	case 0:
		return nil
	case 40029, 40163:
		return fmt.Errorf("%w: %d %s", ErrInvalidCode, code, msg)
	case 40013, 40125, 41004:
		return fmt.Errorf("%w: %d %s", ErrConfig, code, msg)
	case 45009, 45011:
		return fmt.Errorf("%w: %d %s", ErrRateLimited, code, msg)
	case 40001, 40014, 42001:
		return errTokenInvalid
	default:
		return fmt.Errorf("%w: %d %s", ErrUpstream, code, msg)
	}
}

func (c Config) validate() error {
	if strings.TrimSpace(c.AppID) == "" || strings.TrimSpace(c.AppSecret) == "" {
		return fmt.Errorf("%w: appid or appsecret is empty", ErrConfig)
	}
	return nil
}

func tokenKey(appID string) string {
	return "wechat:access_token:" + strings.TrimSpace(appID)
}
