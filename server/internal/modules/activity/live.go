package activity

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	apiact "recruit/server/api/v1/activity"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/activity"
	jobpostrepo "recruit/server/internal/repository/jobpost"
	resp "recruit/server/internal/response"
)

const liveVisibleStatuses = "scheduled,live,ended"

// AdminLiveFilter 是后台直播列表入参。
type AdminLiveFilter struct {
	Status   string
	Keyword  string
	Page     int
	PageSize int
}

// ListLiveRooms 返回 C 端直播分页。
func (s *Service) ListLiveRooms(ctx context.Context, status string, page, pageSize int) (*apiact.LiveRoomPage, error) {
	status = strings.TrimSpace(status)
	if status != "" && !liveStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = pageOf(page, pageSize)
	statuses := normalizeStatuses(status, strings.Split(liveVisibleStatuses, ","))
	rows, total, err := repo.ListLiveRooms(ctx, repo.LiveFilter{Statuses: statuses, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "直播查询失败")
	}
	list := make([]apiact.LiveRoomSummary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toLiveSummary(row))
	}
	return &apiact.LiveRoomPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetLiveRoom 返回直播详情。
func (s *Service) GetLiveRoom(ctx context.Context, id int64) (*apiact.LiveRoom, error) {
	row, err := repo.GetLiveRoom(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "直播查询失败")
	}
	if row == nil || row.LiveStatus == "cancelled" {
		return nil, resp.NewError(consts.CodeNotFound, "直播不存在")
	}
	detail, err := buildLiveRoom(ctx, *row, optionalUserID(ctx))
	if err != nil {
		return nil, err
	}
	return detail, nil
}

// Reserve 预约直播；重复预约返回已有记录。
func (s *Service) Reserve(ctx context.Context, id int64) (*apiact.LiveReserveResult, bool, error) {
	userID, err := requireApp(ctx)
	if err != nil {
		return nil, false, err
	}
	row, err := repo.GetLiveRoom(ctx, id)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "直播查询失败")
	}
	if row == nil || row.LiveStatus == "cancelled" {
		return nil, false, resp.NewError(consts.CodeNotFound, "直播不存在")
	}
	if row.LiveStatus == "ended" {
		return nil, false, errValidation([]apiact.FieldError{{Field: "id", Code: "not_available", Message: "直播已结束，无法预约"}})
	}

	existing, err := repo.GetReserve(ctx, id, userID)
	if err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "预约记录查询失败")
	}
	if existing != nil {
		return &apiact.LiveReserveResult{
			LiveRoomID: id,
			Reserved:   true,
			ReservedAt: formatDBTimePtr(&existing.CreatedAt),
		}, false, nil
	}

	brief, _ := repo.UserBriefs(ctx, []int64{userID})[userID]
	if _, err := repo.CreateReserve(ctx, map[string]any{
		"target_type": "live_room",
		"target_id":   id,
		"user_id":     userID,
		"name":        brief.Nickname,
		"phone":       brief.Mobile,
		"status":      "confirmed",
		"source":      "user",
	}); err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "预约失败")
	}
	if err := repo.IncrementReserve(ctx, id); err != nil {
		return nil, false, resp.NewError(consts.CodeInternal, "预约人数更新失败")
	}
	createdAt := repo.Now()
	return &apiact.LiveReserveResult{
		LiveRoomID: id,
		Reserved:   true,
		ReservedAt: formatDBTimePtr(&createdAt),
	}, true, nil
}

// AdminList 返回后台直播分页。
func (s *Service) AdminList(ctx context.Context, filter AdminLiveFilter) (*apiact.LiveRoomPage, error) {
	status := strings.TrimSpace(filter.Status)
	if status != "" && !liveStatuses[status] {
		return nil, errValidation([]apiact.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize := pageOf(filter.Page, filter.PageSize)
	statuses := []string{}
	if status != "" {
		statuses = []string{status}
	}
	rows, total, err := repo.ListLiveRooms(ctx, repo.LiveFilter{
		Statuses: statuses,
		Keyword:  strings.TrimSpace(filter.Keyword),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "直播查询失败")
	}
	list := make([]apiact.LiveRoomSummary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toLiveSummary(row))
	}
	return &apiact.LiveRoomPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// Create 新建直播。
func (s *Service) Create(ctx context.Context, req apiact.LiveRoomUpsertRequest) (*apiact.LiveRoom, error) {
	data, fields := liveUpsertData(req, true)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if _, ok := data["title"]; !ok {
		return nil, errValidation([]apiact.FieldError{{Field: "title", Code: "required", Message: "title 必填"}})
	}
	if _, ok := data["start_at"]; !ok {
		return nil, errValidation([]apiact.FieldError{{Field: "start_at", Code: "required", Message: "start_at 必填"}})
	}
	if _, ok := data["end_at"]; !ok {
		return nil, errValidation([]apiact.FieldError{{Field: "end_at", Code: "required", Message: "end_at 必填"}})
	}
	if err := checkJobIDs(ctx, req.JobPostIDs); err != nil {
		return nil, err
	}

	data["stream_name"] = newStreamName()
	if _, ok := data["host_user_id"]; !ok {
		data["host_user_id"] = int64(0)
	}
	data["status"] = "enabled"
	if _, ok := data["live_status"]; !ok {
		data["live_status"] = "scheduled"
	}

	id, err := repo.CreateLiveRoom(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "直播创建失败")
	}
	if req.JobPostIDs != nil {
		if err := repo.ReplaceLiveRoomJobs(ctx, id, *req.JobPostIDs); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "关联职位保存失败")
		}
	}
	row, err := repo.GetLiveRoom(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "直播读取失败")
	}
	return buildLiveRoom(ctx, *row, 0)
}

// Update 修改直播；结束与取消为终态。
func (s *Service) Update(ctx context.Context, id int64, req apiact.LiveRoomUpsertRequest) (*apiact.LiveRoom, error) {
	row, err := repo.GetLiveRoom(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "直播查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "直播不存在")
	}
	data, fields := liveUpsertData(req, false)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if len(data) == 0 && req.JobPostIDs == nil {
		return nil, errValidation([]apiact.FieldError{{Field: "body", Code: "empty", Message: "没有可更新的字段"}})
	}
	if err := checkJobIDs(ctx, req.JobPostIDs); err != nil {
		return nil, err
	}

	if target, ok := data["live_status"].(string); ok && target != row.LiveStatus {
		if row.LiveStatus == "ended" || row.LiveStatus == "cancelled" {
			return nil, resp.NewError(consts.CodeConflict, "已结束或已取消的直播不可再变更状态")
		}
		if !liveTransitions[row.LiveStatus][target] {
			return nil, resp.NewError(consts.CodeConflict, "非法的直播状态流转")
		}
		now := repo.Now()
		switch target {
		case "live":
			if row.StartedAt == nil || *row.StartedAt == "" {
				data["started_at"] = now
			}
		case "ended":
			data["ended_at"] = now
		}
	}

	if len(data) > 0 {
		if err := repo.UpdateLiveRoom(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "直播更新失败")
		}
	}
	if req.JobPostIDs != nil {
		if err := repo.ReplaceLiveRoomJobs(ctx, id, *req.JobPostIDs); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "关联职位保存失败")
		}
	}
	updated, err := repo.GetLiveRoom(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "直播读取失败")
	}
	return buildLiveRoom(ctx, *updated, 0)
}

var liveTransitions = map[string]map[string]bool{
	"scheduled": {"live": true, "ended": true, "cancelled": true},
	"live":      {"ended": true, "cancelled": true},
}

func liveUpsertData(req apiact.LiveRoomUpsertRequest, creating bool) (map[string]any, []apiact.FieldError) {
	data := map[string]any{}
	var fields []apiact.FieldError

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if n := len([]rune(title)); n < 2 || n > 100 {
			fields = append(fields, apiact.FieldError{Field: "title", Code: "out_of_range", Message: "title 需在 2 到 100 字之间"})
		} else {
			data["title"] = title
		}
	}
	if req.HostName != nil {
		host := strings.TrimSpace(*req.HostName)
		if len([]rune(host)) > 40 {
			fields = append(fields, apiact.FieldError{Field: "host_name", Code: "too_long", Message: "host_name 最多 40 字"})
		} else {
			data["host_name"] = host
		}
	}
	if req.CoverURL != nil {
		cover := strings.TrimSpace(*req.CoverURL)
		if len(cover) > 500 {
			fields = append(fields, apiact.FieldError{Field: "cover_url", Code: "too_long", Message: "cover_url 最多 500 字"})
		} else {
			data["cover_url"] = cover
		}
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
	if req.Description != nil {
		if len([]rune(*req.Description)) > 20000 {
			fields = append(fields, apiact.FieldError{Field: "description", Code: "too_long", Message: "description 最多 20000 字"})
		} else {
			data["content"] = *req.Description
			data["summary"] = abbreviate(*req.Description, 200)
		}
	}
	if req.PlaybackURL != nil {
		playback := strings.TrimSpace(*req.PlaybackURL)
		if len(playback) > 500 {
			fields = append(fields, apiact.FieldError{Field: "playback_url", Code: "too_long", Message: "playback_url 最多 500 字"})
		} else {
			data["playback_url"] = playback
		}
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		if !liveStatuses[status] {
			fields = append(fields, apiact.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
		} else {
			data["live_status"] = status
		}
	}
	if start, ok := data["start_at"].(string); ok {
		if end, okEnd := data["end_at"].(string); okEnd && end <= start {
			fields = append(fields, apiact.FieldError{Field: "end_at", Code: "invalid_range", Message: "end_at 必须晚于 start_at"})
		}
	}
	return data, fields
}

func checkJobIDs(ctx context.Context, ids *[]int64) error {
	if ids == nil {
		return nil
	}
	unique := make([]int64, 0, len(*ids))
	seen := map[int64]bool{}
	for _, id := range *ids {
		if id <= 0 {
			return errValidation([]apiact.FieldError{{Field: "job_post_ids", Code: "invalid_value", Message: "job_post_ids 含非法 ID"}})
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) > 50 {
		return errValidation([]apiact.FieldError{{Field: "job_post_ids", Code: "too_many", Message: "job_post_ids 最多 50 个"}})
	}
	if len(unique) == 0 {
		return nil
	}
	jobs, err := jobpostrepo.FindByIDsIncludingAllStatus(ctx, unique)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if len(jobs) != len(unique) {
		return errValidation([]apiact.FieldError{{Field: "job_post_ids", Code: "not_found", Message: "job_post_ids 含不存在的职位"}})
	}
	return nil
}

func buildLiveRoom(ctx context.Context, row model.LiveRoom, viewerID int64) (*apiact.LiveRoom, error) {
	detail := &apiact.LiveRoom{LiveRoomSummary: toLiveSummary(row)}
	if row.Content != nil && strings.TrimSpace(*row.Content) != "" {
		detail.Description = row.Content
	}
	if row.LiveStatus == "ended" {
		detail.PlaybackURL = optionalString(row.PlaybackURL)
	}
	detail.Jobs = make([]apiact.LiveJobRef, 0)
	ids, err := repo.LiveRoomJobIDs(ctx, row.ID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "关联职位查询失败")
	}
	if len(ids) > 0 {
		jobs, err := jobpostrepo.FindByIDsIncludingAllStatus(ctx, ids)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
		}
		byID := make(map[int64]model.Job, len(jobs))
		companyIDs := make([]int64, 0, len(jobs))
		cityCodes := make([]string, 0, len(jobs))
		for _, job := range jobs {
			byID[job.ID] = job
			companyIDs = append(companyIDs, job.CompanyID)
			cityCodes = append(cityCodes, job.CityCode)
		}
		companies, err := jobpostrepo.CompaniesByIDs(ctx, companyIDs)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "企业查询失败")
		}
		cities := jobpostrepo.CitiesByCodes(ctx, cityCodes)
		for _, id := range ids {
			job, ok := byID[id]
			if !ok {
				continue
			}
			companyName := ""
			if company, ok := companies[job.CompanyID]; ok {
				companyName = company.Name
			}
			cityName := job.CityCode
			if city, ok := cities[job.CityCode]; ok && strings.TrimSpace(city.Name) != "" {
				cityName = city.Name
			}
			detail.Jobs = append(detail.Jobs, toJobRef(job, companyName, cityName))
		}
	}
	if viewerID > 0 {
		reserve, err := repo.GetReserve(ctx, row.ID, viewerID)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "预约记录查询失败")
		}
		detail.Reserved = reserve != nil
	}
	return detail, nil
}

func toLiveSummary(row model.LiveRoom) apiact.LiveRoomSummary {
	return apiact.LiveRoomSummary{
		ID:           row.ID,
		Title:        row.Title,
		HostName:     optionalString(row.HostName),
		CoverURL:     optionalString(row.CoverURL),
		StartAt:      formatDBTimePtr(row.StartAt),
		EndAt:        formatDBTimePtr(row.EndAt),
		Status:       row.LiveStatus,
		ReserveCount: row.ReserveCount,
		ViewerCount:  row.ViewCount,
	}
}

func newStreamName() string {
	return fmt.Sprintf("live%d%04d", time.Now().UnixMilli(), rand.Intn(10000))
}

func abbreviate(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit])
}
