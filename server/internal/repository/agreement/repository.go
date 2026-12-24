// Package agreement 访问 agreement 表，按 code + version 管理协议版本。
package agreement

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

// Filter 是后台列表查询条件。
type Filter struct {
	Code     string
	Status   string
	Page     int
	PageSize int
}

// AdminBrief 是发布人摘要。
type AdminBrief struct {
	ID    int64
	Name  string
	Phone string
}

// ListEffective 返回全部已生效版本，按 code 升序、version 降序，由调用方按 code 去重。
func ListEffective(ctx context.Context, requiresConsent *bool) ([]model.Agreement, error) {
	now := time.Now().UTC().Format(timeLayout)
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "agreement").Unscoped().
			Where("status", "published").
			WhereNotNull("effective_at").
			WhereLTE("effective_at", now)
		if requiresConsent != nil {
			if *requiresConsent {
				m = m.Where("requires_consent", 1)
			} else {
				m = m.Where("requires_consent", 0)
			}
		}
		return m
	}
	var rows []model.Agreement
	if err := query().OrderAsc("code").OrderDesc("version").OrderDesc("id").Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.Agreement{}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []model.Agreement{}
	}
	return rows, nil
}

// codeWhere 返回协议编码的大小写不敏感比较条件，跨库对齐 MySQL ai_ci 语义，
// 并兼容历史上以混合大小写写入的 code。
func codeWhere() string {
	d := dialect.ForDB(tenantrepo.DB())
	return "LOWER(" + d.Quote("code") + ") = ?"
}

func codeArg(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

// GetEffective 返回某 code 当前生效的最高版本。
func GetEffective(ctx context.Context, code string) (*model.Agreement, error) {
	now := time.Now().UTC().Format(timeLayout)
	var row model.Agreement
	err := tenantrepo.Model(ctx, "agreement").Unscoped().
		Where(codeWhere(), codeArg(code)).Where("status", "published").
		WhereNotNull("effective_at").WhereLTE("effective_at", now).
		OrderDesc("version").OrderDesc("id").Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetByCodeVersion 返回指定版本，仅限已发布且已生效。
func GetByCodeVersion(ctx context.Context, code string, version int) (*model.Agreement, error) {
	now := time.Now().UTC().Format(timeLayout)
	var row model.Agreement
	err := tenantrepo.Model(ctx, "agreement").Unscoped().
		Where(codeWhere(), codeArg(code)).Where("version", version).Where("status", "published").
		WhereNotNull("effective_at").WhereLTE("effective_at", now).
		Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// GetByID 按主键取版本，不限状态。
func GetByID(ctx context.Context, id int64) (*model.Agreement, error) {
	var row model.Agreement
	err := tenantrepo.Model(ctx, "agreement").Unscoped().Where("id", id).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// List 返回后台分页，version 倒序。
func List(ctx context.Context, f Filter) ([]model.Agreement, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "agreement").Unscoped()
		if f.Code != "" {
			m = m.Where(codeWhere(), codeArg(f.Code))
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		return m
	}
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.Agreement{}, 0, nil
	}
	var rows []model.Agreement
	if err = query().OrderAsc("code").OrderDesc("version").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.Agreement{}
	}
	return rows, total, nil
}

// MaxVersion 返回某 code 当前最大版本号，无记录时为 0。
func MaxVersion(ctx context.Context, code string) (int, error) {
	var row struct {
		Version int `orm:"version"`
	}
	err := tenantrepo.Model(ctx, "agreement").Unscoped().
		Fields("version").Where(codeWhere(), codeArg(code)).
		OrderDesc("version").Limit(1).Scan(&row)
	if err != nil {
		if isNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.Version, nil
}

// VersionExists 判断同 code 下版本是否已存在。
func VersionExists(ctx context.Context, code string, version int) (bool, error) {
	count, err := tenantrepo.Model(ctx, "agreement").Unscoped().
		Where(codeWhere(), codeArg(code)).Where("version", version).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Create 新增版本并返回主键。
func Create(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "agreement", data)
}

// Update 按主键增量更新。
func Update(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "agreement", data, "id", id)
	return err
}

// Delete 物理删除草稿。
func Delete(ctx context.Context, id int64) error {
	_, err := tenantrepo.Model(ctx, "agreement").Unscoped().Where("id", id).Delete()
	return err
}

// AdminBriefs 批量取发布人摘要，缺失的 ID 不返回。
func AdminBriefs(ctx context.Context, ids []int64) (map[int64]AdminBrief, error) {
	result := map[int64]AdminBrief{}
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := tenantrepo.Model(ctx, "admin_user").Unscoped().
		Fields("id", "name", "phone").WhereIn("id", ids).All()
	if err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, row := range rows {
		result[row["id"].Int64()] = AdminBrief{
			ID:    row["id"].Int64(),
			Name:  strings.TrimSpace(row["name"].String()),
			Phone: strings.TrimSpace(row["phone"].String()),
		}
	}
	return result, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}
