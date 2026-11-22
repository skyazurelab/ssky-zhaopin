package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Mock 是开发与联调渠道：不访问外部网络，回调使用 HMAC-SHA256(RECRUIT_PAY_SECRET) 验签。
type Mock struct{}

func (Mock) Name() string { return "mock" }

func (Mock) Supports(channel string) bool { return KnownChannel(channel) }

func (Mock) Readiness() (bool, []string) { return true, nil }

func paySecret() []byte {
	if value := strings.TrimSpace(os.Getenv("RECRUIT_PAY_SECRET")); value != "" {
		return []byte(value)
	}
	return []byte("recruit-dev-pay-secret")
}

func (Mock) Prepare(_ context.Context, req PrepareRequest) (PrepareResult, error) {
	expires := time.Now().Add(2 * time.Hour)
	nonce := strconv.FormatInt(time.Now().UnixNano(), 36)
	result := PrepareResult{ExpiresAt: expires}
	switch req.Channel {
	case "wechat_native":
		result.Payload = map[string]string{"code_url": "weixin://wxpay/bizpayurl?pr=" + req.OrderNo}
	case "wechat_jsapi":
		result.Payload = map[string]string{
			"appId":     "wx_mock_appid",
			"timeStamp": strconv.FormatInt(time.Now().Unix(), 10),
			"nonceStr":  nonce,
			"package":   "prepay_id=" + req.OrderNo,
			"signType":  "HMAC-SHA256",
			"paySign":   SignText(req.OrderNo + nonce),
		}
	case "wechat_h5":
		base := strings.TrimSpace(req.ReturnURL)
		if base == "" {
			base = "https://example.com/pay/result"
		}
		result.Payload = map[string]string{"h5_url": "https://pay.example.com/h5?order=" + req.OrderNo + "&redirect=" + base}
	case "alipay_page":
		result.Payload = map[string]string{"form": "<form action=\"https://pay.example.com/alipay\" method=\"post\"><input name=\"out_trade_no\" value=\"" + req.OrderNo + "\"></form>"}
	case "alipay_wap":
		result.Payload = map[string]string{"pay_url": "https://pay.example.com/alipay/wap?order=" + req.OrderNo}
	default:
		return PrepareResult{}, fmt.Errorf("%w: %s", ErrUnsupportedChannel, req.Channel)
	}
	return result, nil
}

func (Mock) VerifyNotify(channel string, header http.Header, body []byte) error {
	if !KnownChannel(channel) {
		return fmt.Errorf("%w: %s", ErrUnsupportedChannel, channel)
	}
	signature := strings.TrimSpace(header.Get("X-Pay-Signature"))
	if signature == "" {
		return errors.New("missing X-Pay-Signature")
	}
	expected := SignBody(body)
	if !hmac.Equal([]byte(strings.ToLower(signature)), []byte(expected)) {
		return errors.New("invalid signature")
	}
	return nil
}

func (Mock) ParseNotify(channel string, body []byte) (Notify, error) {
	var payload struct {
		OutTradeNo    string `json:"out_trade_no"`
		TransactionID string `json:"transaction_id"`
		AmountCent    int64  `json:"amount_cent"`
		Status        string `json:"status"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Notify{}, err
	}
	if strings.TrimSpace(payload.OutTradeNo) == "" {
		return Notify{}, errors.New("out_trade_no required")
	}
	if payload.AmountCent <= 0 {
		return Notify{}, errors.New("amount_cent required")
	}
	return Notify{
		Channel:       channel,
		OutTradeNo:    payload.OutTradeNo,
		TransactionID: payload.TransactionID,
		AmountCent:    payload.AmountCent,
		Status:        payload.Status,
		Raw:           body,
	}, nil
}

func (Mock) Query(_ context.Context, req QueryRequest) (QueryResult, error) {
	// Mock 以本地状态为准，保证对账在无真实渠道时仍能跑通。
	return QueryResult{
		Paid:          strings.EqualFold(req.LocalStatus, "paid"),
		TransactionNo: req.TransactionNo,
		AmountCent:    req.AmountCent,
	}, nil
}

func (Mock) Refund(_ context.Context, req RefundRequest) (RefundResult, error) {
	return RefundResult{ChannelRefundNo: "MOCKRF" + strings.TrimPrefix(req.RefundNo, "RF"), Succeeded: true}, nil
}

// SignBody 计算回调验签串，供 Mock 渠道与测试复用。
func SignBody(body []byte) string {
	mac := hmac.New(sha256.New, paySecret())
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// SignText 计算文本签名。
func SignText(text string) string {
	return SignBody([]byte(text))
}
