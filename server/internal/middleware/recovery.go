package middleware

import (
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

// Recovery 是最外层中间件。GoFrame 内部会捕获 handler panic 并转成 error，
// 这里再做一层兜底，保证任何情况下都返回统一信封与 trace_id。
func Recovery(r *ghttp.Request) {
	defer func() {
		if recovered := recover(); recovered != nil {
			g.Log().Errorf(r.Context(), "panic recovered: %v\n%s", recovered, debug.Stack())
			r.Response.ClearBuffer()
			resp.Fail(r, consts.CodeInternal, consts.Message(consts.CodeInternal))
		}
	}()

	r.Middleware.Next()

	// Response 中间件正常情况下已消费错误；这里兜底处理它之外的异常路径。
	if err := r.GetError(); err != nil {
		r.SetError(nil)
		r.Response.ClearBuffer()
		var apiErr *resp.Error
		if errors.As(err, &apiErr) {
			for key, value := range apiErr.Headers {
				r.Response.Header().Set(key, value)
			}
			resp.FailData(r, apiErr.Code, apiErr.Msg, apiErr.Data)
			return
		}
		g.Log().Errorf(r.Context(), "unhandled request error: %s", fmt.Sprint(err))
		resp.Fail(r, consts.CodeInternal, consts.Message(consts.CodeInternal))
	}
}
