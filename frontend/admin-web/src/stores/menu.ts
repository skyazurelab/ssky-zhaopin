import { defineStore } from 'pinia'
import { adminGetMenus, platformMenus } from '@recruit/sdk'
import { adminClient, platformClient } from '@/api/client'
import { REGISTERED_PATHS } from '@/router/routes'
import { useSessionStore } from './session'

export interface NavItem {
  id: number
  name: string
  path: string
  icon?: string
  children: NavItem[]
  permission?: string
}

/** 后端 /admin/v1/menus 异常时的兜底菜单，与 adminusers.menuTree() 保持一致 */
export const FALLBACK_MENU: NavItem[] = [
  { id: 1, name: '工作台', path: '/dashboard', icon: 'dashboard', children: [], permission: 'dashboard' },
  {
    id: 2,
    name: '招聘管理',
    path: '/recruit',
    icon: 'briefcase',
    children: [
      { id: 21, name: '职位管理', path: '/recruit/jobs', children: [], permission: 'job_post.list' },
      { id: 22, name: '简历管理', path: '/recruit/resumes', children: [], permission: 'resume.list' },
      { id: 23, name: '投递管理', path: '/recruit/applications', children: [], permission: 'application.list' },
      { id: 24, name: '面试管理', path: '/recruit/interviews', children: [], permission: 'interview.list' },
      { id: 25, name: '求职者管理', path: '/recruit/job-seekers', children: [], permission: 'user.list' }
    ]
  },
  { id: 3, name: '企业管理', path: '/recruit/companies', icon: 'building', children: [], permission: 'company.list' },
  {
    id: 4,
    name: '内容运营',
    path: '/content',
    icon: 'file-text',
    children: [
      { id: 41, name: '资讯管理', path: '/content/articles', children: [], permission: 'article.read' },
      { id: 42, name: '招聘会', path: '/content/job-fairs', children: [], permission: 'job_fair.read' },
      { id: 43, name: '内容审核', path: '/content/moderation', children: [], permission: 'moderation.queue' },
      { id: 44, name: '广告位', path: '/content/banners', children: [], permission: 'banner.list' },
      { id: 45, name: '直播管理', path: '/content/live-rooms', children: [], permission: 'live_room.read' },
      { id: 46, name: '红包活动', path: '/content/red-packets', children: [], permission: 'red_packet.read' },
      { id: 47, name: '公告管理', path: '/content/announcements', children: [], permission: 'notice' },
      { id: 48, name: '分销记录', path: '/content/distribution', children: [], permission: 'distribution.read' }
    ]
  },
  {
    id: 6,
    name: '交易管理',
    path: '/finance',
    icon: 'wallet',
    children: [
      { id: 61, name: '订单管理', path: '/finance/orders', children: [], permission: 'order.list' },
      { id: 62, name: '发票管理', path: '/finance/invoices', children: [], permission: 'invoice.list' },
      { id: 63, name: '套餐与订阅', path: '/finance/plans', children: [], permission: 'package.list' }
    ]
  },
  {
    id: 7,
    name: '客户服务',
    path: '/service',
    icon: 'chat-dot-round',
    children: [
      { id: 71, name: '意见反馈', path: '/service/feedback', children: [], permission: 'feedback.list' },
      { id: 72, name: '举报投诉', path: '/service/complaints', children: [], permission: 'complaint.list' }
    ]
  },
  {
    id: 5,
    name: '系统设置',
    path: '/system',
    icon: 'settings',
    children: [
      { id: 51, name: '账号管理', path: '/system/users', children: [], permission: 'admin_user.read' },
      { id: 52, name: '角色权限', path: '/system/roles', children: [], permission: 'role.read' },
      { id: 53, name: '协议管理', path: '/content/agreements', children: [], permission: 'agreement.read' },
      { id: 54, name: '消息推送', path: '/system/notifications', children: [], permission: 'notification.send' },
      { id: 55, name: '通知模板', path: '/system/notification-templates', children: [], permission: 'notification.template' },
      { id: 56, name: '数据字典', path: '/system/dictionaries', children: [], permission: 'dictionary' },
      { id: 57, name: '参数设置', path: '/system/settings', children: [], permission: 'setting' },
      { id: 58, name: '操作日志', path: '/system/audit-logs', children: [], permission: 'audit_log' },
      { id: 59, name: '敏感词', path: '/system/sensitive-words', children: [], permission: 'sensitive_word.read' },
      { id: 60, name: '文件库', path: '/system/files', children: [], permission: 'file.list' }
    ]
  }
]

export const PLATFORM_MENU: NavItem[] = [
  { id: 101, name: '租户管理', path: '/platform/tenants', icon: 'office-building', children: [], permission: 'platform_tenant' },
  { id: 102, name: '套餐模板', path: '/platform/packages', icon: 'box', children: [], permission: 'platform_package' },
  { id: 103, name: '平台审计', path: '/platform/audit-logs', icon: 'document', children: [], permission: 'platform_audit_log' }
]

/** 平台菜单优先取后端 /platform/v1/menus，接口异常时回退到本地清单 */
export async function loadPlatformMenu(can: (code?: string) => boolean): Promise<NavItem[]> {
  try {
    const result = await platformMenus(platformClient)
    return filterByPermission(toNav(result.list ?? []), can)
  } catch {
    return filterByPermission(PLATFORM_MENU, can)
  }
}

/** 后端菜单节点：租户菜单无 permission（服务端已过滤），平台菜单带 permission */
interface MenuNode {
  id: number
  name: string
  path: string
  icon?: string | null
  sort?: number
  permission?: string | null
  children?: MenuNode[]
}

function toNav(items: MenuNode[]): NavItem[] {
  return items
    .slice()
    .sort((a, b) => (a.sort ?? 0) - (b.sort ?? 0))
    .map((item) => ({
      id: item.id,
      name: item.name,
      path: item.path,
      icon: item.icon || undefined,
      permission: item.permission || undefined,
      children: toNav(item.children ?? [])
    }))
}

function filterByPermission(items: NavItem[], can: (code?: string) => boolean): NavItem[] {
  const result: NavItem[] = []
  for (const item of items) {
    const children = filterByPermission(item.children, can)
    if (item.permission && !can(item.permission)) continue
    if (item.children.length > 0 && children.length === 0) continue
    result.push({ ...item, children })
  }
  return result
}

export interface Crumb {
  name: string
  path?: string
}

/**
 * 按当前路径从菜单树推导面包屑：一级分组 → 叶子页。
 * 详情页（如 /finance/orders/12）在菜单里只有列表项，因此按最长前缀匹配回落到列表。
 * 菜单未加载或路径未命中时只返回页面标题，不编造层级。
 */
export function breadcrumbOf(items: NavItem[], path: string, title?: string): Crumb[] {
  const match = (candidate: string) => path === candidate || path.startsWith(`${candidate}/`)
  let bestParent: NavItem | null = null
  let bestLeaf: NavItem | null = null
  for (const group of items) {
    if (!group.children.length) {
      if (match(group.path) && (!bestLeaf || group.path.length > bestLeaf.path.length)) bestLeaf = group
      continue
    }
    for (const child of group.children) {
      if (match(child.path) && (!bestLeaf || child.path.length > bestLeaf.path.length)) {
        bestLeaf = child
        bestParent = group
      }
    }
  }
  const crumbs: Crumb[] = []
  if (bestParent) crumbs.push({ name: bestParent.name })
  if (bestLeaf) crumbs.push({ name: bestLeaf.name, path: bestLeaf.path })
  // 详情页标题与列表项不同（职位详情 vs 职位管理），列表项名后面再补当前页标题。
  if (title && (!bestLeaf || title !== bestLeaf.name)) crumbs.push({ name: title })
  return crumbs.length ? crumbs : title ? [{ name: title }] : []
}

/** 菜单 path 必须在前端注册表命中，否则点击会落 404（开发期提示，不阻断渲染） */
function warnUnknownPaths(items: NavItem[]): void {
  if (import.meta.env.PROD) return
  const known = new Set(REGISTERED_PATHS)
  const walk = (nodes: NavItem[]) => {
    for (const node of nodes) {
      if (node.children.length) walk(node.children)
      else if (!known.has(node.path)) {
        console.warn(`[menu] 后端菜单 path 未在前端注册：${node.path}（${node.name}）`)
      }
    }
  }
  walk(items)
}

export const useMenuStore = defineStore('menu', {
  state: () => ({
    items: [] as NavItem[],
    loaded: false,
    source: 'unknown' as 'api' | 'fallback' | 'unknown'
  }),
  actions: {
    async load() {
      if (this.loaded) return
      const session = useSessionStore()
      let nav: NavItem[] = []
      try {
        const result = await adminGetMenus(adminClient)
        nav = toNav(result.list ?? [])
        this.source = 'api'
      } catch {
        nav = FALLBACK_MENU
        this.source = 'fallback'
      }
      this.items = filterByPermission(nav, (code) => session.can('admin', code))
      warnUnknownPaths(this.items)
      this.loaded = true
    },
    reset() {
      this.items = []
      this.loaded = false
      this.source = 'unknown'
    }
  }
})
