// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { ConversationListResult, ConversationSummary, Message, MessageListResult, OpenConversationRequest, SendMessageRequest } from './types';

export interface ApiListConversationsArgs {
  query?: {
    page?: number;
    page_size?: number;
  };
}

export function apiListConversations(client: Client, args: ApiListConversationsArgs = {}): Promise<ConversationListResult> {
  return client.request("GET", `/api/v1/conversations`, { query: args.query });
}

export interface ApiOpenConversationArgs {
  body: OpenConversationRequest;
}

export function apiOpenConversation(client: Client, args: ApiOpenConversationArgs): Promise<ConversationSummary & {
  reused?: boolean;
}> {
  return client.request("POST", `/api/v1/conversations`, { body: args.body });
}

export function apiConversationUnreadCount(client: Client): Promise<{
  unread_total: number;
  unread_conversations: number;
}> {
  return client.request("GET", `/api/v1/conversations/unread-count`);
}

export interface ApiListMessagesArgs {
  id: number;
  query?: {
    cursor?: string;
    limit?: number;
  };
}

export function apiListMessages(client: Client, args: ApiListMessagesArgs): Promise<MessageListResult> {
  return client.request("GET", `/api/v1/conversations/${args.id}/messages`, { query: args.query });
}

export interface ApiSendMessageArgs {
  id: number;
  body: SendMessageRequest;
}

export function apiSendMessage(client: Client, args: ApiSendMessageArgs): Promise<Message> {
  return client.request("POST", `/api/v1/conversations/${args.id}/messages`, { body: args.body });
}

export interface ApiMarkConversationReadArgs {
  id: number;
  body?: {
  through_message_id?: number;
};
}

export function apiMarkConversationRead(client: Client, args: ApiMarkConversationReadArgs): Promise<void> {
  return client.request("POST", `/api/v1/conversations/${args.id}/read`, { body: args.body });
}

export interface CompanyListConversationsArgs {
  query?: {
    assignee_id?: number;
    unread_only?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function companyListConversations(client: Client, args: CompanyListConversationsArgs = {}): Promise<ConversationListResult> {
  return client.request("GET", `/company/v1/conversations`, { query: args.query });
}

export interface CompanyOpenConversationArgs {
  body: OpenConversationRequest;
}

export function companyOpenConversation(client: Client, args: CompanyOpenConversationArgs): Promise<ConversationSummary & {
  reused?: boolean;
}> {
  return client.request("POST", `/company/v1/conversations`, { body: args.body });
}

export function companyConversationUnreadCount(client: Client): Promise<{
  unread_total: number;
  unread_conversations: number;
}> {
  return client.request("GET", `/company/v1/conversations/unread-count`);
}

export interface CompanyListMessagesArgs {
  id: number;
  query?: {
    cursor?: string;
    limit?: number;
  };
}

export function companyListMessages(client: Client, args: CompanyListMessagesArgs): Promise<MessageListResult> {
  return client.request("GET", `/company/v1/conversations/${args.id}/messages`, { query: args.query });
}

export interface CompanySendMessageArgs {
  id: number;
  body: SendMessageRequest;
}

export function companySendMessage(client: Client, args: CompanySendMessageArgs): Promise<Message> {
  return client.request("POST", `/company/v1/conversations/${args.id}/messages`, { body: args.body });
}

export interface CompanyMarkConversationReadArgs {
  id: number;
}

export function companyMarkConversationRead(client: Client, args: CompanyMarkConversationReadArgs): Promise<void> {
  return client.request("POST", `/company/v1/conversations/${args.id}/read`);
}
