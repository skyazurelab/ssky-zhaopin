<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, type PropType } from 'vue'
import { errorMessage, errorTraceId } from '@/utils/error'
import TraceId from '@/components/TraceId.vue'

export interface TableColumn {
  prop: string
  label: string
  width?: number | string
  minWidth?: number | string
  align?: 'left' | 'center' | 'right'
  /** 弹性列：宽屏时按 flex 比例吃掉剩余宽度；固定列（width）不参与 */
  flex?: number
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
  /** 骨架屏：loading 时渲染骨架行替代遮罩，减少首屏闪烁 */
  skeleton: { type: Boolean, default: false },
  /** 操作列宽度；按钮较多的页面可传更大值，避免折行 */
  actionWidth: { type: [Number, String], default: 120 }
})

const tableRef = ref<{ $el?: HTMLElement } | null>(null)
const tableWidth = ref(0)
let observer: ResizeObserver | null = null

function observeTable() {
  const el = (tableRef.value?.$el as HTMLElement | undefined) ?? null
  if (!el) return
  tableWidth.value = el.clientWidth
  if (typeof ResizeObserver === 'undefined') return
  observer?.disconnect()
  observer = new ResizeObserver((entries) => {
    for (const entry of entries) tableWidth.value = Math.floor(entry.contentRect.width)
  })
  observer.observe(el)
}

onMounted(observeTable)
onBeforeUnmount(() => observer?.disconnect())

/** 显式 width 的列是固定列；其余列在宽屏时弹性铺满 */
const isFixed = (col: TableColumn) => col.width != null && !col.flex

/** 固定列实际占用宽度：显式 width 之和 + 选择列 + 操作列 */
const fixedWidth = computed(() => {
  let total = props.selectable ? 44 : 0
  if (props.actionWidth) total += Number(props.actionWidth) || 0
  for (const col of props.columns) {
    if (!isFixed(col)) continue
    total += Number(col.width) || 0
  }
  return total
})

/** 每个弹性列分到的宽度：只在表格比固定列更宽时生效，否则回落到 minWidth 走横向滚动 */
const flexWidths = computed(() => {
  const flexCols = props.columns.filter((col) => !isFixed(col))
  const map = new Map<string, number>()
  if (!flexCols.length) return map
  // 未指定 flex 时以 minWidth 为权重，让本来要宽（如职位名称）的列分到更多空间
  const weightOf = (col: TableColumn) => col.flex ?? Number(col.minWidth ?? 120) ?? 120
  const weight = flexCols.reduce((sum, col) => sum + (weightOf(col) || 120), 0)
  const spare = tableWidth.value - fixedWidth.value
  for (const col of flexCols) {
    const min = Number(col.minWidth ?? 120) || 120
    if (spare <= 0) {
      map.set(col.prop, min)
      continue
    }
    map.set(col.prop, Math.max(min, Math.floor((spare * (weightOf(col) || 120)) / weight)))
  }
  return map
})

function columnWidth(col: TableColumn): number | string | undefined {
  return flexWidths.value.get(col.prop) ?? col.width
}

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

  <!-- 骨架屏模式：loading 时渲染骨架行，不遮罩 -->
  <template v-if="skeleton && loading">
    <el-table :data="Array.from({ length: pageSize })" border stripe size="default">
      <el-table-column v-if="selectable" type="selection" width="44" />
      <slot name="prepend" />
      <el-table-column
        v-for="col in columns"
        :key="col.prop"
        :label="col.label"
        :width="col.width"
        :min-width="col.minWidth ?? 120"
        :align="col.align ?? 'left'"
      >
        <template #default>
          <el-skeleton animated>
            <template #template>
              <el-skeleton-item variant="text" style="width: 80%" />
            </template>
          </el-skeleton>
        </template>
      </el-table-column>
      <el-table-column
        v-if="$slots.actions"
        label="操作"
        class-name="table-actions"
        :width="actionWidth"
        fixed="right"
      >
        <template #default>
          <el-skeleton animated>
            <template #template>
              <el-skeleton-item variant="button" style="width: 60px; height: 28px" />
            </template>
          </el-skeleton>
        </template>
      </el-table-column>
    </el-table>
  </template>

  <!-- 正常模式：有数据或无骨架屏时用真实表格 -->
  <el-table
    v-else
    ref="tableRef"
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
      :width="columnWidth(col)"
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
