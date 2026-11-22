package main

import (
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"recruit-saas-poc/internal/api"
	"recruit-saas-poc/internal/repo"
)

func main() {
	ctx := gctx.New()
	if err := repo.Migrate(ctx); err != nil {
		g.Log().Fatal(ctx, err)
	}
	s := g.Server()
	api.Register(s)
	s.Run()
}
