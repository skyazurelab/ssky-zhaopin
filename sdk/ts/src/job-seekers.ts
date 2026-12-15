// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { JobSeeker, JobSeekerCounts, SetStatusRequest, UpdateRequest } from './types';

export interface AdminListJobSeekersArgs {
  query?: {
    keyword?: string;
    status?: "active" | "disabled";
    has_resume?: "true" | "false";
    page?: number;
    page_size?: number;
  };
}

export function adminListJobSeekers(client: Client, args: AdminListJobSeekersArgs = {}): Promise<{
  list?: JobSeeker[];
  total?: number;
  page?: number;
  page_size?: number;
  counts?: JobSeekerCounts;
}> {
  return client.request("GET", `/admin/v1/job-seekers`, { query: args.query });
}

export interface AdminGetJobSeekerArgs {
  id: number;
}

export function adminGetJobSeeker(client: Client, args: AdminGetJobSeekerArgs): Promise<JobSeeker & {
  resume_count?: number;
}> {
  return client.request("GET", `/admin/v1/job-seekers/${args.id}`);
}

export interface AdminUpdateJobSeekerArgs {
  id: number;
  body: UpdateRequest;
}

export function adminUpdateJobSeeker(client: Client, args: AdminUpdateJobSeekerArgs): Promise<{
  id?: number;
  mobile?: string;
  nickname?: string;
  avatar?: string;
  gender?: string;
  status?: "active" | "disabled";
  email?: string;
  last_login_at?: string;
  created_at?: string;
  resume_id?: number;
  resume_name?: string;
  education_level?: string;
  work_years?: number;
  job_status?: string;
  expect_city_code?: string;
  resume_status?: string;
  resume_updated_at?: string;
}> {
  return client.request("PATCH", `/admin/v1/job-seekers/${args.id}`, { body: args.body });
}

export interface AdminSetJobSeekerStatusArgs {
  id: number;
  body: SetStatusRequest;
}

export function adminSetJobSeekerStatus(client: Client, args: AdminSetJobSeekerStatusArgs): Promise<{
  id?: number;
  mobile?: string;
  nickname?: string;
  avatar?: string;
  gender?: string;
  status?: "active" | "disabled";
  email?: string;
  last_login_at?: string;
  created_at?: string;
  resume_id?: number;
  resume_name?: string;
  education_level?: string;
  work_years?: number;
  job_status?: string;
  expect_city_code?: string;
  resume_status?: string;
  resume_updated_at?: string;
}> {
  return client.request("POST", `/admin/v1/job-seekers/${args.id}/status`, { body: args.body });
}
