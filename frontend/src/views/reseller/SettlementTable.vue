<template>
  <ResellerTable label="消耗与差价记录" :rows="rows" :columns="columns" :row-key="r => r.id" :empty="empty || '暂无记录。'">
    <template #cell-customer="{ row }">
      <p class="text-gray-900 dark:text-white">{{ row.customer }}</p>
      <p class="text-xs text-gray-500 dark:text-gray-400">{{ row.model }}</p>
      <p v-if="row.quantity" class="text-xs text-gray-500 dark:text-gray-400">{{ row.spec }} {{ trimPrice(row.quantity) }} {{ perUnit(row.unit) }}</p>
    </template>
    <template #cell-debit="{ row }">{{ money(row.debit) }}<p v-if="row.retail != null" class="text-xs text-gray-500 dark:text-gray-400">零售 {{ rate(row.retail) }}</p><p v-else class="text-xs text-gray-500 dark:text-gray-400">按明细计费</p></template>
    <template #cell-cost="{ row }">{{ money(row.cost) }}<p v-if="row.take != null" class="text-xs text-gray-500 dark:text-gray-400">拿货 {{ rate(row.take) }}</p></template>
    <template #cell-margin="{ row }"><strong>{{ money(row.margin) }}</strong></template>
  </ResellerTable>
</template>
<script setup lang="ts">
import type { Debit } from '@/composables/useReseller'
import ResellerTable from './ResellerTable.vue'
import { money, rate, time } from './format'
import { perUnit, trimPrice } from './catalog'
defineProps<{ rows: Debit[]; empty?: string }>()
const columns = [
  { key: 'time', label: '结算时间', format: (r: Debit) => time(r.time) }, { key: 'customer', label: '客户 / 模型' },
  { key: 'official', label: '基准费用', numeric: true, format: (r: Debit) => money(r.official, 10) },
  { key: 'debit', label: '零售扣费', numeric: true }, { key: 'cost', label: '拿货成本', numeric: true }, { key: 'grantConsumed', label: '划入抵扣', numeric: true, format: (r: Debit) => money(r.grantConsumed) },
  { key: 'ownerDebit', label: '主余额扣费', numeric: true, format: (r: Debit) => money(r.ownerDebit) },
  { key: 'margin', label: '分销差价', numeric: true }
]
</script>
