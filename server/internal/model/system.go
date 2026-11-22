package model

// Setting 对应 setting 表，承载租户级配置项。
type Setting struct {
	ID        int64   `orm:"id"`
	TenantID  int64   `orm:"tenant_id"`
	GroupKey  string  `orm:"group_key"`
	ItemKey   string  `orm:"item_key"`
	ItemValue *string `orm:"item_value"`
	ValueType string  `orm:"value_type"`
	Title     string  `orm:"title"`
	Remark    string  `orm:"remark"`
	IsPublic  int     `orm:"is_public"`
	Sort      int     `orm:"sort"`
	CreatedAt string  `orm:"created_at"`
	UpdatedAt string  `orm:"updated_at"`
}

// AdminOperationLog 对应 admin_operation_log 表。
type AdminOperationLog struct {
	ID             int64  `orm:"id"`
	TenantID       int64  `orm:"tenant_id"`
	AdminID        int64  `orm:"admin_id"`
	AdminName      string `orm:"admin_name"`
	PermissionCode string `orm:"permission_code"`
	Method         string `orm:"method"`
	Path           string `orm:"path"`
	TargetID       int64  `orm:"target_id"`
	Summary        string `orm:"summary"`
	Result         string `orm:"result"`
	HTTPCode       int    `orm:"http_code"`
	IP             string `orm:"ip"`
	DurationMs     int    `orm:"duration_ms"`
	CreatedAt      string `orm:"created_at"`
	UpdatedAt      string `orm:"updated_at"`
}

// AsyncTask 对应 async_task 表，记录导出、批量通知等长任务。
type AsyncTask struct {
	ID         string  `orm:"id"`
	TenantID   int64   `orm:"tenant_id"`
	Type       string  `orm:"type"`
	Status     string  `orm:"status"`
	Progress   int     `orm:"progress"`
	ResultURL  string  `orm:"result_url"`
	Error      string  `orm:"error"`
	Retryable  int     `orm:"retryable"`
	CreatedBy  int64   `orm:"created_by"`
	StartedAt  *string `orm:"started_at"`
	FinishedAt *string `orm:"finished_at"`
	CreatedAt  string  `orm:"created_at"`
	UpdatedAt  string  `orm:"updated_at"`
}
