// Package trace 负责请求链路 ID（ULID）的生成、校验与上下文传递。
package trace

import "context"

// HeaderName 是链路 ID 的响应头名。入站请求可带同名头复用上游链路。
const HeaderName = "X-Trace-Id"

type ctxKey struct{}

// With 把 trace id 写入上下文。
func With(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// From 从上下文读取 trace id，缺失时返回空串。
func From(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// Ensure 返回上下文中的 trace id；缺失时生成一个新的（仅用于兜底写响应）。
func Ensure(ctx context.Context) string {
	if id := From(ctx); Valid(id) {
		return id
	}
	return New()
}
