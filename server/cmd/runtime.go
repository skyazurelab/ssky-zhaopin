package main

import (
	"context"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/cachex"
	authmodule "recruit/server/internal/modules/auth"
	"recruit/server/internal/session"
)

// initSharedState 在 main 之前完成认证状态的共享化接线。
//
// 顺序要求：必须先于 bootstrap.Build（auth 注册时创建 handler）执行，
// 后续全局 middleware.Session 与 auth 模块才能命中同一个 Store。
// cache.driver=memory 时保持单实例行为；redis 时多实例共享。
func init() {
	ctx := context.Background()
	cache := cachex.Shared(ctx)
	session.SetDefaultStore(session.NewStore(cache))
	authmodule.SetCache(cache)
	g.Log().Infof(ctx, "auth state cache driver=%s", cachex.DriverOf(cache))
}
