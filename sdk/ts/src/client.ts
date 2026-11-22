// 由 tools/sdk/gen_ts.py 生成，请勿手改。
export interface ClientOptions {
  baseUrl: string;
  getToken?: () => string | null | undefined;
  fetchImpl?: typeof fetch;
  headers?: Record<string, string>;
}

export interface RequestOptions {
  query?: object;
  headers?: Record<string, string>;
  body?: unknown;
  signal?: AbortSignal;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: number;
  readonly traceId?: string;
  readonly data?: unknown;

  constructor(status: number, code: number, message: string, traceId?: string, data?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.traceId = traceId;
    this.data = data;
  }
}

export interface Client {
  baseUrl: string;
  request<T>(method: string, path: string, options?: RequestOptions): Promise<T>;
}

function buildQuery(query?: object): string {
  if (!query) return '';
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(query as Record<string, unknown>)) {
    if (value === undefined || value === null || value === '') continue;
    if (Array.isArray(value)) {
      for (const item of value) search.append(key, String(item));
    } else {
      search.set(key, String(value));
    }
  }
  const text = search.toString();
  return text ? `?${text}` : '';
}

export function createClient(options: ClientOptions): Client {
  const doFetch = options.fetchImpl ?? fetch;
  const baseUrl = options.baseUrl.replace(/\/$/, '');

  return {
    baseUrl,
    async request<T>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
      const headers: Record<string, string> = {
        Accept: 'application/json',
        ...options.headers,
        ...opts.headers,
      };
      const token = options.getToken?.();
      if (token) headers.Authorization = `Bearer ${token}`;
      const isForm = typeof FormData !== 'undefined' && opts.body instanceof FormData;
      if (opts.body !== undefined && !isForm) headers['Content-Type'] = 'application/json';

      const response = await doFetch(baseUrl + path + buildQuery(opts.query), {
        method,
        headers,
        body: opts.body === undefined ? undefined : isForm ? (opts.body as FormData) : JSON.stringify(opts.body),
        signal: opts.signal,
      });

      const text = await response.text();
      if (response.status === 204 || text === '') {
        if (!response.ok) throw new ApiError(response.status, response.status, response.statusText);
        return undefined as T;
      }

      let payload: any;
      try {
        payload = JSON.parse(text);
      } catch {
        payload = text;
      }

      if (!response.ok) {
        const code = payload && typeof payload === 'object' ? Number(payload.code ?? response.status) : response.status;
        const message = payload && typeof payload === 'object' ? String(payload.msg ?? response.statusText) : String(payload);
        throw new ApiError(response.status, code, message, payload?.trace_id, payload?.data);
      }

      if (payload && typeof payload === 'object' && 'code' in payload && 'msg' in payload) {
        if (payload.code !== 0) {
          throw new ApiError(response.status, Number(payload.code), String(payload.msg), payload.trace_id, payload.data);
        }
        return payload.data as T;
      }
      return payload as T;
    },
  };
}
