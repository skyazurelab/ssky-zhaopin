// Package platform 实现平台管理端：租户、域名、套餐、配额、订阅、微信配置、代登录与审计。
package platform

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	apip "recruit/server/api/v1/platform"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authmodule "recruit/server/internal/modules/auth"
	permissionrepo "recruit/server/internal/repository/permission"
	repo "recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	"recruit/server/internal/secretbox"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const dbLayout = "2006-01-02 15:04:05"

var cstZone = time.FixedZone("CST", 8*3600)

var (
	tenantCodeRe  = regexp.MustCompile(`^[a-z][a-z0-9-]{2,39}$`)
	packageCodeRe = regexp.MustCompile(`^[a-z][a-z0-9_]{2,39}$`)
	mobileRe      = regexp.MustCompile(`^1[3-9]\d{9}$`)
	hostRe        = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
)

// Service 是平台域业务入口。
type Service struct{}

// NewService 构造平台业务。
func NewService() *Service { return &Service{} }

func nowDB() string { return time.Now().UTC().Format(dbLayout) }

func toDB(t time.Time) string { return t.UTC().Format(dbLayout) }

func formatOut(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbLayout, raw, time.UTC)
	if err != nil {
		return raw
	}
	return parsed.In(cstZone).Format(time.RFC3339)
}

func formatOutPtr(raw *string) *string {
	if raw == nil {
		return nil
	}
	value := formatOut(*raw)
	if value == "" {
		return nil
	}
	return &value
}

func parseInputTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return parsed, nil
	}
	return time.ParseInLocation(dbLayout, raw, time.UTC)
}

func ptrString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func intPtrOrNil(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
}

func int64PtrOrNil(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func pageOf(page, pageSize int) (int, int) {
	return consts.NormalizePage(page, pageSize)
}

func validationError(items []map[string]string) *resp.Error {
	return resp.NewErrorData(consts.CodeUnprocessable, "参数校验失败", items)
}

func fieldError(field, code, message string) map[string]string {
	return map[string]string{"field": field, "code": code, "message": message}
}

func runeLen(value string) int { return len([]rune(value)) }

func maskMobile(mobile string) string {
	mobile = strings.TrimSpace(mobile)
	if len(mobile) < 7 {
		return mobile
	}
	return mobile[:3] + "****" + mobile[len(mobile)-4:]
}

func randomHex(bytes int) string {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return trace.New()
	}
	return hex.EncodeToString(buf)
}

func randomPassword() string {
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "Init" + randomHex(6)
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf)
}

func baseDomain(ctx context.Context) string {
	value, err := g.Cfg().Get(ctx, "platform.baseDomain", "example.com")
	if err != nil || value == nil || value.IsNil() || strings.TrimSpace(value.String()) == "" {
		return "example.com"
	}
	return strings.Trim(strings.ToLower(value.String()), ".")
}

func domainVerifyMock(ctx context.Context) bool {
	value, err := g.Cfg().Get(ctx, "platform.domainVerifyMock", false)
	if err != nil || value == nil || value.IsNil() {
		return false
	}
	return value.Bool()
}

func normalizeHost(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.TrimPrefix(raw, "http://")
	raw = strings.TrimPrefix(raw, "https://")
	if index := strings.IndexAny(raw, "/?#"); index >= 0 {
		raw = raw[:index]
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	return strings.TrimSuffix(raw, ".")
}

func contractTenantStatus(status string) string {
	switch status {
	case consts.TenantStatusProvisioning, consts.TenantStatusActive, consts.TenantStatusGrace,
		consts.TenantStatusFrozen, consts.TenantStatusDisabled, consts.TenantStatusArchived:
		return status
	default:
		return consts.TenantStatusActive
	}
}

func contractSubscriptionStatus(status string) *string {
	var value string
	switch status {
	case "trial", "active", "grace":
		value = "active"
	case "expired", "frozen":
		value = "expired"
	case "cancelled":
		value = "cancelled"
	default:
		return nil
	}
	return &value
}

func subscriptionStatuses(raw string) ([]string, bool) {
	switch strings.TrimSpace(raw) {
	case "":
		return nil, true
	case "active":
		return []string{"trial", "active", "grace"}, true
	case "expired":
		return []string{"expired", "frozen"}, true
	case "cancelled":
		return []string{"cancelled"}, true
	default:
		return nil, false
	}
}

func (s *Service) operator(ctx context.Context) apip.OperatorSummary {
	principal, _ := authn.PrincipalFrom(ctx)
	id, _ := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64)
	result := apip.OperatorSummary{ID: id, Nickname: "平台管理员"}
	row, err := repo.FindAdmin(ctx, 0, id)
	if err == nil && row != nil {
		if strings.TrimSpace(row.Name) != "" {
			result.Nickname = row.Name
		} else if strings.TrimSpace(row.Username) != "" {
			result.Nickname = row.Username
		}
		result.MobileMasked = ptrString(maskMobile(row.Phone))
	}
	return result
}

func (s *Service) audit(ctx context.Context, action, targetType, targetID string, detail map[string]any, ip, userAgent string) {
	operator := s.operator(ctx)
	payload := ""
	if detail != nil {
		if raw, err := json.Marshal(detail); err == nil {
			payload = string(raw)
		}
	}
	err := repo.CreateAudit(ctx, g.Map{
		"operator_id":   operator.ID,
		"operator_name": operator.Nickname,
		"action":        action,
		"target_type":   targetType,
		"target_id":     targetID,
		"detail_json":   payload,
		"ip":            ip,
		"user_agent":    userAgent,
	})
	if err != nil {
		g.Log().Warningf(ctx, "write platform audit %s failed: %v", action, err)
	}
}

func (s *Service) buildTenants(ctx context.Context, rows []model.Tenant) ([]apip.Tenant, error) {
	result := make([]apip.Tenant, 0, len(rows))
	if len(rows) == 0 {
		return result, nil
	}
	ids := make([]int64, 0, len(rows))
	packageIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		if row.PackageID > 0 {
			packageIDs = append(packageIDs, row.PackageID)
		}
	}
	packages, err := repo.PackagesByIDs(ctx, packageIDs)
	if err != nil {
		return nil, err
	}
	subs, err := repo.LatestSubscriptions(ctx, ids)
	if err != nil {
		return nil, err
	}
	domainCounts, err := repo.CountByTenant(ctx, "tenant_domain", ids)
	if err != nil {
		return nil, err
	}
	adminCounts, err := repo.CountByTenant(ctx, "admin_user", ids)
	if err != nil {
		return nil, err
	}
	companyCounts, err := repo.CountByTenant(ctx, "company", ids)
	if err != nil {
		return nil, err
	}
	userCounts, err := repo.CountByTenant(ctx, "user", ids)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		item := apip.Tenant{
			ID:             row.ID,
			Code:           row.Code,
			Name:           row.Name,
			Status:         contractTenantStatus(row.Status),
			ContactName:    ptrString(row.ContactName),
			ContactPhone:   ptrString(row.ContactMobile),
			Remark:         ptrString(row.Remark),
			PrimaryDomain:  ptrString(row.PrimaryDomain),
			DomainCount:    domainCounts[row.ID],
			AdminCount:     adminCounts[row.ID],
			CompanyCount:   companyCounts[row.ID],
			UserCount:      userCounts[row.ID],
			DisabledReason: ptrString(row.DisabledReason),
			CreatedAt:      formatOut(row.CreatedAt),
			UpdatedAt:      formatOut(row.UpdatedAt),
		}
		if row.PackageID > 0 {
			item.PackageID = int64PtrOrNil(row.PackageID)
			if pkg, ok := packages[row.PackageID]; ok {
				item.PackageName = ptrString(pkg.Name)
			}
		}
		if sub, ok := subs[row.ID]; ok {
			item.SubscriptionStatus = contractSubscriptionStatus(sub.Status)
			item.SubscriptionEndAt = formatOutPtr(sub.EndAt)
			if item.PackageID == nil {
				item.PackageID = int64PtrOrNil(sub.PackageID)
			}
		}
		result = append(result, item)
	}
	return result, nil
}

// ListTenants 返回租户分页。
func (s *Service) ListTenants(ctx context.Context, keyword, status string, packageID int64, page, pageSize int) (apip.TenantPage, error) {
	status = strings.TrimSpace(status)
	if status != "" {
		valid := false
		for _, value := range []string{
			consts.TenantStatusProvisioning, consts.TenantStatusActive, consts.TenantStatusGrace,
			consts.TenantStatusFrozen, consts.TenantStatusDisabled, consts.TenantStatusArchived,
		} {
			if status == value {
				valid = true
				break
			}
		}
		if !valid {
			return apip.TenantPage{}, validationError([]map[string]string{fieldError("status", "invalid_enum", "status 取值不合法")})
		}
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListTenants(ctx, repo.TenantFilter{
		Keyword: keyword, Status: status, PackageID: packageID, Page: page, PageSize: pageSize,
	})
	if err != nil {
		return apip.TenantPage{}, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	list, err := s.buildTenants(ctx, rows)
	if err != nil {
		return apip.TenantPage{}, resp.NewError(consts.CodeInternal, "租户数据组装失败")
	}
	return apip.TenantPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetTenant 返回租户详情。
func (s *Service) GetTenant(ctx context.Context, id int64) (*apip.Tenant, error) {
	row, err := repo.GetTenant(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	list, err := s.buildTenants(ctx, []model.Tenant{*row})
	if err != nil || len(list) == 0 {
		return nil, resp.NewError(consts.CodeInternal, "租户数据组装失败")
	}
	return &list[0], nil
}

// CreateTenant 开通租户：租户、默认管理员、初始订阅、配额与默认域名一次写入。
func (s *Service) CreateTenant(ctx context.Context, req apip.TenantCreateRequest, ip, userAgent string) (*apip.TenantCreateResult, error) {
	errs := make([]map[string]string, 0)
	name := strings.TrimSpace(req.Name)
	if runeLen(name) < 2 || runeLen(name) > 80 {
		errs = append(errs, fieldError("name", "invalid_length", "name 长度需为 2-80"))
	}
	code := strings.ToLower(strings.TrimSpace(req.Code))
	if !tenantCodeRe.MatchString(code) {
		errs = append(errs, fieldError("code", "invalid_format", "code 需小写字母开头，可含数字与连字符，长度 3-40"))
	}
	contactName := strings.TrimSpace(req.ContactName)
	contactPhone := strings.TrimSpace(req.ContactPhone)
	if contactPhone != "" && !mobileRe.MatchString(contactPhone) {
		errs = append(errs, fieldError("contact_phone", "invalid_format", "contact_phone 不是合法手机号"))
	}
	adminName := strings.TrimSpace(req.AdminName)
	if runeLen(adminName) < 2 || runeLen(adminName) > 40 {
		errs = append(errs, fieldError("admin_name", "invalid_length", "admin_name 长度需为 2-40"))
	}
	adminPhone := strings.TrimSpace(req.AdminPhone)
	if !mobileRe.MatchString(adminPhone) {
		errs = append(errs, fieldError("admin_phone", "invalid_format", "admin_phone 不是合法手机号"))
	}
	if req.AdminPassword != "" && (len(req.AdminPassword) < 8 || len(req.AdminPassword) > 64) {
		errs = append(errs, fieldError("admin_password", "invalid_length", "admin_password 长度需为 8-64"))
	}
	if len(errs) > 0 {
		return nil, validationError(errs)
	}

	existing, err := repo.FindTenantByCodeAny(ctx, code)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户编码查重失败")
	}
	if existing != nil {
		return nil, resp.NewError(consts.CodeConflict, "租户编码已存在")
	}

	var pkg *model.Package
	if req.PackageID != nil {
		pkg, err = repo.GetPackage(ctx, *req.PackageID)
		if err != nil {
			return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
		}
		if pkg == nil || pkg.Status != "enabled" {
			return nil, validationError([]map[string]string{fieldError("package_id", "not_found", "套餐不存在或已下架")})
		}
	} else {
		list, listErr := repo.EnabledPackages(ctx)
		if listErr != nil {
			return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
		}
		if len(list) == 0 {
			return nil, resp.NewError(consts.CodeConflict, "没有可用的套餐模板")
		}
		pkg = &list[0]
	}

	plain := req.AdminPassword
	generated := false
	if strings.TrimSpace(plain) == "" {
		plain = randomPassword()
		generated = true
	}
	hash, err := authmodule.HashPassword(plain)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "密码生成失败")
	}

	now := time.Now().UTC()
	end := now.AddDate(0, 0, pkg.DurationDays)
	grace := end.AddDate(0, 0, 15)
	host := code + "." + baseDomain(ctx)
	nowValue := toDB(now)
	permissionJSON := `["*"]`

	bundle := repo.TenantBundle{
		Tenant: g.Map{
			"code":           code,
			"name":           name,
			"short_name":     truncate(name, 50),
			"status":         consts.TenantStatusActive,
			"package_id":     pkg.ID,
			"contact_name":   contactName,
			"contact_mobile": contactPhone,
			"primary_domain": host,
			"remark":         "",
			"expires_at":     toDB(end),
			"grace_until":    toDB(grace),
		},
		Role: g.Map{
			"name":            "超级管理员",
			"code":            "tenant_admin",
			"description":     "租户初始管理员，拥有全部后台权限",
			"is_system":       1,
			"permission_json": permissionJSON,
			"status":          "enabled",
		},
		Admin: g.Map{
			"username":      adminPhone,
			"password_hash": hash,
			"name":          adminName,
			"phone":         adminPhone,
			"status":        consts.AccountStatusActive,
		},
		Subscription: g.Map{
			"package_id":    pkg.ID,
			"status":        "active",
			"start_at":      nowValue,
			"end_at":        toDB(end),
			"grace_until":   toDB(grace),
			"auto_renew":    0,
			"source":        "system",
			"duration_days": pkg.DurationDays,
			"amount_cent":   0,
			"remark":        "开通租户",
		},
		Quotas: []g.Map{
			{"resource": "job_post", "limit_value": int64(pkg.JobPostLimit), "used_value": 0, "period": "total"},
			{"resource": "resume_view", "limit_value": int64(pkg.ResumeViewLimit), "used_value": 0, "period": "total"},
			{"resource": "boost", "limit_value": int64(pkg.BoostCount), "used_value": 0, "period": "total"},
			{"resource": "member", "limit_value": int64(pkg.MemberLimit), "used_value": 0, "period": "total"},
			{"resource": "storage_mb", "limit_value": 0, "used_value": 0, "period": "total"},
		},
		Domain: g.Map{
			"host":            host,
			"type":            "subdomain",
			"is_primary":      1,
			"verify_token":    "",
			"verified_at":     nowValue,
			"last_checked_at": nowValue,
			"ssl_status":      "pending",
			"status":          "verified",
			"last_error":      "",
		},
		Dictionaries: BuildDefaultDictionaryRows(),
	}

	tenantID, err := repo.CreateTenantBundle(ctx, bundle)
	if err != nil {
		g.Log().Errorf(ctx, "create tenant bundle: %v", err)
		return nil, resp.NewError(consts.CodeInternal, "租户开通失败")
	}

	row, err := repo.GetTenant(ctx, tenantID)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "租户读取失败")
	}
	list, err := s.buildTenants(ctx, []model.Tenant{*row})
	if err != nil || len(list) == 0 {
		return nil, resp.NewError(consts.CodeInternal, "租户数据组装失败")
	}
	result := apip.TenantCreateResult{
		Tenant:      list[0],
		DefaultHost: host,
		InitialAdmin: &apip.TenantInitialAdmin{
			Username: adminPhone,
			Phone:    adminPhone,
		},
	}
	if generated {
		result.InitialAdmin.InitialPassword = &plain
	}
	s.audit(ctx, "tenant.create", "tenant", strconv.FormatInt(tenantID, 10), map[string]any{
		"code": code, "name": name, "package_id": pkg.ID, "default_host": host,
	}, ip, userAgent)
	return &result, nil
}

// UpdateTenant 修改租户资料；编码不可改。
func (s *Service) UpdateTenant(ctx context.Context, id int64, req apip.TenantUpdateRequest, ip, userAgent string) (*apip.Tenant, error) {
	row, err := repo.GetTenant(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}

	data := g.Map{}
	detail := map[string]any{"before": map[string]any{}, "after": map[string]any{}}
	errs := make([]map[string]string, 0)
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if runeLen(name) < 2 || runeLen(name) > 80 {
			errs = append(errs, fieldError("name", "invalid_length", "name 长度需为 2-80"))
		} else {
			data["name"] = name
			detail["before"].(map[string]any)["name"] = row.Name
			detail["after"].(map[string]any)["name"] = name
		}
	}
	if req.ContactName != nil {
		value := strings.TrimSpace(*req.ContactName)
		data["contact_name"] = value
		detail["before"].(map[string]any)["contact_name"] = row.ContactName
		detail["after"].(map[string]any)["contact_name"] = value
	}
	if req.ContactPhone != nil {
		value := strings.TrimSpace(*req.ContactPhone)
		if value != "" && !mobileRe.MatchString(value) {
			errs = append(errs, fieldError("contact_phone", "invalid_format", "contact_phone 不是合法手机号"))
		} else {
			data["contact_mobile"] = value
			detail["before"].(map[string]any)["contact_phone"] = row.ContactMobile
			detail["after"].(map[string]any)["contact_phone"] = value
		}
	}
	if req.Remark != nil {
		value := strings.TrimSpace(*req.Remark)
		if runeLen(value) > 255 {
			errs = append(errs, fieldError("remark", "invalid_length", "remark 不能超过 255 字"))
		} else {
			data["remark"] = value
			detail["before"].(map[string]any)["remark"] = row.Remark
			detail["after"].(map[string]any)["remark"] = value
		}
	}
	if len(errs) > 0 {
		return nil, validationError(errs)
	}
	if len(data) > 0 {
		if _, err = repo.UpdateTenant(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "租户更新失败")
		}
		s.audit(ctx, "tenant.update", "tenant", strconv.FormatInt(id, 10), detail, ip, userAgent)
	}
	return s.GetTenant(ctx, id)
}

// DisableTenant 平台手工停用租户。
func (s *Service) DisableTenant(ctx context.Context, id int64, reason, ip, userAgent string) (*apip.TenantAction, error) {
	reason = strings.TrimSpace(reason)
	if runeLen(reason) < 2 || runeLen(reason) > 255 {
		return nil, validationError([]map[string]string{fieldError("reason", "invalid_length", "reason 长度需为 2-255")})
	}
	row, err := repo.GetTenant(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	if row.Status == consts.TenantStatusArchived {
		return nil, resp.NewError(consts.CodeConflict, "已归档租户不可停用")
	}
	if row.Status == consts.TenantStatusDisabled {
		return nil, resp.NewError(consts.CodeConflict, "租户已停用")
	}
	if _, err = repo.UpdateTenant(ctx, id, g.Map{
		"status":          consts.TenantStatusDisabled,
		"disabled_reason": reason,
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户停用失败")
	}
	s.audit(ctx, "tenant.disable", "tenant", strconv.FormatInt(id, 10), map[string]any{
		"before": map[string]any{"status": row.Status},
		"after":  map[string]any{"status": consts.TenantStatusDisabled},
		"reason": reason,
	}, ip, userAgent)
	return &apip.TenantAction{ID: id, Status: consts.TenantStatusDisabled}, nil
}

// EnableTenant 恢复被停用的租户。
func (s *Service) EnableTenant(ctx context.Context, id int64, ip, userAgent string) (*apip.TenantAction, error) {
	row, err := repo.GetTenant(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	if row.Status == consts.TenantStatusArchived {
		return nil, resp.NewError(consts.CodeConflict, "已归档租户不可恢复")
	}
	if row.Status != consts.TenantStatusDisabled {
		return nil, resp.NewError(consts.CodeConflict, "租户未停用")
	}
	if _, err = repo.UpdateTenant(ctx, id, g.Map{
		"status":          consts.TenantStatusActive,
		"disabled_reason": "",
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户启用失败")
	}
	s.audit(ctx, "tenant.enable", "tenant", strconv.FormatInt(id, 10), map[string]any{
		"before": map[string]any{"status": row.Status},
		"after":  map[string]any{"status": consts.TenantStatusActive},
	}, ip, userAgent)
	return &apip.TenantAction{ID: id, Status: consts.TenantStatusActive}, nil
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// ---------- 域名 ----------

func domainTypeOf(host, base string) string {
	if base != "" && strings.HasSuffix(host, "."+base) {
		return "subdomain"
	}
	return "custom"
}

func domainDTO(row model.TenantDomain) apip.Domain {
	kind := "custom"
	switch row.Type {
	case "subdomain", "sub", "primary":
		kind = "subdomain"
	}
	item := apip.Domain{
		ID:            row.ID,
		TenantID:      row.TenantID,
		Host:          row.Host,
		Type:          kind,
		Status:        row.Status,
		IsPrimary:     row.IsPrimary == 1,
		LastError:     ptrString(row.LastError),
		VerifiedAt:    formatOutPtr(row.VerifiedAt),
		LastCheckedAt: formatOutPtr(row.LastCheckedAt),
		CreatedAt:     formatOut(row.CreatedAt),
	}
	if strings.TrimSpace(row.VerifyToken) != "" {
		item.DNSRecord = &apip.DNSRecord{
			Type:  "TXT",
			Name:  "_recruit-verify." + row.Host,
			Value: "recruit-verify=" + row.VerifyToken,
		}
	}
	return item
}

// ListDomains 返回租户域名。
func (s *Service) ListDomains(ctx context.Context, tenantID int64) (apip.DomainList, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return apip.DomainList{}, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return apip.DomainList{}, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	rows, err := repo.ListDomains(ctx, tenantID)
	if err != nil {
		return apip.DomainList{}, resp.NewError(consts.CodeInternal, "域名查询失败")
	}
	list := make([]apip.Domain, 0, len(rows))
	for _, row := range rows {
		list = append(list, domainDTO(row))
	}
	return apip.DomainList{List: list}, nil
}

// CreateDomain 绑定租户域名。
func (s *Service) CreateDomain(ctx context.Context, tenantID int64, req apip.DomainCreateRequest, ip, userAgent string) (*apip.Domain, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	host := normalizeHost(req.Host)
	errs := make([]map[string]string, 0)
	if host == "" || len(host) > 253 || !hostRe.MatchString(host) || strings.Contains(host, "..") {
		errs = append(errs, fieldError("host", "invalid_format", "host 不是合法域名"))
	}
	if len(errs) > 0 {
		return nil, validationError(errs)
	}
	existing, err := repo.FindDomainByHost(ctx, host)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "域名查重失败")
	}
	if existing != nil {
		return nil, resp.NewError(consts.CodeConflict, "域名已被占用")
	}

	kind := domainTypeOf(host, baseDomain(ctx))
	now := nowDB()
	verified := kind == "subdomain"
	status := "pending"
	var verifiedAt any
	if verified {
		status = "verified"
		verifiedAt = now
	}
	if req.IsPrimary && !verified {
		return nil, validationError([]map[string]string{fieldError("is_primary", "not_verified", "只有已验证域名可设为主域名")})
	}
	if req.IsPrimary {
		if err = repo.ClearPrimaryDomain(ctx, tenantID, 0); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "主域名切换失败")
		}
	}
	id, err := repo.CreateDomain(ctx, g.Map{
		"tenant_id":       tenantID,
		"host":            host,
		"type":            kind,
		"is_primary":      boolInt(req.IsPrimary),
		"verify_token":    randomHex(16),
		"verified_at":     verifiedAt,
		"last_checked_at": verifiedAt,
		"ssl_status":      "pending",
		"status":          status,
		"last_error":      "",
	})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "域名绑定失败")
	}
	if req.IsPrimary {
		if _, err = repo.UpdateTenant(ctx, tenantID, g.Map{"primary_domain": host}); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "主域名更新失败")
		}
	}
	row, err := repo.GetDomain(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "域名读取失败")
	}
	s.audit(ctx, "domain.create", "tenant_domain", strconv.FormatInt(id, 10), map[string]any{
		"tenant_id": tenantID, "host": host, "type": kind, "is_primary": req.IsPrimary,
	}, ip, userAgent)
	item := domainDTO(*row)
	return &item, nil
}

// VerifyDomain 通过 DNS TXT 校验自定义域名。
func (s *Service) VerifyDomain(ctx context.Context, id int64, ip, userAgent string) (*apip.Domain, error) {
	row, err := repo.GetDomain(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "域名查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "域名不存在")
	}
	if row.Status == "verified" {
		item := domainDTO(*row)
		return &item, nil
	}
	expected := "recruit-verify=" + row.VerifyToken
	ok := false
	lastError := ""
	if values, lookupErr := net.LookupTXT("_recruit-verify." + row.Host); lookupErr == nil {
		for _, value := range values {
			if strings.TrimSpace(value) == expected {
				ok = true
				break
			}
		}
		if !ok {
			lastError = "TXT 记录未匹配"
		}
	} else {
		lastError = truncate(lookupErr.Error(), 255)
	}
	if domainVerifyMock(ctx) {
		ok = true
		lastError = ""
	}
	now := nowDB()
	if !ok {
		if _, err = repo.UpdateDomain(ctx, id, g.Map{
			"status":          "failed",
			"last_checked_at": now,
			"last_error":      lastError,
		}); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "域名状态更新失败")
		}
		s.audit(ctx, "domain.verify", "tenant_domain", strconv.FormatInt(id, 10), map[string]any{
			"host": row.Host, "ok": false, "error": lastError,
		}, ip, userAgent)
		return nil, resp.NewErrorData(consts.CodeUnprocessable, "域名校验失败", map[string]any{"last_error": lastError})
	}
	if _, err = repo.UpdateDomain(ctx, id, g.Map{
		"status":          "verified",
		"verified_at":     now,
		"last_checked_at": now,
		"last_error":      "",
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "域名状态更新失败")
	}
	updated, err := repo.GetDomain(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "域名读取失败")
	}
	s.audit(ctx, "domain.verify", "tenant_domain", strconv.FormatInt(id, 10), map[string]any{
		"host": row.Host, "ok": true,
	}, ip, userAgent)
	item := domainDTO(*updated)
	return &item, nil
}

// SetPrimaryDomain 把已验证域名设为主域名。
func (s *Service) SetPrimaryDomain(ctx context.Context, id int64, ip, userAgent string) (*apip.Domain, error) {
	row, err := repo.GetDomain(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "域名查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "域名不存在")
	}
	if row.Status != "verified" {
		return nil, validationError([]map[string]string{fieldError("id", "not_verified", "只有已验证域名可设为主域名")})
	}
	if row.IsPrimary != 1 {
		if err = repo.ClearPrimaryDomain(ctx, row.TenantID, id); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "主域名切换失败")
		}
		if err = repo.MarkPrimaryDomain(ctx, id); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "主域名切换失败")
		}
		if _, err = repo.UpdateTenant(ctx, row.TenantID, g.Map{"primary_domain": row.Host}); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "主域名更新失败")
		}
		s.audit(ctx, "domain.primary", "tenant_domain", strconv.FormatInt(id, 10), map[string]any{
			"tenant_id": row.TenantID, "host": row.Host,
		}, ip, userAgent)
	}
	updated, err := repo.GetDomain(ctx, id)
	if err != nil || updated == nil {
		return nil, resp.NewError(consts.CodeInternal, "域名读取失败")
	}
	item := domainDTO(*updated)
	return &item, nil
}

// DeleteDomain 解绑非主域名。
func (s *Service) DeleteDomain(ctx context.Context, id int64, ip, userAgent string) error {
	row, err := repo.GetDomain(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "域名查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "域名不存在")
	}
	if row.IsPrimary == 1 {
		return resp.NewError(consts.CodeConflict, "主域名不可直接删除，请先切换主域名")
	}
	if err = repo.DeleteDomain(ctx, id); err != nil {
		return resp.NewError(consts.CodeInternal, "域名解绑失败")
	}
	s.audit(ctx, "domain.delete", "tenant_domain", strconv.FormatInt(id, 10), map[string]any{
		"tenant_id": row.TenantID, "host": row.Host,
	}, ip, userAgent)
	return nil
}

// ---------- 套餐模板 ----------

func packageDTO(row model.Package, tenantCount int) apip.PackageTemplate {
	item := apip.PackageTemplate{
		ID:                row.ID,
		Code:              row.Code,
		Name:              row.Name,
		Description:       row.Description,
		DurationDays:      row.DurationDays,
		PriceCent:         row.PriceCent,
		OriginalPriceCent: int64PtrOrNil(row.OriginalPriceCent),
		Quota: apip.PackageQuota{
			JobPostLimit:    intPtrOrNil(row.JobPostLimit),
			ResumeViewLimit: intPtrOrNil(row.ResumeViewLimit),
			BoostCount:      intPtrOrNil(row.BoostCount),
			MemberLimit:     intPtrOrNil(row.MemberLimit),
		},
		Features:    decodeFeatures(row.Features),
		Recommended: row.IsRecommended == 1,
		Status:      row.Status,
		TenantCount: tenantCount,
		Sort:        row.Sort,
		CreatedAt:   formatOut(row.CreatedAt),
		UpdatedAt:   formatOut(row.UpdatedAt),
	}
	return item
}

func decodeFeatures(raw *string) []string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(*raw), &items); err != nil || items == nil {
		return []string{}
	}
	return items
}

func encodeFeatures(items []string) string {
	if items == nil {
		items = []string{}
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

// ListPackages 返回套餐模板分页。
func (s *Service) ListPackages(ctx context.Context, status string, page, pageSize int) (apip.PackagePage, error) {
	status = strings.TrimSpace(status)
	if status != "" && status != "enabled" && status != "disabled" {
		return apip.PackagePage{}, validationError([]map[string]string{fieldError("status", "invalid_enum", "status 取值不合法")})
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListPackages(ctx, status, page, pageSize)
	if err != nil {
		return apip.PackagePage{}, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counts, err := repo.CountTenantsByPackage(ctx, ids)
	if err != nil {
		return apip.PackagePage{}, resp.NewError(consts.CodeInternal, "套餐用量统计失败")
	}
	list := make([]apip.PackageTemplate, 0, len(rows))
	for _, row := range rows {
		list = append(list, packageDTO(row, counts[row.ID]))
	}
	return apip.PackagePage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetPackage 返回套餐模板详情。
func (s *Service) GetPackage(ctx context.Context, id int64) (*apip.PackageTemplate, error) {
	row, err := repo.GetPackage(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "套餐不存在")
	}
	counts, err := repo.CountTenantsByPackage(ctx, []int64{id})
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐用量统计失败")
	}
	item := packageDTO(*row, counts[id])
	return &item, nil
}

func validatePackage(req apip.PackageUpsertRequest, create bool) ([]map[string]string, []string) {
	errs := make([]map[string]string, 0)
	features := []string{}
	if req.Code == nil || (create && strings.TrimSpace(*req.Code) == "") {
		if create {
			errs = append(errs, fieldError("code", "required", "code 不能为空"))
		}
	} else if !packageCodeRe.MatchString(strings.TrimSpace(*req.Code)) {
		errs = append(errs, fieldError("code", "invalid_format", "code 需小写字母开头，可含数字与下划线，长度 3-40"))
	}
	if req.Name == nil || (create && strings.TrimSpace(*req.Name) == "") {
		if create {
			errs = append(errs, fieldError("name", "required", "name 不能为空"))
		}
	} else if runeLen(strings.TrimSpace(*req.Name)) < 2 || runeLen(strings.TrimSpace(*req.Name)) > 60 {
		errs = append(errs, fieldError("name", "invalid_length", "name 长度需为 2-60"))
	}
	if req.Description != nil && runeLen(*req.Description) > 255 {
		errs = append(errs, fieldError("description", "invalid_length", "description 不能超过 255 字"))
	}
	if req.DurationDays == nil {
		if create {
			errs = append(errs, fieldError("duration_days", "required", "duration_days 不能为空"))
		}
	} else if *req.DurationDays < 1 || *req.DurationDays > 3650 {
		errs = append(errs, fieldError("duration_days", "invalid_range", "duration_days 需为 1-3650"))
	}
	if req.PriceCent == nil {
		if create {
			errs = append(errs, fieldError("price_cent", "required", "price_cent 不能为空"))
		}
	} else if *req.PriceCent < 0 {
		errs = append(errs, fieldError("price_cent", "invalid_range", "price_cent 不能为负"))
	}
	if req.OriginalPriceCent != nil && *req.OriginalPriceCent < 0 {
		errs = append(errs, fieldError("original_price_cent", "invalid_range", "original_price_cent 不能为负"))
	}
	if req.Features != nil {
		features = *req.Features
		if len(features) > 10 {
			errs = append(errs, fieldError("features", "invalid_size", "features 最多 10 条"))
		}
		for i, feature := range features {
			if runeLen(feature) > 60 {
				errs = append(errs, fieldError("features."+strconv.Itoa(i), "invalid_length", "单条功能点不能超过 60 字"))
			}
		}
	}
	if req.Status != nil && *req.Status != "enabled" && *req.Status != "disabled" {
		errs = append(errs, fieldError("status", "invalid_enum", "status 取值不合法"))
	}
	if req.Quota != nil {
		for name, value := range map[string]*int{
			"quota.job_post_limit":    req.Quota.JobPostLimit,
			"quota.resume_view_limit": req.Quota.ResumeViewLimit,
			"quota.boost_count":       req.Quota.BoostCount,
			"quota.member_limit":      req.Quota.MemberLimit,
		} {
			if value != nil && *value < 0 {
				errs = append(errs, fieldError(name, "invalid_range", "配额不能为负"))
			}
		}
	}
	return errs, features
}

// CreatePackage 新建套餐模板。
func (s *Service) CreatePackage(ctx context.Context, req apip.PackageUpsertRequest, ip, userAgent string) (*apip.PackageTemplate, error) {
	errs, features := validatePackage(req, true)
	if len(errs) > 0 {
		return nil, validationError(errs)
	}
	code := strings.TrimSpace(*req.Code)
	existing, err := repo.FindPackageByCode(ctx, code, 0)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐编码查重失败")
	}
	if existing != nil {
		return nil, resp.NewError(consts.CodeConflict, "套餐编码已存在")
	}
	status := "enabled"
	if req.Status != nil {
		status = *req.Status
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	data := g.Map{
		"code":                code,
		"name":                strings.TrimSpace(*req.Name),
		"description":         description,
		"duration_days":       *req.DurationDays,
		"price_cent":          *req.PriceCent,
		"original_price_cent": int64Value(req.OriginalPriceCent),
		"job_post_limit":      quotaValue(req.Quota, func(q *apip.PackageQuota) *int { return q.JobPostLimit }),
		"resume_view_limit":   quotaValue(req.Quota, func(q *apip.PackageQuota) *int { return q.ResumeViewLimit }),
		"boost_count":         quotaValue(req.Quota, func(q *apip.PackageQuota) *int { return q.BoostCount }),
		"member_limit":        quotaValue(req.Quota, func(q *apip.PackageQuota) *int { return q.MemberLimit }),
		"features":            encodeFeatures(features),
		"is_recommended":      boolInt(req.Recommended != nil && *req.Recommended),
		"status":              status,
		"sort":                intValue(req.Sort),
	}
	id, err := repo.CreatePackage(ctx, data)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐创建失败")
	}
	s.audit(ctx, "package.create", "package", strconv.FormatInt(id, 10), map[string]any{
		"code": code, "name": data["name"], "price_cent": data["price_cent"],
	}, ip, userAgent)
	return s.GetPackage(ctx, id)
}

// UpdatePackage 修改套餐模板；只影响后续新购。
func (s *Service) UpdatePackage(ctx context.Context, id int64, req apip.PackageUpsertRequest, ip, userAgent string) (*apip.PackageTemplate, error) {
	row, err := repo.GetPackage(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "套餐不存在")
	}
	errs, features := validatePackage(req, false)
	if len(errs) > 0 {
		return nil, validationError(errs)
	}
	data := g.Map{}
	detail := map[string]any{"before": map[string]any{}, "after": map[string]any{}}
	if req.Code != nil {
		code := strings.TrimSpace(*req.Code)
		existing, findErr := repo.FindPackageByCode(ctx, code, id)
		if findErr != nil {
			return nil, resp.NewError(consts.CodeInternal, "套餐编码查重失败")
		}
		if existing != nil {
			return nil, resp.NewError(consts.CodeConflict, "套餐编码已存在")
		}
		data["code"] = code
		detail["before"].(map[string]any)["code"] = row.Code
		detail["after"].(map[string]any)["code"] = code
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		data["name"] = name
		detail["before"].(map[string]any)["name"] = row.Name
		detail["after"].(map[string]any)["name"] = name
	}
	if req.Description != nil {
		data["description"] = *req.Description
	}
	if req.DurationDays != nil {
		data["duration_days"] = *req.DurationDays
	}
	if req.PriceCent != nil {
		data["price_cent"] = *req.PriceCent
	}
	if req.OriginalPriceCent != nil {
		data["original_price_cent"] = *req.OriginalPriceCent
	}
	if req.Quota != nil {
		if req.Quota.JobPostLimit != nil {
			data["job_post_limit"] = *req.Quota.JobPostLimit
		}
		if req.Quota.ResumeViewLimit != nil {
			data["resume_view_limit"] = *req.Quota.ResumeViewLimit
		}
		if req.Quota.BoostCount != nil {
			data["boost_count"] = *req.Quota.BoostCount
		}
		if req.Quota.MemberLimit != nil {
			data["member_limit"] = *req.Quota.MemberLimit
		}
	}
	if req.Features != nil {
		data["features"] = encodeFeatures(features)
	}
	if req.Recommended != nil {
		data["is_recommended"] = boolInt(*req.Recommended)
	}
	if req.Sort != nil {
		data["sort"] = *req.Sort
	}
	if req.Status != nil {
		data["status"] = *req.Status
		detail["before"].(map[string]any)["status"] = row.Status
		detail["after"].(map[string]any)["status"] = *req.Status
	}
	if len(data) > 0 {
		if _, err = repo.UpdatePackage(ctx, id, data); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "套餐更新失败")
		}
		s.audit(ctx, "package.update", "package", strconv.FormatInt(id, 10), detail, ip, userAgent)
	}
	return s.GetPackage(ctx, id)
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func int64Value(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func quotaValue(q *apip.PackageQuota, pick func(*apip.PackageQuota) *int) int {
	if q == nil {
		return 0
	}
	if value := pick(q); value != nil {
		return *value
	}
	return 0
}

// ---------- 配额 ----------

func quotaDTO(row model.TenantQuota) apip.QuotaItem {
	item := apip.QuotaItem{
		Resource: row.Resource,
		Used:     row.UsedValue,
		ResetAt:  formatOutPtr(row.ResetAt),
	}
	if row.LimitValue > 0 {
		limit := row.LimitValue
		item.Limit = &limit
		remaining := row.LimitValue - row.UsedValue
		if remaining < 0 {
			remaining = 0
		}
		item.Remaining = &remaining
	}
	return item
}

// GetQuotas 返回租户五类配额，固定顺序补全缺省项。
func (s *Service) GetQuotas(ctx context.Context, tenantID int64) (apip.QuotaList, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return apip.QuotaList{}, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	rows, err := repo.ListQuotas(ctx, tenantID)
	if err != nil {
		return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "配额查询失败")
	}
	byResource := make(map[string]model.TenantQuota, len(rows))
	for _, row := range rows {
		byResource[row.Resource] = row
	}
	list := make([]apip.QuotaItem, 0, len(repo.QuotaResourceOrder))
	for _, resource := range repo.QuotaResourceOrder {
		if row, ok := byResource[resource]; ok {
			list = append(list, quotaDTO(row))
			continue
		}
		list = append(list, apip.QuotaItem{Resource: resource})
	}
	return apip.QuotaList{List: list}, nil
}

// UpdateQuotas 覆盖或追加租户配额。
func (s *Service) UpdateQuotas(ctx context.Context, tenantID int64, req apip.QuotaUpdateRequest, ip, userAgent string) (apip.QuotaList, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return apip.QuotaList{}, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	errs := make([]map[string]string, 0)
	mode := strings.TrimSpace(req.Mode)
	if mode != "override" && mode != "add" {
		errs = append(errs, fieldError("mode", "invalid_enum", "mode 只能是 override 或 add"))
	}
	if len(req.Items) == 0 || len(req.Items) > 5 {
		errs = append(errs, fieldError("items", "invalid_size", "items 需为 1-5 项"))
	}
	valid := make(map[string]struct{}, len(repo.QuotaResourceOrder))
	for _, resource := range repo.QuotaResourceOrder {
		valid[resource] = struct{}{}
	}
	seen := make(map[string]struct{}, len(req.Items))
	for i, item := range req.Items {
		field := "items." + strconv.Itoa(i) + ".resource"
		if _, ok := valid[item.Resource]; !ok {
			errs = append(errs, fieldError(field, "invalid_enum", "resource 取值不合法"))
		}
		if _, ok := seen[item.Resource]; ok {
			errs = append(errs, fieldError(field, "duplicate", "resource 重复"))
		}
		seen[item.Resource] = struct{}{}
		if item.Limit < 0 {
			errs = append(errs, fieldError("items."+strconv.Itoa(i)+".limit", "invalid_range", "limit 不能为负"))
		}
	}
	if runeLen(req.Reason) > 255 {
		errs = append(errs, fieldError("reason", "invalid_length", "reason 不能超过 255 字"))
	}
	if len(errs) > 0 {
		return apip.QuotaList{}, validationError(errs)
	}

	before := make(map[string]int64, len(req.Items))
	after := make(map[string]int64, len(req.Items))
	for _, item := range req.Items {
		current, findErr := repo.GetQuota(ctx, tenantID, item.Resource)
		if findErr != nil {
			return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "配额查询失败")
		}
		limit := item.Limit
		if current == nil {
			if _, err = repo.CreateQuota(ctx, g.Map{
				"tenant_id":   tenantID,
				"resource":    item.Resource,
				"limit_value": limit,
				"used_value":  0,
				"period":      "total",
			}); err != nil {
				return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "配额写入失败")
			}
			before[item.Resource] = 0
			after[item.Resource] = limit
			continue
		}
		before[item.Resource] = current.LimitValue
		if mode == "add" {
			if current.LimitValue == 0 {
				limit = 0
			} else {
				limit = current.LimitValue + item.Limit
			}
		}
		if err = repo.UpdateQuota(ctx, current.ID, g.Map{"limit_value": limit}); err != nil {
			return apip.QuotaList{}, resp.NewError(consts.CodeInternal, "配额更新失败")
		}
		after[item.Resource] = limit
	}
	s.audit(ctx, "quota.update", "tenant", strconv.FormatInt(tenantID, 10), map[string]any{
		"mode": mode, "before": before, "after": after, "reason": strings.TrimSpace(req.Reason),
	}, ip, userAgent)
	return s.GetQuotas(ctx, tenantID)
}

// ---------- 订阅 ----------

func subscriptionDTO(row model.TenantSubscription, tenantName, packageName string) apip.Subscription {
	source := row.Source
	if strings.TrimSpace(source) == "" {
		source = "system"
	}
	status := "active"
	if mapped := contractSubscriptionStatus(row.Status); mapped != nil {
		status = *mapped
	}
	item := apip.Subscription{
		ID:           row.ID,
		TenantID:     row.TenantID,
		TenantName:   tenantName,
		PackageID:    row.PackageID,
		PackageName:  packageName,
		Status:       status,
		Source:       source,
		StartAt:      formatOut(row.StartAt),
		EndAt:        formatOut(derefString(row.EndAt)),
		DurationDays: row.DurationDays,
		AmountCent:   int64PtrOrNil(row.AmountCent),
		Remark:       ptrString(row.Remark),
		CreatedAt:    formatOut(row.CreatedAt),
	}
	return item
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ListSubscriptions 返回租户订阅记录。
func (s *Service) ListSubscriptions(ctx context.Context, tenantID int64, status string, page, pageSize int) (apip.SubscriptionPage, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return apip.SubscriptionPage{}, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return apip.SubscriptionPage{}, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	statuses, ok := subscriptionStatuses(status)
	if !ok {
		return apip.SubscriptionPage{}, validationError([]map[string]string{fieldError("status", "invalid_enum", "status 取值不合法")})
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListSubscriptions(ctx, repo.SubscriptionFilter{
		TenantID: tenantID, Statuses: statuses, Page: page, PageSize: pageSize,
	})
	if err != nil {
		return apip.SubscriptionPage{}, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	packageIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		packageIDs = append(packageIDs, row.PackageID)
	}
	packages, err := repo.PackagesByIDs(ctx, packageIDs)
	if err != nil {
		return apip.SubscriptionPage{}, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	list := make([]apip.Subscription, 0, len(rows))
	for _, row := range rows {
		name := ""
		if pkg, ok := packages[row.PackageID]; ok {
			name = pkg.Name
		}
		list = append(list, subscriptionDTO(row, tenant.Name, name))
	}
	return apip.SubscriptionPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GrantSubscription 手工开通或续费订阅。
func (s *Service) GrantSubscription(ctx context.Context, tenantID int64, req apip.SubscriptionGrantRequest, ip, userAgent string) (*apip.Subscription, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	if consts.TenantDisabled(tenant.Status) {
		return nil, resp.NewError(consts.CodeConflict, "租户已停用或归档，不能开通订阅")
	}
	pkg, err := repo.GetPackage(ctx, req.PackageID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "套餐查询失败")
	}
	if pkg == nil || pkg.Status != "enabled" {
		return nil, validationError([]map[string]string{fieldError("package_id", "not_found", "套餐不存在或已下架")})
	}
	duration := pkg.DurationDays
	if req.DurationDays != nil {
		duration = *req.DurationDays
	}
	if duration < 1 || duration > 3650 {
		return nil, validationError([]map[string]string{fieldError("duration_days", "invalid_range", "duration_days 需为 1-3650")})
	}
	if runeLen(req.Remark) > 255 {
		return nil, validationError([]map[string]string{fieldError("remark", "invalid_length", "remark 不能超过 255 字")})
	}

	now := time.Now().UTC()
	start := now
	if req.StartAt != nil && strings.TrimSpace(*req.StartAt) != "" {
		parsed, parseErr := parseInputTime(*req.StartAt)
		if parseErr != nil {
			return nil, validationError([]map[string]string{fieldError("start_at", "invalid_format", "start_at 不是合法时间")})
		}
		start = parsed
	} else if latest, findErr := repo.LatestSubscription(ctx, tenantID); findErr == nil && latest != nil {
		if latest.Status == "trial" || latest.Status == "active" || latest.Status == "grace" {
			if latest.EndAt != nil {
				if end, parseErr := parseInputTime(*latest.EndAt); parseErr == nil && end.After(start) {
					start = end
				}
			}
		}
	}
	end := start.AddDate(0, 0, duration)
	grace := end.AddDate(0, 0, 15)

	sub := g.Map{
		"package_id":    pkg.ID,
		"status":        "active",
		"start_at":      toDB(start),
		"end_at":        toDB(end),
		"grace_until":   toDB(grace),
		"auto_renew":    0,
		"source":        "grant",
		"duration_days": duration,
		"amount_cent":   0,
		"remark":        strings.TrimSpace(req.Remark),
	}
	tenantData := g.Map{
		"package_id":  pkg.ID,
		"status":      consts.TenantStatusActive,
		"expires_at":  toDB(end),
		"grace_until": toDB(grace),
	}
	quotaLimits := map[string]int64{
		"job_post":    int64(pkg.JobPostLimit),
		"resume_view": int64(pkg.ResumeViewLimit),
		"boost":       int64(pkg.BoostCount),
		"member":      int64(pkg.MemberLimit),
	}
	subscriptionID, err := repo.GrantSubscriptionBundle(ctx, sub, tenantID, tenantData, quotaLimits)
	if err != nil {
		g.Log().Errorf(ctx, "grant subscription: %v", err)
		return nil, resp.NewError(consts.CodeInternal, "订阅开通失败")
	}
	s.audit(ctx, "subscription.grant", "tenant_subscription", strconv.FormatInt(subscriptionID, 10), map[string]any{
		"tenant_id": tenantID, "package_id": pkg.ID, "duration_days": duration,
		"start_at": toDB(start), "end_at": toDB(end),
	}, ip, userAgent)
	row, err := repo.GetSubscription(ctx, subscriptionID)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "订阅读取失败")
	}
	item := subscriptionDTO(*row, tenant.Name, pkg.Name)
	return &item, nil
}

// CancelSubscription 立即终止订阅。
func (s *Service) CancelSubscription(ctx context.Context, id int64, reason, ip, userAgent string) (*apip.SubscriptionAction, error) {
	reason = strings.TrimSpace(reason)
	if runeLen(reason) < 2 || runeLen(reason) > 255 {
		return nil, validationError([]map[string]string{fieldError("reason", "invalid_length", "reason 长度需为 2-255")})
	}
	row, err := repo.GetSubscription(ctx, id)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "订阅查询失败")
	}
	if row == nil {
		return nil, resp.NewError(consts.CodeNotFound, "订阅不存在")
	}
	if row.Status != "trial" && row.Status != "active" && row.Status != "grace" {
		return nil, resp.NewError(consts.CodeConflict, "当前订阅状态不可取消")
	}
	now := time.Now().UTC()
	nowValue := toDB(now)
	if err = repo.UpdateSubscription(ctx, id, g.Map{"status": "cancelled", "end_at": nowValue}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "订阅取消失败")
	}
	if latest, findErr := repo.LatestSubscription(ctx, row.TenantID); findErr == nil && latest != nil && latest.ID == id {
		if _, err = repo.UpdateTenant(ctx, row.TenantID, g.Map{
			"expires_at":  nowValue,
			"grace_until": toDB(now.AddDate(0, 0, 15)),
		}); err != nil {
			return nil, resp.NewError(consts.CodeInternal, "租户有效期更新失败")
		}
	}
	s.audit(ctx, "subscription.cancel", "tenant_subscription", strconv.FormatInt(id, 10), map[string]any{
		"tenant_id": row.TenantID, "reason": reason,
	}, ip, userAgent)
	endedAt := formatOut(nowValue)
	return &apip.SubscriptionAction{ID: id, Status: "cancelled", EndedAt: &endedAt}, nil
}

// ---------- 微信配置 ----------

func wechatAccountDTO(row *model.TenantWechat) *apip.WechatAccountConfig {
	if row == nil {
		return nil
	}
	secret, _ := secretbox.Decrypt(row.AppSecretEnc, row.KeyVersion)
	return &apip.WechatAccountConfig{
		AppID:           ptrString(row.AppID),
		AppSecretMasked: ptrString(secretbox.Mask(secret)),
		VerifiedAt:      formatOutPtr(row.VerifiedAt),
		UnionIDReady:    row.UnionIDReady == 1,
		LastError:       ptrString(row.LastError),
	}
}

// GetWechatConfig 返回脱敏后的租户微信配置。
func (s *Service) GetWechatConfig(ctx context.Context, tenantID int64) (*apip.WechatConfig, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	rows, err := repo.ListWechat(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "微信配置查询失败")
	}
	result := &apip.WechatConfig{TenantID: tenantID, UpdatedAt: formatOut(tenant.UpdatedAt)}
	for i := range rows {
		switch rows[i].Channel {
		case "mp":
			result.OfficialAccount = wechatAccountDTO(&rows[i])
		case "mini":
			result.MiniProgram = wechatAccountDTO(&rows[i])
		}
		if rows[i].UpdatedAt > "" {
			if updated := formatOut(rows[i].UpdatedAt); updated != "" {
				result.UpdatedAt = updated
			}
		}
	}
	return result, nil
}

func (s *Service) validateWechatBlock(field string, block *apip.WechatAccountUpdate) []map[string]string {
	errs := make([]map[string]string, 0)
	if block == nil {
		return errs
	}
	appID := strings.TrimSpace(block.AppID)
	if appID == "" {
		errs = append(errs, fieldError(field+".app_id", "required", "app_id 不能为空"))
	} else if len(appID) > 64 {
		errs = append(errs, fieldError(field+".app_id", "invalid_length", "app_id 不能超过 64 字符"))
	}
	if len(block.AppSecret) > 128 {
		errs = append(errs, fieldError(field+".app_secret", "invalid_length", "app_secret 不能超过 128 字符"))
	}
	if len(block.Token) > 64 {
		errs = append(errs, fieldError(field+".token", "invalid_length", "token 不能超过 64 字符"))
	}
	return errs
}

func (s *Service) saveWechatBlock(ctx context.Context, tenantID int64, channel, field string, block *apip.WechatAccountUpdate) error {
	if block == nil {
		return nil
	}
	appID := strings.TrimSpace(block.AppID)
	existing, err := repo.FindWechatByAppID(ctx, appID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "app_id 查重失败")
	}
	if existing != nil && existing.TenantID != tenantID {
		return validationError([]map[string]string{fieldError(field+".app_id", "duplicate", "app_id 已被其他租户占用")})
	}
	data := g.Map{
		"appid":       appID,
		"status":      "pending",
		"last_error":  "",
		"verified_at": nil,
	}
	if block.AppSecret != "" {
		encrypted, version, encErr := secretbox.Encrypt(block.AppSecret)
		if encErr != nil {
			return resp.NewError(consts.CodeInternal, "app_secret 加密失败")
		}
		data["appsecret_enc"] = encrypted
		data["key_version"] = version
	}
	if block.Token != "" {
		data["token"] = block.Token
	}
	if err = repo.UpsertWechat(ctx, tenantID, channel, data); err != nil {
		return resp.NewError(consts.CodeInternal, "微信配置保存失败")
	}
	return nil
}

// UpdateWechatConfig 保存租户公众号/小程序配置，app_secret 只写不读。
func (s *Service) UpdateWechatConfig(ctx context.Context, tenantID int64, req apip.WechatConfigUpdateRequest, ip, userAgent string) (*apip.WechatConfig, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	errs := append(s.validateWechatBlock("official_account", req.OfficialAccount), s.validateWechatBlock("mini_program", req.MiniProgram)...)
	if len(errs) > 0 {
		return nil, validationError(errs)
	}
	if err = s.saveWechatBlock(ctx, tenantID, "mp", "official_account", req.OfficialAccount); err != nil {
		return nil, err
	}
	if err = s.saveWechatBlock(ctx, tenantID, "mini", "mini_program", req.MiniProgram); err != nil {
		return nil, err
	}
	s.audit(ctx, "wechat.update", "tenant", strconv.FormatInt(tenantID, 10), map[string]any{
		"official_account": req.OfficialAccount != nil,
		"mini_program":     req.MiniProgram != nil,
	}, ip, userAgent)
	return s.GetWechatConfig(ctx, tenantID)
}

// VerifyWechatConfig 校验微信配置；当前按“配置完整性”本地校验，生产可替换为 access_token 探活。
func (s *Service) VerifyWechatConfig(ctx context.Context, tenantID int64, ip, userAgent string) (*apip.WechatVerifyResult, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	rows, err := repo.ListWechat(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "微信配置查询失败")
	}
	byChannel := make(map[string]*model.TenantWechat, len(rows))
	for i := range rows {
		byChannel[rows[i].Channel] = &rows[i]
	}
	check := func(channel string) (apip.WechatVerifyItem, *model.TenantWechat) {
		row := byChannel[channel]
		if row == nil {
			return apip.WechatVerifyItem{OK: false, Error: ptrString("未配置")}, nil
		}
		if strings.TrimSpace(row.AppID) == "" {
			return apip.WechatVerifyItem{OK: false, Error: ptrString("未配置 app_id")}, row
		}
		secret, decryptErr := secretbox.Decrypt(row.AppSecretEnc, row.KeyVersion)
		if decryptErr != nil || strings.TrimSpace(secret) == "" {
			return apip.WechatVerifyItem{OK: false, Error: ptrString("未配置 app_secret")}, row
		}
		return apip.WechatVerifyItem{OK: true}, row
	}
	official, officialRow := check("mp")
	mini, miniRow := check("mini")
	bothOK := official.OK && mini.OK
	now := nowDB()

	persist := func(row *model.TenantWechat, item apip.WechatVerifyItem) {
		if row == nil {
			return
		}
		data := g.Map{
			"unionid_ready": boolInt(bothOK && item.OK),
			"last_error":    derefString(item.Error),
		}
		if item.OK {
			data["status"] = "active"
			data["verified_at"] = now
		} else {
			data["status"] = "pending"
		}
		if updateErr := repo.UpsertWechat(ctx, row.TenantID, row.Channel, data); updateErr != nil {
			g.Log().Warningf(ctx, "update wechat verify state: %v", updateErr)
		}
	}
	persist(officialRow, official)
	persist(miniRow, mini)
	official.UnionIDReady = bothOK && official.OK
	mini.UnionIDReady = bothOK && mini.OK

	s.audit(ctx, "wechat.verify", "tenant", strconv.FormatInt(tenantID, 10), map[string]any{
		"official_account": official.OK, "mini_program": mini.OK,
	}, ip, userAgent)
	return &apip.WechatVerifyResult{OfficialAccount: official, MiniProgram: mini}, nil
}

// ---------- 代登录 ----------

func (s *Service) impersonationDTO(ctx context.Context, row model.ImpersonationLog, cache map[int64]apip.OperatorSummary) apip.Impersonation {
	operator, ok := cache[row.PlatformAdminID]
	if !ok {
		operator = apip.OperatorSummary{ID: row.PlatformAdminID, Nickname: row.PlatformAdminName}
		if operator.Nickname == "" {
			operator.Nickname = "平台管理员"
		}
		admin, err := repo.FindAdmin(ctx, 0, row.PlatformAdminID)
		if err == nil && admin != nil {
			if strings.TrimSpace(admin.Name) != "" {
				operator.Nickname = admin.Name
			}
			operator.MobileMasked = ptrString(maskMobile(admin.Phone))
		}
		cache[row.PlatformAdminID] = operator
	}
	return apip.Impersonation{
		ID:         row.ID,
		TenantID:   row.TenantID,
		TenantName: row.TenantName,
		Operator:   operator,
		Target:     row.Target,
		Status:     row.Status,
		Reason:     row.Reason,
		ExpiresAt:  formatOut(derefString(row.ExpiresAt)),
		UsedAt:     formatOutPtr(row.EndedAt),
		CreatedAt:  formatOut(row.CreatedAt),
	}
}

// CreateImpersonation 签发一次性进入票据，5 分钟内有效。
func (s *Service) CreateImpersonation(ctx context.Context, tenantID int64, req apip.ImpersonationCreateRequest, ip, userAgent string) (*apip.ImpersonationCreateResult, error) {
	tenant, err := repo.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, resp.NewError(consts.CodeInternal, "租户查询失败")
	}
	if tenant == nil {
		return nil, resp.NewError(consts.CodeNotFound, "租户不存在")
	}
	if consts.TenantDisabled(tenant.Status) {
		return nil, resp.NewError(consts.CodeConflict, "租户已停用或归档，不能进入")
	}
	reason := strings.TrimSpace(req.Reason)
	if runeLen(reason) < 2 || runeLen(reason) > 255 {
		return nil, validationError([]map[string]string{fieldError("reason", "invalid_length", "reason 长度需为 2-255")})
	}
	target := strings.TrimSpace(req.Target)
	if target == "" {
		target = "admin"
	}
	if target != "admin" && target != "company" {
		return nil, validationError([]map[string]string{fieldError("target", "invalid_enum", "target 只能是 admin 或 company")})
	}

	operator := s.operator(ctx)
	now := time.Now().UTC()
	expires := now.Add(5 * time.Minute)
	ticket := "imp_" + randomHex(16)
	id := trace.New()
	if err = repo.CreateImpersonation(ctx, g.Map{
		"id":                  id,
		"tenant_id":           tenantID,
		"tenant_name":         tenant.Name,
		"platform_admin_id":   operator.ID,
		"platform_admin_name": operator.Nickname,
		"ticket_id":           ticket,
		"scope":               "readonly",
		"target":              target,
		"status":              "issued",
		"reason":              reason,
		"started_at":          toDB(now),
		"expires_at":          toDB(expires),
		"ip":                  ip,
		"user_agent":          truncate(userAgent, 255),
	}); err != nil {
		return nil, resp.NewError(consts.CodeInternal, "进入票据签发失败")
	}

	host := strings.TrimSpace(tenant.PrimaryDomain)
	if host == "" {
		host = tenant.Code + "." + baseDomain(ctx)
	}
	path := "/admin/v1/auth/impersonate?ticket="
	if target == "company" {
		path = "/company/v1/auth/impersonate?ticket="
	}
	loginURL := "https://" + host + path + ticket

	s.audit(ctx, "impersonation.issue", "tenant", strconv.FormatInt(tenantID, 10), map[string]any{
		"ticket_id": ticket, "target": target, "reason": reason,
	}, ip, userAgent)

	row, err := repo.GetImpersonation(ctx, id)
	if err != nil || row == nil {
		return nil, resp.NewError(consts.CodeInternal, "进入票据读取失败")
	}
	cache := make(map[int64]apip.OperatorSummary)
	result := apip.ImpersonationCreateResult{
		Impersonation: s.impersonationDTO(ctx, *row, cache),
		Ticket:        ticket,
		LoginURL:      loginURL,
	}
	return &result, nil
}

// ListImpersonations 返回代登录记录，先惰性推进过期状态。
func (s *Service) ListImpersonations(ctx context.Context, tenantID, operatorID int64, status string, page, pageSize int) (apip.ImpersonationPage, error) {
	if err := repo.ExpireImpersonations(ctx, nowDB()); err != nil {
		g.Log().Warningf(ctx, "expire impersonations: %v", err)
	}
	status = strings.TrimSpace(status)
	if status != "" && status != "issued" && status != "used" && status != "revoked" && status != "expired" {
		return apip.ImpersonationPage{}, validationError([]map[string]string{fieldError("status", "invalid_enum", "status 取值不合法")})
	}
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListImpersonations(ctx, repo.ImpersonationFilter{
		TenantID: tenantID, OperatorID: operatorID, Status: status, Page: page, PageSize: pageSize,
	})
	if err != nil {
		return apip.ImpersonationPage{}, resp.NewError(consts.CodeInternal, "代登录记录查询失败")
	}
	cache := make(map[int64]apip.OperatorSummary)
	list := make([]apip.Impersonation, 0, len(rows))
	for _, row := range rows {
		list = append(list, s.impersonationDTO(ctx, row, cache))
	}
	return apip.ImpersonationPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// RevokeImpersonation 吊销未使用的进入票据。
func (s *Service) RevokeImpersonation(ctx context.Context, id, ip, userAgent string) error {
	row, err := repo.GetImpersonation(ctx, id)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "代登录记录查询失败")
	}
	if row == nil {
		return resp.NewError(consts.CodeNotFound, "代登录记录不存在")
	}
	if row.Status != "issued" {
		return resp.NewError(consts.CodeConflict, "票据已使用、已吊销或已过期")
	}
	now := time.Now().UTC()
	nowValue := toDB(now)
	duration := 0
	if started, parseErr := parseInputTime(row.StartedAt); parseErr == nil {
		duration = int(now.Sub(started).Seconds())
		if duration < 0 {
			duration = 0
		}
	}
	if err = repo.UpdateImpersonation(ctx, id, g.Map{
		"status":       "revoked",
		"ended_at":     nowValue,
		"duration_sec": duration,
	}); err != nil {
		return resp.NewError(consts.CodeInternal, "票据吊销失败")
	}
	s.audit(ctx, "impersonation.revoke", "platform_impersonation_log", id, map[string]any{
		"tenant_id": row.TenantID, "ticket_id": row.TicketID,
	}, ip, userAgent)
	return nil
}

// ---------- 平台审计 ----------

func parseAuditTime(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return toDB(parsed)
	}
	return raw
}

// ListAuditLogs 返回平台审计分页。
func (s *Service) ListAuditLogs(ctx context.Context, action, targetType, targetID string, operatorID int64, createdFrom, createdTo string, page, pageSize int) (apip.AuditLogPage, error) {
	page, pageSize = pageOf(page, pageSize)
	rows, total, err := repo.ListAuditLogs(ctx, repo.AuditFilter{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		OperatorID:  operatorID,
		CreatedFrom: parseAuditTime(createdFrom),
		CreatedTo:   parseAuditTime(createdTo),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return apip.AuditLogPage{}, resp.NewError(consts.CodeInternal, "审计查询失败")
	}
	cache := make(map[int64]apip.OperatorSummary)
	list := make([]apip.AuditLog, 0, len(rows))
	for _, row := range rows {
		operator, ok := cache[row.OperatorID]
		if !ok {
			operator = apip.OperatorSummary{ID: row.OperatorID, Nickname: row.OperatorName}
			if operator.Nickname == "" {
				operator.Nickname = "平台管理员"
			}
			if admin, findErr := repo.FindAdmin(ctx, 0, row.OperatorID); findErr == nil && admin != nil {
				operator.MobileMasked = ptrString(maskMobile(admin.Phone))
			}
			cache[row.OperatorID] = operator
		}
		detail := map[string]any{}
		if row.DetailJSON != nil && strings.TrimSpace(*row.DetailJSON) != "" {
			_ = json.Unmarshal([]byte(*row.DetailJSON), &detail)
		}
		list = append(list, apip.AuditLog{
			ID:         row.ID,
			Operator:   &operator,
			Action:     row.Action,
			TargetType: row.TargetType,
			TargetID:   ptrString(row.TargetID),
			Detail:     detail,
			IP:         ptrString(row.IP),
			UserAgent:  ptrString(row.UserAgent),
			CreatedAt:  formatOut(row.CreatedAt),
		})
	}
	return apip.AuditLogPage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ---------- 微信回调 ----------

func wechatSignature(token, timestamp, nonce string) string {
	parts := []string{token, timestamp, nonce}
	sort.Strings(parts)
	sum := sha1.Sum([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(sum[:])
}

func (s *Service) checkWechatSignature(ctx context.Context, signature, timestamp, nonce string) error {
	if strings.TrimSpace(signature) == "" || strings.TrimSpace(timestamp) == "" || strings.TrimSpace(nonce) == "" {
		return resp.NewError(consts.CodeForbidden, "缺少签名参数")
	}
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return resp.NewError(consts.CodeForbidden, "租户未解析")
	}
	rows, err := repo.ListWechat(ctx, tenantID)
	if err != nil {
		return resp.NewError(consts.CodeInternal, "微信配置查询失败")
	}
	for _, row := range rows {
		if strings.TrimSpace(row.Token) == "" {
			continue
		}
		if strings.EqualFold(wechatSignature(row.Token, timestamp, nonce), signature) {
			return nil
		}
	}
	return resp.NewError(consts.CodeForbidden, "验签失败")
}

// VerifyWechatURL 处理微信服务器地址校验，成功返回 echostr。
func (s *Service) VerifyWechatURL(ctx context.Context, signature, timestamp, nonce, echostr string) (string, error) {
	if err := s.checkWechatSignature(ctx, signature, timestamp, nonce); err != nil {
		return "", err
	}
	return echostr, nil
}

// HandleWechatMessage 处理微信消息推送；当前仅验签并即时确认，业务处理异步化留待消息中心。
func (s *Service) HandleWechatMessage(ctx context.Context, signature, timestamp, nonce string) error {
	return s.checkWechatSignature(ctx, signature, timestamp, nonce)
}

type platformMenuDef struct {
	ID   int64
	Name string
	Path string
	Icon string
	Perm string
	Sort int
}

// platformMenuTree 是平台控制台菜单，与前端 PLATFORM_MENU 保持同一口径。
func platformMenuTree() []platformMenuDef {
	return []platformMenuDef{
		{ID: 101, Name: "租户管理", Path: "/platform/tenants", Icon: "office-building", Perm: consts.PermPlatformTenant, Sort: 10},
		{ID: 102, Name: "套餐模板", Path: "/platform/packages", Icon: "box", Perm: consts.PermPlatformPackage, Sort: 20},
		{ID: 103, Name: "平台审计", Path: "/platform/audit-logs", Icon: "document", Perm: consts.PermPlatformAuditLog, Sort: 30},
	}
}

// Menus 返回当前平台账号可见的菜单；口径与 /admin/v1/menus 一致：
// 权限码来自角色 permission_json，平台引导账号（role_id=0）视为全部可见。
func (s *Service) Menus(ctx context.Context) (*apip.MenuList, error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return nil, resp.NewError(consts.CodeUnauthorized, "unauthorized")
	}
	allowed := map[string]bool{}
	if principal.Scope == consts.ScopePlatform {
		if id, parseErr := strconv.ParseInt(strings.TrimSpace(principal.Subject), 10, 64); parseErr == nil && id > 0 {
			codes, resolved, err := permissionrepo.CodesForPrincipal(ctx, id, true)
			if err != nil {
				return nil, resp.NewError(consts.CodeInternal, "权限解析失败")
			}
			if !resolved {
				bootstrap, bootstrapErr := permissionrepo.IsBootstrapRole(ctx, id)
				if bootstrapErr != nil {
					return nil, resp.NewError(consts.CodeInternal, "权限解析失败")
				}
				if !bootstrap {
					return &apip.MenuList{List: []apip.MenuItem{}}, nil
				}
				codes = []string{"*"}
			}
			for _, code := range codes {
				allowed[code] = true
			}
		}
	}
	if allowed["*"] {
		for _, def := range consts.PermissionCatalog {
			if def.Scope == consts.ScopePlatform {
				allowed[def.Code] = true
			}
		}
	}
	list := make([]apip.MenuItem, 0, len(platformMenuTree()))
	for _, def := range platformMenuTree() {
		if def.Perm != "" && !allowed[def.Perm] {
			continue
		}
		icon := def.Icon
		permission := def.Perm
		list = append(list, apip.MenuItem{
			ID:         def.ID,
			Name:       def.Name,
			Path:       def.Path,
			Icon:       &icon,
			Sort:       def.Sort,
			Permission: &permission,
			Children:   []apip.MenuItem{},
		})
	}
	return &apip.MenuList{List: list}, nil
}
