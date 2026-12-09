<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminGetAgreement, adminPublishAgreement, adminUpdateAgreement } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { AGREEMENT_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const agreement = ref<any>(null)
const form = ref({ title: '', summary: '', content: '', requires_consent: true, change_note: '' })
const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const trace = ref('')

async function load() {
  loading.value = true
  try {
    const data = await adminGetAgreement(adminClient, { id })
    agreement.value = data
    form.value = {
      title: data.title,
      summary: data.summary || '',
      content: data.content || '',
      requires_consent: Boolean(data.requires_consent),
      change_note: data.change_note || ''
    }
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  errorText.value = ''
  try {
    await adminUpdateAgreement(adminClient, {
      id,
      body: {
        title: form.value.title,
        summary: form.value.summary || null,
        content: form.value.content,
        requires_consent: form.value.requires_consent,
        change_note: form.value.change_note || null
      }
    })
    ElMessage.success('保存成功')
    await load()
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    saving.value = false
  }
}

async function publish() {
  try {
    await adminPublishAgreement(adminClient, { id })
    ElMessage.success('已发布')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="agreement?.title || '协议详情'" :description="agreement ? `${agreement.code} · v${agreement.version}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      <PermissionButton code="agreement.publish" type="success" @click="publish">发布新版本</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="agreement" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="agreement.status" :dict="AGREEMENT_STATUS" /></dd></div>
        <div class="detail-item"><dt>生效时间</dt><dd>{{ formatDateTime(agreement.effective_at) }}</dd></div>
        <div class="detail-item"><dt>发布时间</dt><dd>{{ formatDateTime(agreement.published_at) }}</dd></div>
        <div class="detail-item"><dt>发布人</dt><dd>{{ agreement.published_by?.nickname || '—' }}</dd></div>
      </dl>
    </div>

    <div class="panel mt">
      <el-form label-width="92px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="摘要"><el-input v-model="form.summary" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="变更说明"><el-input v-model="form.change_note" placeholder="发布时将写入变更记录" /></el-form-item>
        <el-form-item label="需要同意"><el-switch v-model="form.requires_consent" /></el-form-item>
        <el-form-item label="正文"><el-input v-model="form.content" type="textarea" :rows="18" /></el-form-item>
      </el-form>
    </div>
  </div>
</template>

<style scoped>
.mt {
  margin-top: 12px;
}
</style>
