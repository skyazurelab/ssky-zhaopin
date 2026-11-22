package catalog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	apicatalog "recruit/server/api/v1/catalog"
	"recruit/server/internal/consts"
)

func decodeFieldErrors(t *testing.T, env envelope) []apicatalog.FieldError {
	t.Helper()
	var data struct {
		Errors []apicatalog.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode field errors %s: %v", env.Data, err)
	}
	return data.Errors
}

// ---------------------------------------------------------------------------
// 数据字典
// ---------------------------------------------------------------------------

func TestGetDictionaryMapsFieldsAndFiltersDisabled(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/gender", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	result := decodeData[apicatalog.DictionaryResult](t, body)
	if result.Group != "gender" {
		t.Fatalf("group = %q, want gender", result.Group)
	}
	if len(result.List) != 3 {
		t.Fatalf("list = %+v, want 3 条（停用项必须被过滤）", result.List)
	}

	male := result.List[0]
	if male.Value != "male" || male.Label != "男" || male.Sort != 1 {
		t.Fatalf("first item = %+v, want male/男/1", male)
	}
	if male.Extra == nil || male.Extra["color"] != "#3b82f6" {
		t.Fatalf("male extra = %+v, want color=#3b82f6", male.Extra)
	}
	if result.List[1].Extra != nil {
		t.Fatalf("female extra = %+v, want null", result.List[1].Extra)
	}
	for _, item := range result.List {
		if item.Value == "disabled_item" {
			t.Fatalf("disabled item leaked into list: %+v", result.List)
		}
	}
}

func TestGetDictionaryIsTenantScoped(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/gender", "tenant-b", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}

	result := decodeData[apicatalog.DictionaryResult](t, body)
	if len(result.List) != 1 {
		t.Fatalf("list = %+v, want 1 条（只含租户 B 自己的项）", result.List)
	}
	if result.List[0].Label != "男(租户B)" {
		t.Fatalf("label = %q, want 租户 B 的项", result.List[0].Label)
	}
}

func TestGetDictionaryUnknownGroupReturns422(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/hobby", "tenant-a", "", nil)
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("status = %d, body=%+v, want 422", response.StatusCode, body)
	}
	errors := decodeFieldErrors(t, body)
	if len(errors) != 1 || errors[0].Field != "group" || errors[0].Code != "invalid" {
		t.Fatalf("field errors = %+v, want group/invalid", errors)
	}
}

func TestGetDictionaryEmptyGroupReturns404(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/dictionaries/salary_unit", "tenant-a", "", nil)
	if response.StatusCode != http.StatusNotFound || body.Code != consts.CodeNotFound {
		t.Fatalf("status = %d, body=%+v, want 404", response.StatusCode, body)
	}
}

func TestReplaceDictionaryFullReplace(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeAdmin)
	payload := map[string]any{"items": []map[string]any{
		{"value": "bachelor", "label": "本科", "sort": 2, "extra": map[string]any{"tag": "b"}},
		{"value": "master", "label": "硕士", "sort": 1},
	}}

	response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", token, payload)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200/code=0", response.StatusCode, body)
	}
	result := decodeData[apicatalog.DictionaryResult](t, body)
	if len(result.List) != 2 {
		t.Fatalf("list = %+v, want 2 条", result.List)
	}
	if result.List[0].Value != "master" || result.List[1].Value != "bachelor" {
		t.Fatalf("order = [%s, %s], want sort 升序 [master, bachelor]", result.List[0].Value, result.List[1].Value)
	}
	if result.List[1].Extra == nil || result.List[1].Extra["tag"] != "b" {
		t.Fatalf("bachelor extra = %+v, want tag=b", result.List[1].Extra)
	}

	// 旧项 high_school 必须被删除，tenant 2 的同类数据不受影响。
	count, err := env.db.Model("dict_item").Ctx(context.Background()).
		Where("tenant_id", 1).Where("dict_key", "education").Count()
	if err != nil {
		t.Fatalf("count dict: %v", err)
	}
	if count != 2 {
		t.Fatalf("rows = %d, want 2（未提交的旧项应被删除）", count)
	}
	response, body = env.do(http.MethodGet, "/api/v1/dictionaries/education", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get after replace status = %d, body=%+v", response.StatusCode, body)
	}
	if got := decodeData[apicatalog.DictionaryResult](t, body); len(got.List) != 2 {
		t.Fatalf("get list = %+v, want 2 条", got.List)
	}
}

func TestReplaceDictionaryValidation(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeAdmin)

	duplicate := map[string]any{"items": []map[string]any{
		{"value": "same", "label": "一", "sort": 1},
		{"value": "same", "label": "二", "sort": 2},
	}}
	response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", token, duplicate)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate status = %d, body=%+v, want 422", response.StatusCode, body)
	}
	if errors := decodeFieldErrors(t, body); len(errors) != 1 || errors[0].Code != "duplicate" {
		t.Fatalf("duplicate errors = %+v, want code=duplicate", errors)
	}

	missing := map[string]any{}
	response, body = env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", token, missing)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("missing items status = %d, body=%+v, want 422", response.StatusCode, body)
	}

	emptyValue := map[string]any{"items": []map[string]any{{"value": " ", "label": "空值", "sort": 1}}}
	response, body = env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", token, emptyValue)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("empty value status = %d, body=%+v, want 422", response.StatusCode, body)
	}
}

func TestReplaceDictionaryRequiresAdminPermission(t *testing.T) {
	env := newEnv(t)
	payload := map[string]any{"items": []map[string]any{{"value": "x", "label": "X", "sort": 1}}}

	response, body := env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", "", payload)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, body=%+v, want 401", response.StatusCode, body)
	}

	appToken := env.token(1, "1001", consts.ScopeApp)
	response, body = env.do(http.MethodPut, "/admin/v1/dictionaries/education", "tenant-a", appToken, payload)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("app token status = %d, body=%+v, want 403", response.StatusCode, body)
	}
}

// ---------------------------------------------------------------------------
// 行业与职位分类
// ---------------------------------------------------------------------------

func TestListIndustriesAggregatesJobCount(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/industries", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}

	result := decodeData[apicatalog.IndustryListResult](t, body)
	if len(result.List) != 2 {
		t.Fatalf("list = %+v, want 2 条（停用行业不返回）", result.List)
	}
	if result.List[0].ID != 1 || result.List[0].Name != "互联网" {
		t.Fatalf("first = %+v, want 1/互联网", result.List[0])
	}
	// 互联网：企业 10 的 published 未删职位 9001、9002；9003 下线、9004 软删、9006 草稿均不计。
	if result.List[0].JobCount != 2 {
		t.Fatalf("industry 1 job_count = %d, want 2", result.List[0].JobCount)
	}
	// 智能制造：企业 11 的 9008。
	if result.List[1].JobCount != 1 {
		t.Fatalf("industry 2 job_count = %d, want 1", result.List[1].JobCount)
	}
	if result.List[0].Icon != nil || result.List[0].Hot {
		t.Fatalf("industry icon/hot = %v/%v, want null/false", result.List[0].Icon, result.List[0].Hot)
	}
}

func TestListJobCategoriesBuildsTreeAndRollsUpCount(t *testing.T) {
	env := newEnv(t)
	response, body := env.do(http.MethodGet, "/api/v1/job-categories", "tenant-a", "", nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}

	result := decodeData[apicatalog.JobCategoryTreeResult](t, body)
	if len(result.List) != 3 {
		t.Fatalf("roots = %+v, want 3 个顶级分类（停用分类不返回）", result.List)
	}
	tech := result.List[0]
	if tech.ID != 20 || tech.Name != "技术" || tech.ParentID != nil {
		t.Fatalf("root = %+v, want 20/技术/parent=null", tech)
	}
	if tech.Icon == nil || *tech.Icon != "code" {
		t.Fatalf("tech icon = %v, want code", tech.Icon)
	}
	// 技术 = 9005(后端) + 9001(Go) + 9002(前端) = 3；9003 下线、9004 软删不计。
	if tech.JobCount != 3 {
		t.Fatalf("tech job_count = %d, want 3（含子分类累计）", tech.JobCount)
	}
	if len(tech.Children) != 2 {
		t.Fatalf("tech children = %+v, want 2", tech.Children)
	}
	if tech.Children[0].ID != 21 || tech.Children[0].JobCount != 2 {
		t.Fatalf("backend node = %+v, want 21/2（含 Go 子节点）", tech.Children[0])
	}
	if len(tech.Children[0].Children) != 1 || tech.Children[0].Children[0].ID != 23 {
		t.Fatalf("go node = %+v, want 23", tech.Children[0].Children)
	}
	product := result.List[1]
	if product.ID != 30 || product.JobCount != 1 {
		t.Fatalf("product = %+v, want 30/1", product)
	}
	if result.List[2].ID != 40 || len(result.List[2].Children) != 0 {
		t.Fatalf("operation = %+v, want 40 且 children=[]", result.List[2])
	}
}

// ---------------------------------------------------------------------------
// 收藏
// ---------------------------------------------------------------------------

func TestListFavoritesIsUserScoped(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeApp)
	response, body := env.do(http.MethodGet, "/api/v1/favorites", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}

	result := decodeData[apicatalog.FavoriteListResult](t, body)
	// user 1 有 3 条收藏，其中 9004 已软删：列表与 total 都排除，保持分页一致。
	if result.Total != 2 {
		t.Fatalf("total = %d, want 2（软删职位不计入分页）", result.Total)
	}
	if len(result.List) != 2 {
		t.Fatalf("list = %+v, want 2 条（软删职位不返回）", result.List)
	}
	if result.List[0].Job.ID != 9003 || result.List[1].Job.ID != 9001 {
		t.Fatalf("order = [%d, %d], want 收藏时间倒序 [9003, 9001]", result.List[0].Job.ID, result.List[1].Job.ID)
	}
	if result.List[1].Job.Company.Name != "Acme 科技" {
		t.Fatalf("job company = %+v, want Acme 科技", result.List[1].Job.Company)
	}
	if !strings.HasSuffix(result.List[1].CreatedAt, "+08:00") {
		t.Fatalf("created_at = %q, want RFC3339 +08:00", result.List[1].CreatedAt)
	}
}

func TestAddFavoriteIsIdempotent(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeApp)

	for i := 0; i < 2; i++ {
		response, body := env.do(http.MethodPut, "/api/v1/favorites/9002", "tenant-a", token, nil)
		if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
			t.Fatalf("round %d status = %d, body=%+v, want 200", i, response.StatusCode, body)
		}
		result := decodeData[apicatalog.FavoriteResult](t, body)
		if result.JobID != 9002 || !result.Favorited {
			t.Fatalf("result = %+v, want 9002/favorited", result)
		}
	}

	count, err := env.db.Model("favorite").Ctx(context.Background()).
		Where("tenant_id", 1).Where("user_id", 1).Where("target_id", 9002).Count()
	if err != nil {
		t.Fatalf("count favorite: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1（重复收藏不产生新行）", count)
	}
}

func TestAddFavoriteRejectsUnavailableJob(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeApp)

	for _, jobID := range []string{"999999", "9004", "9006"} {
		response, body := env.do(http.MethodPut, "/api/v1/favorites/"+jobID, "tenant-a", token, nil)
		if response.StatusCode != http.StatusNotFound || body.Code != consts.CodeNotFound {
			t.Fatalf("job %s status = %d, body=%+v, want 404（不存在/软删/草稿）", jobID, response.StatusCode, body)
		}
	}

	// 租户 B 的职位对租户 A 不可见，同样按 404 处理。
	response, body := env.do(http.MethodPut, "/api/v1/favorites/9007", "tenant-a", token, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant status = %d, body=%+v, want 404", response.StatusCode, body)
	}
}

func TestRemoveFavoriteIsIdempotent(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1", consts.ScopeApp)

	for i := 0; i < 2; i++ {
		response, body := env.do(http.MethodDelete, "/api/v1/favorites/9001", "tenant-a", token, nil)
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("round %d status = %d, body=%+v, want 204", i, response.StatusCode, body)
		}
	}

	count, err := env.db.Model("favorite").Ctx(context.Background()).
		Where("tenant_id", 1).Where("user_id", 1).Where("target_id", 9001).Count()
	if err != nil {
		t.Fatalf("count favorite: %v", err)
	}
	if count != 0 {
		t.Fatalf("rows = %d, want 0", count)
	}
}

func TestFavoriteEndpointsRequireToken(t *testing.T) {
	env := newEnv(t)
	for _, request := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/favorites"},
		{http.MethodPut, "/api/v1/favorites/9001"},
		{http.MethodDelete, "/api/v1/favorites/9001"},
	} {
		response, body := env.do(request.method, request.path, "tenant-a", "", nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s %s status = %d, body=%+v, want 401", request.method, request.path, response.StatusCode, body)
		}
	}
}

// ---------------------------------------------------------------------------
// 浏览历史
// ---------------------------------------------------------------------------

func seedBrowseHistory(t *testing.T, env *testEnv) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC()
	rows := []g.Map{
		{"tenant_id": 1, "user_id": 1, "target_type": "job", "target_id": 9001,
			"created_at": now.AddDate(0, 0, -3).Format(testDBLayout), "updated_at": now.AddDate(0, 0, -3).Format(testDBLayout)},
		{"tenant_id": 1, "user_id": 1, "target_type": "job", "target_id": 9001,
			"created_at": now.AddDate(0, 0, -1).Format(testDBLayout), "updated_at": now.AddDate(0, 0, -1).Format(testDBLayout)},
		{"tenant_id": 1, "user_id": 1, "target_type": "job", "target_id": 9002,
			"created_at": now.AddDate(0, 0, -2).Format(testDBLayout), "updated_at": now.AddDate(0, 0, -2).Format(testDBLayout)},
		{"tenant_id": 1, "user_id": 1, "target_type": "job", "target_id": 9008,
			"created_at": now.AddDate(0, 0, -200).Format(testDBLayout), "updated_at": now.AddDate(0, 0, -200).Format(testDBLayout)},
	}
	for _, row := range rows {
		if _, err := env.db.Model("browse_history").Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("seed browse history: %v", err)
		}
	}
}

func TestListBrowseHistoryDedupesAndFiltersWindow(t *testing.T) {
	env := newEnv(t)
	seedBrowseHistory(t, env)
	token := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodGet, "/api/v1/browse-history?days=90", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}

	t.Logf("browse data=%s", body.Data)
	result := decodeData[apicatalog.BrowseHistoryListResult](t, body)
	// 9001 有两条记录但只保留最近一次；9008 超出 90 天窗口。
	if result.Total != 2 || len(result.List) != 2 {
		t.Fatalf("total/list = %d/%+v, want 2（同职位去重 + 时间窗过滤）", result.Total, result.List)
	}
	if result.List[0].Job.ID != 9001 || result.List[1].Job.ID != 9002 {
		t.Fatalf("order = [%d, %d], want 最近浏览在前 [9001, 9002]", result.List[0].Job.ID, result.List[1].Job.ID)
	}
	if result.List[0].Job.Title != "高级 Go 后端工程师" {
		t.Fatalf("job summary title = %q, want 高级 Go 后端工程师", result.List[0].Job.Title)
	}
	if !strings.HasSuffix(result.List[0].ViewedAt, "+08:00") {
		t.Fatalf("viewed_at = %q, want RFC3339 +08:00", result.List[0].ViewedAt)
	}

	response, body = env.do(http.MethodGet, "/api/v1/browse-history?days=0", "tenant-a", token, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("days=0 status = %d, body=%+v, want 422", response.StatusCode, body)
	}
}

func TestClearBrowseHistoryReturnsDeletedRows(t *testing.T) {
	env := newEnv(t)
	seedBrowseHistory(t, env)
	token := env.token(1, "1", consts.ScopeApp)

	response, body := env.do(http.MethodDelete, "/api/v1/browse-history", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK || body.Code != consts.CodeOK {
		t.Fatalf("status = %d, body=%+v, want 200", response.StatusCode, body)
	}
	result := decodeData[apicatalog.BrowseHistoryClearResult](t, body)
	if result.Deleted != 4 {
		t.Fatalf("deleted = %d, want 4（按行删除，不做去重）", result.Deleted)
	}

	response, body = env.do(http.MethodGet, "/api/v1/browse-history", "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list after clear status = %d, body=%+v", response.StatusCode, body)
	}
	list := decodeData[apicatalog.BrowseHistoryListResult](t, body)
	if list.Total != 0 || len(list.List) != 0 {
		t.Fatalf("after clear = %+v, want 空列表", list)
	}
}

func TestBrowseHistoryRequiresToken(t *testing.T) {
	env := newEnv(t)
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		response, body := env.do(method, "/api/v1/browse-history", "tenant-a", "", nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s status = %d, body=%+v, want 401", method, response.StatusCode, body)
		}
	}
}
