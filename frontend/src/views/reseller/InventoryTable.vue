<template>
  <div class="space-y-4">
    <div class="grid gap-4 md:grid-cols-3">
      <StatCard :icon="TicketIcon" title="库存" :value="count('stock')" />
      <StatCard :icon="CheckIcon" title="已兑换" :value="count('redeemed')" icon-variant="success" />
      <StatCard :icon="BanIcon" title="作废" :value="count('void')" icon-variant="danger" />
    </div>
    <div class="card">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">各面额库存</h2>
        <RouterLink v-if="admin" class="btn btn-secondary" :to="{ path: '/admin/resellers/codes', query: { id: tenant.id } }">发码与明细</RouterLink>
        <button v-else class="btn btn-secondary" type="button" :disabled="busy || !stock.length" @click="download()">导出全部库存码</button>
      </div>
      <ResellerTable :rows="faces" :columns="columns" label="各面额库存" empty="暂无库存，请联系平台管理员。">
        <template #cell-stock="{ row }"><span :class="{ 'font-semibold text-red-600 dark:text-red-400': row.stock < 20 }">{{ row.stock }}</span></template>
        <template v-if="!admin" #actions="{ row }"><button type="button" class="btn btn-secondary btn-sm" :disabled="busy || !row.stock" @click="download(row.face)">导出库存码</button></template>
      </ResellerTable>
    </div>
    <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
    <div v-if="!admin && tenant.codes.length" class="card">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">兑换码明细</h2>
        <button type="button" class="btn btn-secondary" :disabled="busy || !filtered.length" @click="downloadFiltered">导出当前筛选</button>
      </div>
      <div class="flex flex-wrap items-center gap-3 px-6 py-4">
        <Select v-model="face" :options="faceOptions" class="w-36" aria-label="面额" />
        <Select v-model="state" :options="stateOptions" class="w-36" aria-label="状态" />
        <div class="w-full sm:w-64"><SearchInput v-model="search" placeholder="批次或尾号" /></div>
      </div>
      <ResellerTable :rows="pageRows" :columns="codeColumns" :row-key="c => c.id" label="兑换码明细" empty="没有匹配的兑换码，请调整筛选。">
        <template #cell-state="{ row }">
          <StatusBadge :status="row.state === 'stock' ? 'active' : row.state === 'redeemed' ? 'inactive' : 'error'" :label="codeLabel[row.state as Code['state']]" />
        </template>
        <template #actions="{ row }">
          <button v-if="row.state === 'stock'" class="btn btn-secondary btn-sm" :disabled="busy" type="button" @click="copyCode(row.id)">复制</button>
        </template>
      </ResellerTable>
      <div class="px-6 py-4"><ListPager v-model="page" :total="filtered.length" /></div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { panel, type Tenant, type Code } from '@/composables/useReseller'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import StatCard from '@/components/common/StatCard.vue'
import { BanIcon, CheckIcon, TicketIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { codeLabel, exportCodes, money, stockByFace, time } from './format'
import ResellerTable from './ResellerTable.vue'
import ListPager, { pageSize } from './ListPager.vue'
import { useAction } from './useAction'
const props = defineProps<{ tenant: Tenant; admin?: boolean }>()
const { busy, error, run } = useAction()
const faces = computed(() => stockByFace(props.tenant.codes))
const count = (s: Code['state']) => props.tenant.codes.filter(c => c.state === s).length
const stock = computed(() => props.tenant.codes.filter(c => c.state === 'stock'))
const columns = [{ key: 'face', label: '面额', format: (v: { face: number }) => money(v.face) }, { key: 'stock', label: '库存', numeric: true }, { key: 'redeemed', label: '已兑换', numeric: true }, { key: 'void', label: '作废', numeric: true }]
const codeColumns = [{ key: 'batch', label: '批次' }, { key: 'code', label: '尾号' }, { key: 'face', label: '面额', numeric: true, format: (c: Code) => money(c.face) }, { key: 'state', label: '状态' }, { key: 'issued', label: '发放时间', format: (c: Code) => time(c.issued) }]
const face = ref<number | ''>(''), state = ref(''), search = ref(''), page = ref(1)
const faceOptions = computed(() => [{ value: '', label: '全部面额' }, ...faces.value.map(f => ({ value: f.face, label: money(f.face) }))])
const stateOptions = [{ value: '', label: '全部状态' }, ...Object.entries(codeLabel).map(([value, label]) => ({ value, label }))]
const filtered = computed(() => props.tenant.codes.filter(c => (!face.value || face.value === c.face) && (!state.value || state.value === c.state) && (c.batch + c.code).includes(search.value.toUpperCase())))
const pageRows = computed(() => filtered.value.slice((page.value - 1) * pageSize, page.value * pageSize))
watch([face, state, search], () => { page.value = 1 })
function download(amount?: number) {
  void run(async () => {
    const codes = await panel<Code[]>('/codes/export')
    exportCodes(codes.filter(c => !amount || c.face === amount), true)
  })
}
function downloadFiltered() {
  void run(async () => {
    const ids = new Set(filtered.value.map(c => c.id))
    const codes = await panel<Code[]>('/codes/export')
    exportCodes(codes.filter(c => ids.has(c.id)), true)
  })
}
function copyCode(id: number) {
  void run(async () => {
    const codes = await panel<Code[]>('/codes/export')
    const code = codes.find(c => c.id === id)
    if (code) await navigator.clipboard.writeText(code.code)
  })
}
</script>
