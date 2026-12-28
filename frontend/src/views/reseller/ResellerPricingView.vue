<template>
  <template v-if="tenant">
    <header class="rp-page-head"><div><h1>分组定价</h1><p class="rp-lead">每次调用按最新零售倍率消耗客户余额。差价率按拿货成本计算。</p></div></header>
    <form @submit.prevent="save">
      <RatesEditor :groups="tenant.groups" @changed="update" />
      <div v-if="tenant.groups.length" class="rp-save-row">
        <button class="rp-button rp-primary" :disabled="busy || !valid || !Object.keys(rates).length">保存定价</button>
        <span v-if="saved" role="status" class="rp-ok">已保存</span>
        <span v-if="error" role="alert" class="rp-error">{{ error }}</span>
      </div>
    </form>
    <section v-if="tenant.changes.length" class="rp-section">
      <div class="rp-section-head"><h2>拿货倍率变更</h2></div>
      <ResellerTable label="拿货倍率变更" :rows="tenant.changes" :columns="changes" />
    </section>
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
