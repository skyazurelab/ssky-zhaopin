package consts

// 租户状态，见 docs/db/ddl/001_platform.sql 与规划 §16.2。
const (
	TenantStatusProvisioning = "provisioning"
	TenantStatusActive       = "active"
	TenantStatusGrace        = "grace"
	TenantStatusFrozen       = "frozen"
	TenantStatusDisabled     = "disabled"
	TenantStatusArchived     = "archived"
)

// 账号通用状态。
const (
	AccountStatusActive   = "active"
	AccountStatusDisabled = "disabled"
)

// 登录主体 scope，对应权限码表 scope 列。
const (
	ScopeAdmin    = "admin"
	ScopeCompany  = "company"
	ScopeApp      = "app"
	ScopePlatform = "platform"
)

// DefaultTenantID 是未识别租户时的回落租户。
const DefaultTenantID int64 = 1

// TenantDisabled 判断租户是否不可提供服务。
func TenantDisabled(status string) bool {
	return status == TenantStatusDisabled || status == TenantStatusArchived
}

// 分页约定，见 docs/api/API-DESIGN.md §4。
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// NormalizePage 归一化分页参数：页码至少 1，page_size 默认 20、上限 100。
func NormalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return page, pageSize
}
