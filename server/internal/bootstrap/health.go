package bootstrap

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/dialect"
	"recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
)

func init() {
	Register("health", registerHealth)
}

func registerHealth(group *ghttp.RouterGroup) {
	group.GET("/healthz", healthz)
	group.GET("/readyz", readyz)
}

// healthz 只证明进程存活，不依赖数据库。
func healthz(r *ghttp.Request) {
	info, _ := tenantctx.From(r.Context())
	resp.Success(r, g.Map{
		"status": "ok",
		"tenant": info.Code,
		"time":   time.Now().Format(time.RFC3339),
	})
}

// readyz 检查主库与认证共享缓存连通性；任一不可用时返回 503。
// 多实例部署时 Redis 是登录态的一部分，缓存不可用应阻止流量进入。
func readyz(r *ghttp.Request) {
	ctx := r.Context()
	if err := platform.Ping(ctx); err != nil {
		g.Log().Warningf(ctx, "readiness check failed: db=%v", err)
		resp.Write(r, 503, consts.CodeInternal, "not ready", g.Map{"db": "down"})
		return
	}

	cache := cachex.Shared(ctx)
	driver := cachex.DriverOf(cache)
	if err := cachex.Ping(ctx, cache); err != nil {
		g.Log().Warningf(ctx, "readiness check failed: cache driver=%s err=%v", driver, err)
		resp.Write(r, 503, consts.CodeInternal, "not ready", g.Map{
			"db":           "up",
			"cache":        "down",
			"cache_driver": driver,
		})
		return
	}
	resp.Success(r, g.Map{
		"status":       "ready",
		"db":           "up",
		"db_driver":    DriverName(),
		"cache":        "up",
		"cache_driver": driver,
	})
}

// DriverName 返回当前主库方言名称，供启动日志与诊断使用。
func DriverName() string {
	db := g.DB()
	if db == nil {
		return ""
	}
	return dialect.ForDB(db).Name()
}
