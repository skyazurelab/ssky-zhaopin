// Package conversations 定义会话域对外契约的请求与响应结构。
//
// 字段名、枚举值与可空性均以 docs/api/openapi/conversations.yaml 为准；这里
// 只做 DTO，不承载数据库列名或业务逻辑。
package conversations

// FieldError 是 422 响应里的单字段校验明细。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ConversationPeer 是会话对端摘要：C 端看到企业，企业端看到候选人。
type ConversationPeer struct {
	Type      string  `json:"type"`
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
	Subtitle  *string `json:"subtitle"`
}

// JobRef 是会话关联职位的精简信息。
type JobRef struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status,omitempty"`
}

// ConversationAssignee 是企业端跟进人，只用于展示。
type ConversationAssignee struct {
	CompanyUserID int64  `json:"company_user_id"`
	Name          string `json:"name"`
}

// LastMessage 是会话列表里的最后一条消息摘要。
type LastMessage struct {
	Type       string `json:"type"`
	Preview    string `json:"preview"`
	SentAt     string `json:"sent_at"`
	SenderType string `json:"sender_type"`
}

// ConversationSummary 是会话列表与发起会话共用的摘要。
type ConversationSummary struct {
	ID          int64                 `json:"id"`
	Peer        ConversationPeer      `json:"peer"`
	Job         *JobRef               `json:"job,omitempty"`
	Unreplied   bool                  `json:"unreplied"`
	UnreadCount int                   `json:"unread_count"`
	LastMessage *LastMessage          `json:"last_message,omitempty"`
	Assignee    *ConversationAssignee `json:"assignee"`
	UpdatedAt   string                `json:"updated_at"`
}

// ConversationListResult 是分页会话列表。
type ConversationListResult struct {
	List     []ConversationSummary `json:"list"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

// OpenConversationResult 在摘要之外返回是否复用已有会话。
type OpenConversationResult struct {
	ConversationSummary
	Reused bool `json:"reused"`
}

// MessageSender 是消息发送者摘要。
type MessageSender struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

// MessageFile 是 image/file 消息的附件信息。
type MessageFile struct {
	FileID int64  `json:"file_id"`
	URL    string `json:"url"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
}

// Message 是会话消息。
type Message struct {
	ID             int64         `json:"id"`
	ConversationID int64         `json:"conversation_id"`
	Type           string        `json:"type"`
	SenderType     string        `json:"sender_type"`
	Sender         MessageSender `json:"sender"`
	Content        *string       `json:"content"`
	File           *MessageFile  `json:"file"`
	ClientMsgID    *string       `json:"client_msg_id"`
	CreatedAt      string        `json:"created_at"`
}

// MessageListResult 是游标分页的消息列表；list 按时间正序。
type MessageListResult struct {
	List       []Message `json:"list"`
	NextCursor string    `json:"next_cursor"`
	HasMore    bool      `json:"has_more"`
}

// SendMessageRequest 是发送消息请求体。
type SendMessageRequest struct {
	Type        string `json:"type"`
	Content     string `json:"content"`
	FileID      int64  `json:"file_id"`
	ClientMsgID string `json:"client_msg_id"`
}

// MarkConversationReadRequest 是已读请求体，through_message_id 可省略。
type MarkConversationReadRequest struct {
	ThroughMessageID int64 `json:"through_message_id"`
}

// OpenConversationRequest 是发起会话请求体：C 端传 company_id，企业端传 user_id。
type OpenConversationRequest struct {
	CompanyID int64 `json:"company_id"`
	UserID    int64 `json:"user_id"`
	JobID     int64 `json:"job_id"`
}

// UnreadCountResult 是会话未读总数与有未读的会话数。
type UnreadCountResult struct {
	UnreadTotal         int `json:"unread_total"`
	UnreadConversations int `json:"unread_conversations"`
}
