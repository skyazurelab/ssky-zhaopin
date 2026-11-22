// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Interview, InterviewCreateRequest, InterviewListResult, InterviewStatus, InterviewUpdateRequest } from './types';

export interface ApiListInterviewsArgs {
  query?: {
    status?: InterviewStatus;
    upcoming_only?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function apiListInterviews(client: Client, args: ApiListInterviewsArgs = {}): Promise<InterviewListResult> {
  return client.request("GET", `/api/v1/interviews`, { query: args.query });
}

export interface ApiGetInterviewArgs {
  id: number;
}

export function apiGetInterview(client: Client, args: ApiGetInterviewArgs): Promise<Interview> {
  return client.request("GET", `/api/v1/interviews/${args.id}`);
}

export interface ApiConfirmInterviewArgs {
  id: number;
}

export function apiConfirmInterview(client: Client, args: ApiConfirmInterviewArgs): Promise<{
  id: number;
  status: InterviewStatus;
  scheduled_at?: string;
}> {
  return client.request("POST", `/api/v1/interviews/${args.id}/confirm`);
}

export interface ApiCancelInterviewArgs {
  id: number;
  body: {
  reason: string;
};
}

export function apiCancelInterview(client: Client, args: ApiCancelInterviewArgs): Promise<{
  id: number;
  status: InterviewStatus;
  scheduled_at?: string;
}> {
  return client.request("POST", `/api/v1/interviews/${args.id}/cancel`, { body: args.body });
}

export interface CompanyListInterviewsArgs {
  query?: {
    status?: InterviewStatus;
    job_id?: number;
    scheduled_from?: string;
    scheduled_to?: string;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function companyListInterviews(client: Client, args: CompanyListInterviewsArgs = {}): Promise<InterviewListResult> {
  return client.request("GET", `/company/v1/interviews`, { query: args.query });
}

export interface CompanyCreateInterviewArgs {
  body: InterviewCreateRequest;
}

export function companyCreateInterview(client: Client, args: CompanyCreateInterviewArgs): Promise<Interview> {
  return client.request("POST", `/company/v1/interviews`, { body: args.body });
}

export interface CompanyGetInterviewArgs {
  id: number;
}

export function companyGetInterview(client: Client, args: CompanyGetInterviewArgs): Promise<Interview> {
  return client.request("GET", `/company/v1/interviews/${args.id}`);
}

export interface CompanyUpdateInterviewArgs {
  id: number;
  body: InterviewUpdateRequest;
}

export function companyUpdateInterview(client: Client, args: CompanyUpdateInterviewArgs): Promise<Interview> {
  return client.request("PATCH", `/company/v1/interviews/${args.id}`, { body: args.body });
}

export interface CompanyCompleteInterviewArgs {
  id: number;
  body: {
  feedback: string;
};
}

export function companyCompleteInterview(client: Client, args: CompanyCompleteInterviewArgs): Promise<{
  id: number;
  status: InterviewStatus;
  scheduled_at?: string;
}> {
  return client.request("POST", `/company/v1/interviews/${args.id}/complete`, { body: args.body });
}

export interface CompanyCancelInterviewArgs {
  id: number;
  body: {
  reason: string;
};
}

export function companyCancelInterview(client: Client, args: CompanyCancelInterviewArgs): Promise<{
  id: number;
  status: InterviewStatus;
  scheduled_at?: string;
}> {
  return client.request("POST", `/company/v1/interviews/${args.id}/cancel`, { body: args.body });
}

export interface AdminListInterviewsArgs {
  query?: {
    company_id?: number;
    status?: InterviewStatus;
    scheduled_from?: string;
    scheduled_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListInterviews(client: Client, args: AdminListInterviewsArgs = {}): Promise<InterviewListResult> {
  return client.request("GET", `/admin/v1/interviews`, { query: args.query });
}
