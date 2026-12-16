<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminGetApplication } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import { APPLICATION_STATUS } from '@/dict/status'
import { educationLabel, formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const detail = ref<any>(null)
const loading = ref(false)
const errorText = ref('')
const trace = ref('')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    detail.value = await adminGetApplication(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="`投递详情 #${id}`">
      <el-button @click="router.back()">返回</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="detail">
      <div class="panel">
        <dl class="detail-grid">
          <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="detail.status" :dict="APPLICATION_STATUS" /></dd></div>
          <div class="detail-item"><dt>职位</dt><dd>{{ detail.job?.title || '—' }}</dd></div>
          <div class="detail-item"><dt>企业</dt><dd>{{ detail.company?.name || '—' }}</dd></div>
          <div class="detail-item"><dt>求职者</dt><dd>{{ detail.candidate?.realname || detail.candidate?.nickname || '—' }}</dd></div>
          <div class="detail-item"><dt>联系电话</dt><dd>{{ detail.candidate?.mobile_masked || '—' }}</dd></div>
          <div class="detail-item"><dt>来源</dt><dd>{{ detail.source || '—' }}</dd></div>
          <div class="detail-item"><dt>投递时间</dt><dd>{{ formatDateTime(detail.created_at) }}</dd></div>
          <div class="detail-item"><dt>最近动作</dt><dd>{{ formatDateTime(detail.last_action_at) }}</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <h3>简历摘要</h3>
        <dl v-if="detail.resume" class="detail-grid">
          <div class="detail-item"><dt>简历</dt><dd>{{ detail.resume.title || '—' }}</dd></div>
          <div class="detail-item"><dt>姓名</dt><dd>{{ detail.resume.name || '—' }}</dd></div>
          <div class="detail-item"><dt>年龄</dt><dd>{{ detail.resume.age ?? '—' }}</dd></div>
          <div class="detail-item"><dt>学历</dt><dd>{{ educationLabel(detail.resume.education_level) }}</dd></div>
          <div class="detail-item"><dt>经验</dt><dd>{{ detail.resume.experience_years ?? '—' }} 年</dd></div>
          <div class="detail-item"><dt>期望城市</dt><dd>{{ detail.resume.expect_city || '—' }}</dd></div>
        </dl>
        <el-empty v-else description="无简历快照" :image-size="50" />
        <el-link v-if="detail.resume_id" type="primary" @click="router.push(`/recruit/resumes/${detail.resume_id}`)">查看完整简历</el-link>
      </div>

      <div class="panel mt">
        <h3>流转记录</h3>
        <el-empty v-if="!(detail.events ?? []).length" description="暂无记录" :image-size="50" />
        <el-timeline v-else>
          <el-timeline-item
            v-for="event in detail.events"
            :key="event.id"
            :timestamp="formatDateTime(event.created_at)"
            placement="top"
          >
            <div>
              <StatusTag :value="event.to_status" :dict="APPLICATION_STATUS" />
              <span class="muted"> · {{ event.operator_type }} {{ event.operator_name || '' }}</span>
            </div>
            <div v-if="event.remark" class="muted">{{ event.remark }}</div>
          </el-timeline-item>
        </el-timeline>
      </div>
    </template>
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 10px;
  font-size: 15px;
}

.mt {
  margin-top: 12px;
}
</style>
