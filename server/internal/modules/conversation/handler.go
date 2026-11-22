package conversation

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/api/v1/conversations"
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
	result, err := h.svc.ListMine(r.Context(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) openMine(r *ghttp.Request) {
	var request conversations.OpenConversationRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.OpenMine(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	if result.Reused {
		resp.Success(r, result)
		return
	}
	resp.Created(r, result, "")
}

func (h *handler) unreadCount(r *ghttp.Request) {
	result, err := h.svc.UnreadCount(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) listMineMessages(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	limit, err := optionalLimit(r)
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ListMineMessages(r.Context(), id, r.Get("cursor").String(), limit)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) sendMineMessage(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request conversations.SendMessageRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, created, err := h.svc.SendMine(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	if created {
		resp.Created(r, object, "")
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
	var request conversations.MarkConversationReadRequest
	if err = decodeOptionalJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.MarkMineRead(r.Context(), id, request.ThroughMessageID); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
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
	// assignee_id 只用于展示，不参与会话可见性过滤。
	result, err := h.svc.CompanyList(
		r.Context(),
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

func (h *handler) companyOpen(r *ghttp.Request) {
	var request conversations.OpenConversationRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CompanyOpen(r.Context(), request)
	if err != nil {
		r.SetError(err)
		return
	}
	if result.Reused {
		resp.Success(r, result)
		return
	}
	resp.Created(r, result, "")
}

func (h *handler) companyUnreadCount(r *ghttp.Request) {
	result, err := h.svc.CompanyUnreadCount(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companyMessages(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	limit, err := optionalLimit(r)
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CompanyMessages(r.Context(), id, r.Get("cursor").String(), limit)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func (h *handler) companySendMessage(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request conversations.SendMessageRequest
	if err = decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	object, created, err := h.svc.CompanySend(r.Context(), id, request)
	if err != nil {
		r.SetError(err)
		return
	}
	if created {
		resp.Created(r, object, "")
		return
	}
	resp.Success(r, object)
}

func (h *handler) companyMarkRead(r *ghttp.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		r.SetError(err)
		return
	}
	var request conversations.MarkConversationReadRequest
	if err = decodeOptionalJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.CompanyMarkRead(r.Context(), id, request.ThroughMessageID); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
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

func optionalLimit(r *ghttp.Request) (int, error) {
	raw := strings.TrimSpace(r.Get("limit").String())
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > maxMessageLimit {
		return 0, resp.NewError(consts.CodeUnprocessable, "limit 必须为 1-100")
	}
	return value, nil
}
