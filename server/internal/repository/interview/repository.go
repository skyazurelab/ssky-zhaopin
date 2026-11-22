// Package interview 是面试域的唯一数据访问层。
//
// 所有租户表读写统一走 repository/tenant 的 Model/DB().Transaction；handler 与
// service 不得直接使用 g.DB()。职位、企业、简历与用户摘要只在本包内做只读
// 查询，属于与投递域同口径的跨域只读例外，禁止 import 其他域 repository。
package interview

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	tenantrepo "recruit/server/internal/repository/tenant"
)

const (
	table        = "interview"
	dbTimeLayout = "2006-01-02 15:04:05"
)

// ErrStateConflict 表示条件更新影响行数为 0，由 service 转换为 409。
var ErrStateConflict = errors.New("interview state conflict")

// Interview 对应 interview 表。时间保持库内 UTC 字符串形态。
type Interview struct {
	ID              int64  `orm:"id"               json:"id"`
	TenantID        int64  `orm:"tenant_id"        json:"tenant_id"`
	JobApplyID      int64  `orm:"job_apply_id"     json:"job_apply_id"`
	JobID           int64  `orm:"job_id"           json:"job_id"`
	CompanyID       int64  `orm:"company_id"       json:"company_id"`
	UserID          int64  `orm:"user_id"          json:"user_id"`
	Round           int    `orm:"round"            json:"round"`
	Type            string `orm:"type"             json:"type"`
	Status          string `orm:"status"           json:"status"`
	ScheduledAt     string `orm:"scheduled_at"     json:"scheduled_at"`
	Location        string `orm:"location"         json:"location"`
	MeetingURL      string `orm:"meeting_url"      json:"meeting_url"`
	ContactName     string `orm:"contact_name"     json:"contact_name"`
	ContactMobile   string `orm:"contact_mobile"   json:"contact_mobile"`
	Remark          string `orm:"remark"           json:"remark"`
	Feedback        string `orm:"feedback"         json:"feedback"`
	DurationMinutes int    `orm:"duration_minutes" json:"duration_minutes"`
	ConfirmedAt     string `orm:"confirmed_at"     json:"confirmed_at"`
	CanceledReason  string `orm:"canceled_reason"  json:"canceled_reason"`
	CreatedAt       string `orm:"created_at"       json:"created_at"`
	UpdatedAt       string `orm:"updated_at"       json:"updated_at"`
}

// Record 是 interview 加上展示字段后的读取结果。
type Record struct {
	Interview

	JobTitle     string
	JobStatus    string
	CompanyName  string
	CompanyShort string

	CandidateNickname string
	CandidateRealname string
	CandidateMobile   string
}

// NowString 返回当前 UTC 时间的库内格式。
func NowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

func scoped(ctx context.Context) *gdb.Model {
	return tenantrepo.Model(ctx, table).Unscoped()
}

func notFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func scanOne(model *gdb.Model) (*Interview, error) {
	var row Interview
	if err := model.Scan(&row); err != nil {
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

// ---------------------------------------------------------------------------
// 读取
// ---------------------------------------------------------------------------

// GetForUser 按 ID + user_id 读取，跨用户与跨租户统一返回 (nil, nil)。
func GetForUser(ctx context.Context, id, userID int64) (*Record, error) {
	row, err := scanOne(scoped(ctx).Where("id", id).Where("user_id", userID))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// GetForCompany 按 ID + company_id 读取，跨企业与跨租户统一返回 (nil, nil)。
func GetForCompany(ctx context.Context, id, companyID int64) (*Record, error) {
	row, err := scanOne(scoped(ctx).Where("id", id).Where("company_id", companyID))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// Get 按 ID 读取本租户面试，供后台等只读场景使用。
func Get(ctx context.Context, id int64) (*Record, error) {
	row, err := scanOne(scoped(ctx).Where("id", id))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// ListForUser 返回本人面试，按 scheduled_at ASC, id ASC。
func ListForUser(ctx context.Context, userID int64, status string, upcomingOnly bool, page, pageSize int) ([]Record, int, error) {
	base := scoped(ctx).Where("user_id", userID)
	if status != "" {
		base = base.Where("status", status)
	}
	if upcomingOnly {
		base = base.WhereIn("status", []string{"pending", "confirmed"}).
			Where("scheduled_at >= ?", NowString())
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("scheduled_at ASC, id ASC").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var interviews []Interview
	if err = rows.Structs(&interviews); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, interviews)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// CompanyFilter 是企业端面试列表条件。
type CompanyFilter struct {
	CompanyID     int64
	Status        string
	JobID         int64
	ScheduledFrom string
	ScheduledTo   string
	SortField     string
	SortDir       string
	Page          int
	PageSize      int
}

// ListForCompany 返回本企业面试列表，所有条件都限定 company_id。
func ListForCompany(ctx context.Context, f CompanyFilter) ([]Record, int, error) {
	base := companyBase(ctx, f)
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order(orderBy(f.SortField, f.SortDir)).Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var interviews []Interview
	if err = rows.Structs(&interviews); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, interviews)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// StatsForCompany 统计企业面试的四个可展示状态；调用方传入的 Status 会被忽略。
func StatsForCompany(ctx context.Context, f CompanyFilter) (map[string]int, error) {
	result := map[string]int{
		"pending": 0, "confirmed": 0, "completed": 0, "cancelled": 0,
	}
	rows, err := companyBase(ctx, f).
		Fields("status, COUNT(*) AS total").
		WhereIn("status", []string{"pending", "confirmed", "completed", "cancelled"}).
		Group("status").
		All()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row["status"].String()] = row["total"].Int()
	}
	return result, nil
}

func companyBase(ctx context.Context, f CompanyFilter) *gdb.Model {
	base := scoped(ctx).Where("company_id", f.CompanyID)
	if f.JobID > 0 {
		base = base.Where("job_id", f.JobID)
	}
	if f.ScheduledFrom != "" {
		base = base.Where("scheduled_at >= ?", f.ScheduledFrom)
	}
	if f.ScheduledTo != "" {
		base = base.Where("scheduled_at < ?", f.ScheduledTo)
	}
	return base
}

// AdminFilter 是租户后台面试列表条件。
type AdminFilter struct {
	CompanyID     int64
	Status        string
	ScheduledFrom string
	ScheduledTo   string
	Page          int
	PageSize      int
}

// ListForAdmin 返回后台面试列表，只按租户隔离，不返回评价正文。
func ListForAdmin(ctx context.Context, f AdminFilter) ([]Record, int, error) {
	base := scoped(ctx)
	if f.CompanyID > 0 {
		base = base.Where("company_id", f.CompanyID)
	}
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	if f.ScheduledFrom != "" {
		base = base.Where("scheduled_at >= ?", f.ScheduledFrom)
	}
	if f.ScheduledTo != "" {
		base = base.Where("scheduled_at < ?", f.ScheduledTo)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("scheduled_at ASC, id ASC").Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var interviews []Interview
	if err = rows.Structs(&interviews); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, interviews)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func orderBy(field, dir string) string {
	direction := "ASC"
	if strings.EqualFold(dir, "DESC") {
		direction = "DESC"
	}
	switch field {
	case "created_at":
		return "created_at " + direction + ", id " + direction
	default:
		return "scheduled_at " + direction + ", id " + direction
	}
}

// FindConflict 返回同企业内与 [start, end) 重叠的待确认/已确认面试。
// excludeID 用于改期时排除即将被取消的旧记录。
func FindConflict(ctx context.Context, companyID, excludeID int64, start, end time.Time) (*Interview, error) {
	model := scoped(ctx).
		Where("company_id", companyID).
		WhereIn("status", []string{"pending", "confirmed"})
	if excludeID > 0 {
		model = model.Where("id != ?", excludeID)
	}
	rows, err := model.All()
	if err != nil {
		return nil, err
	}
	var interviews []Interview
	if err = rows.Structs(&interviews); err != nil {
		return nil, err
	}
	for i := range interviews {
		item := interviews[i]
		itemStart, ok := parseDBTime(item.ScheduledAt)
		if !ok {
			continue
		}
		if item.DurationMinutes <= 0 {
			continue
		}
		itemEnd := itemStart.Add(time.Duration(item.DurationMinutes) * time.Minute)
		if itemStart.Before(end) && itemEnd.After(start) {
			result := item
			return &result, nil
		}
	}
	return nil, nil
}

// ExistsRound 判断同一投递下是否已有未结束（pending/confirmed）的同轮次面试。
func ExistsRound(ctx context.Context, jobApplyID int64, round int) (bool, error) {
	count, err := scoped(ctx).
		Where("job_apply_id", jobApplyID).
		Where("round", round).
		WhereIn("status", []string{"pending", "confirmed"}).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ---------------------------------------------------------------------------
// 展示字段装配
// ---------------------------------------------------------------------------

func decorate(ctx context.Context, row *Interview) (*Record, error) {
	records, err := decorateAll(ctx, []Interview{*row})
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return &records[0], nil
}

func decorateAll(ctx context.Context, interviews []Interview) ([]Record, error) {
	records := make([]Record, len(interviews))
	if len(interviews) == 0 {
		return records, nil
	}

	jobIDs := make([]int64, 0, len(interviews))
	companyIDs := make([]int64, 0, len(interviews))
	userIDs := make([]int64, 0, len(interviews))
	for _, item := range interviews {
		jobIDs = appendUnique(jobIDs, item.JobID)
		companyIDs = appendUnique(companyIDs, item.CompanyID)
		userIDs = appendUnique(userIDs, item.UserID)
	}

	jobs, err := loadJobs(ctx, jobIDs)
	if err != nil {
		return nil, err
	}
	companies, err := loadCompanies(ctx, companyIDs)
	if err != nil {
		return nil, err
	}
	resumes, err := loadResumes(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	users, err := loadUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	for i, item := range interviews {
		record := Record{Interview: item}
		if job, ok := jobs[item.JobID]; ok {
			record.JobTitle = job.Title
			record.JobStatus = job.Status
		}
		if company, ok := companies[item.CompanyID]; ok {
			record.CompanyName = company.Name
			record.CompanyShort = company.ShortName
		}
		if resume, ok := resumes[item.UserID]; ok {
			record.CandidateRealname = resume.Name
			record.CandidateMobile = resume.Mobile
		}
		if user, ok := users[item.UserID]; ok {
			record.CandidateNickname = user.Nickname
		}
		records[i] = record
	}
	return records, nil
}

type jobBrief struct {
	ID     int64  `orm:"id"`
	Title  string `orm:"title"`
	Status string `orm:"status"`
}

func loadJobs(ctx context.Context, ids []int64) (map[int64]jobBrief, error) {
	result := make(map[int64]jobBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []jobBrief
	if err := tenantrepo.Model(ctx, "job").Unscoped().
		Fields("id, title, status").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

type companyBrief struct {
	ID        int64  `orm:"id"`
	Name      string `orm:"name"`
	ShortName string `orm:"short_name"`
}

func loadCompanies(ctx context.Context, ids []int64) (map[int64]companyBrief, error) {
	result := make(map[int64]companyBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []companyBrief
	if err := tenantrepo.Model(ctx, "company").Unscoped().
		Fields("id, name, short_name").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

type resumeBrief struct {
	ID        int64  `orm:"id"`
	UserID    int64  `orm:"user_id"`
	Name      string `orm:"name"`
	Mobile    string `orm:"mobile"`
	IsDefault int    `orm:"is_default"`
}

// loadResumes 按用户加载候选人简历摘要，优先默认简历。
func loadResumes(ctx context.Context, userIDs []int64) (map[int64]resumeBrief, error) {
	result := make(map[int64]resumeBrief, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	var rows []resumeBrief
	if err := tenantrepo.Model(ctx, "resume").Unscoped().
		Fields("id, user_id, name, mobile, is_default").
		WhereIn("user_id", userIDs).
		Order("is_default DESC, id DESC").Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if _, exists := result[row.UserID]; exists {
			continue
		}
		result[row.UserID] = row
	}
	return result, nil
}

type userBrief struct {
	ID       int64  `orm:"id"`
	Nickname string `orm:"nickname"`
}

func loadUsers(ctx context.Context, ids []int64) (map[int64]userBrief, error) {
	result := make(map[int64]userBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []userBrief
	if err := tenantrepo.Model(ctx, "user").Unscoped().
		Fields("id, nickname").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func appendUnique(values []int64, value int64) []int64 {
	if value <= 0 {
		return values
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func parseDBTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	if parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC); err == nil {
		return parsed, true
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, true
	}
	return time.Time{}, false
}

// ---------------------------------------------------------------------------
// 写入
// ---------------------------------------------------------------------------

// Create 插入一条面试记录。创建面试与推进投递跨模块，无法共享同一事务，
// service 在 MarkInterviewing 失败时调用 Delete 做补偿删除。
func Create(ctx context.Context, data g.Map) (int64, error) {
	return tenantrepo.Model(ctx, table).Unscoped().Data(data).InsertAndGetId()
}

// Delete 删除刚插入的面试记录，用于跨模块调用失败后的补偿回滚。
func Delete(ctx context.Context, id int64) error {
	_, err := tenantrepo.Model(ctx, table).Unscoped().Where("id", id).Delete()
	return err
}

// Confirm 条件推进 pending -> confirmed；影响行数为 0 返回 ErrStateConflict。
func Confirm(ctx context.Context, id, userID int64, now string) error {
	result, err := tenantrepo.Model(ctx, table).Unscoped().
		Data(g.Map{"status": "confirmed", "confirmed_at": now, "updated_at": now}).
		Where("id", id).
		Where("user_id", userID).
		Where("status", "pending").
		Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrStateConflict
	}
	return nil
}

// CancelForUser 按 user_id 条件取消 pending/confirmed 面试。
func CancelForUser(ctx context.Context, id, userID int64, reason, now string) error {
	return cancel(ctx, id, "user_id", userID, reason, now)
}

// CancelForCompany 按 company_id 条件取消 pending/confirmed 面试。
func CancelForCompany(ctx context.Context, id, companyID int64, reason, now string) error {
	return cancel(ctx, id, "company_id", companyID, reason, now)
}

func cancel(ctx context.Context, id int64, ownerColumn string, ownerID int64, reason, now string) error {
	result, err := tenantrepo.Model(ctx, table).Unscoped().
		Data(g.Map{"status": "cancelled", "canceled_reason": reason, "updated_at": now}).
		Where("id", id).
		Where(ownerColumn, ownerID).
		WhereIn("status", []string{"pending", "confirmed"}).
		Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrStateConflict
	}
	return nil
}

// Complete 条件推进 confirmed -> completed 并写入评价。
func Complete(ctx context.Context, id, companyID int64, feedback, now string) error {
	result, err := tenantrepo.Model(ctx, table).Unscoped().
		Data(g.Map{"status": "completed", "feedback": feedback, "updated_at": now}).
		Where("id", id).
		Where("company_id", companyID).
		Where("status", "confirmed").
		Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrStateConflict
	}
	return nil
}

// Reschedule 在同一事务内取消旧记录并插入新记录，返回新记录 ID。
func Reschedule(ctx context.Context, id, companyID int64, data g.Map, now string) (int64, error) {
	var newID int64
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{"status": "cancelled", "canceled_reason": "rescheduled", "updated_at": now}).
			Where("id", id).
			Where("company_id", companyID).
			WhereIn("status", []string{"pending", "confirmed"}).
			Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrStateConflict
		}
		newID, err = tenantrepo.Model(ctx, table).TX(tx).Data(data).InsertAndGetId()
		return err
	})
	if err != nil {
		return 0, err
	}
	return newID, nil
}

// MarkNoShow 按方言把已超时（scheduled_at + duration_minutes + 2h）的
// pending/confirmed 面试置为 no_show，返回影响行数。重复调用第二次为 0 行。
func MarkNoShow(ctx context.Context, now string) (int64, error) {
	model := tenantrepo.Model(ctx, table).Unscoped().
		Data(g.Map{"status": "no_show", "updated_at": now}).
		WhereIn("status", []string{"pending", "confirmed"})
	driver := ""
	if config := tenantrepo.DB().GetConfig(); config != nil {
		driver = strings.ToLower(strings.TrimSpace(config.Type))
	}
	if driver == "mysql" {
		model = model.Where("DATE_ADD(scheduled_at, INTERVAL duration_minutes + 120 MINUTE) <= ?", now)
	} else {
		model = model.Where("datetime(scheduled_at, '+' || (duration_minutes + 120) || ' minutes') <= ?", now)
	}
	result, err := model.Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
