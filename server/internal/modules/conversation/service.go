package conversation

import (
	"context"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/api/v1/conversations"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	application "recruit/server/internal/modules/application"
	"recruit/server/internal/modules/jobpost"
	repo "recruit/server/internal/repository/conversation"
	resp "recruit/server/internal/response"
)

const (
	senderUser    = "user"
	senderCompany = "company"

	defaultMessageLimit = 30
	maxMessageLimit     = 100

	maxContentRunes  = 2000
	minClientMsgID   = 8
	maxClientMsgID   = 64
	lastMessageRunes = 200

	dbTimeLayout = "2006-01-02 15:04:05"
)

var cst = time.FixedZone("CST", 8*3600)

var (
	messageTypes = map[string]bool{"text": true, "image": true, "file": true}
	fileUsable   = map[string]bool{"clean": true, "pending": true}
)

// Service 承载会话可见性、发起前置、发送事务与游标分页逻辑。
type Service struct{}

// NewService 创建会话服务。
func NewService() *Service {
	return &Service{}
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
func errValidation(fields []conversations.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{"errors": fields})
}
func errInternal(message string) error {
	return resp.NewError(consts.CodeInternal, message)
}

func fieldError(field, code, message string) conversations.FieldError {
	return conversations.FieldError{Field: field, Code: code, Message: message}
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
		return 0, errForbidden("仅求职者可操作会话")
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return 0, errForbidden("登录主体无效")
	}
	return id, nil
}

// companyActor 复用职位域的企业身份解析：返回 company_id 与当前子账号 ID。
func companyActor(ctx context.Context) (companyID, companyUserID int64, err error) {
	return jobpost.NewService().CompanyActor(ctx)
}

func subjectID(subject string) (int64, error) {
	value := strings.TrimSpace(subject)
	if index := strings.LastIndexByte(value, ':'); index >= 0 {
		value = value[index+1:]
	}
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, errForbidden("登录主体无效")
	}
	return id, nil
}

// ---------------------------------------------------------------------------
// 列表与未读数
// ---------------------------------------------------------------------------

// ListMine 返回本人会话列表。
func (s *Service) ListMine(ctx context.Context, page, pageSize int) (*conversations.ConversationListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListForUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, errInternal("会话列表查询失败")
	}
	return listResult(records, total, page, pageSize, senderUser), nil
}

// CompanyList 返回当前企业共享的会话列表；assignee_id 只展示、不参与过滤。
func (s *Service) CompanyList(ctx context.Context, unreadOnly bool, page, pageSize int) (*conversations.ConversationListResult, error) {
	companyID, _, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	records, total, err := repo.ListForCompany(ctx, companyID, unreadOnly, page, pageSize)
	if err != nil {
		return nil, errInternal("会话列表查询失败")
	}
	return listResult(records, total, page, pageSize, senderCompany), nil
}

// UnreadCount 返回本人会话未读总数与有未读的会话数。
func (s *Service) UnreadCount(ctx context.Context) (*conversations.UnreadCountResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	total, withUnread, err := repo.UnreadCountForUser(ctx, userID)
	if err != nil {
		return nil, errInternal("会话未读数查询失败")
	}
	return &conversations.UnreadCountResult{UnreadTotal: total, UnreadConversations: withUnread}, nil
}

// CompanyUnreadCount 返回当前企业共享的会话未读数。
func (s *Service) CompanyUnreadCount(ctx context.Context) (*conversations.UnreadCountResult, error) {
	companyID, _, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	total, withUnread, err := repo.UnreadCountForCompany(ctx, companyID)
	if err != nil {
		return nil, errInternal("会话未读数查询失败")
	}
	return &conversations.UnreadCountResult{UnreadTotal: total, UnreadConversations: withUnread}, nil
}

// ---------------------------------------------------------------------------
// 发起会话
// ---------------------------------------------------------------------------

// OpenMine 发起 C 端会话；同唯一键已存在时返回 reused=true。
func (s *Service) OpenMine(ctx context.Context, req conversations.OpenConversationRequest) (*conversations.OpenConversationResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	var fields []conversations.FieldError
	if req.CompanyID <= 0 {
		fields = append(fields, fieldError("company_id", "required", "company_id 必须为正整数"))
	}
	if req.JobID <= 0 {
		fields = append(fields, fieldError("job_id", "required", "job_id 必须为正整数"))
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	if existing, lookupErr := repo.GetByUnique(ctx, userID, req.CompanyID, req.JobID); lookupErr != nil {
		return nil, errInternal("会话查询失败")
	} else if existing != nil {
		return openResult(*existing, senderUser, true), nil
	}

	applied, err := repo.HasApplication(ctx, userID, req.CompanyID, req.JobID)
	if err != nil {
		return nil, errInternal("投递记录查询失败")
	}
	if !applied {
		return nil, errForbidden("请先投递该职位再发起沟通")
	}

	record, err := s.create(ctx, userID, req.CompanyID, req.JobID, 0)
	if err != nil {
		return nil, err
	}
	return openResult(*record, senderUser, false), nil
}

// CompanyOpen 发起企业端会话；可联系投递过本企业或简历公开的候选人。
func (s *Service) CompanyOpen(ctx context.Context, req conversations.OpenConversationRequest) (*conversations.OpenConversationResult, error) {
	companyID, companyUserID, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.UserID <= 0 {
		return nil, errValidation([]conversations.FieldError{
			fieldError("user_id", "required", "user_id 必须为正整数"),
		})
	}
	if req.JobID < 0 {
		return nil, errValidation([]conversations.FieldError{
			fieldError("job_id", "invalid", "job_id 不能为负数"),
		})
	}

	if existing, lookupErr := repo.GetByUnique(ctx, req.UserID, companyID, req.JobID); lookupErr != nil {
		return nil, errInternal("会话查询失败")
	} else if existing != nil {
		return openResult(*existing, senderCompany, true), nil
	}

	if req.JobID > 0 {
		belongs, lookupErr := repo.JobBelongsToCompany(ctx, req.JobID, companyID)
		if lookupErr != nil {
			return nil, errInternal("职位查询失败")
		}
		if !belongs {
			return nil, errForbidden("职位不属于当前企业")
		}
	}
	applied, err := repo.HasCompanyApplication(ctx, req.UserID, companyID)
	if err != nil {
		return nil, errInternal("投递记录查询失败")
	}
	if !applied {
		public, resumeErr := repo.HasPublicResume(ctx, req.UserID)
		if resumeErr != nil {
			return nil, errInternal("简历查询失败")
		}
		if !public {
			return nil, errForbidden("仅可联系投递过本企业或简历公开的候选人")
		}
	}

	record, err := s.create(ctx, req.UserID, companyID, req.JobID, companyUserID)
	if err != nil {
		return nil, err
	}
	return openResult(*record, senderCompany, false), nil
}

func (s *Service) create(ctx context.Context, userID, companyID, jobID, companyUserID int64) (*repo.Record, error) {
	now := repo.NowString()
	_, err := repo.Create(ctx, g.Map{
		"user_id":          userID,
		"company_id":       companyID,
		"company_user_id":  companyUserID,
		"job_id":           jobID,
		"last_message":     "",
		"last_message_at":  nil,
		"last_sender_type": "",
		"user_unread":      0,
		"company_unread":   0,
		"status":           "active",
		"created_at":       now,
		"updated_at":       now,
	})
	if err != nil {
		// 并发重复发起：唯一键冲突后按同一键读回已有会话。
		if err == repo.ErrDuplicate {
			existing, lookupErr := repo.GetByUnique(ctx, userID, companyID, jobID)
			if lookupErr != nil {
				return nil, errInternal("会话查询失败")
			}
			if existing == nil {
				return nil, errInternal("会话创建失败")
			}
			return existing, nil
		}
		return nil, errInternal("会话创建失败")
	}
	record, err := repo.GetByUnique(ctx, userID, companyID, jobID)
	if err != nil {
		return nil, errInternal("会话查询失败")
	}
	if record == nil {
		return nil, errInternal("会话创建失败")
	}
	return record, nil
}

func openResult(record repo.Record, actor string, reused bool) *conversations.OpenConversationResult {
	return &conversations.OpenConversationResult{
		ConversationSummary: summaryOf(record, actor),
		Reused:              reused,
	}
}

// ---------------------------------------------------------------------------
// 消息
// ---------------------------------------------------------------------------

// ListMineMessages 返回本人会话的消息历史（游标分页）。
func (s *Service) ListMineMessages(ctx context.Context, conversationID int64, cursor string, limit int) (*conversations.MessageListResult, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForUser(ctx, conversationID, userID)
	if err != nil {
		return nil, errInternal("会话查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.listMessages(ctx, conversationID, cursor, limit)
}

// CompanyMessages 返回当前企业可见的会话消息历史。
func (s *Service) CompanyMessages(ctx context.Context, conversationID int64, cursor string, limit int) (*conversations.MessageListResult, error) {
	companyID, _, err := companyActor(ctx)
	if err != nil {
		return nil, err
	}
	record, err := repo.GetForCompany(ctx, conversationID, companyID)
	if err != nil {
		return nil, errInternal("会话查询失败")
	}
	if record == nil {
		return nil, errNotFound()
	}
	return s.listMessages(ctx, conversationID, cursor, limit)
}

func (s *Service) listMessages(ctx context.Context, conversationID int64, cursor string, limit int) (*conversations.MessageListResult, error) {
	cursorID, err := decodeCursor(cursor)
	if err != nil {
		return nil, err
	}
	limit, err = normalizeLimit(limit)
	if err != nil {
		return nil, err
	}
	records, hasMore, err := repo.ListMessages(ctx, conversationID, cursorID, limit)
	if err != nil {
		return nil, errInternal("消息查询失败")
	}
	nextCursor := ""
	if hasMore && len(records) > 0 {
		nextCursor = encodeCursor(records[len(records)-1].ID)
	}
	list := make([]conversations.Message, 0, len(records))
	for i := len(records) - 1; i >= 0; i-- {
		list = append(list, messageOf(records[i]))
	}
	return &conversations.MessageListResult{List: list, NextCursor: nextCursor, HasMore: hasMore}, nil
}

// SendMine 以 C 端身份发送消息。
func (s *Service) SendMine(ctx context.Context, conversationID int64, req conversations.SendMessageRequest) (*conversations.Message, bool, error) {
	userID, err := appUserID(ctx)
	if err != nil {
		return nil, false, err
	}
	record, err := repo.GetForUser(ctx, conversationID, userID)
	if err != nil {
		return nil, false, errInternal("会话查询失败")
	}
	if record == nil {
		return nil, false, errNotFound()
	}
	return s.send(ctx, *record, senderUser, userID, 0, req)
}

// CompanySend 以企业端身份发送消息；发送后自动把跟进人设为当前账号。
func (s *Service) CompanySend(ctx context.Context, conversationID int64, req conversations.SendMessageRequest) (*conversations.Message, bool, error) {
	companyID, companyUserID, err := companyActor(ctx)
	if err != nil {
		return nil, false, err
	}
	record, err := repo.GetForCompany(ctx, conversationID, companyID)
	if err != nil {
		return nil, false, errInternal("会话查询失败")
	}
	if record == nil {
		return nil, false, errNotFound()
	}
	return s.send(ctx, *record, senderCompany, companyUserID, companyUserID, req)
}

func (s *Service) send(ctx context.Context, record repo.Record, senderType string, senderID, assigneeID int64, req conversations.SendMessageRequest) (*conversations.Message, bool, error) {
	prepared, fields := validateSend(ctx, req)
	if len(fields) > 0 {
		return nil, false, errValidation(fields)
	}
	message, isNew, err := repo.CreateMessage(ctx, repo.SendInput{
		ConversationID:         record.ID,
		SenderType:             senderType,
		SenderID:               senderID,
		Type:                   prepared.Type,
		Content:                prepared.Content,
		FileID:                 prepared.FileID,
		ClientMsgID:            prepared.ClientMsgID,
		Preview:                previewOf(prepared.Type, prepared.Content),
		Now:                    repo.NowString(),
		AssigneeID:             assigneeID,
		IncrementCompanyUnread: senderType == senderUser,
	})
	if err != nil {
		return nil, false, errInternal("消息发送失败")
	}

	// 企业首次回复：把对应投递推进到 communicating。消息发送成功优先，
	// 投递推进失败不回滚、不阻断发送。
	if isNew && senderType == senderCompany {
		if count, countErr := repo.CountSenderMessages(ctx, record.ID, senderCompany); countErr == nil && count == 1 {
			if applicationID, findErr := repo.FindApplicationID(ctx, record.UserID, record.CompanyID, record.JobID); findErr == nil && applicationID > 0 {
				_ = application.NewService().MarkCommunicating(ctx, application.MarkCommunicatingInput{
					ApplicationID: applicationID,
					CompanyID:     record.CompanyID,
				})
			}
		}
	}
	return messagePointerOf(*message), isNew, nil
}

// messagePointerOf 把 repository 消息行映射为 API DTO 指针，供发送接口返回。
// 列表路径统一使用 messageOf，避免 repository 类型泄漏到 API 层。
func messagePointerOf(record repo.Message) *conversations.Message {
	item := messageOf(record)
	return &item
}

// MarkMineRead 幂等标记本人会话已读；可只清到 through_message_id。
func (s *Service) MarkMineRead(ctx context.Context, conversationID, through int64) error {
	userID, err := appUserID(ctx)
	if err != nil {
		return err
	}
	record, err := repo.GetForUser(ctx, conversationID, userID)
	if err != nil {
		return errInternal("会话查询失败")
	}
	if record == nil {
		return errNotFound()
	}
	if through < 0 {
		return errValidation([]conversations.FieldError{
			fieldError("through_message_id", "invalid", "through_message_id 不能为负数"),
		})
	}
	if err = repo.MarkReadForUser(ctx, conversationID, through, repo.NowString()); err != nil {
		return errInternal("标记已读失败")
	}
	return nil
}

// CompanyMarkRead 幂等标记当前企业会话已读；可只清到 through_message_id。
func (s *Service) CompanyMarkRead(ctx context.Context, conversationID, through int64) error {
	companyID, _, err := companyActor(ctx)
	if err != nil {
		return err
	}
	record, err := repo.GetForCompany(ctx, conversationID, companyID)
	if err != nil {
		return errInternal("会话查询失败")
	}
	if record == nil {
		return errNotFound()
	}
	if through < 0 {
		return errValidation([]conversations.FieldError{
			fieldError("through_message_id", "invalid", "through_message_id 不能为负数"),
		})
	}
	if err = repo.MarkReadForCompany(ctx, conversationID, through, repo.NowString()); err != nil {
		return errInternal("标记已读失败")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 校验与 DTO 组装
// ---------------------------------------------------------------------------

type preparedMessage struct {
	Type        string
	Content     string
	FileID      int64
	ClientMsgID string
}

func validateSend(ctx context.Context, req conversations.SendMessageRequest) (preparedMessage, []conversations.FieldError) {
	var fields []conversations.FieldError
	messageType := strings.TrimSpace(req.Type)
	if !messageTypes[messageType] {
		fields = append(fields, fieldError("type", "invalid", "type 只能是 text/image/file"))
	}
	clientMsgID := strings.TrimSpace(req.ClientMsgID)
	if length := utf8.RuneCountInString(clientMsgID); length < minClientMsgID || length > maxClientMsgID {
		fields = append(fields, fieldError("client_msg_id", "invalid_length", "client_msg_id 长度必须为 8-64 个字符"))
	}
	if length := utf8.RuneCountInString(req.Content); length > maxContentRunes {
		fields = append(fields, fieldError("content", "too_long", "content 最多 2000 个字符"))
	}
	if messageType == "text" && strings.TrimSpace(req.Content) == "" {
		fields = append(fields, fieldError("content", "required", "type=text 时 content 不能为空"))
	}

	fileID := int64(0)
	if messageType == "image" || messageType == "file" {
		if req.FileID <= 0 {
			fields = append(fields, fieldError("file_id", "required", "type=image|file 时 file_id 必填"))
		} else {
			file, err := repo.GetFile(ctx, req.FileID)
			if err != nil {
				fields = append(fields, fieldError("file_id", "invalid", "文件查询失败"))
			} else if file == nil || !fileUsable[file.ScanStatus] {
				fields = append(fields, fieldError("file_id", "invalid", "文件不存在或扫描状态不可用"))
			} else {
				fileID = req.FileID
			}
		}
	}
	if len(fields) > 0 {
		return preparedMessage{}, fields
	}
	return preparedMessage{
		Type:        messageType,
		Content:     req.Content,
		FileID:      fileID,
		ClientMsgID: clientMsgID,
	}, nil
}

func previewOf(messageType, content string) string {
	switch messageType {
	case "image":
		return "[图片]"
	case "file":
		return "[文件]"
	default:
		return truncateRunes(content, lastMessageRunes)
	}
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func normalizeLimit(limit int) (int, error) {
	if limit == 0 {
		return defaultMessageLimit, nil
	}
	if limit < 1 || limit > maxMessageLimit {
		return 0, errValidation([]conversations.FieldError{
			fieldError("limit", "invalid", "limit 必须为 1-100"),
		})
	}
	return limit, nil
}

func encodeCursor(id int64) string {
	if id <= 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func decodeCursor(raw string) (int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return 0, errValidation([]conversations.FieldError{
			fieldError("cursor", "invalid", "cursor 不是合法的游标"),
		})
	}
	id, err := strconv.ParseInt(strings.TrimSpace(string(decoded)), 10, 64)
	if err != nil || id <= 0 {
		return 0, errValidation([]conversations.FieldError{
			fieldError("cursor", "invalid", "cursor 不是合法的游标"),
		})
	}
	return id, nil
}

func listResult(records []repo.Record, total, page, pageSize int, actor string) *conversations.ConversationListResult {
	list := make([]conversations.ConversationSummary, 0, len(records))
	for i := range records {
		list = append(list, summaryOf(records[i], actor))
	}
	return &conversations.ConversationListResult{List: list, Total: total, Page: page, PageSize: pageSize}
}

func summaryOf(record repo.Record, actor string) conversations.ConversationSummary {
	summary := conversations.ConversationSummary{
		ID:          record.ID,
		UnreadCount: record.UserUnread,
		UpdatedAt:   formatTime(record.UpdatedAt),
	}
	if actor == senderCompany {
		summary.Peer = conversations.ConversationPeer{
			Type:      senderUser,
			ID:        record.UserID,
			Name:      record.UserName,
			AvatarURL: nullableString(record.UserAvatar),
		}
		summary.UnreadCount = record.CompanyUnread
	} else {
		summary.Peer = conversations.ConversationPeer{
			Type:      senderCompany,
			ID:        record.CompanyID,
			Name:      record.CompanyName,
			AvatarURL: nullableString(record.CompanyLogo),
		}
	}
	if record.JobID > 0 {
		summary.Job = &conversations.JobRef{ID: record.JobID, Title: record.JobTitle, Status: record.JobStatus}
	}
	summary.Unreplied = record.LastSenderType != "" && record.LastSenderType != actor
	if record.LastMessage != "" || record.LastMessageAt != "" {
		messageType := record.LastMessageType
		if messageType == "" {
			messageType = "text"
		}
		sentAt := formatTime(record.LastMessageAt)
		if sentAt == "" {
			sentAt = summary.UpdatedAt
		}
		summary.LastMessage = &conversations.LastMessage{
			Type:       messageType,
			Preview:    record.LastMessage,
			SentAt:     sentAt,
			SenderType: perspectiveSender(record.LastSenderType, actor),
		}
	}
	if actor == senderCompany && record.CompanyUserID > 0 {
		summary.Assignee = &conversations.ConversationAssignee{
			CompanyUserID: record.CompanyUserID,
			Name:          record.AssigneeName,
		}
	}
	return summary
}

func perspectiveSender(senderType, actor string) string {
	switch senderType {
	case "":
		return ""
	case "system":
		return "system"
	case actor:
		return "self"
	default:
		return "peer"
	}
}

func messageOf(record repo.Message) conversations.Message {
	item := conversations.Message{
		ID:             record.ID,
		ConversationID: record.ConversationID,
		Type:           record.Type,
		SenderType:     record.SenderType,
		Sender: conversations.MessageSender{
			ID:        record.SenderID,
			Name:      record.SenderName,
			AvatarURL: nullableString(record.SenderAvatar),
		},
		Content:     nullableString(record.Content),
		ClientMsgID: nullableString(record.ClientMsgID),
		CreatedAt:   formatTime(record.CreatedAt),
	}
	if record.FileID > 0 {
		item.File = &conversations.MessageFile{
			FileID: record.FileID,
			URL:    record.FileURL,
			Name:   record.FileName,
			Size:   record.FileSize,
		}
	}
	return item
}

// ---------------------------------------------------------------------------
// 时间辅助
// ---------------------------------------------------------------------------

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

func nullableString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}
