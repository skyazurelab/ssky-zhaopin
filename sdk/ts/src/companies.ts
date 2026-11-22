// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminCompanyDetail, AdminCompanyListResult, BatchReviewResult, CompanyAuthInfo, CompanyAuthSubmitRequest, CompanyBatchReviewRequest, CompanyDashboard, CompanyDetail, CompanyListResult, CompanyMember, CompanyMemberCreateRequest, CompanyMemberUpdateRequest, CompanyProfile, CompanyProfileUpdateRequest, CompanyReviewRequest, CompanyScale, CompanyStatus } from './types';

export interface ApiListCompaniesArgs {
  query?: {
    keyword?: string;
    industry_id?: number;
    scale?: CompanyScale;
    city_code?: string;
    verified?: boolean;
    has_jobs?: boolean;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function apiListCompanies(client: Client, args: ApiListCompaniesArgs = {}): Promise<CompanyListResult> {
  return client.request("GET", `/api/v1/companies`, { query: args.query });
}

export interface ApiGetCompanyArgs {
  id: number;
  query?: {
    job_limit?: number;
  };
}

export function apiGetCompany(client: Client, args: ApiGetCompanyArgs): Promise<CompanyDetail> {
  return client.request("GET", `/api/v1/companies/${args.id}`, { query: args.query });
}

export function companyGetProfile(client: Client): Promise<CompanyProfile> {
  return client.request("GET", `/company/v1/profile`);
}

export interface CompanyUpdateProfileArgs {
  body: CompanyProfileUpdateRequest;
}

export function companyUpdateProfile(client: Client, args: CompanyUpdateProfileArgs): Promise<CompanyProfile> {
  return client.request("PATCH", `/company/v1/profile`, { body: args.body });
}

export function companyGetAuth(client: Client): Promise<CompanyAuthInfo> {
  return client.request("GET", `/company/v1/company-auth`);
}

export interface CompanySubmitAuthArgs {
  body: CompanyAuthSubmitRequest;
}

export function companySubmitAuth(client: Client, args: CompanySubmitAuthArgs): Promise<CompanyAuthInfo> {
  return client.request("PUT", `/company/v1/company-auth`, { body: args.body });
}

export function companyListMembers(client: Client): Promise<{
  list: CompanyMember[];
  total?: number;
}> {
  return client.request("GET", `/company/v1/members`);
}

export interface CompanyCreateMemberArgs {
  body: CompanyMemberCreateRequest;
}

export function companyCreateMember(client: Client, args: CompanyCreateMemberArgs): Promise<CompanyMember> {
  return client.request("POST", `/company/v1/members`, { body: args.body });
}

export interface CompanyUpdateMemberArgs {
  id: number;
  body: CompanyMemberUpdateRequest;
}

export function companyUpdateMember(client: Client, args: CompanyUpdateMemberArgs): Promise<CompanyMember> {
  return client.request("PATCH", `/company/v1/members/${args.id}`, { body: args.body });
}

export interface CompanyDisableMemberArgs {
  id: number;
}

export function companyDisableMember(client: Client, args: CompanyDisableMemberArgs): Promise<void> {
  return client.request("DELETE", `/company/v1/members/${args.id}`);
}

export interface CompanyResetMemberPasswordArgs {
  id: number;
  body: {
  password: string;
};
}

export function companyResetMemberPassword(client: Client, args: CompanyResetMemberPasswordArgs): Promise<void> {
  return client.request("POST", `/company/v1/members/${args.id}/reset-password`, { body: args.body });
}

export function companyGetDashboard(client: Client): Promise<CompanyDashboard> {
  return client.request("GET", `/company/v1/dashboard`);
}

export interface AdminListCompaniesArgs {
  query?: {
    keyword?: string;
    status?: CompanyStatus;
    industry_id?: number;
    with_total?: 0 | 1;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function adminListCompanies(client: Client, args: AdminListCompaniesArgs = {}): Promise<AdminCompanyListResult> {
  return client.request("GET", `/admin/v1/companies`, { query: args.query });
}

export interface AdminGetCompanyArgs {
  id: number;
}

export function adminGetCompany(client: Client, args: AdminGetCompanyArgs): Promise<AdminCompanyDetail> {
  return client.request("GET", `/admin/v1/companies/${args.id}`);
}

export interface AdminUpdateCompanyArgs {
  id: number;
  body: {
  status: "active" | "disabled";
  remark?: string;
};
}

export function adminUpdateCompany(client: Client, args: AdminUpdateCompanyArgs): Promise<AdminCompanyDetail> {
  return client.request("PATCH", `/admin/v1/companies/${args.id}`, { body: args.body });
}

export interface AdminApproveCompanyArgs {
  id: number;
  body?: CompanyReviewRequest;
}

export function adminApproveCompany(client: Client, args: AdminApproveCompanyArgs): Promise<{
  id: number;
  status: CompanyStatus;
  auth_status?: "unsubmitted" | "pending_review" | "approved" | "rejected";
}> {
  return client.request("POST", `/admin/v1/companies/${args.id}/approve`, { body: args.body });
}

export interface AdminRejectCompanyArgs {
  id: number;
  body: {
  remark: string;
};
}

export function adminRejectCompany(client: Client, args: AdminRejectCompanyArgs): Promise<{
  id: number;
  status: CompanyStatus;
  auth_status?: "unsubmitted" | "pending_review" | "approved" | "rejected";
}> {
  return client.request("POST", `/admin/v1/companies/${args.id}/reject`, { body: args.body });
}

export interface AdminBatchReviewCompaniesArgs {
  body: CompanyBatchReviewRequest;
}

export function adminBatchReviewCompanies(client: Client, args: AdminBatchReviewCompaniesArgs): Promise<BatchReviewResult> {
  return client.request("POST", `/admin/v1/company-reviews`, { body: args.body });
}
