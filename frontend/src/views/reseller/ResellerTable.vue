<template>
  <div v-if="rows.length" class="rp-table-wrap">
    <table class="rp-table" :aria-label="label">
      <thead><tr>
        <th v-for="col in columns" :key="col.key" :class="{ 'rp-num': col.numeric }" scope="col">{{ col.label }}</th>
        <th v-if="$slots.actions" scope="col"><span class="sr-only">操作</span></th>
      </tr></thead>
      <tbody>
        <tr v-for="(row, index) in rows" :key="rowKey ? rowKey(row) : index">
          <td v-for="(col, i) in columns" :key="col.key" :data-label="col.label" :class="{ 'rp-cell-first': i === 0, 'rp-num': col.numeric }">
            <div class="min-w-0"><slot :name="'cell-' + col.key" :row="row">{{ col.format ? col.format(row) : (row as Record<string, unknown>)[col.key] ?? '—' }}</slot></div>
          </td>
          <td v-if="$slots.actions" class="rp-cell-actions"><slot name="actions" :row="row" /></td>
        </tr>
      </tbody>
    </table>
  </div>
  <div v-else class="rp-empty"><p>{{ empty }}</p><slot name="empty" /></div>
</template>

<script setup lang="ts" generic="T extends object">
withDefaults(defineProps<{
  label: string
  rows: T[]
  columns: { key: string; label: string; numeric?: boolean; format?: (row: T) => string | number }[]
  rowKey?: (row: T) => string | number
  empty?: string
}>(), { empty: '暂无记录。' })
</script>
