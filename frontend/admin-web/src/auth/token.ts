export type Scope = 'admin' | 'platform'

const STORAGE_KEY: Record<Scope, string> = {
  admin: 'recruit_admin_session',
  platform: 'recruit_platform_session'
}

/** 只读标记独立存放：代登录会话没有 refresh token，也要能在刷新前后保持只读 */
const READONLY_KEY: Record<Scope, string> = {
  admin: 'recruit_admin_readonly',
  platform: 'recruit_platform_readonly'
}

const accessTokens: Record<Scope, string | null> = { admin: null, platform: null }

export interface StoredSession {
  refresh_token: string
  readonly?: boolean
  tenant?: string
  /** 代登录只读会话的整体到期时间；普通会话不写 */
  expires_at?: string
  /** 代登录记录 ULID；普通会话不写 */
  impersonation_id?: string
  saved_at?: string
}

export function readStored(scope: Scope): StoredSession | null {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY[scope])
    if (!raw) return null
    const parsed = JSON.parse(raw) as StoredSession
    return parsed && parsed.refresh_token ? parsed : null
  } catch {
    return null
  }
}

export function getRefreshToken(scope: Scope): string | null {
  return readStored(scope)?.refresh_token ?? null
}

export function saveStored(scope: Scope, session: StoredSession): void {
  sessionStorage.setItem(STORAGE_KEY[scope], JSON.stringify({ ...session, saved_at: new Date().toISOString() }))
}

export function clearStored(scope: Scope): void {
  sessionStorage.removeItem(STORAGE_KEY[scope])
  sessionStorage.removeItem(READONLY_KEY[scope])
  accessTokens[scope] = null
}

export function setAccessToken(scope: Scope, token: string | null): void {
  accessTokens[scope] = token
}

export function getAccessToken(scope: Scope): string | null {
  return accessTokens[scope]
}

export function isReadonlySession(scope: Scope): boolean {
  if (readStored(scope)?.readonly === true) return true
  try {
    return sessionStorage.getItem(READONLY_KEY[scope]) === '1'
  } catch {
    return false
  }
}

export function setReadonlySession(scope: Scope, readonly: boolean): void {
  try {
    if (readonly) sessionStorage.setItem(READONLY_KEY[scope], '1')
    else sessionStorage.removeItem(READONLY_KEY[scope])
  } catch {
    // sessionStorage 不可用时降级为内存态，只读仍由 PermissionButton + 后端 403 兜底
  }
}

export function hasSession(scope: Scope): boolean {
  return Boolean(getAccessToken(scope) || getRefreshToken(scope))
}
