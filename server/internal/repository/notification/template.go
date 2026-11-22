package notification

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// Template 对应 notification_template 表。
type Template struct {
	ID            int64  `orm:"id"             json:"id"`
	TenantID      int64  `orm:"tenant_id"      json:"tenant_id"`
	Code          string `orm:"code"           json:"code"`
	Name          string `orm:"name"           json:"name"`
	Channel       string `orm:"channel"        json:"channel"`
	Scene         string `orm:"scene"          json:"scene"`
	Title         string `orm:"title"          json:"title"`
	Body          string `orm:"body"           json:"body"`
	VariablesJSON string `orm:"variables"      json:"variables"`
	IsEnabled     int    `orm:"is_enabled"     json:"is_enabled"`
	UpdatedBy     int64  `orm:"updated_by"     json:"updated_by"`
	CreatedAt     string `orm:"created_at"     json:"created_at"`
	UpdatedAt     string `orm:"updated_at"     json:"updated_at"`
}

// TemplateFilter 是模板列表条件。
type TemplateFilter struct {
	Code    string
	Channel string
	Enabled *bool
}

// ListTemplates 返回当前租户的模板，按 id ASC 稳定排序。
func ListTemplates(ctx context.Context, f TemplateFilter) ([]Template, error) {
	base := scoped(ctx, templateTable)
	if f.Code != "" {
		base = base.Where("code", f.Code)
	}
	if f.Channel != "" {
		base = base.Where("channel", f.Channel)
	}
	if f.Enabled != nil {
		base = base.Where("is_enabled", boolToInt(*f.Enabled))
	}
	rows, err := base.Order("id ASC").All()
	if err != nil {
		return nil, err
	}
	var records []Template
	if err = rows.Structs(&records); err != nil {
		return nil, err
	}
	return records, nil
}

// GetTemplateByCode 按 code 读取模板；不存在返回 (nil, nil)。
func GetTemplateByCode(ctx context.Context, code string) (*Template, error) {
	var row Template
	if err := scoped(ctx, templateTable).Where("code", code).Order("id ASC").Scan(&row); err != nil {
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

// UpdateTemplate 只覆盖 title / body / is_enabled 与审计字段；返回影响行数。
func UpdateTemplate(ctx context.Context, code, title, body string, enabled bool, updatedBy int64, now string) (int64, error) {
	result, err := scoped(ctx, templateTable).
		Data(g.Map{
			"title":      title,
			"body":       body,
			"is_enabled": boolToInt(enabled),
			"updated_by": updatedBy,
			"updated_at": now,
		}).
		Where("code", code).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
