import axios from 'axios'
import { ApiError, createClient, type Client } from '@recruit/sdk'
import { API_BASE_URL, TENANT_CODE } from '@/config'
import {
  clearStored,
  getAccessToken,
  getRefreshToken,
  isReadonlySession,
  saveStored,
  setAccessToken,
  setReadonlySession,
  type Scope
} from '@/auth/token'

interface RawResponse {
  status: number
  statusText: string
  text: string
}

const REFRESH_PATH: Record<Scope, string> = {
  admin: '/admin/v1/auth/refresh',
  platform: '/platform/v1/auth/refresh'
}

const LOGIN_PATH: Record<Scope, string> = {
  admin: '/admin/v1/auth/login',
  platform: '/platform/v1/auth/login'
}

const ENTITY_BY_SCOPE: Record<Scope, string> = { admin: 'tenant_admin', platform: 'platform_admin' }

/** 平台侧不发送租户头（tenant_id = 0），租户后台在开发环境用 X-Tenant 指定租户 */
function baseHeaders(scope: Scope): Record<string, string> {
  const headers: Record<string, string> = {}
  if (scope === 'admin' && TENANT_CODE) headers['X-Tenant'] = TENANT_CODE
  return headers
}

async function sendRaw(
  scope: Scope,
  url: string,
  method: string,
  headers: Record<string, string>,
  body?: unknown
): Promise<RawResponse> {
  const token = getAccessToken(scope)
  const finalHeaders: Record<string, string> = { ...baseHeaders(scope), ...headers }
  if (token) finalHeaders.Authorization = `Bearer ${token}`

  const response = await axios.request<string>({
    url,
    method,
    headers: finalHeaders,
    data: body,
    timeout: 30000,
    responseType: 'text',
    transformResponse: [(data: unknown) => data],
    validateStatus: () => true
  })

  const text = typeof response.data === 'string' ? response.data : JSON.stringify(response.data ?? '')
  return { status: response.status, statusText: response.statusText || '', text }
}

async function refreshSession(scope: Scope): Promise<boolean> {
  const refreshToken = getRefreshToken(scope)
  if (!refreshToken) return false
  try {
    const raw = await sendRaw(scope, `${API_BASE_URL}${REFRESH_PATH[scope]}`, 'POST', { 'Content-Type': 'application/json' }, {
      refresh_token: refreshToken
    })
    if (raw.status < 200 || raw.status >= 300) return false
    const payload = JSON.parse(raw.text) as {
      code: number
      data?: { access_token?: string; refresh_token?: string; readonly?: boolean; expires_at?: string; impersonation_id?: string }
    }
    const data = payload?.data
    if (payload?.code !== 0 || !data?.access_token || !data?.refresh_token) return false
    const readonly = data.readonly === true || isReadonlySession(scope)
    setAccessToken(scope, data.access_token)
    setReadonlySession(scope, readonly)
    saveStored(scope, {
      refresh_token: data.refresh_token,
      readonly,
      tenant: undefined,
      expires_at: data.expires_at,
      impersonation_id: data.impersonation_id
    })
    return true
  } catch {
    return false
  }
}

const refreshing: Partial<Record<Scope, Promise<boolean>>> = {}

function refreshOnce(scope: Scope): Promise<boolean> {
  const running = refreshing[scope]
  if (running) return running
  const task = refreshSession(scope).finally(() => {
    delete refreshing[scope]
  })
  refreshing[scope] = task
  return task
}

function dropSession(scope: Scope): void {
  clearStored(scope)
  const target = scope === 'platform' ? '/platform/login' : '/login'
  if (typeof window !== 'undefined' && !window.location.pathname.startsWith(target)) {
    window.location.assign(`${target}?expired=1`)
  }
}

function isAuthPath(path: string): boolean {
  return path.includes('/auth/login') || path.includes('/auth/refresh') || path.includes('/auth/impersonate')
}

function toResponse(raw: RawResponse): Response {
  if (raw.status === 204 || raw.text === '') {
    return new Response(null, { status: raw.status === 204 ? 204 : raw.status, statusText: raw.statusText })
  }
  return new Response(raw.text, { status: raw.status, statusText: raw.statusText })
}

/** 把 axios 适配成 SDK 期望的 fetch 形态，并在这一层做单飞刷新、只读拦截 */
function fetchAdapter(scope: Scope): typeof fetch {
  return async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url
    const method = (init?.method || 'GET').toUpperCase()
    const headers: Record<string, string> = {}
    new Headers(init?.headers as HeadersInit | undefined).forEach((value, key) => {
      headers[key] = value
    })
    const body = init?.body

    if (method !== 'GET' && method !== 'HEAD' && isReadonlySession(scope)) {
      throw new ApiError(403, 40300, '平台代登录会话为只读，禁止写操作')
    }

    let raw: RawResponse
    try {
      raw = await sendRaw(scope, url, method, headers, body)
    } catch (error) {
      const message = axios.isAxiosError(error) ? error.message : '网络请求失败'
      throw new ApiError(0, 0, `网络连接失败：${message}`)
    }

    if (raw.status === 401 && !isAuthPath(url)) {
      const ok = await refreshOnce(scope)
      if (!ok) {
        dropSession(scope)
        throw new ApiError(401, 40101, '登录已过期，请重新登录')
      }
      try {
        raw = await sendRaw(scope, url, method, headers, body)
      } catch (error) {
        throw new ApiError(0, 0, '网络连接失败，请稍后重试')
      }
    }

    return toResponse(raw)
  }
}

const clients: Partial<Record<Scope, Client>> = {}

export function clientFor(scope: Scope): Client {
  const existing = clients[scope]
  if (existing) return existing
  const client = createClient({
    baseUrl: API_BASE_URL,
    getToken: () => getAccessToken(scope),
    headers: baseHeaders(scope),
    fetchImpl: fetchAdapter(scope)
  })
  clients[scope] = client
  return client
}

export const adminClient: Client = clientFor('admin')
export const platformClient: Client = clientFor('platform')

/** 下载服务端生成的 CSV（保留 BOM），复用单飞刷新与统一错误体。 */
export async function downloadAdminCsv(path: string, filename: string): Promise<void> {
  const url = `${API_BASE_URL}${path}`
  let raw = await sendRaw('admin', url, 'GET', { Accept: 'text/csv' })
  if (raw.status === 401) {
    const refreshed = await refreshOnce('admin')
    if (!refreshed) {
      dropSession('admin')
      throw new ApiError(401, 40101, '登录已过期，请重新登录')
    }
    raw = await sendRaw('admin', url, 'GET', { Accept: 'text/csv' })
  }
  if (raw.status !== 200) {
    let message = `下载失败（HTTP ${raw.status}）`
    try {
      const payload = JSON.parse(raw.text) as { msg?: string }
      if (payload?.msg) message = payload.msg
    } catch {
      // 非 JSON 错误体保持默认提示
    }
    throw new ApiError(raw.status, raw.status, message)
  }
  const text = raw.text.startsWith('\ufeff') ? raw.text : `\ufeff${raw.text}`
  const blob = new Blob([text], { type: 'text/csv;charset=utf-8' })
  const href = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = href
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(href)
}

export { refreshOnce, ENTITY_BY_SCOPE, LOGIN_PATH }
