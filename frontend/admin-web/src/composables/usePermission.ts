import { computed } from 'vue'
import { useSessionStore } from '@/stores/session'
import type { Scope } from '@/auth/token'

export function usePermission(scope: Scope = 'admin') {
  const session = useSessionStore()
  return {
    can: (code?: string | string[]) => session.can(scope, code),
    permissions: computed(() => session.scopeState(scope).permissions),
    readonly: computed(() => session.scopeState(scope).readonly)
  }
}
