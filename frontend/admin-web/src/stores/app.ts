import { defineStore } from 'pinia'

export type ThemeMode = 'light' | 'dark' | 'auto'

const THEME_KEY = 'recruit_admin_theme'

function readTheme(): ThemeMode {
  const saved = localStorage.getItem(THEME_KEY)
  return saved === 'light' || saved === 'dark' || saved === 'auto' ? saved : 'auto'
}

function systemPrefersDark() {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

/** 把主题落到 <html>：Element Plus 的 dark 变量与 tokens.css 都认 .dark 类 */
function applyTheme(mode: ThemeMode): 'light' | 'dark' {
  const resolved = mode === 'auto' ? (systemPrefersDark() ? 'dark' : 'light') : mode
  const root = document.documentElement
  root.classList.toggle('dark', resolved === 'dark')
  root.dataset.theme = resolved
  return resolved
}

let systemListenerBound = false

export const useAppStore = defineStore('app', {
  state: () => ({
    collapsed: localStorage.getItem('recruit_admin_sidebar') === '1',
    /** 用户手动折叠过后，不再按窗口宽度自动折叠，避免与手动操作打架 */
    userToggled: localStorage.getItem('recruit_admin_sidebar') !== null,
    /** 用户选择的主题：auto 表示跟随系统 */
    theme: readTheme() as ThemeMode,
    /** 实际生效的主题，auto 由系统偏好解析而来 */
    resolvedTheme: 'light' as 'light' | 'dark'
  }),
  actions: {
    /** 应用启动时调用一次：落地主题并订阅系统偏好变化 */
    initTheme() {
      this.resolvedTheme = applyTheme(this.theme)
      if (systemListenerBound) return
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (this.theme === 'auto') this.resolvedTheme = applyTheme(this.theme)
      })
      systemListenerBound = true
    },
    setTheme(mode: ThemeMode) {
      this.theme = mode
      localStorage.setItem(THEME_KEY, mode)
      this.resolvedTheme = applyTheme(mode)
    },
    /** 顶栏按钮：在亮/暗之间直接切换，不经过 auto */
    toggleTheme() {
      this.setTheme(this.resolvedTheme === 'dark' ? 'light' : 'dark')
    },
    toggle() {
      this.collapsed = !this.collapsed
      this.userToggled = true
      localStorage.setItem('recruit_admin_sidebar', this.collapsed ? '1' : '0')
    },
    /** 窄屏（< 1200）自动折叠侧栏，宽屏自动展开；用户手动切换过则保持其选择 */
    syncToViewport(width: number) {
      if (this.userToggled) return
      this.collapsed = width < 1200
    }
  }
})
