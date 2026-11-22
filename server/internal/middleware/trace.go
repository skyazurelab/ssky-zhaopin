package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/trace"
)

// TraceID 处理链路 ID：优先复用上游合法的 X-Trace-Id，否则生成 ULID；
// 写入请求上下文并回写响应头，供日志、信封与前端排查共用。
func TraceID(r *ghttp.Request) {
	id := strings.TrimSpace(r.Header.Get(trace.HeaderName))
	if !trace.Valid(id) {
		id = trace.New()
	}
	r.SetCtx(trace.With(r.Context(), id))
	r.Response.Header().Set(trace.HeaderName, id)
	r.Middleware.Next()
}
