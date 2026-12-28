<template>
  <header class="rp-page-head">
    <div><h1>全局统计</h1><p class="rp-lead">金额按所选日期统计。代理数和客户数显示当前总量。</p></div>
    <button v-if="rows.length" class="rp-link" type="button" @click="download">导出 CSV</button>
  </header>
  <form class="rp-stat-range rp-filters" @submit.prevent="load">
    <label class="rp-field">开始日期<input v-model="from" type="date" /></label>
    <label class="rp-field">结束日期<input v-model="to" type="date" :min="from || undefined" /></label>
    <button class="rp-button rp-primary" :disabled="busy" type="submit">应用日期</button>
    <button v-if="from || to" class="rp-link" type="button" :disabled="busy" @click="reset">全部时间</button>
  </form>
  <p v-if="error" class="rp-error mt-3" role="alert">{{ error }} <button class="rp-link" type="button" @click="load">重新读取</button></p>
  <section class="rp-stat-main rp-split" aria-labelledby="settlement-heading">
    <div>
      <h2 id="settlement-heading" class="sr-only">消费结算</h2>
      <p class="rp-amount-label">主余额扣费</p>
      <p class="rp-amount rp-stat-amount">{{ money(sum(rows, r => r.debit), 6) }}</p>
    </div>
    <dl class="rp-facts">
      <div><dt>分销余额新增</dt><dd>{{ money(sum(rows, r => r.distributed), 6) }}<span class="rp-hint block">按消耗结算时间确认的差价</span></dd></div>
      <div><dt>兑换码核销率</dt><dd>{{ issued ? (redeemed / issued * 100).toFixed(1) + '%' : '—' }}<span class="rp-hint block">已兑 {{ money(redeemed) }} / 发放 {{ money(issued) }}</span></dd></div>
    </dl>
  </section>
  <dl class="rp-grid rp-band">
    <div class="rp-metric"><dt>代理总数</dt><dd>{{ rows.length }}</dd></div>
    <div class="rp-metric"><dt>期间有调用的租户</dt><dd>{{ rows.filter(r => r.requests > 0).length }}</dd></div>
    <div class="rp-metric"><dt>客户总数</dt><dd>{{ sum(rows, r => r.customers) }}</dd></div>
  </dl>
  <section class="rp-section">
    <div class="rp-section-head"><h2>代理消耗排行</h2></div>
    <ResellerTable :rows="ranking" :columns="columns" :row-key="r => r.id" label="代理消耗排行" :empty="busy ? '正在读取统计…' : '暂无代理。开通代理后可查看调用和结算。'">
      <template #cell-name="{row}">
        <RouterLink class="rp-link" :to="{path:'/admin/resellers/detail',query:{id:row.id}}">{{ row.name }}</RouterLink>
        <span class="rp-hint block">{{ row.domain || '未绑定域名' }}</span>
      </template>
      <template #empty><RouterLink v-if="!busy" class="rp-link" to="/admin/resellers">查看代理列表</RouterLink></template>
    </ResellerTable>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { panel, type Stats } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { csv, money, sum } from './format'
import { useAction } from './useAction'

const rows = ref<Stats[]>([]), from = ref(''), to = ref('')
const { busy, error, run } = useAction()
const issued = computed(() => sum(rows.value, r => r.issued))
const redeemed = computed(() => sum(rows.value, r => r.redeemed))
const ranking = computed(() => rows.value.map((r, i) => ({ ...r, rank: i + 1 })))
const columns = [
  { key: 'rank', label: '排名' }, { key: 'name', label: '代理 / 域名' },
  { key: 'requests', label: '请求数', numeric: true },
  { key: 'debit', label: '主余额扣费', numeric: true, format: (r: Stats) => money(r.debit, 6) },
  { key: 'distributed', label: '确认差价', numeric: true, format: (r: Stats) => money(r.distributed, 6) }
]
function load() {
  const query = new URLSearchParams()
  if (from.value) query.set('start', from.value)
  if (to.value) query.set('end', to.value)
  void run(async () => { rows.value = await panel<Stats[]>('/admin/stats?' + query.toString()) })
}
function reset() { from.value = ''; to.value = ''; load() }
function download() {
  csv('分售业务统计', ['排名', '代理', '域名', '请求数', '主余额扣费', '确认差价', '发放面值', '已核销面值', '客户数'],
    ranking.value.map(r => [r.rank, r.name, r.domain, r.requests, r.debit, r.distributed, r.issued, r.redeemed, r.customers]))
}
onMounted(load)
</script>

<style scoped>
.rp-stat-range { display: flex; flex-wrap: wrap; align-items: flex-end; gap: 12px 16px; }
.rp-stat-range .rp-field { width: min(100%, 190px); }
.rp-stat-main { padding-block: 34px; }
.rp-stat-amount { font-size: clamp(30px, 4.7vw, 64px); }
@media (max-width: 720px) {
  .rp-stat-range { display: grid; }
  .rp-stat-range .rp-field { width: 100%; }
}
</style>
