// Package activity 访问直播、红包与分销相关表。
package activity

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

const timeLayout = "2006-01-02 15:04:05"

// Now 返回库内统一使用的 UTC 时间字符串。
func Now() string { return time.Now().UTC().Format(timeLayout) }

// LiveFilter 是直播查询条件。
type LiveFilter struct {
	Statuses []string
	Keyword  string
	Page     int
	PageSize int
}

// ListLiveRooms 返回直播分页；进行中的排在最前。
func ListLiveRooms(ctx context.Context, f LiveFilter) ([]model.LiveRoom, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "live_room").Unscoped()
		if len(f.Statuses) > 0 {
			m = m.WhereIn("live_status", f.Statuses)
		}
		if f.Keyword != "" {
			keyword := "%" + f.Keyword + "%"
			d := dialect.ForDB(tenantrepo.DB())
			m = m.Where("("+d.Like("title")+" OR "+d.Like("host_name")+")", keyword, keyword)
		}
		return m
	}
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.LiveRoom{}, 0, nil
	}
	var rows []model.LiveRoom
	if err = query().
		Order("CASE WHEN "+dialect.ForDB(tenantrepo.DB()).Quote("live_status")+" = 'live' THEN 0 ELSE 1 END").
		OrderAsc("start_at").OrderDesc("id").
		Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.LiveRoom{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.LiveRoom{}
	}
	return rows, total, nil
}

// GetLiveRoom 按主键取直播。
func GetLiveRoom(ctx context.Context, id int64) (*model.LiveRoom, error) {
	var row model.LiveRoom
	err := tenantrepo.Model(ctx, "live_room").Unscoped().Where("id", id).Scan(&row)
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

// CreateLiveRoom 新增直播并返回主键。
func CreateLiveRoom(ctx context.Context, data map[string]any) (int64, error) {
	now := Now()
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "live_room", data)
}

// UpdateLiveRoom 按主键增量更新直播。
func UpdateLiveRoom(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = Now()
	_, err := tenantrepo.Update(ctx, "live_room", data, "id", id)
	return err
}

// IncrementReserve 预约人数 +1。
func IncrementReserve(ctx context.Context, id int64) error {
	d := dialect.ForDB(tenantrepo.DB())
	reserve := d.Quote("reserve_count")
	_, err := tenantrepo.Model(ctx, "live_room").Unscoped().
		Data(g.Map{
			"reserve_count": gdb.Raw(reserve + " + 1"),
			"updated_at":    Now(),
		}).
		Where("tenant_id", tenantIDOf(ctx)).
		Where("id", id).
		Update()
	return err
}

// ReplaceLiveRoomJobs 全量替换直播间关联职位。
func ReplaceLiveRoomJobs(ctx context.Context, roomID int64, jobIDs []int64) error {
	if _, err := tenantrepo.Delete(ctx, "live_room_job", "live_room_id", roomID); err != nil {
		if !isMissingTable(err) {
			return err
		}
		return nil
	}
	for index, jobID := range jobIDs {
		if _, err := tenantrepo.Create(ctx, "live_room_job", map[string]any{
			"live_room_id": roomID,
			"job_id":       jobID,
			"sort":         index,
		}); err != nil {
			return err
		}
	}
	return nil
}

// LiveRoomJobIDs 返回直播间关联的职位 ID，按 sort 升序。
func LiveRoomJobIDs(ctx context.Context, roomID int64) ([]int64, error) {
	values, err := tenantrepo.Model(ctx, "live_room_job").Unscoped().
		Fields("job_id").Where("live_room_id", roomID).OrderAsc("sort").OrderAsc("id").Array()
	if err != nil {
		if isNotFound(err) || isMissingTable(err) {
			return []int64{}, nil
		}
		return nil, err
	}
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		if id := value.Int64(); id > 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// LiveRoomJobIDsBatch 批量返回直播间关联职位。
func LiveRoomJobIDsBatch(ctx context.Context, roomIDs []int64) map[int64][]int64 {
	result := make(map[int64][]int64, len(roomIDs))
	if len(roomIDs) == 0 {
		return result
	}
	rows, err := tenantrepo.Model(ctx, "live_room_job").Unscoped().
		Fields("live_room_id", "job_id").WhereIn("live_room_id", roomIDs).
		OrderAsc("sort").OrderAsc("id").All()
	if err != nil {
		return result
	}
	for _, row := range rows {
		roomID := row["live_room_id"].Int64()
		result[roomID] = append(result[roomID], row["job_id"].Int64())
	}
	return result
}

// GetReserve 取用户在某场直播的预约记录。
func GetReserve(ctx context.Context, roomID, userID int64) (*model.EventSignup, error) {
	var row model.EventSignup
	err := tenantrepo.Model(ctx, "event_signup").Unscoped().
		Where("target_type", "live_room").Where("target_id", roomID).
		Where("user_id", userID).WhereNot("status", "cancelled").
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

// CreateReserve 新增直播预约，返回主键。
func CreateReserve(ctx context.Context, data map[string]any) (int64, error) {
	now := Now()
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "event_signup", data)
}

// PacketFilter 是红包查询条件。
type PacketFilter struct {
	Statuses []string
	Page     int
	PageSize int
}

// ListRedPackets 返回红包分页；进行中的排在最前。
func ListRedPackets(ctx context.Context, f PacketFilter) ([]model.RedPacket, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "red_packet").Unscoped()
		if len(f.Statuses) > 0 {
			m = m.WhereIn("status", f.Statuses)
		}
		return m
	}
	total, err := query().Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.RedPacket{}, 0, nil
	}
	var rows []model.RedPacket
	if err = query().
		Order("CASE WHEN "+dialect.ForDB(tenantrepo.DB()).Quote("status")+" = 'active' THEN 0 ELSE 1 END").
		OrderAsc("start_at").OrderDesc("id").
		Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.RedPacket{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.RedPacket{}
	}
	return rows, total, nil
}

// GetRedPacket 按主键取红包。
func GetRedPacket(ctx context.Context, id int64) (*model.RedPacket, error) {
	var row model.RedPacket
	err := tenantrepo.Model(ctx, "red_packet").Unscoped().Where("id", id).Scan(&row)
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

// CreateRedPacket 新增红包并返回主键。
func CreateRedPacket(ctx context.Context, data map[string]any) (int64, error) {
	now := Now()
	data["created_at"] = now
	data["updated_at"] = now
	return tenantrepo.Create(ctx, "red_packet", data)
}

// UpdateRedPacket 按主键增量更新红包。
func UpdateRedPacket(ctx context.Context, id int64, data map[string]any) error {
	data["updated_at"] = Now()
	_, err := tenantrepo.Update(ctx, "red_packet", data, "id", id)
	return err
}

// GetClaim 取用户对某红包的领取记录。
func GetClaim(ctx context.Context, packetID, userID int64) (*model.RedPacketClaim, error) {
	var row model.RedPacketClaim
	err := tenantrepo.Model(ctx, "red_packet_claim").Unscoped().
		Where("red_packet_id", packetID).Where("user_id", userID).
		OrderAsc("id").Scan(&row)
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

// ClaimedAmounts 批量返回用户对一组红包的领取金额。
func ClaimedAmounts(ctx context.Context, userID int64, packetIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(packetIDs))
	if len(packetIDs) == 0 || userID <= 0 {
		return result, nil
	}
	rows, err := tenantrepo.Model(ctx, "red_packet_claim").Unscoped().
		Fields("red_packet_id", "claim_amount_cent").Where("user_id", userID).
		WhereIn("red_packet_id", packetIDs).All()
	if err != nil {
		if isNotFound(err) {
			return result, nil
		}
		return nil, err
	}
	for _, row := range rows {
		result[row["red_packet_id"].Int64()] = row["claim_amount_cent"].Int64()
	}
	return result, nil
}

// Claim 在事务里写入领取记录并累加红包已领金额。
//
// 返回 created=false 表示该用户此前已领过（按唯一键兜底）。
func Claim(ctx context.Context, packetID, userID, amount int64) (*model.RedPacketClaim, bool, error) {
	var claim model.RedPacketClaim
	created := false
	err := tenantrepo.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := Now()
		_, err := tx.Model("red_packet_claim").Ctx(ctx).Data(gdb.Map{
			"tenant_id":         tenantIDOf(ctx),
			"red_packet_id":     packetID,
			"user_id":           userID,
			"claim_amount_cent": amount,
			"status":            "claimed",
			"claimed_at":        now,
			"created_at":        now,
			"updated_at":        now,
		}).Insert()
		if err != nil {
			if isDuplicate(err) {
				created = false
				return nil
			}
			return err
		}
		created = true
		if _, err := tx.Model("red_packet").Ctx(ctx).Where("id", packetID).
			Increment("claimed_amount_cent", amount); err != nil {
			return err
		}
		if _, err := tx.Model("red_packet").Ctx(ctx).Where("id", packetID).
			Increment("claim_count", 1); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	row, err := GetClaim(ctx, packetID, userID)
	if err != nil {
		return nil, false, err
	}
	if row == nil {
		return nil, false, errNoClaim
	}
	claim = *row
	return &claim, created, nil
}

var errNoClaim = errors.New("claim not found")

// CountRelations 统计推广人的有效邀请数。
func CountRelations(ctx context.Context, promoterID int64) (int, error) {
	count, err := tenantrepo.Model(ctx, "distribution_relation").Unscoped().
		Where("promoter_user_id", promoterID).Where("status", "enabled").Count()
	if err != nil {
		if isMissingTable(err) {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

// InviteeIDs 返回推广人的被邀请用户 ID。
func InviteeIDs(ctx context.Context, promoterID int64) ([]int64, error) {
	values, err := tenantrepo.Model(ctx, "distribution_relation").Unscoped().
		Fields("invitee_user_id").Where("promoter_user_id", promoterID).
		Where("status", "enabled").Array()
	if err != nil {
		if isNotFound(err) || isMissingTable(err) {
			return []int64{}, nil
		}
		return nil, err
	}
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		if id := value.Int64(); id > 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// CommissionSums 返回佣金汇总（分）：总额、待结算、已结算。
func CommissionSums(ctx context.Context, promoterID int64) (total, pending, settled int64, err error) {
	var row struct {
		Total   int64 `orm:"total"`
		Pending int64 `orm:"pending"`
		Settled int64 `orm:"settled"`
	}
	d := dialect.ForDB(tenantrepo.DB())
	status := d.Quote("status")
	amount := d.Quote("commission_amount_cent")
	err = tenantrepo.Model(ctx, "distribution_record").Unscoped().
		Fields(
			"COALESCE(SUM(CASE WHEN "+status+" <> 'cancelled' THEN "+amount+" ELSE 0 END),0) AS "+d.Quote("total"),
			"COALESCE(SUM(CASE WHEN "+status+" = 'pending' THEN "+amount+" ELSE 0 END),0) AS "+d.Quote("pending"),
			"COALESCE(SUM(CASE WHEN "+status+" = 'settled' THEN "+amount+" ELSE 0 END),0) AS "+d.Quote("settled"),
		).
		Where("promoter_user_id", promoterID).Scan(&row)
	if err != nil {
		if isNotFound(err) || isMissingTable(err) {
			return 0, 0, 0, nil
		}
		return 0, 0, 0, err
	}
	return row.Total, row.Pending, row.Settled, nil
}

// RecordFilter 是佣金记录查询条件。
type RecordFilter struct {
	PromoterID int64
	Status     string
	Scene      string
	From       string
	To         string
	Page       int
	PageSize   int
}

// ListRecords 返回佣金记录分页，按创建时间倒序。
func ListRecords(ctx context.Context, f RecordFilter) ([]model.DistributionRecord, int, error) {
	query := func() *gdb.Model {
		m := tenantrepo.Model(ctx, "distribution_record").Unscoped()
		if f.PromoterID > 0 {
			m = m.Where("promoter_user_id", f.PromoterID)
		}
		if f.Status != "" {
			m = m.Where("status", f.Status)
		}
		if f.Scene != "" {
			if f.Scene == "activity" {
				m = m.WhereIn("biz_type", []string{"activity", ""})
			} else {
				m = m.Where("biz_type", f.Scene)
			}
		}
		if f.From != "" {
			m = m.WhereGTE("created_at", f.From)
		}
		if f.To != "" {
			m = m.WhereLTE("created_at", f.To)
		}
		return m
	}
	total, err := query().Count()
	if err != nil {
		if isMissingTable(err) {
			return []model.DistributionRecord{}, 0, nil
		}
		return nil, 0, err
	}
	if total == 0 {
		return []model.DistributionRecord{}, 0, nil
	}
	var rows []model.DistributionRecord
	if err = query().OrderDesc("created_at").OrderDesc("id").Page(f.Page, f.PageSize).Scan(&rows); err != nil {
		if isNotFound(err) {
			return []model.DistributionRecord{}, total, nil
		}
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.DistributionRecord{}
	}
	return rows, total, nil
}

// UserBrief 是用户摘要。
type UserBrief struct {
	ID       int64
	Nickname string
	Mobile   string
}

// UserBriefs 批量取用户摘要；用户表缺失时返回空集合。
func UserBriefs(ctx context.Context, ids []int64) map[int64]UserBrief {
	result := make(map[int64]UserBrief, len(ids))
	if len(ids) == 0 {
		return result
	}
	rows, err := tenantrepo.Model(ctx, "user").Unscoped().
		Fields("id", "nickname", "mobile").WhereIn("id", ids).All()
	if err != nil {
		return result
	}
	for _, row := range rows {
		result[row["id"].Int64()] = UserBrief{
			ID:       row["id"].Int64(),
			Nickname: strings.TrimSpace(row["nickname"].String()),
			Mobile:   strings.TrimSpace(row["mobile"].String()),
		}
	}
	return result
}

func tenantIDOf(ctx context.Context) int64 {
	return tenantctx.ID(ctx)
}
func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows")
}

func isDuplicate(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique") || strings.Contains(message, "duplicate")
}

func isMissingTable(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such table") || strings.Contains(message, "doesn't exist")
}
