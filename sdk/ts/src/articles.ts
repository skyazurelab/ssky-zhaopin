// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { Article, ArticleCategory, ArticleCreateRequest, ArticleListResult, ArticleStatus, ArticleUpdateRequest } from './types';

export interface ApiListArticlesArgs {
  query?: {
    category?: ArticleCategory;
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function apiListArticles(client: Client, args: ApiListArticlesArgs = {}): Promise<ArticleListResult> {
  return client.request("GET", `/api/v1/articles`, { query: args.query });
}

export interface ApiGetArticleArgs {
  id: number;
}

export function apiGetArticle(client: Client, args: ApiGetArticleArgs): Promise<Article> {
  return client.request("GET", `/api/v1/articles/${args.id}`);
}

export interface AdminListArticlesArgs {
  query?: {
    status?: ArticleStatus;
    category?: ArticleCategory;
    keyword?: string;
    page?: number;
    page_size?: number;
    sort?: string;
  };
}

export function adminListArticles(client: Client, args: AdminListArticlesArgs = {}): Promise<ArticleListResult> {
  return client.request("GET", `/admin/v1/articles`, { query: args.query });
}

export interface AdminCreateArticleArgs {
  body: ArticleCreateRequest;
}

export function adminCreateArticle(client: Client, args: AdminCreateArticleArgs): Promise<Article> {
  return client.request("POST", `/admin/v1/articles`, { body: args.body });
}

export interface AdminGetArticleArgs {
  id: number;
}

export function adminGetArticle(client: Client, args: AdminGetArticleArgs): Promise<Article> {
  return client.request("GET", `/admin/v1/articles/${args.id}`);
}

export interface AdminUpdateArticleArgs {
  id: number;
  body: ArticleUpdateRequest;
}

export function adminUpdateArticle(client: Client, args: AdminUpdateArticleArgs): Promise<Article> {
  return client.request("PATCH", `/admin/v1/articles/${args.id}`, { body: args.body });
}

export interface AdminDeleteArticleArgs {
  id: number;
}

export function adminDeleteArticle(client: Client, args: AdminDeleteArticleArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/articles/${args.id}`);
}

export interface AdminPublishArticleArgs {
  id: number;
}

export function adminPublishArticle(client: Client, args: AdminPublishArticleArgs): Promise<{
  id: number;
  status: ArticleStatus;
  published_at?: string | null;
}> {
  return client.request("POST", `/admin/v1/articles/${args.id}/publish`);
}

export interface AdminOfflineArticleArgs {
  id: number;
}

export function adminOfflineArticle(client: Client, args: AdminOfflineArticleArgs): Promise<{
  id: number;
  status: ArticleStatus;
  published_at?: string | null;
}> {
  return client.request("POST", `/admin/v1/articles/${args.id}/offline`);
}
