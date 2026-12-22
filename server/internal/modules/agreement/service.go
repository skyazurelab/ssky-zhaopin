package agreement

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	apiag "recruit/server/api/v1/agreement"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/agreement"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{2,39}$`)

var statuses = map[string]bool{"draft": true, "published": true, "archived": true}

// Service 是协议域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// ListEffective 返回每个 code 当前生效的版本元信息。
func (s *Service) ListEffective(ctx context.Context, requiresConsent *bool) (*apiag.ListResult, error) {
	rows, err := repo.ListEffective(ctx, requiresConsent)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	list := make([]apiag.Brief, 0, len(rows))
	seen := map[string]bool{}
	for _, row := range rows {
		if seen[row.Code] {
			continue
		}
		seen[row.Code] = true
		list = append(list, toBrief(row))
	}
	return &apiag.ListResult{List: list}, nil
}

// GetContent 返回指定协议正文，version 为 0 时取当前生效版本。
func (s *Service) GetContent(ctx context.Context, code string, version int) (*apiag.Agreement, error) {
	code = normalizeCode(code)
	var (
		row *model.Agreement
		err error
	)
	if version > 0 {
		row, err = repo.GetByCodeVersion(ctx, code, version)
	} else {
		row, err = repo.GetEffective(ctx, code)
	}
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "协议不存在")
	}
	return s.toAgreement(ctx, *row)
}

// AdminList 返回后台协议版本分页。
func (s *Service) AdminList(ctx context.Context, code, status string, page, pageSize int) (*apiag.Page, error) {
	code = normalizeCode(code)
	var fields []apiag.FieldError
	if code != "" && !codePattern.MatchString(code) {
		fields = append(fields, apiag.FieldError{Field: "code", Code: "invalid_format", Message: "code 需为 3-40 位小写字母、数字或下划线"})
	}
	if status != "" && !statuses[status] {
		fields = append(fields, apiag.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.List(ctx, repo.Filter{Code: code, Status: status, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	items, err := s.toAgreements(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &apiag.Page{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台版本详情。
func (s *Service) AdminGet(ctx context.Context, id int64) (*apiag.Agreement, error) {
	row, err := repo.GetByID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "协议不存在")
	}
	return s.toAgreement(ctx, *row)
}

// Create 新建协议版本，默认草稿。
func (s *Service) Create(ctx context.Context, req apiag.CreateRequest) (*apiag.Agreement, error) {
	code := normalizeCode(req.Code)
	var fields []apiag.FieldError
	if !codePattern.MatchString(code) {
		fields = append(fields, apiag.FieldError{Field: "code", Code: "invalid_format", Message: "code 需为 3-40 位小写字母、数字或下划线"})
	}
	title := strings.TrimSpace(req.Title)
	checkText(&fields, "title", title, 2, 100)
	checkText(&fields, "content", req.Content, 1, 200000)
	if req.Summary != nil {
		checkOptionalText(&fields, "summary", *req.Summary, 255)
	}
	if req.ChangeNote != nil {
		checkOptionalText(&fields, "change_note", *req.ChangeNote, 255)
	}
	version := 0
	if req.Version != nil {
		version = *req.Version
		if version < 1 {
			fields = append(fields, apiag.FieldError{Field: "version", Code: "out_of_range", Message: "version 需大于 0"})
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	if version == 0 {
		max, err := repo.MaxVersion(ctx, code)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "协议版本查询失败")
		}
		version = max + 1
	}
	exists, err := repo.VersionExists(ctx, code, version)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议版本查询失败")
	}
	if exists {
		return nil, resp.NewError(consts.CodeConflict, "该版本已存在")
	}

	data := map[string]any{
		"code":             code,
		"title":            title,
		"content":          req.Content,
		"status":           "draft",
		"version":          version,
		"requires_consent": 0,
	}
	if req.RequiresConsent != nil && *req.RequiresConsent {
		data["requires_consent"] = 1
	}
	if req.Summary != nil {
		data["summary"] = strings.TrimSpace(*req.Summary)
	}
	if req.ChangeNote != nil {
		data["change_note"] = strings.TrimSpace(*req.ChangeNote)
	}
	id, err := repo.Create(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议写入失败")
	}
	row, err := repo.GetByID(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "协议读取失败")
	}
	return s.toAgreement(ctx, *row)
}

// Update 修改草稿。
func (s *Service) Update(ctx context.Context, id int64, req apiag.UpdateRequest) (*apiag.Agreement, error) {
	row, err := repo.GetByID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "协议不存在")
	}
	if row.Status != "draft" {
		return nil, resp.NewError(consts.CodeConflict, "已发布的版本不可修改，请新建版本")
	}

	data := map[string]any{}
	var fields []apiag.FieldError
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		checkText(&fields, "title", title, 2, 100)
		data["title"] = title
	}
	if req.Content != nil {
		checkText(&fields, "content", *req.Content, 1, 200000)
		data["content"] = *req.Content
	}
	if req.Summary != nil {
		checkOptionalText(&fields, "summary", *req.Summary, 255)
		data["summary"] = strings.TrimSpace(*req.Summary)
	}
	if req.ChangeNote != nil {
		checkOptionalText(&fields, "change_note", *req.ChangeNote, 255)
		data["change_note"] = strings.TrimSpace(*req.ChangeNote)
	}
	if req.RequiresConsent != nil {
		if *req.RequiresConsent {
			data["requires_consent"] = 1
		} else {
			data["requires_consent"] = 0
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if len(data) > 0 {
		if err := repo.Update(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "协议更新失败")
		}
	}
	updated, err := repo.GetByID(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "协议读取失败")
	}
	return s.toAgreement(ctx, *updated)
}

// Delete 删除草稿。
func (s *Service) Delete(ctx context.Context, id int64) error {
	row, err := repo.GetByID(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "协议不存在")
	}
	if row.Status != "draft" {
		return resp.NewError(consts.CodeConflict, "已发布的版本不可删除")
	}
	if err := repo.Delete(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "协议删除失败")
	}
	return nil
}

// Publish 发布版本，effective_at 为空时立即生效。
func (s *Service) Publish(ctx context.Context, id int64, req apiag.PublishRequest) (*apiag.ActionResult, error) {
	row, err := repo.GetByID(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "协议不存在")
	}
	if row.Status != "draft" {
		return nil, resp.NewError(consts.CodeConflict, "该版本不是草稿，无法发布")
	}

	effectiveAt := time.Now().UTC()
	if req.EffectiveAt != nil && strings.TrimSpace(*req.EffectiveAt) != "" {
		parsed, err := parseInputTime(*req.EffectiveAt)
		if err != nil {
			return nil, errValidation([]apiag.FieldError{{Field: "effective_at", Code: "invalid_format", Message: "effective_at 需为 RFC3339 或 yyyy-MM-dd HH:mm:ss"}})
		}
		effectiveAt = parsed
	}
	now := time.Now().UTC()
	data := map[string]any{
		"status":       "published",
		"effective_at": effectiveAt.Format(dbTimeLayout),
		"published_at": now.Format(dbTimeLayout),
		"published_by": adminID(ctx),
	}
	if err := repo.Update(ctx, id, data); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "协议发布失败")
	}
	return &apiag.ActionResult{ID: id, Status: "published", EffectiveAt: effectiveAt.In(cst).Format(time.RFC3339)}, nil
}

func (s *Service) toAgreements(ctx context.Context, rows []model.Agreement) ([]apiag.Agreement, error) {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.PublishedBy > 0 {
			ids = append(ids, row.PublishedBy)
		}
	}
	briefs, err := repo.AdminBriefs(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "发布人信息读取失败")
	}
	items := make([]apiag.Agreement, 0, len(rows))
	for _, row := range rows {
		item := toAgreement(row)
		if row.PublishedBy > 0 {
			if brief, ok := briefs[row.PublishedBy]; ok {
				item.PublishedBy = &apiag.UserSummary{ID: brief.ID, Nickname: brief.Name, MobileMasked: maskMobile(brief.Phone)}
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) toAgreement(ctx context.Context, row model.Agreement) (*apiag.Agreement, error) {
	items, err := s.toAgreements(ctx, []model.Agreement{row})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

func toBrief(row model.Agreement) apiag.Brief {
	return apiag.Brief{
		ID:              row.ID,
		Code:            row.Code,
		Title:           row.Title,
		Version:         row.Version,
		EffectiveAt:     formatDBTime(row.EffectiveAt),
		RequiresConsent: row.RequiresConsent == 1,
	}
}

func toAgreement(row model.Agreement) apiag.Agreement {
	return apiag.Agreement{
		Brief:       toBrief(row),
		Summary:     optionalString(row.Summary),
		Content:     deref(row.Content),
		Status:      row.Status,
		ChangeNote:  optionalString(row.ChangeNote),
		PublishedAt: formatDBTimePtr(row.PublishedAt),
		CreatedAt:   formatDBTimeStr(row.CreatedAt),
		UpdatedAt:   formatDBTimeStr(row.UpdatedAt),
	}
}

// normalizeCode 把协议编码统一规范为小写并去除首尾空白，保证跨库唯一键与查询一致。
func normalizeCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func checkText(fields *[]apiag.FieldError, field, value string, min, max int) {
	n := len([]rune(value))
	if n < min || n > max {
		*fields = append(*fields, apiag.FieldError{Field: field, Code: "out_of_range", Message: fmt.Sprintf("%s 需在 %d 到 %d 字之间", field, min, max)})
	}
}

func checkOptionalText(fields *[]apiag.FieldError, field, value string, max int) {
	if len([]rune(value)) > max {
		*fields = append(*fields, apiag.FieldError{Field: field, Code: "too_long", Message: fmt.Sprintf("%s 最多 %d 字", field, max)})
	}
}

func adminID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func parseInputTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), nil
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, cst); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q", value)
}

func formatDBTimeStr(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, layout := range []string{dbTimeLayout, "2006-01-02T15:04:05Z07:00", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return parsed.In(cst).Format(time.RFC3339)
		}
	}
	return raw
}

func formatDBTime(value *string) string {
	if value == nil {
		return ""
	}
	raw := strings.TrimSpace(*value)
	if raw == "" {
		return ""
	}
	for _, layout := range []string{dbTimeLayout, "2006-01-02T15:04:05Z07:00", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return parsed.In(cst).Format(time.RFC3339)
		}
	}
	return raw
}

func formatDBTimePtr(value *string) *string {
	formatted := formatDBTime(value)
	if formatted == "" {
		return nil
	}
	return &formatted
}

func optionalString(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func maskMobile(phone string) *string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return nil
	}
	masked := phone[:3] + "****" + phone[len(phone)-4:]
	return &masked
}

func errValidation(fields []apiag.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}
