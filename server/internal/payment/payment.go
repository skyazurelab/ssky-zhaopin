// Package payment 抽象支付渠道：预支付、回调验签与解析、主动查单、退款。
//
// 业务层只依赖 Provider 与 Registry，不感知具体渠道协议。
// 开发与联调默认使用 Mock；生产通过 RECRUIT_PAY_PROVIDER=wechat|alipay 切换到真实适配器。
package payment

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	// ErrNotConfigured 表示真实渠道适配器已注册，但缺少商户号、密钥或证书。
	ErrNotConfigured = errors.New("payment provider not configured")
	// ErrUnsupportedChannel 表示渠道名不在支持列表内。
	ErrUnsupportedChannel = errors.New("unsupported payment channel")
)

// PrepareRequest 是发起预支付所需的业务字段。
type PrepareRequest struct {
	OrderNo    string
	Title      string
	AmountCent int64
	Channel    string
	ReturnURL  string
}

// PrepareResult 是渠道返回的客户端唤起参数。
type PrepareResult struct {
	Payload   map[string]string
	ExpiresAt time.Time
}

// Notify 是渠道异步通知的统一最小字段集。
type Notify struct {
	Channel       string
	OutTradeNo    string
	TransactionID string
	AmountCent    int64
	Status        string
	Raw           []byte
}

// QueryRequest 是主动查单请求。
type QueryRequest struct {
	OrderNo       string
	TransactionNo string
	Channel       string
	AmountCent    int64
	LocalStatus   string
}

// QueryResult 是渠道查单结果。
type QueryResult struct {
	Paid          bool
	TransactionNo string
	AmountCent    int64
}

// RefundRequest 是退款请求。
type RefundRequest struct {
	RefundNo      string
	OrderNo       string
	TransactionNo string
	Channel       string
	AmountCent    int64
	Reason        string
}

// RefundResult 是退款结果。
type RefundResult struct {
	ChannelRefundNo string
	Succeeded       bool
}

// Provider 是一个支付渠道的完整能力。
type Provider interface {
	Name() string
	Supports(channel string) bool
	// Readiness 返回渠道是否可真实调用，以及缺失的配置项名称。
	Readiness() (bool, []string)
	Prepare(ctx context.Context, req PrepareRequest) (PrepareResult, error)
	VerifyNotify(channel string, header http.Header, body []byte) error
	ParseNotify(channel string, body []byte) (Notify, error)
	Query(ctx context.Context, req QueryRequest) (QueryResult, error)
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error)
}

// Registry 按渠道选择 Provider。
type Registry struct {
	mode      string
	providers []Provider
}

// NewRegistry 依据 RECRUIT_PAY_PROVIDER 构建注册表：
//   - 未设置或 mock：全部渠道走 Mock，便于本地与 CI；
//   - wechat / alipay / real：注册真实适配器，缺配置时各方法返回 ErrNotConfigured。
func NewRegistry() *Registry {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("RECRUIT_PAY_PROVIDER")))
	switch mode {
	case "wechat", "alipay", "real":
		return &Registry{mode: mode, providers: []Provider{Wechat{}, Alipay{}}}
	default:
		return &Registry{mode: "mock", providers: []Provider{Mock{}}}
	}
}

// Mode 返回当前渠道模式，便于日志与对账报表标注。
func (r *Registry) Mode() string {
	if r == nil || r.mode == "" {
		return "mock"
	}
	return r.mode
}

// ForChannel 返回处理该渠道的 Provider。
func (r *Registry) ForChannel(channel string) (Provider, error) {
	name := strings.ToLower(strings.TrimSpace(channel))
	if name == "" {
		return nil, ErrUnsupportedChannel
	}
	if r != nil {
		for _, provider := range r.providers {
			if provider.Supports(name) {
				return provider, nil
			}
		}
	}
	return nil, ErrUnsupportedChannel
}

// KnownChannel 判断渠道名是否属于已定义的支付方式。
func KnownChannel(channel string) bool {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "wechat_native", "wechat_jsapi", "wechat_h5", "alipay_page", "alipay_wap", "wechat", "alipay":
		return true
	default:
		return false
	}
}
