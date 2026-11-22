// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Agreement, AgreementBrief, AgreementCode, AgreementCreateRequest, AgreementStatus, AgreementUpdateRequest } from './types';

export interface ApiListAgreementsArgs {
  query?: {
    requires_consent?: boolean;
  };
}

export function apiListAgreements(client: Client, args: ApiListAgreementsArgs = {}): Promise<{
  list: AgreementBrief[];
}> {
  return client.request("GET", `/api/v1/agreements`, { query: args.query });
}

export interface ApiGetAgreementArgs {
  code: AgreementCode;
  query?: {
    version?: number;
  };
}

export function apiGetAgreement(client: Client, args: ApiGetAgreementArgs): Promise<Agreement> {
  return client.request("GET", `/api/v1/agreements/${args.code}`, { query: args.query });
}

export interface AdminListAgreementsArgs {
  query?: {
    code?: AgreementCode;
    status?: AgreementStatus;
    page?: number;
    page_size?: number;
  };
}

export function adminListAgreements(client: Client, args: AdminListAgreementsArgs = {}): Promise<{
  list: Agreement[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/agreements`, { query: args.query });
}

export interface AdminCreateAgreementArgs {
  body: AgreementCreateRequest;
}

export function adminCreateAgreement(client: Client, args: AdminCreateAgreementArgs): Promise<Agreement> {
  return client.request("POST", `/admin/v1/agreements`, { body: args.body });
}

export interface AdminGetAgreementArgs {
  id: number;
}

export function adminGetAgreement(client: Client, args: AdminGetAgreementArgs): Promise<Agreement> {
  return client.request("GET", `/admin/v1/agreements/${args.id}`);
}

export interface AdminUpdateAgreementArgs {
  id: number;
  body: AgreementUpdateRequest;
}

export function adminUpdateAgreement(client: Client, args: AdminUpdateAgreementArgs): Promise<Agreement> {
  return client.request("PATCH", `/admin/v1/agreements/${args.id}`, { body: args.body });
}

export interface AdminDeleteAgreementArgs {
  id: number;
}

export function adminDeleteAgreement(client: Client, args: AdminDeleteAgreementArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/agreements/${args.id}`);
}

export interface AdminPublishAgreementArgs {
  id: number;
  body?: {
  effective_at?: string | null;
};
}

export function adminPublishAgreement(client: Client, args: AdminPublishAgreementArgs): Promise<{
  id: number;
  status: AgreementStatus;
  effective_at: string;
}> {
  return client.request("POST", `/admin/v1/agreements/${args.id}/publish`, { body: args.body });
}
