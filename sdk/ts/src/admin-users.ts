// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminUser, AdminUserCreateRequest, AdminUserCreateResult, AdminUserStatus, AdminUserStatusRequest, AdminUserUpdateRequest, MenuItem, PermissionNode, Role, RoleUpsertRequest } from './types';

export interface AdminListUsersArgs {
  query?: {
    keyword?: string;
    role_id?: number;
    status?: AdminUserStatus;
    page?: number;
    page_size?: number;
  };
}

export function adminListUsers(client: Client, args: AdminListUsersArgs = {}): Promise<{
  list: AdminUser[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/users`, { query: args.query });
}

export interface AdminCreateUserArgs {
  body: AdminUserCreateRequest;
}

export function adminCreateUser(client: Client, args: AdminCreateUserArgs): Promise<AdminUserCreateResult> {
  return client.request("POST", `/admin/v1/users`, { body: args.body });
}

export interface AdminGetUserArgs {
  id: number;
}

export function adminGetUser(client: Client, args: AdminGetUserArgs): Promise<AdminUser> {
  return client.request("GET", `/admin/v1/users/${args.id}`);
}

export interface AdminUpdateUserArgs {
  id: number;
  body: AdminUserUpdateRequest;
}

export function adminUpdateUser(client: Client, args: AdminUpdateUserArgs): Promise<AdminUser> {
  return client.request("PATCH", `/admin/v1/users/${args.id}`, { body: args.body });
}

export interface AdminSetUserStatusArgs {
  id: number;
  body: AdminUserStatusRequest;
}

export function adminSetUserStatus(client: Client, args: AdminSetUserStatusArgs): Promise<AdminUser> {
  return client.request("POST", `/admin/v1/users/${args.id}/status`, { body: args.body });
}

export function adminListRoles(client: Client): Promise<{
  list: Role[];
}> {
  return client.request("GET", `/admin/v1/roles`);
}

export interface AdminCreateRoleArgs {
  body: RoleUpsertRequest;
}

export function adminCreateRole(client: Client, args: AdminCreateRoleArgs): Promise<Role> {
  return client.request("POST", `/admin/v1/roles`, { body: args.body });
}

export interface AdminGetRoleArgs {
  id: number;
}

export function adminGetRole(client: Client, args: AdminGetRoleArgs): Promise<Role> {
  return client.request("GET", `/admin/v1/roles/${args.id}`);
}

export interface AdminUpdateRoleArgs {
  id: number;
  body: RoleUpsertRequest;
}

export function adminUpdateRole(client: Client, args: AdminUpdateRoleArgs): Promise<Role> {
  return client.request("PATCH", `/admin/v1/roles/${args.id}`, { body: args.body });
}

export interface AdminDeleteRoleArgs {
  id: number;
}

export function adminDeleteRole(client: Client, args: AdminDeleteRoleArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/roles/${args.id}`);
}

export function adminGetPermissionTree(client: Client): Promise<{
  list: PermissionNode[];
}> {
  return client.request("GET", `/admin/v1/permissions/tree`);
}

export function adminGetMenus(client: Client): Promise<{
  list: MenuItem[];
}> {
  return client.request("GET", `/admin/v1/menus`);
}
