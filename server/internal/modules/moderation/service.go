package moderation

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	apimod "recruit/server/api/v1/moderation"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/moderation"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var targetTypes = map[string]bool{
	"job_post": true,
	"company":  true,
	"article":  true,
	"resume":   true,
	"message":  true,
	"comment":  true,
}

var priorities = map[string]bool{"low": true, "normal": true, "high": true}

var statuses = map[string]bool{"pending": true, "approved": true, "rejected": true}

var categories = map[string]bool{
	"politics": true,
	"porn":     true,
	"violence": true,
	"fraud":    true,
	"ad":       true,
	"other":    true,
}

var levels = map[string]bool{"block": true, "review": true}

var penalties = map[string]bool{
	"none":            true,
	"warning":         true,
	"offline_job":     true,
	"disable_company": true,
	"ban_user":        true,
}

// Service 是内容审核域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// QueueFilter 是待审队列入参。
type QueueFilter struct {
	TargetType string
	Keyword    string
	Priority   string
	Page       int
	PageSize   int
}

// RecordFilter 是审核记录入参。
type RecordFilter struct {
	TargetType  string
	TargetID    string
	Status      string
	ReviewerID  int64
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ---------------------------------------------------------------------------
// 审核队列
// ---------------------------------------------------------------------------

// ListQueue 返回待审队列，默认只看 pending。
func (s *Service) ListQueue(ctx context.Context, f QueueFilter) (*apimod.RecordPage, error) {
	types, err := splitTargetTypes(f.TargetType)
	if err != nil {
		return nil, err
	}
	if f.Priority != "" && !priorities[f.Priority] {
		return nil, errValidation([]apimod.FieldError{{Field: "priority", Code: "invalid_enum", Message: "priority 取值不合法"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.ListTasks(ctx, repo.TaskFilter{
		TargetTypes: types,
		Status:      "pending",
		Priority:    f.Priority,
		Keyword:     strings.TrimSpace(f.Keyword),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核队列查询失败")
	}
	return buildPage(ctx, rows, total, page, pageSize)
}

// ListRecords 返回含已审核的历史记录。
func (s *Service) ListRecords(ctx context.Context, f RecordFilter) (*apimod.RecordPage, error) {
	types, err := splitTargetTypes(f.TargetType)
	if err != nil {
		return nil, err
	}
	if f.Status != "" && !statuses[f.Status] {
		return nil, errValidation([]apimod.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	from, err := dbTime(f.CreatedFrom)
	if err != nil {
		return nil, errValidation([]apimod.FieldError{{Field: "created_from", Code: "invalid_format", Message: "created_from 需为日期或 RFC3339 时间"}})
	}
	to, err := dbTimeEnd(f.CreatedTo)
	if err != nil {
		return nil, errValidation([]apimod.FieldError{{Field: "created_to", Code: "invalid_format", Message: "created_to 需为日期或 RFC3339 时间"}})
	}
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	rows, total, err := repo.ListTasks(ctx, repo.TaskFilter{
		TargetTypes: types,
		TargetID:    strings.TrimSpace(f.TargetID),
		Status:      f.Status,
		ReviewerID:  f.ReviewerID,
		CreatedFrom: from,
		CreatedTo:   to,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核记录查询失败")
	}
	return buildPage(ctx, rows, total, page, pageSize)
}

// Approve 通过审核，并按对象类型同步业务状态。
func (s *Service) Approve(ctx context.Context, targetType, targetID string, req apimod.ApproveRequest) (*apimod.Record, error) {
	task, err := s.pendingTask(ctx, targetType, targetID)
	if err != nil {
		return nil, err
	}
	adminID, err := adminID(ctx)
	if err != nil {
		return nil, err
	}
	note := ""
	if req.Note != nil {
		note = strings.TrimSpace(*req.Note)
		if len([]rune(note)) > 500 {
			return nil, errValidation([]apimod.FieldError{{Field: "note", Code: "too_long", Message: "note 最多 500 字"}})
		}
	}
	now := time.Now().UTC().Format(dbTimeLayout)
	if err := repo.UpdateTask(ctx, task.ID, map[string]any{
		"status":      "approved",
		"note":        note,
		"reviewer_id": adminID,
		"reviewed_at": now,
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核结果写入失败")
	}
	if err := applyApproval(ctx, targetType, targetID); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "业务状态同步失败")
	}
	return s.recordByID(ctx, task.ID)
}

// Reject 驳回审核，按 penalty 决定是否同步处置。
func (s *Service) Reject(ctx context.Context, targetType, targetID string, req apimod.RejectRequest) (*apimod.Record, error) {
	task, err := s.pendingTask(ctx, targetType, targetID)
	if err != nil {
		return nil, err
	}
	adminID, err := adminID(ctx)
	if err != nil {
		return nil, err
	}
	reason := ""
	if req.Reason != nil {
		reason = strings.TrimSpace(*req.Reason)
	}
	penalty := "none"
	if req.Penalty != nil && strings.TrimSpace(*req.Penalty) != "" {
		penalty = strings.TrimSpace(*req.Penalty)
	}
	note := ""
	if req.Note != nil {
		note = strings.TrimSpace(*req.Note)
	}

	var fields []apimod.FieldError
	if n := len([]rune(reason)); n < 2 || n > 500 {
		fields = append(fields, apimod.FieldError{Field: "reason", Code: "out_of_range", Message: "reason 需在 2 到 500 字之间"})
	}
	if !penalties[penalty] {
		fields = append(fields, apimod.FieldError{Field: "penalty", Code: "invalid_enum", Message: "penalty 取值不合法"})
	}
	if len([]rune(note)) > 1000 {
		fields = append(fields, apimod.FieldError{Field: "note", Code: "too_long", Message: "note 最多 1000 字"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	now := time.Now().UTC().Format(dbTimeLayout)
	if err := repo.UpdateTask(ctx, task.ID, map[string]any{
		"status":      "rejected",
		"reason":      reason,
		"note":        note,
		"penalty":     penalty,
		"reviewer_id": adminID,
		"reviewed_at": now,
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核结果写入失败")
	}
	if err := applyRejection(ctx, targetType, targetID, penalty); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "处置动作执行失败")
	}
	return s.recordByID(ctx, task.ID)
}

func (s *Service) pendingTask(ctx context.Context, targetType, targetID string) (*model.ModerationTask, error) {
	if !targetTypes[targetType] {
		return nil, resp.NewError(consts.CodeBadRequest, "target_type 取值不合法")
	}
	targetID = strings.TrimSpace(targetID)
	if targetID == "" || len(targetID) > 40 {
		return nil, resp.NewError(consts.CodeBadRequest, "target_id 不合法")
	}
	task, err := repo.GetPendingTask(ctx, targetType, targetID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核任务查询失败")
	}
	if task == nil {
		latest, err := repo.GetLatestTask(ctx, targetType, targetID)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "审核任务查询失败")
		}
		if latest != nil {
			return nil, resp.NewError(consts.CodeConflict, "该对象已完成审核")
		}
		return nil, resp.NewError(consts.CodeNotFound, "审核任务不存在")
	}
	return task, nil
}

func (s *Service) recordByID(ctx context.Context, id int64) (*apimod.Record, error) {
	task, err := repo.GetTask(ctx, id)
	if err != nil || task == nil {
		return nil, resp.NewError(consts.CodeInternal, "审核结果读取失败")
	}
	items, err := buildRecords(ctx, []model.ModerationTask{*task})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

// ---------------------------------------------------------------------------
// 敏感词库
// ---------------------------------------------------------------------------

// ListWords 返回敏感词分页。
func (s *Service) ListWords(ctx context.Context, keyword, category, level, enabled string, page, pageSize int) (*apimod.SensitiveWordPage, error) {
	if category != "" && !categories[category] {
		return nil, errValidation([]apimod.FieldError{{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"}})
	}
	if level != "" && !levels[level] {
		return nil, errValidation([]apimod.FieldError{{Field: "level", Code: "invalid_enum", Message: "level 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListWords(ctx, repo.WordFilter{
		Keyword:  strings.TrimSpace(keyword),
		Category: category,
		Level:    level,
		Enabled:  strings.TrimSpace(enabled),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
	}
	list := make([]apimod.SensitiveWord, 0, len(rows))
	for _, row := range rows {
		list = append(list, toWord(row))
	}
	return &apimod.SensitiveWordPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// CreateWord 新增敏感词，同租户 keyword 唯一。
func (s *Service) CreateWord(ctx context.Context, req apimod.SensitiveWordCreateRequest) (*apimod.SensitiveWord, error) {
	keyword := ""
	if req.Keyword != nil {
		keyword = normalizeKeyword(*req.Keyword)
	}
	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	level := ""
	if req.Level != nil {
		level = strings.TrimSpace(*req.Level)
	}

	var fields []apimod.FieldError
	fields = append(fields, validateKeyword(keyword)...)
	if !categories[category] {
		fields = append(fields, apimod.FieldError{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"})
	}
	if !levels[level] {
		fields = append(fields, apimod.FieldError{Field: "level", Code: "invalid_enum", Message: "level 取值不合法"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	existing, err := repo.FindWord(ctx, keyword)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
	}
	if existing != nil {
		return nil, resp.NewError(consts.CodeConflict, "该敏感词已存在")
	}

	enabled := 1
	if req.Enabled != nil && !*req.Enabled {
		enabled = 0
	}
	id, err := repo.CreateWord(ctx, map[string]any{
		"keyword":  keyword,
		"category": category,
		"level":    level,
		"enabled":  enabled,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词写入失败")
	}
	row, err := repo.GetWord(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词读取失败")
	}
	word := toWord(*row)
	return &word, nil
}

// UpdateWord 对敏感词做部分更新。
func (s *Service) UpdateWord(ctx context.Context, id int64, req apimod.SensitiveWordUpdateRequest) (*apimod.SensitiveWord, error) {
	if id <= 0 {
		return nil, resp.NewError(consts.CodeNotFound, "敏感词不存在")
	}
	row, err := repo.GetWord(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "敏感词不存在")
	}

	data := map[string]any{}
	var fields []apimod.FieldError
	if req.Keyword != nil {
		keyword := normalizeKeyword(*req.Keyword)
		fields = append(fields, validateKeyword(keyword)...)
		if len(fields) == 0 && keyword != row.Keyword {
			existing, err := repo.FindWord(ctx, keyword)
			if err != nil {
				return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
			}
			if existing != nil && existing.ID != row.ID {
				return nil, resp.NewError(consts.CodeConflict, "该敏感词已存在")
			}
			data["keyword"] = keyword
		}
	}
	if req.Category != nil {
		category := strings.TrimSpace(*req.Category)
		if !categories[category] {
			fields = append(fields, apimod.FieldError{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"})
		} else {
			data["category"] = category
		}
	}
	if req.Level != nil {
		level := strings.TrimSpace(*req.Level)
		if !levels[level] {
			fields = append(fields, apimod.FieldError{Field: "level", Code: "invalid_enum", Message: "level 取值不合法"})
		} else {
			data["level"] = level
		}
	}
	if req.Enabled != nil {
		enabled := 0
		if *req.Enabled {
			enabled = 1
		}
		data["enabled"] = enabled
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if len(data) > 0 {
		if err := repo.UpdateWord(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "敏感词更新失败")
		}
	}
	updated, err := repo.GetWord(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词读取失败")
	}
	word := toWord(*updated)
	return &word, nil
}

// DeleteWord 物理删除敏感词。
func (s *Service) DeleteWord(ctx context.Context, id int64) error {
	if id <= 0 {
		return resp.NewError(consts.CodeNotFound, "敏感词不存在")
	}
	row, err := repo.GetWord(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "敏感词查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "敏感词不存在")
	}
	if err := repo.DeleteWord(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "敏感词删除失败")
	}
	return nil
}

// ImportWords 批量导入敏感词，按 keyword 去重。
func (s *Service) ImportWords(ctx context.Context, req apimod.SensitiveWordImportRequest) (*apimod.SensitiveWordImportResult, error) {
	mode := "merge"
	if req.Mode != nil && strings.TrimSpace(*req.Mode) != "" {
		mode = strings.TrimSpace(*req.Mode)
	}
	if mode != "merge" && mode != "skip" {
		return nil, errValidation([]apimod.FieldError{{Field: "mode", Code: "invalid_enum", Message: "mode 只能是 merge 或 skip"}})
	}
	defCategory := "other"
	if req.Category != nil && strings.TrimSpace(*req.Category) != "" {
		defCategory = strings.TrimSpace(*req.Category)
	}
	if !categories[defCategory] {
		return nil, errValidation([]apimod.FieldError{{Field: "category", Code: "invalid_enum", Message: "category 取值不合法"}})
	}
	defLevel := "block"
	if req.Level != nil && strings.TrimSpace(*req.Level) != "" {
		defLevel = strings.TrimSpace(*req.Level)
	}
	if !levels[defLevel] {
		return nil, errValidation([]apimod.FieldError{{Field: "level", Code: "invalid_enum", Message: "level 取值不合法"}})
	}

	type entry struct {
		keyword  string
		category string
		level    string
	}
	entries := make([]entry, 0, 16)
	result := &apimod.SensitiveWordImportResult{Invalid: []string{}}

	if req.Text != nil {
		for _, line := range strings.Split(*req.Text, "\n") {
			line = normalizeKeyword(line)
			if line == "" {
				continue
			}
			if n := len([]rune(line)); n > 50 {
				result.Invalid = append(result.Invalid, line)
				continue
			}
			entries = append(entries, entry{keyword: line, category: defCategory, level: defLevel})
		}
	}
	for _, item := range req.Items {
		keyword := ""
		if item.Keyword != nil {
			keyword = normalizeKeyword(*item.Keyword)
		}
		category := defCategory
		if item.Category != nil && strings.TrimSpace(*item.Category) != "" {
			category = strings.TrimSpace(*item.Category)
		}
		level := defLevel
		if item.Level != nil && strings.TrimSpace(*item.Level) != "" {
			level = strings.TrimSpace(*item.Level)
		}
		if n := len([]rune(keyword)); n < 1 || n > 50 || !categories[category] || !levels[level] {
			if keyword == "" {
				keyword = "<empty>"
			}
			result.Invalid = append(result.Invalid, keyword)
			continue
		}
		entries = append(entries, entry{keyword: keyword, category: category, level: level})
	}

	if len(entries) == 0 && len(result.Invalid) == 0 {
		return nil, errValidation([]apimod.FieldError{{Field: "text", Code: "required", Message: "text 与 items 不能同时为空"}})
	}
	if len(entries) > 1000 {
		return nil, errValidation([]apimod.FieldError{{Field: "items", Code: "too_many", Message: "单次最多导入 1000 条"}})
	}

	seen := map[string]bool{}
	for _, item := range entries {
		if seen[item.keyword] {
			result.Skipped++
			continue
		}
		seen[item.keyword] = true
		existing, err := repo.FindWord(ctx, item.keyword)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
		}
		if existing == nil {
			if _, err := repo.CreateWord(ctx, map[string]any{
				"keyword":  item.keyword,
				"category": item.category,
				"level":    item.level,
				"enabled":  1,
			}); err != nil {
				return nil, resp.NewError(consts.CodeInternal, "敏感词写入失败")
			}
			result.Created++
			continue
		}
		if mode == "skip" {
			result.Skipped++
			continue
		}
		if err := repo.UpdateWord(ctx, existing.ID, map[string]any{
			"category": item.category,
			"level":    item.level,
			"enabled":  1,
		}); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "敏感词更新失败")
		}
		result.Updated++
	}
	return result, nil
}

// TestWords 做匹配预览，不写库、不影响 hit_count。
func (s *Service) TestWords(ctx context.Context, req apimod.SensitiveWordTestRequest) (*apimod.SensitiveTestResult, error) {
	text := ""
	if req.Text != nil {
		text = *req.Text
	}
	if n := len([]rune(text)); n < 1 || n > 5000 {
		return nil, errValidation([]apimod.FieldError{{Field: "text", Code: "out_of_range", Message: "text 需在 1 到 5000 字之间"}})
	}
	words, err := repo.EnabledWords(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "敏感词查询失败")
	}
	result := &apimod.SensitiveTestResult{Action: "pass", Matches: []apimod.SensitiveMatch{}}
	runes := []rune(text)
	for _, word := range words {
		positions := locate(runes, []rune(word.Keyword))
		if len(positions) == 0 {
			continue
		}
		result.Matches = append(result.Matches, apimod.SensitiveMatch{
			Keyword:   word.Keyword,
			Category:  word.Category,
			Level:     word.Level,
			Positions: positions,
		})
		if word.Level == "block" {
			result.Action = "block"
		} else if result.Action == "pass" {
			result.Action = "review"
		}
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// 内部工具
// ---------------------------------------------------------------------------

func buildPage(ctx context.Context, rows []model.ModerationTask, total, page, pageSize int) (*apimod.RecordPage, error) {
	items, err := buildRecords(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &apimod.RecordPage{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func buildRecords(ctx context.Context, rows []model.ModerationTask) ([]apimod.Record, error) {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ReviewerID > 0 {
			ids = append(ids, row.ReviewerID)
		}
	}
	briefs, err := repo.AdminBriefs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "审核人信息读取失败")
	}
	items := make([]apimod.Record, 0, len(rows))
	for _, row := range rows {
		item := apimod.Record{
			ID:          row.ID,
			TargetType:  row.TargetType,
			TargetID:    row.TargetID,
			TargetTitle: optionalString(row.TargetTitle),
			Priority:    row.Priority,
			Status:      row.Status,
			Submitter: &apimod.Submitter{
				ID:   row.SubmitterID,
				Name: row.SubmitterName,
				Type: row.SubmitterType,
			},
			Snapshot:   parseSnapshot(row.SnapshotJSON),
			Reason:     optionalString(row.Reason),
			Note:       optionalString(row.Note),
			ReviewedAt: formatDBTimePtr(row.ReviewedAt),
			CreatedAt:  formatDBTime(row.CreatedAt),
		}
		if row.ReviewerID > 0 {
			brief := briefs[row.ReviewerID]
			name := brief.Name
			if name == "" {
				name = "管理员"
			}
			item.Reviewer = &apimod.Reviewer{
				ID:           row.ReviewerID,
				Nickname:     name,
				MobileMasked: maskMobile(brief.Phone),
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func applyApproval(ctx context.Context, targetType, targetID string) error {
	id, _ := strconv.ParseInt(targetID, 10, 64)
	if id <= 0 {
		return nil
	}
	switch targetType {
	case "job_post":
		return repo.ApplyJobStatus(ctx, id, "published")
	case "company":
		return repo.ApplyCompanyStatus(ctx, id, "active")
	case "article":
		return repo.ApplyArticleStatus(ctx, id, "published")
	}
	return nil
}

func applyRejection(ctx context.Context, targetType, targetID, penalty string) error {
	id, _ := strconv.ParseInt(targetID, 10, 64)
	if id <= 0 {
		return nil
	}
	switch penalty {
	case "offline_job":
		return repo.ApplyJobStatus(ctx, id, "offline")
	case "disable_company":
		return repo.ApplyCompanyStatus(ctx, id, "disabled")
	}
	return nil
}

func splitTargetTypes(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		if !targetTypes[value] {
			return nil, errValidation([]apimod.FieldError{{Field: "target_type", Code: "invalid_enum", Message: "target_type 取值不合法"}})
		}
		result = append(result, value)
	}
	return result, nil
}

func adminID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeUnauthorized, "invalid subject")
	}
	return id, nil
}

// normalizeKeyword 统一敏感词的大小写与首尾空白，保证唯一约束与命中匹配跨库一致。
func normalizeKeyword(keyword string) string {
	return strings.ToLower(strings.TrimSpace(keyword))
}

func validateKeyword(keyword string) []apimod.FieldError {
	if n := len([]rune(keyword)); n < 1 || n > 50 {
		return []apimod.FieldError{{Field: "keyword", Code: "out_of_range", Message: "keyword 需在 1 到 50 字之间"}}
	}
	return nil
}

func toWord(row model.SensitiveWord) apimod.SensitiveWord {
	return apimod.SensitiveWord{
		ID:        row.ID,
		Keyword:   row.Keyword,
		Category:  row.Category,
		Level:     row.Level,
		Enabled:   row.Enabled == 1,
		HitCount:  row.HitCount,
		CreatedAt: formatDBTime(row.CreatedAt),
		UpdatedAt: formatDBTime(row.UpdatedAt),
	}
}

func locate(text, word []rune) []int {
	if len(word) == 0 || len(word) > len(text) {
		return nil
	}
	positions := make([]int, 0, 2)
	for i := 0; i+len(word) <= len(text); i++ {
		matched := true
		for j := range word {
			if unicode.ToLower(text[i+j]) != unicode.ToLower(word[j]) {
				matched = false
				break
			}
		}
		if matched {
			positions = append(positions, i)
		}
	}
	return positions
}

func parseSnapshot(raw *string) map[string]any {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return map[string]any{}
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(*raw), &value); err != nil || value == nil {
		return map[string]any{}
	}
	return value
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func maskMobile(phone string) *string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return nil
	}
	masked := phone[:3] + "****" + phone[len(phone)-4:]
	return &masked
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

// dbTimeEnd 把 date 语义的截止时间落到当天 23:59:59（+08:00），
// 避免 created_to=2026-11-20 被当成当天 00:00 而漏掉当天数据。
func dbTimeEnd(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02", value, cst); err == nil {
		return parsed.Add(24*time.Hour - time.Second).UTC().Format(dbTimeLayout), nil
	}
	return dbTime(value)
}

func dbTime(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02", value, cst); err == nil {
		return parsed.UTC().Format(dbTimeLayout), nil
	}
	return "", fmt.Errorf("invalid time %q", value)
}

func errValidation(fields []apimod.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}
