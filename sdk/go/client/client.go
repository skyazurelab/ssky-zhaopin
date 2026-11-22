// Package client 是招聘 SaaS 契约的轻量 Go 客户端。
// 契约见 docs/api/openapi，DTO 见 recruit/sdk/dto（由 tools/sdk/gen_go.py 生成）。
// 这里只做传输与错误映射，业务方法按域自行封装或后续生成。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// 业务错误码，与 docs/api/API-DESIGN.md 保持一致。
const (
	CodeOK           = 0
	CodeInvalidParam = 40001
	CodeUnauthorized = 40101
	CodeForbidden    = 40301
	CodeNotFound     = 40401
	CodeConflict     = 40901
	CodeBusiness     = 42201
	CodeRateLimited  = 42901
	CodeInternal     = 50001
)

// Options 是客户端初始化参数。BaseURL 必须带出租户域名，
// 例如 https://acme.zhaopin.example.com；租户由 Host 解析，不靠请求头。
type Options struct {
	BaseURL string
	// HTTPClient 为空时使用带 15s 超时的默认客户端。
	HTTPClient *http.Client
	// Token 每次请求时调用，便于刷新 access token。
	Token func(ctx context.Context) string
	// Headers 是附加到每个请求的固定头，如 X-Trace-Id。
	Headers map[string]string
}

// Client 是并发安全的。WithToken/WithHeader 返回副本，不修改原实例。
type Client struct {
	baseURL string
	http    *http.Client
	token   func(ctx context.Context) string
	headers map[string]string
}

// Ptr 返回指向 v 的指针，用于给可选查询参数赋值（false、0 与未设置语义不同）。
func Ptr[T any](v T) *T { return &v }

// pathValue 把路径参数格式化成 URL 安全的一段。
func pathValue(value any) string {
	switch typed := value.(type) {
	case string:
		return url.PathEscape(typed)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	default:
		return url.PathEscape(fmt.Sprint(typed))
	}
}

// Query 是查询参数集合。nil 与空字符串会被跳过，切片会展开成重复 key。
type Query map[string]any

// RequestOption 用于单次请求覆盖行为。
type RequestOption func(*requestOptions)

type requestOptions struct {
	headers map[string]string
}

// Idempotent 设置 Idempotency-Key。资金、投递、退款类 POST 必填。
func Idempotent(key string) RequestOption {
	return func(o *requestOptions) {
		o.headers["Idempotency-Key"] = key
	}
}

// Header 追加或覆盖一个请求头。
func Header(key, value string) RequestOption {
	return func(o *requestOptions) {
		o.headers[key] = value
	}
}

// ApiError 是服务端返回的业务错误或非 2xx 响应。
type ApiError struct {
	Status  int
	Code    int
	Message string
	TraceID string
	Data    json.RawMessage
}

func (e *ApiError) Error() string {
	if e.TraceID != "" {
		return fmt.Sprintf("api error: status=%d code=%d msg=%s trace_id=%s", e.Status, e.Code, e.Message, e.TraceID)
	}
	return fmt.Sprintf("api error: status=%d code=%d msg=%s", e.Status, e.Code, e.Message)
}

// AsApiError 判断错误是否来自服务端响应。
func AsApiError(err error) (*ApiError, bool) {
	var apiErr *ApiError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// New 创建客户端，BaseURL 末尾斜杠会被去掉。
func New(options Options) *Client {
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	headers := make(map[string]string, len(options.Headers))
	for key, value := range options.Headers {
		headers[key] = value
	}
	return &Client{
		baseURL: strings.TrimRight(options.BaseURL, "/"),
		http:    httpClient,
		token:   options.Token,
		headers: headers,
	}
}

// WithToken 返回使用固定 token 的副本。
func (c *Client) WithToken(token string) *Client {
	clone := c.clone()
	clone.token = func(context.Context) string { return token }
	return clone
}

// WithHeader 返回附加固定头的副本。
func (c *Client) WithHeader(key, value string) *Client {
	clone := c.clone()
	clone.headers[key] = value
	return clone
}

func (c *Client) clone() *Client {
	headers := make(map[string]string, len(c.headers))
	for key, value := range c.headers {
		headers[key] = value
	}
	return &Client{baseURL: c.baseURL, http: c.http, token: c.token, headers: headers}
}

// Get 发起 GET 请求。
func (c *Client) Get(ctx context.Context, path string, query Query, out any, opts ...RequestOption) error {
	return c.Do(ctx, http.MethodGet, path, query, nil, out, opts...)
}

// Post 发起 POST 请求。
func (c *Client) Post(ctx context.Context, path string, body any, out any, opts ...RequestOption) error {
	return c.Do(ctx, http.MethodPost, path, nil, body, out, opts...)
}

// Put 发起 PUT 请求，语义为整体替换。
func (c *Client) Put(ctx context.Context, path string, body any, out any, opts ...RequestOption) error {
	return c.Do(ctx, http.MethodPut, path, nil, body, out, opts...)
}

// Patch 发起 PATCH 请求，语义为部分更新。
func (c *Client) Patch(ctx context.Context, path string, body any, out any, opts ...RequestOption) error {
	return c.Do(ctx, http.MethodPatch, path, nil, body, out, opts...)
}

// Delete 发起 DELETE 请求。协议约定 DELETE 不携带请求体，
// 需要理由一类参数时走查询参数。
func (c *Client) Delete(ctx context.Context, path string, query Query, out any, opts ...RequestOption) error {
	return c.Do(ctx, http.MethodDelete, path, query, nil, out, opts...)
}

// Do 发起一次请求并把 data 解到 out。out 为 nil 时忽略响应体。
// 统一信封 {code,msg,data,trace_id} 会被自动拆包；非信封响应（如文件流）
// 直接解到 out。
func (c *Client) Do(ctx context.Context, method, path string, query Query, body, out any, opts ...RequestOption) error {
	options := requestOptions{headers: map[string]string{}}
	for _, opt := range opts {
		opt(&options)
	}

	target := c.baseURL + path + encodeQuery(query)
	payload, contentType, err := encodeBody(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, value := range c.headers {
		req.Header.Set(key, value)
	}
	if c.token != nil {
		if token := c.token(ctx); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	for key, value := range options.headers {
		req.Header.Set(key, value)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return decodeResponse(resp, raw, out)
}

func encodeQuery(query Query) string {
	if len(query) == 0 {
		return ""
	}
	values := url.Values{}
	for key, value := range query {
		appendQuery(values, key, value)
	}
	encoded := values.Encode()
	if encoded == "" {
		return ""
	}
	return "?" + encoded
}

func appendQuery(values url.Values, key string, value any) {
	switch typed := value.(type) {
	case nil:
		return
	case string:
		if typed != "" {
			values.Add(key, typed)
		}
	case []string:
		for _, item := range typed {
			if item != "" {
				values.Add(key, item)
			}
		}
	case []int:
		for _, item := range typed {
			values.Add(key, strconv.Itoa(item))
		}
	case []int64:
		for _, item := range typed {
			values.Add(key, strconv.FormatInt(item, 10))
		}
	case bool:
		values.Add(key, strconv.FormatBool(typed))
	case int:
		values.Add(key, strconv.Itoa(typed))
	case int64:
		values.Add(key, strconv.FormatInt(typed, 10))
	case float64:
		values.Add(key, strconv.FormatFloat(typed, 'f', -1, 64))
	case fmt.Stringer:
		values.Add(key, typed.String())
	default:
		values.Add(key, fmt.Sprint(typed))
	}
}

func encodeBody(body any) (io.Reader, string, error) {
	if body == nil {
		return nil, "", nil
	}
	switch typed := body.(type) {
	case io.Reader:
		return typed, "", nil
	case []byte:
		return bytes.NewReader(typed), "application/octet-stream", nil
	}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, "", fmt.Errorf("encode request body: %w", err)
	}
	return bytes.NewReader(data), "application/json", nil
}

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

func decodeResponse(resp *http.Response, raw []byte, out any) error {
	if resp.StatusCode == http.StatusNoContent || len(raw) == 0 {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return &ApiError{Status: resp.StatusCode, Code: resp.StatusCode, Message: resp.Status}
		}
		return nil
	}

	var env envelope
	isEnvelope := json.Valid(raw) && json.Unmarshal(raw, &env) == nil && hasEnvelopeShape(raw)
	if isEnvelope {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 || env.Code != CodeOK {
			code := env.Code
			if code == CodeOK {
				code = resp.StatusCode
			}
			message := env.Msg
			if message == "" {
				message = resp.Status
			}
			return &ApiError{Status: resp.StatusCode, Code: code, Message: message, TraceID: env.TraceID, Data: env.Data}
		}
		if out == nil || len(env.Data) == 0 || string(env.Data) == "null" {
			return nil
		}
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("decode response data: %w", err)
		}
		return nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &ApiError{Status: resp.StatusCode, Code: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response body: %w", err)
	}
	return nil
}

// hasEnvelopeShape 判断响应是否真的是统一信封，避免把业务对象里的
// 同名字段误判成信封。
func hasEnvelopeShape(raw []byte) bool {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	_, hasCode := probe["code"]
	_, hasMsg := probe["msg"]
	return hasCode && hasMsg
}
