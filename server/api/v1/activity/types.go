// Package activity 定义运营活动域（直播 / 红包 / 分销）的请求与响应结构。
//
// 字段以 docs/api/openapi/activities.yaml 为准；金额单位为整数分，时间由
// handler 统一格式化为 RFC3339（+08:00）。
package activity

import "recruit/server/api/v1/jobfair"

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// LiveRoomSummary 是直播列表项。
type LiveRoomSummary struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	HostName     *string `json:"host_name"`
	CoverURL     *string `json:"cover_url"`
	StartAt      *string `json:"start_at"`
	EndAt        *string `json:"end_at"`
	Status       string  `json:"status"`
	ReserveCount int     `json:"reserve_count"`
	ViewerCount  int     `json:"viewer_count"`
}

// LiveJobRef 是直播间关联职位的轻量摘要。
type LiveJobRef struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	CompanyName *string `json:"company_name"`
	CityName    *string `json:"city_name"`
	SalaryText  *string `json:"salary_text"`
}

// LiveRoom 是直播详情。
type LiveRoom struct {
	LiveRoomSummary
	Description *string      `json:"description"`
	PlaybackURL *string      `json:"playback_url"`
	Jobs        []LiveJobRef `json:"jobs"`
	Reserved    bool         `json:"reserved"`
}

// LiveRoomPage 是直播分页。
type LiveRoomPage struct {
	List     []LiveRoomSummary `json:"list"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// LiveReserveResult 是预约结果。
type LiveReserveResult struct {
	LiveRoomID int64   `json:"live_room_id"`
	Reserved   bool    `json:"reserved"`
	ReservedAt *string `json:"reserved_at"`
}

// LiveRoomUpsertRequest 是后台新建 / 修改直播的入参，字段为空表示不修改。
type LiveRoomUpsertRequest struct {
	Title       *string  `json:"title"`
	HostName    *string  `json:"host_name"`
	CoverURL    *string  `json:"cover_url"`
	StartAt     *string  `json:"start_at"`
	EndAt       *string  `json:"end_at"`
	Description *string  `json:"description"`
	JobPostIDs  *[]int64 `json:"job_post_ids"`
	PlaybackURL *string  `json:"playback_url"`
	Status      *string  `json:"status"`
}

// RedPacket 是红包活动。
type RedPacket struct {
	ID                  int64   `json:"id"`
	Title               string  `json:"title"`
	AmountTotalCent     int64   `json:"amount_total_cent"`
	AmountRemainingCent int64   `json:"amount_remaining_cent"`
	PerUserMinCent      int64   `json:"per_user_min_cent"`
	PerUserMaxCent      int64   `json:"per_user_max_cent"`
	StartAt             *string `json:"start_at"`
	EndAt               *string `json:"end_at"`
	Status              string  `json:"status"`
	ClaimCount          int     `json:"claim_count"`
	MyClaimedAmountCent *int64  `json:"my_claimed_amount_cent"`
}

// RedPacketPage 是红包分页。
type RedPacketPage struct {
	List     []RedPacket `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// RedPacketClaimResult 是领取结果。
type RedPacketClaimResult struct {
	ClaimID     int64  `json:"claim_id"`
	PacketID    int64  `json:"packet_id"`
	AmountCent  int64  `json:"amount_cent"`
	ClaimedAt   string `json:"claimed_at"`
	BalanceCent *int64 `json:"balance_cent"`
}

// RedPacketUpsertRequest 是后台新建 / 修改红包的入参。
type RedPacketUpsertRequest struct {
	Title           *string `json:"title"`
	AmountTotalCent *int64  `json:"amount_total_cent"`
	PerUserMinCent  *int64  `json:"per_user_min_cent"`
	PerUserMaxCent  *int64  `json:"per_user_max_cent"`
	StartAt         *string `json:"start_at"`
	EndAt           *string `json:"end_at"`
	Status          *string `json:"status"`
}

// DistributionSummary 是我的分销概览。
type DistributionSummary struct {
	Enabled               bool    `json:"enabled"`
	InviteCode            *string `json:"invite_code"`
	InviteURL             *string `json:"invite_url"`
	InvitedCount          int     `json:"invited_count"`
	RegisteredCount       int     `json:"registered_count"`
	CommissionTotalCent   int64   `json:"commission_total_cent"`
	CommissionPendingCent int64   `json:"commission_pending_cent"`
	CommissionSettledCent int64   `json:"commission_settled_cent"`
}

// CommissionRecord 是佣金明细。
type CommissionRecord struct {
	ID          int64   `json:"id"`
	Scene       string  `json:"scene"`
	InviteeName *string `json:"invitee_name"`
	AmountCent  int64   `json:"amount_cent"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	SettledAt   *string `json:"settled_at"`
}

// UserSummary 是后台可见的用户摘要。
type UserSummary struct {
	ID           int64   `json:"id"`
	Nickname     string  `json:"nickname"`
	MobileMasked *string `json:"mobile_masked"`
}

// AdminCommissionRecord 是后台佣金明细。
type AdminCommissionRecord struct {
	CommissionRecord
	Inviter *UserSummary `json:"inviter"`
	OrderNo *string      `json:"order_no"`
}

// CommissionPage 是佣金分页。
type CommissionPage struct {
	List     []CommissionRecord `json:"list"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// AdminCommissionPage 是后台佣金分页。
type AdminCommissionPage struct {
	List     []AdminCommissionRecord `json:"list"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// ActivitiesSummary 是首页活动聚合。
type ActivitiesSummary struct {
	LiveRooms  []LiveRoomSummary `json:"live_rooms"`
	JobFairs   []jobfair.Summary `json:"job_fairs"`
	RedPackets []RedPacket       `json:"red_packets"`
}
