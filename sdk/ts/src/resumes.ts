// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { EducationLevel, Gender, Resume, ResumeListResult, ResumeStatus, ResumeUpsertRequest, ResumesJobStatus, Talent, TalentListResult } from './types';

export interface ApiListResumesArgs {
  query?: {
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function apiListResumes(client: Client, args: ApiListResumesArgs = {}): Promise<ResumeListResult> {
  return client.request("GET", `/api/v1/resumes`, { query: args.query });
}

export interface ApiCreateResumeArgs {
  body: ResumeUpsertRequest;
}

export function apiCreateResume(client: Client, args: ApiCreateResumeArgs): Promise<Resume> {
  return client.request("POST", `/api/v1/resumes`, { body: args.body });
}

export interface ApiGetResumeArgs {
  id: number;
}

export function apiGetResume(client: Client, args: ApiGetResumeArgs): Promise<Resume> {
  return client.request("GET", `/api/v1/resumes/${args.id}`);
}

export interface ApiReplaceResumeArgs {
  id: number;
  body: ResumeUpsertRequest;
}

export function apiReplaceResume(client: Client, args: ApiReplaceResumeArgs): Promise<Resume> {
  return client.request("PUT", `/api/v1/resumes/${args.id}`, { body: args.body });
}

export interface ApiDeleteResumeArgs {
  id: number;
}

export function apiDeleteResume(client: Client, args: ApiDeleteResumeArgs): Promise<void> {
  return client.request("DELETE", `/api/v1/resumes/${args.id}`);
}

export interface ApiSetDefaultResumeArgs {
  id: number;
}

export function apiSetDefaultResume(client: Client, args: ApiSetDefaultResumeArgs): Promise<Resume> {
  return client.request("POST", `/api/v1/resumes/${args.id}/default`);
}

export interface ApiUpdateResumeVisibilityArgs {
  id: number;
  body: {
  is_public: boolean;
};
}

export function apiUpdateResumeVisibility(client: Client, args: ApiUpdateResumeVisibilityArgs): Promise<Resume> {
  return client.request("PATCH", `/api/v1/resumes/${args.id}/visibility`, { body: args.body });
}

export interface ApiAddResumeAttachmentArgs {
  id: number;
  body: {
  file_id: number;
  name: string;
};
}

export function apiAddResumeAttachment(client: Client, args: ApiAddResumeAttachmentArgs): Promise<Resume> {
  return client.request("POST", `/api/v1/resumes/${args.id}/attachments`, { body: args.body });
}

export interface ApiDeleteResumeAttachmentArgs {
  id: number;
  attachmentId: number;
}

export function apiDeleteResumeAttachment(client: Client, args: ApiDeleteResumeAttachmentArgs): Promise<void> {
  return client.request("DELETE", `/api/v1/resumes/${args.id}/attachments/${args.attachmentId}`);
}

export interface CompanySearchTalentsArgs {
  query?: {
    keyword?: string;
    city_code?: string;
    education_level?: EducationLevel;
    work_years_min?: number;
    gender?: Gender;
    job_status?: ResumesJobStatus;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function companySearchTalents(client: Client, args: CompanySearchTalentsArgs = {}): Promise<TalentListResult> {
  return client.request("GET", `/company/v1/talents`, { query: args.query });
}

export interface CompanyGetTalentArgs {
  id: number;
}

export function companyGetTalent(client: Client, args: CompanyGetTalentArgs): Promise<Talent> {
  return client.request("GET", `/company/v1/talents/${args.id}`);
}

export interface AdminListResumesArgs {
  query?: {
    keyword?: string;
    status?: ResumeStatus;
    is_public?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function adminListResumes(client: Client, args: AdminListResumesArgs = {}): Promise<ResumeListResult> {
  return client.request("GET", `/admin/v1/resumes`, { query: args.query });
}

export interface AdminGetResumeArgs {
  id: number;
}

export function adminGetResume(client: Client, args: AdminGetResumeArgs): Promise<Resume> {
  return client.request("GET", `/admin/v1/resumes/${args.id}`);
}

export interface AdminUpdateResumeStatusArgs {
  id: number;
  body: {
  status: "active" | "blocked";
  reason: string;
};
}

export function adminUpdateResumeStatus(client: Client, args: AdminUpdateResumeStatusArgs): Promise<Resume> {
  return client.request("PATCH", `/admin/v1/resumes/${args.id}`, { body: args.body });
}
