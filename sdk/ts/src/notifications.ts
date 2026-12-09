// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Announcement, AnnouncementCreateRequest, AnnouncementPublishRequest, AnnouncementStatus, AnnouncementTargetType, AnnouncementUpdateRequest, Broadcast, Notification, NotificationChannel, NotificationListResult, NotificationSendRequest, NotificationTemplate, NotificationTemplateUpdateRequest, NotificationType } from './types';

export interface ApiListNotificationsArgs {
  query?: {
    type?: NotificationType;
    is_read?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function apiListNotifications(client: Client, args: ApiListNotificationsArgs = {}): Promise<NotificationListResult> {
  return client.request("GET", `/api/v1/notifications`, { query: args.query });
}

export function apiNotificationUnreadCount(client: Client): Promise<{
  unread_total: number;
  by_type?: {
  [key: string]: number;
};
}> {
  return client.request("GET", `/api/v1/notifications/unread-count`);
}

export interface ApiGetNotificationArgs {
  id: number;
}

export function apiGetNotification(client: Client, args: ApiGetNotificationArgs): Promise<Notification> {
  return client.request("GET", `/api/v1/notifications/${args.id}`);
}

export interface ApiMarkNotificationReadArgs {
  id: number;
}

export function apiMarkNotificationRead(client: Client, args: ApiMarkNotificationReadArgs): Promise<void> {
  return client.request("POST", `/api/v1/notifications/${args.id}/read`);
}

export interface ApiMarkAllNotificationsReadArgs {
  body?: {
  type?: NotificationType;
};
}

export function apiMarkAllNotificationsRead(client: Client, args: ApiMarkAllNotificationsReadArgs = {}): Promise<{
  updated: number;
}> {
  return client.request("POST", `/api/v1/notifications/read-all`, { body: args.body });
}

export interface CompanyListNotificationsArgs {
  query?: {
    type?: NotificationType;
    unread_only?: boolean;
    page?: number;
    page_size?: number;
  };
}

export function companyListNotifications(client: Client, args: CompanyListNotificationsArgs = {}): Promise<NotificationListResult> {
  return client.request("GET", `/company/v1/notifications`, { query: args.query });
}

export function companyNotificationUnreadCount(client: Client): Promise<{
  unread_total: number;
  by_type?: {
  [key: string]: number;
};
}> {
  return client.request("GET", `/company/v1/notifications/unread-count`);
}

export interface CompanyMarkNotificationReadArgs {
  id: number;
}

export function companyMarkNotificationRead(client: Client, args: CompanyMarkNotificationReadArgs): Promise<void> {
  return client.request("POST", `/company/v1/notifications/${args.id}/read`);
}

export interface CompanyMarkAllNotificationsReadArgs {
  body?: {
  type?: NotificationType;
};
}

export function companyMarkAllNotificationsRead(client: Client, args: CompanyMarkAllNotificationsReadArgs = {}): Promise<{
  updated: number;
}> {
  return client.request("POST", `/company/v1/notifications/read-all`, { body: args.body });
}

export interface AdminListNotificationsArgs {
  query?: {
    status?: "draft" | "published";
    target_type?: number;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListNotifications(client: Client, args: AdminListNotificationsArgs = {}): Promise<{
  list: Broadcast[];
  total: number;
}> {
  return client.request("GET", `/admin/v1/notifications`, { query: args.query });
}

export interface AdminSendNotificationArgs {
  body: NotificationSendRequest;
}

export function adminSendNotification(client: Client, args: AdminSendNotificationArgs): Promise<Broadcast> {
  return client.request("POST", `/admin/v1/notifications`, { body: args.body });
}

export interface AdminListNotificationTemplatesArgs {
  query?: {
    code?: string;
    channel?: NotificationChannel;
    enabled?: boolean;
  };
}

export function adminListNotificationTemplates(client: Client, args: AdminListNotificationTemplatesArgs = {}): Promise<{
  list: NotificationTemplate[];
}> {
  return client.request("GET", `/admin/v1/notification-templates`, { query: args.query });
}

export interface AdminSaveNotificationTemplateArgs {
  code: string;
  body: NotificationTemplateUpdateRequest;
}

export function adminSaveNotificationTemplate(client: Client, args: AdminSaveNotificationTemplateArgs): Promise<NotificationTemplate> {
  return client.request("PUT", `/admin/v1/notification-templates/${args.code}`, { body: args.body });
}

export interface AdminListAnnouncementsArgs {
  query?: {
    status?: AnnouncementStatus;
    target_type?: AnnouncementTargetType;
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListAnnouncements(client: Client, args: AdminListAnnouncementsArgs = {}): Promise<{
  list: Announcement[];
  total: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/announcements`, { query: args.query });
}

export interface AdminCreateAnnouncementArgs {
  body: AnnouncementCreateRequest;
}

export function adminCreateAnnouncement(client: Client, args: AdminCreateAnnouncementArgs): Promise<Announcement> {
  return client.request("POST", `/admin/v1/announcements`, { body: args.body });
}

export interface AdminUpdateAnnouncementArgs {
  id: number;
  body: AnnouncementUpdateRequest;
}

export function adminUpdateAnnouncement(client: Client, args: AdminUpdateAnnouncementArgs): Promise<Announcement> {
  return client.request("PUT", `/admin/v1/announcements/${args.id}`, { body: args.body });
}

export interface AdminPublishAnnouncementArgs {
  id: number;
  body: AnnouncementPublishRequest;
}

export function adminPublishAnnouncement(client: Client, args: AdminPublishAnnouncementArgs): Promise<Announcement> {
  return client.request("POST", `/admin/v1/announcements/${args.id}/publish`, { body: args.body });
}
