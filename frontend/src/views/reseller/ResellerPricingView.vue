<template>
  <template v-if="tenant">
    <div class="rp-section-head"><p class="rp-lead">拿货倍率随代理账号分组配置。零售倍率仅影响保存后的用量。</p></div>
    <template v-if="tenant.groups.length">
      <dl class="rp-grid rp-band" style="--rp-columns: 2">
        <div class="rp-metric"><dt>预计每日差额</dt><dd>{{ hasUsage ? money(projection) : '—' }}</dd><p class="rp-hint">{{ hasUsage ? '按最近 7 天官方价用量 × 倍率差额估算' : '暂无用量，下方显示每 $1 官方价用量的差额' }}</p></div>
        <div class="rp-metric"><dt>可售分组</dt><dd>{{ tenant.groups.length }}</dd><p class="rp-hint">分组由平台管理员配置</p></div>
      </dl>
      <form class="rp-section rp-panel rp-soft rp-markup" @submit.prevent="generate">
        <label class="rp-field">统一加价比例（%）<input v-model="markup" type="number" step="any" min="0" placeholder="例如 20" required /></label>
        <button type="submit" class="rp-button">生成零售倍率</button>
        <p class="rp-hint">生成后可逐组修改，再统一保存。</p>
      </form>
      <form class="rp-section" @submit.prevent="save">
        <div class="rp-section-head"><div><p class="rp-kicker">GROUP RATES</p><h3>分组价格</h3></div><button class="rp-button rp-primary" type="submit" :disabled="busy">保存零售倍率</button></div>
        <ResellerTable :rows="tenant.groups" :columns="columns" label="分组价格" :row-key="g => g.id">
          <template #cell-retail="{row}">
            <input v-model="draft[row.id]" type="number" step="any" inputmode="decimal" class="rp-rate" :aria-label="row.name + '零售倍率'"
              :aria-invalid="!!notes[row.id]" @input="delete notes[row.id]; saved = false" />
            <span v-if="notes[row.id]" class="rp-error rp-hint block" role="alert">{{ notes[row.id] }}</span>
          </template>
        </ResellerTable>
        <p v-if="error" class="rp-error mt-3" role="alert">{{ error }}</p>
        <p v-if="saved" class="rp-ok mt-3" role="status">模拟零售倍率已保存，子站刷新后显示新倍率。</p>
        <p class="rp-hint mt-4">零售倍率下限待定。本轮仅校验正数；价格差额是用量估算，实际利润还取决于兑换码售价。</p>
        <div v-if="tenant.changes.length" class="rp-section">
          <h3>拿货倍率变更</h3>
          <p v-for="(row, i) in tenant.changes" :key="i" class="border-b border-[var(--rp-line)] py-2">{{ time(row.time) }}　{{ row.group }}　{{ row.before }}× → {{ row.after }}×</p>
        </div>
      </form>
    </template>
    <div v-else class="rp-empty">暂无可售分组，请联系管理员配置。</div>
  </template>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useResellerMock, type Price } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { money, sum, time } from './format'
import { useAction } from './useAction'

const { tenant, change } = useResellerMock()
const { busy, error, run } = useAction()
const markup = ref<number|string>('')
const draft = reactive<Record<number,number|string>>({})
const notes = reactive<Record<number,string>>({})
const saved = ref(false)
for (const g of tenant.value?.groups || []) draft[g.id] = g.retail
const hasUsage = computed(() => tenant.value?.groups.some(g => g.weekly > 0))
const rate = (g: Price) => { const n = Number(draft[g.id]); return n > 0 && Number.isFinite(n) ? n : g.retail }
const projection = computed(() => sum(tenant.value?.groups || [], g => (rate(g) - g.take) * g.weekly / 7))
const columns = [
  { key: 'name', label: '分组' },
  { key: 'take', label: '拿货倍率', format: (g: Price) => g.take + '×' },
  { key: 'retail', label: '零售倍率' },
  { key: 'diff', label: '差价率', format: (g: Price) => g.take > 0 ? ((rate(g) / g.take - 1) * 100).toFixed(1) + '%' : '—' },
  { key: 'unit', label: '每 $1 用量差额', format: (g: Price) => money(rate(g) - g.take) }
]
function generate() {
  if (markup.value === '' || !Number.isFinite(Number(markup.value)) || Number(markup.value) < 0) return
  for (const g of tenant.value?.groups || []) { draft[g.id] = Number((g.take * (1 + Number(markup.value) / 100)).toFixed(4)); delete notes[g.id] }
  saved.value = false
}
async function save() {
  saved.value = false
  for (const g of tenant.value?.groups || []) {
    const n = Number(draft[g.id])
    if (!Number.isFinite(n) || n <= 0) notes[g.id] = '请输入大于 0 的倍率'
    else if (g.floor !== undefined && n < g.floor) notes[g.id] = '最低为 ' + g.floor + '×'
    else delete notes[g.id]
  }
  if (Object.keys(notes).length) return
  await run(async () => { await change('/pricing','PUT',{rates:draft}); saved.value = true })
}
</script>

<style scoped>
.rp-markup { display:flex; flex-wrap:wrap; gap:12px; align-items:end; }
.rp-markup .rp-field { max-width: 200px; }
.rp-markup .rp-hint { align-self:center; padding-top: 16px; }
.rp-rate { width: min(100%,100px); font-variant-numeric:tabular-nums; }
@media (max-width: 680px) { .rp-markup { display:grid; } .rp-markup .rp-field { max-width: none; } .rp-markup .rp-hint { padding-top: 0; } }
</style>
