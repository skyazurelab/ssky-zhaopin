// Package adminuser 定义后台账号、角色与权限接口的 DTO。
package adminuser

// FieldError 是字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UserRole 是账号拥有的角色摘要。
type UserRole struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// User 是后台账号。
type User struct {
	ID          int64      `json:"id"`
	Username    string     `json:"username"`
	Name        string     `json:"name"`
	Phone       *string    `json:"phone"`
	Email       *string    `json:"email"`
	Status      string     `json:"status"`
	Roles       []UserRole `json:"roles"`
	LastLoginAt *string    `json:"last_login_at"`
	CreatedAt   string     `json:"created_at"`
}

// CreateResult 是新建账号结果，initial_password 只返回一次。
type CreateResult struct {
	User
	InitialPassword *string `json:"initial_password"`
}

// Page 是账号分页。
type Page struct {
	List     []User `json:"list"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// CreateRequest 是新建账号请求。
type CreateRequest struct {
	Username string  `json:"username"`
	Name     string  `json:"name"`
	Phone    string  `json:"phone"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
	RoleIDs  []int64 `json:"role_ids"`
}

// UpdateRequest 是修改账号请求，字段为空表示不修改。
type UpdateRequest struct {
	Name    *string  `json:"name"`
	Phone   *string  `json:"phone"`
	Email   *string  `json:"email"`
	RoleIDs *[]int64 `json:"role_ids"`
}

// StatusRequest 是启用/停用请求。
type StatusRequest struct {
	Status string  `json:"status"`
	Reason *string `json:"reason"`
}

// Role 是角色定义。
type Role struct {
	ID              int64    `json:"id"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     *string  `json:"description"`
	IsSystem        bool     `json:"is_system"`
	UserCount       int      `json:"user_count"`
	PermissionCodes []string `json:"permission_codes"`
	CreatedAt       string   `json:"created_at"`
}

// RoleList 是角色列表，不分页。
type RoleList struct {
	List []Role `json:"list"`
}

// RoleRequest 是新建/修改角色请求。
type RoleRequest struct {
	Code            *string   `json:"code"`
	Name            *string   `json:"name"`
	Description     *string   `json:"description"`
	PermissionCodes *[]string `json:"permission_codes"`
}

// PermissionNode 是权限树节点。
type PermissionNode struct {
	Code     string           `json:"code"`
	Name     string           `json:"name"`
	Type     string           `json:"type"`
	Children []PermissionNode `json:"children,omitempty"`
}

// PermissionTree 是权限树。
type PermissionTree struct {
	List []PermissionNode `json:"list"`
}

// MenuItem 是菜单节点。
type MenuItem struct {
	ID       int64      `json:"id"`
	ParentID *int64     `json:"parent_id"`
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Icon     *string    `json:"icon"`
	Sort     int        `json:"sort"`
	Children []MenuItem `json:"children"`
}

// MenuList 是菜单树。
type MenuList struct {
	List []MenuItem `json:"list"`
}
