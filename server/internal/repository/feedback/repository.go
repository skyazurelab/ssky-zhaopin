// Package feedback 访问 feedback 与 report 两张表。
package feedback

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

// FeedbackFilter 是反馈列表过滤条件。
type FeedbackFilter struct {
	UserID      int64
	Type        string
	Status      string
	Keyword     string
	SLABreached bool
	FilterSLA   bool
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ReportFilter 是投诉列表过滤条件。
type ReportFilter struct {
	UserID      int64
	TargetType  string
	TargetID    int64
	Reason      string
	Status      string
	CreatedFrom string
	CreatedTo   string
	Page        int
	PageSize    int
}

// ListFeedback 返回反馈分页；UserID > 0 时只返回该用户。
func ListFeedback(ctx context.Context, f FeedbackFilter) ([]model.Feedback, int, error) {
	total, err := feedbackQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.Feedback{}, 0, nil
	}
	var rows []model.Feedback
	if err = feedbackQuery(ctx, f).OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.Feedback{}
	}
	return rows, total, nil
}

// GetFeedback 按 ID 取反馈；不存在返回 nil。
func GetFeedback(ctx context.Context, id int64) (*model.Feedback, error) {
	var row model.Feedback
	if err := tenantrepo.Model(ctx, "feedback").Where("id", id).Scan(&row); err != nil {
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

// CreateFeedback 插入反馈。
func CreateFeedback(ctx context.Context, data map[string]any) (int64, error) {
	now := nowString()
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "feedback", data)
}

// UpdateFeedback 更新反馈并刷新 updated_at。
func UpdateFeedback(ctx context.Context, id int64, data map[string]any) (int64, error) {
	data["updated_at"] = nowString()
	return tenantrepo.Update(ctx, "feedback", data, "id", id)
}

// ListReports 返回投诉分页；UserID > 0 时只返回该用户。
func ListReports(ctx context.Context, f ReportFilter) ([]model.Report, int, error) {
	total, err := reportQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.Report{}, 0, nil
	}
	var rows []model.Report
	if err = reportQuery(ctx, f).OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.Report{}
	}
	return rows, total, nil
}

// GetReport 按 ID 取投诉；不存在返回 nil。
func GetReport(ctx context.Context, id int64) (*model.Report, error) {
	var row model.Report
	if err := tenantrepo.Model(ctx, "report").Where("id", id).Scan(&row); err != nil {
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

// CreateReport 插入投诉。
func CreateReport(ctx context.Context, data map[string]any) (int64, error) {
	now := nowString()
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "report", data)
}

// UpdateReport 更新投诉并刷新 updated_at。
func UpdateReport(ctx context.Context, id int64, data map[string]any) (int64, error) {
	data["updated_at"] = nowString()
	return tenantrepo.Update(ctx, "report", data, "id", id)
}

// CountSameTarget 统计同一对象近 90 天的投诉数。
func CountSameTarget(ctx context.Context, targetType string, targetID int64, since string) (int, error) {
	count, err := tenantrepo.Model(ctx, "report").
		Where("target_type", targetType).
		Where("target_id", targetID).
		WhereGTE("created_at", since).
		Count()
	if err != nil {
		return 0, err
	}
	return count, nil
}

// TargetExists 校验投诉对象是否存在，并返回快照标题。
//
// 目标表都是租户表，用 tenantrepo.Model 自动带 tenant_id，跨租户目标按不存在处理。
func TargetExists(ctx context.Context, targetType string, targetID int64) (string, bool, error) {
	var table, column string
	switch targetType {
	case "job_post":
		table, column = "job", "title"
	case "company":
		table, column = "company", "name"
	case "article":
		table, column = "article", "title"
	case "user":
		table, column = "user", "nickname"
	case "message":
		table, column = "chat_message", "content"
	default:
		return "", false, nil
	}

	m := tenantrepo.Model(ctx, table).Unscoped().Where("id", targetID)
	if targetType == "job_post" {
		m = m.WhereNull("deleted_at")
	}
	row, err := m.Fields(column).One()
	if err != nil {
		if isNotFound(err) {
			return "", false, nil
		}
		return "", false, err
	}
	if row == nil {
		return "", false, nil
	}
	title := strings.TrimSpace(row[column].String())
	if targetType == "message" && len([]rune(title)) > 50 {
		title = string([]rune(title)[:50])
	}
	return title, true, nil
}

// LoadUsers 批量取提交人摘要所需字段。
func LoadUsers(ctx context.Context, ids []int64) (map[int64]model.User, error) {
	result := make(map[int64]model.User, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []model.User
	if err := tenantrepo.Model(ctx, "user").WhereIn("id", ids).Scan(&rows); err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func feedbackQuery(ctx context.Context, f FeedbackFilter) *gdb.Model {
	m := tenantrepo.Model(ctx, "feedback")
	if f.UserID > 0 {
		m = m.Where("user_id", f.UserID)
	}
	if f.Type != "" {
		m = m.Where("type", f.Type)
	}
	if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if f.Keyword != "" {
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where(d.Like("content"), "%"+strings.TrimSpace(f.Keyword)+"%")
	}
	if f.FilterSLA {
		d := dialect.ForDB(tenantrepo.DB())
		if f.SLABreached {
			m = m.WhereNotIn("status", []string{"resolved", "closed"}).
				WhereLT("created_at", nowShifted(-48))
		} else {
			m = m.Where("("+d.Quote("status")+" IN (?, ?) OR "+d.Quote("created_at")+" >= ?)", "resolved", "closed", nowShifted(-48))
		}
	}
	if f.CreatedFrom != "" {
		m = m.WhereGTE("created_at", f.CreatedFrom+" 00:00:00")
	}
	if f.CreatedTo != "" {
		m = m.WhereLTE("created_at", f.CreatedTo+" 23:59:59")
	}
	return m
}

func reportQuery(ctx context.Context, f ReportFilter) *gdb.Model {
	m := tenantrepo.Model(ctx, "report")
	if f.UserID > 0 {
		m = m.Where("reporter_user_id", f.UserID)
	}
	if f.TargetType != "" {
		m = m.Where("target_type", f.TargetType)
	}
	if f.TargetID > 0 {
		m = m.Where("target_id", f.TargetID)
	}
	if f.Reason != "" {
		m = m.Where("reason", f.Reason)
	}
	if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if f.CreatedFrom != "" {
		m = m.WhereGTE("created_at", f.CreatedFrom+" 00:00:00")
	}
	if f.CreatedTo != "" {
		m = m.WhereLTE("created_at", f.CreatedTo+" 23:59:59")
	}
	return m
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}

func nowString() string {
	return nowShifted(0)
}

func nowShifted(hours int) string {
	return time.Now().UTC().Add(time.Duration(hours) * time.Hour).Format(timeLayout)
}
