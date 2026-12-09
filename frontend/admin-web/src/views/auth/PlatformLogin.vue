<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import TraceId from '@/components/TraceId.vue'
import { useSessionStore } from '@/stores/session'
import { errorMessage, errorTraceId } from '@/utils/error'
import { API_BASE_URL } from '@/config'

const session = useSessionStore()
const router = useRouter()
const route = useRoute()

const username = ref('')
const password = ref('')
const totpCode = ref('')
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
    await session.loginPlatform(username.value.trim(), password.value, totpCode.value.trim() || undefined)
    ElMessage.success('平台登录成功')
    router.replace('/platform/tenants')
  } catch (error) {
    errorText.value = errorMessage(error)
    errorTrace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page platform">
    <div class="auth-card">
      <div class="brand">
        <span class="logo">P</span>
        <div>
          <h1>平台控制台</h1>
          <p>跨租户运营 · 仅限平台运营账号</p>
        </div>
      </div>

      <el-alert v-if="expired" type="warning" :closable="false" show-icon title="登录状态已失效，请重新登录" class="mb" />
      <el-alert v-if="errorText" type="error" :closable="false" show-icon :title="errorText" class="mb">
        <template #default>
          <TraceId :value="errorTrace" />
        </template>
      </el-alert>

      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="平台账号">
          <el-input v-model="username" size="large" placeholder="请输入平台账号" @keyup.enter="submit" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" size="large" show-password placeholder="请输入密码" @keyup.enter="submit" />
        </el-form-item>
        <el-form-item label="动态验证码（如已开启）">
          <el-input v-model="totpCode" size="large" maxlength="6" placeholder="6 位动态验证码，可留空" @keyup.enter="submit" />
        </el-form-item>
        <el-button type="danger" size="large" class="submit" :loading="loading" @click="submit">进入平台控制台</el-button>
      </el-form>

      <div class="foot">
        <span class="muted">接口：{{ API_BASE_URL || '同源' }}</span>
        <router-link to="/login">租户后台入口</router-link>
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
    radial-gradient(1100px 560px at 12% 18%, rgba(248, 113, 113, 0.32), transparent 62%),
    radial-gradient(900px 520px at 88% 84%, rgba(127, 29, 29, 0.42), transparent 62%),
    linear-gradient(140deg, #120b12 0%, #241218 55%, #7f1d1d 100%);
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
  box-shadow: 0 24px 60px rgba(35, 8, 12, 0.4), 0 2px 6px rgba(35, 8, 12, 0.16);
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
  background: linear-gradient(135deg, #f87171 0%, #dc2626 100%);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 700;
  box-shadow: 0 6px 16px rgba(220, 38, 38, 0.32);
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
  letter-spacing: 0.5px;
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
