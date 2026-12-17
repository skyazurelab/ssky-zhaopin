// Package notification 是通知域的唯一数据访问层。
//
// 所有租户表读写统一走 repository/tenant 的 Model/DB().Transaction；handler 与
// service 不得直接使用 g.DB()。收件人隔离（receiver_type + receiver_id）由本包
// 的查询条件强制追加，service 只能传入当前登录主体解析出的接收人。
package notification

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

const (
	noticeTable     = "notice"
	userNoticeTable = "user_notice"
	templateTable   = "notification_template"
	companyUserTbl  = "company_user"

	dbTimeLayout = "2006-01-02 15:04:05"
)

// Notice 对应 notice 表，承载群发记录。
type Notice struct {
	ID          int64  `orm:"id"           json:"id"`
	TenantID    int64  `orm:"tenant_id"    json:"tenant_id"`
	Title       string `orm:"title"        json:"title"`
	Content     string `orm:"content"      json:"content"`
	TargetType  int    `orm:"target_type"  json:"target_type"`
	Status      string `orm:"status"       json:"status"`
	IsPinned    int    `orm:"is_pinned"    json:"is_pinned"`
	PublishedAt string `orm:"published_at" json:"published_at"`
	CreatedAt   string `orm:"created_at"   json:"created_at"`
	UpdatedAt   string `orm:"updated_at"   json:"updated_at"`
}

// CompanyUser 是 company_user 表的最小读取形态。
type CompanyUser struct {
	ID        int64  `orm:"id"         json:"id"`
	TenantID  int64  `orm:"tenant_id"  json:"tenant_id"`
	CompanyID int64  `orm:"company_id" json:"company_id"`
	IsOwner   int    `orm:"is_owner"   json:"is_owner"`
	Status    string `orm:"status"     json:"status"`
}

// NoticeFilter 是后台发信记录列表条件。
type NoticeFilter struct {
	Status      string
	TargetType  int
	Keyword     string
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// NowString 返回当前 UTC 时间的库内格式。
func NowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

func scoped(ctx context.Context, table string) *gdb.Model {
	return tenantrepo.Model(ctx, table).Unscoped()
}

func notFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// ListNotices 返回租户后台发信记录，按 created_at DESC, id DESC。
func ListNotices(ctx context.Context, f NoticeFilter) ([]Notice, int, error) {
	base := scoped(ctx, noticeTable)
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	if f.TargetType > 0 {
		base = base.Where("target_type", f.TargetType)
	}
	if f.Keyword != "" {
		d := dialect.ForDB(tenantrepo.DB())
		base = base.Where(d.Like("title"), "%"+f.Keyword+"%")
	}
	if f.CreatedFrom != "" {
		base = base.Where("created_at >= ?", f.CreatedFrom)
	}
	if f.CreatedTo != "" {
		base = base.Where("created_at < ?", f.CreatedTo)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("created_at DESC, id DESC").Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var records []Notice
	if err = rows.Structs(&records); err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// CreateBroadcastWithNotices 在同一事务内写 notice 与全部收件箱行，失败整体回滚。
func CreateBroadcastWithNotices(ctx context.Context, data g.Map, notices []g.Map) (int64, error) {
	var id int64
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		newID, err := tenantrepo.Model(ctx, noticeTable).TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		id = newID
		for _, row := range notices {
			if _, err = tenantrepo.Model(ctx, userNoticeTable).TX(tx).Data(row).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// GetNotice 按 ID 读取本租户公告。
func GetNotice(ctx context.Context, id int64) (*Notice, error) {
	var row Notice
	if err := scoped(ctx, noticeTable).Where("id", id).Scan(&row); err != nil {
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

// CreateNotice 新增公告，只写 notice 表。
func CreateNotice(ctx context.Context, data g.Map) (int64, error) {
	now := NowString()
	data["created_at"] = now
	data["updated_at"] = now
	return scoped(ctx, noticeTable).Data(data).InsertAndGetId()
}

// UpdateNotice 更新公告内容，返回受影响行数。
func UpdateNotice(ctx context.Context, id int64, data g.Map) (int64, error) {
	data["updated_at"] = NowString()
	result, err := scoped(ctx, noticeTable).Data(data).Where("id", id).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// UpdateNoticeStatus 按当前状态条件更新公告状态，返回受影响行数。
func UpdateNoticeStatus(ctx context.Context, id int64, fromStatus string, data g.Map) (int64, error) {
	data["updated_at"] = NowString()
	result, err := scoped(ctx, noticeTable).Data(data).Where("id", id).Where("status", fromStatus).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ExistsUserNoticeByLink 判断同一接收人是否已有相同跳转标记的通知。
// 定时任务用它实现「同一订阅同一提醒节点只发一次」的幂等判定。
func ExistsUserNoticeByLink(ctx context.Context, receiverType string, receiverID int64, linkType, linkValue string) (bool, error) {
	count, err := scoped(ctx, userNoticeTable).
		Where("receiver_type", receiverType).
		Where("receiver_id", receiverID).
		Where("link_type", linkType).
		Where("link_value", linkValue).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetCompanyUser 按 ID 读取本租户企业账号。
func GetCompanyUser(ctx context.Context, id int64) (*CompanyUser, error) {
	var row CompanyUser
	if err := scoped(ctx, companyUserTbl).Where("id", id).Scan(&row); err != nil {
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

// FindOwnerCompanyUser 返回企业主账号；没有主账号时回落到最早创建的启用账号。
func FindOwnerCompanyUser(ctx context.Context, companyID int64) (*CompanyUser, error) {
	var row CompanyUser
	if err := scoped(ctx, companyUserTbl).
		Where("company_id", companyID).
		Where("status", "active").
		Order("is_owner DESC, id ASC").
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
