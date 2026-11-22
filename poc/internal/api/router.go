package api

import (
	"net"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"recruit-saas-poc/internal/auth"
	"recruit-saas-poc/internal/repo"
	"recruit-saas-poc/internal/tenant"
)

type tenantRow struct {
	Id     int64  `orm:"id"`
	Code   string `orm:"code"`
	Name   string `orm:"name"`
	Domain string `orm:"domain"`
}

func Register(s *ghttp.Server) {
	s.Use(tenantMiddleware, authMiddleware)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/healthz", health)
		group.POST("/api/v1/auth/login", login)
		group.GET("/api/v1/jobs", listJobs)
		group.POST("/api/v1/jobs", createJob)
		group.GET("/api/v1/jobs/:id", getJob)
	})
}

func write(r *ghttp.Request, code int, msg string, data any) {
	r.Response.WriteJson(g.Map{"code": code, "msg": msg, "data": data})
}

func fail(r *ghttp.Request, code int, msg string) {
	write(r, code, msg, nil)
}

func tenantMiddleware(r *ghttp.Request) {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	var t tenantRow
	_ = repo.DB().Model("tenant").Where("domain", host).Scan(&t)
	if t.Id == 0 {
		if code := strings.TrimSpace(r.Header.Get("X-Tenant")); code != "" {
			_ = repo.DB().Model("tenant").Where("code", code).Scan(&t)
		}
	}
	if t.Id == 0 {
		_ = repo.DB().Model("tenant").Where("id", 1).Scan(&t)
	}
	if t.Id == 0 {
		fail(r, 503, "tenant not resolved")
		return
	}
	r.SetCtx(tenant.With(r.Context(), tenant.Info{ID: t.Id, Code: t.Code}))
	r.Middleware.Next()
}

func authMiddleware(r *ghttp.Request) {
	path := r.URL.Path
	if path == "/healthz" || path == "/api/v1/auth/login" {
		r.Middleware.Next()
		return
	}
	raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if raw == "" {
		fail(r, 401, "missing token")
		return
	}
	claims, err := auth.Parse(raw)
	info, _ := tenant.From(r.Context())
	if err != nil || claims.TenantID != info.ID {
		fail(r, 401, "token does not match tenant")
		return
	}
	r.Middleware.Next()
}

func health(r *ghttp.Request) {
	info, _ := tenant.From(r.Context())
	write(r, 0, "ok", g.Map{"tenant": info.Code, "db": "up"})
}

func login(r *ghttp.Request) {
	var in struct {
		Mobile string `json:"mobile"`
	}
	_ = r.Parse(&in)
	info, _ := tenant.From(r.Context())
	token, err := auth.Issue(info.ID, 1, 2*time.Hour)
	if err != nil {
		fail(r, 500, err.Error())
		return
	}
	write(r, 0, "ok", g.Map{"token": token, "tenant": info.Code, "mobile": in.Mobile})
}

func listJobs(r *ghttp.Request) {
	jobs, err := repo.ListJobs(r.Context())
	if err != nil {
		fail(r, 500, err.Error())
		return
	}
	write(r, 0, "ok", jobs)
}

func createJob(r *ghttp.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if err := r.Parse(&in); err != nil {
		fail(r, 400, err.Error())
		return
	}
	id, err := repo.CreateJob(r.Context(), in.Title)
	if err != nil {
		fail(r, 400, err.Error())
		return
	}
	write(r, 0, "ok", g.Map{"id": id})
}

func getJob(r *ghttp.Request) {
	id := r.Get("id").Int64()
	job, err := repo.GetJob(r.Context(), id)
	if err != nil {
		fail(r, 500, err.Error())
		return
	}
	if job == nil {
		fail(r, 404, "job not found")
		return
	}
	write(r, 0, "ok", job)
}
