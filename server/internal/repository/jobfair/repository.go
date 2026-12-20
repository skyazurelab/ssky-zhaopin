// Package jobfair 访问 job_fair 与 event_signup 两张表。
package jobfair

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

// FairFilter 是招聘会查询条件。
type FairFilter struct {
	Statuses     []string
	Type         string
	City         string
	Keyword      string
	Upcoming     bool
	OrderByStart bool
	Page         int
	PageSize     int
}

// ListFairs 返回招聘会分页。
func ListFairs(ctx context.Context, f FairFilter) ([]model.JobFair, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "job_fair").Unscoped()
		if len(f.Statuses) > 0 {
			m = m.WhereIn("status", f.Statuses)
		}
		if f.Type != "" {
			m = m.Where("type", f.Type)
		}
		if f.City != "" {
			m = m.Where("city_code", f.City)
		}
		if f.Keyword != "" {
			keyword := "%" + f.Keyword + "%"
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where("("+d.Like("title")+" OR "+d.Like("venue")+")", keyword, keyword)
		}
		if f.Upcoming {
			m = m.WhereGTE("start_at", time.Now().UTC().Format(timeLayout))
		}
		return m
	}

	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.JobFair{}, 0, nil
	}
	m := query()
	if f.OrderByStart {
		m = m.OrderAsc("start_at").OrderAsc("id")
	} else {
		m = m.OrderDesc("start_at").OrderDesc("id")
	}
	var rows []model.JobFair
	if err = m.Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.JobFair{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.JobFair{}
	}
	return rows, total, nil
}

// GetFair 按主键取招聘会。
func GetFair(ctx context.Context, id int64) (*model.JobFair, error) {
	var row model.JobFair
	err := tenantrepo.Model(ctx, "job_fair").Unscoped().Where("id", id).Scan(&row)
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

// CreateFair 新增招聘会并返回主键。
func CreateFair(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "job_fair", data)
}

// UpdateFair 按主键增量更新招聘会。
func UpdateFair(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "job_fair", data, "id", id)
	return err
}

// CountSignups 统计某场次有效报名数（不含已取消）。
func CountSignups(ctx context.Context, fairID int64) (int, error) {
	return tenantrepo.Model(ctx, "event_signup").Unscoped().
		Where("target_type", "job_fair").Where("target_id", fairID).
		WhereNot("status", "cancelled").
		Count()
}

// GetSignup 取某用户在某场次的报名记录。
func GetSignup(ctx context.Context, fairID, userID int64) (*model.EventSignup, error) {
	var row model.EventSignup
	err := tenantrepo.Model(ctx, "event_signup").Unscoped().
		Where("target_type", "job_fair").Where("target_id", fairID).Where("user_id", userID).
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

// CreateSignup 新增报名记录并返回主键。
func CreateSignup(ctx context.Context, data map[string]any) (int64, error) {
	now := time.Now().UTC().Format(timeLayout)
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "event_signup", data)
}

// UpdateSignup 按主键增量更新报名记录。
func UpdateSignup(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = time.Now().UTC().Format(timeLayout)
	_, err := tenantrepo.Update(ctx, "event_signup", data, "id", id)
	return err
}

// SignupFilter 是报名名单查询条件。
type SignupFilter struct {
	FairID   int64
	Status   string
	Source   string
	Keyword  string
	Page     int
	PageSize int
}

// signupQuery 构造报名名单的统一筛选条件。
func signupQuery(ctx context.Context, f SignupFilter) *gdb.Model {
	m := tenantrepo.Model(ctx, "event_signup").Unscoped().
		Where("target_type", "job_fair").Where("target_id", f.FairID)
	if f.Status != "" {
		m = m.Where("status", f.Status)
	}
	if f.Source != "" {
		if f.Source == "admin" {
			m = m.Where("source", "admin")
		} else {
			m = m.WhereNot("source", "admin")
		}
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		d := dialect.ForDB(tenantrepo.DB())
		m = m.Where("("+d.Like("name")+" OR "+d.Like("phone")+")", keyword, keyword)
	}
	return m
}

// ListSignups 返回报名名单分页，按报名时间倒序。
func ListSignups(ctx context.Context, f SignupFilter) ([]model.EventSignup, int, error) {
	query := func() *gdb.Model { return signupQuery(ctx, f) }
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.EventSignup{}, 0, nil
	}
	var rows []model.EventSignup
	if err = query().OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.EventSignup{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.EventSignup{}
	}
	return rows, total, nil
}

// ListSignupsForExport 返回全部报名名单（不分页），筛选与排序同 ListSignups。
func ListSignupsForExport(ctx context.Context, f SignupFilter) ([]model.EventSignup, error) {
	var rows []model.EventSignup
	if err := signupQuery(ctx, f).OrderDesc("created_at").OrderDesc("id").Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.EventSignup{}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []model.EventSignup{}
	}
	return rows, nil
}

// ResumeOwned 判断简历是否属于该用户。
func ResumeOwned(ctx context.Context, userID, resumeID int64) (bool, error) {
	count, err := tenantrepo.Model(ctx, "resume").Unscoped().
		Where("id", resumeID).Where("user_id", userID).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UserBrief 是报名人账号摘要。
type UserBrief struct {
	ID       int64
	Nickname string
	Mobile   string
}

// UserBriefs 批量取用户摘要。
func UserBriefs(ctx context.Context, ids []int64) (map[int64]UserBrief, error) {
	result := map[int64]UserBrief{}
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := tenantrepo.Model(ctx, "user").Unscoped().
		Fields("id", "nickname", "mobile").WhereIn("id", ids).All()
	if err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, row := range rows {
		result[row["id"].Int64()] = UserBrief{
			ID:       row["id"].Int64(),
			Nickname: strings.TrimSpace(row["nickname"].String()),
			Mobile:   strings.TrimSpace(row["mobile"].String()),
		}
	}
	return result, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}
