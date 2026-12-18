// Package jobseeker 访问 C 端求职者账号（user）与默认简历（resume）。
//
// 后台求职者管理既关心账号状态，也关心最近一份简历的画像，
// 因此列表与详情都把用户的默认简历 LEFT JOIN 进来，避免逐行查询。
package jobseeker

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
	tenantrepo "recruit/server/internal/repository/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

// userTable 是账号表名。user 在 PostgreSQL 是保留字，所有拼接进 SQL 的引用
// 都必须按方言加引号（MySQL `user`、PG "user"），否则 PG 直接语法错误。
const userTable = "user"

// Filter 是求职者列表查询条件。
type Filter struct {
	Keyword   string
	Status    string
	HasResume *bool
	Page      int
	PageSize  int
	TenantID  int64 // 用于派生表内层 tenant_id 过滤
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

// escapeLike 转义 LIKE 通配符 % 和 _，避免用户输入干扰匹配语义。
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// defaultResumeSQL 生成「每个用户默认简历」的派生表 SQL。
// 按 is_default DESC, id ASC 取第一条，且只取 status='active' 的简历。
// tenantID > 0 时在内层 WHERE 追加 tenant_id 过滤，使优化器能下推条件，
// 避免跨租户全表 GROUP BY。
func defaultResumeSQL(tenantID int64) string {
	base := `(SELECT r.user_id, r.id AS resume_id, r.title AS resume_title,
	r.education_level, r.work_years, r.job_status, r.expect_city_code,
	r.status AS resume_status, r.updated_at AS resume_updated_at
	FROM resume r
	INNER JOIN (
		SELECT user_id, MIN(id) AS min_id FROM resume
		WHERE is_default = 1 AND status = 'active'`
	if tenantID > 0 {
		base += ` AND tenant_id = ` + strconv.FormatInt(tenantID, 10)
	}
	base += `
		GROUP BY user_id
	) latest ON latest.min_id = r.id)`
	return base
}

func applyFilters(m *gdb.Model, f Filter) *gdb.Model {
	d := dialect.ForDB(tenantrepo.DB())
	quoted := d.Quote(userTable)
	if f.Keyword != "" {
		keyword := "%" + escapeLike(f.Keyword) + "%"
		m = m.Where("("+d.Like(quoted+".mobile")+" OR "+d.Like(quoted+".nickname")+" OR "+d.Like(quoted+".email")+")", keyword, keyword, keyword)
	}
	if f.Status != "" {
		// user 是 PG 保留字，显式限定并引用，避免依赖 gdb 自动加前缀。
		m = m.Where(quoted+".status = ?", f.Status)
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
	d := dialect.ForDB(tenantrepo.DB())
	m := tenantrepo.Model(ctx, userTable).Unscoped().
		LeftJoin(defaultResumeSQL(f.TenantID)+" lr", "lr.user_id = "+d.Quote(userTable)+".id").
		FieldsPrefix(userTable,
			"id", "mobile", "nickname", "avatar", "gender",
			"status", "email", "last_login_at", "created_at",
		).
		Fields(
			"lr.resume_id", "lr.resume_title", "lr.education_level", "lr.work_years",
			"lr.job_status", "lr.expect_city_code", "lr.resume_status", "lr.resume_updated_at",
		)
	return applyFilters(m, f)
}

// countQuery 返回不带 SELECT 字段的查询（用于 Count）。
func countQuery(ctx context.Context, f Filter) *gdb.Model {
	d := dialect.ForDB(tenantrepo.DB())
	m := tenantrepo.Model(ctx, userTable).Unscoped().
		LeftJoin(defaultResumeSQL(f.TenantID)+" lr", "lr.user_id = "+d.Quote(userTable)+".id")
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
		d := dialect.ForDB(tenantrepo.DB())
		if err = baseQuery(ctx, f).
			OrderDesc(d.Quote(userTable)+".id").
			Page(f.Page, f.PageSize).
			Scan(&rows); err != nil {
			return nil, 0, Counts{}, err
		}
	}

	counts, err := counts(ctx, f)
	if err != nil {
		return nil, 0, Counts{}, err
	}
	return rows, total, counts, nil
}

// counts 统计当前筛选条件下的账号总数、启用/停用数与有默认简历的账号数。
// 口径与列表筛选保持一致，顶部卡片不会出现 total 与 counts.total 打架。
func counts(ctx context.Context, f Filter) (Counts, error) {
	var out Counts
	// SUM(condition) 只有 MySQL 认；PG 的布尔值不能 SUM，统一用 CASE 表达式。
	d := dialect.ForDB(tenantrepo.DB())
	quoted := d.Quote(userTable)
	col := countQuery(ctx, f).Fields("COUNT(*) AS total",
		"SUM(CASE WHEN "+quoted+".status = 'active' THEN 1 ELSE 0 END) AS active",
		"SUM(CASE WHEN "+quoted+".status = 'disabled' THEN 1 ELSE 0 END) AS disabled")
	one, err := col.One()
	if err != nil {
		return out, err
	}
	out.Total = one["total"].Int()
	out.Active = one["active"].Int()
	out.Disabled = one["disabled"].Int()

	// 有默认简历的账号数同样走筛选口径：
	//   - 已限定 has_resume=false 时，子集内自然为 0；
	//   - 已限定 has_resume=true 时，等于总数；
	//   - 未限定时，单独统计筛选范围内的有简历账号数。
	switch {
	case f.HasResume != nil && !*f.HasResume:
		out.WithResume = 0
	case f.HasResume != nil && *f.HasResume:
		out.WithResume = out.Total
	default:
		withResumeFilter := f
		yes := true
		withResumeFilter.HasResume = &yes
		withResume, err := countQuery(ctx, withResumeFilter).Count()
		if err != nil {
			return out, err
		}
		out.WithResume = withResume
	}
	return out, nil
}

// Get 返回单个求职者（账号 + 默认简历）。
func Get(ctx context.Context, id int64) (*Row, error) {
	var row Row
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, userTable).Unscoped().
		LeftJoin(defaultResumeSQL(0)+" lr", "lr.user_id = "+d.Quote(userTable)+".id").
		FieldsPrefix(userTable,
			"id", "mobile", "nickname", "avatar", "gender",
			"status", "email", "last_login_at", "created_at",
		).
		Fields(
			"lr.resume_id", "lr.resume_title", "lr.education_level", "lr.work_years",
			"lr.job_status", "lr.expect_city_code", "lr.resume_status", "lr.resume_updated_at",
		).
		Where(d.Quote(userTable)+".id = ?", id).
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

// UpdateProfile 按主键增量更新求职者资料（nickname/mobile/email）。
func UpdateProfile(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "user", data, "id", id)
	return err
}
