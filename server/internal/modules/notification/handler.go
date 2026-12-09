package notification

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/notifications"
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
	isRead, err := optionalBool(r, "is_read")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListMine(
		r.Context(),
		r.Get("type").String(),
		isRead,
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) unreadCount(r *ghttp.Request) {
	result, err := h.svc.UnreadCount(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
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

func (h *handler) markMineRead(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.MarkMineRead(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) markMineAllRead(r *ghttp.Request) {
	var request notifications.MarkAllReadRequest
	if err := decodeOptionalJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.MarkMineAllRead(r.Context(), request.Type)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

func (h *handler) companyList(r *ghttp.Request) {
	unreadOnly, err := optionalBool(r, "unread_only")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CompanyList(
		r.Context(),
		r.Get("type").String(),
		unreadOnly != nil && *unreadOnly,
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyUnreadCount(r *ghttp.Request) {
	result, err := h.svc.CompanyUnreadCount(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyMarkRead(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.CompanyMarkRead(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

func (h *handler) companyReadAll(r *ghttp.Request) {
	var request notifications.MarkAllReadRequest
	if err := decodeOptionalJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CompanyReadAll(r.Context(), request.Type)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(), AdminListQuery{
		Status:      r.Get("status").String(),
		TargetType:  r.Get("target_type").Int(),
		CreatedFrom: r.Get("created_from").String(),
		CreatedTo:   r.Get("created_to").String(),
		Page:        r.Get("page").Int(),
		PageSize:    r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminSend(r *ghttp.Request) {
	var request notifications.NotificationSendRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, taskID, err := h.svc.Send(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	if taskID != "" {
		resp.Write(r, http.StatusAccepted, consts.CodeOK, "accepted", notifications.TaskAccepted{TaskID: taskID})
		return
	}
	resp.Created(r, object, "")
}

func (h *handler) adminListAnnouncements(r *ghttp.Request) {
	result, err := h.svc.AdminAnnouncements(r.Context(), AnnouncementQuery{
		Status:     r.Get("status").String(),
		TargetType: r.Get("target_type").Int(),
		Keyword:    r.Get("keyword").String(),
		Page:       r.Get("page").Int(),
		PageSize:   r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminCreateAnnouncement(r *ghttp.Request) {
	var request notifications.AnnouncementCreateRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminCreateAnnouncement(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, "")
}

func (h *handler) adminUpdateAnnouncement(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request notifications.AnnouncementUpdateRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminUpdateAnnouncement(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) adminPublishAnnouncement(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request notifications.AnnouncementPublishRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.AdminPublishAnnouncement(r.Context(), id, request.Action)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

func (h *handler) adminTemplates(r *ghttp.Request) {
	enabled, err := optionalBool(r, "enabled")
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AdminTemplates(
		r.Context(),
		r.Get("code").String(),
		r.Get("channel").String(),
		enabled,
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) adminSaveTemplate(r *ghttp.Request) {
	code := strings.TrimSpace(r.Get("code").String())
	var request notifications.NotificationTemplateUpdateRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.SaveTemplate(r.Context(), code, request)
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

func decodeOptionalJSON(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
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
