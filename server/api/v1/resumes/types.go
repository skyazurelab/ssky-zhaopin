// Package resumes 定义简历域对外契约的请求与响应结构。
//
// 字段名、状态值与可空性均以 docs/api/openapi/resumes.yaml 为准；这里只做 DTO，
// 不承载数据库列名或业务逻辑。
package resumes

// CityBrief 是城市摘要。M2 没有城市字典，接口暂时返回 null。
type CityBrief struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ResumeExpectation 是求职期望。四项核心字段都为空/0 时整块返回 null。
type ResumeExpectation struct {
	CategoryID    *int64  `json:"category_id"`
	CityCode      *string `json:"city_code"`
	SalaryMinCent *int64  `json:"salary_min_cent"`
	SalaryMaxCent *int64  `json:"salary_max_cent"`
	JobStatus     string  `json:"job_status,omitempty"`
}

// ResumeSummary 是简历列表项。
type ResumeSummary struct {
	ID             int64              `json:"id"`
	Title          string             `json:"title"`
	Status         string             `json:"status"`
	IsPublic       bool               `json:"is_public"`
	IsDefault      bool               `json:"is_default"`
	Name           string             `json:"name"`
	Gender         string             `json:"gender"`
	Age            *int               `json:"age"`
	WorkYears      *float64           `json:"work_years"`
	EducationLevel string             `json:"education_level"`
	CurrentCity    *CityBrief         `json:"current_city"`
	Expect         *ResumeExpectation `json:"expect"`
	IsTop          bool               `json:"is_top"`
	TopExpireAt    *string            `json:"top_expire_at"`
	UpdatedAt      string             `json:"updated_at"`
}

// Resume 是简历详情，包含结构化子表与附件。
type Resume struct {
	ResumeSummary
	Mobile      *string            `json:"mobile"`
	Email       *string            `json:"email"`
	BirthYear   *int               `json:"birth_year"`
	JobStatus   string             `json:"job_status"`
	SelfIntro   *string            `json:"self_intro"`
	Educations  []ResumeEducation  `json:"educations"`
	Works       []ResumeWork       `json:"works"`
	Projects    []ResumeProject    `json:"projects"`
	Attachments []ResumeAttachment `json:"attachments"`
	CreatedAt   string             `json:"created_at"`
}

// ResumeEducation 是教育经历。id 仅用于读取，写入时忽略。
type ResumeEducation struct {
	ID         int64   `json:"id"`
	School     string  `json:"school"`
	Major      *string `json:"major"`
	Degree     string  `json:"degree"`
	StartOn    *string `json:"start_on"`
	EndOn      *string `json:"end_on"`
	IsFullTime *bool   `json:"is_full_time"`
}

// ResumeWork 是工作经历。id 仅用于读取，写入时忽略。
type ResumeWork struct {
	ID          int64   `json:"id"`
	CompanyName string  `json:"company_name"`
	Position    string  `json:"position"`
	StartOn     *string `json:"start_on"`
	EndOn       *string `json:"end_on"`
	IsCurrent   bool    `json:"is_current"`
	Description *string `json:"description"`
}

// ResumeProject 是项目经历。id 仅用于读取，写入时忽略。
type ResumeProject struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Role        *string `json:"role"`
	StartOn     *string `json:"start_on"`
	EndOn       *string `json:"end_on"`
	Description *string `json:"description"`
	LinkURL     *string `json:"link_url"`
}

// ResumeAttachment 是简历附件。
type ResumeAttachment struct {
	ID        int64  `json:"id"`
	FileID    int64  `json:"file_id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"created_at"`
}

// ResumeUpsertRequest 是新建与全量替换简历的请求体。
type ResumeUpsertRequest struct {
	Title           string             `json:"title"`
	Name            string             `json:"name"`
	Gender          string             `json:"gender"`
	BirthYear       *int               `json:"birth_year"`
	Mobile          string             `json:"mobile"`
	Email           string             `json:"email"`
	CurrentCityCode string             `json:"current_city_code"`
	WorkYears       float64            `json:"work_years"`
	EducationLevel  string             `json:"education_level"`
	JobStatus       string             `json:"job_status"`
	SelfIntro       string             `json:"self_intro"`
	IsPublic        *bool              `json:"is_public"`
	Expect          *ResumeExpectation `json:"expect"`
	Educations      []ResumeEducation  `json:"educations"`
	Works           []ResumeWork       `json:"works"`
	Projects        []ResumeProject    `json:"projects"`
}

// ResumeListResult 是本人简历与后台简历列表的统一分页结果。
type ResumeListResult struct {
	List     []ResumeSummary `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// TalentSummary 是人才库列表项，姓名脱敏且不含联系方式。
type TalentSummary struct {
	ID             int64              `json:"id"`
	Title          string             `json:"title"`
	IsPublic       bool               `json:"is_public"`
	NameMasked     string             `json:"name_masked"`
	Gender         string             `json:"gender"`
	Age            *int               `json:"age"`
	WorkYears      *float64           `json:"work_years"`
	EducationLevel string             `json:"education_level"`
	CurrentCity    *CityBrief         `json:"current_city"`
	Expect         *ResumeExpectation `json:"expect"`
	JobStatus      string             `json:"job_status"`
	IsTop          bool               `json:"is_top"`
	UpdatedAt      string             `json:"updated_at"`
}

// Talent 是人才详情，额度系统未接入时返回 charged=false、remain=null。
type Talent struct {
	TalentSummary
	Name        string             `json:"name"`
	Mobile      *string            `json:"mobile"`
	Email       *string            `json:"email"`
	SelfIntro   *string            `json:"self_intro"`
	Educations  []ResumeEducation  `json:"educations"`
	Works       []ResumeWork       `json:"works"`
	Projects    []ResumeProject    `json:"projects"`
	Attachments []ResumeAttachment `json:"attachments"`
	Quota       TalentQuota        `json:"quota"`
}

// TalentQuota 是人才详情查看后的额度状态。
type TalentQuota struct {
	Charged bool `json:"charged"`
	Remain  *int `json:"remain"`
}

// TalentListQuota 是人才库列表的额度摘要。
type TalentListQuota struct {
	Remain *int `json:"remain"`
	Total  *int `json:"total"`
}

// TalentListResult 是人才库分页结果。
type TalentListResult struct {
	List     []TalentSummary  `json:"list"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Quota    *TalentListQuota `json:"quota"`
}

// VisibilityRequest 是设置简历公开状态的请求体。
type VisibilityRequest struct {
	IsPublic *bool `json:"is_public"`
}

// AddAttachmentRequest 是添加简历附件的请求体。
type AddAttachmentRequest struct {
	FileID int64  `json:"file_id"`
	Name   string `json:"name"`
}

// AdminStatusRequest 是后台封禁/解封简历的请求体。只读取 status 与 reason，
// 其余字段忽略；reason 必填且 2-200 字符，仅落审计日志（M6 才写审计表）。
type AdminStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// FieldError 是字段级校验错误，沿用职位域的错误明细结构。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}
