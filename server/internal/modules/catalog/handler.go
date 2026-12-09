package catalog

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apicatalog "recruit/server/api/v1/catalog"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// ---------------------------------------------------------------------------
// 行政区划
// ---------------------------------------------------------------------------

// listRegions 处理 GET /api/v1/regions。
//
// parent_code 与 level 都是可选查询参数；同时传入时由 service 以 parent_code 为准。
func (h *handler) listRegions(r *ghttp.Request) {
	parentCode := strings.TrimSpace(r.Get("parent_code").String())
	level := strings.TrimSpace(r.Get("level").String())

	result, err := h.svc.ListRegions(r.Context(), parentCode, level)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 数据字典
// ---------------------------------------------------------------------------

// getDictionary 处理 GET /api/v1/dictionaries/{group}。
func (h *handler) getDictionary(r *ghttp.Request) {
	group := strings.TrimSpace(r.Get("group").String())
	result, err := h.svc.ListDictionary(r.Context(), group)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// replaceDictionary 处理 PUT /admin/v1/dictionaries/{group}，整组全量替换。
func (h *handler) replaceDictionary(r *ghttp.Request) {
	group := strings.TrimSpace(r.Get("group").String())
	var req apicatalog.DictionaryReplaceRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.ReplaceDictionary(r.Context(), group, req)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 行业与职位分类
// ---------------------------------------------------------------------------

// listIndustries 处理 GET /api/v1/industries。
func (h *handler) listIndustries(r *ghttp.Request) {
	result, err := h.svc.ListIndustries(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// listJobCategories 处理 GET /api/v1/job-categories。
func (h *handler) listJobCategories(r *ghttp.Request) {
	result, err := h.svc.ListJobCategories(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// ---------------------------------------------------------------------------
// 收藏
// ---------------------------------------------------------------------------

// listFavorites 处理 GET /api/v1/favorites。
func (h *handler) listFavorites(r *ghttp.Request) {
	result, err := h.svc.ListFavorites(
		r.Context(),
		r.Get("keyword").String(),
		r.Get("city_code").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// addFavorite 处理 PUT /api/v1/favorites/{job_id}，幂等。
func (h *handler) addFavorite(r *ghttp.Request) {
	jobID, err := parseJobID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.AddFavorite(r.Context(), jobID)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// removeFavorite 处理 DELETE /api/v1/favorites/{job_id}，未收藏也返回 204。
func (h *handler) removeFavorite(r *ghttp.Request) {
	jobID, err := parseJobID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.RemoveFavorite(r.Context(), jobID); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// ---------------------------------------------------------------------------
// 浏览历史
// ---------------------------------------------------------------------------

// listBrowseHistory 处理 GET /api/v1/browse-history。
func (h *handler) listBrowseHistory(r *ghttp.Request) {
	result, err := h.svc.ListBrowseHistory(
		r.Context(),
		r.Get("days").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// recordBrowse 处理 POST /api/v1/browse-history：同一职位重复上报只刷新时间。
func (h *handler) recordBrowse(r *ghttp.Request) {
	var req apicatalog.BrowseHistoryRecordRequest
	if err := decodeBody(r, &req, true); err != nil {
		r.SetError(err)
		return
	}
	if err := h.svc.RecordBrowseJob(r.Context(), req.JobID); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// clearBrowseHistory 处理 DELETE /api/v1/browse-history，返回实际删除条数。
func (h *handler) clearBrowseHistory(r *ghttp.Request) {
	result, err := h.svc.ClearBrowseHistory(r.Context())
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}
