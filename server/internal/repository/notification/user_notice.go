package notification

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// UserNotice 对应 user_notice 表，时间保持库内 UTC 字符串形态。
type UserNotice struct {
	ID           int64  `orm:"id"            json:"id"`
	TenantID     int64  `orm:"tenant_id"     json:"tenant_id"`
	ReceiverType string `orm:"receiver_type" json:"receiver_type"`
	ReceiverID   int64  `orm:"receiver_id"   json:"receiver_id"`
	BizType      string `orm:"biz_type"      json:"biz_type"`
	Title        string `orm:"title"         json:"title"`
	Content      string `orm:"content"       json:"content"`
	IsRead       int    `orm:"is_read"       json:"is_read"`
	ReadAt       string `orm:"read_at"       json:"read_at"`
	LinkType     string `orm:"link_type"     json:"link_type"`
	LinkValue    string `orm:"link_value"    json:"link_value"`
	CreatedAt    string `orm:"created_at"    json:"created_at"`
	UpdatedAt    string `orm:"updated_at"    json:"updated_at"`
}

// UserNoticeFilter 是收件箱列表条件。ReceiverType/ReceiverID 必填，由 service
// 从当前登录主体解析，不能来自请求参数。
type UserNoticeFilter struct {
	ReceiverType string
	ReceiverID   int64
	BizType      string
	IsRead       *bool
	UnreadOnly   bool
	Since        string
	Page         int
	PageSize     int
}

// ListUserNotices 返回当前接收人的通知，按 created_at DESC, id DESC。
func ListUserNotices(ctx context.Context, f UserNoticeFilter) ([]UserNotice, int, error) {
	base := scoped(ctx, userNoticeTable).
		Where("receiver_type", f.ReceiverType).
		Where("receiver_id", f.ReceiverID)
	if f.BizType != "" {
		base = base.Where("biz_type", f.BizType)
	}
	if f.IsRead != nil {
		base = base.Where("is_read", boolToInt(*f.IsRead))
	}
	if f.UnreadOnly {
		base = base.Where("is_read", 0)
	}
	if f.Since != "" {
		base = base.WhereGTE("created_at", f.Since)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("created_at DESC, id DESC").Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var records []UserNotice
	if err = rows.Structs(&records); err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// GetUserNotice 按 ID + 接收人读取；跨接收人与跨租户统一返回 (nil, nil)。
func GetUserNotice(ctx context.Context, id int64, receiverType string, receiverID int64) (*UserNotice, error) {
	var row UserNotice
	if err := scoped(ctx, userNoticeTable).
		Where("id", id).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Scan(&row); err != nil {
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

// UnreadCount 返回未读总数与按 biz_type 的分布。
func UnreadCount(ctx context.Context, receiverType string, receiverID int64) (int, map[string]int, error) {
	base := scoped(ctx, userNoticeTable).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Where("is_read", 0)
	total, err := base.Count()
	if err != nil {
		return 0, nil, err
	}
	d := dialect.ForDB(tenantrepo.DB())
	rows, err := scoped(ctx, userNoticeTable).
		Fields(d.Quote("biz_type"), "COUNT(*) AS "+d.Quote("total")).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Where("is_read", 0).
		Group("biz_type").
		All()
	if err != nil {
		return 0, nil, err
	}
	byType := make(map[string]int, len(rows))
	for _, row := range rows {
		byType[row["biz_type"].String()] = row["total"].Int()
	}
	return total, byType, nil
}

// MarkRead 幂等标记单条已读；已经已读时不刷新 read_at。
func MarkRead(ctx context.Context, id int64, receiverType string, receiverID int64, now string) error {
	_, err := scoped(ctx, userNoticeTable).
		Data(g.Map{"is_read": 1, "read_at": now, "updated_at": now}).
		Where("id", id).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Where("is_read", 0).
		Update()
	return err
}

// MarkAllRead 标记当前接收人的全部未读，可按 biz_type 收窄，返回影响条数。
func MarkAllRead(ctx context.Context, receiverType string, receiverID int64, bizType, now string) (int64, error) {
	model := scoped(ctx, userNoticeTable).
		Data(g.Map{"is_read": 1, "read_at": now, "updated_at": now}).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Where("is_read", 0)
	if bizType != "" {
		model = model.Where("biz_type", bizType)
	}
	result, err := model.Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// CreateUserNotice 写入一条站内信。
func CreateUserNotice(ctx context.Context, data g.Map) error {
	_, err := tenantrepo.Model(ctx, userNoticeTable).Data(data).Insert()
	return err
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
