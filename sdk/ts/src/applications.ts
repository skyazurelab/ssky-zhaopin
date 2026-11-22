// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { ApplicationCreateRequest, ApplicationDetail, ApplicationListResult, ApplicationStatus, ApplicationStatusUpdateRequest } from './types';

export interface ApiListApplicationsArgs {
  query?: {
    status?: ApplicationStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListApplications(client: Client, args: ApiListApplicationsArgs = {}): Promise<ApplicationListResult> {
  return client.request("GET", `/api/v1/applications`, { query: args.query });
}

export interface ApiCreateApplicationArgs {
  headers?: Record<string, string>;
  body: ApplicationCreateRequest;
}

export function apiCreateApplication(client: Client, args: ApiCreateApplicationArgs): Promise<ApplicationDetail> {
  return client.request("POST", `/api/v1/applications`, { headers: args.headers, body: args.body });
}

export interface ApiGetApplicationArgs {
  id: number;
}

export function apiGetApplication(client: Client, args: ApiGetApplicationArgs): Promise<ApplicationDetail> {
  return client.request("GET", `/api/v1/applications/${args.id}`);
}

export interface ApiWithdrawApplicationArgs {
  id: number;
  body?: {
  reason?: string;
};
}

export function apiWithdrawApplication(client: Client, args: ApiWithdrawApplicationArgs): Promise<{
  id: number;
  status: ApplicationStatus;
  last_action_at?: string;
}> {
  return client.request("POST", `/api/v1/applications/${args.id}/withdraw`, { body: args.body });
}

export interface CompanyListApplicationsArgs {
  query?: {
    status?: ApplicationStatus;
    job_id?: number;
    keyword?: string;
    unread_only?: boolean;
    applied_from?: string;
    applied_to?: string;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function companyListApplications(client: Client, args: CompanyListApplicationsArgs = {}): Promise<ApplicationListResult> {
  return client.request("GET", `/company/v1/applications`, { query: args.query });
}

export interface CompanyGetApplicationArgs {
  id: number;
}

export function companyGetApplication(client: Client, args: CompanyGetApplicationArgs): Promise<ApplicationDetail> {
  return client.request("GET", `/company/v1/applications/${args.id}`);
}

export interface CompanyUpdateApplicationStatusArgs {
  id: number;
  body: ApplicationStatusUpdateRequest;
}

export function companyUpdateApplicationStatus(client: Client, args: CompanyUpdateApplicationStatusArgs): Promise<{
  id: number;
  status: ApplicationStatus;
  last_action_at?: string;
}> {
  return client.request("PATCH", `/company/v1/applications/${args.id}`, { body: args.body });
}

export interface AdminListApplicationsArgs {
  query?: {
    company_id?: number;
    job_id?: number;
    status?: ApplicationStatus;
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListApplications(client: Client, args: AdminListApplicationsArgs = {}): Promise<ApplicationListResult> {
  return client.request("GET", `/admin/v1/applications`, { query: args.query });
}

export interface AdminGetApplicationArgs {
  id: number;
}

export function adminGetApplication(client: Client, args: AdminGetApplicationArgs): Promise<ApplicationDetail> {
  return client.request("GET", `/admin/v1/applications/${args.id}`);
}
