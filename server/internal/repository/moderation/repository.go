// Package moderation 访问人工审核队列与敏感词库两张表。
package moderation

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

// TaskFilter 是审核队列与审核记录的查询条件。
type TaskFilter struct {
	TargetTypes []string
	TargetID    string
	Status      string
	Priority    string
	Keyword     string
	ReviewerID  int64
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// Brief 是审核人摘要。
type Brief struct {
	ID    int64
	Name  string
	Phone string
}

// ListTasks 返回审核任务分页，待审队列按 priority 降序、提交时间升序。
func ListTasks(ctx context.Context, f TaskFilter) ([]model.ModerationTask, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "moderation_task").Unscoped()
		if len(f.TargetTypes) > 0 {
			m = m.WhereIn("target_type", f.TargetTypes)
		}
		if f.TargetID != "" {
			m = m.Where("target_id", f.TargetID)
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		if f.Priority != "" {
			m = m.Where("priority", f.Priority)
		}
		if f.Keyword != "" {
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where(d.Like("target_title"), "%"+f.Keyword+"%")
		}
		if f.ReviewerID > 0 {
			m = m.Where("reviewer_id", f.ReviewerID)
		}
		if f.CreatedFrom != "" {
			m = m.WhereGTE("created_at", f.CreatedFrom)
		}
		if f.CreatedTo != "" {
			m = m.WhereLTE("created_at", f.CreatedTo)
		}
		return m
	}

	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.ModerationTask{}, 0, nil
	}
	var rows []model.ModerationTask
	err = query().
		Order("CASE "+dialect.ForDB(tenantrepo.DB()).Quote("priority")+" WHEN 'high' THEN 0 WHEN 'normal' THEN 1 ELSE 2 END").
		OrderAsc("created_at").OrderAsc("id").
		Page(f.Page, f.PageSize).Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return []model.ModerationTask{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.ModerationTask{}
	}
	return rows, total, nil
}

// GetPendingTask 取某对象最近一条待审任务；目标类型与 ID 必须同时匹配。
func GetPendingTask(ctx context.Context, targetType, targetID string) (*model.ModerationTask, error) {
	var row model.ModerationTask
	err := tenantrepo.Model(ctx, "moderation_task").Unscoped().
		Where("target_type", targetType).Where("target_id", targetID).
		Where("status", "pending").
		OrderDesc("id").Scan(&row)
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

// GetTask 按主键取审核任务。
func GetTask(ctx context.Context, id int64) (*model.ModerationTask, error) {
	var row model.ModerationTask
	err := tenantrepo.Model(ctx, "moderation_task").Unscoped().Where("id", id).Scan(&row)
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

// UpdateTask 按主键增量更新审核任务。
func UpdateTask(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "moderation_task", data, "id", id)
	return err
}

// AdminBriefs 批量取审核人摘要，缺失的 ID 不返回。
func AdminBriefs(ctx context.Context, ids []int64) (map[int64]Brief, error) {
	result := map[int64]Brief{}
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
		result[row["id"].Int64()] = Brief{
			ID:    row["id"].Int64(),
			Name:  strings.TrimSpace(row["name"].String()),
			Phone: strings.TrimSpace(row["phone"].String()),
		}
	}
	return result, nil
}

// WordFilter 是敏感词查询条件。
type WordFilter struct {
	Keyword  string
	Category string
	Level    string
	Enabled  string
	Page     int
	PageSize int
}

// ListWords 返回敏感词分页。
func ListWords(ctx context.Context, f WordFilter) ([]model.SensitiveWord, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "sensitive_word").Unscoped()
		if f.Keyword != "" {
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where(d.Like("keyword"), "%"+f.Keyword+"%")
		}
		if f.Category != "" {
			m = m.Where("category", f.Category)
		}
		if f.Level != "" {
			m = m.Where("level", f.Level)
		}
		switch f.Enabled {
		case "true", "1":
			m = m.Where("enabled", 1)
		case "false", "0":
			m = m.Where("enabled", 0)
		}
		return m
	}

	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.SensitiveWord{}, 0, nil
	}
	var rows []model.SensitiveWord
	if err = query().OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.SensitiveWord{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.SensitiveWord{}
	}
	return rows, total, nil
}

// GetWord 按主键取敏感词。
func GetWord(ctx context.Context, id int64) (*model.SensitiveWord, error) {
	var row model.SensitiveWord
	err := tenantrepo.Model(ctx, "sensitive_word").Unscoped().Where("id", id).Scan(&row)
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

// FindWord 按 keyword 取敏感词（大小写不敏感），用于唯一性校验。
func FindWord(ctx context.Context, keyword string) (*model.SensitiveWord, error) {
	var row model.SensitiveWord
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "sensitive_word").Unscoped().
		Where("LOWER("+d.Quote("keyword")+") = ?", strings.ToLower(strings.TrimSpace(keyword))).Scan(&row)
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

// CreateWord 新增敏感词并返回主键。
func CreateWord(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	id, err := tenantrepo.Create(ctx, "sensitive_word", data)
	return id, err
}

// UpdateWord 按主键增量更新敏感词。
func UpdateWord(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "sensitive_word", data, "id", id)
	return err
}

// DeleteWord 物理删除敏感词。
func DeleteWord(ctx context.Context, id int64) error {
	_, err := tenantrepo.Delete(ctx, "sensitive_word", "id", id)
	return err
}

// EnabledWords 返回全部启用中的敏感词，供匹配预览使用。
func EnabledWords(ctx context.Context) ([]model.SensitiveWord, error) {
	var rows []model.SensitiveWord
	err := tenantrepo.Model(ctx, "sensitive_word").Unscoped().
		Where("enabled", 1).OrderDesc("id").Scan(&rows)
	if err != nil {
		if isNotFound(err) {
			return []model.SensitiveWord{}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []model.SensitiveWord{}
	}
	return rows, nil
}

// ApplyJobStatus 把审核结果同步到职位状态，职位不存在时静默跳过。
func ApplyJobStatus(ctx context.Context, jobID int64, status string) error {
	_, err := tenantrepo.Update(ctx, "job", map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC().Format(timeLayout),
	}, "id", jobID)
	return err
}

// ApplyCompanyStatus 把审核结果同步到企业状态。
func ApplyCompanyStatus(ctx context.Context, companyID int64, status string) error {
	_, err := tenantrepo.Update(ctx, "company", map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC().Format(timeLayout),
	}, "id", companyID)
	return err
}

// ApplyArticleStatus 把审核结果同步到资讯状态，published 时补发布时间。
func ApplyArticleStatus(ctx context.Context, articleID int64, status string) error {
	now := time.Now().UTC().Format(timeLayout)
	data := map[string]any{"status": status, "updated_at": now}
	if status == "published" {
		data["published_at"] = now
	}
	_, err := tenantrepo.Update(ctx, "article", data, "id", articleID)
	return err
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}

// GetLatestTask 取某对象最近一条任务（不限状态），用于区分 404 与 409。
func GetLatestTask(ctx context.Context, targetType, targetID string) (*model.ModerationTask, error) {
	var row model.ModerationTask
	err := tenantrepo.Model(ctx, "moderation_task").Unscoped().
		Where("target_type", targetType).Where("target_id", targetID).
		OrderDesc("id").Scan(&row)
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
