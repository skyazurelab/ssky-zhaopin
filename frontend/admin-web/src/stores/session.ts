import { defineStore } from 'pinia'
import {
  adminImpersonate,
  adminLogin,
  adminLogout,
  adminMe,
  platformLogin,
  platformLogout,
  platformMe,
  type TenantSummary,
  type UserSummary
} from '@recruit/sdk'
import { adminClient, platformClient, refreshOnce } from '@/api/client'
import {
  clearStored,
  getAccessToken,
  getRefreshToken,
  isReadonlySession,
  readStored,
  saveStored,
  setAccessToken,
  setReadonlySession,
  type Scope
} from '@/auth/token'

interface ScopeState {
  user: UserSummary | null
  tenant: TenantSummary | null
  scopeName: string
  roles: string[]
  permissions: string[]
  readonly: boolean
  impersonationExpiresAt: string | null
  bootstrapped: boolean
  booting: boolean
}

function emptyState(): ScopeState {
  return {
    user: null,
    tenant: null,
    scopeName: '',
    roles: [],
    permissions: [],
    readonly: false,
    impersonationExpiresAt: null,
    bootstrapped: false,
    booting: false
  }
}

export const useSessionStore = defineStore('session', {
  state: () => ({
    admin: emptyState(),
    platform: emptyState()
  }),
  getters: {
    adminUser: (state) => state.admin.user,
    adminTenant: (state) => state.admin.tenant
  },
  actions: {
    scopeState(scope: Scope): ScopeState {
      return scope === 'platform' ? this.platform : this.admin
    },

    isAuthenticated(scope: Scope): boolean {
      const state = this.scopeState(scope)
      return Boolean(state.user && getAccessToken(scope))
    },

    can(scope: Scope, code?: string | string[]): boolean {
      if (!code) return true
      const permissions = this.scopeState(scope).permissions
      if (permissions.includes('*')) return true
      const codes = Array.isArray(code) ? code : [code]
      return codes.some((item) => permissions.includes(item))
    },

    canAny(codes: string[]): boolean {
      return codes.some((code) => this.can('admin', code))
    },

    setSession(scope: Scope, payload: {
      accessToken: string
      refreshToken?: string
      user: UserSummary
      tenant: TenantSummary
      scopeName?: string
      readonly?: boolean
      expiresAt?: string
      impersonationId?: string
    }) {
      setAccessToken(scope, payload.accessToken)
      setReadonlySession(scope, payload.readonly === true)
      if (payload.refreshToken) {
        saveStored(scope, {
          refresh_token: payload.refreshToken,
          readonly: payload.readonly === true,
          expires_at: payload.expiresAt,
          impersonation_id: payload.impersonationId
        })
      }
      const state = this.scopeState(scope)
      state.user = payload.user
      state.tenant = payload.tenant
      state.scopeName = payload.scopeName || ''
      state.readonly = payload.readonly === true
      state.impersonationExpiresAt = payload.expiresAt || null
    },

    applyMe(scope: Scope, me: { user: UserSummary; tenant: TenantSummary; scope: string; roles: string[]; permissions: string[] }) {
      const state = this.scopeState(scope)
      state.user = me.user
      state.tenant = me.tenant
      state.scopeName = me.scope
      state.roles = me.roles ?? []
      state.permissions = me.permissions ?? []
      state.readonly = state.readonly || isReadonlySession(scope)
    },

    async loginAdmin(username: string, password: string) {
      const result = await adminLogin(adminClient, { body: { username, password } })
      this.setSession('admin', {
        accessToken: result.access_token,
        refreshToken: result.refresh_token,
        user: result.user,
        tenant: result.tenant,
        scopeName: result.scope
      })
      await this.refreshMe('admin')
      return result
    },

    async loginPlatform(username: string, password: string, totpCode?: string) {
      const result = await platformLogin(platformClient, {
        body: { username, password, totp_code: totpCode || undefined }
      })
      this.setSession('platform', {
        accessToken: result.access_token,
        refreshToken: result.refresh_token,
        user: result.user,
        tenant: result.tenant,
        scopeName: result.scope
      })
      await this.refreshMe('platform')
      return result
    },

    async startImpersonation(ticket: string) {
      const result = await adminImpersonate(adminClient, { query: { ticket } })
      this.setSession('admin', {
        accessToken: result.access_token,
        refreshToken: result.refresh_token,
        user: result.user,
        tenant: result.tenant,
        scopeName: result.scope,
        readonly: result.readonly,
        expiresAt: result.expires_at,
        impersonationId: result.impersonation_id
      })
      const state = this.scopeState('admin')
      state.readonly = true
      state.impersonationExpiresAt = result.expires_at
      await this.refreshMe('admin')
      return result
    },

    async refreshMe(scope: Scope) {
      const me = scope === 'platform' ? await platformMe(platformClient) : await adminMe(adminClient)
      this.applyMe(scope, me)
      const state = this.scopeState(scope)
      state.bootstrapped = true
      return me
    },

    async bootstrap(scope: Scope) {
      const state = this.scopeState(scope)
      if (state.bootstrapped || state.booting) return
      state.booting = true
      try {
        if (!getAccessToken(scope)) {
          if (!getRefreshToken(scope)) return
          const ok = await refreshOnce(scope)
          if (!ok) {
            clearStored(scope)
            return
          }
        }
        await this.refreshMe(scope)
        const stored = readStored(scope)
        state.readonly = isReadonlySession(scope)
        state.impersonationExpiresAt = stored?.expires_at ?? null
      } catch {
        clearStored(scope)
        state.user = null
        state.permissions = []
      } finally {
        state.bootstrapped = true
        state.booting = false
      }
    },

    async logout(scope: Scope) {
      const refreshToken = getRefreshToken(scope)
      try {
        if (scope === 'platform') {
          await platformLogout(platformClient, { body: refreshToken ? { refresh_token: refreshToken } : undefined })
        } else {
          await adminLogout(adminClient, { body: refreshToken ? { refresh_token: refreshToken } : undefined })
        }
      } catch {
        // 忽略退出接口异常，本地会话必须清理
      }
      this.reset(scope)
    },

    reset(scope: Scope) {
      clearStored(scope)
      if (scope === 'platform') this.platform = emptyState()
      else this.admin = emptyState()
    }
  }
})
