// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminDashboard, AppConfig, AsyncTask, TenantAuditLog, TenantSettings, TenantSettingsUpdateRequest } from './types';

export function adminGetSettings(client: Client): Promise<TenantSettings> {
  return client.request("GET", `/admin/v1/settings`);
}

export interface AdminUpdateSettingsArgs {
  body: TenantSettingsUpdateRequest;
}

export function adminUpdateSettings(client: Client, args: AdminUpdateSettingsArgs): Promise<TenantSettings> {
  return client.request("PATCH", `/admin/v1/settings`, { body: args.body });
}

export interface AdminGetDashboardArgs {
  query?: {
    days?: 7 | 30 | 90;
  };
}

export function adminGetDashboard(client: Client, args: AdminGetDashboardArgs = {}): Promise<AdminDashboard> {
  return client.request("GET", `/admin/v1/dashboard`, { query: args.query });
}

export interface AdminListAuditLogsArgs {
  query?: {
    action?: string;
    target_type?: string;
    target_id?: string;
    operator_id?: number;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListAuditLogs(client: Client, args: AdminListAuditLogsArgs = {}): Promise<{
  list: TenantAuditLog[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/audit-logs`, { query: args.query });
}

export interface AdminGetTaskArgs {
  id: string;
}

export function adminGetTask(client: Client, args: AdminGetTaskArgs): Promise<AsyncTask> {
  return client.request("GET", `/admin/v1/tasks/${args.id}`);
}

export function apiGetAppConfig(client: Client): Promise<AppConfig> {
  return client.request("GET", `/api/v1/app-config`);
}
