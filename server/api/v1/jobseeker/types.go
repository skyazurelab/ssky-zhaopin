// Package jobseeker 定义后台求职者（C 端用户）管理接口的 DTO。
package jobseeker

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JobSeeker 是后台求职者账号摘要。
//
// resume_* 字段来自该用户 is_default=1 且 status='active' 的简历，多份时取 id 最小的一条；
// 没有符合条件的简历时为空/0。
type JobSeeker struct {
	ID          int64   `json:"id"`
	Mobile      string  `json:"mobile"`
	Nickname    string  `json:"nickname"`
	Avatar      *string `json:"avatar"`
	Gender      string  `json:"gender"`
	Status      string  `json:"status"`
	Email       *string `json:"email"`
	LastLoginAt *string `json:"last_login_at"`
	CreatedAt   string  `json:"created_at"`

	ResumeID        *int64  `json:"resume_id"`
	ResumeName      *string `json:"resume_name"`
	EducationLevel  *string `json:"education_level"`
	WorkYears       *int    `json:"work_years"`
	JobStatus       *string `json:"job_status"`
	ExpectCityCode  *string `json:"expect_city_code"`
	ResumeStatus    *string `json:"resume_status"`
	ResumeUpdatedAt *string `json:"resume_updated_at"`
}

// Counts 是求职者账号维度的汇总计数（列表页顶部卡片用），口径与当前筛选条件一致。
type Counts struct {
	Total      int `json:"total"`
	Active     int `json:"active"`
	Disabled   int `json:"disabled"`
	WithResume int `json:"with_resume"`
}

// Page 是求职者分页结果。
type Page struct {
	List     []JobSeeker `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Counts   Counts      `json:"counts"`
}

// Detail 是求职者详情：账号 + 默认简历 + 简历数量。
type Detail struct {
	JobSeeker
	ResumeCount int `json:"resume_count"`
}

// StatusRequest 是封禁/解封请求。
type StatusRequest struct {
	Status string  `json:"status"`
	Reason *string `json:"reason"`
}

// UpdateRequest 是修改求职者资料的请求。
type UpdateRequest struct {
	Nickname *string `json:"nickname"`
	Mobile   *string `json:"mobile"`
	Email    *string `json:"email"`
}
