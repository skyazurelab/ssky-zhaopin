// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { JobFair, JobFairDetail, JobFairSignup, JobFairSignupRequest, JobFairSignupStatus, JobFairStatus, JobFairSummary, JobFairType, JobFairUpsertRequest } from './types';

export interface ApiListJobFairsArgs {
  query?: {
    type?: JobFairType;
    city?: string;
    upcoming?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function apiListJobFairs(client: Client, args: ApiListJobFairsArgs = {}): Promise<{
  list: JobFairSummary[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/job-fairs`, { query: args.query });
}

export interface ApiGetJobFairArgs {
  id: number;
}

export function apiGetJobFair(client: Client, args: ApiGetJobFairArgs): Promise<JobFairDetail> {
  return client.request("GET", `/api/v1/job-fairs/${args.id}`);
}

export interface ApiSignupJobFairArgs {
  id: number;
  body: JobFairSignupRequest;
}

export function apiSignupJobFair(client: Client, args: ApiSignupJobFairArgs): Promise<JobFairSignup> {
  return client.request("POST", `/api/v1/job-fairs/${args.id}/signup`, { body: args.body });
}

export interface ApiCancelJobFairSignupArgs {
  id: number;
}

export function apiCancelJobFairSignup(client: Client, args: ApiCancelJobFairSignupArgs): Promise<void> {
  return client.request("DELETE", `/api/v1/job-fairs/${args.id}/signup`);
}

export interface AdminListJobFairsArgs {
  query?: {
    status?: JobFairStatus;
    type?: JobFairType;
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListJobFairs(client: Client, args: AdminListJobFairsArgs = {}): Promise<{
  list: JobFairSummary[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/job-fairs`, { query: args.query });
}

export interface AdminCreateJobFairArgs {
  body: JobFairUpsertRequest;
}

export function adminCreateJobFair(client: Client, args: AdminCreateJobFairArgs): Promise<JobFair> {
  return client.request("POST", `/admin/v1/job-fairs`, { body: args.body });
}

export interface AdminGetJobFairArgs {
  id: number;
}

export function adminGetJobFair(client: Client, args: AdminGetJobFairArgs): Promise<JobFairDetail> {
  return client.request("GET", `/admin/v1/job-fairs/${args.id}`);
}

export interface AdminUpdateJobFairArgs {
  id: number;
  body: JobFairUpsertRequest;
}

export function adminUpdateJobFair(client: Client, args: AdminUpdateJobFairArgs): Promise<JobFairDetail> {
  return client.request("PATCH", `/admin/v1/job-fairs/${args.id}`, { body: args.body });
}

export interface AdminListJobFairSignupsArgs {
  id: number;
  query?: {
    status?: JobFairSignupStatus;
    source?: "user" | "admin";
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListJobFairSignups(client: Client, args: AdminListJobFairSignupsArgs): Promise<{
  list: JobFairSignup[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/job-fairs/${args.id}/signups`, { query: args.query });
}

export interface AdminExportJobFairSignupsArgs {
  id: number;
  query?: {
    status?: JobFairSignupStatus;
    source?: "user" | "admin";
    keyword?: string;
  };
}

export function adminExportJobFairSignups(client: Client, args: AdminExportJobFairSignupsArgs): Promise<string> {
  return client.request("GET", `/admin/v1/job-fairs/${args.id}/signups/export`, { query: args.query });
}
