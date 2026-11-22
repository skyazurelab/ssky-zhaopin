package integration_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/cachex"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	resp "recruit/server/internal/response"
	"recruit/server/internal/session"
	"recruit/server/internal/trace"

	_ "recruit/server/internal/modules/auth"
	_ "recruit/server/internal/modules/jobpost"
)

// TestSessionGuardFailsClosedWhenStateUnavailable 锁定故障语义：
// 共享缓存读失败时必须 503，不能把“读不到吊销/版本”当成放行。
func TestSessionGuardFailsClosedWhenStateUnavailable(t *testing.T) {
	t.Setenv("RECRUIT_JWT_SECRET", "{{SECRET_f8m3q6z1}}failure")
	middleware.SetTenantResolver(resolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	server := miniredis.RunT(t)
	redis, err := gredis.New(&gredis.Config{
		Address:      server.Addr(),
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("new redis client: %v", err)
	}
	previous := session.Default()
	session.SetDefaultStore(session.NewStore(cachex.NewRedis(redis)))
	t.Cleanup(func() { session.SetDefaultStore(previous) })

	s := g.Server("session-failure-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.CORS,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Session,
			middleware.Permission,
			middleware.Audit,
		)
		group.GET("/api/v1/state-route", func(r *ghttp.Request) {
			resp.Success(r, g.Map{"ok": true})
		})
		bootstrap.Build(group)
	})
	if err = s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })

	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())

	token, err := authn.Issue(authn.NewClaims(1, "1", consts.ScopeApp, "jti-failure", 0, time.Now().Add(time.Hour)), []byte("{{SECRET_f8m3q6z1}}failure"))
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	call := func() int {
		req, reqErr := http.NewRequest(http.MethodGet, base+"/api/v1/state-route", nil)
		if reqErr != nil {
			t.Fatalf("new request: %v", reqErr)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, reqErr := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if reqErr != nil {
			t.Fatalf("do request: %v", reqErr)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}

	if code := call(); code != http.StatusOK {
		t.Fatalf("before failure status = %d, want 200", code)
	}

	server.SetError("LOADING Redis is loading the dataset in memory")
	if code := call(); code != http.StatusServiceUnavailable {
		t.Fatalf("after failure status = %d, want 503", code)
	}
}
