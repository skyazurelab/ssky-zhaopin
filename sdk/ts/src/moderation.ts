// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { ModerationRecord, ModerationRejectRequest, ModerationStatus, ModerationTargetType, SensitiveCategory, SensitiveLevel, SensitiveTestResult, SensitiveWord, SensitiveWordCreateRequest, SensitiveWordImportRequest, SensitiveWordImportResult, SensitiveWordUpdateRequest } from './types';

export interface AdminListModerationQueueArgs {
  query?: {
    target_type?: string;
    keyword?: string;
    priority?: "low" | "normal" | "high";
    page?: number;
    page_size?: number;
  };
}

export function adminListModerationQueue(client: Client, args: AdminListModerationQueueArgs = {}): Promise<{
  list: ModerationRecord[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/moderation/queue`, { query: args.query });
}

export interface AdminListModerationRecordsArgs {
  query?: {
    target_type?: ModerationTargetType;
    target_id?: string;
    status?: ModerationStatus;
    reviewer_id?: number;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListModerationRecords(client: Client, args: AdminListModerationRecordsArgs = {}): Promise<{
  list: ModerationRecord[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/moderation/records`, { query: args.query });
}

export interface AdminApproveModerationArgs {
  target_type: ModerationTargetType;
  target_id: string;
  body?: {
  note?: string;
};
}

export function adminApproveModeration(client: Client, args: AdminApproveModerationArgs): Promise<ModerationRecord> {
  return client.request("POST", `/admin/v1/moderation/${args.target_type}/${args.target_id}/approve`, { body: args.body });
}

export interface AdminRejectModerationArgs {
  target_type: ModerationTargetType;
  target_id: string;
  body: ModerationRejectRequest;
}

export function adminRejectModeration(client: Client, args: AdminRejectModerationArgs): Promise<ModerationRecord> {
  return client.request("POST", `/admin/v1/moderation/${args.target_type}/${args.target_id}/reject`, { body: args.body });
}

export interface AdminListSensitiveWordsArgs {
  query?: {
    keyword?: string;
    category?: SensitiveCategory;
    level?: SensitiveLevel;
    enabled?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function adminListSensitiveWords(client: Client, args: AdminListSensitiveWordsArgs = {}): Promise<{
  list: SensitiveWord[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/sensitive-words`, { query: args.query });
}

export interface AdminCreateSensitiveWordArgs {
  body: SensitiveWordCreateRequest;
}

export function adminCreateSensitiveWord(client: Client, args: AdminCreateSensitiveWordArgs): Promise<SensitiveWord> {
  return client.request("POST", `/admin/v1/sensitive-words`, { body: args.body });
}

export interface AdminImportSensitiveWordsArgs {
  body: SensitiveWordImportRequest;
}

export function adminImportSensitiveWords(client: Client, args: AdminImportSensitiveWordsArgs): Promise<SensitiveWordImportResult> {
  return client.request("POST", `/admin/v1/sensitive-words/import`, { body: args.body });
}

export interface AdminTestSensitiveWordsArgs {
  body: {
  text: string;
};
}

export function adminTestSensitiveWords(client: Client, args: AdminTestSensitiveWordsArgs): Promise<SensitiveTestResult> {
  return client.request("POST", `/admin/v1/sensitive-words/test`, { body: args.body });
}

export interface AdminUpdateSensitiveWordArgs {
  id: number;
  body: SensitiveWordUpdateRequest;
}

export function adminUpdateSensitiveWord(client: Client, args: AdminUpdateSensitiveWordArgs): Promise<SensitiveWord> {
  return client.request("PATCH", `/admin/v1/sensitive-words/${args.id}`, { body: args.body });
}

export interface AdminDeleteSensitiveWordArgs {
  id: number;
}

export function adminDeleteSensitiveWord(client: Client, args: AdminDeleteSensitiveWordArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/sensitive-words/${args.id}`);
}
