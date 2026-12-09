<script setup lang="ts">
import type { PropType } from 'vue'
import { errorMessage, errorTraceId } from '@/utils/error'
import TraceId from '@/components/TraceId.vue'

export interface TableColumn {
  prop: string
  label: string
  width?: number | string
  minWidth?: number | string
  align?: 'left' | 'center' | 'right'
}

const props = defineProps({
  rows: { type: Array as PropType<Record<string, any>[]>, default: () => [] },
  columns: { type: Array as PropType<TableColumn[]>, default: () => [] },
  loading: { type: Boolean, default: false },
  error: { type: null as any, default: null },
  total: { type: Number, default: 0 },
  page: { type: Number, default: 1 },
  pageSize: { type: Number, default: 20 },
  rowKey: { type: String, default: 'id' },
  selectable: { type: Boolean, default: false },
  emptyText: { type: String, default: '暂无数据' },
  /** 操作列宽度；按钮较多的页面可传更大值，避免折行 */
  actionWidth: { type: [Number, String], default: 120 }
})

const emit = defineEmits<{
  (e: 'update:page', value: number): void
  (e: 'update:pageSize', value: number): void
  (e: 'retry'): void
  (e: 'selection', rows: Record<string, any>[]): void
}>()

function display(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'boolean') return value ? '是' : '否'
  return String(value)
}
</script>

<template>
  <el-alert
    v-if="error"
    class="table-error"
    type="error"
    show-icon
    :closable="false"
    :title="errorMessage(error)"
  >
    <template #default>
      <div class="row-gap">
        <TraceId :value="errorTraceId(error)" />
        <el-button size="small" @click="emit('retry')">重试</el-button>
      </div>
    </template>
  </el-alert>

  <el-table
    v-else
    v-loading="loading"
    :data="rows"
    :row-key="rowKey"
    border
    stripe
    size="default"
    :empty-text="emptyText"
    @selection-change="(rows: Record<string, any>[]) => emit('selection', rows)"
  >
    <el-table-column v-if="selectable" type="selection" width="44" />
    <slot name="prepend" />
    <el-table-column
      v-for="col in columns"
      :key="col.prop"
      :prop="col.prop"
      :label="col.label"
      :width="col.width"
      :min-width="col.minWidth ?? 120"
      :align="col.align ?? 'left'"
      show-overflow-tooltip
    >
      <template #default="scope">
        <slot :name="`cell-${col.prop}`" :row="scope.row" :value="scope.row[col.prop]">
          {{ display(scope.row[col.prop]) }}
        </slot>
      </template>
    </el-table-column>
    <el-table-column
      v-if="$slots.actions"
      label="操作"
      class-name="table-actions"
      :width="actionWidth"
      fixed="right"
    >
      <template #default="scope">
        <slot name="actions" :row="scope.row" />
      </template>
    </el-table-column>
  </el-table>

  <div v-if="!error" class="table-footer">
    <el-pagination
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      :page-sizes="[10, 20, 50, 100]"
      layout="total, sizes, prev, pager, next, jumper"
      background
      @update:current-page="(value: number) => emit('update:page', value)"
      @update:page-size="(value: number) => emit('update:pageSize', value)"
    />
  </div>
</template>

<style scoped>
.table-error {
  margin-bottom: 12px;
}

.row-gap {
  display: flex;
  align-items: center;
  gap: 12px;
}
</style>
