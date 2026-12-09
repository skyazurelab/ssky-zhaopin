import { ApiError } from '@recruit/sdk'

export interface FieldError {
  field: string
  code?: string
  message: string
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

export function fieldErrors(error: unknown): FieldError[] {
  if (!isApiError(error)) return []
  const data = error.data as { errors?: FieldError[] } | undefined
  return Array.isArray(data?.errors) ? data!.errors : []
}

export function errorMessage(error: unknown): string {
  if (isApiError(error)) {
    if (error.status === 0) return '网络连接失败，请检查后端服务是否启动'
    if (error.status === 403) return error.message || '无权执行该操作'
    if (error.status === 404) return error.message || '资源不存在或已删除'
    return error.message || `请求失败（${error.status}）`
  }
  if (error instanceof Error) return error.message
  return '未知错误'
}

export function errorTraceId(error: unknown): string {
  return isApiError(error) ? error.traceId || '' : ''
}

/** 403/404 之外的可重试错误 */
export function isRetryable(error: unknown): boolean {
  if (!isApiError(error)) return true
  return error.status === 0 || error.status >= 500
}
