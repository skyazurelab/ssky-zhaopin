package middleware

import (
	"errors"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

// Response 统一错误出口：
//   - handler 通过 r.SetError 返回 *response.Error 时，按其业务码映射 HTTP 状态；
//   - 其它错误统一 50001，不把内部细节透出给客户端；
//   - 已经写入的响应体会被清除，避免半截 JSON。
func Response(r *ghttp.Request) {
	r.Middleware.Next()

	err := r.GetError()
	if err == nil {
		return
	}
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

	g.Log().Errorf(r.Context(), "unhandled request error: %+v", err)
	resp.Fail(r, consts.CodeInternal, consts.Message(consts.CodeInternal))
}
