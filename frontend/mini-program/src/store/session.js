import { defineStore } from 'pinia'
import {
  clearSession,
  getAccessToken,
  getStoredScope,
  getStoredTenant,
  getStoredUser,
  saveSession,
  saveUser
} from '@/auth/storage'

export const useSessionStore = defineStore('session', {
  state: () => ({
    token: getAccessToken() || '',
    user: getStoredUser(),
    tenant: getStoredTenant(),
    scope: getStoredScope() || 'user',
    unreadNotifications: 0,
    unreadMessages: 0
  }),
  getters: {
    isLoggedIn: (state) => Boolean(state.token),
    displayName: (state) => (state.user && (state.user.nickname || state.user.mobile_masked)) || '求职者'
  },
  actions: {
    hydrate() {
      this.token = getAccessToken() || ''
      this.user = getStoredUser()
      this.tenant = getStoredTenant()
      this.scope = getStoredScope() || 'user'
    },
    setLogin(result) {
      saveSession(result)
      this.token = result.access_token
      this.user = result.user
      this.tenant = result.tenant
      this.scope = result.scope || 'user'
    },
    setUser(user) {
      this.user = user
      saveUser(user)
    },
    setUnread(notifications, messages) {
      if (typeof notifications === 'number') this.unreadNotifications = notifications
      if (typeof messages === 'number') this.unreadMessages = messages
    },
    logout() {
      clearSession()
      this.token = ''
      this.user = null
      this.tenant = null
      this.scope = 'user'
      this.unreadNotifications = 0
      this.unreadMessages = 0
    }
  }
})
