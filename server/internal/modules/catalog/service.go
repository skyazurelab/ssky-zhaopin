package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apicatalog "recruit/server/api/v1/catalog"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/modules/jobpost"
	repo "recruit/server/internal/repository/catalog"
	resp "recruit/server/internal/response"
)

// 库内 level（tinyint）与契约枚举的映射。
var (
	regionLevels = map[string]int{
		"province": 1,
		"city":     2,
		"district": 3,
	}
	regionLevelNames = map[int]string{
		1: "province",
		2: "city",
		3: "district",
	}
	cst = time.FixedZone("CST", 8*3600)
)

// dictionaryGroups 是 catalog.yaml 中 DictionaryGroup 的 12 个合法取值。
var dictionaryGroups = map[string]bool{
	"gender":             true,
	"education":          true,
	"experience":         true,
	"company_scale":      true,
	"financing_stage":    true,
	"salary_unit":        true,
	"job_status":         true,
	"application_status": true,
	"interview_status":   true,
	"invoice_type":       true,
	"feedback_type":      true,
	"complaint_reason":   true,
}

// Service 承载基础目录域的查询、聚合与契约转换。
type Service struct {
	// jobPosts 用于收藏/浏览历史批量补齐带 company 的职位摘要，避免 N+1。
	jobPosts *jobpost.Service
}

// NewService 创建服务。
func NewService() *Service {
	return &Service{jobPosts: jobpost.NewService()}
}

// ---------------------------------------------------------------------------
// 行政区划
// ---------------------------------------------------------------------------

// ListRegions 读取行政区划列表。
//
// parent_code 优先于 level：传了 parent_code 就忽略 level（包括非法 level）。
// 两个参数都不传时默认返回省级。未知 parent_code 返回空列表而不是错误。
func (s *Service) ListRegions(ctx context.Context, parentCode, levelName string) (*apicatalog.RegionListResult, error) {
	if len(parentCode) > 12 {
		return nil, errValidation("parent_code", "too_long", "parent_code 最多 12 个字符")
	}

	level := 1
	if parentCode == "" && levelName != "" {
		parsed, ok := regionLevels[levelName]
		if !ok {
			return nil, errValidation("level", "invalid", "level 仅支持 province、city、district")
		}
		level = parsed
	}

	rows, err := repo.ListRegions(ctx, parentCode, level)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "行政区划查询失败")
	}

	codes := make([]string, 0, len(rows))
	for _, row := range rows {
		codes = append(codes, row.Code)
	}
	children, err := repo.ChildrenOf(ctx, codes)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "行政区划查询失败")
	}

	list := make([]apicatalog.RegionItem, 0, len(rows))
	for _, row := range rows {
		item := apicatalog.RegionItem{
			Code:        row.Code,
			Name:        row.Name,
			Level:       regionLevelName(row.Level),
			HasChildren: children[row.Code],
			Sort:        row.Sort,
		}
		if row.ParentCode != "" {
			parentCode := row.ParentCode
			item.ParentCode = &parentCode
		}
		list = append(list, item)
	}
	return &apicatalog.RegionListResult{List: list}, nil
}

func regionLevelName(level int) string {
	if name, ok := regionLevelNames[level]; ok {
		return name
	}
	// 库内约束为 1/2/3；异常数据兜底为省级，保证响应枚举始终合法。
	return regionLevelNames[1]
}

// ---------------------------------------------------------------------------
// 数据字典
// ---------------------------------------------------------------------------

// ListDictionary 读取整组字典，按 sort 升序；合法但无数据返回 404。
func (s *Service) ListDictionary(ctx context.Context, group string) (*apicatalog.DictionaryResult, error) {
	if !dictionaryGroups[group] {
		return nil, errValidation("group", "invalid", "group 不是合法的字典分组")
	}
	return s.readDictionary(ctx, group, false)
}

// ReplaceDictionary 校验后单事务全量替换分组，并读回最新值返回。
func (s *Service) ReplaceDictionary(ctx context.Context, group string, request apicatalog.DictionaryReplaceRequest) (*apicatalog.DictionaryResult, error) {
	if !dictionaryGroups[group] {
		return nil, errValidation("group", "invalid", "group 不是合法的字典分组")
	}
	if request.Items == nil {
		return nil, errValidation("items", "required", "items 不能为空")
	}
	if len(request.Items) > 200 {
		return nil, errValidation("items", "out_of_range", "单次最多 200 条")
	}

	inputs := make([]repo.DictionaryItemInput, 0, len(request.Items))
	seen := make(map[string]struct{}, len(request.Items))
	for _, item := range request.Items {
		value := strings.TrimSpace(item.Value)
		label := strings.TrimSpace(item.Label)
		if value == "" {
			return nil, errValidation("items", "required", "value 不能为空")
		}
		if _, exists := seen[value]; exists {
			return nil, errValidation("items", "duplicate", "value 不能重复")
		}
		seen[value] = struct{}{}
		if label == "" {
			return nil, errValidation("items", "required", "label 不能为空")
		}
		if utf8.RuneCountInString(value) > 50 {
			return nil, errValidation("items", "too_long", "value 最多 50 个字符")
		}
		if utf8.RuneCountInString(label) > 100 {
			return nil, errValidation("items", "too_long", "label 最多 100 个字符")
		}

		var extraJSON any
		if item.Extra != nil {
			payload, err := json.Marshal(item.Extra)
			if err != nil {
				return nil, resp.NewError(consts.CodeInternal, "extra 序列化失败")
			}
			extraJSON = string(payload)
		}
		inputs = append(inputs, repo.DictionaryItemInput{
			Value:     value,
			Label:     label,
			Sort:      item.Sort,
			ExtraJSON: extraJSON,
		})
	}

	if err := repo.ReplaceDictionary(ctx, group, inputs); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "字典保存失败")
	}
	return s.readDictionary(ctx, group, true)
}

// readDictionary 读取分组并完成 code→value、extra_json→extra 的映射。
// allowEmpty=true 用于 PUT 读回（例如清空整组）；GET 时无行返回 404。
func (s *Service) readDictionary(ctx context.Context, group string, allowEmpty bool) (*apicatalog.DictionaryResult, error) {
	rows, err := repo.ListDictionaryItems(ctx, group)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "字典查询失败")
	}
	if len(rows) == 0 && !allowEmpty {
		return nil, resp.NewError(consts.CodeNotFound, "字典分组不存在")
	}

	list := make([]apicatalog.DictionaryItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, apicatalog.DictionaryItem{
			Value: row.Code,
			Label: row.Label,
			Sort:  row.Sort,
			Extra: parseExtra(row.ExtraJSON),
		})
	}
	return &apicatalog.DictionaryResult{Group: group, List: list}, nil
}

// parseExtra 把库内 JSON 文本还原为对象；空串、null 或非法 JSON 都输出 null。
func parseExtra(raw string) map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var extra map[string]any
	if err := json.Unmarshal([]byte(raw), &extra); err != nil {
		return nil
	}
	return extra
}

// ---------------------------------------------------------------------------
// 行业与职位分类
// ---------------------------------------------------------------------------

// ListIndustries 返回启用的行业平铺列表，job_count 由一次 GROUP BY 聚合补齐。
func (s *Service) ListIndustries(ctx context.Context) (*apicatalog.IndustryListResult, error) {
	rows, err := repo.ListIndustries(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "行业查询失败")
	}
	counts, err := repo.IndustryJobCounts(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "行业职位数统计失败")
	}

	list := make([]apicatalog.IndustryItem, 0, len(rows))
	for _, row := range rows {
		// industry 表没有 icon/hot 列：按契约固定输出 null / false。
		list = append(list, apicatalog.IndustryItem{
			ID:       row.ID,
			Name:     row.Name,
			Icon:     nil,
			Hot:      false,
			Sort:     row.Sort,
			JobCount: counts[row.ID],
		})
	}
	return &apicatalog.IndustryListResult{List: list}, nil
}

// ListJobCategories 按库内父子关系组装最多三层的分类树。
// job_count 先取分类直属职位数，再在内存里向上累加后代。
func (s *Service) ListJobCategories(ctx context.Context) (*apicatalog.JobCategoryTreeResult, error) {
	rows, err := repo.ListJobCategories(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位分类查询失败")
	}
	counts, err := repo.JobCategoryJobCounts(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位分类职位数统计失败")
	}

	roots := make([]repo.JobCategory, 0)
	children := make(map[int64][]repo.JobCategory, len(rows))
	for _, row := range rows {
		if row.ParentID == 0 {
			roots = append(roots, row)
			continue
		}
		children[row.ParentID] = append(children[row.ParentID], row)
	}

	list := make([]apicatalog.JobCategoryNode, 0, len(roots))
	for _, root := range roots {
		list = append(list, buildCategoryNode(root, 1, children, counts))
	}
	return &apicatalog.JobCategoryTreeResult{List: list}, nil
}

// buildCategoryNode 递归组装节点；depth 从 1 开始，最多三层。
func buildCategoryNode(row repo.JobCategory, depth int, children map[int64][]repo.JobCategory, counts map[int64]int) apicatalog.JobCategoryNode {
	node := apicatalog.JobCategoryNode{
		ID:       row.ID,
		Name:     row.Name,
		Sort:     row.Sort,
		JobCount: counts[row.ID],
		Children: make([]apicatalog.JobCategoryNode, 0),
	}
	if row.ParentID > 0 {
		parentID := row.ParentID
		node.ParentID = &parentID
	}
	if strings.TrimSpace(row.Icon) != "" {
		icon := row.Icon
		node.Icon = &icon
	}
	if depth >= 3 {
		return node
	}
	for _, child := range children[row.ID] {
		childNode := buildCategoryNode(child, depth+1, children, counts)
		node.JobCount += childNode.JobCount
		node.Children = append(node.Children, childNode)
	}
	return node
}

// ---------------------------------------------------------------------------
// 收藏
// ---------------------------------------------------------------------------

// ListFavorites 返回当前用户的职位收藏分页；先分页 favorite 再批量取职位摘要。
func (s *Service) ListFavorites(ctx context.Context, keyword, cityCode string, page, pageSize int) (*apicatalog.FavoriteListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	keyword = strings.TrimSpace(keyword)
	cityCode = strings.TrimSpace(cityCode)
	if utf8.RuneCountInString(keyword) > 50 {
		return nil, errValidation("keyword", "too_long", "keyword 最多 50 个字符")
	}
	if utf8.RuneCountInString(cityCode) > 12 {
		return nil, errValidation("city_code", "too_long", "city_code 最多 12 个字符")
	}
	page, pageSize = consts.NormalizePage(page, pageSize)

	rows, total, err := repo.ListFavorites(ctx, userID, repo.FavoriteListFilter{
		Keyword:  keyword,
		CityCode: cityCode,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "收藏列表查询失败")
	}

	jobIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		jobIDs = appendUniqueInt64(jobIDs, row.TargetID)
	}
	summaries, err := s.jobPosts.SummariesByIDs(ctx, jobIDs)
	if err != nil {
		return nil, err
	}

	list := make([]apicatalog.FavoriteItem, 0, len(rows))
	for _, row := range rows {
		summary, ok := summaries[row.TargetID]
		if !ok {
			// 职位在分页后被删除时跳过，total 保持与查询条件一致。
			continue
		}
		list = append(list, apicatalog.FavoriteItem{
			ID:        row.ID,
			Job:       summary,
			CreatedAt: formatDBTime(row.CreatedAt),
		})
	}
	return &apicatalog.FavoriteListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// AddFavorite 幂等收藏职位；职位不存在、草稿、软删或跨租户返回 404。
func (s *Service) AddFavorite(ctx context.Context, jobID int64) (*apicatalog.FavoriteResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	exists, err := repo.FavoriteJobExists(ctx, jobID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if !exists {
		return nil, resp.NewError(consts.CodeNotFound, "职位不存在")
	}
	if err = repo.AddFavorite(ctx, userID, jobID); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "收藏失败")
	}
	return &apicatalog.FavoriteResult{JobID: jobID, Favorited: true}, nil
}

// RemoveFavorite 取消收藏；未收藏也按幂等成功处理。
func (s *Service) RemoveFavorite(ctx context.Context, jobID int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	if _, err = repo.RemoveFavorite(ctx, userID, jobID); err != nil {
		return resp.NewError(consts.CodeInternal, "取消收藏失败")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 浏览历史
// ---------------------------------------------------------------------------

// ListBrowseHistory 返回 days 窗口内的浏览记录，同一职位只保留最近一次。
func (s *Service) ListBrowseHistory(ctx context.Context, daysRaw string, page, pageSize int) (*apicatalog.BrowseHistoryListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}

	days := 90
	if raw := strings.TrimSpace(daysRaw); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 || parsed > 90 {
			return nil, errValidation("days", "out_of_range", "days 必须为 1-90")
		}
		days = parsed
	}
	page, pageSize = consts.NormalizePage(page, pageSize)

	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(dbTimeLayout)
	rows, err := repo.ListBrowseHistory(ctx, userID, cutoff)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "浏览历史查询失败")
	}

	// browse_history 没有唯一键，同职位去重必须在代码里完成，保留最新一条。
	deduped := make([]repo.BrowseHistoryRow, 0, len(rows))
	seen := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if _, exists := seen[row.TargetID]; exists {
			continue
		}
		seen[row.TargetID] = struct{}{}
		deduped = append(deduped, row)
	}

	total := len(deduped)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageRows := deduped[start:end]

	jobIDs := make([]int64, 0, len(pageRows))
	for _, row := range pageRows {
		jobIDs = appendUniqueInt64(jobIDs, row.TargetID)
	}
	summaries, err := s.jobPosts.SummariesByIDs(ctx, jobIDs)
	if err != nil {
		return nil, err
	}

	list := make([]apicatalog.BrowseHistoryItem, 0, len(pageRows))
	for _, row := range pageRows {
		summary, ok := summaries[row.TargetID]
		if !ok {
			continue
		}
		list = append(list, apicatalog.BrowseHistoryItem{
			ID:       row.ID,
			Job:      summary,
			ViewedAt: formatDBTime(row.UpdatedAt),
		})
	}
	return &apicatalog.BrowseHistoryListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// ClearBrowseHistory 删除当前用户全部职位浏览记录，返回实际条数。
func (s *Service) ClearBrowseHistory(ctx context.Context) (*apicatalog.BrowseHistoryClearResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	deleted, err := repo.ClearBrowseHistory(ctx, userID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "清空浏览历史失败")
	}
	return &apicatalog.BrowseHistoryClearResult{Deleted: int(deleted)}, nil
}

// RecordBrowseJob 记录当前登录求职者对某职位的浏览，供 POST /api/v1/browse-history 使用。
// 职位不存在、草稿、软删或跨租户返回 404；写入失败返回 500，调用方据此重试。
func (s *Service) RecordBrowseJob(ctx context.Context, jobID int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	if jobID < 1 {
		return errValidation("job_id", "out_of_range", "job_id 必须为正整数")
	}
	exists, err := repo.FavoriteJobExists(ctx, jobID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "职位查询失败")
	}
	if !exists {
		return resp.NewError(consts.CodeNotFound, "职位不存在")
	}
	if err = s.writeBrowse(ctx, userID, jobID); err != nil {
		g.Log().Warningf(ctx, "record browse failed: user_id=%d job_id=%d err=%v", userID, jobID, err)
		return resp.NewError(consts.CodeInternal, "浏览记录写入失败")
	}
	return nil
}

// RecordBrowse 在主流程内记录一次职位浏览：同职位只更新时间，不新增行。
//
// 失败只记 Warning，不影响主流程；显式上报走 RecordBrowseJob。
func (s *Service) RecordBrowse(ctx context.Context, userID, jobID int64) error {
	if err := s.writeBrowse(ctx, userID, jobID); err != nil {
		g.Log().Warningf(ctx, "record browse failed: user_id=%d job_id=%d err=%v", userID, jobID, err)
	}
	return nil
}

// writeBrowse 写入浏览记录：已有同职位记录时只刷新 updated_at。
func (s *Service) writeBrowse(ctx context.Context, userID, jobID int64) error {
	if userID <= 0 || jobID <= 0 {
		return fmt.Errorf("invalid user_id=%d job_id=%d", userID, jobID)
	}

	now := time.Now().UTC().Format(dbTimeLayout)
	row, err := repo.FindBrowseHistory(ctx, userID, jobID)
	if err != nil {
		return fmt.Errorf("lookup: %w", err)
	}
	if row != nil {
		if _, err = repo.TouchBrowseHistory(ctx, row.ID, userID, now); err != nil {
			return fmt.Errorf("touch: %w", err)
		}
		return nil
	}
	if _, err = repo.InsertBrowseHistory(ctx, userID, jobID, now); err != nil {
		return fmt.Errorf("insert: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// 工具
// ---------------------------------------------------------------------------

// appUserID 返回 scope=app 的登录用户 ID；缺失 401，非求职者 403。
func appUserID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, resp.NewError(consts.CodeUnauthorized, "未认证")
	}
	if principal.Scope != consts.ScopeApp {
		return 0, resp.NewError(consts.CodeForbidden, "仅求职者可操作")
	}
	subject := strings.TrimSpace(principal.Subject)
	if index := strings.LastIndexByte(subject, ':'); index >= 0 {
		subject = subject[index+1:]
	}
	id, err := strconv.ParseInt(strings.TrimSpace(subject), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeForbidden, "登录主体无效")
	}
	return id, nil
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	t, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		parsed, parseErr := time.Parse(time.RFC3339, value)
		if parseErr != nil {
			return value
		}
		t = parsed
	}
	return t.In(cst).Format(time.RFC3339)
}

func appendUniqueInt64(values []int64, value int64) []int64 {
	if value <= 0 {
		return values
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func errValidation(field, code, message string) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", map[string]any{
		"errors": []apicatalog.FieldError{{Field: field, Code: code, Message: message}},
	})
}
