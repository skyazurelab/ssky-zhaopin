<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminGetComplaint, adminHandleComplaint } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { COMPLAINT_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const item = ref<any>(null)
const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const trace = ref('')
const dialog = reactive({ open: false, result: 'upheld', penalty: 'none', note: '', notify: true })

async function load() {
  loading.value = true
  try {
    item.value = await adminGetComplaint(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (dialog.note.trim().length < 5) {
    ElMessage.warning('请填写至少 5 个字的处理说明')
    return
  }
  saving.value = true
  try {
    await adminHandleComplaint(adminClient, {
      id,
      body: { result: dialog.result as any, penalty: dialog.penalty as any, note: dialog.note.trim(), notify: dialog.notify }
    })
    ElMessage.success('处理完成')
    dialog.open = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="`举报详情 #${id}`">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="complaint.handle" type="danger" @click="dialog.open = true">处理举报</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="item" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="item.status" :dict="COMPLAINT_STATUS" /></dd></div>
        <div class="detail-item"><dt>举报对象</dt><dd>{{ item.target_title || item.target_type }} #{{ item.target_id }}</dd></div>
        <div class="detail-item"><dt>举报原因</dt><dd>{{ item.reason }}</dd></div>
        <div class="detail-item"><dt>举报人</dt><dd>{{ item.anonymous ? '匿名' : item.submitter?.nickname || '—' }}</dd></div>
        <div class="detail-item"><dt>联系方式</dt><dd>{{ item.contact || '—' }}</dd></div>
        <div class="detail-item"><dt>同对象举报数</dt><dd>{{ item.same_target_count ?? 1 }}</dd></div>
        <div class="detail-item"><dt>提交时间</dt><dd>{{ formatDateTime(item.created_at) }}</dd></div>
        <div class="detail-item"><dt>处理时间</dt><dd>{{ formatDateTime(item.handled_at) }}</dd></div>
        <div class="detail-item"><dt>处理结果</dt><dd>{{ item.result || '—' }}</dd></div>
        <div class="detail-item"><dt>处罚</dt><dd>{{ item.penalty || '—' }}</dd></div>
      </dl>
      <h3 class="mt">举报描述</h3>
      <pre class="text">{{ item.description }}</pre>
      <div v-if="item.evidence_urls?.length">
        <el-image v-for="url in item.evidence_urls" :key="url" :src="url" :preview-src-list="item.evidence_urls" class="thumb" fit="cover" />
      </div>
      <template v-if="item.note">
        <h3 class="mt">处理说明</h3>
        <pre class="text">{{ item.note }}</pre>
      </template>
    </div>

    <el-dialog v-model="dialog.open" title="处理举报" width="500px">
      <el-form label-width="92px">
        <el-form-item label="处理结果">
          <el-radio-group v-model="dialog.result">
            <el-radio-button label="upheld">举报成立</el-radio-button>
            <el-radio-button label="rejected">举报不成立</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="处罚方式">
          <el-select v-model="dialog.penalty" style="width: 100%">
            <el-option label="不处罚" value="none" />
            <el-option label="警告" value="warning" />
            <el-option label="下架职位" value="offline_job" />
            <el-option label="停用企业" value="disable_company" />
            <el-option label="封禁用户" value="ban_user" />
          </el-select>
        </el-form-item>
        <el-form-item label="处理说明" required>
          <el-input v-model="dialog.note" type="textarea" :rows="3" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="通知举报人"><el-switch v-model="dialog.notify" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="danger" :loading="saving" @click="submit">提交处理</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
h3 {
  margin: 16px 0 8px;
  font-size: 15px;
}

.mt {
  margin-top: 16px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0;
}

.thumb {
  width: 96px;
  height: 96px;
  border-radius: 6px;
  margin-right: 8px;
}
</style>
