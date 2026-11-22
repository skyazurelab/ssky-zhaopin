// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { HomeFeed } from './types';

export interface ApiGetHomeArgs {
  query?: {
    city_code?: string;
    job_limit?: number;
    article_limit?: number;
  };
}

export function apiGetHome(client: Client, args: ApiGetHomeArgs = {}): Promise<HomeFeed> {
  return client.request("GET", `/api/v1/home`, { query: args.query });
}
