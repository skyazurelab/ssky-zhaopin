package banner

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apibanners "recruit/server/api/v1/banners"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/banner"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var (
	cst = time.FixedZone("CST", 8*3600)

	validPositions = map[string]bool{
		"home_top": true, "home_middle": true, "job_list": true,
		"job_detail": true, "company_list": true, "article_list": true,
		"splash": true, "live_room": true, "sidebar": true,
	}
	validClients = map[string]bool{"all": true, "app": true, "web": true, "miniprogram": true}
	validLinks   = map[string]bool{"none": true, "job": true, "company": true, "article": true, "page": true, "url": true}
	validStatus  = map[string]bool{"enabled": true, "disabled": true}

	sortable = map[string]bool{"sort": true, "created_at": true, "updated_at": true, "id": true, "status": true}
)

// Service 是广告位域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// ListFilter 是后台列表入参。
type ListFilter struct {
	Position   string
	Client     string
	Status     string
	ActiveOnly bool
	Keyword    string
	Sort       string
	Page       int
	PageSize   int
}

// ListPublic 返回某个位置当前生效的素材。
//
// client 为空时只返回 all，避免匿名请求把某个端的专属素材带出去；
// 指定端时返回 all 与该端。
func (s *Service) ListPublic(ctx context.Context, position, client string) (*apibanners.PublicListResult, error) {
	position = strings.TrimSpace(position)
	if position == "" {
		return nil, resp.NewError(consts.CodeBadRequest, "position 不能为空")
	}
	if !validPositions[position] {
		return nil, resp.NewError(consts.CodeBadRequest, "position 取值不合法")
	}
	client = strings.TrimSpace(client)
	clients := []string{"all"}
	if client != "" {
		if !validClients[client] {
			return nil, resp.NewError(consts.CodeBadRequest, "client 取值不合法")
		}
		if client != "all" {
			clients = append(clients, client)
		}
	}

	now := time.Now().UTC()
	rows, err := repo.ListPublic(ctx, position, clients, now.Format(dbTimeLayout))
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "广告位查询失败")
	}
	list := make([]apibanners.Banner, 0, len(rows))
	for _, row := range rows {
		list = append(list, toDTO(row))
	}
	return &apibanners.PublicListResult{List: list, ServerTime: now.In(cst).Format(time.RFC3339)}, nil
}

// List 返回后台分页列表。
func (s *Service) List(ctx context.Context, f ListFilter) (*apibanners.PageResult, error) {
	f.Position = strings.TrimSpace(f.Position)
	f.Client = strings.TrimSpace(f.Client)
	f.Status = strings.TrimSpace(f.Status)
	f.Keyword = strings.TrimSpace(f.Keyword)

	var fields []apibanners.FieldError
	if f.Position != "" && !validPositions[f.Position] {
		fields = append(fields, apibanners.FieldError{Field: "position", Code: "invalid_enum", Message: "position 取值不合法"})
	}
	if f.Client != "" && !validClients[f.Client] {
		fields = append(fields, apibanners.FieldError{Field: "client", Code: "invalid_enum", Message: "client 取值不合法"})
	}
	if f.Status != "" && !validStatus[f.Status] {
		fields = append(fields, apibanners.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	if utf8.RuneCountInString(f.Keyword) > 50 {
		fields = append(fields, apibanners.FieldError{Field: "keyword", Code: "too_long", Message: "keyword 最长 50 字"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	orders, err := parseSort(f.Sort)
	if err != nil {
		return nil, err
	}
	rows, total, err := repo.List(ctx, repo.Filter{
		Position:   f.Position,
		Client:     f.Client,
		Status:     f.Status,
		ActiveOnly: f.ActiveOnly,
		Keyword:    f.Keyword,
		Page:       page,
		PageSize:   pageSize,
		Sort:       orders,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "广告位查询失败")
	}
	list := make([]apibanners.Banner, 0, len(rows))
	for _, row := range rows {
		list = append(list, toDTO(row))
	}
	return &apibanners.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// Get 返回后台单条详情。
func (s *Service) Get(ctx context.Context, id int64) (*apibanners.Banner, error) {
	row, err := s.require(ctx, id)
	if err != nil {
		return nil, err
	}
	item := toDTO(*row)
	return &item, nil
}

// Create 新建广告位，默认停用。
func (s *Service) Create(ctx context.Context, req apibanners.CreateRequest) (*apibanners.Banner, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Subtitle = strings.TrimSpace(req.Subtitle)
	req.ImageURL = strings.TrimSpace(req.ImageURL)
	req.LinkValue = strings.TrimSpace(req.LinkValue)
	if req.Status == "" {
		req.Status = "disabled"
	}

	fields := validateCommon(req.Position, req.Client, req.Title, req.Subtitle, req.ImageURL, req.LinkType, req.LinkValue, req.Status)
	startAt, startErr := parseOptionalTime(req.StartAt)
	if startErr != nil {
		fields = append(fields, apibanners.FieldError{Field: "start_at", Code: "invalid_time", Message: "start_at 需为 RFC3339 时间"})
	}
	endAt, endErr := parseOptionalTime(req.EndAt)
	if endErr != nil {
		fields = append(fields, apibanners.FieldError{Field: "end_at", Code: "invalid_time", Message: "end_at 需为 RFC3339 时间"})
	}
	if startErr == nil && endErr == nil && startAt != nil && endAt != nil && !endAt.After(*startAt) {
		fields = append(fields, apibanners.FieldError{Field: "end_at", Code: "invalid_range", Message: "end_at 必须晚于 start_at"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	data := map[string]any{
		"position":   req.Position,
		"client":     req.Client,
		"title":      req.Title,
		"subtitle":   req.Subtitle,
		"image_url":  req.ImageURL,
		"link_type":  req.LinkType,
		"link_value": req.LinkValue,
		"sort":       req.Sort,
		"status":     req.Status,
	}
	if startAt != nil {
		data["start_at"] = startAt.UTC().Format(dbTimeLayout)
	}
	if endAt != nil {
		data["end_at"] = endAt.UTC().Format(dbTimeLayout)
	}

	id, err := repo.Create(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "广告位创建失败")
	}
	row, err := s.require(ctx, id)
	if err != nil {
		return nil, err
	}
	item := toDTO(*row)
	return &item, nil
}

// Update 部分更新；未传字段保持原值，start_at/end_at 传 null 表示清空。
func (s *Service) Update(ctx context.Context, id int64, req apibanners.UpdateRequest) (*apibanners.Banner, error) {
	current, err := s.require(ctx, id)
	if err != nil {
		return nil, err
	}

	var fields []apibanners.FieldError
	data := map[string]any{}

	if req.Position != nil {
		value := strings.TrimSpace(*req.Position)
		if !validPositions[value] {
			fields = append(fields, apibanners.FieldError{Field: "position", Code: "invalid_enum", Message: "position 取值不合法"})
		}
		data["position"] = value
	}
	if req.Client != nil {
		value := strings.TrimSpace(*req.Client)
		if !validClients[value] {
			fields = append(fields, apibanners.FieldError{Field: "client", Code: "invalid_enum", Message: "client 取值不合法"})
		}
		data["client"] = value
	}
	if req.Title != nil {
		value := strings.TrimSpace(*req.Title)
		if length := utf8.RuneCountInString(value); length < 1 || length > 60 {
			fields = append(fields, apibanners.FieldError{Field: "title", Code: "invalid_length", Message: "title 需为 1-60 字"})
		}
		data["title"] = value
	}
	if req.Subtitle != nil {
		value := strings.TrimSpace(*req.Subtitle)
		if utf8.RuneCountInString(value) > 120 {
			fields = append(fields, apibanners.FieldError{Field: "subtitle", Code: "too_long", Message: "subtitle 最长 120 字"})
		}
		data["subtitle"] = value
	}
	if req.ImageURL != nil {
		value := strings.TrimSpace(*req.ImageURL)
		if !isHTTPSURL(value) {
			fields = append(fields, apibanners.FieldError{Field: "image_url", Code: "invalid_url", Message: "image_url 必须是 HTTPS 地址"})
		}
		data["image_url"] = value
	}
	if req.LinkType != nil {
		value := strings.TrimSpace(*req.LinkType)
		if !validLinks[value] {
			fields = append(fields, apibanners.FieldError{Field: "link_type", Code: "invalid_enum", Message: "link_type 取值不合法"})
		}
		data["link_type"] = value
	}
	if req.LinkValue != nil {
		value := strings.TrimSpace(*req.LinkValue)
		if utf8.RuneCountInString(value) > 500 {
			fields = append(fields, apibanners.FieldError{Field: "link_value", Code: "too_long", Message: "link_value 最长 500 字"})
		}
		data["link_value"] = value
	}
	if req.Sort != nil {
		data["sort"] = *req.Sort
	}
	if req.Status != nil {
		value := strings.TrimSpace(*req.Status)
		if !validStatus[value] {
			fields = append(fields, apibanners.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
		}
		data["status"] = value
	}

	startAt := parseStoredTime(current.StartAt)
	endAt := parseStoredTime(current.EndAt)
	if len(req.StartAt) > 0 {
		parsed, cleared, parseErr := parseRawTime(req.StartAt)
		if parseErr != nil {
			fields = append(fields, apibanners.FieldError{Field: "start_at", Code: "invalid_time", Message: "start_at 需为 RFC3339 时间或 null"})
		} else if cleared {
			startAt = nil
			data["start_at"] = nil
		} else {
			startAt = parsed
			data["start_at"] = parsed.UTC().Format(dbTimeLayout)
		}
	}
	if len(req.EndAt) > 0 {
		parsed, cleared, parseErr := parseRawTime(req.EndAt)
		if parseErr != nil {
			fields = append(fields, apibanners.FieldError{Field: "end_at", Code: "invalid_time", Message: "end_at 需为 RFC3339 时间或 null"})
		} else if cleared {
			endAt = nil
			data["end_at"] = nil
		} else {
			endAt = parsed
			data["end_at"] = parsed.UTC().Format(dbTimeLayout)
		}
	}
	if startAt != nil && endAt != nil && !endAt.After(*startAt) {
		fields = append(fields, apibanners.FieldError{Field: "end_at", Code: "invalid_range", Message: "end_at 必须晚于 start_at"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	if len(data) > 0 {
		if _, err = repo.Update(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "广告位更新失败")
		}
	}
	row, err := s.require(ctx, id)
	if err != nil {
		return nil, err
	}
	item := toDTO(*row)
	return &item, nil
}

// Delete 物理删除；不存在返回 404。
func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.require(ctx, id); err != nil {
		return err
	}
	if _, err := repo.Delete(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "广告位删除失败")
	}
	return nil
}

func (s *Service) require(ctx context.Context, id int64) (*model.Banner, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "广告位查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "广告位不存在")
	}
	return row, nil
}

func validateCommon(position, client, title, subtitle, imageURL, linkType, linkValue, status string) []apibanners.FieldError {
	var fields []apibanners.FieldError
	if !validPositions[position] {
		fields = append(fields, apibanners.FieldError{Field: "position", Code: "invalid_enum", Message: "position 取值不合法"})
	}
	if !validClients[client] {
		fields = append(fields, apibanners.FieldError{Field: "client", Code: "invalid_enum", Message: "client 取值不合法"})
	}
	if length := utf8.RuneCountInString(title); length < 1 || length > 60 {
		fields = append(fields, apibanners.FieldError{Field: "title", Code: "invalid_length", Message: "title 需为 1-60 字"})
	}
	if utf8.RuneCountInString(subtitle) > 120 {
		fields = append(fields, apibanners.FieldError{Field: "subtitle", Code: "too_long", Message: "subtitle 最长 120 字"})
	}
	if !isHTTPSURL(imageURL) {
		fields = append(fields, apibanners.FieldError{Field: "image_url", Code: "invalid_url", Message: "image_url 必须是 HTTPS 地址"})
	}
	if !validLinks[linkType] {
		fields = append(fields, apibanners.FieldError{Field: "link_type", Code: "invalid_enum", Message: "link_type 取值不合法"})
	}
	if utf8.RuneCountInString(linkValue) > 500 {
		fields = append(fields, apibanners.FieldError{Field: "link_value", Code: "too_long", Message: "link_value 最长 500 字"})
	}
	if linkType == "none" {
		if linkValue != "" {
			fields = append(fields, apibanners.FieldError{Field: "link_value", Code: "must_be_empty", Message: "link_type=none 时 link_value 必须为空"})
		}
	} else if linkValue == "" {
		fields = append(fields, apibanners.FieldError{Field: "link_value", Code: "required", Message: "link_value 不能为空"})
	}
	if linkType == "url" && linkValue != "" && !isHTTPSURL(linkValue) {
		fields = append(fields, apibanners.FieldError{Field: "link_value", Code: "invalid_url", Message: "link_type=url 时 link_value 必须是 HTTPS 地址"})
	}
	if !validStatus[status] {
		fields = append(fields, apibanners.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	return fields
}

func parseSort(raw string) ([]repo.Order, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []repo.Order{{Column: "sort"}, {Column: "created_at", Desc: true}, {Column: "id", Desc: true}}, nil
	}
	orders := make([]repo.Order, 0, 3)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		desc := strings.HasPrefix(part, "-")
		column := strings.TrimPrefix(part, "-")
		if !sortable[column] {
			return nil, resp.NewError(consts.CodeBadRequest, "sort 仅支持 "+sortableList())
		}
		orders = append(orders, repo.Order{Column: column, Desc: desc})
	}
	if len(orders) == 0 {
		return nil, resp.NewError(consts.CodeBadRequest, "sort 不能为空")
	}
	return orders, nil
}

func sortableList() string {
	return "sort,created_at,updated_at,id,status"
}

func parseStoredTime(raw *string) *time.Time {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	parsed, err := parseTime(strings.TrimSpace(*raw))
	if err != nil {
		return nil
	}
	return parsed
}

func parseOptionalTime(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	return parseTime(strings.TrimSpace(*raw))
}

func parseRawTime(raw json.RawMessage) (*time.Time, bool, error) {
	value := strings.TrimSpace(string(raw))
	if value == "null" {
		return nil, true, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, false, err
	}
	parsed, err := parseTime(strings.TrimSpace(text))
	if err != nil {
		return nil, false, err
	}
	return parsed, false, nil
}

func parseTime(value string) (*time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return &parsed, nil
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func isHTTPSURL(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, "https://") && len(value) > len("https://")
}

func errValidation(fields []apibanners.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}

func toDTO(row model.Banner) apibanners.Banner {
	item := apibanners.Banner{
		ID:         row.ID,
		Position:   row.Position,
		Client:     row.Client,
		Title:      row.Title,
		ImageURL:   row.ImageURL,
		LinkType:   row.LinkType,
		Sort:       row.Sort,
		Status:     row.Status,
		StartAt:    formatDBTimePtr(row.StartAt),
		EndAt:      formatDBTimePtr(row.EndAt),
		ViewCount:  row.ViewCount,
		ClickCount: row.ClickCount,
		CreatedAt:  formatDBTime(row.CreatedAt),
		UpdatedAt:  formatDBTime(row.UpdatedAt),
	}
	if strings.TrimSpace(row.Subtitle) != "" {
		value := row.Subtitle
		item.Subtitle = &value
	}
	if strings.TrimSpace(row.LinkValue) != "" {
		value := row.LinkValue
		item.LinkValue = &value
	}
	return item
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return formatParsedDBTime(value)
}

func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatParsedDBTime(*value)
	return &formatted
}

func formatParsedDBTime(value string) string {
	parsed, err := time.ParseInLocation(dbTimeLayout, strings.TrimSpace(value), time.UTC)
	if err != nil {
		if fallback, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			parsed = fallback
		} else {
			return value
		}
	}
	return parsed.In(cst).Format(time.RFC3339)
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeBadRequest, "id 必须为正整数")
	}
	return id, nil
}
