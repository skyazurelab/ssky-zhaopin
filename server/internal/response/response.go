// Package response 实现统一响应信封 {code,msg,data,trace_id}。
package response

import (
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	"recruit/server/internal/trace"
)

// Body 是所有 JSON 响应的统一信封。
type Body struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
	TraceID string `json:"trace_id"`
}

// Error 是可携带业务错误码的 error，供 handler 通过 r.SetError 返回。
type Error struct {
	Code    int
	Msg     string
	Data    any
	Headers map[string]string
}

// Error 实现 error 接口。
func (e *Error) Error() string { return e.Msg }

// NewError 构造业务错误。
func NewError(code int, msg string) *Error {
	if msg == "" {
		msg = consts.Message(code)
	}
	return &Error{Code: code, Msg: msg}
}

// NewErrorData 构造带附加数据（如字段校验明细）的业务错误。
func NewErrorData(code int, msg string, data any) *Error {
	return &Error{Code: code, Msg: msg, Data: data}
}

// Header 给错误响应附加一个响应头（如 429 的 Retry-After）。
func (e *Error) Header(key, value string) *Error {
	if e.Headers == nil {
		e.Headers = make(map[string]string, 1)
	}
	e.Headers[key] = value
	return e
}

// Success 写 200 + code=0。
func Success(r *ghttp.Request, data any) {
	Write(r, http.StatusOK, consts.CodeOK, consts.Message(consts.CodeOK), data)
}

// Created 写 201 + code=0，并设置 Location。
func Created(r *ghttp.Request, data any, location string) {
	if location != "" {
		r.Response.Header().Set("Location", location)
	}
	Write(r, http.StatusCreated, consts.CodeOK, consts.Message(consts.CodeOK), data)
}

// NoContent 写 204，不带信封（API 规范中唯一的例外）。
func NoContent(r *ghttp.Request) {
	r.Response.Header().Del("Content-Type")
	r.Response.Status = http.StatusNoContent
	r.Response.WriteHeader(http.StatusNoContent)
}

// Fail 按错误码映射 HTTP 状态并写错误信封。
func Fail(r *ghttp.Request, code int, msg string) {
	FailData(r, code, msg, nil)
}

// FailData 写带数据的错误信封。
func FailData(r *ghttp.Request, code int, msg string, data any) {
	if msg == "" {
		msg = consts.Message(code)
	}
	Write(r, consts.HTTPStatus(code), code, msg, data)
}

// Abort 写错误信封并终止后续处理。
func Abort(r *ghttp.Request, code int, msg string) {
	Fail(r, code, msg)
	r.Exit()
}

// Write 写指定 HTTP 状态与业务码。204 遵循无信封约定。
func Write(r *ghttp.Request, httpStatus, code int, msg string, data any) {
	if httpStatus == http.StatusNoContent {
		NoContent(r)
		return
	}
	body := Body{
		Code:    code,
		Msg:     msg,
		Data:    data,
		TraceID: traceIDFor(r),
	}
	r.Response.Header().Set("Content-Type", "application/json; charset=utf-8")
	r.Response.WriteHeader(httpStatus)
	r.Response.WriteJson(body)
}

// traceIDFor 读取上下文 trace id；没有时兜底生成并回写响应头，保证 trace_id 必返。
func traceIDFor(r *ghttp.Request) string {
	ctx := r.Context()
	id := trace.From(ctx)
	if !trace.Valid(id) {
		id = trace.New()
		r.Response.Header().Set(trace.HeaderName, id)
		return id
	}
	if r.Response.Header().Get(trace.HeaderName) == "" {
		r.Response.Header().Set(trace.HeaderName, id)
	}
	return id
}
