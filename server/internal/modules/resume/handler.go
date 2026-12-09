package resume

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apiresumes "recruit/server/api/v1/resumes"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

func (h *handler) listMine(r *ghttp.Request) {
	result, err := h.svc.ListMine(
		r.Context(),
		r.Get("keyword").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) create(r *ghttp.Request) {
	var request apiresumes.ResumeUpsertRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Create(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, fmt.Sprintf("/api/v1/resumes/%d", object.ID))
}

func (h *handler) getMine(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.GetMine(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) update(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request apiresumes.ResumeUpsertRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Update(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) delete(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.Delete(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) setDefault(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.SetDefault(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) setVisibility(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request apiresumes.VisibilityRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	if request.IsPublic == nil {
		r.SetError(errValidation([]apiresumes.FieldError{{Field: "is_public", Code: "required", Message: "is_public 必填"}}))
		return
	}
	object, err := h.svc.SetVisibility(r.Context(), id, *request.IsPublic)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) addAttachment(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request apiresumes.AddAttachmentRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	attachment, err := h.svc.AddAttachment(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.GetMine(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, fmt.Sprintf("/api/v1/resumes/%d/attachments/%d", id, attachment.ID))
}

func (h *handler) deleteAttachment(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	attachmentID, err := parsePathID(r, "attachmentId")
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.DeleteAttachment(r.Context(), id, attachmentID); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// ---------------------------------------------------------------------------
// 企业人才库
// ---------------------------------------------------------------------------

func (h *handler) listTalents(r *ghttp.Request) {
	result, err := h.svc.ListTalents(r.Context(), TalentQuery{
		Keyword:        r.Get("keyword").String(),
		CityCode:       r.Get("city_code").String(),
		EducationLevel: r.Get("education_level").String(),
		WorkYearsMin:   r.Get("work_years_min").Float64(),
		Gender:         r.Get("gender").String(),
		JobStatus:      r.Get("job_status").String(),
		Sort:           r.Get("sort").String(),
		Page:           r.Get("page").Int(),
		PageSize:       r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) getTalent(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.GetTalent(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

func (h *handler) adminList(r *ghttp.Request) {
	isPublic, err := optionalBool(r, "is_public")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminList(r.Context(), AdminQuery{
		Keyword:  r.Get("keyword").String(),
		Status:   r.Get("status").String(),
		IsPublic: isPublic,
		Page:     r.Get("page").Int(),
		PageSize: r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminGet(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) adminUpdateStatus(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request apiresumes.AdminStatusRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminUpdateStatus(r.Context(), id, request.Status, request.Reason)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// ---------------------------------------------------------------------------
// 参数辅助
// ---------------------------------------------------------------------------

func parsePathID(r *ghttp.Request, key string) (int64, error) {
	id := r.Get(key).Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, key+" 必须为正整数")
	}
	return id, nil
}

func decodeJSON(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

func optionalBool(r *ghttp.Request, key string) (*bool, error) {
	raw := strings.TrimSpace(r.Get(key).String())
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, resp.NewError(consts.CodeBadRequest, key+" 必须是布尔值")
	}
	return &value, nil
}
