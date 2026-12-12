package adminusers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	apiu "recruit/server/api/v1/adminuser"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authmod "recruit/server/internal/modules/auth"
	repo "recruit/server/internal/repository/adminuser"
	permissionrepo "recruit/server/internal/repository/permission"
	resp "recruit/server/internal/response"
)

const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

var mobilePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)
var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{2,39}$`)

var userStatuses = map[string]bool{"active": true, "disabled": true, "locked": true}

var passwordAlphabet = []rune("abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789")

// Service 是后台账号域的业务实现。
type Service struct{}

func NewService() *Service { return &Service{} }

// ListUsers 返回账号分页。
func (s *Service) ListUsers(ctx context.Context, keyword string, roleID int64, status string, page, pageSize int) (*apiu.Page, error) {
	if status != "" && !userStatuses[status] {
		return nil, errValidation([]apiu.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 取值不合法"}})
	}
	page, pageSize = consts.NormalizePage(page, pageSize)
	rows, total, err := repo.ListUsers(ctx, repo.UserFilter{
		Keyword:  strings.TrimSpace(keyword),
		RoleID:   roleID,
		Status:   status,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号查询失败")
	}
	items, err := s.toUsers(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &apiu.Page{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetUser 返回账号详情。
func (s *Service) GetUser(ctx context.Context, id int64) (*apiu.User, error) {
	row, err := repo.GetUser(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "账号不存在")
	}
	items, err := s.toUsers(ctx, []model.AdminUser{*row})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

// CreateUser 新建账号。
func (s *Service) CreateUser(ctx context.Context, req apiu.CreateRequest) (*apiu.CreateResult, error) {
	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)
	var fields []apiu.FieldError
	if !mobilePattern.MatchString(username) {
		fields = append(fields, apiu.FieldError{Field: "username", Code: "invalid_format", Message: "username 需为 11 位手机号"})
	}
	checkText(&fields, "name", name, 2, 40)
	if !mobilePattern.MatchString(phone) {
		fields = append(fields, apiu.FieldError{Field: "phone", Code: "invalid_format", Message: "phone 需为 11 位手机号"})
	}
	var email *string
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		value := strings.TrimSpace(*req.Email)
		if !emailPattern.MatchString(value) {
			fields = append(fields, apiu.FieldError{Field: "email", Code: "invalid_format", Message: "email 格式不正确"})
		}
		email = &value
	}
	providedPassword := ""
	if req.Password != nil && *req.Password != "" {
		providedPassword = *req.Password
		if len(providedPassword) < 8 || len(providedPassword) > 64 {
			fields = append(fields, apiu.FieldError{Field: "password", Code: "out_of_range", Message: "password 需在 8 到 64 位之间"})
		}
	}
	if len(req.RoleIDs) == 0 {
		fields = append(fields, apiu.FieldError{Field: "role_ids", Code: "required", Message: "role_ids 至少一个"})
	}
	roleIDs, err := s.validRoleIDs(ctx, req.RoleIDs)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 && len(roleIDs) == 0 && len(req.RoleIDs) > 0 {
		fields = append(fields, apiu.FieldError{Field: "role_ids", Code: "not_found", Message: "角色不存在或已停用"})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}

	exists, err := repo.UsernameExists(ctx, username, 0)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号查询失败")
	}
	if exists {
		return nil, resp.NewError(consts.CodeConflict, "登录名已存在")
	}

	initialPassword := ""
	if providedPassword == "" {
		initialPassword, err = randomPassword(12)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "密码生成失败")
		}
	} else {
		initialPassword = providedPassword
	}
	hash, err := authmod.HashPassword(initialPassword)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "密码处理失败")
	}

	data := map[string]any{
		"username":      username,
		"password_hash": hash,
		"name":          name,
		"phone":         phone,
		"role_id":       roleIDs[0],
		"status":        "active",
	}
	if email != nil {
		data["email"] = *email
	}
	id, err := repo.CreateUser(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号写入失败")
	}
	if err := repo.ReplaceUserRoles(ctx, id, roleIDs); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色写入失败")
	}
	permissionrepo.InvalidateCache(ctx)

	user, err := s.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	result := &apiu.CreateResult{User: *user}
	if req.Password == nil || *req.Password == "" {
		result.InitialPassword = &initialPassword
	}
	return result, nil
}

// UpdateUser 修改账号。
func (s *Service) UpdateUser(ctx context.Context, id int64, req apiu.UpdateRequest) (*apiu.User, error) {
	row, err := repo.GetUser(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "账号不存在")
	}
	if req.RoleIDs != nil && adminID(ctx) == id {
		return nil, resp.NewError(consts.CodeForbidden, "不能修改自己的角色")
	}

	data := map[string]any{}
	var fields []apiu.FieldError
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		checkText(&fields, "name", name, 2, 40)
		data["name"] = name
	}
	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if !mobilePattern.MatchString(phone) {
			fields = append(fields, apiu.FieldError{Field: "phone", Code: "invalid_format", Message: "phone 需为 11 位手机号"})
		}
		data["phone"] = phone
	}
	if req.Email != nil {
		value := strings.TrimSpace(*req.Email)
		if value != "" && !emailPattern.MatchString(value) {
			fields = append(fields, apiu.FieldError{Field: "email", Code: "invalid_format", Message: "email 格式不正确"})
		}
		data["email"] = value
	}
	var roleIDs []int64
	if req.RoleIDs != nil {
		if len(*req.RoleIDs) == 0 {
			fields = append(fields, apiu.FieldError{Field: "role_ids", Code: "required", Message: "role_ids 至少一个"})
		}
		roleIDs, err = s.validRoleIDs(ctx, *req.RoleIDs)
		if err != nil {
			return nil, err
		}
		if len(fields) == 0 && len(roleIDs) == 0 && len(*req.RoleIDs) > 0 {
			fields = append(fields, apiu.FieldError{Field: "role_ids", Code: "not_found", Message: "角色不存在或已停用"})
		}
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if req.RoleIDs != nil {
		data["role_id"] = roleIDs[0]
	}
	if len(data) > 0 {
		if err := repo.UpdateUser(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "账号更新失败")
		}
	}
	if req.RoleIDs != nil {
		if err := repo.ReplaceUserRoles(ctx, id, roleIDs); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "角色更新失败")
		}
	}
	permissionrepo.InvalidateCache(ctx)
	return s.GetUser(ctx, id)
}

// SetStatus 启用或停用账号。
func (s *Service) SetStatus(ctx context.Context, id int64, req apiu.StatusRequest) (*apiu.User, error) {
	status := strings.TrimSpace(req.Status)
	if status != "active" && status != "disabled" {
		return nil, errValidation([]apiu.FieldError{{Field: "status", Code: "invalid_enum", Message: "status 只能是 active 或 disabled"}})
	}
	if req.Reason != nil && len([]rune(*req.Reason)) > 255 {
		return nil, errValidation([]apiu.FieldError{{Field: "reason", Code: "too_long", Message: "reason 最多 255 字"}})
	}
	row, err := repo.GetUser(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "账号不存在")
	}
	if status == "disabled" {
		if adminID(ctx) == id {
			return nil, resp.NewError(consts.CodeConflict, "不能停用自己")
		}
		system, err := s.userHasSystemRole(ctx, id)
		if err != nil {
			return nil, err
		}
		if system {
			count, err := repo.ActiveSystemAdminCount(ctx)
			if err != nil {
				return nil, resp.NewError(consts.CodeInternal, "超级管理员统计失败")
			}
			if count <= 1 {
				return nil, resp.NewError(consts.CodeConflict, "不能停用最后一个超级管理员")
			}
		}
	}
	if err := repo.UpdateUser(ctx, id, map[string]any{"status": status}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "账号更新失败")
	}
	permissionrepo.InvalidateCache(ctx)
	return s.GetUser(ctx, id)
}

// ListRoles 返回全部角色。
func (s *Service) ListRoles(ctx context.Context) (*apiu.RoleList, error) {
	rows, err := repo.ListRoles(ctx)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	items, err := s.toRoles(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &apiu.RoleList{List: items}, nil
}

// GetRole 返回角色详情。
func (s *Service) GetRole(ctx context.Context, id int64) (*apiu.Role, error) {
	row, err := repo.GetRole(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "角色不存在")
	}
	items, err := s.toRoles(ctx, []model.AdminRole{*row})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

// CreateRole 新建角色。
func (s *Service) CreateRole(ctx context.Context, req apiu.RoleRequest) (*apiu.Role, error) {
	var fields []apiu.FieldError
	code := ""
	if req.Code == nil || strings.TrimSpace(*req.Code) == "" {
		fields = append(fields, apiu.FieldError{Field: "code", Code: "required", Message: "code 必填"})
	} else {
		code = strings.TrimSpace(*req.Code)
		if !codePattern.MatchString(code) {
			fields = append(fields, apiu.FieldError{Field: "code", Code: "invalid_format", Message: "code 需为 3-40 位小写字母、数字或下划线"})
		}
	}
	name := ""
	if req.Name == nil {
		fields = append(fields, apiu.FieldError{Field: "name", Code: "required", Message: "name 必填"})
	} else {
		name = strings.TrimSpace(*req.Name)
		checkText(&fields, "name", name, 2, 40)
	}
	var description *string
	if req.Description != nil {
		value := strings.TrimSpace(*req.Description)
		if len([]rune(value)) > 255 {
			fields = append(fields, apiu.FieldError{Field: "description", Code: "too_long", Message: "description 最多 255 字"})
		}
		description = &value
	}
	codes := normalizePermissions(req.PermissionCodes)
	if bad := invalidPermission(codes); bad != "" {
		fields = append(fields, apiu.FieldError{Field: "permission_codes", Code: "unknown_code", Message: "未知权限码：" + bad})
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	exists, err := repo.RoleCodeExists(ctx, code, 0)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	if exists {
		return nil, resp.NewError(consts.CodeConflict, "角色编码已存在")
	}

	data := map[string]any{
		"code":            code,
		"name":            name,
		"permission_json": marshalPermissions(codes),
		"status":          "enabled",
		"is_system":       0,
	}
	if description != nil {
		data["description"] = *description
	}
	id, err := repo.CreateRole(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色写入失败")
	}
	permissionrepo.InvalidateCache(ctx)
	return s.GetRole(ctx, id)
}

// UpdateRole 修改角色。
func (s *Service) UpdateRole(ctx context.Context, id int64, req apiu.RoleRequest) (*apiu.Role, error) {
	row, err := repo.GetRole(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "角色不存在")
	}

	data := map[string]any{}
	var fields []apiu.FieldError
	code := ""
	if req.Code != nil {
		code = strings.TrimSpace(*req.Code)
		if !codePattern.MatchString(code) {
			fields = append(fields, apiu.FieldError{Field: "code", Code: "invalid_format", Message: "code 需为 3-40 位小写字母、数字或下划线"})
		} else if row.IsSystem == 1 && code != row.Code {
			return nil, resp.NewError(consts.CodeConflict, "系统角色不可修改编码")
		} else {
			data["code"] = code
		}
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		checkText(&fields, "name", name, 2, 40)
		data["name"] = name
	}
	if req.Description != nil {
		value := strings.TrimSpace(*req.Description)
		if len([]rune(value)) > 255 {
			fields = append(fields, apiu.FieldError{Field: "description", Code: "too_long", Message: "description 最多 255 字"})
		}
		data["description"] = value
	}
	if req.PermissionCodes != nil {
		codes := normalizePermissions(req.PermissionCodes)
		if bad := invalidPermission(codes); bad != "" {
			fields = append(fields, apiu.FieldError{Field: "permission_codes", Code: "unknown_code", Message: "未知权限码：" + bad})
		}
		data["permission_json"] = marshalPermissions(codes)
	}
	if len(fields) > 0 {
		return nil, errValidation(fields)
	}
	if code != "" && code != row.Code {
		exists, err := repo.RoleCodeExists(ctx, code, id)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
		}
		if exists {
			return nil, resp.NewError(consts.CodeConflict, "角色编码已存在")
		}
	}
	if len(data) > 0 {
		if err := repo.UpdateRole(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "角色更新失败")
		}
	}
	permissionrepo.InvalidateCache(ctx)
	return s.GetRole(ctx, id)
}

// DeleteRole 删除自定义角色；内置角色与仍被账号使用的角色不可删除。
func (s *Service) DeleteRole(ctx context.Context, id int64) error {
	row, err := repo.GetRole(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "角色不存在")
	}
	if row.IsSystem == 1 {
		return resp.NewError(consts.CodeConflict, "内置角色不可删除")
	}
	count, err := repo.RoleUserCount(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "角色账号占用检查失败")
	}
	if count > 0 {
		return resp.NewError(consts.CodeConflict, fmt.Sprintf("该角色下仍有 %d 个账号，请先调整账号角色", count))
	}
	if err := repo.DeleteRole(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "角色删除失败")
	}
	permissionrepo.InvalidateCache(ctx)
	return nil
}

// PermissionTree 返回后台权限树。
func (s *Service) PermissionTree(ctx context.Context) (*apiu.PermissionTree, error) {
	children := map[string][]consts.PermissionDef{}
	for _, def := range consts.PermissionCatalog {
		if def.Scope != consts.ScopeAdmin {
			continue
		}
		children[def.Parent] = append(children[def.Parent], def)
	}
	for key := range children {
		sort.Slice(children[key], func(i, j int) bool {
			if children[key][i].Sort != children[key][j].Sort {
				return children[key][i].Sort < children[key][j].Sort
			}
			return children[key][i].Code < children[key][j].Code
		})
	}
	var build func(parent string) []apiu.PermissionNode
	build = func(parent string) []apiu.PermissionNode {
		nodes := make([]apiu.PermissionNode, 0, len(children[parent]))
		for _, def := range children[parent] {
			node := apiu.PermissionNode{Code: def.Code, Name: def.Name, Type: def.Type}
			node.Children = build(def.Code)
			nodes = append(nodes, node)
		}
		return nodes
	}
	return &apiu.PermissionTree{List: build("")}, nil
}

// Menus 返回当前账号可见的菜单树。
func (s *Service) Menus(ctx context.Context) (*apiu.MenuList, error) {
	allowed := map[string]bool{}
	if id := adminID(ctx); id > 0 {
		codes, _, err := permissionrepo.CodesForPrincipal(ctx, id, false)
		if err == nil {
			for _, code := range codes {
				allowed[code] = true
			}
		}
	}
	if allowed["*"] {
		for _, def := range consts.PermissionCatalog {
			allowed[def.Code] = true
		}
	}
	return &apiu.MenuList{List: filterMenus(menuTree(), allowed)}, nil
}

func (s *Service) toUsers(ctx context.Context, rows []model.AdminUser) ([]apiu.User, error) {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	roles, err := repo.RolesForUsers(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色读取失败")
	}
	items := make([]apiu.User, 0, len(rows))
	for _, row := range rows {
		item := apiu.User{
			ID:          row.ID,
			Username:    row.Username,
			Name:        row.Name,
			Phone:       optionalString(row.Phone),
			Email:       optionalString(row.Email),
			Status:      row.Status,
			Roles:       []apiu.UserRole{},
			LastLoginAt: formatTimePtr(row.LastLoginAt),
			CreatedAt:   formatTime(row.CreatedAt),
		}
		for _, role := range roles[row.ID] {
			item.Roles = append(item.Roles, apiu.UserRole{ID: role.ID, Code: role.Code, Name: role.Name})
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) toRoles(ctx context.Context, rows []model.AdminRole) ([]apiu.Role, error) {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counts, err := repo.RoleUserCounts(ctx, ids)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色账号数统计失败")
	}
	items := make([]apiu.Role, 0, len(rows))
	for _, row := range rows {
		items = append(items, apiu.Role{
			ID:              row.ID,
			Code:            row.Code,
			Name:            row.Name,
			Description:     optionalStringPtr(row.Description),
			IsSystem:        row.IsSystem == 1,
			UserCount:       counts[row.ID],
			PermissionCodes: authn.ParsePermissionJSON(row.PermissionJSON),
			CreatedAt:       formatTime(row.CreatedAt),
		})
	}
	return items, nil
}

func (s *Service) validRoleIDs(ctx context.Context, ids []int64) ([]int64, error) {
	unique := make([]int64, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return nil, nil
	}
	roles, err := repo.RolesByIDs(ctx, unique)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "角色查询失败")
	}
	valid := make([]int64, 0, len(roles))
	for _, role := range roles {
		if role.Status == "enabled" {
			valid = append(valid, role.ID)
		}
	}
	return valid, nil
}

func (s *Service) userHasSystemRole(ctx context.Context, userID int64) (bool, error) {
	roles, err := repo.RolesForUsers(ctx, []int64{userID})
	if err != nil {
		return false, resp.NewError(consts.CodeInternal, "角色读取失败")
	}
	for _, role := range roles[userID] {
		if role.IsSystem == 1 {
			return true, nil
		}
	}
	return false, nil
}

func normalizePermissions(codes *[]string) []string {
	if codes == nil {
		return []string{}
	}
	seen := map[string]bool{}
	result := make([]string, 0, len(*codes))
	for _, code := range *codes {
		code = strings.TrimSpace(code)
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		result = append(result, code)
	}
	return result
}

func invalidPermission(codes []string) string {
	for _, code := range codes {
		if code == "*" || consts.IsKnownPermission(code) {
			continue
		}
		return code
	}
	return ""
}

func marshalPermissions(codes []string) string {
	raw, err := json.Marshal(codes)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

type menuDef struct {
	ID       int64
	Name     string
	Path     string
	Icon     string
	Sort     int
	Perm     string
	Children []menuDef
}

func menuTree() []menuDef {
	return []menuDef{
		{ID: 1, Name: "工作台", Path: "/dashboard", Icon: "dashboard", Sort: 10, Perm: consts.PermDashboard},
		{ID: 2, Name: "招聘管理", Path: "/recruit", Icon: "briefcase", Sort: 20, Children: []menuDef{
			{ID: 21, Name: "职位管理", Path: "/recruit/jobs", Sort: 10, Perm: consts.PermJobPostList},
			{ID: 22, Name: "简历管理", Path: "/recruit/resumes", Sort: 20, Perm: consts.PermResumeList},
			{ID: 23, Name: "投递管理", Path: "/recruit/applications", Sort: 30, Perm: consts.PermApplicationList},
			{ID: 24, Name: "面试管理", Path: "/recruit/interviews", Sort: 40, Perm: consts.PermInterviewList},
			{ID: 25, Name: "求职者管理", Path: "/recruit/job-seekers", Sort: 50, Perm: consts.PermUserList},
		}},
		{ID: 3, Name: "企业管理", Path: "/recruit/companies", Icon: "building", Sort: 30, Perm: consts.PermCompanyList},
		{ID: 4, Name: "内容运营", Path: "/content", Icon: "file-text", Sort: 40, Children: []menuDef{
			{ID: 41, Name: "资讯管理", Path: "/content/articles", Sort: 10, Perm: consts.PermArticleRead},
			{ID: 42, Name: "招聘会", Path: "/content/job-fairs", Sort: 20, Perm: consts.PermJobFairRead},
			{ID: 43, Name: "内容审核", Path: "/content/moderation", Sort: 30, Perm: consts.PermModerationQueue},
			{ID: 44, Name: "广告位", Path: "/content/banners", Sort: 40, Perm: consts.PermBannerList},
			{ID: 45, Name: "直播管理", Path: "/content/live-rooms", Sort: 50, Perm: consts.PermLiveRoomRead},
			{ID: 46, Name: "红包活动", Path: "/content/red-packets", Sort: 60, Perm: consts.PermRedPacketRead},
			{ID: 47, Name: "公告管理", Path: "/content/announcements", Sort: 70, Perm: consts.PermNotice},
			{ID: 48, Name: "分销记录", Path: "/content/distribution", Sort: 80, Perm: consts.PermDistributionRead},
		}},
		{ID: 6, Name: "交易管理", Path: "/finance", Icon: "wallet", Sort: 50, Children: []menuDef{
			{ID: 61, Name: "订单管理", Path: "/finance/orders", Sort: 10, Perm: consts.PermOrderList},
			{ID: 62, Name: "发票管理", Path: "/finance/invoices", Sort: 20, Perm: consts.PermInvoiceList},
			{ID: 63, Name: "套餐与订阅", Path: "/finance/plans", Sort: 30, Perm: consts.PermPackageList},
		}},
		{ID: 7, Name: "客户服务", Path: "/service", Icon: "chat-dot-round", Sort: 60, Children: []menuDef{
			{ID: 71, Name: "意见反馈", Path: "/service/feedback", Sort: 10, Perm: consts.PermFeedbackList},
			{ID: 72, Name: "举报投诉", Path: "/service/complaints", Sort: 20, Perm: consts.PermComplaintList},
		}},
		{ID: 5, Name: "系统设置", Path: "/system", Icon: "settings", Sort: 70, Children: []menuDef{
			{ID: 51, Name: "账号管理", Path: "/system/users", Sort: 10, Perm: consts.PermAdminUserRead},
			{ID: 52, Name: "角色权限", Path: "/system/roles", Sort: 20, Perm: consts.PermRoleRead},
			{ID: 53, Name: "协议管理", Path: "/content/agreements", Sort: 30, Perm: consts.PermAgreementRead},
			{ID: 54, Name: "消息推送", Path: "/system/notifications", Sort: 40, Perm: consts.PermNotificationSend},
			{ID: 55, Name: "通知模板", Path: "/system/notification-templates", Sort: 50, Perm: consts.PermNotificationTemplate},
			{ID: 56, Name: "数据字典", Path: "/system/dictionaries", Sort: 60, Perm: consts.PermDictionary},
			{ID: 57, Name: "参数设置", Path: "/system/settings", Sort: 70, Perm: consts.PermSetting},
			{ID: 58, Name: "操作日志", Path: "/system/audit-logs", Sort: 80, Perm: consts.PermAuditLog},
			{ID: 59, Name: "敏感词", Path: "/system/sensitive-words", Sort: 90, Perm: consts.PermSensitiveWordRead},
			{ID: 60, Name: "文件库", Path: "/system/files", Sort: 95, Perm: consts.PermFileList},
		}},
	}
}

func filterMenus(defs []menuDef, allowed map[string]bool) []apiu.MenuItem {
	items := make([]apiu.MenuItem, 0, len(defs))
	for _, def := range defs {
		permitted := def.Perm == "" || allowed[def.Perm]
		if !permitted {
			continue
		}
		children := filterMenus(def.Children, allowed)
		if def.Perm == "" && len(children) == 0 && len(def.Children) > 0 {
			continue
		}
		item := apiu.MenuItem{
			ID:       def.ID,
			Name:     def.Name,
			Path:     def.Path,
			Sort:     def.Sort,
			Children: children,
		}
		if def.Icon != "" {
			icon := def.Icon
			item.Icon = &icon
		}
		items = append(items, item)
	}
	return items
}

func checkText(fields *[]apiu.FieldError, field, value string, min, max int) {
	n := len([]rune(value))
	if n < min || n > max {
		*fields = append(*fields, apiu.FieldError{Field: field, Code: "out_of_range", Message: fmt.Sprintf("%s 需在 %d 到 %d 字之间", field, min, max)})
	}
}

func randomPassword(length int) (string, error) {
	var builder strings.Builder
	max := big.NewInt(int64(len(passwordAlphabet)))
	for i := 0; i < length; i++ {
		index, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		builder.WriteRune(passwordAlphabet[index.Int64()])
	}
	return builder.String(), nil
}

func adminID(ctx context.Context) int64 {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return 0
	}
	id, err := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.In(cst).Format(time.RFC3339)
}

func formatTimePtr(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	formatted := value.In(cst).Format(time.RFC3339)
	return &formatted
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func optionalStringPtr(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func errValidation(fields []apiu.FieldError) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", map[string]any{"errors": fields})
}
