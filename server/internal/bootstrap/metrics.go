package bootstrap

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	resp "recruit/server/internal/response"
)

func init() {
	Register("metrics", registerMetrics)
}

// registerMetrics 暴露 Prometheus 文本指标。默认关闭，部署时用 metrics.enabled 打开。
func registerMetrics(group *ghttp.RouterGroup) {
	group.GET("/metrics", metricsHandler)
}

func metricsHandler(r *ghttp.Request) {
	enabled := false
	if value, err := g.Cfg().Get(r.Context(), "metrics.enabled", false); err == nil && value != nil && !value.IsNil() {
		enabled = value.Bool()
	}
	if !enabled {
		resp.Fail(r, consts.CodeNotFound, "metrics disabled")
		return
	}
	r.Response.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	r.Response.Write(metrics.Render())
}
