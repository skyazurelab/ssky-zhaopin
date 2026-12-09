package auth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	platformrepo "recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	"recruit/server/internal/secretbox"
	tenantctx "recruit/server/internal/tenant"
	wechatgateway "recruit/server/internal/wechat"
)

// WechatConfig 是单个租户小程序的凭据。
type WechatConfig = wechatgateway.Config

// WechatGateway 抽象微信小程序登录能力：
//   - Code2Session 用 wx.login 的 code 换 openid；
//   - Code2Phone 用 getPhoneNumber 的 phone_code 换手机号。
//
// openid 的隔离由调用方保证：同一租户 appid 下 openid 唯一，
// 不同租户即使同一微信人也会得到不同的 user 记录。
type WechatGateway interface {
	Code2Session(ctx context.Context, cfg WechatConfig, code string) (openid string, err error)
	Code2Phone(ctx context.Context, cfg WechatConfig, phoneCode string) (mobile string, err error)
}

// MockWechatGateway 是开发/测试网关：code 换固定 openid，phone_code 换固定手机号。
type MockWechatGateway struct{}

// MockOpenID 是 Mock 网关返回的固定 openid。
const MockOpenID = "mock_wechat_openid"

// MockPhone 是 Mock 网关返回的固定手机号。
const MockPhone = "13800000002"

// Code2Session 返回固定 openid，仅用于联调与测试。
func (MockWechatGateway) Code2Session(_ context.Context, _ WechatConfig, code string) (string, error) {
	if code == "" {
		return "", errors.New("empty wechat code")
	}
	return MockOpenID, nil
}

// Code2Phone 返回固定手机号，仅用于联调与测试。
func (MockWechatGateway) Code2Phone(_ context.Context, _ WechatConfig, phoneCode string) (string, error) {
	if phoneCode == "" {
		return "", errors.New("empty phone code")
	}
	return MockPhone, nil
}

// ErrWechatNotConfigured 表示当前租户没有可用的微信小程序配置。
var ErrWechatNotConfigured = errors.New("wechat login not configured for tenant")

var (
	mockWechatGateway     WechatGateway = MockWechatGateway{}
	liveWechatGateway     WechatGateway = newLiveWechatGateway()
	injectedWechatGateway WechatGateway
)

func newLiveWechatGateway() WechatGateway {
	return wechatgateway.New(authCache)
}

// SetWechatGateway 仅供测试替换网关；传 nil 恢复按模式选择。
func SetWechatGateway(gateway WechatGateway) {
	injectedWechatGateway = gateway
}

// wechatGatewayFor 优先使用测试注入，其次按 auth.wechatMode 选择 mock 或真实网关。
func wechatGatewayFor(ctx context.Context) WechatGateway {
	if injectedWechatGateway != nil {
		return injectedWechatGateway
	}
	if wechatLive(ctx) {
		return liveWechatGateway
	}
	return mockWechatGateway
}

// wechatLive 判断是否调用真实微信接口。
// 环境变量 RECRUIT_WECHAT_MODE 优先，其次读 auth.wechatMode，默认 mock。
func wechatLive(ctx context.Context) bool {
	mode := strings.TrimSpace(os.Getenv("RECRUIT_WECHAT_MODE"))
	if mode == "" {
		value, err := g.Cfg().Get(ctx, "auth.wechatMode", "mock")
		if err == nil && value != nil && !value.IsNil() {
			mode = value.String()
		}
	}
	return strings.EqualFold(mode, "live")
}

// wechatCredentials 读取当前租户的小程序配置并解密 appsecret。
func wechatCredentials(ctx context.Context) (WechatConfig, error) {
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return WechatConfig{}, ErrWechatNotConfigured
	}
	row, err := platformrepo.GetWechat(ctx, tenantID, "mini")
	if err != nil {
		return WechatConfig{}, err
	}
	if row == nil || strings.TrimSpace(row.AppID) == "" || row.Status != "active" {
		return WechatConfig{}, ErrWechatNotConfigured
	}
	secret, err := secretbox.Decrypt(row.AppSecretEnc, row.KeyVersion)
	if err != nil {
		return WechatConfig{}, err
	}
	if strings.TrimSpace(secret) == "" {
		return WechatConfig{}, ErrWechatNotConfigured
	}
	return WechatConfig{AppID: row.AppID, AppSecret: secret}, nil
}

// writeWechatLoginError 把网关错误映射为契约响应。
func writeWechatLoginError(r *ghttp.Request, err error, invalidMessage, fallback string) {
	ctx := r.Context()
	switch {
	case errors.Is(err, wechatgateway.ErrInvalidCode):
		resp.Fail(r, consts.CodeUnprocessable, invalidMessage)
	case errors.Is(err, wechatgateway.ErrConfig), errors.Is(err, ErrWechatNotConfigured):
		g.Log().Errorf(ctx, "wechat login unavailable: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, "微信登录未配置", nil)
	default:
		g.Log().Errorf(ctx, "wechat login upstream failure: %v", err)
		resp.Write(r, http.StatusServiceUnavailable, consts.CodeInternal, fallback, nil)
	}
}
