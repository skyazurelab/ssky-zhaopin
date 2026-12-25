package main

import (
	"context"
	"net/http"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	_ "recruit/server/internal/dbcfg/dmdriver"
	_ "recruit/server/internal/dbcfg/opengaussdriver"
	"recruit/server/internal/jobs"
	"recruit/server/internal/middleware"
	resp "recruit/server/internal/response"
	// 业务模块通过 init() 自注册路由，这里只做空导入。
	_ "recruit/server/internal/modules/auth"
	_ "recruit/server/internal/modules/jobpost"
)

func main() {
	s := g.Server()

	s.Group("/", func(group *ghttp.RouterGroup) {
		// 顺序约束：Recovery 最外层，TraceID 尽早注入链路 ID，Tenant 在 Auth 之前，
		// Permission / Audit 在认证之后。Response 负责错误信封，放在业务中间件之前。
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.CORS,
			middleware.Response,
			middleware.Tenant,
			middleware.Metrics,
			middleware.Auth,
			middleware.Session,
			middleware.TenantLifecycle,
			middleware.Permission,
			middleware.Audit,
		)
		bootstrap.Build(group)
	})

	// 未命中路由也返回统一信封与 trace_id。
	s.BindStatusHandler(http.StatusNotFound, func(r *ghttp.Request) {
		// handler 已写出业务信封时（如资源不存在）不再追加，否则响应体会出现两段 JSON。
		if r.Response.BufferLength() > 0 {
			return
		}
		resp.Fail(r, consts.CodeNotFound, "not found")
	})
	s.BindStatusHandler(http.StatusMethodNotAllowed, func(r *ghttp.Request) {
		if r.Response.BufferLength() > 0 {
			return
		}
		resp.Write(r, http.StatusMethodNotAllowed, consts.CodeBadRequest, "method not allowed", nil)
	})

	if err := jobs.RegisterTenantLifecycle(context.Background()); err != nil {
		g.Log().Fatalf(context.Background(), "register tenant lifecycle jobs: %v", err)
	}
	if err := jobs.RegisterSubscriptionReminder(context.Background()); err != nil {
		g.Log().Fatalf(context.Background(), "register subscription reminder job: %v", err)
	}
	if err := jobs.RegisterQuotaUsageCollector(context.Background()); err != nil {
		g.Log().Fatalf(context.Background(), "register package quota usage job: %v", err)
	}
	if err := jobs.RegisterPurgeJob(context.Background()); err != nil {
		g.Log().Fatalf(context.Background(), "register job post purge job: %v", err)
	}
	if err := jobs.RegisterSubscriptionExpiry(context.Background()); err != nil {
		g.Log().Fatalf(context.Background(), "register subscription expiry job: %v", err)
	}

	if name := bootstrap.DriverName(); name != "" {
		g.Log().Infof(context.Background(), "database dialect=%s", name)
	}

	s.Run()
}
