// Package resume 是简历域的唯一数据访问层。
//
// 所有租户表读写统一走 repository/tenant 的 Model/Create/Update/Delete，事务也
// 通过 tenantrepo.DB().Transaction + Model.TX 保持同样的租户作用域；handler 与
// service 不得直接使用 g.DB()。
package resume

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	quotarepo "recruit/server/internal/repository/quota"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const (
	table        = "resume"
	dbTimeLayout = "2006-01-02 15:04:05"
)

// ErrNotFound 表示事务内目标行已不存在，由 service 转换为 404。
var ErrNotFound = errors.New("resume not found")

// Resume 对应 resume 表。时间保持库内 UTC 字符串形态。
type Resume struct {
	ID                  int64  `orm:"id"                     json:"id"`
	TenantID            int64  `orm:"tenant_id"              json:"tenant_id"`
	UserID              int64  `orm:"user_id"                json:"user_id"`
	Title               string `orm:"title"                  json:"title"`
	Name                string `orm:"name"                   json:"name"`
	Gender              string `orm:"gender"                 json:"gender"`
	BirthDate           string `orm:"birth_date"             json:"birth_date"`
	Mobile              string `orm:"mobile"                 json:"mobile"`
	Email               string `orm:"email"                  json:"email"`
	EducationLevel      string `orm:"education_level"        json:"education_level"`
	WorkYears           int64  `orm:"work_years"             json:"work_years"`
	CurrentCityCode     string `orm:"current_city_code"      json:"current_city_code"`
	JobStatus           string `orm:"job_status"             json:"job_status"`
	SelfIntro           string `orm:"self_intro"             json:"self_intro"`
	ExpectCityCode      string `orm:"expect_city_code"       json:"expect_city_code"`
	ExpectCategoryID    int64  `orm:"expect_category_id"     json:"expect_category_id"`
	ExpectSalaryMinCent int64  `orm:"expect_salary_min_cent" json:"expect_salary_min_cent"`
	ExpectSalaryMaxCent int64  `orm:"expect_salary_max_cent" json:"expect_salary_max_cent"`
	IsDefault           int64  `orm:"is_default"             json:"is_default"`
	Status              string `orm:"status"                 json:"status"`
	IsPublic            int64  `orm:"is_public"              json:"is_public"`
	TopExpireAt         string `orm:"top_expire_at"          json:"top_expire_at"`
	TopUpdatedAt        string `orm:"top_updated_at"         json:"top_updated_at"`
	CreatedAt           string `orm:"created_at"             json:"created_at"`
	UpdatedAt           string `orm:"updated_at"             json:"updated_at"`
}

// Education 对应 resume_education 表。
type Education struct {
	ID         int64  `orm:"id"          json:"id"`
	TenantID   int64  `orm:"tenant_id"   json:"tenant_id"`
	ResumeID   int64  `orm:"resume_id"   json:"resume_id"`
	School     string `orm:"school"      json:"school"`
	Major      string `orm:"major"       json:"major"`
	Degree     string `orm:"degree"      json:"degree"`
	StartOn    string `orm:"start_on"    json:"start_on"`
	EndOn      string `orm:"end_on"      json:"end_on"`
	Experience string `orm:"experience"  json:"experience"`
	IsFullTime int64  `orm:"is_full_time" json:"is_full_time"`
	CreatedAt  string `orm:"created_at"  json:"created_at"`
	UpdatedAt  string `orm:"updated_at"  json:"updated_at"`
}

// Work 对应 resume_work 表。
type Work struct {
	ID          int64  `orm:"id"           json:"id"`
	TenantID    int64  `orm:"tenant_id"    json:"tenant_id"`
	ResumeID    int64  `orm:"resume_id"    json:"resume_id"`
	CompanyName string `orm:"company_name" json:"company_name"`
	Position    string `orm:"position"     json:"position"`
	StartOn     string `orm:"start_on"     json:"start_on"`
	EndOn       string `orm:"end_on"       json:"end_on"`
	Description string `orm:"description"  json:"description"`
	IsCurrent   int64  `orm:"is_current"   json:"is_current"`
	CreatedAt   string `orm:"created_at"   json:"created_at"`
	UpdatedAt   string `orm:"updated_at"   json:"updated_at"`
}

// Project 对应 resume_project 表。
type Project struct {
	ID          int64  `orm:"id"          json:"id"`
	TenantID    int64  `orm:"tenant_id"   json:"tenant_id"`
	ResumeID    int64  `orm:"resume_id"   json:"resume_id"`
	Name        string `orm:"name"        json:"name"`
	Role        string `orm:"role"        json:"role"`
	StartOn     string `orm:"start_on"    json:"start_on"`
	EndOn       string `orm:"end_on"      json:"end_on"`
	Description string `orm:"description" json:"description"`
	LinkURL     string `orm:"link_url"    json:"link_url"`
	CreatedAt   string `orm:"created_at"  json:"created_at"`
	UpdatedAt   string `orm:"updated_at"  json:"updated_at"`
}

// Attachment 对应 resume_attachment 表。
type Attachment struct {
	ID        int64  `orm:"id"         json:"id"`
	TenantID  int64  `orm:"tenant_id"  json:"tenant_id"`
	ResumeID  int64  `orm:"resume_id"  json:"resume_id"`
	URL       string `orm:"url"        json:"url"`
	Name      string `orm:"name"       json:"name"`
	Size      int64  `orm:"size"       json:"size"`
	Status    string `orm:"status"     json:"status"`
	FileID    int64  `orm:"file_id"    json:"file_id"`
	CreatedAt string `orm:"created_at" json:"created_at"`
	UpdatedAt string `orm:"updated_at" json:"updated_at"`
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

// Get 按 ID 读取本租户简历；查无此行返回 (nil, nil)。
func Get(ctx context.Context, id int64) (*Resume, error) {
	var row Resume
	if err := scoped(ctx).Where("id", id).Scan(&row); err != nil {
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
func GetForUser(ctx context.Context, id, userID int64) (*Resume, error) {
	var row Resume
	if err := scoped(ctx).Where("id", id).Where("user_id", userID).Scan(&row); err != nil {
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

// GetTalent 读取人才库可见简历：公开、active 且账号未被封禁。
func GetTalent(ctx context.Context, id int64) (*Resume, error) {
	var row Resume
	if err := activeAccountOnly(ctx, scoped(ctx)).
		Where("id", id).
		Where("is_public", 1).
		Where("status", "active").
		Scan(&row); err != nil {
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

// CountByUser 统计当前用户的简历数量，用于 10 份上限与首份默认判断。
func CountByUser(ctx context.Context, userID int64) (int, error) {
	count, err := scoped(ctx).Where("user_id", userID).Count()
	if err != nil {
		return 0, err
	}
	return count, nil
}

// ListByUser 返回本人简历列表。默认简历优先，其次置顶有效期与更新时间。
func ListByUser(ctx context.Context, userID int64, keyword string, page, pageSize int) ([]Resume, int, error) {
	base := scoped(ctx).Where("user_id", userID)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		d := dialect.ForDB(tenantrepo.DB())
		like := "%" + keyword + "%"
		base = base.Where(d.Like("title")+" OR "+d.Like("name"), like, like)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	now := NowString()
	d := dialect.ForDB(tenantrepo.DB())
	rows, err := base.
		Order(d.Quote("is_default")+" DESC, CASE WHEN "+d.Quote("top_expire_at")+" IS NOT NULL AND "+d.Quote("top_expire_at")+" > '"+now+"' THEN 1 ELSE 0 END DESC, "+d.Quote("updated_at")+" DESC").
		Page(page, pageSize).
		All()
	if err != nil {
		return nil, 0, err
	}
	var result []Resume
	if err = rows.Structs(&result); err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// AdminFilter 是后台简历列表条件。
type AdminFilter struct {
	Keyword  string
	Status   string
	IsPublic *bool
	Page     int
	PageSize int
}

// ListForAdmin 返回后台简历列表，可看到 blocked。
func ListForAdmin(ctx context.Context, f AdminFilter) ([]Resume, int, error) {
	base := scoped(ctx)
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		d := dialect.ForDB(tenantrepo.DB())
		like := "%" + keyword + "%"
		base = base.Where(d.Like("name")+" OR "+d.Like("mobile")+" OR "+d.Like("title"), like, like, like)
	}
	if f.Status != "" {
		base = base.Where("status", f.Status)
	}
	if f.IsPublic != nil {
		value := 0
		if *f.IsPublic {
			value = 1
		}
		base = base.Where("is_public", value)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("updated_at DESC").Page(f.Page, f.PageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var result []Resume
	if err = rows.Structs(&result); err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// TalentFilter 是人才库检索条件。
type TalentFilter struct {
	Keyword        string
	CityCode       string
	EducationLevel string
	WorkYearsMin   float64
	Gender         string
	JobStatus      string
	Sort           string
	Page           int
	PageSize       int
}

var educationRank = map[string]int{
	"none":        0,
	"high_school": 1,
	"associate":   2,
	"bachelor":    3,
	"master":      4,
	"doctor":      5,
}

// ListTalents 返回人才库列表：只命中 is_public=1、status='active' 且账号未被封禁的简历。
func ListTalents(ctx context.Context, f TalentFilter) ([]Resume, int, error) {
	base := activeAccountOnly(ctx, scoped(ctx)).Where("is_public", 1).Where("status", "active")
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		d := dialect.ForDB(tenantrepo.DB())
		like := "%" + keyword + "%"
		base = base.Where(d.Like("title")+" OR "+d.Like("name")+" OR "+d.Like("self_intro"), like, like, like)
	}
	if f.CityCode != "" {
		d := dialect.ForDB(tenantrepo.DB())
		base = base.Where("("+d.Quote("current_city_code")+" = ? OR "+d.Quote("expect_city_code")+" = ?)", f.CityCode, f.CityCode)
	}
	if f.EducationLevel != "" {
		if rank, ok := educationRank[f.EducationLevel]; ok {
			levels := make([]string, 0, len(educationRank))
			for name, value := range educationRank {
				if value >= rank {
					levels = append(levels, name)
				}
			}
			base = base.WhereIn("education_level", levels)
		} else {
			base = base.Where("education_level", f.EducationLevel)
		}
	}
	if f.WorkYearsMin > 0 {
		base = base.WhereGTE("work_years", f.WorkYearsMin)
	}
	if f.Gender != "" {
		base = base.Where("gender", f.Gender)
	}
	if f.JobStatus != "" {
		base = base.Where("job_status", f.JobStatus)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	now := NowString()
	rows, err := base.
		Order(talentOrderClause(f.Sort, now)).
		Page(f.Page, f.PageSize).
		All()
	if err != nil {
		return nil, 0, err
	}
	var result []Resume
	if err = rows.Structs(&result); err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// activeAccountOnly 追加账号状态条件，把被封禁求职者的简历挡在企业侧人才库之外。
// is_public 是求职者自己的开关，封禁是后台在账号维度执行的，两者必须同时满足。
// 没有租户上下文时 scoped 已经查不到任何行，这里直接返回，便于单元测试复用。
func activeAccountOnly(ctx context.Context, m *gdb.Model) *gdb.Model {
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return m
	}
	// user 在 PostgreSQL 是保留字，标识符引号必须按方言生成（MySQL `user`、PG "user"）。
	d := dialect.ForDB(tenantrepo.DB())
	q := d.Quote
	return m.Where(q("user_id")+" NOT IN (SELECT "+q("id")+" FROM "+q("user")+" WHERE "+q("tenant_id")+" = ? AND "+q("status")+" <> ?)", tenantID, "active")
}

// talentOrderClause 把契约 sort 参数限制在白名单内，杜绝 SQL 注入。
func talentOrderClause(sort, now string) string {
	d := dialect.ForDB(tenantrepo.DB())
	q := d.Quote
	fallback := "CASE WHEN " + q("top_expire_at") + " IS NOT NULL AND " + q("top_expire_at") + " > '" + now + "' THEN 1 ELSE 0 END DESC, " + q("updated_at") + " DESC"
	if strings.TrimSpace(sort) == "" {
		return fallback
	}
	allowed := map[string]string{
		"id":         q("id"),
		"updated_at": q("updated_at"),
		"work_years": q("work_years"),
		"education_level": "CASE " + q("education_level") + " " +
			"WHEN 'doctor' THEN 5 WHEN 'master' THEN 4 WHEN 'bachelor' THEN 3 " +
			"WHEN 'associate' THEN 2 WHEN 'high_school' THEN 1 ELSE 0 END",
	}
	var parts []string
	for _, item := range strings.Split(sort, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		direction := "ASC"
		field := item
		if strings.HasPrefix(item, "-") {
			direction = "DESC"
			field = item[1:]
		}
		column, ok := allowed[field]
		if !ok {
			continue
		}
		parts = append(parts, column+" "+direction)
	}
	if len(parts) == 0 {
		return fallback
	}
	return strings.Join(parts, ", ")
}

// ViewResult 描述一次简历查看的计费结果。
type ViewResult struct {
	Created   bool
	Managed   bool
	Remaining *int
}

var errViewRace = errors.New("resume view race")

// RecordView 记录企业查看简历。只有首次查看才占用简历查看额度；
// 唯一键冲突视为已查看，不重复扣减。
func RecordView(ctx context.Context, companyID, companyUserID, resumeID int64) (ViewResult, error) {
	var result ViewResult
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		existing, err := tenantrepo.Model(ctx, "company_resume_view").TX(tx).
			Where("company_id", companyID).
			Where("resume_id", resumeID).
			Count()
		if err != nil {
			return err
		}
		if existing > 0 {
			return nil
		}
		decision, err := quotarepo.ConsumeTX(ctx, tx, companyID, quotarepo.ResumeView)
		if err != nil {
			return err
		}
		if decision.Managed && !decision.Allowed {
			return quotarepo.ErrExhausted
		}
		now := NowString()
		_, err = tenantrepo.Model(ctx, "company_resume_view").TX(tx).Data(g.Map{
			"tenant_id":       tenantctx.ID(ctx),
			"company_id":      companyID,
			"company_user_id": companyUserID,
			"resume_id":       resumeID,
			"created_at":      now,
			"updated_at":      now,
		}).Insert()
		if err != nil {
			message := strings.ToLower(err.Error())
			if strings.Contains(message, "unique") || strings.Contains(message, "duplicate") {
				return errViewRace
			}
			return err
		}
		result = ViewResult{Created: true, Managed: decision.Managed, Remaining: decision.Remaining}
		return nil
	})
	if errors.Is(err, errViewRace) {
		return ViewResult{}, nil
	}
	return result, err
}

// Create 插入简历主表，tenant_id 由租户 hook 注入。
func Create(ctx context.Context, data g.Map) (int64, error) {
	return tenantrepo.Create(ctx, table, data)
}

// Update 局部更新简历。
func Update(ctx context.Context, id int64, data g.Map) (int64, error) {
	return tenantrepo.Update(ctx, table, data, "id", id)
}

// ReplaceChildren 在事务内全删重建教育、工作、项目三张子表。
//
// 入参行内的 id 一律忽略，按数组顺序插入，id 自然升序生成。
func ReplaceChildren(ctx context.Context, resumeID int64, educations, works, projects []map[string]any) error {
	tenantID := tenantctx.ID(ctx)
	now := NowString()
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		tables := []struct {
			name string
			rows []map[string]any
		}{
			{name: "resume_education", rows: educations},
			{name: "resume_work", rows: works},
			{name: "resume_project", rows: projects},
		}
		for _, item := range tables {
			if _, err := tenantrepo.Model(ctx, item.name).TX(tx).
				Where("resume_id", resumeID).
				Delete(); err != nil {
				return err
			}
			for _, row := range item.rows {
				data := g.Map{
					"tenant_id":  tenantID,
					"resume_id":  resumeID,
					"created_at": now,
					"updated_at": now,
				}
				for key, value := range row {
					data[key] = value
				}
				if _, err := tenantrepo.Model(ctx, item.name).TX(tx).Data(data).Insert(); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// SetDefault 在事务内保证同一用户只有一份默认简历。
func SetDefault(ctx context.Context, userID, resumeID int64) error {
	now := NowString()
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{"is_default": 0, "updated_at": now}).
			Where("user_id", userID).
			Update(); err != nil {
			return err
		}
		result, err := tenantrepo.Model(ctx, table).TX(tx).
			Data(g.Map{"is_default": 1, "updated_at": now}).
			Where("id", resumeID).
			Where("user_id", userID).
			Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// HasActiveApplication 判断简历是否被非终态投递引用。
func HasActiveApplication(ctx context.Context, resumeID int64) (bool, error) {
	record, err := tenantrepo.Model(ctx, "job_apply").
		Fields("id").
		Where("resume_id", resumeID).
		WhereNotIn("status", []string{"rejected", "withdrawn"}).
		Limit(1).
		One()
	if err != nil {
		return false, err
	}
	return !record.IsEmpty(), nil
}

// DeleteWithChildren 在事务内物理删除简历及附件、三张子表。
// file 对象不在这里删除，由文件域自行管理。
func DeleteWithChildren(ctx context.Context, resumeID int64) error {
	return tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, name := range []string{"resume_attachment", "resume_education", "resume_work", "resume_project"} {
			if _, err := tenantrepo.Model(ctx, name).TX(tx).
				Where("resume_id", resumeID).
				Delete(); err != nil {
				return err
			}
		}
		_, err := tenantrepo.Model(ctx, table).TX(tx).Where("id", resumeID).Delete()
		return err
	})
}

// Educations 返回教育经历，按 id 升序。
func Educations(ctx context.Context, resumeID int64) ([]Education, error) {
	rows, err := tenantrepo.Model(ctx, "resume_education").
		Where("resume_id", resumeID).
		Order("id ASC").
		All()
	if err != nil {
		return nil, err
	}
	var result []Education
	if err = rows.Structs(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// Works 返回工作经历，按 id 升序。
func Works(ctx context.Context, resumeID int64) ([]Work, error) {
	rows, err := tenantrepo.Model(ctx, "resume_work").
		Where("resume_id", resumeID).
		Order("id ASC").
		All()
	if err != nil {
		return nil, err
	}
	var result []Work
	if err = rows.Structs(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// Projects 返回项目经历，按 id 升序。
func Projects(ctx context.Context, resumeID int64) ([]Project, error) {
	rows, err := tenantrepo.Model(ctx, "resume_project").
		Where("resume_id", resumeID).
		Order("id ASC").
		All()
	if err != nil {
		return nil, err
	}
	var result []Project
	if err = rows.Structs(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// Attachments 返回简历附件，按 id 升序。
func Attachments(ctx context.Context, resumeID int64) ([]Attachment, error) {
	rows, err := tenantrepo.Model(ctx, "resume_attachment").
		Where("resume_id", resumeID).
		Order("id ASC").
		All()
	if err != nil {
		return nil, err
	}
	var result []Attachment
	if err = rows.Structs(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// AttachmentByID 按简历 + 附件 ID 读取附件。
func AttachmentByID(ctx context.Context, resumeID, attachmentID int64) (*Attachment, error) {
	var row Attachment
	if err := tenantrepo.Model(ctx, "resume_attachment").
		Where("id", attachmentID).
		Where("resume_id", resumeID).
		Scan(&row); err != nil {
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

// FindAttachmentByFile 判断同一简历下是否已存在同一 file_id。
func FindAttachmentByFile(ctx context.Context, resumeID, fileID int64) (*Attachment, error) {
	var row Attachment
	if err := tenantrepo.Model(ctx, "resume_attachment").
		Where("resume_id", resumeID).
		Where("file_id", fileID).
		Limit(1).
		Scan(&row); err != nil {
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

// CountAttachments 统计简历附件数量，用于 5 个上限。
func CountAttachments(ctx context.Context, resumeID int64) (int, error) {
	return tenantrepo.Model(ctx, "resume_attachment").Where("resume_id", resumeID).Count()
}

// CreateAttachment 插入简历附件。
func CreateAttachment(ctx context.Context, data g.Map) (int64, error) {
	return tenantrepo.Create(ctx, "resume_attachment", data)
}

// DeleteAttachment 删除指定简历下的附件，返回影响行数。
func DeleteAttachment(ctx context.Context, resumeID, attachmentID int64) (int64, error) {
	result, err := tenantrepo.Model(ctx, "resume_attachment").Ctx(ctx).
		Where("id", attachmentID).
		Where("resume_id", resumeID).
		Delete()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
