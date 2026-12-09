<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import TraceId from '@/components/TraceId.vue'
import { useSessionStore } from '@/stores/session'
import { errorMessage, errorTraceId } from '@/utils/error'
import { API_BASE_URL, TENANT_CODE } from '@/config'

const session = useSessionStore()
const router = useRouter()
const route = useRoute()

const username = ref('')
const password = ref('')
const loading = ref(false)
const errorText = ref('')
const errorTrace = ref('')

const expired = computed(() => route.query.expired === '1')

async function submit() {
  if (!username.value.trim() || !password.value) {
    ElMessage.warning('请输入账号与密码')
    return
  }
  loading.value = true
  errorText.value = ''
  errorTrace.value = ''
  try {
    await session.loginAdmin(username.value.trim(), password.value)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    ElMessage.success('登录成功')
    router.replace(redirect)
  } catch (error) {
    errorText.value = errorMessage(error)
    errorTrace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="brand">
        <span class="logo">招</span>
        <div>
          <h1>招聘运营后台</h1>
          <p>租户管理后台 · 请使用管理员账号登录</p>
        </div>
      </div>

      <el-alert v-if="expired" type="warning" :closable="false" show-icon title="登录状态已失效，请重新登录" class="mb" />
      <el-alert v-if="errorText" type="error" :closable="false" show-icon :title="errorText" class="mb">
        <template #default>
          <TraceId :value="errorTrace" />
        </template>
      </el-alert>

      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="管理员账号">
          <el-input v-model="username" size="large" autocomplete="username" placeholder="请输入账号" @keyup.enter="submit" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input
            v-model="password"
            type="password"
            size="large"
            autocomplete="current-password"
            show-password
            placeholder="请输入密码"
            @keyup.enter="submit"
          />
        </el-form-item>
        <el-button type="primary" size="large" class="submit" :loading="loading" @click="submit">登录</el-button>
      </el-form>

      <div class="foot">
        <span class="muted">接口：{{ API_BASE_URL || '同源' }}</span>
        <span v-if="TENANT_CODE" class="muted">租户：{{ TENANT_CODE }}</span>
        <router-link to="/platform/login">平台控制台入口</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background:
    radial-gradient(1100px 560px at 12% 18%, rgba(59, 130, 246, 0.38), transparent 62%),
    radial-gradient(900px 520px at 88% 84%, rgba(30, 64, 175, 0.42), transparent 62%),
    linear-gradient(140deg, #0b1220 0%, #142544 55%, #1e3a8a 100%);
  position: relative;
  overflow: hidden;
}

.auth-card {
  position: relative;
  width: 412px;
  max-width: 100%;
  background: #fff;
  border-radius: var(--app-radius-lg);
  padding: 32px;
  box-shadow: 0 24px 60px rgba(8, 15, 35, 0.4), 0 2px 6px rgba(8, 15, 35, 0.16);
}

.brand {
  display: flex;
  gap: 14px;
  align-items: center;
  margin-bottom: 24px;
}

.logo {
  width: 44px;
  height: 44px;
  flex: none;
  border-radius: 12px;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 700;
  box-shadow: 0 4px 12px rgba(37, 99, 235, 0.26);
}

h1 {
  margin: 0;
  font-size: 21px;
  font-weight: 600;
  letter-spacing: -0.2px;
  color: var(--app-text);
}

p {
  margin: 6px 0 0;
  color: var(--app-text-weak);
  font-size: 12px;
}

.mb {
  margin-bottom: 12px;
}

.submit {
  width: 100%;
  margin-top: 8px;
  height: 42px;
  font-size: 15px;
  letter-spacing: 1px;
}

.foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--app-border);
  font-size: 12px;
}

.foot .muted {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:deep(.el-form-item__label) {
  font-weight: 500;
  color: var(--app-text-sub);
  padding-bottom: 6px;
}
</style>

