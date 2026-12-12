// Package jobseeker 访问 C 端求职者账号（user）与默认简历（resume）。
//
// 后台求职者管理既关心账号状态，也关心最近一份简历的画像，
// 因此列表与详情都把用户的默认简历 LEFT JOIN 进来，避免逐行查询。
package jobseeker

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/database/gdb"

	tenantrepo "recruit/server/internal/repository/tenant"
)

// Filter 是求职者列表查询条件。
type Filter struct {
	Keyword   string
	Status    string
	HasResume *bool
	Page      int
	PageSize  int
}

// Row 是账号 + 默认简历的联表结果。
type Row struct {
	ID          int64   `orm:"id"`
	Mobile      string  `orm:"mobile"`
	Nickname    string  `orm:"nickname"`
	Avatar      string  `orm:"avatar"`
	Gender      string  `orm:"gender"`
	Status      string  `orm:"status"`
	Email       *string `orm:"email"`
	LastLoginAt *string `orm:"last_login_at"`
	CreatedAt   string  `orm:"created_at"`

	ResumeID        *int64  `orm:"resume_id"`
	ResumeTitle     *string `orm:"resume_title"`
	EducationLevel  *string `orm:"education_level"`
	WorkYears       *int    `orm:"work_years"`
	JobStatus       *string `orm:"job_status"`
	ExpectCityCode  *string `orm:"expect_city_code"`
	ResumeStatus    *string `orm:"resume_status"`
	ResumeUpdatedAt *string `orm:"resume_updated_at"`
}

// Counts 是账号维度汇总。
type Counts struct {
	Total      int
	Active     int
	Disabled   int
	WithResume int
}

// defaultResumeSQL 是「每个用户默认简历」的派生表。
// 按 is_default DESC, id ASC 取第一条，且只取 status='active' 的简历。
const defaultResumeSQL = `(SELECT r.user_id, r.id AS resume_id, r.title AS resume_title,
	r.education_level, r.work_years, r.job_status, r.expect_city_code,
	r.status AS resume_status, r.updated_at AS resume_updated_at
	FROM resume r
	INNER JOIN (
		SELECT user_id, MIN(id) AS min_id FROM resume
		WHERE is_default = 1 AND status = 'active'
		GROUP BY user_id
	) latest ON latest.min_id = r.id)`

func applyFilters(m *gdb.Model, f Filter) *gdb.Model {
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		m = m.Where("(user.mobile LIKE ? OR user.nickname LIKE ? OR user.email LIKE ?)", keyword, keyword, keyword)
	}
	if f.Status != "" {
		m = m.Where("user.status", f.Status)
	}
	if f.HasResume != nil {
		if *f.HasResume {
			m = m.WhereNotNull("lr.resume_id")
		} else {
			m = m.WhereNull("lr.resume_id")
		}
	}
	return m
}

// baseQuery 返回带 SELECT 字段的查询（用于 Scan）。
func baseQuery(ctx context.Context, f Filter) *gdb.Model {
	m := tenantrepo.Model(ctx, "user").Unscoped().
		LeftJoin(defaultResumeSQL+" lr", "lr.user_id = user.id").
		Fields(
			"user.id", "user.mobile", "user.nickname", "user.avatar", "user.gender",
			"user.status", "user.email", "user.last_login_at", "user.created_at",
			"lr.resume_id", "lr.resume_title", "lr.education_level", "lr.work_years",
			"lr.job_status", "lr.expect_city_code", "lr.resume_status", "lr.resume_updated_at",
		)
	return applyFilters(m, f)
}

// countQuery 返回不带 SELECT 字段的查询（用于 Count）。
func countQuery(ctx context.Context, f Filter) *gdb.Model {
	m := tenantrepo.Model(ctx, "user").Unscoped().
		LeftJoin(defaultResumeSQL+" lr", "lr.user_id = user.id")
	return applyFilters(m, f)
}

// List 返回求职者分页与汇总计数。
func List(ctx context.Context, f Filter) ([]Row, int, Counts, error) {
	total, err := countQuery(ctx, f).Count()
	if err != nil {
		return nil, 0, Counts{}, err
	}

	rows := make([]Row, 0)
	if total > 0 {
		if err = baseQuery(ctx, f).
			OrderDesc("user.id").
			Page(f.Page, f.PageSize).
			Scan(&rows); err != nil {
			return nil, 0, Counts{}, err
		}
	}

	counts, err := counts(ctx)
	if err != nil {
		return nil, 0, Counts{}, err
	}
	return rows, total, counts, nil
}

// counts 统计账号总数、启用/停用数与有简历的账号数。
func counts(ctx context.Context) (Counts, error) {
	var out Counts
	one, err := tenantrepo.Model(ctx, "user").Unscoped().Fields("COUNT(*) AS total",
		"SUM(status = 'active') AS active",
		"SUM(status = 'disabled') AS disabled").One()
	if err != nil {
		return out, err
	}
	out.Total = one["total"].Int()
	out.Active = one["active"].Int()
	out.Disabled = one["disabled"].Int()

	withResume, err := tenantrepo.Model(ctx, "resume").Unscoped().
		Where("is_default", 1).
		Where("status", "active").
		Fields("COUNT(DISTINCT user_id)").Value()
	if err != nil {
		return out, err
	}
	out.WithResume = withResume.Int()
	return out, nil
}

// Get 返回单个求职者（账号 + 默认简历）。
func Get(ctx context.Context, id int64) (*Row, error) {
	var row Row
	err := tenantrepo.Model(ctx, "user").Unscoped().
		LeftJoin(defaultResumeSQL+" lr", "lr.user_id = user.id").
		Fields(
			"user.id", "user.mobile", "user.nickname", "user.avatar", "user.gender",
			"user.status", "user.email", "user.last_login_at", "user.created_at",
			"lr.resume_id", "lr.resume_title", "lr.education_level", "lr.work_years",
			"lr.job_status", "lr.expect_city_code", "lr.resume_status", "lr.resume_updated_at",
		).
		Where("user.id", id).
		Scan(&row)
	if err != nil {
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

// ResumeCount 返回该用户全部简历数量。
func ResumeCount(ctx context.Context, userID int64) (int, error) {
	return tenantrepo.Model(ctx, "resume").Unscoped().
		Where("user_id", userID).
		Count()
}

// UpdateStatus 原子修改账号状态；若当前已是目标状态则返回 (0, nil)，调用方据此判 409。
func UpdateStatus(ctx context.Context, id int64, oldStatus, newStatus string) (int64, error) {
	result, err := tenantrepo.Model(ctx, "user").Unscoped().
		Data(gdb.Map{"status": newStatus}).
		Where("id", id).
		Where("status", oldStatus).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// LogStatusChange 记录账号状态变更日志。
func LogStatusChange(ctx context.Context, tenantID, userID, operatorAdminID int64, oldStatus, newStatus, reason string) error {
	_, err := tenantrepo.Create(ctx, "user_status_log", gdb.Map{
		"tenant_id":         tenantID,
		"user_id":           userID,
		"operator_admin_id": operatorAdminID,
		"old_status":        oldStatus,
		"new_status":        newStatus,
		"reason":            reason,
	})
	return err
}

