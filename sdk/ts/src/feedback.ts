// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminComplaint, AdminFeedback, Complaint, ComplaintCreateRequest, ComplaintHandleRequest, ComplaintReason, ComplaintStatus, ComplaintTargetType, Feedback, FeedbackCreateRequest, FeedbackReplyRequest, FeedbackStatus, FeedbackType } from './types';

export interface ApiListFeedbackArgs {
  query?: {
    status?: FeedbackStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListFeedback(client: Client, args: ApiListFeedbackArgs = {}): Promise<{
  list: Feedback[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/feedback`, { query: args.query });
}

export interface ApiCreateFeedbackArgs {
  body: FeedbackCreateRequest;
}

export function apiCreateFeedback(client: Client, args: ApiCreateFeedbackArgs): Promise<Feedback> {
  return client.request("POST", `/api/v1/feedback`, { body: args.body });
}

export interface ApiGetFeedbackArgs {
  id: number;
}

export function apiGetFeedback(client: Client, args: ApiGetFeedbackArgs): Promise<Feedback> {
  return client.request("GET", `/api/v1/feedback/${args.id}`);
}

export interface AdminListFeedbackArgs {
  query?: {
    type?: FeedbackType;
    status?: FeedbackStatus;
    keyword?: string;
    sla_breached?: boolean;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListFeedback(client: Client, args: AdminListFeedbackArgs = {}): Promise<{
  list: AdminFeedback[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/feedback`, { query: args.query });
}

export interface AdminGetFeedbackArgs {
  id: number;
}

export function adminGetFeedback(client: Client, args: AdminGetFeedbackArgs): Promise<Feedback> {
  return client.request("GET", `/admin/v1/feedback/${args.id}`);
}

export interface AdminReplyFeedbackArgs {
  id: number;
  body: FeedbackReplyRequest;
}

export function adminReplyFeedback(client: Client, args: AdminReplyFeedbackArgs): Promise<Feedback> {
  return client.request("POST", `/admin/v1/feedback/${args.id}/reply`, { body: args.body });
}

export interface ApiListComplaintsArgs {
  query?: {
    status?: ComplaintStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListComplaints(client: Client, args: ApiListComplaintsArgs = {}): Promise<{
  list: Complaint[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/complaints`, { query: args.query });
}

export interface ApiCreateComplaintArgs {
  body: ComplaintCreateRequest;
}

export function apiCreateComplaint(client: Client, args: ApiCreateComplaintArgs): Promise<Complaint> {
  return client.request("POST", `/api/v1/complaints`, { body: args.body });
}

export interface ApiGetComplaintArgs {
  id: number;
}

export function apiGetComplaint(client: Client, args: ApiGetComplaintArgs): Promise<Complaint> {
  return client.request("GET", `/api/v1/complaints/${args.id}`);
}

export interface AdminListComplaintsArgs {
  query?: {
    target_type?: ComplaintTargetType;
    target_id?: string;
    reason?: ComplaintReason;
    status?: ComplaintStatus;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListComplaints(client: Client, args: AdminListComplaintsArgs = {}): Promise<{
  list: AdminComplaint[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/complaints`, { query: args.query });
}

export interface AdminGetComplaintArgs {
  id: number;
}

export function adminGetComplaint(client: Client, args: AdminGetComplaintArgs): Promise<AdminComplaint> {
  return client.request("GET", `/admin/v1/complaints/${args.id}`);
}

export interface AdminHandleComplaintArgs {
  id: number;
  body: ComplaintHandleRequest;
}

export function adminHandleComplaint(client: Client, args: AdminHandleComplaintArgs): Promise<Complaint> {
  return client.request("POST", `/admin/v1/complaints/${args.id}/handle`, { body: args.body });
}
