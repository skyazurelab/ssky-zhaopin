package middleware

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/authn"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

var auditLogger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

// SetAuditLogger 允许测试或部署替换审计日志输出。
func SetAuditLogger(logger *slog.Logger) {
	if logger == nil {
		auditLogger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
		return
	}
	auditLogger = logger
}

// Audit 输出结构化操作日志，包含 tenant_id / trace_id / 操作人 / 权限码等字段。
// 平台代操作（impersonate）时同时记录 act_by 与 imp，责任归属看审计层。
func Audit(r *ghttp.Request) {
	if isOperationalPath(r.URL.Path) {
		r.Middleware.Next()
		return
	}

	start := time.Now()
	r.Middleware.Next()

	ctx := r.Context()
	info, _ := tenantctx.From(ctx)
	principal, _ := authn.PrincipalFrom(ctx)

	result := "success"
	if r.Response.Status >= 400 {
		result = "failed"
	}

	attrs := []slog.Attr{
		slog.String("event", "audit"),
		slog.String("trace_id", trace.From(ctx)),
		slog.Int64("tenant_id", info.ID),
		slog.String("tenant_code", info.Code),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.Int("http_status", r.Response.Status),
		slog.String("result", result),
		slog.String("permission_code", PermissionCode(ctx)),
		slog.String("operator", principal.Subject),
		slog.String("operator_scope", principal.Scope),
		slog.String("ip", r.GetClientIp()),
		slog.Int64("duration_ms", time.Since(start).Milliseconds()),
	}
	if principal.ActBy > 0 {
		attrs = append(attrs,
			slog.Int64("act_by", principal.ActBy),
			slog.String("impersonation", principal.Impersonation),
			slog.Bool("readonly", principal.Readonly),
		)
	}

	auditLogger.LogAttrs(context.WithoutCancel(ctx), slog.LevelInfo, "request", attrs...)
}
