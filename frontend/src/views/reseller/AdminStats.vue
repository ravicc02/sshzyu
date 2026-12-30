<template>
  <div class="space-y-4">
    <div class="card flex flex-wrap items-end gap-3 px-6 py-4">
      <label class="block"><span class="input-label">开始日期</span><input v-model="from" class="input" type="date" /></label>
      <label class="block"><span class="input-label">结束日期</span><input v-model="to" class="input" type="date" :min="from || undefined" /></label>
      <button class="btn btn-primary" :disabled="busy" type="button" @click="load">应用日期</button>
      <button v-if="from || to" class="btn btn-secondary" type="button" :disabled="busy" @click="reset">全部时间</button>
      <div class="flex-1"></div>
      <button v-if="rows.length" class="btn btn-secondary" type="button" @click="download">导出 CSV</button>
    </div>
    <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }} <button class="underline" type="button" @click="load">重新读取</button></p>
    <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
      <StatCard :icon="ChartIcon" title="主余额零售扣费" :value="money(sum(rows, r => r.debit), 8)" />
      <StatCard :icon="TrendIcon" title="分销差价" :value="money(sum(rows, r => r.distributed), 8)" icon-variant="success" />
      <StatCard :icon="CheckIcon" title="期内发码核销率" :value="issued ? (redeemed / issued * 100).toFixed(1) + '%' : '—'" icon-variant="warning" />
      <StatCard :icon="UsersIcon" :title="'代理总数 · ' + rows.filter(r => r.requests > 0).length + ' 家期间有调用'" :value="rows.length" />
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <StatCard :icon="UsersIcon" title="客户总数" :value="sum(rows, r => r.customers)" />
      <StatCard :icon="CheckIcon" title="已核销 / 发放面值" :value="money(redeemed) + ' / ' + money(issued)" icon-variant="success" />
    </div>
    <div class="card">
      <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">代理消耗排行</h2>
      </div>
      <ResellerTable :rows="ranking" :columns="columns" :row-key="r => r.id" label="代理消耗排行" :empty="busy ? '正在读取统计…' : '暂无代理。开通代理后可查看调用和结算。'">
        <template #cell-name="{ row }">
          <RouterLink class="font-medium text-primary-600 hover:underline dark:text-primary-400" :to="{ path: '/admin/resellers/detail', query: { id: row.id } }">{{ row.name }}</RouterLink>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ row.domain || '未绑定域名' }}</p>
        </template>
        <template #empty><RouterLink v-if="!busy" class="btn btn-secondary" to="/admin/resellers">查看代理列表</RouterLink></template>
      </ResellerTable>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { panel, type Stats } from '@/composables/useReseller'
import ResellerTable from './ResellerTable.vue'
import StatCard from '@/components/common/StatCard.vue'
import { ChartIcon, CheckIcon, TrendIcon, UsersIcon } from './icons'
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
  { key: 'debit', label: '主余额零售扣费', numeric: true, format: (r: Stats) => money(r.debit, 8) },
  { key: 'distributed', label: '确认差价', numeric: true, format: (r: Stats) => money(r.distributed, 8) }
]
function load() {
  const query = new URLSearchParams()
  if (from.value) query.set('start', from.value)
  if (to.value) query.set('end', to.value)
  void run(async () => { rows.value = await panel<Stats[]>('/admin/stats?' + query.toString()) })
}
function reset() { from.value = ''; to.value = ''; load() }
function download() {
  csv('分售业务统计', ['排名', '代理', '域名', '请求数', '主余额零售扣费', '确认差价', '发放面值', '已核销面值', '客户数'],
    ranking.value.map(r => [r.rank, r.name, r.domain, r.requests, r.debit, r.distributed, r.issued, r.redeemed, r.customers]))
}
onMounted(load)
</script>

