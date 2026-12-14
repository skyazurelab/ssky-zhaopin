<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminCreateUser, adminListRoles, adminListUsers, adminSetUserStatus, adminUpdateUser, type Role } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { ACCOUNT_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const keyword = ref('')
const status = ref('')
const roleId = ref<number | undefined>(undefined)
const roles = ref<Role[]>([])
const acting = ref(false)

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'username', label: '登录名', minWidth: 140 },
  { prop: 'name', label: '姓名', width: 110 },
  { prop: 'phone', label: '手机号', width: 130 },
  { prop: 'email', label: '邮箱', minWidth: 180 },
  { prop: 'roles', label: '角色', minWidth: 160 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'last_login_at', label: '最近登录', width: 120 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListUsers(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        role_id: roleId.value || undefined,
        ...query
      }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({ username: '', name: '', phone: '', email: '', password: '', roleIds: [] as number[] })
const created = ref<{ username: string; password?: string | null } | null>(null)

function resetForm() {
  form.username = ''
  form.name = ''
  form.phone = ''
  form.email = ''
  form.password = ''
  form.roleIds = []
}

function openCreate() {
  dialog.id = 0
  resetForm()
  dialog.open = true
}

function openEdit(row: Record<string, any>) {
  dialog.id = row.id
  form.username = row.username
  form.name = row.name
  form.phone = row.phone ?? ''
  form.email = row.email ?? ''
  form.password = ''
  form.roleIds = (row.roles ?? []).map((item: Record<string, any>) => Number(item.id))
  dialog.open = true
}

function search() {
  reload()
}

function resetFilters() {
  keyword.value = ''
  status.value = ''
  roleId.value = undefined
  reload()
}

async function save() {
  if (!dialog.id && (!form.username.trim() || !form.name.trim() || !form.phone.trim())) {
    ElMessage.warning('请填写登录名、姓名与手机号')
    return
  }
  if (!form.roleIds.length) {
    ElMessage.warning('至少选择一个角色')
    return
  }
  dialog.saving = true
  try {
    if (dialog.id) {
      await adminUpdateUser(adminClient, {
        id: dialog.id,
        body: {
          name: form.name.trim(),
          phone: form.phone.trim() || undefined,
          email: form.email.trim() || null,
          role_ids: form.roleIds
        }
      })
      ElMessage.success('已保存')
    } else {
      const result = await adminCreateUser(adminClient, {
        body: {
          username: form.username.trim(),
          name: form.name.trim(),
          phone: form.phone.trim(),
          email: form.email.trim() || undefined,
          password: form.password.trim() || undefined,
          role_ids: form.roleIds
        }
      })
      if (result.initial_password) created.value = { username: result.username, password: result.initial_password }
      ElMessage.success('管理员已创建')
    }
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function toggleStatus(row: Record<string, any>) {
  const disabling = row.status === 'active'
  let reason = ''
  if (disabling) {
    try {
      const result = await ElMessageBox.prompt(`确认停用账号「${row.username}」？`, '停用账号', {
        inputValidator: (value) => (value && value.trim().length >= 3) || '请填写至少 3 个字的停用原因'
      })
      reason = result.value
    } catch {
      return
    }
  } else {
    try {
      await ElMessageBox.confirm(`确认启用账号「${row.username}」？`, '启用账号', { type: 'warning' })
    } catch {
      return
    }
  }
  acting.value = true
  try {
    await adminSetUserStatus(adminClient, {
      id: row.id,
      body: { status: disabling ? 'disabled' : 'active', reason: reason || undefined }
    })
    ElMessage.success(disabling ? '已停用' : '已启用')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

onMounted(async () => {
  await load()
  try {
    const result = await adminListRoles(adminClient)
    roles.value = result.list ?? []
  } catch {
    roles.value = []
  }
})
</script>

<template>
  <div class="page">
    <PageHeader title="账号管理" description="租户后台管理员账号；账号与角色决定菜单与操作权限">
      <PermissionButton code="admin_user.create" type="primary" @click="openCreate">新增管理员</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="登录名 / 姓名 / 手机号" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px">
          <el-option label="启用" value="active" />
          <el-option label="停用" value="disabled" />
          <el-option label="锁定" value="locked" />
        </el-select>
        <el-select v-model="roleId" placeholder="角色" clearable style="width: 160px">
          <el-option v-for="role in roles" :key="role.id" :label="role.name" :value="role.id" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetFilters">重置</el-button>
      </div>

      <DataTable skeleton
        :rows="rows"
        :columns="columns"
        :loading="loading"
        :error="error"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-roles="{ row }">
          <el-tag v-for="role in row.roles ?? []" :key="role.id" size="small" class="tag-gap" effect="plain">
            {{ role.name }}
          </el-tag>
          <span v-if="!(row.roles ?? []).length" class="muted">未分配</span>
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="ACCOUNT_STATUS" /></template>
        <template #cell-last_login_at="{ row }">{{ formatDateTime(row.last_login_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="admin_user.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          <PermissionButton
            code="admin_user.status"
            link
            :type="row.status === 'active' ? 'danger' : 'success'"
            :disabled="acting"
            @click="toggleStatus(row)"
          >
            {{ row.status === 'active' ? '停用' : '启用' }}
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑管理员' : '新增管理员'" width="520px">
      <el-form label-width="92px">
        <el-form-item label="登录名" required>
          <el-input v-model="form.username" :disabled="Boolean(dialog.id)" maxlength="32" placeholder="仅限字母、数字、下划线" />
        </el-form-item>
        <el-form-item label="姓名" required><el-input v-model="form.name" maxlength="32" /></el-form-item>
        <el-form-item label="手机号" required><el-input v-model="form.phone" maxlength="11" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="form.email" maxlength="64" placeholder="选填" /></el-form-item>
        <el-form-item v-if="!dialog.id" label="初始密码">
          <el-input v-model="form.password" maxlength="32" placeholder="留空则由后端生成随机密码" show-password />
        </el-form-item>
        <el-form-item label="角色" required>
          <el-select v-model="form.roleIds" multiple filterable placeholder="选择角色" style="width: 100%">
            <el-option v-for="role in roles" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog :model-value="Boolean(created)" title="管理员创建成功" width="440px" @update:model-value="created = null">
      <el-alert type="warning" :closable="false" show-icon title="初始密码仅展示一次，请立即转交并提醒修改" />
      <dl class="detail-grid mt">
        <div class="detail-item"><dt>登录名</dt><dd class="mono">{{ created?.username }}</dd></div>
        <div class="detail-item"><dt>初始密码</dt><dd class="mono">{{ created?.password || '由管理员自行设置' }}</dd></div>
      </dl>
      <template #footer>
        <el-button type="primary" @click="created = null">我已记录</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.tag-gap {
  margin-right: 4px;
}

.mt {
  margin-top: 12px;
}
</style>
