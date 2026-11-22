package catalog

import (
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

// dbTimeLayout 与库内 datetime 列一致：UTC、秒级。
const dbTimeLayout = "2006-01-02 15:04:05"

// parseJobID 读取路径参数 job_id；收藏与浏览历史的路径段都叫 job_id。
func parseJobID(r *ghttp.Request) (int64, error) {
	id := r.Get("job_id").Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, "job_id 必须为正整数")
	}
	return id, nil
}

// decodeBody 解析 JSON 请求体；required 为 true 时拒绝空体。
func decodeBody(r *ghttp.Request, pointer any, required bool) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		if required {
			return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
		}
		return nil
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}
