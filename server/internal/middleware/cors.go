package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 处理跨域与预检。预检请求直接 204，不带响应信封。
func CORS(r *ghttp.Request) {
	header := r.Response.Header()
	header.Set("Access-Control-Allow-Origin", "*")
	header.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	header.Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Tenant,X-Trace-Id,Idempotency-Key")
	header.Set("Access-Control-Expose-Headers", "X-Trace-Id,Location")
	header.Set("Access-Control-Max-Age", "86400")

	if r.Method == http.MethodOptions {
		r.Response.Status = http.StatusNoContent
		r.Response.WriteHeader(http.StatusNoContent)
		return
	}
	r.Middleware.Next()
}
