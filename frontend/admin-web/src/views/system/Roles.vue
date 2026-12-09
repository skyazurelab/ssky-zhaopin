<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminCreateRole, adminDeleteRole, adminGetPermissionTree, adminListRoles, adminUpdateRole, type PermissionNode, type Role } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useSessionStore } from '@/stores/session'
import { errorMessage } from '@/utils/error'

const session = useSessionStore()

const roles = ref<Role[]>([])
const tree = ref<PermissionNode[]>([])
const treeRef = ref<any>(null)
const loading = ref(false)
const deleting = ref(0)
const errorText = ref('')

const dialog = reactive({ open: false, saving: false, id: 0, isSystem: false, wildcard: false })
const form = reactive({ code: '', name: '', description: '' })

const leafCodes = computed(() => {
  const codes = new Set<string>()
  const walk = (nodes: PermissionNode[]) => {
    for (const node of nodes) {
      if (node.children && node.children.length) walk(node.children)
      else codes.add(node.code)
    }
  }
  walk(tree.value)
  return codes
})

function collectNodeCount(nodes: PermissionNode[]): number {
  return nodes.reduce((sum, node) => sum + 1 + collectNodeCount(node.children ?? []), 0)
}

const totalNodes = computed(() => collectNodeCount(tree.value))

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const result = await adminListRoles(adminClient)
    roles.value = result.list ?? []
  } catch (error) {
    errorText.value = errorMessage(error)
  } finally {
    loading.value = false
  }
}

async function loadTree() {
  if (tree.value.length) return
  try {
    const result = await adminGetPermissionTree(adminClient)
    tree.value = result.list ?? []
  } catch (error) {
    ElMessage.error(`权限树加载失败：${errorMessage(error)}`)
  }
}

/** 当前被编辑角色是否带通配权限（permission_codes 含 "*"） */
const wildcardHint = computed(() =>
  dialog.wildcard ? '该角色拥有通配权限（*），等价于全部权限；权限树仅作只读展示，保存时不会覆盖其权限码。' : ''
)

function openCreate() {
  dialog.id = 0
  dialog.isSystem = false
  dialog.wildcard = false
  form.code = ''
  form.name = ''
  form.description = ''
  dialog.open = true
  nextTick(() => treeRef.value?.setCheckedKeys([]))
}

function openEdit(row: Role) {
  dialog.id = row.id
  dialog.isSystem = row.is_system
  dialog.wildcard = (row.permission_codes ?? []).includes('*')
  form.code = row.code
  form.name = row.name
  form.description = row.description ?? ''
  dialog.open = true
  const keys = dialog.wildcard
    ? Array.from(leafCodes.value)
    : (row.permission_codes ?? []).filter((code) => leafCodes.value.has(code))
  nextTick(() => treeRef.value?.setCheckedKeys(keys))
}

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning('请填写角色名称')
    return
  }
  if (!dialog.id && !form.code.trim()) {
    ElMessage.warning('请填写角色编码')
    return
  }
  const checked = (treeRef.value?.getCheckedKeys() ?? []) as string[]
  const half = (treeRef.value?.getHalfCheckedKeys() ?? []) as string[]
  // 通配角色（*）不推送 permission_codes，避免把全部权限覆盖成空数组
  const permissionCodes = dialog.wildcard ? undefined : Array.from(new Set([...half, ...checked]))
  dialog.saving = true
  try {
    const body = {
      code: dialog.id ? (dialog.isSystem ? undefined : form.code.trim()) : form.code.trim(),
      name: form.name.trim(),
      description: form.description.trim() || null,
      permission_codes: permissionCodes
    }
    if (dialog.id) await adminUpdateRole(adminClient, { id: dialog.id, body })
    else await adminCreateRole(adminClient, { body })
    ElMessage.success('保存成功')
    dialog.open = false
    await load()
    const current = roles.value.find((role) => role.code === form.code)
    const mine = session.admin.user?.id
    if (dialog.id && current && mine && (current.user_count ?? 0) > 0) {
      ElMessage.info('角色权限已更新，相关账号需重新登录后生效')
    }
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    dialog.saving = false
  }
}

function permissionSummary(row: Role): string {
  const codes = row.permission_codes ?? []
  if (codes.includes('*')) return '全部权限（*）'
  return `${codes.length} 项权限`
}

async function removeRole(row: Role) {
  if ((row.user_count ?? 0) > 0) {
    ElMessage.warning(`该角色下仍有 ${row.user_count} 个账号，请先调整账号角色`)
    return
  }
  try {
    await ElMessageBox.confirm(`确认删除角色「${row.name}」？删除后不可恢复。`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  deleting.value = row.id
  try {
    await adminDeleteRole(adminClient, { id: row.id })
    ElMessage.success('角色已删除')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    deleting.value = 0
  }
}

onMounted(async () => {
  await Promise.all([load(), loadTree()])
})
</script>

<template>
  <div class="page">
    <PageHeader title="角色权限" description="菜单与操作权限按角色分配，权限树来自后端 /admin/v1/permissions/tree">
      <PermissionButton code="role.create" type="primary" @click="openCreate">新增角色</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel">
      <el-table v-loading="loading" :data="roles" border stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="code" label="编码" width="180" />
        <el-table-column prop="name" label="名称" width="160" />
        <el-table-column prop="description" label="说明" min-width="200" show-overflow-tooltip />
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="row.is_system ? 'warning' : 'info'" effect="plain">
              {{ row.is_system ? '内置' : '自定义' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="权限" width="140">
          <template #default="{ row }">{{ permissionSummary(row) }}</template>
        </el-table-column>
        <el-table-column prop="user_count" label="账号数" width="90" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <PermissionButton code="role.update" link type="primary" @click="openEdit(row)">配置权限</PermissionButton>
            <PermissionButton
              v-if="!row.is_system"
              code="role.delete"
              link
              type="danger"
              :loading="deleting === row.id"
              @click="removeRole(row)"
            >
              删除
            </PermissionButton>
          </template>
        </el-table-column>
      </el-table>
      <div class="muted mt8">共 {{ roles.length }} 个角色；内置角色不可修改编码，也不可删除；仍有账号的角色需先把账号调整到其他角色。</div>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑角色' : '新增角色'" width="720px" top="6vh">
      <el-form label-width="92px">
        <el-form-item label="角色编码" :required="!dialog.id">
          <el-input v-model="form.code" :disabled="Boolean(dialog.id)" maxlength="32" placeholder="如 auditor、operator" />
        </el-form-item>
        <el-form-item label="角色名称" required><el-input v-model="form.name" maxlength="32" /></el-form-item>
        <el-form-item label="说明"><el-input v-model="form.description" maxlength="120" /></el-form-item>
        <el-form-item label="权限">
          <div class="tree-box" :class="{ readonly: dialog.wildcard }">
            <el-alert v-if="wildcardHint" type="warning" :closable="false" show-icon :title="wildcardHint" class="mb6" />
            <div class="muted mb6">
              {{ dialog.wildcard ? '已全选（通配权限）' : `共 ${totalNodes} 个权限节点；勾选父节点会联动子节点。` }}
            </div>
            <el-tree
              ref="treeRef"
              :data="tree"
              node-key="code"
              show-checkbox
              :check-on-click-node="!dialog.wildcard"
              default-expand-all
              :props="{ label: 'name', children: 'children' }"
              :empty-text="'权限树为空，请检查后端 /permissions/tree'"
            />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.tree-box.readonly {
  position: relative;
}

.tree-box.readonly :deep(.el-tree) {
  pointer-events: none;
  opacity: 0.75;
}

.tree-box {
  width: 100%;
  max-height: 46vh;
  overflow: auto;
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  padding: 8px 12px;
}

.mb6 {
  margin-bottom: 6px;
}

.mt8 {
  margin-top: 8px;
}
</style>
