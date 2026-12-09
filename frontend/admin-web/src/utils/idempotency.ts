const cache = new Map<string, string>()

/** 同一业务动作重复点击复用同一幂等键；成功后释放 */
export function idempotencyKey(action: string): string {
  const existing = cache.get(action)
  if (existing) return existing
  const key =
    typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : `${Date.now()}-${Math.random().toString(16).slice(2)}`
  cache.set(action, key)
  return key
}

export function releaseIdempotencyKey(action: string): void {
  cache.delete(action)
}
