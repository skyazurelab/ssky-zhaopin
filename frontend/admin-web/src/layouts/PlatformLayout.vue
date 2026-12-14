<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowDown, Box, Document, Moon, OfficeBuilding, Sunny } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useSessionStore } from '@/stores/session'
import { useAppStore } from '@/stores/app'
import { breadcrumbOf, loadPlatformMenu, PLATFORM_MENU, type NavItem } from '@/stores/menu'

const session = useSessionStore()
const app = useAppStore()
const route = useRoute()
const router = useRouter()

const state = computed(() => session.scopeState('platform'))
const items = ref<NavItem[]>(PLATFORM_MENU.filter((item) => session.can('platform', item.permission)))
const crumbs = computed(() => breadcrumbOf(items.value, route.path, route.meta.title as string | undefined))
onMounted(async () => {
  items.value = await loadPlatformMenu((code) => session.can('platform', code))
})
const userInitial = computed(() => (state.value.user?.nickname || '未').slice(0, 1).toUpperCase())

const iconMap: Record<string, unknown> = {
  'office-building': OfficeBuilding,
  box: Box,
  document: Document
}

async function logout() {
  await session.logout('platform')
  ElMessage.success('已退出平台控制台')
  router.push({ name: 'platform-login' })
}
</script>

<template>
  <el-container class="app-shell platform-shell">
    <el-aside width="220px" class="sidebar">
      <div class="brand">
        <span class="logo">P</span>
        <span class="brand-text">平台控制台</span>
      </div>
      <el-menu :default-active="route.path" router background-color="transparent" class="sidebar-menu">
        <el-menu-item v-for="item in items" :key="item.id" :index="item.path">
          <el-icon><component :is="iconMap[item.icon || 'document'] || Document" /></el-icon>
          <span>{{ item.name }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="topbar">
        <div class="left">
          <el-breadcrumb class="crumbs" separator="/">
            <el-breadcrumb-item v-for="(crumb, index) in crumbs" :key="index" :to="crumb.path && index < crumbs.length - 1 ? crumb.path : undefined">
              {{ crumb.name }}
            </el-breadcrumb-item>
          </el-breadcrumb>
          <el-tag size="small" type="danger" effect="plain">平台域</el-tag>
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
      <el-main class="main">
        <RouterView />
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

.sidebar-menu :deep(.el-menu-item) {
  height: 42px;
  line-height: 42px;
  margin: 2px 10px;
  border-radius: var(--app-radius);
  position: relative;
  transition: background 0.15s ease, color 0.15s ease;
}

.sidebar-menu :deep(.el-menu-item:hover) {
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
  color: var(--app-brand-strong);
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

