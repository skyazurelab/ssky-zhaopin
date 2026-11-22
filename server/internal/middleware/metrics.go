package middleware

import (
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/metrics"
	tenantctx "recruit/server/internal/tenant"
)

// Metrics 记录每个请求的租户、路由模板、状态段与耗时。
// 挂在 Tenant 之后，才能拿到租户编码；路由模板取已匹配的 Router.Uri，
// 避免把路径里的真实 ID 变成高基数标签。
func Metrics(r *ghttp.Request) {
	start := time.Now()
	r.Middleware.Next()

	route := "/unmatched"
	if r.Router != nil && r.Router.Uri != "" {
		route = r.Router.Uri
	}
	info, _ := tenantctx.From(r.Context())
	metrics.Observe(info.Code, r.Method, route, r.Response.Status, time.Since(start))
}
