package model

import "time"

// AdminUserRole 对应 admin_user_role 关联表。
type AdminUserRole struct {
	ID          int64     `orm:"id"`
	TenantID    int64     `orm:"tenant_id"`
	AdminUserID int64     `orm:"admin_user_id"`
	RoleID      int64     `orm:"role_id"`
	CreatedAt   time.Time `orm:"created_at"`
	UpdatedAt   time.Time `orm:"updated_at"`
}
