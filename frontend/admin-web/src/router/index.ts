import { createRouter, createWebHistory } from 'vue-router'
import { routes } from './routes'
import { useSessionStore } from '@/stores/session'

declare module 'vue-router' {
  interface RouteMeta {
    public?: boolean
    scope?: 'admin' | 'platform'
    permission?: string
    title?: string
  }
}

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach(async (to) => {
  const session = useSessionStore()
  const scope = to.meta.scope ?? 'admin'

  if (to.meta.public) return true

  if (!session.isAuthenticated(scope) || !session.scopeState(scope).bootstrapped) {
    await session.bootstrap(scope)
  }

  if (!session.isAuthenticated(scope)) {
    const loginName = scope === 'platform' ? 'platform-login' : 'login'
    return { name: loginName, query: { redirect: to.fullPath } }
  }

  if (to.meta.permission && !session.can(scope, to.meta.permission)) {
    return { name: 'forbidden', query: { from: to.fullPath } }
  }

  return true
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · 招聘运营后台` : '招聘运营后台'
})
