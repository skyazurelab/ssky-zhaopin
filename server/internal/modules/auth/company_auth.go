package auth

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	authapi "recruit/server/api/v1/auth"
	"recruit/server/internal/consts"
	"recruit/server/internal/model"
	authrepo "recruit/server/internal/repository/auth"
	resp "recruit/server/internal/response"
)

// getCompanyAuth 返回本企业认证信息；未提交过时 status=unsubmitted 与空字段。
func (h *handler) getCompanyAuth(r *ghttp.Request) {
	member, ok := h.companyMember(r)
	if !ok {
		return
	}

	record, err := authrepo.FindCompanyAuthByCompanyID(r.Context(), member.CompanyID)
	if err != nil {
		g.Log().Errorf(r.Context(), "find company auth: %v", err)
		resp.Fail(r, consts.CodeInternal, "load company auth failed")
		return
	}
	resp.Success(r, companyAuthInfo(r.Context(), record))
}

// submitCompanyAuth 幂等全量提交认证材料：
//   - 无记录创建、有记录覆盖，并重置为 pending_review；
//   - pending_review 期间重复提交返回 409（state-machines §4）。
func (h *handler) submitCompanyAuth(r *ghttp.Request) {
	var req authapi.CompanyAuthSubmitRequest
	if !parseJSON(r, &req) {
		return
	}
	req.LicenseNo = strings.TrimSpace(req.LicenseNo)
	req.LegalPerson = strings.TrimSpace(req.LegalPerson)
	req.CompanyType = strings.TrimSpace(req.CompanyType)
	req.EstablishedOn = strings.TrimSpace(req.EstablishedOn)
	req.ContactName = strings.TrimSpace(req.ContactName)
	req.ContactMobile = strings.TrimSpace(req.ContactMobile)

	var errs fieldErrors
	errs.required("license_no", req.LicenseNo)
	if req.LicenseNo != "" && (len(req.LicenseNo) < 15 || len(req.LicenseNo) > 20) {
		errs.add("license_no", "invalid_length", "license_no 长度需为 15-20 位")
	}
	if req.LicenseImageFileID <= 0 {
		errs.add("license_image_file_id", "invalid", "license_image_file_id 必须为正整数")
	}
	errs.required("legal_person", req.LegalPerson)
	if req.LegalPerson != "" {
		errs.minLen("legal_person", req.LegalPerson, 2)
		errs.maxLen("legal_person", req.LegalPerson, 50)
	}
	if req.CompanyType != "" && !validCompanyType(req.CompanyType) {
		errs.add("company_type", "invalid_enum", "company_type 取值不合法")
	}
	if req.RegisteredCapitalCent != nil && *req.RegisteredCapitalCent < 0 {
		errs.add("registered_capital_cent", "invalid", "注册资本不能为负数")
	}
	if req.EstablishedOn != "" && !validDate(req.EstablishedOn) {
		errs.add("established_on", "invalid_format", "established_on 需为 YYYY-MM-DD")
	}
	errs.required("contact_name", req.ContactName)
	if req.ContactName != "" {
		errs.minLen("contact_name", req.ContactName, 2)
		errs.maxLen("contact_name", req.ContactName, 50)
	}
	errs.required("contact_mobile", req.ContactMobile)
	errs.mobile("contact_mobile", req.ContactMobile)
	if flushValidation(r, errs) {
		return
	}

	member, ok := h.companyMember(r)
	if !ok {
		return
	}

	ctx := r.Context()
	existing, err := authrepo.FindCompanyAuthByCompanyID(ctx, member.CompanyID)
	if err != nil {
		g.Log().Errorf(ctx, "find company auth before submit: %v", err)
		resp.Fail(r, consts.CodeInternal, "submit company auth failed")
		return
	}
	if existing != nil && existing.Status == "pending_review" {
		resp.Fail(r, consts.CodeConflict, "认证审核中，请勿重复提交")
		return
	}

	data := g.Map{
		"license_no":     req.LicenseNo,
		"license_image":  strconv.FormatInt(req.LicenseImageFileID, 10),
		"legal_person":   req.LegalPerson,
		"contact_name":   req.ContactName,
		"contact_mobile": req.ContactMobile,
	}
	if req.CompanyType != "" {
		data["company_type"] = req.CompanyType
	}
	if req.RegisteredCapitalCent != nil {
		data["registered_capital_cent"] = *req.RegisteredCapitalCent
	}
	if req.EstablishedOn != "" {
		data["established_on"] = req.EstablishedOn
	}
	err = authrepo.SaveCompanyAuth(ctx, member.CompanyID, data)
	if err != nil {
		g.Log().Errorf(ctx, "save company auth: %v", err)
		resp.Fail(r, consts.CodeInternal, "submit company auth failed")
		return
	}

	record, err := authrepo.FindCompanyAuthByCompanyID(ctx, member.CompanyID)
	if err != nil {
		g.Log().Errorf(ctx, "reload company auth: %v", err)
		resp.Fail(r, consts.CodeInternal, "submit company auth failed")
		return
	}
	resp.Success(r, companyAuthInfo(ctx, record))
}

func (h *handler) companyMember(r *ghttp.Request) (*model.CompanyUser, bool) {
	principal, ok := requireScope(r, consts.ScopeCompany)
	if !ok {
		return nil, false
	}
	member, err := authrepo.FindCompanyUserByID(r.Context(), subjectID(principal))
	if err != nil {
		g.Log().Errorf(r.Context(), "find company member: %v", err)
		resp.Fail(r, consts.CodeInternal, "load company account failed")
		return nil, false
	}
	if member == nil || member.Status != consts.AccountStatusActive {
		failUnauthorized(r, "company account unavailable")
		return nil, false
	}
	return member, true
}

func companyAuthInfo(ctx context.Context, record *model.CompanyAuth) authapi.CompanyAuthInfo {
	if record == nil {
		return authapi.CompanyAuthInfo{Status: "unsubmitted"}
	}

	info := authapi.CompanyAuthInfo{
		Status:          record.Status,
		LicenseNo:       stringPtr(record.LicenseNo),
		LicenseImageURL: stringPtr(record.LicenseImage),
		LegalPerson:     stringPtr(record.LegalPerson),
		CompanyType:     stringPtr(record.CompanyType),
		EstablishedOn:   record.EstablishedOn,
		ContactName:     stringPtr(record.ContactName),
		ContactMobile:   stringPtr(record.ContactMobile),
		Remark:          stringPtr(record.AuditRemark),
		SubmittedAt:     formatTimePtr(&record.UpdatedAt),
		ReviewedAt:      formatTimePtr(record.AuditedAt),
	}
	if record.RegisteredCapitalCent > 0 {
		capital := record.RegisteredCapitalCent
		info.RegisteredCapitalCent = &capital
	}
	if record.AuditedBy > 0 {
		if reviewer, err := authrepo.FindAdminByID(ctx, record.AuditedBy); err == nil && reviewer != nil {
			info.ReviewerName = stringPtr(nonEmpty(reviewer.Name, reviewer.Username))
		}
	}
	return info
}

func validCompanyType(value string) bool {
	switch value {
	case "limited", "joint_stock", "partnership", "sole_proprietorship", "other":
		return true
	}
	return false
}

func validDate(value string) bool {
	if len(value) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}
