// Package tenant 定义租户上下文。中间件写入，repository / 日志读取。
package tenant

import (
	"context"
	"strconv"
)

// Info 是当前请求的租户身份。
type Info struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type ctxKey struct{}

// With 把租户信息写入上下文。
func With(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, ctxKey{}, info)
}

// From 读取租户信息。
func From(ctx context.Context) (Info, bool) {
	info, ok := ctx.Value(ctxKey{}).(Info)
	return info, ok
}

// ID 返回当前租户 ID；无上下文时返回 0。
func ID(ctx context.Context) int64 {
	info, ok := From(ctx)
	if !ok {
		return 0
	}
	return info.ID
}

// Key 生成租户级缓存/队列 key：t{tid}:{suffix}。
func Key(ctx context.Context, suffix string) string {
	id := ID(ctx)
	if id <= 0 {
		return "t0:" + suffix
	}
	return "t" + strconv.FormatInt(id, 10) + ":" + suffix
}
