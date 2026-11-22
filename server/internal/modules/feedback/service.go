package feedback

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apifb "recruit/server/api/v1/feedback"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	repo "recruit/server/internal/repository/feedback"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var (
	cst = time.FixedZone("CST", 8*3600)

	feedbackTypes   = map[string]bool{"suggestion": true, "bug": true, "experience": true, "other": true}
	feedbackStatus  = map[string]bool{"pending": true, "processing": true, "resolved": true, "closed": true}
	targetTypes     = map[string]bool{"job_post": true, "company": true, "user": true, "article": true, "message": true}
	complaintReason = map[string]bool{"fake_job": true, "fraud": true, "discrimination": true, "harassment": true, "privacy": true, "spam": true, "other": true}
	complaintStatus = map[string]bool{"pending": true, "processing": true, "upheld": true, "rejected": true, "closed": true}
	penalties       = map[string]bool{"none": true, "warning": true, "offline_job": true, "disable_company": true, "ban_user": true}
)

// Service 是反馈与投诉域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// FeedbackListFilter 是反馈列表入参。
type FeedbackListFilter struct {
	Type        string
	Status      string
	Keyword     string
	SLABreached string
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ComplaintListFilter 是投诉列表入参。
type ComplaintListFilter struct {
	TargetType  string
	TargetID    string
	Reason      string
	Status      string
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ---------------------------------------------------------------------------
// 意见反馈
// ---------------------------------------------------------------------------

// ListMine 返回当前用户提交的反馈。
func (s *Service) ListMine(ctx context.Context, status string, page, pageSize int) (*apifb.FeedbackPage, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !feedbackStatus[status] {
		return nil, errValidation([]apifb.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListFeedback(ctx, repo.FeedbackFilter{UserID: userID, Status: status, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	list := make([]apifb.Feedback, 0, len(rows))
	for _, row := range rows {
		list = append(list, toFeedback(row))
	}
	return &apifb.FeedbackPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// Create 提交一条反馈。
func (s *Service) Create(ctx context.Context, req apifb.FeedbackCreateRequest) (*apifb.Feedback, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	req.Type = strings.TrimSpace(req.Type)
	req.Content = strings.TrimSpace(req.Content)
	req.Contact = strings.TrimSpace(req.Contact)
	req.PageURL = strings.TrimSpace(req.PageURL)
	req.AppVersion = strings.TrimSpace(req.AppVersion)
	req.Device = strings.TrimSpace(req.Device)

	var fields []apifb.FieldError
	if !feedbackTypes[req.Type] {
		fields = append(fields, apifb.FieldError{Field: "type", Code: "invalid_enum", Message: "type 取值不合法"})
	}
	if length := utf8.RuneCountInString(req.Content); length < 5 || length > 2000 {
		fields = append(fields, apifb.FieldError{Field: "content", Code: "invalid_length", Message: "content 需为 5-2000 字"})
	}
	fields = appendURLs(fields, "images", req.Images, 9)
	fields = appendLength(fields, "contact", req.Contact, 100)
	fields = appendLength(fields, "page_url", req.PageURL, 500)
	fields = appendLength(fields, "app_version", req.AppVersion, 40)
	fields = appendLength(fields, "device", req.Device, 100)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	data := map[string]any{
		"user_id":     userID,
		"type":        req.Type,
		"content":     req.Content,
		"contact":     req.Contact,
		"status":      "pending",
		"source":      "miniapp",
		"images":      jsonStrings(req.Images),
		"page_url":    nullable(req.PageURL),
		"app_version": nullable(req.AppVersion),
		"device":      nullable(req.Device),
	}
	id, err := repo.CreateFeedback(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈提交失败")
	}
	row, err := repo.GetFeedback(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈提交失败")
	}
	item := toFeedback(*row)
	return &item, nil
}

// GetMine 返回当前用户自己的反馈详情；他人反馈按 404 处理。
func (s *Service) GetMine(ctx context.Context, id int64) (*apifb.Feedback, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetFeedback(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	if row == nil || row.UserID != userID {
		return nil, resp.NewError(consts.CodeNotFound, "反馈不存在")
	}
	item := toFeedback(*row)
	return &item, nil
}

// AdminList 返回后台反馈列表。
func (s *Service) AdminList(ctx context.Context, f FeedbackListFilter) (*apifb.AdminFeedbackPage, error) {
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	fields := validateDateRange(f.CreatedFrom, f.CreatedTo)
	f.Type = strings.TrimSpace(f.Type)
	f.Status = strings.TrimSpace(f.Status)
	f.Keyword = strings.TrimSpace(f.Keyword)
	if f.Type != "" && !feedbackTypes[f.Type] {
		fields = append(fields, apifb.FieldError{Field: "type", Code: "invalid_enum", Message: "type 取值不合法"})
	}
	if f.Status != "" && !feedbackStatus[f.Status] {
		fields = append(fields, apifb.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	if utf8.RuneCountInString(f.Keyword) > 50 {
		fields = append(fields, apifb.FieldError{Field: "keyword", Code: "too_long", Message: "keyword 最长 50 字"})
	}
	sla, filterSLA, slaErr := parseSLABool(f.SLABreached)
	if slaErr != nil {
		fields = append(fields, apifb.FieldError{Field: "sla_breached", Code: "invalid_boolean", Message: "sla_breached 只接受 true/false"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	rows, total, err := repo.ListFeedback(ctx, repo.FeedbackFilter{
		Type: f.Type, Status: f.Status, Keyword: f.Keyword,
		SLABreached: sla, FilterSLA: filterSLA,
		CreatedFrom: normalizeDate(f.CreatedFrom), CreatedTo: normalizeDate(f.CreatedTo),
		Page: page, PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	users, err := repo.LoadUsers(ctx, feedbackUserIDs(rows))
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	list := make([]apifb.AdminFeedback, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAdminFeedback(row, users))
	}
	return &apifb.AdminFeedbackPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGet 返回后台反馈详情。
func (s *Service) AdminGet(ctx context.Context, id int64) (*apifb.AdminFeedback, error) {
	row, err := repo.GetFeedback(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "反馈不存在")
	}
	users, err := repo.LoadUsers(ctx, []int64{row.UserID})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	item := toAdminFeedback(*row, users)
	return &item, nil
}

// Reply 回复反馈；已关闭的反馈拒绝再次回复。
func (s *Service) Reply(ctx context.Context, id int64, req apifb.FeedbackReplyRequest) (*apifb.AdminFeedback, error) {
	adminID, err := adminSubjectID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetFeedback(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "反馈不存在")
	}
	if row.Status == "closed" {
		return nil, resp.NewError(consts.CodeConflict, "反馈已关闭，不能回复")
	}

	req.Reply = strings.TrimSpace(req.Reply)
	req.Status = strings.TrimSpace(req.Status)
	req.InternalNote = strings.TrimSpace(req.InternalNote)
	if req.Status == "" {
		req.Status = "resolved"
	}
	var fields []apifb.FieldError
	if length := utf8.RuneCountInString(req.Reply); length < 1 || length > 2000 {
		fields = append(fields, apifb.FieldError{Field: "reply", Code: "invalid_length", Message: "reply 需为 1-2000 字"})
	}
	if !feedbackStatus[req.Status] {
		fields = append(fields, apifb.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	fields = appendLength(fields, "internal_note", req.InternalNote, 1000)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	now := time.Now().UTC()
	if _, err = repo.UpdateFeedback(ctx, id, map[string]any{
		"reply":         req.Reply,
		"replied_at":    now.Format(dbTimeLayout),
		"replied_by":    adminID,
		"status":        req.Status,
		"internal_note": req.InternalNote,
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈回复失败")
	}
	updated, err := repo.GetFeedback(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈回复失败")
	}
	users, err := repo.LoadUsers(ctx, []int64{updated.UserID})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "反馈回复失败")
	}
	item := toAdminFeedback(*updated, users)
	return &item, nil
}

// ---------------------------------------------------------------------------
// 举报投诉
// ---------------------------------------------------------------------------

// ListMyComplaints 返回当前用户提交的投诉。
func (s *Service) ListMyComplaints(ctx context.Context, status string, page, pageSize int) (*apifb.ComplaintPage, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !complaintStatus[status] {
		return nil, errValidation([]apifb.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListReports(ctx, repo.ReportFilter{UserID: userID, Status: status, Page: page, PageSize: pageSize})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	list := make([]apifb.Complaint, 0, len(rows))
	for _, row := range rows {
		list = append(list, toComplaint(row))
	}
	return &apifb.ComplaintPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// CreateComplaint 提交投诉，并校验被投诉对象存在且属于本租户。
func (s *Service) CreateComplaint(ctx context.Context, req apifb.ComplaintCreateRequest) (*apifb.Complaint, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	req.TargetType = strings.TrimSpace(req.TargetType)
	req.TargetID = strings.TrimSpace(req.TargetID)
	req.Reason = strings.TrimSpace(req.Reason)
	req.Description = strings.TrimSpace(req.Description)
	req.Contact = strings.TrimSpace(req.Contact)

	var fields []apifb.FieldError
	if !targetTypes[req.TargetType] {
		fields = append(fields, apifb.FieldError{Field: "target_type", Code: "invalid_enum", Message: "target_type 取值不合法"})
	}
	targetID, idErr := strconv.ParseInt(req.TargetID, 10, 64)
	if idErr != nil || targetID <= 0 {
		fields = append(fields, apifb.FieldError{Field: "target_id", Code: "invalid_id", Message: "target_id 必须为正整数"})
	}
	if !complaintReason[req.Reason] {
		fields = append(fields, apifb.FieldError{Field: "reason", Code: "invalid_enum", Message: "reason 取值不合法"})
	}
	if length := utf8.RuneCountInString(req.Description); length < 10 || length > 2000 {
		fields = append(fields, apifb.FieldError{Field: "description", Code: "invalid_length", Message: "description 需为 10-2000 字"})
	}
	fields = appendURLs(fields, "evidence_urls", req.EvidenceURLs, 9)
	fields = appendLength(fields, "contact", req.Contact, 100)
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	title, exists, err := repo.TargetExists(ctx, req.TargetType, targetID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉对象校验失败")
	}
	if !exists {
		return nil, resp.NewError(consts.CodeNotFound, "投诉对象不存在")
	}

	anonymous := 0
	if req.Anonymous {
		anonymous = 1
	}
	id, err := repo.CreateReport(ctx, map[string]any{
		"reporter_user_id": userID,
		"target_type":      req.TargetType,
		"target_id":        targetID,
		"target_title":     title,
		"reason":           req.Reason,
		"description":      req.Description,
		"status":           "pending",
		"contact":          req.Contact,
		"anonymous":        anonymous,
		"evidence_urls":    jsonStrings(req.EvidenceURLs),
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉提交失败")
	}
	row, err := repo.GetReport(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉提交失败")
	}
	item := toComplaint(*row)
	return &item, nil
}

// GetMyComplaint 返回当前用户自己的投诉详情。
func (s *Service) GetMyComplaint(ctx context.Context, id int64) (*apifb.Complaint, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetReport(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	if row == nil || row.ReporterUserID != userID {
		return nil, resp.NewError(consts.CodeNotFound, "投诉不存在")
	}
	item := toComplaint(*row)
	return &item, nil
}

// AdminListComplaints 返回后台投诉列表。
func (s *Service) AdminListComplaints(ctx context.Context, f ComplaintListFilter) (*apifb.AdminComplaintPage, error) {
	page, pageSize := consts.NormalizePage(f.Page, f.PageSize)
	fields := validateDateRange(f.CreatedFrom, f.CreatedTo)
	f.TargetType = strings.TrimSpace(f.TargetType)
	f.TargetID = strings.TrimSpace(f.TargetID)
	f.Reason = strings.TrimSpace(f.Reason)
	f.Status = strings.TrimSpace(f.Status)
	if f.TargetType != "" && !targetTypes[f.TargetType] {
		fields = append(fields, apifb.FieldError{Field: "target_type", Code: "invalid_enum", Message: "target_type 取值不合法"})
	}
	if f.Reason != "" && !complaintReason[f.Reason] {
		fields = append(fields, apifb.FieldError{Field: "reason", Code: "invalid_enum", Message: "reason 取值不合法"})
	}
	if f.Status != "" && !complaintStatus[f.Status] {
		fields = append(fields, apifb.FieldError{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"})
	}
	var targetID int64
	if f.TargetID != "" {
		parsed, err := strconv.ParseInt(f.TargetID, 10, 64)
		if err != nil || parsed <= 0 {
			fields = append(fields, apifb.FieldError{Field: "target_id", Code: "invalid_id", Message: "target_id 必须为正整数"})
		} else {
			targetID = parsed
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	rows, total, err := repo.ListReports(ctx, repo.ReportFilter{
		TargetType: f.TargetType, TargetID: targetID, Reason: f.Reason, Status: f.Status,
		CreatedFrom: normalizeDate(f.CreatedFrom), CreatedTo: normalizeDate(f.CreatedTo),
		Page: page, PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	users, err := repo.LoadUsers(ctx, reportUserIDs(rows))
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	since := time.Now().UTC().AddDate(0, 0, -90).Format(dbTimeLayout)
	list := make([]apifb.AdminComplaint, 0, len(rows))
	for _, row := range rows {
		count, countErr := repo.CountSameTarget(ctx, row.TargetType, row.TargetID, since)
		if countErr != nil {
			count = 0
		}
		list = append(list, toAdminComplaint(row, users, count))
	}
	return &apifb.AdminComplaintPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminGetComplaint 返回后台投诉详情。
func (s *Service) AdminGetComplaint(ctx context.Context, id int64) (*apifb.AdminComplaint, error) {
	row, err := repo.GetReport(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "投诉不存在")
	}
	users, err := repo.LoadUsers(ctx, []int64{row.ReporterUserID})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	since := time.Now().UTC().AddDate(0, 0, -90).Format(dbTimeLayout)
	count, err := repo.CountSameTarget(ctx, row.TargetType, row.TargetID, since)
	if err != nil {
		count = 0
	}
	item := toAdminComplaint(*row, users, count)
	return &item, nil
}

// HandleComplaint 处理投诉：只允许 pending/processing 进入 upheld/rejected。
func (s *Service) HandleComplaint(ctx context.Context, id int64, req apifb.ComplaintHandleRequest) (*apifb.AdminComplaint, error) {
	adminID, err := adminSubjectID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := repo.GetReport(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "投诉不存在")
	}
	if row.Status != "pending" && row.Status != "processing" {
		return nil, resp.NewError(consts.CodeConflict, "投诉已处理，不能重复处理")
	}

	req.Result = strings.TrimSpace(req.Result)
	req.Penalty = strings.TrimSpace(req.Penalty)
	req.Note = strings.TrimSpace(req.Note)
	var fields []apifb.FieldError
	if req.Result != "upheld" && req.Result != "rejected" {
		fields = append(fields, apifb.FieldError{Field: "result", Code: "invalid_enum", Message: "result 只允许 upheld 或 rejected"})
	}
	if !penalties[req.Penalty] {
		fields = append(fields, apifb.FieldError{Field: "penalty", Code: "invalid_enum", Message: "penalty 取值不合法"})
	}
	if length := utf8.RuneCountInString(req.Note); length < 2 || length > 1000 {
		fields = append(fields, apifb.FieldError{Field: "note", Code: "invalid_length", Message: "note 需为 2-1000 字"})
	}
	if req.Result == "rejected" && req.Penalty != "" && req.Penalty != "none" {
		fields = append(fields, apifb.FieldError{Field: "penalty", Code: "invalid_combination", Message: "rejected 时 penalty 必须为 none"})
	}
	if req.Result == "upheld" && req.Penalty == "" {
		fields = append(fields, apifb.FieldError{Field: "penalty", Code: "required", Message: "upheld 时必须给出处罚措施"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	if _, err = repo.UpdateReport(ctx, id, map[string]any{
		"status":        req.Result,
		"result":        req.Result,
		"penalty":       req.Penalty,
		"handle_remark": req.Note,
		"handled_by":    adminID,
		"handled_at":    time.Now().UTC().Format(dbTimeLayout),
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉处理失败")
	}
	updated, err := repo.GetReport(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉处理失败")
	}
	users, err := repo.LoadUsers(ctx, []int64{updated.ReporterUserID})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "投诉处理失败")
	}
	since := time.Now().UTC().AddDate(0, 0, -90).Format(dbTimeLayout)
	count, _ := repo.CountSameTarget(ctx, updated.TargetType, updated.TargetID, since)
	item := toAdminComplaint(*updated, users, count)
	return &item, nil
}

// ---------------------------------------------------------------------------
// 转换与校验
// ---------------------------------------------------------------------------

func toFeedback(row model.Feedback) apifb.Feedback {
	item := apifb.Feedback{
		ID:         row.ID,
		Type:       row.Type,
		Content:    row.Content,
		Images:     parseJSONStrings(row.Images),
		Contact:    optionalString(row.Contact),
		PageURL:    optionalStringPtr(row.PageURL),
		AppVersion: optionalStringPtr(row.AppVersion),
		Device:     optionalStringPtr(row.Device),
		Status:     row.Status,
		Reply:      optionalString(row.Reply),
		RepliedAt:  formatDBTimePtr(row.RepliedAt),
		CreatedAt:  formatDBTime(row.CreatedAt),
	}
	return item
}

func toAdminFeedback(row model.Feedback, users map[int64]model.User) apifb.AdminFeedback {
	item := apifb.AdminFeedback{
		Feedback:     toFeedback(row),
		InternalNote: optionalString(row.InternalNote),
		SLABreached:  slaBreached(row),
	}
	if user, ok := users[row.UserID]; ok {
		summary := toUserSummary(user)
		item.User = &summary
	}
	return item
}

func toComplaint(row model.Report) apifb.Complaint {
	item := apifb.Complaint{
		ID:           row.ID,
		TargetType:   row.TargetType,
		TargetID:     strconv.FormatInt(row.TargetID, 10),
		TargetTitle:  optionalString(row.TargetTitle),
		Reason:       row.Reason,
		Description:  derefString(row.Description),
		EvidenceURLs: parseJSONStrings(row.EvidenceURLs),
		Contact:      optionalString(row.Contact),
		Anonymous:    row.Anonymous == 1,
		Status:       row.Status,
		Result:       optionalEnum(row.Result, map[string]bool{"upheld": true, "rejected": true}),
		Penalty:      optionalEnum(row.Penalty, penalties),
		HandledAt:    formatDBTimePtr(row.HandledAt),
		CreatedAt:    formatDBTime(row.CreatedAt),
	}
	return item
}

func toAdminComplaint(row model.Report, users map[int64]model.User, sameTargetCount int) apifb.AdminComplaint {
	item := apifb.AdminComplaint{
		Complaint:       toComplaint(row),
		Note:            optionalString(row.InternalNote),
		SameTargetCount: sameTargetCount,
	}
	if row.Anonymous == 0 {
		if user, ok := users[row.ReporterUserID]; ok {
			summary := toUserSummary(user)
			item.Submitter = &summary
		}
	}
	return item
}

func toUserSummary(user model.User) apifb.UserSummary {
	return apifb.UserSummary{
		ID:           user.ID,
		Nickname:     user.Nickname,
		AvatarURL:    user.Avatar,
		MobileMasked: maskMobile(user.Mobile),
	}
}

func slaBreached(row model.Feedback) bool {
	if row.Status == "resolved" || row.Status == "closed" {
		return false
	}
	created, err := time.ParseInLocation(dbTimeLayout, row.CreatedAt, time.UTC)
	if err != nil {
		return false
	}
	return time.Now().Add(-48 * time.Hour).After(created)
}

func feedbackUserIDs(rows []model.Feedback) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.UserID > 0 {
			ids = appendUnique(ids, row.UserID)
		}
	}
	return ids
}

func reportUserIDs(rows []model.Report) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ReporterUserID > 0 {
			ids = appendUnique(ids, row.ReporterUserID)
		}
	}
	return ids
}

func appendUnique(values []int64, value int64) []int64 {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func parseSLABool(raw string) (bool, bool, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return false, false, nil
	}
	if raw == "true" || raw == "1" {
		return true, true, nil
	}
	if raw == "false" || raw == "0" {
		return false, true, nil
	}
	return false, false, errors.New("invalid boolean")
}

func validateDateRange(from, to string) []apifb.FieldError {
	var fields []apifb.FieldError
	if strings.TrimSpace(from) != "" && normalizeDate(from) == "" {
		fields = append(fields, apifb.FieldError{Field: "created_from", Code: "invalid_date", Message: "created_from 需为 YYYY-MM-DD"})
	}
	if strings.TrimSpace(to) != "" && normalizeDate(to) == "" {
		fields = append(fields, apifb.FieldError{Field: "created_to", Code: "invalid_date", Message: "created_to 需为 YYYY-MM-DD"})
	}
	return fields
}

func normalizeDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return ""
	}
	return parsed.Format("2006-01-02")
}

func appendLength(fields []apifb.FieldError, field, value string, max int) []apifb.FieldError {
	if utf8.RuneCountInString(value) > max {
		return append(fields, apifb.FieldError{Field: field, Code: "too_long", Message: field + " 超出长度限制"})
	}
	return fields
}

func appendURLs(fields []apifb.FieldError, field string, values []string, max int) []apifb.FieldError {
	if len(values) > max {
		return append(fields, apifb.FieldError{Field: field, Code: "too_many", Message: field + " 最多 " + strconv.Itoa(max) + " 项"})
	}
	for _, value := range values {
		if !strings.HasPrefix(strings.TrimSpace(value), "https://") {
			return append(fields, apifb.FieldError{Field: field, Code: "invalid_url", Message: field + " 必须是 HTTPS 地址"})
		}
	}
	return fields
}

func jsonStrings(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	payload, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(payload)
}

func parseJSONStrings(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return []string{}
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return []string{}
	}
	if values == nil {
		return []string{}
	}
	return values
}

func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return strings.TrimSpace(value)
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func optionalStringPtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func optionalEnum(value string, allowed map[string]bool) *string {
	value = strings.TrimSpace(value)
	if value == "" || !allowed[value] {
		return nil
	}
	return &value
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		if fallback, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			parsed = fallback
		} else {
			return value
		}
	}
	return parsed.In(cst).Format(time.RFC3339)
}

func formatDBTimePtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	formatted := formatDBTime(*value)
	return &formatted
}

func maskMobile(value string) string {
	value = strings.TrimSpace(value)
	if len(value) != 11 {
		return value
	}
	return value[:3] + "****" + value[7:]
}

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

func adminSubjectID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, resp.NewError(consts.CodeUnauthorized, "未认证")
	}
	if principal.Scope != consts.ScopeAdmin {
		return 0, resp.NewError(consts.CodeForbidden, "仅租户管理员可操作")
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil || id <= 0 {
		return 0, resp.NewError(consts.CodeForbidden, "登录主体无效")
	}
	return id, nil
}

func errValidation(fields []apifb.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}
