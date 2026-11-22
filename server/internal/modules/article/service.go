package article

import (
	"context"
	"strings"
	"time"

	apiart "recruit/server/api/v1/article"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/article"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var categories = map[string]bool{"news": true, "guide": true, "policy": true}

var statuses = map[string]bool{"draft": true, "published": true, "offline": true}

// Service 是资讯域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// Filter 是资讯列表入参。
type Filter struct {
	Status   string
	Category string
	Keyword  string
	Sort     string
	Page     int
	PageSize int
}

// ListPublished 返回 C 端可见资讯：置顶优先、发布时间倒序。
func (s *Service) ListPublished(ctx context.Context, category, keyword string, page, pageSize int) (*apiart.ListResult, error) {
	if category != "" && !categories[category] {
		return nil, errValidation([]apiart.FieldError{{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.List(ctx, repo.Filter{
		Status:   "published",
		Category: category,
		Keyword:  strings.TrimSpace(keyword),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	list := make([]apiart.Summary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toSummary(row))
	}
	return &apiart.ListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetPublished 返回 C 端资讯详情并累加浏览量，未发布一律 404。
func (s *Service) GetPublished(ctx context.Context, id int64) (*apiart.Article, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil || row.Status != "published" {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	if err := repo.IncrementView(ctx, id); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "浏览量更新失败")
	}
	row.ViewCount++
	result := toArticle(*row)
	return &result, nil
}

// AdminList 返回后台资讯分页，支持排序表达式。
func (s *Service) AdminList(ctx context.Context, f Filter) (*apiart.ListResult, error) {
	if f.Status != "" && !statuses[f.Status] {
		return nil, errValidation([]apiart.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	if f.Category != "" && !categories[f.Category] {
		return nil, errValidation([]apiart.FieldError{{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.List(ctx, repo.Filter{
		Status:   f.Status,
		Category: f.Category,
		Keyword:  strings.TrimSpace(f.Keyword),
		Sort:     strings.Split(f.Sort, ","),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	list := make([]apiart.Summary, 0, len(rows))
	for _, row := range rows {
		list = append(list, toSummary(row))
	}
	return &apiart.ListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台资讯详情，任意状态可见。
func (s *Service) AdminGet(ctx context.Context, id int64) (*apiart.Article, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	result := toArticle(*row)
	return &result, nil
}

// Create 新增资讯，publish=true 时直接发布。
func (s *Service) Create(ctx context.Context, req apiart.CreateRequest) (*apiart.Article, error) {
	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	content := ""
	if req.Content != nil {
		content = *req.Content
	}

	var fields []apiart.FieldError
	if !categories[category] {
		fields = append(fields, apiart.FieldError{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"})
	}
	if n := len([]rune(title)); n < 2 || n > 120 {
		fields = append(fields, apiart.FieldError{Field: "title", Code: "out_of_range", Message: "title 需在 2 到 120 字之间"})
	}
	if n := len([]rune(content)); n < 1 || n > 100000 {
		fields = append(fields, apiart.FieldError{Field: "content", Code: "out_of_range", Message: "content 需在 1 到 100000 字之间"})
	}
	summary := ""
	if req.Summary != nil {
		summary = strings.TrimSpace(*req.Summary)
		if len([]rune(summary)) > 255 {
			fields = append(fields, apiart.FieldError{Field: "summary", Code: "too_long", Message: "summary 最多 255 字"})
		}
	}
	cover := ""
	if req.CoverURL != nil {
		cover = strings.TrimSpace(*req.CoverURL)
		if cover != "" && !strings.HasPrefix(cover, "https://") {
			fields = append(fields, apiart.FieldError{Field: "cover_url", Code: "invalid_format", Message: "cover_url 必须是 https 地址"})
		}
	}
	author := "运营"
	if req.Author != nil && strings.TrimSpace(*req.Author) != "" {
		author = strings.TrimSpace(*req.Author)
	}
	if len([]rune(author)) > 50 {
		fields = append(fields, apiart.FieldError{Field: "author", Code: "too_long", Message: "author 最多 50 字"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	status := "draft"
	data := map[string]any{
		"category":  category,
		"title":     title,
		"summary":   summary,
		"cover_url": cover,
		"content":   content,
		"author":    author,
		"status":    status,
		"is_top":    0,
		"sort":      0,
	}
	if req.IsTop != nil && *req.IsTop {
		data["is_top"] = 1
	}
	if req.Sort != nil {
		data["sort"] = *req.Sort
	}
	if req.Publish != nil && *req.Publish {
		data["status"] = "published"
		data["published_at"] = time.Now().UTC().Format(dbTimeLayout)
	}

	id, err := repo.Create(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯写入失败")
	}
	row, err := repo.Get(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯读取失败")
	}
	result := toArticle(*row)
	return &result, nil
}

// Update 对资讯做部分更新。
func (s *Service) Update(ctx context.Context, id int64, req apiart.UpdateRequest) (*apiart.Article, error) {
	if id <= 0 {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}

	data := map[string]any{}
	var fields []apiart.FieldError
	if req.Category != nil {
		category := strings.TrimSpace(*req.Category)
		if !categories[category] {
			fields = append(fields, apiart.FieldError{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"})
		} else {
			data["category"] = category
		}
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if n := len([]rune(title)); n < 2 || n > 120 {
			fields = append(fields, apiart.FieldError{Field: "title", Code: "out_of_range", Message: "title 需在 2 到 120 字之间"})
		} else {
			data["title"] = title
		}
	}
	if req.Summary != nil {
		summary := strings.TrimSpace(*req.Summary)
		if len([]rune(summary)) > 255 {
			fields = append(fields, apiart.FieldError{Field: "summary", Code: "too_long", Message: "summary 最多 255 字"})
		} else {
			data["summary"] = summary
		}
	}
	if req.CoverURL != nil {
		cover := strings.TrimSpace(*req.CoverURL)
		if cover != "" && !strings.HasPrefix(cover, "https://") {
			fields = append(fields, apiart.FieldError{Field: "cover_url", Code: "invalid_format", Message: "cover_url 必须是 https 地址"})
		} else {
			data["cover_url"] = cover
		}
	}
	if req.Content != nil {
		if len([]rune(*req.Content)) > 100000 {
			fields = append(fields, apiart.FieldError{Field: "content", Code: "too_long", Message: "content 最多 100000 字"})
		} else {
			data["content"] = *req.Content
		}
	}
	if req.Author != nil {
		author := strings.TrimSpace(*req.Author)
		if len([]rune(author)) > 50 {
			fields = append(fields, apiart.FieldError{Field: "author", Code: "too_long", Message: "author 最多 50 字"})
		} else {
			data["author"] = author
		}
	}
	if req.IsTop != nil {
		flag := 0
		if *req.IsTop {
			flag = 1
		}
		data["is_top"] = flag
	}
	if req.Sort != nil {
		data["sort"] = *req.Sort
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if len(data) > 0 {
		if err := repo.Update(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "资讯更新失败")
		}
	}
	updated, err := repo.Get(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯读取失败")
	}
	result := toArticle(*updated)
	return &result, nil
}

// Publish 发布资讯，已发布重复调用按幂等处理。
func (s *Service) Publish(ctx context.Context, id int64) (*apiart.ActionResult, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	if row.Status == "published" {
		return actionOf(*row), nil
	}
	data := map[string]any{"status": "published"}
	if row.PublishedAt == nil || strings.TrimSpace(*row.PublishedAt) == "" {
		data["published_at"] = time.Now().UTC().Format(dbTimeLayout)
	}
	if err := repo.Update(ctx, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯发布失败")
	}
	updated, err := repo.Get(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯读取失败")
	}
	return actionOf(*updated), nil
}

// Offline 下线已发布资讯。
func (s *Service) Offline(ctx context.Context, id int64) (*apiart.ActionResult, error) {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	if row.Status != "published" {
		return nil, resp.NewError(consts.CodeConflict, "只有已发布的资讯可以下线")
	}
	if err := repo.Update(ctx, id, map[string]any{"status": "offline"}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯下线失败")
	}
	updated, err := repo.Get(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "资讯读取失败")
	}
	return actionOf(*updated), nil
}

// Delete 删除资讯，已发布的需先下线。
func (s *Service) Delete(ctx context.Context, id int64) error {
	row, err := repo.Get(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "资讯查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "资讯不存在")
	}
	if row.Status == "published" {
		return resp.NewError(consts.CodeConflict, "请先下线再删除")
	}
	if err := repo.Delete(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "资讯删除失败")
	}
	return nil
}

func toSummary(row model.Article) apiart.Summary {
	return apiart.Summary{
		ID:          row.ID,
		Category:    row.Category,
		Title:       row.Title,
		Summary:     optionalString(row.Summary),
		CoverURL:    optionalString(row.CoverURL),
		Author:      row.Author,
		Status:      row.Status,
		IsTop:       row.IsTop == 1,
		Sort:        row.Sort,
		ViewCount:   row.ViewCount,
		PublishedAt: formatDBTimePtr(row.PublishedAt),
		CreatedAt:   formatDBTime(row.CreatedAt),
	}
}

func toArticle(row model.Article) apiart.Article {
	return apiart.Article{
		Summary:   toSummary(row),
		Content:   row.Content,
		UpdatedAt: formatDBTime(row.UpdatedAt),
	}
}

func actionOf(row model.Article) *apiart.ActionResult {
	return &apiart.ActionResult{ID: row.ID, Status: row.Status, PublishedAt: formatDBTimePtr(row.PublishedAt)}
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, layout := range []string{dbTimeLayout, "2006-01-02T15:04:05Z07:00", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return parsed.In(cst).Format(time.RFC3339)
		}
	}
	return value
}

func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatDBTime(*value)
	return &formatted
}

func errValidation(fields []apiart.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}
