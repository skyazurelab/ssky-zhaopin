package notification

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"recruit/server/api/v1/notifications"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	repo "recruit/server/internal/repository/notification"
	resp "recruit/server/internal/response"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const (
	receiverUser        = "user"
	receiverCompanyUser = "company_user"

	dbTimeLayout = "2006-01-02 15:04:05"

	statusDraft     = "draft"
	statusPublished = "published"

	targetAll     = 1
	targetUser    = 2
	targetCompany = 3

	templateBodyLimit = 1000
	templateTitleMin  = 2
	templateTitleMax  = 60

	maxAudienceIDs = 500
	listSinceDays  = 90
)

var (
	cst = time.FixedZone("CST", 8*3600)

	variablePattern = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]+)\s*\}\}`)

	notificationTypes = map[string]bool{
		"application": true, "interview": true, "audit": true, "order": true,
		"quota": true, "announcement": true, "system": true,
	}

	notificationChannels = map[string]bool{
		"inapp": true, "sms": true, "email": true, "wechat_subscribe": true,
	}

	linkTypes = map[string]bool{
		"job": true, "company": true, "application": true, "interview": true,
		"article": true, "activity": true, "order": true, "url": true,
	}

	audienceTypes = map[string]bool{
		"all_users": true, "all_companies": true, "users": true, "companies": true,
	}
)

// Service 承载通知域的收件人隔离、群发与模板校验逻辑。
type Service struct {
	// broadcastCache 记录超量/全量群发的任务占位，key 含租户与 task_id，TTL 24h。
	broadcastCache *gcache.Cache
}

// NewService 创建通知服务。
func NewService() *Service {
	return &Service{broadcastCache: gcache.New()}
}

// NotifyInput 是跨域写入站内信的入参，供 M3-T3 事件接线复用。
type NotifyInput struct {
	ReceiverType string
	ReceiverID   int64
	BizType      string
	Title        string
	Content      string
	LinkType     string
	LinkValue    string
}

// ---------------------------------------------------------------------------
// 错误构造
// ---------------------------------------------------------------------------

func errNotFound() error { return resp.NewError(consts.CodeNotFound, "资源不存在") }
func errUnauthorized() error {
	return resp.NewError(consts.CodeUnauthorized, "未认证")
}
func errForbidden(message string) error {
	if message == "" {
		message = "无权执行该操作"
	}
	return resp.NewError(consts.CodeForbidden, message)
}
func errValidation(fields []notifications.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}
func errInternal(message string) error {
	return resp.NewError(consts.CodeInternal, message)
}

func fieldError(field, code, message string) notifications.FieldError {
	return notifications.FieldError{Field: field, Code: code, Message: message}
}

// ---------------------------------------------------------------------------
// 操作人解析
// ---------------------------------------------------------------------------

// appUserID 返回 scope=app 的登录用户 ID；非 app scope 一律 403。
func appUserID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, errUnauthorized()
	}
	if principal.Scope != consts.ScopeApp {
		return 0, errForbidden("仅求职者可操作通知")
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return 0, errForbidden("登录主体无效")
	}
	return id, nil
}

// companyUserID 返回当前企业子账号 ID，收件箱按子账号隔离。
//
// 兼容两种登录主体：company_user:{id}（或纯 id）与历史 company:{company_id}。
// 后者无法定位具体子账号时回落到该企业的主账号。
func companyUserID(ctx context.Context) (int64, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0, errUnauthorized()
	}
	if principal.Scope != consts.ScopeCompany {
		return 0, errForbidden("仅企业账号可操作通知")
	}
	subject := strings.TrimSpace(principal.Subject)
	if strings.HasPrefix(subject, "company:") {
		companyID, err := parsePositiveID(strings.TrimPrefix(subject, "company:"))
		if err != nil {
			return 0, errForbidden("企业身份无效")
		}
		owner, lookupErr := repo.FindOwnerCompanyUser(ctx, companyID)
		if lookupErr != nil {
			return 0, errInternal("企业账号查询失败")
		}
		if owner == nil {
			return 0, errForbidden("企业账号不存在")
		}
		return owner.ID, nil
	}
	id, err := subjectID(subject)
	if err != nil {
		return 0, errForbidden("企业身份无效")
	}
	member, lookupErr := repo.GetCompanyUser(ctx, id)
	if lookupErr != nil {
		return 0, errInternal("企业账号查询失败")
	}
	if member == nil {
		return 0, errForbidden("企业账号不存在")
	}
	if member.Status == consts.AccountStatusDisabled {
		return 0, errForbidden("企业账号已停用")
	}
	return member.ID, nil
}

func requireAdmin(ctx context.Context) error {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return errUnauthorized()
	}
	if principal.Scope != consts.ScopeAdmin {
		return errForbidden("仅租户后台可访问")
	}
	return nil
}

func adminID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok || principal.Scope != consts.ScopeAdmin {
		return 0
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return 0
	}
	return id
}

func subjectID(subject string) (int64, error) {
	value := strings.TrimSpace(subject)
	if index := strings.LastIndexByte(value, ':'); index >= 0 {
		value = value[index+1:]
	}
	return parsePositiveID(value)
}

func parsePositiveID(value string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid subject id")
	}
	return id, nil
}

// ---------------------------------------------------------------------------
// 跨域写入
// ---------------------------------------------------------------------------

// Notify 只写一行 user_notice：不渲染模板、不推短信/邮件/微信通道。
//
// M3-T3 的事件接线直接调用本方法；失败由调用方记录日志，不回滚主业务。
func (s *Service) Notify(ctx context.Context, in NotifyInput) error {
	receiverType := strings.TrimSpace(in.ReceiverType)
	if receiverType != receiverUser && receiverType != receiverCompanyUser {
		return errValidation([]notifications.FieldError{
			fieldError("receiver_type", "invalid", "receiver_type 只能是 user/company_user"),
		})
	}
	if in.ReceiverID <= 0 {
		return errValidation([]notifications.FieldError{
			fieldError("receiver_id", "required", "receiver_id 必须为正整数"),
		})
	}
	bizType := strings.TrimSpace(in.BizType)
	if bizType == "" {
		bizType = "system"
	}
	if !notificationTypes[bizType] {
		return errValidation([]notifications.FieldError{
			fieldError("biz_type", "invalid", "biz_type 取值不合法"),
		})
	}
	now := repo.NowString()
	if err := repo.CreateUserNotice(ctx, g.Map{
		"receiver_type": receiverType,
		"receiver_id":   in.ReceiverID,
		"biz_type":      bizType,
		"title":         strings.TrimSpace(in.Title),
		"content":       in.Content,
		"is_read":       0,
		"link_type":     strings.TrimSpace(in.LinkType),
		"link_value":    strings.TrimSpace(in.LinkValue),
		"created_at":    now,
		"updated_at":    now,
	}); err != nil {
		return errInternal("通知写入失败")
	}
	return nil
}

// CompanyEventInput 是企业侧业务事件的站内信入参，供 application / interview 域复用。
type CompanyEventInput struct {
	CompanyID int64
	BizType   string
	Title     string
	Content   string
	LinkType  string
	LinkValue string
}

// NotifyCompanyOwner 给企业主账号发一条站内信；企业内部没有 active 主账号时返回 nil。
//
// 事件接线在业务事务提交后调用本方法；失败只由调用方记录日志，不回滚主业务。
func (s *Service) NotifyCompanyOwner(ctx context.Context, in CompanyEventInput) error {
	if in.CompanyID <= 0 {
		return nil
	}
	owner, err := repo.FindOwnerCompanyUser(ctx, in.CompanyID)
	if err != nil {
		return errInternal("企业账号查询失败")
	}
	// FindOwnerCompanyUser 在主账号缺失时会回落到普通 active 账号；
	// 事件只发给主账号，因此这里再校验 is_owner。
	if owner == nil || owner.IsOwner != 1 {
		return nil
	}
	return s.Notify(ctx, NotifyInput{
		ReceiverType: receiverCompanyUser,
		ReceiverID:   owner.ID,
		BizType:      in.BizType,
		Title:        in.Title,
		Content:      in.Content,
		LinkType:     in.LinkType,
		LinkValue:    in.LinkValue,
	})
}

// ---------------------------------------------------------------------------
// C 端
// ---------------------------------------------------------------------------

// ListMine 返回本人收件箱，默认最近 90 天。
func (s *Service) ListMine(ctx context.Context, typeFilter string, isRead *bool, page, pageSize int) (*notifications.NotificationListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	typeFilter, err = normalizeType(typeFilter)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListUserNotices(ctx, repo.UserNoticeFilter{
		ReceiverType: receiverUser,
		ReceiverID:   userID,
		BizType:      typeFilter,
		IsRead:       isRead,
		Since:        listSince(),
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		return nil, errInternal("通知列表查询失败")
	}
	return listResult(records, total, page, pageSize), nil
}

// UnreadCount 返回本人未读总数与按类型分布。
func (s *Service) UnreadCount(ctx context.Context) (*notifications.UnreadCountResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	return unreadCount(ctx, receiverUser, userID)
}

// GetMine 返回本人通知详情；跨接收人/跨租户一律 404，且不自动已读。
func (s *Service) GetMine(ctx context.Context, id int64) (*notifications.Notification, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetUserNotice(ctx, id, receiverUser, userID)
	if err != nil {
		return nil, errInternal("通知查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	item := notificationOf(*record)
	return &item, nil
}

// MarkMineRead 幂等标记本人通知已读；不属于本人时 404。
func (s *Service) MarkMineRead(ctx context.Context, id int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	return markRead(ctx, id, receiverUser, userID)
}

// MarkMineAllRead 标记本人全部未读，可按类型收窄，返回影响条数。
func (s *Service) MarkMineAllRead(ctx context.Context, typeFilter string) (*notifications.ReadAllResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	return markAllRead(ctx, receiverUser, userID, typeFilter)
}

// ---------------------------------------------------------------------------
// 企业端
// ---------------------------------------------------------------------------

// CompanyList 返回当前企业子账号的收件箱，unreadOnly 时只看未读。
func (s *Service) CompanyList(ctx context.Context, typeFilter string, unreadOnly bool, page, pageSize int) (*notifications.NotificationListResult, error) {
	memberID, err := companyUserID(ctx)
	if err != nil {
		return nil, err
	}
	typeFilter, err = normalizeType(typeFilter)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListUserNotices(ctx, repo.UserNoticeFilter{
		ReceiverType: receiverCompanyUser,
		ReceiverID:   memberID,
		BizType:      typeFilter,
		UnreadOnly:   unreadOnly,
		Since:        listSince(),
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		return nil, errInternal("通知列表查询失败")
	}
	return listResult(records, total, page, pageSize), nil
}

// CompanyUnreadCount 返回当前企业子账号的未读数。
func (s *Service) CompanyUnreadCount(ctx context.Context) (*notifications.UnreadCountResult, error) {
	memberID, err := companyUserID(ctx)
	if err != nil {
		return nil, err
	}
	return unreadCount(ctx, receiverCompanyUser, memberID)
}

// CompanyMarkRead 幂等标记企业端通知已读；跨接收人/跨租户 404。
func (s *Service) CompanyMarkRead(ctx context.Context, id int64) error {
	memberID, err := companyUserID(ctx)
	if err != nil {
		return err
	}
	return markRead(ctx, id, receiverCompanyUser, memberID)
}

// CompanyReadAll 标记当前企业子账号全部未读，返回影响条数。
func (s *Service) CompanyReadAll(ctx context.Context, typeFilter string) (*notifications.ReadAllResult, error) {
	memberID, err := companyUserID(ctx)
	if err != nil {
		return nil, err
	}
	return markAllRead(ctx, receiverCompanyUser, memberID, typeFilter)
}

// ---------------------------------------------------------------------------
// 租户后台
// ---------------------------------------------------------------------------

// AdminListQuery 是后台发信记录条件。
type AdminListQuery struct {
	Status      string
	TargetType  int
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// AdminList 返回 notice 发信记录，不返回通道明细（notice 无对应列）。
func (s *Service) AdminList(ctx context.Context, q AdminListQuery) (*notifications.BroadcastListResult, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(q.Status)
	if status != "" && status != statusDraft && status != statusPublished {
		return nil, errValidation([]notifications.FieldError{
			fieldError("status", "invalid", "status 只能是 draft/published"),
		})
	}
	if q.TargetType != 0 && (q.TargetType < 1 || q.TargetType > 3) {
		return nil, errValidation([]notifications.FieldError{
			fieldError("target_type", "invalid", "target_type 只能是 1-3"),
		})
	}
	createdFrom, err := parseQueryTime(q.CreatedFrom, "created_from")
	if err != nil {
		return nil, err
	}
	createdTo, err := parseQueryTime(q.CreatedTo, "created_to")
	if err != nil {
		return nil, err
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	records, total, err := repo.ListNotices(ctx, repo.NoticeFilter{
		Status:      status,
		TargetType:  q.TargetType,
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return nil, errInternal("发信记录查询失败")
	}
	list := make([]notifications.Broadcast, 0, len(records))
	for i := range records {
		list = append(list, broadcastOf(records[i]))
	}
	return &notifications.BroadcastListResult{List: list, Total: total}, nil
}

// AnnouncementQuery 是后台公告列表条件。
type AnnouncementQuery struct {
	Status     string
	TargetType int
	Keyword    string
	Page       int
	PageSize   int
}

// AdminAnnouncements 返回公告分页；公告只落 notice 表，不写个人收件箱。
func (s *Service) AdminAnnouncements(ctx context.Context, q AnnouncementQuery) (*notifications.AnnouncementPage, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(q.Status)
	if status != "" && status != statusDraft && status != statusPublished {
		return nil, errValidation([]notifications.FieldError{
			fieldError("status", "invalid", "status 只能是 draft/published"),
		})
	}
	if q.TargetType != 0 && (q.TargetType < 1 || q.TargetType > 3) {
		return nil, errValidation([]notifications.FieldError{
			fieldError("target_type", "invalid", "target_type 只能是 1-3"),
		})
	}
	page, pageSize := consts.NormalizePage(q.Page, q.PageSize)
	records, total, err := repo.ListNotices(ctx, repo.NoticeFilter{
		Status:     status,
		TargetType: q.TargetType,
		Keyword:    strings.TrimSpace(q.Keyword),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		return nil, errInternal("公告查询失败")
	}
	list := make([]notifications.Announcement, 0, len(records))
	for i := range records {
		list = append(list, announcementOf(records[i]))
	}
	return &notifications.AnnouncementPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminCreateAnnouncement 新增公告；status=published 时直接记录发布时间。
func (s *Service) AdminCreateAnnouncement(ctx context.Context, req notifications.AnnouncementCreateRequest) (*notifications.Announcement, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = statusDraft
	}
	if fields := validateAnnouncement(req.Title, req.Content, req.TargetType, status, true); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	data := g.Map{
		"title":       strings.TrimSpace(req.Title),
		"content":     strings.TrimSpace(derefString(req.Content)),
		"target_type": req.TargetType,
		"status":      status,
		"is_pinned":   boolToInt(req.IsPinned),
	}
	if status == statusPublished {
		data["published_at"] = repo.NowString()
	}
	id, err := repo.CreateNotice(ctx, data)
	if err != nil {
		return nil, errInternal("公告创建失败")
	}
	return s.announcementByID(ctx, id)
}

// AdminUpdateAnnouncement 编辑公告内容；发布状态与发布时间由 publish 端点维护。
func (s *Service) AdminUpdateAnnouncement(ctx context.Context, id int64, req notifications.AnnouncementUpdateRequest) (*notifications.Announcement, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	if fields := validateAnnouncement(req.Title, req.Content, req.TargetType, "", false); len(fields) > 0 {
		return nil, errValidation(fields)
	}
	record, err := repo.GetNotice(ctx, id)
	if err != nil {
		return nil, errInternal("公告查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	affected, err := repo.UpdateNotice(ctx, id, g.Map{
		"title":       strings.TrimSpace(req.Title),
		"content":     strings.TrimSpace(derefString(req.Content)),
		"target_type": req.TargetType,
		"is_pinned":   boolToInt(req.IsPinned),
	})
	if err != nil {
		return nil, errInternal("公告更新失败")
	}
	if affected == 0 {
		return nil, errNotFound()
	}
	return s.announcementByID(ctx, id)
}

// AdminPublishAnnouncement 发布或下线公告；重复动作幂等。
func (s *Service) AdminPublishAnnouncement(ctx context.Context, id int64, action string) (*notifications.Announcement, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	action = strings.TrimSpace(action)
	if action != "publish" && action != "offline" {
		return nil, errValidation([]notifications.FieldError{
			fieldError("action", "invalid", "action 只能是 publish/offline"),
		})
	}
	record, err := repo.GetNotice(ctx, id)
	if err != nil {
		return nil, errInternal("公告查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	if action == "publish" {
		if record.Status != statusPublished {
			data := g.Map{"status": statusPublished}
			if strings.TrimSpace(record.PublishedAt) == "" {
				data["published_at"] = repo.NowString()
			}
			if _, err = repo.UpdateNotice(ctx, id, data); err != nil {
				return nil, errInternal("公告发布失败")
			}
		}
	} else if record.Status != statusDraft {
		if _, err = repo.UpdateNotice(ctx, id, g.Map{"status": statusDraft}); err != nil {
			return nil, errInternal("公告下线失败")
		}
	}
	return s.announcementByID(ctx, id)
}

func (s *Service) announcementByID(ctx context.Context, id int64) (*notifications.Announcement, error) {
	record, err := repo.GetNotice(ctx, id)
	if err != nil {
		return nil, errInternal("公告查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	item := announcementOf(*record)
	return &item, nil
}

func validateAnnouncement(title string, content *string, targetType int, status string, checkStatus bool) []notifications.FieldError {
	var fields []notifications.FieldError
	title = strings.TrimSpace(title)
	if count := utf8.RuneCountInString(title); count < 2 || count > 200 {
		fields = append(fields, fieldError("title", "length", "标题需 2-200 字"))
	}
	if body := strings.TrimSpace(derefString(content)); utf8.RuneCountInString(body) > 5000 {
		fields = append(fields, fieldError("content", "length", "正文最多 5000 字"))
	}
	if targetType < 1 || targetType > 3 {
		fields = append(fields, fieldError("target_type", "invalid", "target_type 只能是 1-3"))
	}
	if checkStatus && status != statusDraft && status != statusPublished {
		fields = append(fields, fieldError("status", "invalid", "status 只能是 draft/published"))
	}
	return fields
}

func announcementOf(record repo.Notice) notifications.Announcement {
	item := notifications.Announcement{
		ID:          record.ID,
		Title:       record.Title,
		TargetType:  record.TargetType,
		Status:      record.Status,
		IsPinned:    record.IsPinned == 1,
		PublishedAt: optionalTime(record.PublishedAt),
		CreatedAt:   formatTime(record.CreatedAt),
		UpdatedAt:   formatTime(record.UpdatedAt),
	}
	if strings.TrimSpace(record.Content) != "" {
		content := record.Content
		item.Content = &content
	}
	return item
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// Send 群发或定向发送：先写 notice，再按受众批量写 user_notice，单事务。
//
// audience.type=ids 超过 500、全量受众或未来定时发送时只返回 task_id 占位，
// 由 gcache 记录 24h；本期不接队列，因此不落库。
func (s *Service) Send(ctx context.Context, req notifications.NotificationSendRequest) (*notifications.Broadcast, string, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, "", err
	}
	if fields := validateSend(req); len(fields) > 0 {
		return nil, "", errValidation(fields)
	}

	audienceType := strings.TrimSpace(req.Audience.Type)
	receiverType := receiverUser
	targetType := targetAll
	switch audienceType {
	case "all_users", "all_companies":
		targetType = targetAll
	case "users":
		targetType = targetUser
		receiverType = receiverUser
	case "companies":
		targetType = targetCompany
		receiverType = receiverCompanyUser
	}

	queued := audienceType == "all_users" || audienceType == "all_companies" ||
		len(req.Audience.IDs) > maxAudienceIDs
	if scheduled := optionalText(req.ScheduledAt); scheduled != "" {
		at, err := parseRFC3339(scheduled, "scheduled_at")
		if err != nil {
			return nil, "", err
		}
		if at.After(time.Now()) {
			queued = true
		}
	}
	if queued {
		taskID := "task_" + trace.New()
		_ = s.broadcastCache.Set(ctx, tenantctx.Key(ctx, "notification:broadcast:"+taskID), g.Map{
			"tenant_id": tenantctx.ID(ctx),
			"request":   req,
		}, 24*time.Hour)
		return nil, taskID, nil
	}

	receiverIDs, err := resolveReceivers(ctx, audienceType, req.Audience.IDs)
	if err != nil {
		return nil, "", err
	}

	title := strings.TrimSpace(req.Title)
	now := repo.NowString()
	linkType, linkValue := linkFields(req.Link)
	noticeRows := make([]g.Map, 0, len(receiverIDs))
	for _, receiverID := range receiverIDs {
		noticeRows = append(noticeRows, g.Map{
			"receiver_type": receiverType,
			"receiver_id":   receiverID,
			"biz_type":      req.Type,
			"title":         title,
			"content":       req.Content,
			"is_read":       0,
			"link_type":     linkType,
			"link_value":    linkValue,
			"created_at":    now,
			"updated_at":    now,
		})
	}
	id, err := repo.CreateBroadcastWithNotices(ctx, g.Map{
		"title":        title,
		"content":      req.Content,
		"target_type":  targetType,
		"status":       statusPublished,
		"published_at": now,
		"is_pinned":    0,
		"created_at":   now,
		"updated_at":   now,
	}, noticeRows)
	if err != nil {
		return nil, "", errInternal("通知发送失败")
	}
	content := req.Content
	publishedAt := formatTime(now)
	return &notifications.Broadcast{
		ID:          id,
		Title:       title,
		Content:     &content,
		TargetType:  targetType,
		Status:      statusPublished,
		PublishedAt: &publishedAt,
		CreatedAt:   publishedAt,
	}, "", nil
}

func resolveReceivers(ctx context.Context, audienceType string, ids []int64) ([]int64, error) {
	if audienceType == "users" {
		return uniqueIDs(ids), nil
	}
	result := make([]int64, 0, len(ids))
	for _, companyID := range ids {
		owner, err := repo.FindOwnerCompanyUser(ctx, companyID)
		if err != nil {
			return nil, errInternal("企业账号查询失败")
		}
		if owner == nil {
			continue
		}
		result = appendUnique(result, owner.ID)
	}
	return result, nil
}

// AdminTemplates 返回模板列表。
func (s *Service) AdminTemplates(ctx context.Context, code, channel string, enabled *bool) (*notifications.NotificationTemplateListResult, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	channel = strings.TrimSpace(channel)
	if channel != "" && !notificationChannels[channel] {
		return nil, errValidation([]notifications.FieldError{
			fieldError("channel", "invalid", "channel 取值不合法"),
		})
	}
	records, err := repo.ListTemplates(ctx, repo.TemplateFilter{
		Code:    strings.ToLower(strings.TrimSpace(code)),
		Channel: channel,
		Enabled: enabled,
	})
	if err != nil {
		return nil, errInternal("模板查询失败")
	}
	list := make([]notifications.NotificationTemplate, 0, len(records))
	for i := range records {
		list = append(list, templateOf(records[i]))
	}
	return &notifications.NotificationTemplateListResult{List: list}, nil
}

// SaveTemplate 按 code 覆盖 title/body/is_enabled；code 不存在返回 404，不新建。
func (s *Service) SaveTemplate(ctx context.Context, code string, req notifications.NotificationTemplateUpdateRequest) (*notifications.NotificationTemplate, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	// 模板 code 统一小写查询，避免 MySQL 不区分大小写而 PG/DM 精确比较导致行为分叉。
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" || utf8.RuneCountInString(code) > 60 {
		return nil, errValidation([]notifications.FieldError{
			fieldError("code", "invalid", "code 长度必须为 1-60 个字符"),
		})
	}
	current, err := repo.GetTemplateByCode(ctx, code)
	if err != nil {
		return nil, errInternal("模板查询失败")
	}
	if current == nil {
		return nil, errNotFound()
	}

	title := strings.TrimSpace(req.Title)
	body := req.Body
	var fields []notifications.FieldError
	if length := utf8.RuneCountInString(title); length < templateTitleMin || length > templateTitleMax {
		fields = append(fields, fieldError("title", "invalid_length", "title 长度必须为 2-60 个字符"))
	}
	if length := utf8.RuneCountInString(body); length < 2 || length > templateBodyLimit {
		fields = append(fields, fieldError("body", "invalid_length", "body 长度必须为 2-1000 个字符"))
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	declared := parseVariables(current.VariablesJSON)
	for _, variable := range extractVariables(body) {
		if !declared[variable] {
			return nil, errValidation([]notifications.FieldError{
				fieldError("body", "unknown_variable", "模板引用了未声明的变量 "+variable),
			})
		}
	}

	now := repo.NowString()
	if _, err = repo.UpdateTemplate(ctx, code, title, body, req.Enabled, adminID(ctx), now); err != nil {
		return nil, errInternal("模板保存失败")
	}
	updated, err := repo.GetTemplateByCode(ctx, code)
	if err != nil {
		return nil, errInternal("模板查询失败")
	}
	if updated == nil {
		return nil, errNotFound()
	}
	result := templateOf(*updated)
	return &result, nil
}

// ---------------------------------------------------------------------------
// 校验与 DTO 组装
// ---------------------------------------------------------------------------

func validateSend(req notifications.NotificationSendRequest) []notifications.FieldError {
	var fields []notifications.FieldError
	audienceType := strings.TrimSpace(req.Audience.Type)
	if !audienceTypes[audienceType] {
		fields = append(fields, fieldError("audience.type", "invalid", "audience.type 取值不合法"))
	} else if (audienceType == "users" || audienceType == "companies") && len(req.Audience.IDs) == 0 {
		fields = append(fields, fieldError("audience.ids", "required", "定向发送必须提供 audience.ids"))
	}
	if len(req.Channels) == 0 {
		fields = append(fields, fieldError("channels", "required", "channels 至少一项"))
	}
	for _, channel := range req.Channels {
		if !notificationChannels[strings.TrimSpace(channel)] {
			fields = append(fields, fieldError("channels", "invalid", "channels 含非法通道 "+channel))
			break
		}
	}
	if !notificationTypes[strings.TrimSpace(req.Type)] {
		fields = append(fields, fieldError("type", "invalid", "type 取值不合法"))
	}
	if length := utf8.RuneCountInString(strings.TrimSpace(req.Title)); length < 2 || length > 60 {
		fields = append(fields, fieldError("title", "invalid_length", "title 长度必须为 2-60 个字符"))
	}
	if length := utf8.RuneCountInString(req.Content); length < 2 || length > 2000 {
		fields = append(fields, fieldError("content", "invalid_length", "content 长度必须为 2-2000 个字符"))
	}
	if req.Link != nil {
		if !linkTypes[strings.TrimSpace(req.Link.Type)] {
			fields = append(fields, fieldError("link.type", "invalid", "link.type 取值不合法"))
		}
		if strings.TrimSpace(req.Link.Value) == "" {
			fields = append(fields, fieldError("link.value", "required", "link.value 不能为空"))
		}
	}
	if audienceType == "users" || audienceType == "companies" {
		if len(req.Audience.IDs) <= maxAudienceIDs {
			for _, id := range req.Audience.IDs {
				if id <= 0 {
					fields = append(fields, fieldError("audience.ids", "invalid", "audience.ids 必须为正整数"))
					break
				}
			}
		}
	}
	return fields
}

func normalizeType(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value != "" && !notificationTypes[value] {
		return "", errValidation([]notifications.FieldError{
			fieldError("type", "invalid", "type 取值不合法"),
		})
	}
	return value, nil
}

func markRead(ctx context.Context, id int64, receiverType string, receiverID int64) error {
	record, err := repo.GetUserNotice(ctx, id, receiverType, receiverID)
	if err != nil {
		return errInternal("通知查询失败")
	}
	if record == nil {
		return errNotFound()
	}
	if record.IsRead == 1 {
		return nil
	}
	if err = repo.MarkRead(ctx, id, receiverType, receiverID, repo.NowString()); err != nil {
		return errInternal("标记已读失败")
	}
	return nil
}

func markAllRead(ctx context.Context, receiverType string, receiverID int64, typeFilter string) (*notifications.ReadAllResult, error) {
	typeFilter, err := normalizeType(typeFilter)
	if err != nil {
		return nil, err
	}
	updated, err := repo.MarkAllRead(ctx, receiverType, receiverID, typeFilter, repo.NowString())
	if err != nil {
		return nil, errInternal("标记已读失败")
	}
	return &notifications.ReadAllResult{Updated: int(updated)}, nil
}

func unreadCount(ctx context.Context, receiverType string, receiverID int64) (*notifications.UnreadCountResult, error) {
	total, byType, err := repo.UnreadCount(ctx, receiverType, receiverID)
	if err != nil {
		return nil, errInternal("未读数查询失败")
	}
	if byType == nil {
		byType = map[string]int{}
	}
	return &notifications.UnreadCountResult{UnreadTotal: total, ByType: byType}, nil
}

func listResult(records []repo.UserNotice, total, page, pageSize int) *notifications.NotificationListResult {
	list := make([]notifications.Notification, 0, len(records))
	for i := range records {
		list = append(list, notificationOf(records[i]))
	}
	return &notifications.NotificationListResult{
		List: list, Total: total, Page: page, PageSize: pageSize,
	}
}

func notificationOf(record repo.UserNotice) notifications.Notification {
	item := notifications.Notification{
		ID:        record.ID,
		Type:      record.BizType,
		Title:     record.Title,
		Content:   record.Content,
		IsRead:    record.IsRead == 1,
		ReadAt:    optionalTime(record.ReadAt),
		CreatedAt: formatTime(record.CreatedAt),
	}
	if record.LinkType != "" || record.LinkValue != "" {
		item.Link = &notifications.NotificationLink{
			Type:  record.LinkType,
			Value: record.LinkValue,
		}
	}
	return item
}

func broadcastOf(record repo.Notice) notifications.Broadcast {
	item := notifications.Broadcast{
		ID:          record.ID,
		Title:       record.Title,
		TargetType:  record.TargetType,
		Status:      record.Status,
		PublishedAt: optionalTime(record.PublishedAt),
		CreatedAt:   formatTime(record.CreatedAt),
	}
	if strings.TrimSpace(record.Content) != "" {
		content := record.Content
		item.Content = &content
	}
	return item
}

func templateOf(record repo.Template) notifications.NotificationTemplate {
	item := notifications.NotificationTemplate{
		Code:      record.Code,
		Name:      record.Name,
		Channel:   record.Channel,
		Scene:     record.Scene,
		Title:     record.Title,
		Body:      record.Body,
		Variables: variableList(record.VariablesJSON),
		Enabled:   record.IsEnabled == 1,
		UpdatedAt: formatTime(record.UpdatedAt),
	}
	if record.UpdatedBy > 0 {
		updatedBy := record.UpdatedBy
		item.UpdatedBy = &updatedBy
	}
	return item
}

func variableList(raw string) []string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return []string{}
	}
	var variables []string
	if err := json.Unmarshal([]byte(value), &variables); err != nil {
		return []string{}
	}
	if variables == nil {
		return []string{}
	}
	return variables
}

func parseVariables(raw string) map[string]bool {
	result := make(map[string]bool)
	for _, variable := range variableList(raw) {
		result[variable] = true
	}
	return result
}

func extractVariables(body string) []string {
	matches := variablePattern.FindAllStringSubmatch(body, -1)
	result := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		result = appendUniqueString(result, match[1])
	}
	return result
}

func linkFields(link *notifications.NotificationLink) (string, string) {
	if link == nil {
		return "", ""
	}
	return strings.TrimSpace(link.Type), strings.TrimSpace(link.Value)
}

func optionalText(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func listSince() string {
	return time.Now().UTC().AddDate(0, 0, -listSinceDays).Format(dbTimeLayout)
}

func parseRFC3339(raw, field string) (time.Time, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, errValidation([]notifications.FieldError{
			fieldError(field, "invalid_format", field+" 必须是 RFC3339 时间"),
		})
	}
	return parsed, nil
}

func parseQueryTime(raw, field string) (string, error) {
	parsed, err := parseRFC3339(raw, field)
	if err != nil {
		return "", err
	}
	if parsed.IsZero() {
		return "", nil
	}
	return parsed.UTC().Format(dbTimeLayout), nil
}

func formatTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, value)
	}
	if err != nil {
		return ""
	}
	return parsed.In(cst).Format(time.RFC3339)
}

func optionalTime(value string) *string {
	formatted := formatTime(value)
	if formatted == "" {
		return nil
	}
	return &formatted
}

func uniqueIDs(values []int64) []int64 {
	result := make([]int64, 0, len(values))
	for _, value := range values {
		result = appendUnique(result, value)
	}
	return result
}

func appendUnique(values []int64, value int64) []int64 {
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

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
