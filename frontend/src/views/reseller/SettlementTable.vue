<template>
  <ResellerTable label="消耗与差价记录" :rows="rows" :columns="columns" :row-key="r => r.id" :empty="empty || '还没有调用记录。客户创建 API 密钥并发起调用后，结算明细会显示在这里。'">
    <template #cell-customer="{row}">{{ row.customer }}<span class="rp-hint block">{{ row.model }}</span></template>
    <template #cell-debit="{row}">{{ money(row.debit) }}<span class="rp-hint block">零售 {{ rate(row.retail) }}</span></template>
    <template #cell-cost="{row}">{{ money(row.cost) }}<span class="rp-hint block">拿货 {{ rate(row.take) }}</span></template>
    <template #cell-margin="{row}"><strong>{{ money(row.margin) }}</strong></template>
  </ResellerTable>
</template>
<script setup lang="ts">
import type { Debit } from '@/composables/useReseller'
import ResellerTable from './ResellerTable.vue'
import { money, rate, time } from './format'
defineProps<{ rows: Debit[]; empty?: string }>()
const columns = [
  { key: 'time', label: '结算时间', format: (r: Debit) => time(r.time) }, { key: 'customer', label: '客户 / 模型' },
  { key: 'official', label: '官方价', numeric: true, format: (r: Debit) => money(r.official, 10) },
  { key: 'debit', label: '零售扣费', numeric: true }, { key: 'cost', label: '拿货成本', numeric: true }, { key: 'margin', label: '分销差价', numeric: true }
]
</script>
