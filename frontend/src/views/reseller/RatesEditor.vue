<template>
  <div>
    <div v-if="!wholesale && groups.length > 1" class="flex flex-wrap items-end gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <label class="block">
        <span class="input-label">统一加价（%）</span>
        <input v-model="markup" class="input w-44" type="number" min="0" step="any" inputmode="decimal" />
      </label>
      <button type="button" class="btn btn-secondary" :disabled="markup === '' || Number(markup) < 0" @click="generate">应用到草稿</button>
    </div>
    <ResellerTable :rows="groups" :columns="columns" label="拿货与零售倍率" :row-key="r => r.id" empty="暂无可售分组，请联系平台管理员。">
      <template #cell-name="{ row }">
        <p class="text-gray-900 dark:text-white">{{ row.name }}</p>
        <p v-if="!row.available" class="text-xs text-red-600 dark:text-red-400">低于拿货倍率，暂停调用</p>
        <p v-else-if="!row.priced" class="text-xs text-gray-500 dark:text-gray-400">未定价，默认无差价</p>
      </template>
      <template #cell-take="{ row }">
        <input v-if="wholesale" v-model="draft[row.id]" class="input w-32 text-right tabular-nums" type="number" step="0.0001" min="0.0001" inputmode="decimal" :aria-label="row.name + '拿货倍率'" />
        <span v-else>{{ rate(row.take) }}</span>
        <p v-if="wholesale && !valid(row)" class="mt-1 text-xs text-red-600 dark:text-red-400" role="alert">须大于 0，最多四位小数</p>
        <p v-else-if="wholesale && row.priced && Number(draft[row.id]) > row.retail" class="mt-1 text-xs text-amber-600 dark:text-amber-400">保存后该组将暂停调用</p>
      </template>
      <template #cell-retail="{ row }">
        <span v-if="wholesale">{{ rate(row.retail) }}</span>
        <template v-else>
          <input v-model="draft[row.id]" class="input w-32 text-right tabular-nums" type="number" step="0.0001" :min="row.take" inputmode="decimal" :aria-label="row.name + '零售倍率'" :aria-invalid="!valid(row)" />
          <p v-if="!valid(row)" class="mt-1 text-xs text-red-600 dark:text-red-400" role="alert">最低 {{ rate(row.take) }}，最多四位小数</p>
        </template>
      </template>
      <template #cell-margin="{ row }"><span :class="{ 'text-red-600 dark:text-red-400': spread(row) < 0 }">{{ valid(row) ? spread(row).toFixed(2) + '%' : '—' }}</span></template>
    </ResellerTable>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { Price } from '@/composables/useReseller'
import ResellerTable from './ResellerTable.vue'
import { rate } from './format'
const props = defineProps<{ groups: Price[]; wholesale?: boolean }>()
const emit = defineEmits<{ changed: [rates: Record<number, number>, valid: boolean] }>()
const draft = reactive<Record<number, string | number>>({})
const markup = ref<number | string>('')
const columns = [
  { key: 'name', label: '分组' }, { key: 'take', label: '拿货倍率', numeric: true },
  { key: 'retail', label: '零售倍率', numeric: true }, { key: 'margin', label: '差价率', numeric: true }
]
const baseline = (g: Price) => props.wholesale ? g.take : g.retail
watch(() => props.groups, groups => { for (const g of groups) draft[g.id] = baseline(g) }, { immediate: true })
function valid(g: Price) {
  const v = Number(draft[g.id])
  return Number.isFinite(v) && v > 0 && v < 1000000 && Number(v.toFixed(4)) === v && (props.wholesale || v >= g.take)
}
function spread(g: Price) {
  const value = Number(draft[g.id])
  return props.wholesale ? (g.priced ? (g.retail / value - 1) * 100 : 0) : (value / g.take - 1) * 100
}
const changes = computed(() => Object.fromEntries(props.groups.filter(g => Number(draft[g.id]) !== baseline(g)).map(g => [g.id, Number(draft[g.id])])))
watch(changes, rates => emit('changed', rates, props.groups.every(valid)), { immediate: true })
function generate() {
  for (const g of props.groups) draft[g.id] = Number((g.take * (1 + Number(markup.value) / 100)).toFixed(4))
}
</script>
