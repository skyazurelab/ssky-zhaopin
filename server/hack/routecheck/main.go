// Command routecheck 打印当前已注册的全部路由（METHOD,PATH），供契约对齐校验使用。
//
// 用法：cd server && go run ./hack/routecheck > routes.csv
package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/middleware"

	// 业务模块通过 init() 自注册路由。
	_ "recruit/server/internal/modules/activity"
	_ "recruit/server/internal/modules/adminusers"
	_ "recruit/server/internal/modules/agreement"
	_ "recruit/server/internal/modules/application"
	_ "recruit/server/internal/modules/article"
	_ "recruit/server/internal/modules/auth"
	_ "recruit/server/internal/modules/banner"
	_ "recruit/server/internal/modules/catalog"
	_ "recruit/server/internal/modules/company"
	_ "recruit/server/internal/modules/conversation"
	_ "recruit/server/internal/modules/feedback"
	_ "recruit/server/internal/modules/files"
	_ "recruit/server/internal/modules/home"
	_ "recruit/server/internal/modules/interview"
	_ "recruit/server/internal/modules/jobfair"
	_ "recruit/server/internal/modules/jobpost"
	_ "recruit/server/internal/modules/jobseeker"
	_ "recruit/server/internal/modules/moderation"
	_ "recruit/server/internal/modules/notification"
	_ "recruit/server/internal/modules/order"
	_ "recruit/server/internal/modules/platform"
	_ "recruit/server/internal/modules/resume"
	_ "recruit/server/internal/modules/system"
)

func main() {
	s := g.Server("routecheck")
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.SetAccessLogEnabled(false)
	s.SetLogStdout(false)
	s.SetOpenApiPath("")
	s.SetSwaggerPath("")
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.CORS,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Permission,
			middleware.Audit,
		)
		bootstrap.Build(group)
	})

	// 路由分组在 Start 时才合并进路由表，这里短暂启动后立即读取。
	go func() {
		_ = s.Start()
	}()
	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedAddress() == "" && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	// 路由表在 Start 过程中合并，等待其稳定后再读取。
	time.Sleep(time.Second)

	lines := make([]string, 0, 256)
	debug := os.Getenv("ROUTECHECK_DEBUG") != ""
	for _, item := range s.GetRoutes() {
		if debug {
			method := ""
			if item.Handler != nil && item.Handler.Router != nil {
				method = item.Handler.Router.Method
			}
			fmt.Fprintf(os.Stderr, "DEBUG type=%s route=%s method=%s\n", item.Type, item.Route, method)
		}
		if item.Handler == nil || item.Handler.Router == nil {
			continue
		}
		if item.Route == "/*" {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s,%s", item.Handler.Router.Method, item.Route))
	}
	sort.Strings(lines)

	fmt.Println("method,path")
	for _, line := range lines {
		fmt.Println(line)
	}
}
