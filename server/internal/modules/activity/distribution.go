package activity

import (
	"context"
	"strings"

	apiact "recruit/server/api/v1/activity"
	apijf "recruit/server/api/v1/jobfair"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/activity"
	jobfairrepo "recruit/server/internal/repository/jobfair"
	resp "recruit/server/internal/response"
)

// AdminRecordFilter 是后台佣金记录入参。
type AdminRecordFilter struct {
	Status   string
	Scene    string
	From     string
	To       string
	Page     int
	PageSize int
}

// Distribution 返回当前用户的分销概览。inviteBase 形如 https://demo.example.com。
func (s *Service) Distribution(ctx context.Context, inviteBase string) (*apiact.DistributionSummary, error) {
	userID, err := requireApp(ctx)
	if err != nil {
		return nil, err
	}
	invited, err := repo.CountRelations(ctx, userID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "邀请关系查询失败")
	}
	invitees, err := repo.InviteeIDs(ctx, userID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "邀请关系查询失败")
	}
	briefs := repo.UserBriefs(ctx, invitees)
	registered := 0
	for _, id := range invitees {
		if _, ok := briefs[id]; ok {
			registered++
		}
	}
	total, pending, settled, err := repo.CommissionSums(ctx, userID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "佣金统计失败")
	}
	code := inviteCode(userID)
	result := &apiact.DistributionSummary{
		Enabled:               true,
		InviteCode:            &code,
		InvitedCount:          invited,
		RegisteredCount:       registered,
		CommissionTotalCent:   total,
		CommissionPendingCent: pending,
		CommissionSettledCent: settled,
	}
	base := strings.TrimRight(strings.TrimSpace(inviteBase), "/")
	if base != "" {
		url := base + "/register?invite=" + code
		result.InviteURL = &url
	}
	return result, nil
}

// MyRecords 返回当前用户的佣金明细。
func (s *Service) MyRecords(ctx context.Context, status string, page, pageSize int) (*apiact.CommissionPage, error) {
	userID, err := requireApp(ctx)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !commissionStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListRecords(ctx, repo.RecordFilter{
		PromoterID: userID,
		Status:     status,
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "佣金记录查询失败")
	}
	inviteeIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		inviteeIDs = append(inviteeIDs, row.InviteeUserID)
	}
	briefs := repo.UserBriefs(ctx, inviteeIDs)
	list := make([]apiact.CommissionRecord, 0, len(rows))
	for _, row := range rows {
		item := apiact.CommissionRecord{
			ID:         row.ID,
			Scene:      sceneOf(row.BizType),
			AmountCent: row.CommissionAmountCent,
			Status:     row.Status,
			CreatedAt:  formatDBTime(row.CreatedAt),
			SettledAt:  formatDBTimePtr(row.SettledAt),
		}
		if brief, ok := briefs[row.InviteeUserID]; ok {
			item.InviteeName = maskName(brief.Nickname)
		}
		list = append(list, item)
	}
	return &apiact.CommissionPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminRecords 返回后台佣金明细。
func (s *Service) AdminRecords(ctx context.Context, filter AdminRecordFilter) (*apiact.AdminCommissionPage, error) {
	status := strings.TrimSpace(filter.Status)
	if status != "" && !commissionStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	scene := strings.TrimSpace(filter.Scene)
	if scene != "" && !commissionScenes[scene] {
		return nil, errValidation([]apiact.FieldError{{Field: "scene", Code: "invalid_enum", Message: "scene 取值不合法"}})
	}
	from, to := "", ""
	if strings.TrimSpace(filter.From) != "" {
		value, err := parseInputTime(filter.From)
		if err != nil {
			return nil, errValidation([]apiact.FieldError{{Field: "created_from", Code: "invalid_format", Message: "created_from 需为 RFC3339 时间"}})
		}
		from = value
	}
	if strings.TrimSpace(filter.To) != "" {
		value, err := parseInputTime(filter.To)
		if err != nil {
			return nil, errValidation([]apiact.FieldError{{Field: "created_to", Code: "invalid_format", Message: "created_to 需为 RFC3339 时间"}})
		}
		to = value
	}
	if from != "" && to != "" && to < from {
		return nil, errValidation([]apiact.FieldError{{Field: "created_to", Code: "invalid_range", Message: "created_to 必须晚于 created_from"}})
	}
	page, pageSize := pageOf(filter.Page, filter.PageSize)
	rows, total, err := repo.ListRecords(ctx, repo.RecordFilter{
		Status:   status,
		Scene:    scene,
		From:     from,
		To:       to,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "佣金记录查询失败")
	}
	promoterIDs := make([]int64, 0, len(rows))
	inviteeIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		promoterIDs = append(promoterIDs, row.PromoterUserID)
		inviteeIDs = append(inviteeIDs, row.InviteeUserID)
	}
	promoters := repo.UserBriefs(ctx, promoterIDs)
	invitees := repo.UserBriefs(ctx, inviteeIDs)
	list := make([]apiact.AdminCommissionRecord, 0, len(rows))
	for _, row := range rows {
		item := apiact.AdminCommissionRecord{
			CommissionRecord: apiact.CommissionRecord{
				ID:         row.ID,
				Scene:      sceneOf(row.BizType),
				AmountCent: row.CommissionAmountCent,
				Status:     row.Status,
				CreatedAt:  formatDBTime(row.CreatedAt),
				SettledAt:  formatDBTimePtr(row.SettledAt),
			},
		}
		if brief, ok := invitees[row.InviteeUserID]; ok {
			item.InviteeName = maskName(brief.Nickname)
		}
		if brief, ok := promoters[row.PromoterUserID]; ok {
			item.Inviter = &apiact.UserSummary{
				ID:           brief.ID,
				Nickname:     brief.Nickname,
				MobileMasked: maskMobile(brief.Mobile),
			}
		}
		list = append(list, item)
	}
	return &apiact.AdminCommissionPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ActivitiesSummary 返回首页活动聚合，最多各 5 条。
func (s *Service) ActivitiesSummary(ctx context.Context) (*apiact.ActivitiesSummary, error) {
	result := &apiact.ActivitiesSummary{
		LiveRooms:  []apiact.LiveRoomSummary{},
		JobFairs:   []apijf.Summary{},
		RedPackets: []apiact.RedPacket{},
	}

	if rows, _, err := repo.ListLiveRooms(ctx, repo.LiveFilter{
		Statuses: []string{"scheduled", "live"},
		Page:     1,
		PageSize: 5,
	}); err == nil {
		for _, row := range rows {
			result.LiveRooms = append(result.LiveRooms, toLiveSummary(row))
		}
	} else {
		return nil, resp.NewError(consts.CodeInternal, "直播查询失败")
	}

	if rows, _, err := jobfairrepo.ListFairs(ctx, jobfairrepo.FairFilter{
		Statuses:     []string{"published"},
		Upcoming:     true,
		OrderByStart: true,
		Page:         1,
		PageSize:     5,
	}); err == nil {
		for _, row := range rows {
			result.JobFairs = append(result.JobFairs, jobFairSummary(row))
		}
	} else {
		return nil, resp.NewError(consts.CodeInternal, "招聘会查询失败")
	}

	if rows, _, err := repo.ListRedPackets(ctx, repo.PacketFilter{
		Statuses: []string{"scheduled", "active"},
		Page:     1,
		PageSize: 5,
	}); err == nil {
		userID := optionalUserID(ctx)
		ids := make([]int64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		claimed, _ := repo.ClaimedAmounts(ctx, userID, ids)
		for _, row := range rows {
			item := toRedPacket(row)
			if userID > 0 {
				if amount, ok := claimed[row.ID]; ok {
					value := amount
					item.MyClaimedAmountCent = &value
				}
			}
			result.RedPackets = append(result.RedPackets, item)
		}
	} else {
		return nil, resp.NewError(consts.CodeInternal, "红包查询失败")
	}

	return result, nil
}

func jobFairSummary(row model.JobFair) apijf.Summary {
	return apijf.Summary{
		ID:             row.ID,
		Title:          row.Title,
		Type:           row.Type,
		City:           optionalString(row.CityCode),
		Venue:          optionalString(row.Venue),
		StartAt:        formatDBTimePtr(row.StartAt),
		EndAt:          formatDBTimePtr(row.EndAt),
		SignupDeadline: formatDBTimePtr(row.SignupDeadline),
		CoverURL:       optionalString(row.CoverImage),
		Status:         row.Status,
	}
}

func sceneOf(bizType string) string {
	bizType = strings.TrimSpace(bizType)
	if commissionScenes[bizType] {
		return bizType
	}
	return "activity"
}

// inviteCode 由用户 ID 派生 6 位邀请码，保证同一租户内稳定。
func inviteCode(userID int64) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	value := uint64(userID)*7919 + 104729
	if value == 0 {
		value = 104729
	}
	var encoded []byte
	for value > 0 {
		encoded = append([]byte{alphabet[value%36]}, encoded...)
		value /= 36
	}
	if len(encoded) > 6 {
		encoded = encoded[len(encoded)-6:]
	}
	for len(encoded) < 6 {
		encoded = append([]byte{'X'}, encoded...)
	}
	return string(encoded)
}
