package activity

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apiact "recruit/server/api/v1/activity"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// listLiveRooms 处理 GET /api/v1/live-rooms。
func (h *handler) listLiveRooms(r *ghttp.Request) {
	result, err := h.svc.ListLiveRooms(r.Context(), r.Get("status").String(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// getLiveRoom 处理 GET /api/v1/live-rooms/{id}。
func (h *handler) getLiveRoom(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.GetLiveRoom(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// reserve 处理 POST /api/v1/live-rooms/{id}/reserve。
func (h *handler) reserve(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, created, err := h.svc.Reserve(r.Context(), id)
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

// listRedPackets 处理 GET /api/v1/red-packets。
func (h *handler) listRedPackets(r *ghttp.Request) {
	result, err := h.svc.ListRedPackets(r.Context(), r.Get("status").String(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// claimRedPacket 处理 POST /api/v1/red-packets/{id}/claim。
func (h *handler) claimRedPacket(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	result, created, err := h.svc.ClaimRedPacket(r.Context(), id)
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

// distribution 处理 GET /api/v1/distribution。
func (h *handler) distribution(r *ghttp.Request) {
	result, err := h.svc.Distribution(r.Context(), inviteBase(r))
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// records 处理 GET /api/v1/distribution/records。
func (h *handler) records(r *ghttp.Request) {
	result, err := h.svc.MyRecords(r.Context(), r.Get("status").String(), r.Get("page").Int(), r.Get("page_size").Int())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// summary 处理 GET /api/v1/activities/summary。
func (h *handler) summary(r *ghttp.Request) {
	result, err := h.svc.ActivitiesSummary(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminListLive 处理 GET /admin/v1/live-rooms。
func (h *handler) adminListLive(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(), AdminLiveFilter{
		Status:   r.Get("status").String(),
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

// adminCreateLive 处理 POST /admin/v1/live-rooms。
func (h *handler) adminCreateLive(r *ghttp.Request) {
	var req apiact.LiveRoomUpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/live-rooms/"+strconv.FormatInt(result.ID, 10))
}

// adminUpdateLive 处理 PATCH /admin/v1/live-rooms/{id}。
func (h *handler) adminUpdateLive(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiact.LiveRoomUpsertRequest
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

// adminListPacket 处理 GET /admin/v1/red-packets。
func (h *handler) adminListPacket(r *ghttp.Request) {
	result, err := h.svc.AdminListPackets(r.Context(), AdminPacketFilter{
		Status:   r.Get("status").String(),
		Page:     r.Get("page").Int(),
		PageSize: r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminCreatePacket 处理 POST /admin/v1/red-packets。
func (h *handler) adminCreatePacket(r *ghttp.Request) {
	var req apiact.RedPacketUpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.CreatePacket(r.Context(), req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, "/admin/v1/red-packets/"+strconv.FormatInt(result.ID, 10))
}

// adminUpdatePacket 处理 PATCH /admin/v1/red-packets/{id}。
func (h *handler) adminUpdatePacket(r *ghttp.Request) {
	id, err := parseID(r.Get("id").String())
	if err != nil {
		r.SetError(err)
		return
	}
	var req apiact.RedPacketUpsertRequest
	if err := decodeBody(r, &req); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.UpdatePacket(r.Context(), id, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminRecords 处理 GET /admin/v1/distribution/records。
func (h *handler) adminRecords(r *ghttp.Request) {
	result, err := h.svc.AdminRecords(r.Context(), AdminRecordFilter{
		Status:   r.Get("status").String(),
		Scene:    r.Get("scene").String(),
		From:     r.Get("created_from").String(),
		To:       r.Get("created_to").String(),
		Page:     r.Get("page").Int(),
		PageSize: r.Get("page_size").Int(),
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

func inviteBase(r *ghttp.Request) string {
	scheme := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if scheme == "" {
		scheme = "https"
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	return scheme + "://" + host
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
