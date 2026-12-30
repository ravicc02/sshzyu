<template>
  <DataTable :columns="tableColumns" :data="rows as Record<string, unknown>[]"
    :row-key="rowKey ? (row: Record<string, unknown>) => rowKey!(row as T) : undefined">
    <template v-for="name in cellSlots" :key="name" #[name]="slotProps">
      <slot :name="name" v-bind="slotProps" />
    </template>
    <template v-if="$slots.actions" #cell-actions="{ row }">
      <slot name="actions" :row="row" />
    </template>
    <template #empty>
      <div class="py-10 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ empty }}</p>
        <div v-if="$slots.empty" class="mt-3"><slot name="empty" /></div>
      </div>
    </template>
  </DataTable>
</template>

<script setup lang="ts" generic="T extends object">
import { computed, useSlots } from 'vue'
import DataTable from '@/components/common/DataTable.vue'
import type { Column } from '@/components/common/types'

const props = withDefaults(defineProps<{
  label: string
  rows: T[]
  columns: { key: string; label: string; numeric?: boolean; format?: (row: T) => string | number }[]
  rowKey?: (row: T) => string | number
  empty?: string
}>(), { empty: '暂无记录。' })
const slots = useSlots()
const cellSlots = computed(() => Object.keys(slots).filter(name => name.startsWith('cell-')))
const tableColumns = computed<Column[]>(() => [
  ...props.columns.map(col => ({
    key: col.key,
    label: col.label,
    class: col.numeric ? 'text-right tabular-nums' : undefined,
    formatter: col.format ? (_value: unknown, row: T) => String(col.format!(row)) : undefined
  })),
  ...(slots.actions ? [{ key: 'actions', label: '操作', class: 'text-right' }] : [])
])
</script>
