package auth

import (
	"context"
	"errors"
)

// WechatGateway 抽象微信小程序登录能力：
//   - Code2Session 用 wx.login 的 code 换 openid；
//   - Code2Phone 用 getPhoneNumber 的 phone_code 换手机号。
//
// openid 的隔离由调用方保证：同一租户 appid 下 openid 唯一，
// 不同租户即使同一微信人也会得到不同的 user 记录。
type WechatGateway interface {
	Code2Session(ctx context.Context, code string) (openid string, err error)
	Code2Phone(ctx context.Context, phoneCode string) (mobile string, err error)
}

// MockWechatGateway 是本期使用的 Mock：code 换固定 openid，phone_code 换固定手机号。
type MockWechatGateway struct{}

// MockOpenID 是 Mock 网关返回的固定 openid。
const MockOpenID = "mock_wechat_openid"

// MockPhone 是 Mock 网关返回的固定手机号。
const MockPhone = "13800000002"

// Code2Session 返回固定 openid，仅用于联调与测试。
func (MockWechatGateway) Code2Session(_ context.Context, code string) (string, error) {
	if code == "" {
		return "", errors.New("empty wechat code")
	}
	return MockOpenID, nil
}

// Code2Phone 返回固定手机号，仅用于联调与测试。
func (MockWechatGateway) Code2Phone(_ context.Context, phoneCode string) (string, error) {
	if phoneCode == "" {
		return "", errors.New("empty phone code")
	}
	return MockPhone, nil
}

var defaultWechatGateway WechatGateway = MockWechatGateway{}

// SetWechatGateway 仅供测试或后续切换真实网关。
func SetWechatGateway(gateway WechatGateway) {
	if gateway == nil {
		defaultWechatGateway = MockWechatGateway{}
		return
	}
	defaultWechatGateway = gateway
}

// TODO(T2+): 实现真实微信网关——按租户 tenant_wechat.appid/appsecret 调用
// jscode2session 与 getuserphonenumber，并处理 40029/45011 等错误码与超时重试。
