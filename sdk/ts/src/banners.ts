// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Banner, BannerClient, BannerCreateRequest, BannerPageResult, BannerPosition, BannerStatus, BannerUpdateRequest, PublicBannerListResult } from './types';

export interface ApiListBannersArgs {
  query?: {
    position: BannerPosition;
    client?: BannerClient;
  };
}

export function apiListBanners(client: Client, args: ApiListBannersArgs = {}): Promise<PublicBannerListResult> {
  return client.request("GET", `/api/v1/banners`, { query: args.query });
}

export interface AdminListBannersArgs {
  query?: {
    position?: BannerPosition;
    client?: BannerClient;
    status?: BannerStatus;
    active_only?: boolean;
    keyword?: string;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function adminListBanners(client: Client, args: AdminListBannersArgs = {}): Promise<BannerPageResult> {
  return client.request("GET", `/admin/v1/banners`, { query: args.query });
}

export interface AdminCreateBannerArgs {
  body: BannerCreateRequest;
}

export function adminCreateBanner(client: Client, args: AdminCreateBannerArgs): Promise<Banner> {
  return client.request("POST", `/admin/v1/banners`, { body: args.body });
}

export interface AdminGetBannerArgs {
  id: number;
}

export function adminGetBanner(client: Client, args: AdminGetBannerArgs): Promise<Banner> {
  return client.request("GET", `/admin/v1/banners/${args.id}`);
}

export interface AdminUpdateBannerArgs {
  id: number;
  body: BannerUpdateRequest;
}

export function adminUpdateBanner(client: Client, args: AdminUpdateBannerArgs): Promise<Banner> {
  return client.request("PATCH", `/admin/v1/banners/${args.id}`, { body: args.body });
}

export interface AdminDeleteBannerArgs {
  id: number;
}

export function adminDeleteBanner(client: Client, args: AdminDeleteBannerArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/banners/${args.id}`);
}
