export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')

/** 开发环境租户编码；生产环境由租户域名（Host）解析，无需该请求头 */
export const TENANT_CODE = import.meta.env.VITE_TENANT || ''

export const PLATFORM_SCOPE = 'platform'
export const ADMIN_SCOPE = 'admin'
