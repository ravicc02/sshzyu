<template>
  <section class="rp-section">
    <div class="rp-section-head"><div><h2>兑换码</h2><p class="rp-hint">面额 1/5/10/50/100，未售少于 20 张自动补到 100 张。</p></div>
      <RouterLink v-if="admin" class="rp-link" :to="{path:'/admin/resellers/codes',query:{id:tenant.id}}">发码与明细</RouterLink>
      <button v-else class="rp-link" type="button" :disabled="busy || !stock.length" @click="download()">导出全部未售码</button>
    </div>
    <dl class="rp-stat-row"><div class="rp-stat"><dt>未售</dt><dd>{{ count('stock') }}</dd></div><div class="rp-stat"><dt>已售未兑</dt><dd>{{ count('sold') }}</dd></div><div class="rp-stat"><dt>已兑</dt><dd>{{ count('redeemed') }}</dd></div><div class="rp-stat"><dt>作废</dt><dd>{{ count('void') }}</dd></div></dl>
    <ResellerTable :rows="faces" :columns="columns" label="各面额库存" empty="暂无库存，请联系平台管理员。">
      <template #cell-stock="{row}"><span :class="{ 'rp-danger': row.stock < 20 }">{{ row.stock }}</span></template>
      <template v-if="!admin" #actions="{row}"><button type="button" class="rp-link" :disabled="busy || !row.stock" @click="download(row.face)">导出未售码</button></template>
    </ResellerTable>
    <p v-if="error" class="rp-error" role="alert">{{ error }}</p>
    <template v-if="!admin && tenant.codes.length">
      <div class="rp-section-head mt-6"><h3>兑换码明细</h3><button type="button" class="rp-link" :disabled="busy || !filtered.length" @click="downloadFiltered">导出当前筛选</button></div>
      <div class="rp-row-form rp-filters">
        <label class="rp-field">面额<select v-model="face"><option value="">全部面额</option><option v-for="f in faces" :key="f.face" :value="f.face">{{ money(f.face) }}</option></select></label>
        <label class="rp-field">状态<select v-model="state"><option value="">全部状态</option><option v-for="(text,value) in codeLabel" :key="value" :value="value">{{ text }}</option></select></label>
        <label class="rp-field">批次或尾号<input v-model.trim="search" type="search" /></label>
      </div>
      <ResellerTable :rows="pageRows" :columns="codeColumns" :row-key="c=>c.id" label="兑换码明细" empty="没有匹配的兑换码，请调整筛选。">
        <template #actions="{row}"><span class="rp-actions"><button v-if="row.state==='stock'" class="rp-link" :disabled="busy" type="button" @click="copyCode(row.id)">复制</button><button v-if="row.state==='stock'" class="rp-link" :disabled="busy" type="button" @click="sold(row.id)">标记已售</button></span></template>
      </ResellerTable>
      <ListPager v-model="page" :total="filtered.length" />
    </template>
  </section>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { panel, useReseller, type Tenant, type Code } from '@/composables/useReseller'
import { codeLabel, exportCodes, money, stockByFace, time } from './format'
import ResellerTable from './ResellerTable.vue'
import ListPager, { pageSize } from './ListPager.vue'
import { useAction } from './useAction'
const props = defineProps<{ tenant: Tenant; admin?: boolean }>()
const { change } = useReseller()
const { busy, error, run } = useAction()
const faces = computed(() => stockByFace(props.tenant.codes))
const count = (s: Code['state']) => props.tenant.codes.filter(c => c.state === s).length
const stock = computed(() => props.tenant.codes.filter(c => c.state === 'stock'))
const columns = [{ key:'face',label:'面额',format:(v:{face:number})=>money(v.face) },{key:'stock',label:'未售',numeric:true},{key:'sold',label:'已售未兑',numeric:true},{key:'redeemed',label:'已兑',numeric:true},{key:'void',label:'作废',numeric:true}]
const codeColumns = [{key:'batch',label:'批次'},{key:'code',label:'尾号'},{key:'face',label:'面额',numeric:true,format:(c:Code)=>money(c.face)},{key:'state',label:'状态',format:(c:Code)=>codeLabel[c.state]},{key:'issued',label:'发放时间',format:(c:Code)=>time(c.issued)}]
const face = ref<number | ''>(''), state = ref(''), search = ref(''), page = ref(1)
const filtered = computed(() => props.tenant.codes.filter(c => (!face.value || face.value===c.face) && (!state.value || state.value===c.state) && (c.batch+c.code).includes(search.value.toUpperCase())))
const pageRows = computed(() => filtered.value.slice((page.value-1)*pageSize,page.value*pageSize))
watch([face, state, search], () => { page.value = 1 })
function download(amount?: number) { void run(async () => {
  const codes = await panel<Code[]>('/codes/export')
  exportCodes(codes.filter(c => !amount || c.face === amount),true)
}) }
function downloadFiltered() { void run(async () => {
  const ids = new Set(filtered.value.map(c => c.id))
  const codes = await panel<Code[]>('/codes/export')
  exportCodes(codes.filter(c => ids.has(c.id)), true)
}) }
function copyCode(id: number) { void run(async () => {
  const codes = await panel<Code[]>('/codes/export')
  const code = codes.find(c => c.id === id)
  if (code) await navigator.clipboard.writeText(code.code)
}) }
function sold(id: number) { void run(() => change('/codes/sold','POST',{id})) }
</script>
