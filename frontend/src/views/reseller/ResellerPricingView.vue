<template>
  <template v-if="tenant">
    <header class="rp-page-head">
      <div><h1>分组定价</h1><p class="rp-lead">零售倍率不得低于账号当前的拿货倍率。新价格仅用于后续调用。</p></div>
    </header>
    <template v-if="tenant.groups.length">
      <form class="rp-pricing" novalidate @submit.prevent="save">
        <section>
          <div class="rp-section-head"><h2>分组价格</h2><button class="rp-button rp-primary" type="submit" :disabled="busy || !dirty">保存零售倍率</button></div>
          <ResellerTable :rows="tenant.groups" :columns="columns" label="分组价格" :row-key="g => g.id">
            <template #cell-name="{ row }"><span>{{ row.name }}</span><span v-if="!row.available" class="rp-hint rp-warn block">暂停销售</span></template>
            <template #cell-retail="{ row }">
              <input v-model="draft[row.id]" type="number" step="any" :min="row.take" inputmode="decimal" class="rp-rate" :aria-label="row.name + '零售倍率'"
                :aria-invalid="!!notes[row.id]" :aria-describedby="notes[row.id] ? 'rp-rate-error-' + row.id : undefined" @input="delete notes[row.id]; saved = false" />
              <span v-if="notes[row.id]" :id="'rp-rate-error-' + row.id" class="rp-error rp-hint block" role="alert">{{ notes[row.id] }}</span>
            </template>
          </ResellerTable>
          <p v-if="error || loadError" class="rp-error mt-3" role="alert">{{ loadError || error }} <button type="button" class="rp-link" @click="refreshRates">刷新拿货倍率</button></p>
          <p v-if="saved" class="rp-ok mt-3" role="status">零售倍率已保存。</p>
          <p v-if="tenant.groups.some(g => !g.available)" class="rp-notice mt-4" role="status">暂停销售的分组需要调整零售倍率。达到当前拿货倍率后自动恢复。</p>
        </section>
        <aside class="rp-panel rp-soft rp-price-preview">
          <h2>差价估算</h2>
          <p v-if="hasUsage" class="rp-price-estimate">{{ money(projection) }} <span class="rp-hint">/ 日</span></p>
          <p class="rp-hint">{{ hasUsage ? '按近 7 天用量和当前草稿估算。' : '暂无用量。可比较各组每 $1 官方价的差额。' }}</p>
          <div class="rp-markup">
            <label class="rp-field">统一加价比例（%）<input v-model="markup" type="number" step="any" min="0" inputmode="decimal" placeholder="例如 20" /></label>
            <button type="button" class="rp-button" :disabled="!validMarkup" @click="generate">应用到草稿</button>
          </div>
        </aside>
      </form>
      <section v-if="tenant.changes.length" class="rp-section">
        <div class="rp-section-head"><h2>拿货倍率变更</h2></div>
        <ResellerTable :rows="tenant.changes" :columns="changes" label="拿货倍率变更" />
      </section>
    </template>
    <p v-else class="rp-empty">暂无可售分组。请联系管理员配置账号分组。</p>
  </template>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useResellerMock, type Price } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { money, rate, sum, time } from './format'
import { useAction } from './useAction'

const { tenant, change, load, loadError } = useResellerMock()
const { busy, error, run } = useAction()
const markup = ref<number | string>('')
const draft = reactive<Record<number, number | string>>({})
const notes = reactive<Record<number, string>>({})
const saved = ref(false)
function refreshRates() {
  if (!busy.value && document.visibilityState === 'visible') void load(true)
}
onMounted(() => document.addEventListener('visibilitychange', refreshRates))
onUnmounted(() => document.removeEventListener('visibilitychange', refreshRates))
watch(() => tenant.value?.groups, (groups, previous) => {
  const ids = new Set((groups ?? []).map(g => g.id))
  for (const id of Object.keys(draft).map(Number)) if (!ids.has(id)) { delete draft[id]; delete notes[id] }
  for (const g of groups ?? []) {
    const old = previous?.find(p => p.id === g.id)
    if (!(g.id in draft) || draft[g.id] === old?.retail) draft[g.id] = g.retail
  }
}, { immediate: true })
const validMarkup = computed(() => markup.value !== '' && Number.isFinite(Number(markup.value)) && Number(markup.value) >= 0)
const dirty = computed(() => tenant.value?.groups.some(g => draft[g.id] === '' || Number(draft[g.id]) !== g.retail))
const hasUsage = computed(() => tenant.value?.groups.some(g => g.weekly > 0))
const current = (g: Price) => { const n = Number(draft[g.id]); return n > 0 && Number.isFinite(n) ? n : g.retail }
const projection = computed(() => sum(tenant.value?.groups || [], g => (current(g) - g.take) * g.weekly / 7))
const columns = [
  { key: 'name', label: '分组' },
  { key: 'take', label: '拿货倍率', numeric: true, format: (g: Price) => rate(g.take) },
  { key: 'retail', label: '零售倍率', numeric: true },
  { key: 'unit', label: '每 $1 的差额', numeric: true, format: (g: Price) => money(current(g) - g.take, 6) }
]
const changes = [
  { key: 'time', label: '时间', format: (r: { time: string }) => time(r.time) }, { key: 'group', label: '分组' },
  { key: 'before', label: '原倍率', numeric: true, format: (r: { before: number }) => rate(r.before) },
  { key: 'after', label: '新倍率', numeric: true, format: (r: { after: number }) => rate(r.after) }
]
function generate() {
  if (!validMarkup.value) return
  for (const g of tenant.value?.groups || []) {
    draft[g.id] = Math.max(g.take, Number((g.take * (1 + Number(markup.value) / 100)).toFixed(6)))
    delete notes[g.id]
  }
  saved.value = false
}
async function save() {
  saved.value = false
  const rates: Record<number, number> = {}
  for (const g of tenant.value?.groups || []) {
    const n = Number(draft[g.id])
    if (!Number.isFinite(n) || n <= 0) notes[g.id] = '请输入大于 0 的倍率。'
    else if (n < g.take) notes[g.id] = '最低为 ' + rate(g.take) + '。'
    else { if (n !== g.retail) rates[g.id] = n; delete notes[g.id] }
  }
  if (Object.keys(notes).length || !Object.keys(rates).length) return
  await run(async () => { await change('/pricing', 'PUT', { rates }); saved.value = true })
}
</script>

<style scoped>
.rp-pricing { display: grid; grid-template-columns: minmax(0, 1fr) minmax(240px, .34fr); gap: clamp(24px, 4vw, 48px); align-items: start; }
.rp-price-preview h2 { font-size: 19px; margin-bottom: 6px; }
.rp-price-estimate { font-size: 30px; font-weight: 650; font-variant-numeric: tabular-nums; letter-spacing: -.045em; }
.rp-markup { border-top: 1px solid var(--rp-line); padding-top: 16px; margin-top: 18px; display: grid; gap: 10px; }
@media (max-width: 1080px) { .rp-pricing { grid-template-columns: minmax(0, 1fr); } }
</style>
