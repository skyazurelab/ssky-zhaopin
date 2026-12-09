import { defineStore } from 'pinia'

export const useAppStore = defineStore('app', {
  state: () => ({
    collapsed: localStorage.getItem('recruit_admin_sidebar') === '1',
    /** 用户手动折叠过后，不再按窗口宽度自动折叠，避免与手动操作打架 */
    userToggled: localStorage.getItem('recruit_admin_sidebar') !== null
  }),
  actions: {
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
