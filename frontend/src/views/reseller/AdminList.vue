<template>
  <div class="space-y-4">
    <div class="grid gap-4 md:grid-cols-3">
      <StatCard :icon="UsersIcon" title="代理总数" :value="rows.length" />
      <StatCard :icon="CheckIcon" title="正常服务" :value="rows.filter(t => t.status === 'active').length" icon-variant="success" />
      <StatCard :icon="DollarIcon" title="待处理提现" :value="money(sum(rows, t => t.pending))" icon-variant="warning" />
    </div>
    <div class="card">
      <div class="flex flex-wrap items-center gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <div class="w-full sm:w-64"><SearchInput v-model="search" placeholder="名称、邮箱或域名" /></div>
        <Select v-model="state" :options="stateOptions" class="w-36" aria-label="状态" />
        <Select v-model="risk" :options="riskOptions" class="w-44" aria-label="待处理" />
        <button v-if="search || state || risk" class="btn btn-secondary" type="button" @click="reset">清空筛选</button>
        <div class="flex-1"></div>
        <button class="btn btn-primary" type="button" @click="open">开通代理</button>
      </div>
      <p v-if="error" role="alert" class="px-6 pt-4 text-sm text-red-600 dark:text-red-400">{{ error }} <button type="button" class="underline" @click="load">重试</button></p>
      <ResellerTable :rows="shown" :columns="columns" :row-key="r => r.id" label="代理列表" :empty="busy ? '正在读取代理…' : rows.length ? '没有符合条件的代理。' : '暂无代理。'">
        <template #cell-name="{ row }">
          <RouterLink class="font-medium text-primary-600 hover:underline dark:text-primary-400" :to="{ path: '/admin/resellers/detail', query: { id: row.id } }">{{ row.name }}</RouterLink>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ row.email }}</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ row.domain || '未绑定域名' }}</p>
        </template>
        <template #cell-status="{ row }">
          <StatusBadge :status="badge(row).kind" :label="badge(row).label" />
        </template>
        <template #actions="{ row }">
          <div class="flex flex-wrap items-center justify-end gap-2">
            <RouterLink class="btn btn-secondary btn-sm" :to="{ path: '/admin/resellers/groups', query: { tenant: row.id } }">分配分组</RouterLink>
            <AdminStatus :row="row" @changed="load" />
          </div>
        </template>
        <template #cell-balance="{ row }"><span :class="{ 'text-red-600 dark:text-red-400': low(row) }">{{ money(row.balance) }}</span></template>
        <template #cell-distribution="{ row }">
          {{ money(row.distribution) }}
          <RouterLink v-if="row.pending" class="block text-xs text-primary-600 hover:underline dark:text-primary-400" :to="{ path: '/admin/resellers/detail', query: { id: row.id }, hash: '#tickets' }">待提现 {{ money(row.pending) }}</RouterLink>
        </template>
        <template #cell-stock="{ row }"><span :class="{ 'text-amber-600 dark:text-amber-400': row.lowStock }">{{ row.lowStock ? row.lowStock + ' 种面额不足' : '充足' }}</span></template>
        <template #empty><button v-if="!busy" class="btn btn-secondary" @click="rows.length ? reset() : open()">{{ rows.length ? '清空筛选' : '开通代理' }}</button></template>
      </ResellerTable>
    </div>
    <BaseDialog :show="creating" title="为主站账号开通代理" @close="close">
      <form id="reseller-open" class="space-y-4" @submit.prevent="create">
        <label class="block"><span class="input-label">查找主站账号</span><input v-model.trim="query" class="input" type="search" placeholder="姓名或邮箱" @input="queueSearch" /></label>
        <label class="block">
          <span class="input-label">开通账号</span>
          <Select v-model="owner" :options="ownerOptions" class="w-full" aria-label="开通账号" />
        </label>
        <p v-if="!choices.length && !searching" class="text-xs text-gray-500 dark:text-gray-400">暂无匹配的未开通账号，请更换关键词。</p>
        <p v-if="selected" class="break-all text-sm text-gray-700 dark:text-gray-200">{{ selected.email }}</p>
<div>
          <span class="input-label">开通方式</span>
          <div class="mt-1 grid grid-cols-2 gap-2" role="radiogroup" aria-label="开通方式">
            <button type="button" role="radio" :aria-checked="mode === 'direct'" class="rounded-lg border px-3 py-2 text-left text-sm" :class="mode === 'direct' ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-500/10 dark:text-primary-300' : 'border-gray-200 text-gray-600 dark:border-dark-600 dark:text-gray-300'" @click="mode = 'direct'">直接开通<span class="block text-xs opacity-75">不扣费，无余额门槛</span></button>
            <button type="button" role="radio" :aria-checked="mode === 'charge'" class="rounded-lg border px-3 py-2 text-left text-sm" :class="mode === 'charge' ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-500/10 dark:text-primary-300' : 'border-gray-200 text-gray-600 dark:border-dark-600 dark:text-gray-300'" @click="mode = 'charge'">扣费开通<span class="block text-xs opacity-75">扣 50 解锁费，余额需 ≥100</span></button>
          </div>
        </div>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ mode === 'direct' ? '直接开通不扣除解锁费。开通后自动发放 500 张兑换码，新获分组待代理确认上架。' : '从该账号扣除 50 解锁费，另需预存 50。开通后自动发放 500 张兑换码，新获分组待代理确认上架。' }}</p>
        <p v-if="mode === 'direct' && selected && selected.balance < 50" role="alert" class="text-sm text-amber-600 dark:text-amber-400">该账号主余额低于 50，开通后店铺会处于停服状态，补足 50 后自动恢复。</p>
        <p v-if="mode === 'charge' && selected && selected.balance < 100" role="alert" class="text-sm text-red-600 dark:text-red-400">账号主余额不足 100，请先充值，或改用直接开通。</p>
        <p v-if="formError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ formError }}</p>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" @click="close">取消</button>
          <button class="btn btn-primary" form="reseller-open" :disabled="!selected || searching || saving || (mode === 'charge' && selected.balance < 100)">{{ mode === 'direct' ? '确认直接开通' : '确认扣费并开通' }}</button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import StatCard from '@/components/common/StatCard.vue'
import { CheckIcon, DollarIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { panel, type Summary, type Tenant } from '@/composables/useReseller'
import { low, money, statusLabel, sum } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import { useAction } from './useAction'
interface Candidate { id:number; name:string; email:string; balance:number }
const router=useRouter()
const rows=ref<Summary[]>([])
const { busy,error,run }=useAction()
const { busy:saving,error:formError,run:save }=useAction()
const search=ref(''),state=ref(''),risk=ref('')
const shown=computed(()=>rows.value.filter(t=>(!state.value || t.status===state.value) &&
  (!risk.value || (risk.value==='balance' ? low(t) : risk.value==='inventory' ? t.lowStock>0 : t.pending>0)) &&
  [t.email,t.name,t.domain,t.brandName].join(' ').toLowerCase().includes(search.value.toLowerCase())))
const columns=[{key:'name',label:'代理'},{key:'status',label:'状态'},{key:'balance',label:'主余额',numeric:true},
  {key:'distribution',label:'分销余额',numeric:true},{key:'customers',label:'客户数',numeric:true},{key:'stock',label:'库存预警'}]
const stateOptions=[{value:'',label:'全部状态'},...Object.entries(statusLabel).map(([value,label])=>({value,label}))]
const riskOptions=[{value:'',label:'全部待处理'},{value:'balance',label:'主余额低于 50'},{value:'inventory',label:'库存不足'},{value:'withdraw',label:'待处理提现'}]
const load=()=>run(async()=>{rows.value=await panel<Summary[]>('/admin/tenants')})
function badge(row: Summary): { kind: string; label: string } {
  if (row.manualStatus === 'sealed') return { kind: 'error', label: '已取消' }
  if (row.manualStatus === 'paused') return { kind: 'warning', label: '已冻结' }
  if (low(row)) return { kind: 'warning', label: '余额不足停服' }
  return { kind: 'active', label: '正常' }
}
onMounted(load)
const creating=ref(false),searching=ref(false),query=ref(''),owner=ref<number|''>(''),mode=ref<'direct'|'charge'>('charge')
const choices=ref<Candidate[]>([])
const selected=computed(()=>choices.value.find(u=>u.id===owner.value))
const ownerOptions=computed(()=>[{value:'',label:'选择账号'},...choices.value.map(u=>({value:u.id,label:u.name+' · '+money(u.balance)}))])
let timer: ReturnType<typeof setTimeout>|undefined, ticket=0
function reset(){search.value='';state.value='';risk.value=''}
async function candidates(){
  const current=++ticket;searching.value=true
  try { const result=await panel<Candidate[]>('/admin/candidates?search='+encodeURIComponent(query.value));if(current===ticket) choices.value=result }
  catch { if(current===ticket) formError.value='无法读取账号列表。' }
  finally { if(current===ticket) searching.value=false }
}
function queueSearch(){++ticket;clearTimeout(timer);owner.value='';choices.value=[];formError.value='';searching.value=true;timer=setTimeout(candidates,250)}
onBeforeUnmount(()=>{++ticket;clearTimeout(timer)})
function close(){if(!saving.value) creating.value=false}
function open(){clearTimeout(timer);creating.value=true;query.value='';owner.value='';mode.value='charge';formError.value='';void candidates()}
function create(){
  if(!selected.value || (mode.value==='charge' && selected.value.balance<100)) return
  void save(async()=>{
    const t=await panel<Tenant>('/admin/tenants','POST',{user:owner.value,mode:mode.value})
    creating.value=false
    await router.push({path:'/admin/resellers/detail',query:{id:t.id}})
  })
}
</script>
