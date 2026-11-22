// Package consts 存放跨层共享的常量：错误码、状态值、分页约定。
package consts

import "net/http"

// 业务错误码。HTTP 状态码同时保持正确，见 docs/api/API-DESIGN.md §4。
const (
	CodeOK              = 0
	CodeBadRequest      = 40001
	CodeUnauthorized    = 40101
	CodeForbidden       = 40301
	CodeNotFound        = 40401
	CodeConflict        = 40901
	CodePayloadTooLarge = 41301
	CodeUnprocessable   = 42201
	CodeTooMany         = 42901
	CodeInternal        = 50001
)

// DefaultMessages 是错误码的默认文案，调用方仍可传自定义 msg。
var DefaultMessages = map[int]string{
	CodeOK:              "ok",
	CodeBadRequest:      "bad request",
	CodeUnauthorized:    "unauthorized",
	CodeForbidden:       "forbidden",
	CodeNotFound:        "not found",
	CodeConflict:        "conflict",
	CodePayloadTooLarge: "payload too large",
	CodeUnprocessable:   "unprocessable entity",
	CodeTooMany:         "too many requests",
	CodeInternal:        "internal error",
}

// HTTPStatus 把业务错误码映射为 HTTP 状态码。
func HTTPStatus(code int) int {
	switch code {
	case CodeOK:
		return http.StatusOK
	case CodeBadRequest:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodePayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case CodeUnprocessable:
		return http.StatusUnprocessableEntity
	case CodeTooMany:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// Message 返回错误码默认文案。
func Message(code int) string {
	if msg, ok := DefaultMessages[code]; ok {
		return msg
	}
	return DefaultMessages[CodeInternal]
}
