package conversation

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// Message 对应 chat_message 表，附带发送者与附件展示字段。
type Message struct {
	ID             int64  `orm:"id"              json:"id"`
	TenantID       int64  `orm:"tenant_id"       json:"tenant_id"`
	ConversationID int64  `orm:"conversation_id" json:"conversation_id"`
	SenderType     string `orm:"sender_type"     json:"sender_type"`
	SenderID       int64  `orm:"sender_id"       json:"sender_id"`
	Content        string `orm:"content"         json:"content"`
	ReadAt         string `orm:"read_at"         json:"read_at"`
	Type           string `orm:"type"            json:"type"`
	FileID         int64  `orm:"file_id"         json:"file_id"`
	ClientMsgID    string `orm:"client_msg_id"   json:"client_msg_id"`
	CreatedAt      string `orm:"created_at"      json:"created_at"`
	UpdatedAt      string `orm:"updated_at"      json:"updated_at"`

	SenderName   string
	SenderAvatar string
	FileURL      string
	FileName     string
	FileSize     int64
}

// File 是 file 表的只读投影，用于校验附件归属与扫描状态。
type File struct {
	ID         int64  `orm:"id"`
	TenantID   int64  `orm:"tenant_id"`
	URL        string `orm:"url"`
	Name       string `orm:"name"`
	SizeBytes  int64  `orm:"size_bytes"`
	ScanStatus string `orm:"scan_status"`
}

// SendInput 是单事务发送消息的入参。
type SendInput struct {
	ConversationID         int64
	SenderType             string
	SenderID               int64
	Type                   string
	Content                string
	FileID                 int64
	ClientMsgID            string
	Preview                string
	Now                    string
	AssigneeID             int64
	IncrementCompanyUnread bool
}

// GetFile 按 ID 读取本租户文件；跨租户返回 (nil, nil)。
func GetFile(ctx context.Context, id int64) (*File, error) {
	var row File
	if err := scoped(ctx, "file").Where("id", id).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// ListMessages 按 id 倒序取一页，cursor 为上一页最旧一条的 id。
//
// 返回 hasMore 表示是否还有更早的消息；调用方负责把结果反转成正序。
func ListMessages(ctx context.Context, conversationID, cursor int64, limit int) ([]Message, bool, error) {
	model := scoped(ctx, tableMessage).
		Where("conversation_id", conversationID)
	if cursor > 0 {
		model = model.WhereLT("id", cursor)
	}
	rows, err := model.Order("id DESC").Page(1, limit+1).All()
	if err != nil {
		return nil, false, err
	}
	var items []Message
	if err = rows.Structs(&items); err != nil {
		return nil, false, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if err = decorateMessages(ctx, items); err != nil {
		return nil, false, err
	}
	return items, hasMore, nil
}

// CountSenderMessages 统计会话内某一端已发送的消息数，用于识别首次企业回复。
func CountSenderMessages(ctx context.Context, conversationID int64, senderType string) (int, error) {
	count, err := scoped(ctx, tableMessage).
		Where("conversation_id", conversationID).
		Where("sender_type", senderType).
		Count()
	if err != nil {
		return 0, err
	}
	return count, nil
}

// CreateMessage 在单事务内：按 client_msg_id 去重 → 插入消息 → 更新会话摘要 →
// 对端未读 +1。重复提交直接返回已存在消息，created=false，不重复加未读。
func CreateMessage(ctx context.Context, in SendInput) (*Message, bool, error) {
	var messageID int64
	created := false
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var existing Message
		err := tenantrepo.Model(ctx, tableMessage).TX(tx).
			Where("conversation_id", in.ConversationID).
			Where("client_msg_id", in.ClientMsgID).
			Scan(&existing)
		if err == nil && existing.ID > 0 {
			messageID = existing.ID
			return nil
		}
		if err != nil && !notFound(err) {
			return err
		}

		newID, err := tenantrepo.Model(ctx, tableMessage).TX(tx).Data(g.Map{
			"conversation_id": in.ConversationID,
			"sender_type":     in.SenderType,
			"sender_id":       in.SenderID,
			"content":         in.Content,
			"type":            in.Type,
			"file_id":         in.FileID,
			"client_msg_id":   in.ClientMsgID,
			"created_at":      in.Now,
			"updated_at":      in.Now,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		messageID = newID
		created = true

		data := g.Map{
			"last_message":     in.Preview,
			"last_message_at":  in.Now,
			"last_sender_type": in.SenderType,
			"updated_at":       in.Now,
		}
		d := dialect.ForDB(tenantrepo.DB())
		if in.IncrementCompanyUnread {
			data["company_unread"] = gdb.Raw(d.Quote("company_unread") + " + 1")
		} else {
			data["user_unread"] = gdb.Raw(d.Quote("user_unread") + " + 1")
		}
		if in.SenderType == "company" && in.AssigneeID > 0 {
			data["company_user_id"] = in.AssigneeID
		}
		_, err = tenantrepo.Model(ctx, tableConversation).TX(tx).
			Data(data).
			Where("id", in.ConversationID).
			Update()
		return err
	})
	if err != nil {
		return nil, false, err
	}
	message, err := messageByID(ctx, messageID)
	if err != nil {
		return nil, false, err
	}
	if message == nil {
		return nil, false, ErrDuplicate
	}
	return message, created, nil
}

// MarkReadForUser 把 C 端未读清零；带 through 时只处理 id <= through 的企业消息，
// 再按剩余未读回写 chat_conversation.user_unread。
func MarkReadForUser(ctx context.Context, conversationID, through int64, now string) error {
	return markRead(ctx, conversationID, through, "company", "user_unread", now)
}

// MarkReadForCompany 把企业端未读清零，其余语义同 C 端。
func MarkReadForCompany(ctx context.Context, conversationID, through int64, now string) error {
	return markRead(ctx, conversationID, through, "user", "company_unread", now)
}

func markRead(ctx context.Context, conversationID, through int64, peerType, unreadColumn, now string) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		update := tenantrepo.Model(ctx, tableMessage).TX(tx).
			Data(g.Map{"read_at": now, "updated_at": now}).
			Where("conversation_id", conversationID).
			Where("sender_type", peerType).
			WhereNull("read_at")
		if through > 0 {
			update = update.WhereLTE("id", through)
		}
		if _, err := update.Update(); err != nil {
			return err
		}

		remaining, err := tenantrepo.Model(ctx, tableMessage).TX(tx).
			Where("conversation_id", conversationID).
			Where("sender_type", peerType).
			WhereNull("read_at").
			Count()
		if err != nil {
			return err
		}
		_, err = tenantrepo.Model(ctx, tableConversation).TX(tx).
			Data(g.Map{unreadColumn: remaining, "updated_at": now}).
			Where("id", conversationID).
			Update()
		return err
	})
}

func messageByID(ctx context.Context, id int64) (*Message, error) {
	var row Message
	if err := scoped(ctx, tableMessage).Where("id", id).Scan(&row); err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	items := []Message{row}
	if err := decorateMessages(ctx, items); err != nil {
		return nil, err
	}
	return &items[0], nil
}

func decorateMessages(ctx context.Context, items []Message) error {
	if len(items) == 0 {
		return nil
	}
	userIDs := make([]int64, 0, len(items))
	companyUserIDs := make([]int64, 0, len(items))
	fileIDs := make([]int64, 0, len(items))
	for _, item := range items {
		switch item.SenderType {
		case "user":
			userIDs = appendUnique(userIDs, item.SenderID)
		case "company":
			companyUserIDs = appendUnique(companyUserIDs, item.SenderID)
		}
		fileIDs = appendUnique(fileIDs, item.FileID)
	}

	users, err := loadUsers(ctx, userIDs)
	if err != nil {
		return err
	}
	companyUsers, err := loadCompanyUsers(ctx, companyUserIDs)
	if err != nil {
		return err
	}
	files, err := loadFiles(ctx, fileIDs)
	if err != nil {
		return err
	}

	for i := range items {
		item := &items[i]
		switch item.SenderType {
		case "user":
			if user, ok := users[item.SenderID]; ok {
				item.SenderName = user.Nickname
				item.SenderAvatar = user.Avatar
			}
		case "company":
			if member, ok := companyUsers[item.SenderID]; ok {
				item.SenderName = member.Realname
			}
		}
		if file, ok := files[item.FileID]; ok {
			item.FileURL = file.URL
			item.FileName = file.Name
			item.FileSize = file.SizeBytes
		}
	}
	return nil
}

func loadFiles(ctx context.Context, ids []int64) (map[int64]File, error) {
	result := make(map[int64]File, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []File
	if err := scoped(ctx, "file").Fields("id", "url", "name", "size_bytes").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}
