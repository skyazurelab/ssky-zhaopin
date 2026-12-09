// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminLoginRequest, CompanyLoginRequest, CompanyRegisterRequest, ImpersonationRequest, ImpersonationResult, LoginResult, LogoutRequest, MeResult, MobileLoginRequest, PasswordChangeRequest, PasswordResetRequest, PlatformLoginRequest, Profile, ProfileUpdateRequest, RefreshRequest, RefreshResult, RegisterRequest, SmsCodeRequest, SmsCodeResult, WechatLoginRequest } from './types';

export interface ApiLoginArgs {
  body: MobileLoginRequest;
}

export function apiLogin(client: Client, args: ApiLoginArgs): Promise<LoginResult> {
  return client.request("POST", `/api/v1/auth/login`, { body: args.body });
}

export interface ApiSendSmsCodeArgs {
  body: SmsCodeRequest;
}

export function apiSendSmsCode(client: Client, args: ApiSendSmsCodeArgs): Promise<SmsCodeResult> {
  return client.request("POST", `/api/v1/auth/sms-code`, { body: args.body });
}

export interface ApiRegisterArgs {
  body: RegisterRequest;
}

export function apiRegister(client: Client, args: ApiRegisterArgs): Promise<LoginResult> {
  return client.request("POST", `/api/v1/auth/register`, { body: args.body });
}

export interface ApiWechatLoginArgs {
  body: WechatLoginRequest;
}

export function apiWechatLogin(client: Client, args: ApiWechatLoginArgs): Promise<LoginResult> {
  return client.request("POST", `/api/v1/auth/wechat-login`, { body: args.body });
}

export interface ApiResetPasswordArgs {
  body: PasswordResetRequest;
}

export function apiResetPassword(client: Client, args: ApiResetPasswordArgs): Promise<void> {
  return client.request("POST", `/api/v1/auth/password/reset`, { body: args.body });
}

export interface ApiRefreshArgs {
  body: RefreshRequest;
}

export function apiRefresh(client: Client, args: ApiRefreshArgs): Promise<RefreshResult> {
  return client.request("POST", `/api/v1/auth/refresh`, { body: args.body });
}

export interface ApiLogoutArgs {
  body?: LogoutRequest;
}

export function apiLogout(client: Client, args: ApiLogoutArgs = {}): Promise<void> {
  return client.request("POST", `/api/v1/auth/logout`, { body: args.body });
}

export function apiMe(client: Client): Promise<MeResult> {
  return client.request("GET", `/api/v1/auth/me`);
}

export interface AdminLoginArgs {
  body: AdminLoginRequest;
}

export function adminLogin(client: Client, args: AdminLoginArgs): Promise<LoginResult> {
  return client.request("POST", `/admin/v1/auth/login`, { body: args.body });
}

export interface AdminImpersonateArgs {
  query?: {
    ticket?: string;
  };
  body?: ImpersonationRequest;
}

export function adminImpersonate(client: Client, args: AdminImpersonateArgs = {}): Promise<ImpersonationResult> {
  return client.request("POST", `/admin/v1/auth/impersonate`, { query: args.query, body: args.body });
}

export interface AdminRefreshArgs {
  body: RefreshRequest;
}

export function adminRefresh(client: Client, args: AdminRefreshArgs): Promise<RefreshResult> {
  return client.request("POST", `/admin/v1/auth/refresh`, { body: args.body });
}

export interface AdminLogoutArgs {
  body?: LogoutRequest;
}

export function adminLogout(client: Client, args: AdminLogoutArgs = {}): Promise<void> {
  return client.request("POST", `/admin/v1/auth/logout`, { body: args.body });
}

export function adminMe(client: Client): Promise<MeResult> {
  return client.request("GET", `/admin/v1/auth/me`);
}

export interface CompanyRegisterArgs {
  body: CompanyRegisterRequest;
}

export function companyRegister(client: Client, args: CompanyRegisterArgs): Promise<LoginResult> {
  return client.request("POST", `/company/v1/auth/register`, { body: args.body });
}

export interface CompanyLoginArgs {
  body: CompanyLoginRequest;
}

export function companyLogin(client: Client, args: CompanyLoginArgs): Promise<LoginResult> {
  return client.request("POST", `/company/v1/auth/login`, { body: args.body });
}

export interface CompanyImpersonateArgs {
  query?: {
    ticket?: string;
  };
  body?: ImpersonationRequest;
}

export function companyImpersonate(client: Client, args: CompanyImpersonateArgs = {}): Promise<ImpersonationResult> {
  return client.request("POST", `/company/v1/auth/impersonate`, { query: args.query, body: args.body });
}

export interface CompanyRefreshArgs {
  body: RefreshRequest;
}

export function companyRefresh(client: Client, args: CompanyRefreshArgs): Promise<RefreshResult> {
  return client.request("POST", `/company/v1/auth/refresh`, { body: args.body });
}

export interface CompanyLogoutArgs {
  body?: LogoutRequest;
}

export function companyLogout(client: Client, args: CompanyLogoutArgs = {}): Promise<void> {
  return client.request("POST", `/company/v1/auth/logout`, { body: args.body });
}

export function companyMe(client: Client): Promise<MeResult> {
  return client.request("GET", `/company/v1/auth/me`);
}

export interface PlatformLoginArgs {
  body: PlatformLoginRequest;
}

export function platformLogin(client: Client, args: PlatformLoginArgs): Promise<LoginResult> {
  return client.request("POST", `/platform/v1/auth/login`, { body: args.body });
}

export interface PlatformRefreshArgs {
  body: RefreshRequest;
}

export function platformRefresh(client: Client, args: PlatformRefreshArgs): Promise<RefreshResult> {
  return client.request("POST", `/platform/v1/auth/refresh`, { body: args.body });
}

export interface PlatformLogoutArgs {
  body?: LogoutRequest;
}

export function platformLogout(client: Client, args: PlatformLogoutArgs = {}): Promise<void> {
  return client.request("POST", `/platform/v1/auth/logout`, { body: args.body });
}

export function platformMe(client: Client): Promise<MeResult> {
  return client.request("GET", `/platform/v1/auth/me`);
}

export interface ApiUpdateProfileArgs {
  body: ProfileUpdateRequest;
}

export function apiUpdateProfile(client: Client, args: ApiUpdateProfileArgs): Promise<Profile> {
  return client.request("PUT", `/api/v1/profile`, { body: args.body });
}

export interface ApiChangePasswordArgs {
  body: PasswordChangeRequest;
}

export function apiChangePassword(client: Client, args: ApiChangePasswordArgs): Promise<void> {
  return client.request("PUT", `/api/v1/profile/password`, { body: args.body });
}
