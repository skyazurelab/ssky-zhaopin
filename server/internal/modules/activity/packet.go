package activity

import (
	"context"
	"math/rand"
	"strings"

	apiact "recruit/server/api/v1/activity"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/activity"
	resp "recruit/server/internal/response"
)

const packetVisibleStatuses = "scheduled,active"

// AdminPacketFilter 是后台红包列表入参。
type AdminPacketFilter struct {
	Status   string
	Page     int
	PageSize int
}

// ListRedPackets 返回 C 端红包分页。
func (s *Service) ListRedPackets(ctx context.Context, status string, page, pageSize int) (*apiact.RedPacketPage, error) {
	status = strings.TrimSpace(status)
	if status != "" && !packetStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = pageOf(page, pageSize)
	statuses := normalizeStatuses(status, strings.Split(packetVisibleStatuses, ","))
	rows, total, err := repo.ListRedPackets(ctx, repo.PacketFilter{Statuses: statuses, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "红包查询失败")
	}
	userID := optionalUserID(ctx)
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	claimed, err := repo.ClaimedAmounts(ctx, userID, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "领取记录查询失败")
	}
	list := make([]apiact.RedPacket, 0, len(rows))
	for _, row := range rows {
		item := toRedPacket(row)
		if amount, ok := claimed[row.ID]; ok && userID > 0 {
			value := amount
			item.MyClaimedAmountCent = &value
		}
		list = append(list, item)
	}
	return &apiact.RedPacketPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ClaimRedPacket 领取红包；重复领取返回首次金额。
func (s *Service) ClaimRedPacket(ctx context.Context, id int64) (*apiact.RedPacketClaimResult, bool, error) {
	userID, err := requireApp(ctx)
	if err != nil {
		return nil, false, err
	}
	packet, err := repo.GetRedPacket(ctx, id)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "红包查询失败")
	}
	if packet == nil {
		return nil, false, resp.NewError(consts.CodeNotFound, "红包不存在")
	}

	existing, err := repo.GetClaim(ctx, id, userID)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "领取记录查询失败")
	}
	if existing != nil {
		return claimResult(*existing), false, nil
	}

	if packet.Status != "active" {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "not_available", Message: "红包未开始或已结束"}})
	}
	now := repo.Now()
	if packet.StartAt != nil && strings.TrimSpace(*packet.StartAt) != "" && now < *packet.StartAt {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "not_started", Message: "红包未开始"}})
	}
	if packet.EndAt != nil && strings.TrimSpace(*packet.EndAt) != "" && now > *packet.EndAt {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "ended", Message: "红包已结束"}})
	}

	remaining := packet.AmountTotalCent - packet.ClaimedAmountCent
	if remaining <= 0 {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "sold_out", Message: "红包已领完"}})
	}
	amount := randomAmount(packet.PerUserMinCent, packet.PerUserMaxCent, remaining)
	if amount <= 0 {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "sold_out", Message: "红包已领完"}})
	}

	claim, created, err := repo.Claim(ctx, id, userID, amount)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "领取失败")
	}
	if claim == nil {
		return nil, false, resp.NewError(consts.CodeInternal, "领取记录读取失败")
	}
	return claimResult(*claim), created, nil
}

// AdminListPackets 返回后台红包分页。
func (s *Service) AdminListPackets(ctx context.Context, filter AdminPacketFilter) (*apiact.RedPacketPage, error) {
	status := strings.TrimSpace(filter.Status)
	if status != "" && !packetStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize := pageOf(filter.Page, filter.PageSize)
	statuses := []string{}
	if status != "" {
		statuses = []string{status}
	}
	rows, total, err := repo.ListRedPackets(ctx, repo.PacketFilter{Statuses: statuses, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "红包查询失败")
	}
	list := make([]apiact.RedPacket, 0, len(rows))
	for _, row := range rows {
		list = append(list, toRedPacket(row))
	}
	return &apiact.RedPacketPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// CreatePacket 新建红包。
func (s *Service) CreatePacket(ctx context.Context, req apiact.RedPacketUpsertRequest) (*apiact.RedPacket, error) {
	data, fields := packetUpsertData(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	for _, key := range []string{"title", "amount_total_cent", "per_user_min_cent", "per_user_max_cent", "start_at", "end_at"} {
		if _, ok := data[key]; !ok {
			return nil, errValidation([]apiact.FieldError{{Field: key, Code: "required", Message: key + " 必填"}})
		}
	}
	total := data["amount_total_cent"].(int64)
	minCent := data["per_user_min_cent"].(int64)
	maxCent := data["per_user_max_cent"].(int64)
	if total < minCent {
		return nil, errValidation([]apiact.FieldError{{Field: "amount_total_cent", Code: "invalid_value", Message: "amount_total_cent 不能小于单份最小金额"}})
	}
	quantity := total / maxCent
	if quantity < 1 {
		quantity = 1
	}
	data["total_quantity"] = int(quantity)
	data["claimed_amount_cent"] = int64(0)
	data["claim_count"] = 0
	data["claim_limit_per_user"] = 1
	data["packet_type"] = 2
	data["status"] = "disabled"
	if req.Status != nil {
		data["status"] = strings.TrimSpace(*req.Status)
	}

	id, err := repo.CreateRedPacket(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "红包创建失败")
	}
	row, err := repo.GetRedPacket(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "红包读取失败")
	}
	item := toRedPacket(*row)
	return &item, nil
}

// UpdatePacket 修改红包；金额与发放规则不可变。
func (s *Service) UpdatePacket(ctx context.Context, id int64, req apiact.RedPacketUpsertRequest) (*apiact.RedPacket, error) {
	row, err := repo.GetRedPacket(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "红包查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "红包不存在")
	}
	data, fields := packetUpsertData(req)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if req.AmountTotalCent != nil && *req.AmountTotalCent != row.AmountTotalCent {
		return nil, resp.NewError(consts.CodeConflict, "红包总额创建后不可修改")
	}
	if req.PerUserMinCent != nil && *req.PerUserMinCent != row.PerUserMinCent {
		return nil, resp.NewError(consts.CodeConflict, "单份最小金额创建后不可修改")
	}
	if req.PerUserMaxCent != nil && *req.PerUserMaxCent != row.PerUserMaxCent {
		return nil, resp.NewError(consts.CodeConflict, "单份最大金额创建后不可修改")
	}
	delete(data, "amount_total_cent")
	delete(data, "per_user_min_cent")
	delete(data, "per_user_max_cent")
	if len(data) == 0 {
		item := toRedPacket(*row)
		return &item, nil
	}
	if err := repo.UpdateRedPacket(ctx, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "红包更新失败")
	}
	updated, err := repo.GetRedPacket(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "红包读取失败")
	}
	item := toRedPacket(*updated)
	return &item, nil
}

func packetUpsertData(req apiact.RedPacketUpsertRequest) (map[string]any, []apiact.FieldError) {
	data := map[string]any{}
	var fields []apiact.FieldError

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if n := len([]rune(title)); n < 2 || n > 60 {
			fields = append(fields, apiact.FieldError{Field: "title", Code: "out_of_range", Message: "title 需在 2 到 60 字之间"})
		} else {
			data["title"] = title
		}
	}
	if req.AmountTotalCent != nil {
		if *req.AmountTotalCent < 1 {
			fields = append(fields, apiact.FieldError{Field: "amount_total_cent", Code: "out_of_range", Message: "amount_total_cent 需大于 0"})
		} else {
			data["amount_total_cent"] = *req.AmountTotalCent
		}
	}
	if req.PerUserMinCent != nil {
		if *req.PerUserMinCent < 1 {
			fields = append(fields, apiact.FieldError{Field: "per_user_min_cent", Code: "out_of_range", Message: "per_user_min_cent 需大于 0"})
		} else {
			data["per_user_min_cent"] = *req.PerUserMinCent
		}
	}
	if req.PerUserMaxCent != nil {
		if *req.PerUserMaxCent < 1 {
			fields = append(fields, apiact.FieldError{Field: "per_user_max_cent", Code: "out_of_range", Message: "per_user_max_cent 需大于 0"})
		} else {
			data["per_user_max_cent"] = *req.PerUserMaxCent
		}
	}
	minCent, hasMin := data["per_user_min_cent"].(int64)
	maxCent, hasMax := data["per_user_max_cent"].(int64)
	if hasMin && hasMax && maxCent < minCent {
		fields = append(fields, apiact.FieldError{Field: "per_user_max_cent", Code: "invalid_range", Message: "per_user_max_cent 不能小于 per_user_min_cent"})
	}
	if req.StartAt != nil {
		if value, err := parseInputTime(*req.StartAt); err != nil {
			fields = append(fields, apiact.FieldError{Field: "start_at", Code: "invalid_format", Message: "start_at 需为 RFC3339 时间"})
		} else {
			data["start_at"] = value
		}
	}
	if req.EndAt != nil {
		if value, err := parseInputTime(*req.EndAt); err != nil {
			fields = append(fields, apiact.FieldError{Field: "end_at", Code: "invalid_format", Message: "end_at 需为 RFC3339 时间"})
		} else {
			data["end_at"] = value
		}
	}
	if start, ok := data["start_at"].(string); ok {
		if end, okEnd := data["end_at"].(string); okEnd && end <= start {
			fields = append(fields, apiact.FieldError{Field: "end_at", Code: "invalid_range", Message: "end_at 必须晚于 start_at"})
		}
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		if !packetStatuses[status] {
			fields = append(fields, apiact.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
		} else {
			data["status"] = status
		}
	}
	return data, fields
}

func toRedPacket(row model.RedPacket) apiact.RedPacket {
	remaining := row.AmountTotalCent - row.ClaimedAmountCent
	if remaining < 0 {
		remaining = 0
	}
	return apiact.RedPacket{
		ID:                  row.ID,
		Title:               row.Title,
		AmountTotalCent:     row.AmountTotalCent,
		AmountRemainingCent: remaining,
		PerUserMinCent:      row.PerUserMinCent,
		PerUserMaxCent:      row.PerUserMaxCent,
		StartAt:             formatDBTimePtr(row.StartAt),
		EndAt:               formatDBTimePtr(row.EndAt),
		Status:              row.Status,
		ClaimCount:          row.ClaimCount,
	}
}

func claimResult(claim model.RedPacketClaim) *apiact.RedPacketClaimResult {
	return &apiact.RedPacketClaimResult{
		ClaimID:    claim.ID,
		PacketID:   claim.RedPacketID,
		AmountCent: claim.ClaimAmountCent,
		ClaimedAt:  formatDBTime(deref(claim.ClaimedAt)),
	}
}

func randomAmount(minCent, maxCent, remaining int64) int64 {
	if maxCent <= 0 {
		maxCent = minCent
	}
	if maxCent <= 0 {
		return 0
	}
	if minCent < 1 {
		minCent = 1
	}
	if minCent > maxCent {
		minCent = maxCent
	}
	span := maxCent - minCent
	amount := minCent
	if span > 0 {
		amount = minCent + rand.Int63n(span+1)
	}
	if amount > remaining {
		amount = remaining
	}
	return amount
}
