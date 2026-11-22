package home

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// getHome 处理 GET /api/v1/home。
//
// 参数越界返回 400（契约只声明 400），区块内部的失败由 service 降级。
func (h *handler) getHome(r *ghttp.Request) {
	cityCode := strings.TrimSpace(r.Get("city_code").String())
	if cityCode != "" && !isCityCode(cityCode) {
		r.SetError(resp.NewError(consts.CodeBadRequest, "city_code 必须为 6 位数字"))
		return
	}

	jobLimit, err := parseIntQuery(r, "job_limit", 10, 1, 20)
	if err != nil {
		r.SetError(err)
		return
	}
	articleLimit, err := parseIntQuery(r, "article_limit", 5, 1, 10)
	if err != nil {
		r.SetError(err)
		return
	}

	result, err := h.svc.Get(r.Context(), cityCode, jobLimit, articleLimit)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func isCityCode(value string) bool {
	if len(value) != 6 {
		return false
	}
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// parseIntQuery 读取整数查询参数；缺省用 defaultValue，越界返回 400。
func parseIntQuery(r *ghttp.Request, name string, defaultValue, min, max int) (int, error) {
	raw := strings.TrimSpace(r.Get(name).String())
	if raw == "" {
		return defaultValue, nil
	}
	value := r.Get(name).Int()
	if value < min || value > max {
		return 0, resp.NewError(consts.CodeBadRequest, name+" 超出允许范围")
	}
	return value, nil
}
