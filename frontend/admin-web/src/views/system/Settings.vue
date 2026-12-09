<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminGetSettings, adminUpdateSettings, type TenantSettings } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const updatedAt = ref<string | null>(null)
const updatedBy = ref<string>('—')
const tab = ref('site')

const form = reactive({
  site: {
    name: '',
    logo_url: '',
    favicon_url: '',
    seo_title: '',
    seo_keywords: '',
    seo_description: ''
  },
  contact: {
    service_phone: '',
    service_wechat: '',
    service_email: '',
    work_time: '',
    address: '',
    longitude: null as number | null,
    latitude: null as number | null
  },
  recruit: {
    job_review_required: true,
    job_expire_days: 30,
    resume_visibility_default: 'applied_only',
    allow_anonymous_apply: false,
    max_job_posts_per_company: null as number | null
  },
  notify: {
    sms_enabled: true,
    email_enabled: false,
    wechat_subscribe_enabled: true,
    daily_sms_limit: null as number | null
  }
})

function fill(data: TenantSettings) {
  form.site.name = data.site?.name ?? ''
  form.site.logo_url = data.site?.logo_url ?? ''
  form.site.favicon_url = data.site?.favicon_url ?? ''
  form.site.seo_title = data.site?.seo_title ?? ''
  form.site.seo_keywords = data.site?.seo_keywords ?? ''
  form.site.seo_description = data.site?.seo_description ?? ''
  form.contact.service_phone = data.contact?.service_phone ?? ''
  form.contact.service_wechat = data.contact?.service_wechat ?? ''
  form.contact.service_email = data.contact?.service_email ?? ''
  form.contact.work_time = data.contact?.work_time ?? ''
  form.contact.address = data.contact?.address ?? ''
  form.contact.longitude = data.contact?.longitude ?? null
  form.contact.latitude = data.contact?.latitude ?? null
  form.recruit.job_review_required = data.recruit?.job_review_required ?? true
  form.recruit.job_expire_days = data.recruit?.job_expire_days ?? 30
  form.recruit.resume_visibility_default = data.recruit?.resume_visibility_default ?? 'applied_only'
  form.recruit.allow_anonymous_apply = data.recruit?.allow_anonymous_apply ?? false
  form.recruit.max_job_posts_per_company = data.recruit?.max_job_posts_per_company ?? null
  form.notify.sms_enabled = data.notify?.sms_enabled ?? true
  form.notify.email_enabled = data.notify?.email_enabled ?? false
  form.notify.wechat_subscribe_enabled = data.notify?.wechat_subscribe_enabled ?? true
  form.notify.daily_sms_limit = data.notify?.daily_sms_limit ?? null
  updatedAt.value = data.updated_at ?? null
  updatedBy.value = data.updated_by?.nickname || '—'
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    fill(await adminGetSettings(adminClient))
  } catch (error) {
    errorText.value = errorMessage(error)
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const result = await adminUpdateSettings(adminClient, {
      body: {
        site: {
          name: form.site.name.trim() || undefined,
          logo_url: form.site.logo_url.trim() || null,
          favicon_url: form.site.favicon_url.trim() || null,
          seo_title: form.site.seo_title.trim() || null,
          seo_keywords: form.site.seo_keywords.trim() || null,
          seo_description: form.site.seo_description.trim() || null
        },
        contact: {
          service_phone: form.contact.service_phone.trim() || null,
          service_wechat: form.contact.service_wechat.trim() || null,
          service_email: form.contact.service_email.trim() || null,
          work_time: form.contact.work_time.trim() || null,
          address: form.contact.address.trim() || null,
          longitude: form.contact.longitude,
          latitude: form.contact.latitude
        },
        recruit: {
          job_review_required: form.recruit.job_review_required,
          job_expire_days: Number(form.recruit.job_expire_days) || 30,
          resume_visibility_default: form.recruit.resume_visibility_default as any,
          allow_anonymous_apply: form.recruit.allow_anonymous_apply,
          max_job_posts_per_company: form.recruit.max_job_posts_per_company
        },
        notify: {
          sms_enabled: form.notify.sms_enabled,
          email_enabled: form.notify.email_enabled,
          wechat_subscribe_enabled: form.notify.wechat_subscribe_enabled,
          daily_sms_limit: form.notify.daily_sms_limit
        }
      }
    })
    fill(result)
    ElMessage.success('系统设置已保存')
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="参数设置" description="站点信息、联系方式、招聘规则与通知开关；保存后对 C 端与企业端生效">
      <el-button @click="load">重新加载</el-button>
      <PermissionButton code="setting.update" type="primary" :loading="saving" @click="save">保存设置</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel" v-loading="loading">
      <div class="muted mb12">最近更新：{{ formatDateTime(updatedAt) }} · 操作人 {{ updatedBy }}</div>
      <el-tabs v-model="tab">
        <el-tab-pane label="站点信息" name="site">
          <el-form label-width="120px" style="max-width: 640px">
            <el-form-item label="站点名称"><el-input v-model="form.site.name" maxlength="64" /></el-form-item>
            <el-form-item label="Logo 地址"><el-input v-model="form.site.logo_url" placeholder="https://..." /></el-form-item>
            <el-form-item label="Favicon 地址"><el-input v-model="form.site.favicon_url" placeholder="https://..." /></el-form-item>
            <el-form-item label="SEO 标题"><el-input v-model="form.site.seo_title" maxlength="120" /></el-form-item>
            <el-form-item label="SEO 关键词"><el-input v-model="form.site.seo_keywords" maxlength="200" /></el-form-item>
            <el-form-item label="SEO 描述">
              <el-input v-model="form.site.seo_description" type="textarea" :rows="3" maxlength="300" show-word-limit />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="联系方式" name="contact">
          <el-form label-width="120px" style="max-width: 640px">
            <el-form-item label="客服电话"><el-input v-model="form.contact.service_phone" maxlength="32" /></el-form-item>
            <el-form-item label="客服微信"><el-input v-model="form.contact.service_wechat" maxlength="64" /></el-form-item>
            <el-form-item label="客服邮箱"><el-input v-model="form.contact.service_email" maxlength="64" /></el-form-item>
            <el-form-item label="工作时间"><el-input v-model="form.contact.work_time" placeholder="如 周一至周五 09:00-18:00" /></el-form-item>
            <el-form-item label="办公地址"><el-input v-model="form.contact.address" maxlength="200" /></el-form-item>
            <el-form-item label="经纬度">
              <el-input-number v-model="form.contact.longitude" :precision="6" :controls="false" placeholder="经度" style="width: 180px" />
              <el-input-number
                v-model="form.contact.latitude"
                :precision="6"
                :controls="false"
                placeholder="纬度"
                style="width: 180px; margin-left: 8px"
              />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="招聘规则" name="recruit">
          <el-form label-width="160px" style="max-width: 640px">
            <el-form-item label="职位需审核">
              <el-switch v-model="form.recruit.job_review_required" active-text="发布前需人工审核" />
            </el-form-item>
            <el-form-item label="职位有效期（天）">
              <el-input-number v-model="form.recruit.job_expire_days" :min="1" :max="365" />
            </el-form-item>
            <el-form-item label="简历默认可见性">
              <el-select v-model="form.recruit.resume_visibility_default" style="width: 220px">
                <el-option label="公开" value="public" />
                <el-option label="仅投递企业可见" value="applied_only" />
                <el-option label="隐藏" value="hidden" />
              </el-select>
            </el-form-item>
            <el-form-item label="允许匿名投递">
              <el-switch v-model="form.recruit.allow_anonymous_apply" />
            </el-form-item>
            <el-form-item label="单企业职位上限">
              <el-input-number v-model="form.recruit.max_job_posts_per_company" :min="1" :max="9999" placeholder="留空不限制" />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="通知开关" name="notify">
          <el-form label-width="160px" style="max-width: 640px">
            <el-form-item label="短信通知"><el-switch v-model="form.notify.sms_enabled" /></el-form-item>
            <el-form-item label="邮件通知"><el-switch v-model="form.notify.email_enabled" /></el-form-item>
            <el-form-item label="微信订阅消息"><el-switch v-model="form.notify.wechat_subscribe_enabled" /></el-form-item>
            <el-form-item label="每日短信上限">
              <el-input-number v-model="form.notify.daily_sms_limit" :min="1" :max="100000" placeholder="留空不限制" />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<style scoped>
.mb12 {
  margin-bottom: 12px;
}
</style>
