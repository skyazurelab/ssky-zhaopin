// Package conversation 是会话域的唯一数据访问层。
//
// 会话可见性由调用方传入的 user_id / company_id 决定；本包所有读写都通过
// repository/tenant 的 Model 自动追加 tenant_id，跨租户行天然不可见。
// 企业端按 company_id 共享，company_user_id 只作为跟进人展示字段。
package conversation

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
)

const (
	tableConversation = "chat_conversation"
	tableMessage      = "chat_message"
	dbTimeLayout      = "2006-01-02 15:04:05"
)

// ErrDuplicate 表示唯一键冲突，由 service 转换为复用已有会话。
var ErrDuplicate = errors.New("duplicate conversation")

// Conversation 对应 chat_conversation 表，时间保持库内 UTC 字符串形态。
type Conversation struct {
	ID             int64  `orm:"id"               json:"id"`
	TenantID       int64  `orm:"tenant_id"        json:"tenant_id"`
	UserID         int64  `orm:"user_id"          json:"user_id"`
	CompanyID      int64  `orm:"company_id"       json:"company_id"`
	CompanyUserID  int64  `orm:"company_user_id"  json:"company_user_id"`
	JobID          int64  `orm:"job_id"           json:"job_id"`
	LastMessage    string `orm:"last_message"     json:"last_message"`
	LastMessageAt  string `orm:"last_message_at"  json:"last_message_at"`
	LastSenderType string `orm:"last_sender_type" json:"last_sender_type"`
	UserUnread     int    `orm:"user_unread"      json:"user_unread"`
	CompanyUnread  int    `orm:"company_unread"   json:"company_unread"`
	Status         string `orm:"status"           json:"status"`
	CreatedAt      string `orm:"created_at"       json:"created_at"`
	UpdatedAt      string `orm:"updated_at"       json:"updated_at"`
}

// Record 是会话加上对端、职位与跟进人展示字段后的读取结果。
type Record struct {
	Conversation

	CompanyName     string
	CompanyLogo     string
	UserName        string
	UserAvatar      string
	JobTitle        string
	JobStatus       string
	AssigneeName    string
	LastMessageType string
}

// NowString 返回当前 UTC 时间的库内格式。
func NowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

func scoped(ctx context.Context, table string) *gdb.Model {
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

func scanConversation(model *gdb.Model) (*Conversation, error) {
	var row Conversation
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

// GetByUnique 按唯一键读取会话；不存在返回 (nil, nil)。
func GetByUnique(ctx context.Context, userID, companyID, jobID int64) (*Record, error) {
	row, err := scanConversation(scoped(ctx, tableConversation).
		Where("user_id", userID).
		Where("company_id", companyID).
		Where("job_id", jobID))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// GetForUser 按 ID + user_id 读取；跨用户与跨租户统一返回 (nil, nil)。
func GetForUser(ctx context.Context, id, userID int64) (*Record, error) {
	row, err := scanConversation(scoped(ctx, tableConversation).
		Where("id", id).
		Where("user_id", userID))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// GetForCompany 按 ID + company_id 读取；跨企业与跨租户统一返回 (nil, nil)。
func GetForCompany(ctx context.Context, id, companyID int64) (*Record, error) {
	row, err := scanConversation(scoped(ctx, tableConversation).
		Where("id", id).
		Where("company_id", companyID))
	if err != nil || row == nil {
		return nil, err
	}
	return decorate(ctx, row)
}

// ListForUser 返回本人会话，按最后消息时间倒序。
func ListForUser(ctx context.Context, userID int64, page, pageSize int) ([]Record, int, error) {
	base := scoped(ctx, tableConversation).
		Where("user_id", userID).
		Where("status", "active")
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("last_message_at DESC, id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var items []Conversation
	if err = rows.Structs(&items); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, items)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// ListForCompany 返回本企业共享的会话列表，按最后消息时间倒序。
// assignee_id 不参与过滤：同企业成员共享收件箱。
func ListForCompany(ctx context.Context, companyID int64, unreadOnly bool, page, pageSize int) ([]Record, int, error) {
	base := scoped(ctx, tableConversation).
		Where("company_id", companyID).
		Where("status", "active")
	if unreadOnly {
		base = base.WhereGT("company_unread", 0)
	}
	total, err := base.Count()
	if err != nil {
		return nil, 0, err
	}
	rows, err := base.Order("last_message_at DESC, id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	var items []Conversation
	if err = rows.Structs(&items); err != nil {
		return nil, 0, err
	}
	records, err := decorateAll(ctx, items)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// UnreadCountForUser 返回本人未读总数与有未读的会话数。
func UnreadCountForUser(ctx context.Context, userID int64) (int, int, error) {
	return unreadCount(ctx, "user_id", userID, "user_unread")
}

// UnreadCountForCompany 返回当前企业共享的未读总数与有未读的会话数。
func UnreadCountForCompany(ctx context.Context, companyID int64) (int, int, error) {
	return unreadCount(ctx, "company_id", companyID, "company_unread")
}

func unreadCount(ctx context.Context, column string, id int64, unreadColumn string) (int, int, error) {
	d := dialect.ForDB(tenantrepo.DB())
	unread := d.Quote(unreadColumn)
	row, err := scoped(ctx, tableConversation).
		Fields("COALESCE(SUM("+unread+"),0) AS "+d.Quote("total"),
			"COALESCE(SUM(CASE WHEN "+unread+" > 0 THEN 1 ELSE 0 END),0) AS "+d.Quote("conversations")).
		Where(column, id).
		Where("status", "active").
		One()
	if err != nil {
		return 0, 0, err
	}
	return row["total"].Int(), row["conversations"].Int(), nil
}

// ---------------------------------------------------------------------------
// 发起前置与跨域只读
// ---------------------------------------------------------------------------

// HasApplication 判断 C 端是否投递过该企业该职位。
func HasApplication(ctx context.Context, userID, companyID, jobID int64) (bool, error) {
	count, err := scoped(ctx, "job_apply").
		Where("user_id", userID).
		Where("company_id", companyID).
		Where("job_id", jobID).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasCompanyApplication 判断候选人是否投递过本企业任一职位。
func HasCompanyApplication(ctx context.Context, userID, companyID int64) (bool, error) {
	count, err := scoped(ctx, "job_apply").
		Where("user_id", userID).
		Where("company_id", companyID).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasPublicResume 判断候选人是否存在公开且 active 的简历。
func HasPublicResume(ctx context.Context, userID int64) (bool, error) {
	count, err := scoped(ctx, "resume").
		Where("user_id", userID).
		Where("is_public", 1).
		Where("status", "active").
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// JobBelongsToCompany 判断职位是否属于本企业。
func JobBelongsToCompany(ctx context.Context, jobID, companyID int64) (bool, error) {
	count, err := scoped(ctx, "job").
		Where("id", jobID).
		Where("company_id", companyID).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// FindApplicationID 为首次企业回复定位对应投递；同键多份简历时取最新一条。
// job_id 为 0（企业端未指定职位发起）时回落到该候选人在本企业的最新投递。
// 这是会话域对 job_apply 的只读例外，不写投递状态。
func FindApplicationID(ctx context.Context, userID, companyID, jobID int64) (int64, error) {
	var row struct {
		ID int64 `orm:"id"`
	}
	model := scoped(ctx, "job_apply").
		Fields("id").
		Where("user_id", userID).
		Where("company_id", companyID)
	if jobID > 0 {
		model = model.Where("job_id", jobID)
	}
	err := model.Order("id DESC").
		Page(1, 1).
		Scan(&row)
	if err != nil {
		if notFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.ID, nil
}

// ---------------------------------------------------------------------------
// 写入
// ---------------------------------------------------------------------------

// Create 插入会话；唯一键冲突返回 ErrDuplicate，由 service 转为复用已有会话。
func Create(ctx context.Context, data g.Map) (int64, error) {
	id, err := tenantrepo.Model(ctx, tableConversation).Data(data).InsertAndGetId()
	if err != nil {
		if isDuplicate(err) {
			return 0, ErrDuplicate
		}
		return 0, err
	}
	return id, nil
}

// ---------------------------------------------------------------------------
// 展示字段装配
// ---------------------------------------------------------------------------

func decorate(ctx context.Context, row *Conversation) (*Record, error) {
	records, err := decorateAll(ctx, []Conversation{*row})
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func decorateAll(ctx context.Context, items []Conversation) ([]Record, error) {
	records := make([]Record, len(items))
	if len(items) == 0 {
		return records, nil
	}

	companyIDs := make([]int64, 0, len(items))
	userIDs := make([]int64, 0, len(items))
	jobIDs := make([]int64, 0, len(items))
	assigneeIDs := make([]int64, 0, len(items))
	for _, item := range items {
		companyIDs = appendUnique(companyIDs, item.CompanyID)
		userIDs = appendUnique(userIDs, item.UserID)
		jobIDs = appendUnique(jobIDs, item.JobID)
		assigneeIDs = appendUnique(assigneeIDs, item.CompanyUserID)
	}

	companies, err := loadCompanies(ctx, companyIDs)
	if err != nil {
		return nil, err
	}
	users, err := loadUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	jobs, err := loadJobs(ctx, jobIDs)
	if err != nil {
		return nil, err
	}
	assignees, err := loadCompanyUsers(ctx, assigneeIDs)
	if err != nil {
		return nil, err
	}

	lastTypes, err := loadLastMessageTypes(ctx, items)
	if err != nil {
		return nil, err
	}

	for i, item := range items {
		record := Record{Conversation: item}
		if company, ok := companies[item.CompanyID]; ok {
			record.CompanyName = company.Name
			record.CompanyLogo = company.Logo
		}
		if user, ok := users[item.UserID]; ok {
			record.UserName = user.Nickname
			record.UserAvatar = user.Avatar
		}
		if job, ok := jobs[item.JobID]; ok {
			record.JobTitle = job.Title
			record.JobStatus = job.Status
		}
		if assignee, ok := assignees[item.CompanyUserID]; ok {
			record.AssigneeName = assignee.Realname
		}
		record.LastMessageType = lastTypes[item.ID]
		records[i] = record
	}
	return records, nil
}

type companyBrief struct {
	ID   int64  `orm:"id"`
	Name string `orm:"name"`
	Logo string `orm:"logo"`
}

func loadCompanies(ctx context.Context, ids []int64) (map[int64]companyBrief, error) {
	result := make(map[int64]companyBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []companyBrief
	if err := scoped(ctx, "company").Fields("id", "name", "logo").WhereIn("id", ids).Scan(&rows); err != nil {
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
	if err := scoped(ctx, "user").Fields("id", "nickname", "avatar").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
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
	if err := scoped(ctx, "job").Fields("id", "title", "status").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

type companyUserBrief struct {
	ID       int64  `orm:"id"`
	Realname string `orm:"realname"`
}

func loadCompanyUsers(ctx context.Context, ids []int64) (map[int64]companyUserBrief, error) {
	result := make(map[int64]companyUserBrief, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []companyUserBrief
	if err := scoped(ctx, "company_user").Fields("id", "realname").WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func loadLastMessageTypes(ctx context.Context, items []Conversation) (map[int64]string, error) {
	result := make(map[int64]string, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.LastMessage) == "" {
			continue
		}
		var row struct {
			Type string `orm:"type"`
		}
		err := scoped(ctx, tableMessage).
			Fields("type").
			Where("conversation_id", item.ID).
			Order("id DESC").
			Page(1, 1).
			Scan(&row)
		if err != nil {
			if notFound(err) {
				continue
			}
			return nil, err
		}
		if row.Type != "" {
			result[item.ID] = row.Type
		}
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
