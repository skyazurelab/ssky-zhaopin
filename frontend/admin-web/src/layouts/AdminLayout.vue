<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowDown,
  Briefcase,
  ChatDotRound,
  DataBoard,
  Document,
  Expand,
  Fold,
  Moon,
  OfficeBuilding,
  Setting,
  Sunny,
  Wallet
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useSessionStore } from '@/stores/session'
import { breadcrumbOf, useMenuStore } from '@/stores/menu'
import { useAppStore } from '@/stores/app'
import { formatDateTime } from '@/utils/format'

const session = useSessionStore()
const menu = useMenuStore()
const app = useAppStore()
const route = useRoute()
const router = useRouter()

const state = computed(() => session.scopeState('admin'))
const activePath = computed(() => (route.path.startsWith('/companies') ? '/recruit/companies' : route.path))
const crumbs = computed(() => breadcrumbOf(menu.items, route.path, route.meta.title as string | undefined))

const iconMap: Record<string, unknown> = {
  dashboard: DataBoard,
  briefcase: Briefcase,
  building: OfficeBuilding,
  'file-text': Document,
  settings: Setting,
  wallet: Wallet,
  'chat-dot-round': ChatDotRound
}

const impersonationText = computed(() => {
  if (!state.value.readonly) return ''
  const expiry = state.value.impersonationExpiresAt
  return expiry ? `平台代登录 · 只读会话，${formatDateTime(expiry)} 到期` : '平台代登录 · 只读会话'
})

const userInitial = computed(() => (state.value.user?.nickname || '未').slice(0, 1).toUpperCase())

function onViewportResize() {
  app.syncToViewport(window.innerWidth)
}

onMounted(() => {
  menu.load()
  app.syncToViewport(window.innerWidth)
  window.addEventListener('resize', onViewportResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onViewportResize)
})

async function logout() {
  await session.logout('admin')
  menu.reset()
  ElMessage.success('已退出登录')
  router.push({ name: 'login' })
}
</script>

<template>
  <el-container class="app-shell">
    <el-aside :width="app.collapsed ? '64px' : 'var(--app-sidebar-width)'" class="sidebar">
      <div class="brand">
        <span class="logo">招</span>
        <span v-if="!app.collapsed" class="brand-text">招聘运营后台</span>
      </div>
      <el-scrollbar>
        <el-menu
          :default-active="activePath"
          :collapse="app.collapsed"
          :collapse-transition="false"
          router
          background-color="transparent"
          class="sidebar-menu"
        >
          <template v-for="item in menu.items" :key="item.id">
            <el-sub-menu v-if="item.children.length" :index="item.path">
              <template #title>
                <el-icon v-if="item.icon"><component :is="iconMap[item.icon] || Document" /></el-icon>
                <span>{{ item.name }}</span>
              </template>
              <el-menu-item v-for="child in item.children" :key="child.id" :index="child.path">
                {{ child.name }}
              </el-menu-item>
            </el-sub-menu>
            <el-menu-item v-else :index="item.path">
              <el-icon v-if="item.icon"><component :is="iconMap[item.icon] || Document" /></el-icon>
              <template #title>{{ item.name }}</template>
            </el-menu-item>
          </template>
        </el-menu>
        <el-empty v-if="menu.loaded && !menu.items.length" description="当前账号无可用菜单" :image-size="60" />
      </el-scrollbar>
    </el-aside>

    <el-container>
      <el-header class="topbar">
        <div class="left">
          <el-button text :icon="app.collapsed ? Expand : Fold" @click="app.toggle()" />
          <el-breadcrumb class="crumbs" separator="/">
            <el-breadcrumb-item v-for="(crumb, index) in crumbs" :key="index" :to="crumb.path && index < crumbs.length - 1 ? crumb.path : undefined">
              {{ crumb.name }}
            </el-breadcrumb-item>
          </el-breadcrumb>
          <el-tag v-if="state.tenant" size="small" type="info" effect="plain">{{ state.tenant.name }}</el-tag>
          <el-tag v-if="menu.source === 'fallback'" size="small" type="warning" effect="plain">菜单降级</el-tag>
        </div>
        <div class="right">
          <el-tooltip :content="app.resolvedTheme === 'dark' ? '切换到浅色主题' : '切换到深色主题'" placement="bottom">
            <el-button text :icon="app.resolvedTheme === 'dark' ? Sunny : Moon" @click="app.toggleTheme()" />
          </el-tooltip>
          <el-dropdown trigger="click">
            <span class="user">
              <span class="avatar">{{ userInitial }}</span>
              <span class="user-name">{{ state.user?.nickname || '未登录' }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item disabled>{{ state.roles.join('、') || '无角色' }}</el-dropdown-item>
                <el-dropdown-item divided @click="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <div v-if="impersonationText" class="readonly-banner">
        <el-icon><Document /></el-icon>
        {{ impersonationText }}
        <el-button size="small" text @click="logout">退出代登录</el-button>
      </div>

      <el-main class="main">
        <RouterView v-slot="{ Component }">
          <component :is="Component" />
        </RouterView>
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.app-shell {
  height: 100%;
}

.sidebar {
  background: var(--app-sidebar-bg);
  color: var(--app-sidebar-text);
  transition: width 0.2s ease;
  overflow: hidden;
  box-shadow: var(--app-sidebar-shadow);
  z-index: 10;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--app-header-height);
  padding: 0 16px;
  border-bottom: 1px solid var(--app-sidebar-border);
  flex: none;
}

.logo {
  width: 30px;
  height: 30px;
  flex: none;
  border-radius: 9px;
  background: var(--app-brand-gradient);
  color: var(--app-brand-contrast);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  box-shadow: var(--app-brand-shadow);
}

.brand-text {
  font-size: 14px;
  font-weight: 600;
  white-space: nowrap;
  letter-spacing: 0.3px;
  color: var(--app-sidebar-brand-text);
}

.sidebar-menu {
  border-right: none;
  padding: 8px 0;
  --el-menu-text-color: var(--app-sidebar-menu-text);
  --el-menu-hover-bg-color: var(--app-sidebar-hover-bg);
  --el-menu-active-color: var(--app-sidebar-active-text);
  --el-menu-bg-color: transparent;
}

.sidebar-menu :deep(.el-menu-item),
.sidebar-menu :deep(.el-sub-menu__title) {
  height: 42px;
  line-height: 42px;
  position: relative;
  transition: background 0.15s ease, color 0.15s ease;
}

/* 展开态做成圆角胶囊，折叠态保持 Element 默认居中布局 */
.sidebar-menu:not(.el-menu--collapse) :deep(.el-menu-item),
.sidebar-menu:not(.el-menu--collapse) :deep(.el-sub-menu__title) {
  margin: 2px 10px;
  border-radius: var(--app-radius);
}

/* 折叠态：内缩成圆角方块，避免整列铺满色块 */
.sidebar-menu.el-menu--collapse :deep(.el-menu-item) {
  margin: 2px 8px;
  padding: 0 !important;
  border-radius: var(--app-radius);
  justify-content: center;
}

/* 折叠态下子菜单折叠成图标时，用底色标示其下存在激活项 */
.sidebar-menu.el-menu--collapse :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
  background: var(--app-sidebar-sub-active-bg);
  border-radius: var(--app-radius);
  color: var(--app-sidebar-active-text);
  margin: 2px 8px;
  padding: 0 !important;
  justify-content: center;
}

.sidebar-menu :deep(.el-menu-item:hover),
.sidebar-menu :deep(.el-sub-menu__title:hover) {
  color: var(--app-sidebar-active-text);
}

.sidebar-menu :deep(.el-menu-item.is-active) {
  background: var(--app-sidebar-active-bg);
  color: var(--app-sidebar-active-text);
  font-weight: 600;
}

.sidebar-menu :deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 16px;
  border-radius: 0 3px 3px 0;
  background: var(--app-sidebar-dot);
}

.topbar {
  height: var(--app-header-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--app-panel);
  border-bottom: 1px solid var(--app-border);
  padding: 0 20px;
  box-shadow: var(--app-shadow-sm);
}

.left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.right {
  display: flex;
  align-items: center;
  gap: 6px;
}

.crumbs :deep(.el-breadcrumb__item) {
  font-size: 14px;
}
.crumbs :deep(.el-breadcrumb__inner.is-link) {
  color: var(--app-primary);
  font-weight: 500;
}
.crumbs :deep(.el-breadcrumb__separator) {
  margin: 0 8px;
  color: var(--app-text-weak);
}

.user {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: var(--app-text-sub);
  padding: 4px 8px 4px 4px;
  border-radius: 999px;
  transition: background 0.15s ease;
  outline: none;
}

.user:hover {
  background: var(--app-bg-deep);
}

.avatar {
  width: 28px;
  height: 28px;
  flex: none;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--app-brand-gradient);
  color: var(--app-brand-contrast);
  font-size: 12px;
  font-weight: 600;
}

.user-name {
  font-size: 13px;
  font-weight: 500;
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.main {
  padding: 0;
  overflow: auto;
}
</style>

