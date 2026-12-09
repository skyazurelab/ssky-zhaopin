package jobfair

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	apijf "recruit/server/api/v1/jobfair"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listPublished 处理 GET /api/v1/job-fairs。
func (h *handler) listPublished(r *ghttp.Request) {
	result, err := h.svc.ListPublished(r.Context(),
		r.Get("type").String(),
		r.Get("city").String(),
		r.Get("upcoming").Bool(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// getDetail 处理 GET /api/v1/job-fairs/{id}。
func (h *handler) getDetail(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetDetail(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// signup 处理 POST /api/v1/job-fairs/{id}/signup。
func (h *handler) signup(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apijf.SignupRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, created, err := h.svc.Signup(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	if created {
		resp.Created(r, result, "")
		return
	}
	resp.Success(r, result)
}

// cancelSignup 处理 DELETE /api/v1/job-fairs/{id}/signup。
func (h *handler) cancelSignup(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err := h.svc.CancelSignup(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// adminList 处理 GET /admin/v1/job-fairs。
func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(), AdminFilter{
		Status:   r.Get("status").String(),
		Type:     r.Get("type").String(),
		Keyword:  r.Get("keyword").String(),
		Page:     r.Get("page").Int(),
		PageSize: r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminCreate 处理 POST /admin/v1/job-fairs。
func (h *handler) adminCreate(r *ghttp.Request) {
	var req apijf.UpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/job-fairs/"+strconv.FormatInt(result.ID, 10))
}

// adminGet 处理 GET /admin/v1/job-fairs/{id}。
func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminUpdate 处理 PATCH /admin/v1/job-fairs/{id}。
func (h *handler) adminUpdate(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apijf.UpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminSignups 处理 GET /admin/v1/job-fairs/{id}/signups。
func (h *handler) adminSignups(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListSignups(r.Context(), id, SignupFilter{
		Status:   r.Get("status").String(),
		Source:   r.Get("source").String(),
		Keyword:  r.Get("keyword").String(),
		Page:     r.Get("page").Int(),
		PageSize: r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminExportSignups 处理 GET /admin/v1/job-fairs/{id}/signups/export，直接输出 CSV。
func (h *handler) adminExportSignups(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	rows, err := h.svc.ExportSignups(r.Context(), id, SignupFilter{
		Status:  r.Get("status").String(),
		Source:  r.Get("source").String(),
		Keyword: r.Get("keyword").String(),
	})
	if err != nil {
		r.SetError(err)
		return
	}

	filename := fmt.Sprintf("job-fair-%d-signups-%s.csv", id, time.Now().In(cst).Format("20060102"))
	r.Response.Header().Set("Content-Type", "text/csv; charset=utf-8")
	r.Response.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	r.Response.Header().Set("Cache-Control", "no-store")
	r.Response.WriteHeader(http.StatusOK)

	if _, err = r.Response.Writer.Write([]byte("\uFEFF")); err != nil {
		return
	}
	w := csv.NewWriter(r.Response.Writer)
	_ = w.Write([]string{"报名ID", "姓名", "手机号", "状态", "来源", "简历ID", "公司", "意向岗位", "备注", "报名时间"})
	for _, row := range rows {
		_ = w.Write([]string{
			strconv.FormatInt(row.ID, 10),
			row.Name,
			row.Phone,
			row.Status,
			signupSource(row.Source),
			formatExportInt(row.ResumeID),
			row.CompanyName,
			row.PositionIntent,
			row.Remark,
			formatExportTime(row.CreatedAt),
		})
	}
	w.Flush()
}

func formatExportInt(value int64) string {
	if value <= 0 {
		return ""
	}
	return strconv.FormatInt(value, 10)
}

func formatExportTime(value string) string {
	formatted := formatDBTime(value)
	if formatted == "" {
		return ""
	}
	if parsed, err := time.Parse(time.RFC3339, formatted); err == nil {
		return parsed.In(cst).Format("2006-01-02 15:04:05")
	}
	return formatted
}

func decodeBody(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeNotFound, "资源不存在")
	}
	return id, nil
}
