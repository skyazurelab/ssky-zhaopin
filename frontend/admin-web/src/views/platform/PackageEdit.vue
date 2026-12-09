<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { platformCreatePackage, platformGetPackage, platformUpdatePackage } from '@recruit/sdk'
import { platformClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { errorMessage } from '@/utils/error'
import { yuanToCent } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const isNew = computed(() => route.params.id === 'new')
const packageId = computed(() => (isNew.value ? 0 : Number(route.params.id)))

const loading = ref(false)
const saving = ref(false)
const errorText = ref('')

const form = reactive({
  code: '',
  name: '',
  description: '',
  durationDays: 30,
  priceYuan: '0.00',
  originalYuan: '',
  jobPostLimit: null as number | null,
  resumeViewLimit: null as number | null,
  boostCount: null as number | null,
  memberLimit: null as number | null,
  recommended: false,
  sort: 0,
  status: 'enabled'
})

const features = ref<string[]>([])
const featureInput = ref('')

function addFeature() {
  const text = featureInput.value.trim()
  if (!text) return
  if (!features.value.includes(text)) features.value.push(text)
  featureInput.value = ''
}

function removeFeature(index: number) {
  features.value.splice(index, 1)
}

async function load() {
  if (isNew.value) return
  loading.value = true
  errorText.value = ''
  try {
    const data = await platformGetPackage(platformClient, { id: packageId.value })
    form.code = data.code
    form.name = data.name
    form.description = data.description ?? ''
    form.durationDays = data.duration_days
    form.priceYuan = (data.price_cent / 100).toFixed(2)
    form.originalYuan = data.original_price_cent != null ? (data.original_price_cent / 100).toFixed(2) : ''
    form.jobPostLimit = data.quota?.job_post_limit ?? null
    form.resumeViewLimit = data.quota?.resume_view_limit ?? null
    form.boostCount = data.quota?.boost_count ?? null
    form.memberLimit = data.quota?.member_limit ?? null
    form.recommended = data.recommended ?? false
    form.sort = data.sort ?? 0
    form.status = data.status
    features.value = [...(data.features ?? [])]
  } catch (error) {
    errorText.value = errorMessage(error)
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning('请填写套餐名称')
    return
  }
  if (isNew.value && !form.code.trim()) {
    ElMessage.warning('请填写套餐编码')
    return
  }
  let priceCent = 0
  let originalCent: number | null = null
  try {
    priceCent = yuanToCent(form.priceYuan)
    originalCent = form.originalYuan ? yuanToCent(form.originalYuan) : null
  } catch (error) {
    ElMessage.warning(errorMessage(error))
    return
  }
  saving.value = true
  try {
    const body = {
      code: isNew.value ? form.code.trim() : undefined,
      name: form.name.trim(),
      description: form.description.trim() || null,
      duration_days: Number(form.durationDays) || 30,
      price_cent: priceCent,
      original_price_cent: originalCent,
      quota: {
        job_post_limit: form.jobPostLimit,
        resume_view_limit: form.resumeViewLimit,
        boost_count: form.boostCount,
        member_limit: form.memberLimit
      },
      features: features.value,
      recommended: form.recommended,
      sort: Number(form.sort) || 0,
      status: form.status as any
    }
    if (isNew.value) {
      const result = await platformCreatePackage(platformClient, { body })
      ElMessage.success('套餐已创建')
      router.replace(`/platform/packages/${result.id}`)
    } else {
      await platformUpdatePackage(platformClient, { id: packageId.value, body })
      ElMessage.success('套餐已保存')
    }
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
    <PageHeader :title="isNew ? '新建套餐' : `编辑套餐 #${packageId}`" description="价格按元填写，提交时转为分；配额留空表示不限制">
      <el-button @click="router.push('/platform/packages')">返回列表</el-button>
      <PermissionButton code="platform_package.update" type="primary" :loading="saving" @click="save">保存</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel">
      <el-form label-width="120px" style="max-width: 720px">
        <el-form-item label="套餐编码" :required="isNew">
          <el-input v-model="form.code" :disabled="!isNew" maxlength="32" placeholder="如 basic、pro、vip" />
        </el-form-item>
        <el-form-item label="套餐名称" required><el-input v-model="form.name" maxlength="64" /></el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" maxlength="300" show-word-limit />
        </el-form-item>
        <el-form-item label="时长（天）"><el-input-number v-model="form.durationDays" :min="1" :max="3650" /></el-form-item>
        <el-form-item label="价格（元）"><el-input v-model="form.priceYuan" style="width: 180px" placeholder="0.00" /></el-form-item>
        <el-form-item label="原价（元）">
          <el-input v-model="form.originalYuan" style="width: 180px" placeholder="选填，用于划线价" />
        </el-form-item>

        <el-divider content-position="left">配额</el-divider>
        <el-form-item label="职位发布上限">
          <el-input-number v-model="form.jobPostLimit" :min="0" :max="100000" placeholder="留空不限制" />
        </el-form-item>
        <el-form-item label="简历查看上限">
          <el-input-number v-model="form.resumeViewLimit" :min="0" :max="100000" placeholder="留空不限制" />
        </el-form-item>
        <el-form-item label="刷新次数">
          <el-input-number v-model="form.boostCount" :min="0" :max="100000" placeholder="留空不限制" />
        </el-form-item>
        <el-form-item label="子账号上限">
          <el-input-number v-model="form.memberLimit" :min="0" :max="1000" placeholder="留空不限制" />
        </el-form-item>

        <el-divider content-position="left">展示</el-divider>
        <el-form-item label="卖点">
          <div class="feature-box">
            <el-tag v-for="(item, index) in features" :key="item" closable class="tag-gap" @close="removeFeature(index)">
              {{ item }}
            </el-tag>
            <div class="feature-input">
              <el-input
                v-model="featureInput"
                size="small"
                placeholder="输入卖点后回车添加"
                style="width: 240px"
                @keyup.enter="addFeature"
              />
              <el-button size="small" class="ml8" @click="addFeature">添加</el-button>
            </div>
          </div>
        </el-form-item>
        <el-form-item label="推荐">
          <el-switch v-model="form.recommended" active-text="在列表页打「推荐」标" />
        </el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" :max="9999" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio-button value="enabled">启用</el-radio-button>
            <el-radio-button value="disabled">停用</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<style scoped>
.feature-box {
  width: 100%;
}

.feature-input {
  display: flex;
  align-items: center;
  margin-top: 8px;
}

.tag-gap {
  margin: 0 6px 6px 0;
}

.ml8 {
  margin-left: 8px;
}
</style>
