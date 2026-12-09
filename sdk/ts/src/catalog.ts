// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { BrowseHistoryClearResult, BrowseHistoryItem, BrowseHistoryRecordRequest, DictionaryGroup, DictionaryReplaceRequest, DictionaryResult, Favorite, FavoriteResult, IndustryItem, JobCategoryNode, RegionItem } from './types';

export interface ApiGetDictionaryArgs {
  group: DictionaryGroup;
}

export function apiGetDictionary(client: Client, args: ApiGetDictionaryArgs): Promise<DictionaryResult> {
  return client.request("GET", `/api/v1/dictionaries/${args.group}`);
}

export interface AdminReplaceDictionaryArgs {
  group: DictionaryGroup;
  body: DictionaryReplaceRequest;
}

export function adminReplaceDictionary(client: Client, args: AdminReplaceDictionaryArgs): Promise<DictionaryResult> {
  return client.request("PUT", `/admin/v1/dictionaries/${args.group}`, { body: args.body });
}

export function apiListIndustries(client: Client): Promise<{
  list: IndustryItem[];
}> {
  return client.request("GET", `/api/v1/industries`);
}

export function apiListJobCategories(client: Client): Promise<{
  list: JobCategoryNode[];
}> {
  return client.request("GET", `/api/v1/job-categories`);
}

export interface ApiListFavoritesArgs {
  query?: {
    keyword?: string;
    city_code?: string;
    page?: number;
    page_size?: number;
  };
}

export function apiListFavorites(client: Client, args: ApiListFavoritesArgs = {}): Promise<{
  list: Favorite[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/favorites`, { query: args.query });
}

export interface ApiAddFavoriteArgs {
  job_id: number;
}

export function apiAddFavorite(client: Client, args: ApiAddFavoriteArgs): Promise<FavoriteResult> {
  return client.request("PUT", `/api/v1/favorites/${args.job_id}`);
}

export interface ApiRemoveFavoriteArgs {
  job_id: number;
}

export function apiRemoveFavorite(client: Client, args: ApiRemoveFavoriteArgs): Promise<void> {
  return client.request("DELETE", `/api/v1/favorites/${args.job_id}`);
}

export interface ApiListBrowseHistoryArgs {
  query?: {
    days?: number;
    page?: number;
    page_size?: number;
  };
}

export function apiListBrowseHistory(client: Client, args: ApiListBrowseHistoryArgs = {}): Promise<{
  list: BrowseHistoryItem[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/browse-history`, { query: args.query });
}

export interface ApiRecordBrowseHistoryArgs {
  body: BrowseHistoryRecordRequest;
}

export function apiRecordBrowseHistory(client: Client, args: ApiRecordBrowseHistoryArgs): Promise<void> {
  return client.request("POST", `/api/v1/browse-history`, { body: args.body });
}

export function apiClearBrowseHistory(client: Client): Promise<BrowseHistoryClearResult> {
  return client.request("DELETE", `/api/v1/browse-history`);
}

export interface ApiListRegionsArgs {
  query?: {
    parent_code?: string;
    level?: "province" | "city" | "district";
  };
}

export function apiListRegions(client: Client, args: ApiListRegionsArgs = {}): Promise<{
  list: RegionItem[];
}> {
  return client.request("GET", `/api/v1/regions`, { query: args.query });
}
