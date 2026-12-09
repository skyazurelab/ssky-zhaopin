// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Domain, DomainCreateRequest, Impersonation, ImpersonationCreateResult, PackageStatus, PackageTemplate, PackageUpsertRequest, PlatformAuditLog, PlatformMenuItem, PlatformQuotaItem, PlatformSubscription, QuotaUpdateRequest, SubscriptionGrantRequest, Tenant, TenantCreateRequest, TenantCreateResult, TenantStatus, TenantUpdateRequest, WechatConfig, WechatConfigUpdateRequest, WechatVerifyResult } from './types';

export interface PlatformListTenantsArgs {
  query?: {
    keyword?: string;
    status?: TenantStatus;
    package_id?: number;
    page?: number;
    page_size?: number;
  };
}

export function platformListTenants(client: Client, args: PlatformListTenantsArgs = {}): Promise<{
  list: Tenant[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/platform/v1/tenants`, { query: args.query });
}

export interface PlatformCreateTenantArgs {
  body: TenantCreateRequest;
}

export function platformCreateTenant(client: Client, args: PlatformCreateTenantArgs): Promise<TenantCreateResult> {
  return client.request("POST", `/platform/v1/tenants`, { body: args.body });
}

export interface PlatformGetTenantArgs {
  id: number;
}

export function platformGetTenant(client: Client, args: PlatformGetTenantArgs): Promise<Tenant> {
  return client.request("GET", `/platform/v1/tenants/${args.id}`);
}

export interface PlatformUpdateTenantArgs {
  id: number;
  body: TenantUpdateRequest;
}

export function platformUpdateTenant(client: Client, args: PlatformUpdateTenantArgs): Promise<Tenant> {
  return client.request("PATCH", `/platform/v1/tenants/${args.id}`, { body: args.body });
}

export interface PlatformDisableTenantArgs {
  id: number;
  body: {
  reason: string;
};
}

export function platformDisableTenant(client: Client, args: PlatformDisableTenantArgs): Promise<{
  id: number;
  status: TenantStatus;
}> {
  return client.request("POST", `/platform/v1/tenants/${args.id}/disable`, { body: args.body });
}

export interface PlatformEnableTenantArgs {
  id: number;
}

export function platformEnableTenant(client: Client, args: PlatformEnableTenantArgs): Promise<{
  id: number;
  status: TenantStatus;
}> {
  return client.request("POST", `/platform/v1/tenants/${args.id}/enable`);
}

export interface PlatformListDomainsArgs {
  tenant_id: number;
}

export function platformListDomains(client: Client, args: PlatformListDomainsArgs): Promise<{
  list: Domain[];
}> {
  return client.request("GET", `/platform/v1/tenants/${args.tenant_id}/domains`);
}

export interface PlatformCreateDomainArgs {
  tenant_id: number;
  body: DomainCreateRequest;
}

export function platformCreateDomain(client: Client, args: PlatformCreateDomainArgs): Promise<Domain> {
  return client.request("POST", `/platform/v1/tenants/${args.tenant_id}/domains`, { body: args.body });
}

export interface PlatformVerifyDomainArgs {
  id: number;
}

export function platformVerifyDomain(client: Client, args: PlatformVerifyDomainArgs): Promise<Domain> {
  return client.request("POST", `/platform/v1/domains/${args.id}/verify`);
}

export interface PlatformSetPrimaryDomainArgs {
  id: number;
}

export function platformSetPrimaryDomain(client: Client, args: PlatformSetPrimaryDomainArgs): Promise<Domain> {
  return client.request("POST", `/platform/v1/domains/${args.id}/set-primary`);
}

export interface PlatformDeleteDomainArgs {
  id: number;
}

export function platformDeleteDomain(client: Client, args: PlatformDeleteDomainArgs): Promise<void> {
  return client.request("DELETE", `/platform/v1/domains/${args.id}`);
}

export interface PlatformListPackagesArgs {
  query?: {
    status?: PackageStatus;
    page?: number;
    page_size?: number;
  };
}

export function platformListPackages(client: Client, args: PlatformListPackagesArgs = {}): Promise<{
  list: PackageTemplate[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/platform/v1/packages`, { query: args.query });
}

export interface PlatformCreatePackageArgs {
  body: PackageUpsertRequest;
}

export function platformCreatePackage(client: Client, args: PlatformCreatePackageArgs): Promise<PackageTemplate> {
  return client.request("POST", `/platform/v1/packages`, { body: args.body });
}

export interface PlatformGetPackageArgs {
  id: number;
}

export function platformGetPackage(client: Client, args: PlatformGetPackageArgs): Promise<PackageTemplate> {
  return client.request("GET", `/platform/v1/packages/${args.id}`);
}

export interface PlatformUpdatePackageArgs {
  id: number;
  body: PackageUpsertRequest;
}

export function platformUpdatePackage(client: Client, args: PlatformUpdatePackageArgs): Promise<PackageTemplate> {
  return client.request("PATCH", `/platform/v1/packages/${args.id}`, { body: args.body });
}

export interface PlatformGetQuotasArgs {
  tenant_id: number;
}

export function platformGetQuotas(client: Client, args: PlatformGetQuotasArgs): Promise<{
  list: PlatformQuotaItem[];
}> {
  return client.request("GET", `/platform/v1/tenants/${args.tenant_id}/quotas`);
}

export interface PlatformUpdateQuotasArgs {
  tenant_id: number;
  body: QuotaUpdateRequest;
}

export function platformUpdateQuotas(client: Client, args: PlatformUpdateQuotasArgs): Promise<{
  list: PlatformQuotaItem[];
}> {
  return client.request("PATCH", `/platform/v1/tenants/${args.tenant_id}/quotas`, { body: args.body });
}

export interface PlatformListSubscriptionsArgs {
  tenant_id: number;
  query?: {
    status?: "active" | "expired" | "cancelled";
    page?: number;
    page_size?: number;
  };
}

export function platformListSubscriptions(client: Client, args: PlatformListSubscriptionsArgs): Promise<{
  list: PlatformSubscription[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/platform/v1/tenants/${args.tenant_id}/subscriptions`, { query: args.query });
}

export interface PlatformGrantSubscriptionArgs {
  tenant_id: number;
  body: SubscriptionGrantRequest;
}

export function platformGrantSubscription(client: Client, args: PlatformGrantSubscriptionArgs): Promise<PlatformSubscription> {
  return client.request("POST", `/platform/v1/tenants/${args.tenant_id}/subscriptions`, { body: args.body });
}

export interface PlatformCancelSubscriptionArgs {
  id: number;
  body: {
  reason: string;
};
}

export function platformCancelSubscription(client: Client, args: PlatformCancelSubscriptionArgs): Promise<{
  id: number;
  status: "active" | "expired" | "cancelled";
  ended_at?: string | null;
}> {
  return client.request("POST", `/platform/v1/subscriptions/${args.id}/cancel`, { body: args.body });
}

export interface PlatformGetWechatConfigArgs {
  tenant_id: number;
}

export function platformGetWechatConfig(client: Client, args: PlatformGetWechatConfigArgs): Promise<WechatConfig> {
  return client.request("GET", `/platform/v1/tenants/${args.tenant_id}/wechat`);
}

export interface PlatformUpdateWechatConfigArgs {
  tenant_id: number;
  body: WechatConfigUpdateRequest;
}

export function platformUpdateWechatConfig(client: Client, args: PlatformUpdateWechatConfigArgs): Promise<WechatConfig> {
  return client.request("PUT", `/platform/v1/tenants/${args.tenant_id}/wechat`, { body: args.body });
}

export interface PlatformVerifyWechatConfigArgs {
  tenant_id: number;
}

export function platformVerifyWechatConfig(client: Client, args: PlatformVerifyWechatConfigArgs): Promise<WechatVerifyResult> {
  return client.request("POST", `/platform/v1/tenants/${args.tenant_id}/wechat/verify`);
}

export interface PlatformCreateImpersonationArgs {
  tenant_id: number;
  body: {
  reason: string;
  target?: "admin" | "company";
};
}

export function platformCreateImpersonation(client: Client, args: PlatformCreateImpersonationArgs): Promise<ImpersonationCreateResult> {
  return client.request("POST", `/platform/v1/tenants/${args.tenant_id}/impersonations`, { body: args.body });
}

export interface PlatformListImpersonationsArgs {
  query?: {
    tenant_id?: number;
    operator_id?: number;
    status?: "issued" | "used" | "revoked" | "expired";
    page?: number;
    page_size?: number;
  };
}

export function platformListImpersonations(client: Client, args: PlatformListImpersonationsArgs = {}): Promise<{
  list: Impersonation[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/platform/v1/impersonations`, { query: args.query });
}

export interface PlatformRevokeImpersonationArgs {
  id: number;
}

export function platformRevokeImpersonation(client: Client, args: PlatformRevokeImpersonationArgs): Promise<void> {
  return client.request("DELETE", `/platform/v1/impersonations/${args.id}`);
}

export interface PlatformListAuditLogsArgs {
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

export function platformListAuditLogs(client: Client, args: PlatformListAuditLogsArgs = {}): Promise<{
  list: PlatformAuditLog[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/platform/v1/audit-logs`, { query: args.query });
}

export function platformMenus(client: Client): Promise<{
  list: PlatformMenuItem[];
}> {
  return client.request("GET", `/platform/v1/menus`);
}

export interface WebhookWechatVerifyArgs {
  query?: {
    signature: string;
    timestamp: string;
    nonce: string;
    echostr: string;
  };
}

export function webhookWechatVerify(client: Client, args: WebhookWechatVerifyArgs = {}): Promise<string> {
  return client.request("GET", `/webhooks/wechat/message`, { query: args.query });
}

export interface WebhookWechatMessageArgs {
  query?: {
    signature: string;
    timestamp: string;
    nonce: string;
    encrypt_type?: "raw" | "aes";
  };
}

export function webhookWechatMessage(client: Client, args: WebhookWechatMessageArgs): Promise<string> {
  return client.request("POST", `/webhooks/wechat/message`, { query: args.query });
}
