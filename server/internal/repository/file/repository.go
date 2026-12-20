// Package file 是 file 表的唯一数据访问层。
//
// 所有查询都通过 repository/tenant 注入 tenant_id 条件；handler/service 不得直接
// 使用 g.DB() 访问本表。
package file

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

const table = "file"

// File 对应 file 表。时间保持库内 UTC 字符串形态，避免 sqlite/MySQL 驱动差异。
type File struct {
	ID         int64  `orm:"id"          json:"id"`
	TenantID   int64  `orm:"tenant_id"   json:"tenant_id"`
	Purpose    string `orm:"purpose"     json:"purpose"`
	Storage    string `orm:"storage"     json:"storage"`
	ObjectKey  string `orm:"object_key"  json:"object_key"`
	URL        string `orm:"url"         json:"url"`
	Name       string `orm:"name"        json:"name"`
	MIME       string `orm:"mime"        json:"mime"`
	SizeBytes  int64  `orm:"size_bytes"  json:"size_bytes"`
	Checksum   string `orm:"checksum"    json:"checksum"`
	ScanStatus string `orm:"scan_status" json:"scan_status"`
	OwnerType  string `orm:"owner_type"  json:"owner_type"`
	OwnerID    int64  `orm:"owner_id"    json:"owner_id"`
	CreatedAt  string `orm:"created_at"  json:"created_at"`
	UpdatedAt  string `orm:"updated_at"  json:"updated_at"`
}

// Filter 是后台文件库的查询条件。
type Filter struct {
	Purpose   string
	Keyword   string
	OwnerType string
	Page      int
	PageSize  int
}

func scopedModel(ctx context.Context) *gdb.Model {
	return tenantrepo.Model(ctx, table).Unscoped()
}

// Get 按 ID 读取本租户文件；查无此行返回 (nil, nil)。
func Get(ctx context.Context, id int64) (*File, error) {
	var row File
	if err := scopedModel(ctx).Where("id", id).Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// List 返回本租户文件分页，按 ID 倒序。
func List(ctx context.Context, f Filter) ([]File, int, error) {
	filter := func() *gdb.Model {
		m := scopedModel(ctx)
		if f.Purpose != "" {
			m = m.Where("purpose", f.Purpose)
		}
		if f.OwnerType != "" {
			m = m.Where("owner_type", f.OwnerType)
		}
		if keyword := sanitizeKeyword(f.Keyword); keyword != "" {
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where(d.Like("name"), "%"+keyword+"%")
		}
		return m
	}
	total, err := filter().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []File{}, 0, nil
	}
	rows := make([]File, 0)
	err = filter().OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, err
	}
	return rows, total, nil
}

// sanitizeKeyword 去掉 LIKE 通配符，避免用户输入变成全表匹配。
func sanitizeKeyword(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, `\`, "")
	value = strings.ReplaceAll(value, "%", "")
	value = strings.ReplaceAll(value, "_", "")
	return value
}

// FindByChecksum 查找本租户内同一 owner 的同 checksum 文件，用于秒传。
//
// 表索引 idx_tenant_id_checksum(tenant_id, checksum) 只用于“租户内同 owner 秒传”
// 的候选定位；查询必须同时带 owner_type、owner_id，避免同租户不同 owner 之间
// 复用记录后，上传者立即 GET 自己的 file_id 却因 visible() 权限校验得到 404。
func FindByChecksum(ctx context.Context, checksum, ownerType string, ownerID int64) (*File, error) {
	if checksum == "" || ownerType == "" || ownerID <= 0 {
		return nil, nil
	}
	var row File
	if err := scopedModel(ctx).
		Where("checksum", checksum).
		WhereNot("checksum", "").
		Where("owner_type", ownerType).
		Where("owner_id", ownerID).
		Limit(1).
		Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// Create 插入文件记录，tenant_id 由租户 hook 注入。
func Create(ctx context.Context, data g.Map) (int64, error) {
	return tenantrepo.Create(ctx, table, data)
}

// Update 局部更新文件记录。
func Update(ctx context.Context, id int64, data g.Map) (int64, error) {
	return tenantrepo.Update(ctx, table, data, "id", id)
}

// Delete 物理删除文件记录。
func Delete(ctx context.Context, id int64) (int64, error) {
	return tenantrepo.Delete(ctx, table, "id", id)
}

// UsedBytes 返回本租户当前占用的存储字节数。
//
// 只统计已落盘（checksum 非空）的文件；预签名记录在有效期内按申请大小预占，
// 过期未完成的上传自动释放，避免半途而废的申请永久占额度。
func UsedBytes(ctx context.Context) (int64, error) {
	var row struct {
		Total int64 `orm:"total"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	err := scopedModel(ctx).
		Fields("COALESCE(SUM("+d.Quote("size_bytes")+"), 0) AS "+d.Quote("total")).
		Where("("+d.Quote("checksum")+" <> ? OR "+d.Quote("expires_at")+" IS NULL OR "+d.Quote("expires_at")+" > ?)", "", nowString()).
		Scan(&row)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	return row.Total, nil
}

func nowString() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

// IsReferenced 判断文件是否被简历附件引用。只取一行，等价于 SELECT 1 ... LIMIT 1。
func IsReferenced(ctx context.Context, id int64) (bool, error) {
	record, err := tenantrepo.Model(ctx, "resume_attachment").
		Fields("id").
		Where("file_id", id).
		Limit(1).
		One()
	if err != nil {
		return false, err
	}
	return !record.IsEmpty(), nil
}
