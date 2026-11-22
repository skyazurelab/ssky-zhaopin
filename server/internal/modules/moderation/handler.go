package moderation

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apimod "recruit/server/api/v1/moderation"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// queue 处理 GET /admin/v1/moderation/queue。
func (h *handler) queue(r *ghttp.Request) {
	result, err := h.svc.ListQueue(r.Context(), QueueFilter{
		TargetType: r.Get("target_type").String(),
		Keyword:    r.Get("keyword").String(),
		Priority:   r.Get("priority").String(),
		Page:       r.Get("page").Int(),
		PageSize:   r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// records 处理 GET /admin/v1/moderation/records。
func (h *handler) records(r *ghttp.Request) {
	result, err := h.svc.ListRecords(r.Context(), RecordFilter{
		TargetType:  r.Get("target_type").String(),
		TargetID:    r.Get("target_id").String(),
		Status:      r.Get("status").String(),
		ReviewerID:  r.Get("reviewer_id").Int64(),
		CreatedFrom: r.GetQuery("created_from").String(),
		CreatedTo:   r.GetQuery("created_to").String(),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// approve 处理 POST /admin/v1/moderation/{target_type}/{target_id}/approve。
func (h *handler) approve(r *ghttp.Request) {
	var req apimod.ApproveRequest
	if err := decodeOptionalBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Approve(r.Context(), r.Get("target_type").String(), r.Get("target_id").String(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// reject 处理 POST /admin/v1/moderation/{target_type}/{target_id}/reject。
func (h *handler) reject(r *ghttp.Request) {
	var req apimod.RejectRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Reject(r.Context(), r.Get("target_type").String(), r.Get("target_id").String(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// listWords 处理 GET /admin/v1/sensitive-words。
func (h *handler) listWords(r *ghttp.Request) {
	result, err := h.svc.ListWords(r.Context(),
		r.Get("keyword").String(),
		r.Get("category").String(),
		r.Get("level").String(),
		r.Get("enabled").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// createWord 处理 POST /admin/v1/sensitive-words。
func (h *handler) createWord(r *ghttp.Request) {
	var req apimod.SensitiveWordCreateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreateWord(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/sensitive-words/"+strconv.FormatInt(result.ID, 10))
}

// importWords 处理 POST /admin/v1/sensitive-words/import。
func (h *handler) importWords(r *ghttp.Request) {
	var req apimod.SensitiveWordImportRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ImportWords(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// testWords 处理 POST /admin/v1/sensitive-words/test。
func (h *handler) testWords(r *ghttp.Request) {
	var req apimod.SensitiveWordTestRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.TestWords(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// updateWord 处理 PATCH /admin/v1/sensitive-words/{id}。
func (h *handler) updateWord(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apimod.SensitiveWordUpdateRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdateWord(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// deleteWord 处理 DELETE /admin/v1/sensitive-words/{id}。
func (h *handler) deleteWord(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	if err := h.svc.DeleteWord(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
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

// decodeOptionalBody 允许空请求体，用于 approve 这类 body 可省略的接口。
func decodeOptionalBody(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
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
