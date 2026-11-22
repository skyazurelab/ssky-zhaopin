package model

// LiveRoom 对应 live_room 表。时间列保持库内字符串形态。
type LiveRoom struct {
	ID           int64   `orm:"id"            json:"id"`
	TenantID     int64   `orm:"tenant_id"     json:"tenant_id"`
	Title        string  `orm:"title"         json:"title"`
	CoverURL     string  `orm:"cover_url"     json:"cover_url"`
	Summary      string  `orm:"summary"       json:"summary"`
	Content      *string `orm:"content"       json:"content"`
	HostUserID   int64   `orm:"host_user_id"  json:"host_user_id"`
	HostName     string  `orm:"host_name"     json:"host_name"`
	StreamName   string  `orm:"stream_name"   json:"stream_name"`
	PlaybackURL  string  `orm:"playback_url"  json:"playback_url"`
	StartAt      *string `orm:"start_at"      json:"start_at"`
	EndAt        *string `orm:"end_at"        json:"end_at"`
	StartedAt    *string `orm:"started_at"    json:"started_at"`
	EndedAt      *string `orm:"ended_at"      json:"ended_at"`
	Sort         int     `orm:"sort"          json:"sort"`
	Status       string  `orm:"status"        json:"status"`
	LiveStatus   string  `orm:"live_status"   json:"live_status"`
	ViewCount    int     `orm:"view_count"    json:"view_count"`
	SignupEnable int     `orm:"signup_enabled" json:"signup_enabled"`
	Capacity     int     `orm:"capacity"      json:"capacity"`
	ReserveCount int     `orm:"reserve_count" json:"reserve_count"`
	CreatedAt    string  `orm:"created_at"    json:"created_at"`
	UpdatedAt    string  `orm:"updated_at"    json:"updated_at"`
}

// LiveRoomJob 对应 live_room_job 表，承载直播间关联职位。
type LiveRoomJob struct {
	ID         int64 `orm:"id"           json:"id"`
	TenantID   int64 `orm:"tenant_id"    json:"tenant_id"`
	LiveRoomID int64 `orm:"live_room_id" json:"live_room_id"`
	JobID      int64 `orm:"job_id"       json:"job_id"`
	Sort       int   `orm:"sort"         json:"sort"`
}

// RedPacket 对应 red_packet 表。
type RedPacket struct {
	ID                int64   `orm:"id"                     json:"id"`
	TenantID          int64   `orm:"tenant_id"              json:"tenant_id"`
	Title             string  `orm:"title"                  json:"title"`
	CoverImage        string  `orm:"cover_image"            json:"cover_image"`
	Summary           string  `orm:"summary"                json:"summary"`
	Content           *string `orm:"content"                json:"content"`
	PacketType        int     `orm:"packet_type"            json:"packet_type"`
	AmountTotalCent   int64   `orm:"amount_total_cent"      json:"amount_total_cent"`
	TotalQuantity     int     `orm:"total_quantity"         json:"total_quantity"`
	ClaimedAmountCent int64   `orm:"claimed_amount_cent"    json:"claimed_amount_cent"`
	ClaimCount        int     `orm:"claim_count"            json:"claim_count"`
	ClaimLimitPerUser int     `orm:"claim_limit_per_user"   json:"claim_limit_per_user"`
	PerUserMinCent    int64   `orm:"per_user_min_cent"      json:"per_user_min_cent"`
	PerUserMaxCent    int64   `orm:"per_user_max_cent"      json:"per_user_max_cent"`
	StartAt           *string `orm:"start_at"               json:"start_at"`
	EndAt             *string `orm:"end_at"                 json:"end_at"`
	Sort              int     `orm:"sort"                   json:"sort"`
	Status            string  `orm:"status"                 json:"status"`
	CreatedAt         string  `orm:"created_at"             json:"created_at"`
	UpdatedAt         string  `orm:"updated_at"             json:"updated_at"`
}

// RedPacketClaim 对应 red_packet_claim 表。
type RedPacketClaim struct {
	ID              int64   `orm:"id"               json:"id"`
	TenantID        int64   `orm:"tenant_id"        json:"tenant_id"`
	RedPacketID     int64   `orm:"red_packet_id"    json:"red_packet_id"`
	UserID          int64   `orm:"user_id"          json:"user_id"`
	ClaimAmountCent int64   `orm:"claim_amount_cent" json:"claim_amount_cent"`
	Status          string  `orm:"status"           json:"status"`
	ClaimedAt       *string `orm:"claimed_at"       json:"claimed_at"`
	CreatedAt       string  `orm:"created_at"       json:"created_at"`
	UpdatedAt       string  `orm:"updated_at"       json:"updated_at"`
}

// DistributionRelation 对应 distribution_relation 表。
type DistributionRelation struct {
	ID             int64   `orm:"id"               json:"id"`
	TenantID       int64   `orm:"tenant_id"        json:"tenant_id"`
	PromoterUserID int64   `orm:"promoter_user_id" json:"promoter_user_id"`
	InviteeUserID  int64   `orm:"invitee_user_id"  json:"invitee_user_id"`
	Level          int     `orm:"level"            json:"level"`
	Status         string  `orm:"status"           json:"status"`
	BoundAt        *string `orm:"bound_at"         json:"bound_at"`
	CreatedAt      string  `orm:"created_at"       json:"created_at"`
	UpdatedAt      string  `orm:"updated_at"       json:"updated_at"`
}

// DistributionRecord 对应 distribution_record 表。
type DistributionRecord struct {
	ID                   int64   `orm:"id"                     json:"id"`
	TenantID             int64   `orm:"tenant_id"              json:"tenant_id"`
	PromoterUserID       int64   `orm:"promoter_user_id"       json:"promoter_user_id"`
	InviteeUserID        int64   `orm:"invitee_user_id"        json:"invitee_user_id"`
	Level                int     `orm:"level"                  json:"level"`
	BizType              string  `orm:"biz_type"               json:"biz_type"`
	BizID                int64   `orm:"biz_id"                 json:"biz_id"`
	OrderAmountCent      int64   `orm:"order_amount_cent"      json:"order_amount_cent"`
	CommissionRate       float64 `orm:"commission_rate"        json:"commission_rate"`
	CommissionAmountCent int64   `orm:"commission_amount_cent" json:"commission_amount_cent"`
	Status               string  `orm:"status"                 json:"status"`
	SettledAt            *string `orm:"settled_at"             json:"settled_at"`
	Remark               string  `orm:"remark"                 json:"remark"`
	CreatedAt            string  `orm:"created_at"             json:"created_at"`
	UpdatedAt            string  `orm:"updated_at"             json:"updated_at"`
}
