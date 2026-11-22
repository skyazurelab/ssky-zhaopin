// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { EducationLevel, EmploymentType, ExperienceLevel, JobPost, JobPostActionResult, JobPostBatchReviewRequest, JobPostBatchReviewResult, JobPostCreateRequest, JobPostDetail, JobPostListResult, JobPostReviewRequest, JobPostStatus, JobPostUpdateRequest } from './types';

export interface ApiListJobPostsArgs {
  query?: {
    keyword?: string;
    city_code?: string;
    district_code?: string;
    category_id?: number;
    employment_type?: EmploymentType;
    salary_min_cent?: number;
    experience_level?: ExperienceLevel;
    education_level?: EducationLevel;
    is_top?: boolean;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function apiListJobPosts(client: Client, args: ApiListJobPostsArgs = {}): Promise<JobPostListResult> {
  return client.request("GET", `/api/v1/job-posts`, { query: args.query });
}

export interface ApiGetJobPostArgs {
  id: number;
}

export function apiGetJobPost(client: Client, args: ApiGetJobPostArgs): Promise<JobPostDetail> {
  return client.request("GET", `/api/v1/job-posts/${args.id}`);
}

export interface CompanyListJobPostsArgs {
  query?: {
    status?: JobPostStatus;
    keyword?: string;
    category_id?: number;
    with_total?: 0 | 1;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function companyListJobPosts(client: Client, args: CompanyListJobPostsArgs = {}): Promise<JobPostListResult> {
  return client.request("GET", `/company/v1/job-posts`, { query: args.query });
}

export interface CompanyCreateJobPostArgs {
  headers?: Record<string, string>;
  body: JobPostCreateRequest;
}

export function companyCreateJobPost(client: Client, args: CompanyCreateJobPostArgs): Promise<JobPost> {
  return client.request("POST", `/company/v1/job-posts`, { headers: args.headers, body: args.body });
}

export interface CompanyGetJobPostArgs {
  id: number;
}

export function companyGetJobPost(client: Client, args: CompanyGetJobPostArgs): Promise<JobPost> {
  return client.request("GET", `/company/v1/job-posts/${args.id}`);
}

export interface CompanyUpdateJobPostArgs {
  id: number;
  body: JobPostUpdateRequest;
}

export function companyUpdateJobPost(client: Client, args: CompanyUpdateJobPostArgs): Promise<JobPost> {
  return client.request("PATCH", `/company/v1/job-posts/${args.id}`, { body: args.body });
}

export interface CompanyDeleteJobPostArgs {
  id: number;
}

export function companyDeleteJobPost(client: Client, args: CompanyDeleteJobPostArgs): Promise<void> {
  return client.request("DELETE", `/company/v1/job-posts/${args.id}`);
}

export interface CompanySubmitJobPostArgs {
  id: number;
}

export function companySubmitJobPost(client: Client, args: CompanySubmitJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/company/v1/job-posts/${args.id}/submit`);
}

export interface CompanyCloseJobPostArgs {
  id: number;
  body?: {
  reason?: string;
};
}

export function companyCloseJobPost(client: Client, args: CompanyCloseJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/company/v1/job-posts/${args.id}/close`, { body: args.body });
}

export interface CompanyRefreshJobPostArgs {
  id: number;
  headers?: Record<string, string>;
}

export function companyRefreshJobPost(client: Client, args: CompanyRefreshJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/company/v1/job-posts/${args.id}/refresh`, { headers: args.headers });
}

export interface CompanyDuplicateJobPostArgs {
  id: number;
}

export function companyDuplicateJobPost(client: Client, args: CompanyDuplicateJobPostArgs): Promise<JobPost> {
  return client.request("POST", `/company/v1/job-posts/${args.id}/duplicate`);
}

export interface AdminListJobPostsArgs {
  query?: {
    keyword?: string;
    company_id?: number;
    status?: JobPostStatus;
    category_id?: number;
    employment_type?: EmploymentType;
    with_total?: 0 | 1;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function adminListJobPosts(client: Client, args: AdminListJobPostsArgs = {}): Promise<JobPostListResult> {
  return client.request("GET", `/admin/v1/job-posts`, { query: args.query });
}

export interface AdminGetJobPostArgs {
  id: number;
}

export function adminGetJobPost(client: Client, args: AdminGetJobPostArgs): Promise<JobPost> {
  return client.request("GET", `/admin/v1/job-posts/${args.id}`);
}

export interface AdminUpdateJobPostArgs {
  id: number;
  body: JobPostUpdateRequest;
}

export function adminUpdateJobPost(client: Client, args: AdminUpdateJobPostArgs): Promise<JobPost> {
  return client.request("PATCH", `/admin/v1/job-posts/${args.id}`, { body: args.body });
}

export interface AdminDeleteJobPostArgs {
  id: number;
  query?: {
    reason: string;
  };
}

export function adminDeleteJobPost(client: Client, args: AdminDeleteJobPostArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/job-posts/${args.id}`, { query: args.query });
}

export interface AdminApproveJobPostArgs {
  id: number;
  body?: JobPostReviewRequest;
}

export function adminApproveJobPost(client: Client, args: AdminApproveJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/admin/v1/job-posts/${args.id}/approve`, { body: args.body });
}

export interface AdminRejectJobPostArgs {
  id: number;
  body: {
  remark: string;
};
}

export function adminRejectJobPost(client: Client, args: AdminRejectJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/admin/v1/job-posts/${args.id}/reject`, { body: args.body });
}

export interface AdminOfflineJobPostArgs {
  id: number;
  body: {
  reason: string;
};
}

export function adminOfflineJobPost(client: Client, args: AdminOfflineJobPostArgs): Promise<JobPostActionResult> {
  return client.request("POST", `/admin/v1/job-posts/${args.id}/offline`, { body: args.body });
}

export interface AdminBatchReviewJobPostsArgs {
  body: JobPostBatchReviewRequest;
}

export function adminBatchReviewJobPosts(client: Client, args: AdminBatchReviewJobPostsArgs): Promise<JobPostBatchReviewResult> {
  return client.request("POST", `/admin/v1/job-post-reviews`, { body: args.body });
}
