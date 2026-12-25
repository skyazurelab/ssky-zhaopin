// Package application 是投递域的唯一数据访问层。
//
// 所有租户表读写统一走 repository/tenant 的 Model/DB().Transaction，事务内的
// job_apply 状态迁移与 job_apply_log 写入必须同生共死；handler 与 service 不得
// 直接使用 g.DB()。
//
// 展示字段（职位标题/状态、企业名称、简历与候选人摘要）在本包内做只读查询，
// 属于跨域只读例外；M3 收敛为 jobpost 批量摘要接口，届时删除这些查询。
package application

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
	tenantctx "recruit/server/internal/tenant"
)

const (
	table        = "job_apply"
	logTable     = "job_apply_log"
	dbTimeLayout = "2006-01-02 15:04:05"
)

// ErrDuplicate 表示唯一键冲突，由 service 转换为 409。
var ErrDuplicate = errors.New("duplicate application")

// ErrStateConflict 表示条件更新影响行数为 0，由 service 转换为 409。
var ErrStateConflict = errors.New("application state conflict")

// Apply 对应 job_apply 表。时间保持库内 UTC 字符串形态。
type Apply struct {
	ID            int64  `orm:"id"             json:"id"`
	TenantID      int64  `orm:"tenant_id"      json:"tenant_id"`
	JobID         int64  `orm:"job_id"         json:"job_id"`
	CompanyID     int64  `orm:"company_id"     json:"company_id"`
	UserID        int64  `orm:"user_id"        json:"user_id"`
	ResumeID      int64  `orm:"resume_id"      json:"resume_id"`
	Source        string `orm:"source"         json:"source"`
	Status        string `orm:"status"         json:"status"`
	LastActionAt  string `orm:"last_action_at" json:"last_action_at"`
	CompanyRemark string `orm:"company_remark" json:"company_remark"`
	UserRemark    string `orm:"user_remark"    json:"user_remark"`
	CreatedAt     string `orm:"created_at"     json:"created_at"`
	UpdatedAt     string `orm:"updated_at"     json:"updated_at"`
}

// Log 对应 job_apply_log 表。
type Log struct {
	ID           int64  `orm:"id"            json:"id"`
	TenantID     int64  `orm:"tenant_id"     json:"tenant_id"`
	JobApplyID   int64  `orm:"job_apply_id"  json:"job_apply_id"`
	FromStatus   string `orm:"from_status"   json:"from_status"`
	ToStatus     string `orm:"to_status"     json:"to_status"`
	OperatorType string `orm:"operator_type" json:"operator_type"`
	OperatorID   int64  `orm:"operator_id"   json:"operator_id"`
	Remark       string `orm:"remark"        json:"remark"`
	CreatedAt    string `orm:"created_at"    json:"created_at"`
	UpdatedAt    string `orm:"updated_at"    json:"updated_at"`
}

// Record 是 job_apply 加上展示字段后的读取结果。
type Record struct {
	Apply

	JobTitle     string
	JobStatus    string
	CompanyName  string
	CompanyShort string

	ResumeTitle          string
	ResumeName           string
	ResumeGender         string
	ResumeBirthDate      string
	ResumeEducationLevel string
	ResumeWorkYears      int64
	ResumeMobile         string

	UserNickname string
	UserAvatar   string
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

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique") || strings.Contains(message, "duplicate")
}

// ---------------------------------------------------------------------------
// 读取
// ---------------------------------------------------------------------------

func scanOne(model *gdb.Model) (*Apply, error) {
	var row Apply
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

// GetStatusForCompany 只读取状态，不做 job/company/resume/user 装饰联查；
// 供跨域状态推进判断使用。跨企业或跨租户返回 found=false。
func GetStatusForCompany(ctx context.Context, id, companyID int64) (string, bool, error) {
	var row struct {
		ID     int64  `orm:"id"`
		Status string `orm:"status"`
	}
	err := scoped(ctx).
		Fields("id", "status").
		Where("id", id).
		Where("company_id", companyID).
		Scan(&row)
	if err != nil {
		if notFound(err) {
			return "", false, nil
		}
		return "", false, err
	}
	if row.ID == 0 {
		return "", false, nil
	}
	return row.Status, true, nil
}

// Get 按 ID 读取本租户投递，供租户后台使用。
func Get(ctx context.Context, id int64) (*Record, error) {
	row, err := scanOne(scoped(ctx).Where("id", id))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// ExistsByJobUser 判断同一租户下用户是否已投递过该职位（含 withdrawn）。
func ExistsByJobUser(ctx context.Context, jobID, userID int64) (bool, error) {
	count, err := scoped(ctx).Where("job_id", jobID).Where("user_id", userID).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// LatestStatusByJobUser 返回用户对该职位最近一次投递的状态。
// 同一用户可能存在撤投后重新投递的多条记录，取 created_at DESC, id DESC 的首条。
func LatestStatusByJobUser(ctx context.Context, jobID, userID int64) (string, bool, error) {
	var row struct {
		ID     int64  `orm:"id"`
		Status string `orm:"status"`
	}
	err := scoped(ctx).
		Fields("id", "status").
		Where("job_id", jobID).
		Where("user_id", userID).
		Order("created_at DESC, id DESC").
		Limit(1).
		Scan(&row)
	if err != nil {
		if notFound(err) {
			return "", false, nil
		}
		return "", false, err
	}
	if row.ID == 0 {
		return "", false, nil
	}
	return row.Status, true, nil
}

// ListMine 返回本人投递，按 created_at DESC, id DESC。
func ListMine(ctx context.Context, userID int64, status string, page, pageSize int) ([]Record, int, error) {
	base := scoped(ctx).Where("user_id", userID)
	if status != "" {
		base = base.Where("status", status)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("created_at DESC, id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var applies []Apply
	if err = rows.Structs(&applies); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, applies)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// CompanyFilter 是企业端投递列表条件。
type CompanyFilter struct {
	CompanyID   int64
	Status      string
	JobID       int64
	Keyword     string
	UnreadOnly  bool
	AppliedFrom string
	AppliedTo   string
	SortField   string
	SortDir     string
	Page        int
	PageSize    int
}

// ListForCompany 返回本企业投递列表。所有条件都限定 company_id。
func ListForCompany(ctx context.Context, f CompanyFilter) ([]Record, int, error) {
	base := scoped(ctx).Where("company_id", f.CompanyID)
	if f.JobID > 0 {
		base = base.Where("job_id", f.JobID)
	}
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	if f.UnreadOnly {
		base = base.Where("status", "submitted")
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		d := dialect.ForDB(tenantrepo.DB())
		base = base.Where(
			d.Quote("user_id")+" IN (SELECT "+d.Quote("user_id")+" FROM "+d.Quote("resume")+" WHERE "+d.Quote("tenant_id")+" = ? AND ("+d.Like("name")+" OR "+d.Like("mobile")+"))",
			tenantctx.ID(ctx), like, like,
		)
	}
	if f.AppliedFrom != "" {
		base = base.WhereGTE("created_at", f.AppliedFrom)
	}
	if f.AppliedTo != "" {
		base = base.WhereLT("created_at", f.AppliedTo)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order(orderBy(dialect.ForDB(tenantrepo.DB()), f.SortField, f.SortDir)).Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var applies []Apply
	if err = rows.Structs(&applies); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, applies)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// AdminFilter 是租户后台投递列表条件。
type AdminFilter struct {
	CompanyID int64
	JobID     int64
	Status    string
	Keyword   string
	Page      int
	PageSize  int
}

// ListForAdmin 返回后台投递列表，只按租户隔离。
func ListForAdmin(ctx context.Context, f AdminFilter) ([]Record, int, error) {
	base := scoped(ctx)
	if f.CompanyID > 0 {
		base = base.Where("company_id", f.CompanyID)
	}
	if f.JobID > 0 {
		base = base.Where("job_id", f.JobID)
	}
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		tenantID := tenantctx.ID(ctx)
		d := dialect.ForDB(tenantrepo.DB())
		q := d.Quote
		base = base.Where(
			"("+q("job_id")+" IN (SELECT "+q("id")+" FROM "+q("job")+" WHERE "+q("tenant_id")+" = ? AND "+d.Like("title")+") "+
				"OR "+q("company_id")+" IN (SELECT "+q("id")+" FROM "+q("company")+" WHERE "+q("tenant_id")+" = ? AND ("+d.Like("name")+" OR "+d.Like("short_name")+")) "+
				"OR "+q("user_id")+" IN (SELECT "+q("id")+" FROM "+q("user")+" WHERE "+q("tenant_id")+" = ? AND "+d.Like("nickname")+"))",
			tenantID, like, tenantID, like, like, tenantID, like,
		)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("created_at DESC, id DESC").Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var applies []Apply
	if err = rows.Structs(&applies); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, applies)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func orderBy(d dialect.Dialect, field, dir string) string {
	direction := "DESC"
	if strings.EqualFold(dir, "ASC") {
		direction = "ASC"
	}
	switch field {
	case "last_action_at":
		return d.Quote("last_action_at") + " " + direction + ", " + d.Quote("id") + " " + direction
	default:
		return d.Quote("created_at") + " " + direction + ", " + d.Quote("id") + " " + direction
	}
}

// StatsForCompany 按 company_id 聚合六个可展示状态计数，不含 withdrawn。
func StatsForCompany(ctx context.Context, companyID int64) (map[string]int, error) {
	result := map[string]int{
		"submitted": 0, "viewed": 0, "communicating": 0,
		"interviewing": 0, "offered": 0, "rejected": 0,
	}
	d := dialect.ForDB(tenantrepo.DB())
	rows, err := scoped(ctx).
		Fields("status", "COUNT(*) AS "+d.Quote("total")).
		Where("company_id", companyID).
		WhereIn("status", []string{"submitted", "viewed", "communicating", "interviewing", "offered", "rejected"}).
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

// Logs 返回投递时间线，按 created_at ASC, id ASC。
func Logs(ctx context.Context, applyID int64) ([]Log, error) {
	rows, err := tenantrepo.Model(ctx, logTable).Unscoped().
		Where("job_apply_id", applyID).
		Order("created_at ASC, id ASC").
		All()
	if err != nil {
		return nil, err
	}
	var result []Log
	if err = rows.Structs(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// 展示字段装配
// ---------------------------------------------------------------------------

func decorate(ctx context.Context, row *Apply) (*Record, error) {
	records, err := decorateAll(ctx, []Apply{*row})
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return &records[0], nil
}

func decorateAll(ctx context.Context, applies []Apply) ([]Record, error) {
	records := make([]Record, len(applies))
	if len(applies) == 0 {
		return records, nil
	}

	jobIDs := make([]int64, 0, len(applies))
	companyIDs := make([]int64, 0, len(applies))
	resumeIDs := make([]int64, 0, len(applies))
	userIDs := make([]int64, 0, len(applies))
	for _, item := range applies {
		jobIDs = appendUnique(jobIDs, item.JobID)
		companyIDs = appendUnique(companyIDs, item.CompanyID)
		resumeIDs = appendUnique(resumeIDs, item.ResumeID)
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
	resumes, err := loadResumes(ctx, resumeIDs)
	if err != nil {
		return nil, err
	}
	users, err := loadUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	for i, item := range applies {
		record := Record{Apply: item}
		if job, ok := jobs[item.JobID]; ok {
			record.JobTitle = job.Title
			record.JobStatus = job.Status
		}
		if company, ok := companies[item.CompanyID]; ok {
			record.CompanyName = company.Name
			record.CompanyShort = company.ShortName
		}
		if resume, ok := resumes[item.ResumeID]; ok {
			record.ResumeTitle = resume.Title
			record.ResumeName = resume.Name
			record.ResumeGender = resume.Gender
			record.ResumeBirthDate = resume.BirthDate
			record.ResumeEducationLevel = resume.EducationLevel
			record.ResumeWorkYears = resume.WorkYears
			record.ResumeMobile = resume.Mobile
		}
		if user, ok := users[item.UserID]; ok {
			record.UserNickname = user.Nickname
			record.UserAvatar = user.Avatar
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
		Fields("id", "title", "status").WhereIn("id", ids).Scan(&rows); err != nil {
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
		Fields("id", "name", "short_name").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

type resumeBrief struct {
	ID             int64  `orm:"id"`
	UserID         int64  `orm:"user_id"`
	Title          string `orm:"title"`
	Name           string `orm:"name"`
	Gender         string `orm:"gender"`
	BirthDate      string `orm:"birth_date"`
	EducationLevel string `orm:"education_level"`
	WorkYears      int64  `orm:"work_years"`
	Mobile         string `orm:"mobile"`
}

func loadResumes(ctx context.Context, ids []int64) (map[int64]resumeBrief, error) {
	result := make(map[int64]resumeBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []resumeBrief
	if err := tenantrepo.Model(ctx, "resume").Unscoped().
		Fields("id", "user_id", "title", "name", "gender", "birth_date", "education_level", "work_years", "mobile").
		WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

type userBrief struct {
	ID       int64  `orm:"id"`
	Nickname string `orm:"nickname"`
	Avatar   string `orm:"avatar"`
}

func loadUsers(ctx context.Context, ids []int64) (map[int64]userBrief, error) {
	result := make(map[int64]userBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []userBrief
	if err := tenantrepo.Model(ctx, "user").Unscoped().
		Fields("id", "nickname", "avatar").WhereIn("id", ids).Scan(&rows); err != nil {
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

// ---------------------------------------------------------------------------
// 写入
// ---------------------------------------------------------------------------

// CreateWithLog 在同一事务内插入投递与首条状态日志。
func CreateWithLog(ctx context.Context, data g.Map, logData g.Map) (int64, error) {
	var id int64
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		newID, err := tenantrepo.Model(ctx, table).TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		id = newID
		logData["job_apply_id"] = id
		_, err = tenantrepo.Model(ctx, logTable).TX(tx).Data(logData).Insert()
		return err
	})
	if err != nil {
		if isDuplicate(err) {
			return 0, ErrDuplicate
		}
		return 0, err
	}
	return id, nil
}

// MarkViewed 条件推进 submitted -> viewed，并在真正推进时写一条日志。
//
// 影响行数为 0 表示已被并发推进，直接返回 nil：不写日志、不改时间、不报错。
func MarkViewed(ctx context.Context, id, companyID, operatorID int64, now string) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{"status": "viewed", "last_action_at": now, "updated_at": now}).
			Where("id", id).
			Where("company_id", companyID).
			Where("status", "submitted").
			Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}
		return insertLog(ctx, tx, id, "submitted", "viewed", "company", operatorID, "已查看", now)
	})
}

// Transition 条件推进企业端状态，影响行数为 0 返回 ErrStateConflict。
func Transition(ctx context.Context, id, companyID int64, from, to, remark string, operatorID int64, now string) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{
				"status":         to,
				"company_remark": remark,
				"last_action_at": now,
				"updated_at":     now,
			}).
			Where("id", id).
			Where("company_id", companyID).
			Where("status", from).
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
		return insertLog(ctx, tx, id, from, to, "company", operatorID, remark, now)
	})
}

// Withdraw 条件撤回本人投递，影响行数为 0 返回 ErrStateConflict。
func Withdraw(ctx context.Context, id, userID int64, from, reason, now string) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{"status": "withdrawn", "last_action_at": now, "updated_at": now}).
			Where("id", id).
			Where("user_id", userID).
			Where("status", from).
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
		return insertLog(ctx, tx, id, from, "withdrawn", "user", userID, reason, now)
	})
}

// AdvanceToCommunicating 条件推进 submitted/viewed -> communicating，并在真正
// 推进时写一条日志。只改状态与时间，不清空企业备注。影响行数为 0 返回
// ErrStateConflict，由 service 按幂等语义处理。
func AdvanceToCommunicating(ctx context.Context, id, companyID int64, from, now string) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{
				"status":         "communicating",
				"last_action_at": now,
				"updated_at":     now,
			}).
			Where("id", id).
			Where("company_id", companyID).
			Where("status", from).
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
		return insertLog(ctx, tx, id, from, "communicating", "company", 0, "发起沟通", now)
	})
}

func insertLog(ctx context.Context, tx gdb.TX, applyID int64, from, to, operatorType string, operatorID int64, remark, now string) error {
	_, err := tenantrepo.Model(ctx, logTable).TX(tx).Data(g.Map{
		"job_apply_id":  applyID,
		"from_status":   from,
		"to_status":     to,
		"operator_type": operatorType,
		"operator_id":   operatorID,
		"remark":        remark,
		"created_at":    now,
		"updated_at":    now,
	}).Insert()
	return err
}
