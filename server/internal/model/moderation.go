package model

// ModerationTask 对应 moderation_task 表，承载人工审核队列。
type ModerationTask struct {
	ID            int64   `orm:"id"`
	TenantID      int64   `orm:"tenant_id"`
	TargetType    string  `orm:"target_type"`
	TargetID      string  `orm:"target_id"`
	TargetTitle   string  `orm:"target_title"`
	Priority      string  `orm:"priority"`
	Status        string  `orm:"status"`
	SubmitterType string  `orm:"submitter_type"`
	SubmitterID   int64   `orm:"submitter_id"`
	SubmitterName string  `orm:"submitter_name"`
	SnapshotJSON  *string `orm:"snapshot_json"`
	Reason        string  `orm:"reason"`
	Note          string  `orm:"note"`
	Penalty       string  `orm:"penalty"`
	ReviewerID    int64   `orm:"reviewer_id"`
	ReviewedAt    *string `orm:"reviewed_at"`
	CreatedAt     string  `orm:"created_at"`
	UpdatedAt     string  `orm:"updated_at"`
}

// SensitiveWord 对应 sensitive_word 表。
type SensitiveWord struct {
	ID        int64  `orm:"id"`
	TenantID  int64  `orm:"tenant_id"`
	Keyword   string `orm:"keyword"`
	Category  string `orm:"category"`
	Level     string `orm:"level"`
	Enabled   int    `orm:"enabled"`
	Remark    string `orm:"remark"`
	HitCount  int    `orm:"hit_count"`
	CreatedAt string `orm:"created_at"`
	UpdatedAt string `orm:"updated_at"`
}
