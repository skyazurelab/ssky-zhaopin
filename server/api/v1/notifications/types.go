// Package notifications 定义通知域对外契约的请求与响应结构。
//
// 字段名、枚举值与可空性均以 docs/api/openapi/notifications.yaml 为准；这里只做
// DTO，不承载数据库列名或业务逻辑。
package notifications

// FieldError 是 422 响应里的单字段校验明细。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NotificationLink 是结构化跳转参数，前端按 type 映射路由。
type NotificationLink struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Notification 是收件箱条目。
type Notification struct {
	ID        int64             `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	IsRead    bool              `json:"is_read"`
	ReadAt    *string           `json:"read_at"`
	Link      *NotificationLink `json:"link,omitempty"`
	CreatedAt string            `json:"created_at"`
}

// NotificationListResult 是分页列表。
type NotificationListResult struct {
	List     []Notification `json:"list"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// UnreadCountResult 是未读总数与按类型分布。
type UnreadCountResult struct {
	UnreadTotal int            `json:"unread_total"`
	ByType      map[string]int `json:"by_type"`
}

// MarkAllReadRequest 是全部已读请求体，type 为空表示清全部。
type MarkAllReadRequest struct {
	Type string `json:"type"`
}

// ReadAllResult 是全部已读的影响条数。
type ReadAllResult struct {
	Updated int `json:"updated"`
}

// NotificationAudience 是群发目标。
type NotificationAudience struct {
	Type string  `json:"type"`
	IDs  []int64 `json:"ids"`
}

// NotificationSendRequest 是后台发送请求体。
type NotificationSendRequest struct {
	Audience    NotificationAudience `json:"audience"`
	Channels    []string             `json:"channels"`
	Type        string               `json:"type"`
	Title       string               `json:"title"`
	Content     string               `json:"content"`
	Link        *NotificationLink    `json:"link"`
	ScheduledAt *string              `json:"scheduled_at"`
}

// Broadcast 是 notice 表承载的群发记录。
type Broadcast struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Content     *string `json:"content"`
	TargetType  int     `json:"target_type"`
	Status      string  `json:"status"`
	PublishedAt *string `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
}

// BroadcastListResult 是发信记录列表。
type BroadcastListResult struct {
	List  []Broadcast `json:"list"`
	Total int         `json:"total"`
}

// TaskAccepted 是异步群发的任务占位响应。
type TaskAccepted struct {
	TaskID string `json:"task_id"`
}

// NotificationTemplate 是通知模板。
type NotificationTemplate struct {
	Code      string   `json:"code"`
	Name      string   `json:"name"`
	Channel   string   `json:"channel"`
	Scene     string   `json:"scene"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Variables []string `json:"variables"`
	Enabled   bool     `json:"enabled"`
	UpdatedAt string   `json:"updated_at"`
	UpdatedBy *int64   `json:"updated_by"`
}

// NotificationTemplateListResult 是模板列表。
type NotificationTemplateListResult struct {
	List []NotificationTemplate `json:"list"`
}

// NotificationTemplateUpdateRequest 是模板保存请求体。
type NotificationTemplateUpdateRequest struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Enabled bool   `json:"enabled"`
}

// Announcement 是后台公告，只落 notice 表，不写个人收件箱。
type Announcement struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Content     *string `json:"content"`
	TargetType  int     `json:"target_type"`
	Status      string  `json:"status"`
	IsPinned    bool    `json:"is_pinned"`
	PublishedAt *string `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// AnnouncementPage 是公告分页。
type AnnouncementPage struct {
	List     []Announcement `json:"list"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// AnnouncementCreateRequest 是新增公告请求体。
type AnnouncementCreateRequest struct {
	Title      string  `json:"title"`
	Content    *string `json:"content"`
	TargetType int     `json:"target_type"`
	Status     string  `json:"status"`
	IsPinned   bool    `json:"is_pinned"`
}

// AnnouncementUpdateRequest 是编辑公告请求体。
type AnnouncementUpdateRequest struct {
	Title      string  `json:"title"`
	Content    *string `json:"content"`
	TargetType int     `json:"target_type"`
	IsPinned   bool    `json:"is_pinned"`
}

// AnnouncementPublishRequest 是发布/下线动作请求体。
type AnnouncementPublishRequest struct {
	Action string `json:"action"`
}
