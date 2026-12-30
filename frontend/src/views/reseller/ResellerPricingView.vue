<template>
  <template v-if="tenant">
    <div class="space-y-4">
      <form class="card" @submit.prevent="save">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">分组定价</h2>
        </div>
        <RatesEditor :groups="tenant.groups" @changed="update" />
        <div v-if="tenant.groups.length" class="flex flex-wrap items-center gap-3 border-t border-gray-100 px-6 py-4 dark:border-dark-700">
          <button class="btn btn-primary" :disabled="busy || !valid || !Object.keys(rates).length">保存定价</button>
          <span v-if="saved" role="status" class="text-sm text-green-600 dark:text-green-400">已保存</span>
          <span v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</span>
        </div>
      </form>
      <div v-if="tenant.changes.length" class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">拿货倍率变更</h2>
        </div>
        <ResellerTable label="拿货倍率变更" :rows="tenant.changes" :columns="changes" />
      </div>
    </div>
  </template>
</template>
<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useReseller } from '@/composables/useReseller'
import RatesEditor from './RatesEditor.vue'
import ResellerTable from './ResellerTable.vue'
import { rate, time } from './format'
import { useAction } from './useAction'
const { tenant, change, load } = useReseller()
const { busy, error, run } = useAction()
const rates = ref<Record<number, number>>({}), valid = ref(true), saved = ref(false)
const changes = [
  { key: 'time', label: '时间', format: (r: { time: string }) => time(r.time) }, { key: 'group', label: '分组' },
  { key: 'before', label: '原倍率', numeric: true, format: (r: { before: number }) => rate(r.before) },
  { key: 'after', label: '新倍率', numeric: true, format: (r: { after: number }) => rate(r.after) }
]
function update(values: Record<number, number>, ok: boolean) {
  rates.value = values; valid.value = ok
  if (Object.keys(values).length) saved.value = false
}
function save() {
  if (!valid.value || !Object.keys(rates.value).length) return
  void run(async () => { await change('/pricing', 'PUT', { rates: rates.value }); saved.value = true })
}
function refresh() { if (!busy.value && !Object.keys(rates.value).length && document.visibilityState === 'visible') void load(true) }
onMounted(() => document.addEventListener('visibilitychange', refresh))
onUnmounted(() => document.removeEventListener('visibilitychange', refresh))
</script>
