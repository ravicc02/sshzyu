<template>
  <header class="rp-page-head">
    <div><h1>代理列表</h1><p class="rp-context">共 {{ rows.length }} 个租户 · {{ rows.filter(t => t.status === 'active').length }} 个正常服务</p></div>
    <button class="rp-button rp-primary" type="button" @click="open">开通代理</button>
  </header>
  <div class="rp-row-form rp-filters">
    <label class="rp-field">账号或域名<input v-model.trim="search" type="search" placeholder="名称、邮箱或域名" /></label>
    <label class="rp-field">服务状态<select v-model="state"><option value="">全部状态</option><option v-for="(label,key) in statusLabel" :key="key" :value="key">{{ label }}</option></select></label>
    <label class="rp-field">余额风险<select v-model="risk"><option value="">全部余额</option><option value="low">可扣余额不足 3 天用量</option><option value="coverage">覆盖率低于 100%</option><option value="empty">已达到最低主余额</option></select></label>
    <button v-if="search || state || risk" class="rp-link" type="button" @click="clearFilters">清空筛选</button>
  </div>
  <p v-if="error" role="alert" class="rp-error mt-4">{{ error }} <button type="button" class="rp-link" @click="load">重试</button></p>
  <ResellerTable :rows="shown" :columns="columns" :row-key="r => r.id" label="代理列表" :empty="busy ? '正在读取代理…' : rows.length ? '没有符合筛选条件的代理。' : '暂无代理，选择现有账号即可开通。'">
    <template #cell-name="{row}">
      <RouterLink class="rp-link" :to="{path:'/admin/resellers/detail',query:{id:row.id}}">{{ row.name }}</RouterLink>
      <span class="rp-hint block">{{ row.email }}</span>
      <span class="rp-hint block">{{ date(row.opened) }} 开通</span>
    </template>
    <template #cell-domain="{row}"><span>{{ row.domain || '未绑定' }}</span><span class="rp-hint block">{{ row.customers }} 位客户</span></template>
    <template #cell-status="{row}"><span class="rp-status" :class="row.status==='active'?'rp-ok':row.status==='sealed'?'rp-danger':'rp-warn'">{{ statusLabel[row.status] }}</span><span v-if="row.status === 'paused' && row.manualStatus === 'active'" class="rp-hint block">已到余额门槛</span></template>
    <template #cell-balance="{row}"><span :class="{ 'rp-danger': low(row) }">{{ money(row.balance, 6) }}</span><span class="rp-hint block">今日扣费 {{ money(row.todayDebit, 6) }}</span></template>
    <template #cell-coverage="{row}"><span :class="{ 'rp-danger': atRisk(row) }">{{ coverage(row) }}</span></template>
    <template #empty><button v-if="!busy" class="rp-link" @click="rows.length ? clearFilters() : open()">{{ rows.length ? '清空筛选' : '开通代理' }}</button></template>
  </ResellerTable>
  <BaseDialog :show="creating" title="代开通代理" @close="creating = false">
    <form id="rp-open" class="rp-dialog rp-form rp-open-form" @submit.prevent="create">
      <label class="rp-field">查找现有账号<input v-model.trim="query" type="search" placeholder="名称或邮箱" @input="queueSearch" /></label>
      <label class="rp-field">开通账号<select v-model="owner" required><option value="">请选择账号</option><option v-for="u in choices" :key="u.id" :value="u.id">{{ u.name }} · {{ u.email }} · {{ money(u.balance) }}</option></select></label>
      <p v-if="!choices.length && !searching" class="rp-hint">暂无可开通账号。已有租户的账号不会重复出现。</p>
      <label class="rp-actions min-h-[44px]"><input v-model="waive" type="checkbox" />免收一次性 50 解锁费</label>
      <label class="rp-field">最低主余额（可选）<input v-model="minimum" type="number" min="0" step="any" placeholder="未设定" /></label>
      <fieldset v-if="groups.length" class="rp-opening-rates">
        <legend>初始账号分组倍率</legend>
        <label v-for="g in groups" :key="g.id" class="rp-field rp-opening-rate">
          <span>{{ g.name }}</span><input v-model="rates[g.id]" type="number" min="0.000001" step="any" inputmode="decimal" required />
        </label>
      </fieldset>
      <p v-if="selected" class="rp-hint">开通后主余额 {{ money(afterFee) }}，至少保留 {{ money(Number(minimum) || 0) }}。</p>
      <p v-if="site.mode === 'main'" class="rp-warn">修改初始倍率会写入本地 Sub 账号。解锁费只在模拟账本扣除。</p>
      <p v-if="formError || insufficient" role="alert" class="rp-error">{{ formError || (waive ? '账号余额低于设置的最低主余额。' : '扣除解锁费后不足最低主余额，请先充值或调整门槛。') }}</p>
    </form>
    <template #footer><div class="rp-actions justify-end"><button class="rp-button" @click="creating=false">取消</button><button class="rp-button rp-primary" form="rp-open" type="submit" :disabled="!selected || searching || saving || insufficient || !groupsLoaded">确认开通</button></div></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { panel, site, type Summary, type Tenant, type Price } from '@/composables/useResellerMock'
import { atRisk, coverage, date, low, money, statusLabel } from './format'
import ResellerTable from './ResellerTable.vue'
import { useAction } from './useAction'
const rows=ref<Summary[]>([])
const router=useRouter()
const {busy,error,run}=useAction()
const {busy:saving,error:formError,run:save}=useAction()
const search=ref(''),state=ref(''),risk=ref('')
const shown=computed(()=>rows.value.filter(t=>(!state.value||t.status===state.value)&&
  (!risk.value||(risk.value==='low'?low(t):risk.value==='empty'?t.spendable===0:atRisk(t)))&&
  [t.email,t.name,t.domain,t.brandName].join(' ').toLowerCase().includes(search.value.toLowerCase())))
function clearFilters() { search.value = ''; state.value = ''; risk.value = '' }
const columns = [
  {key:'name',label:'代理账号'}, {key:'domain',label:'域名与客户'}, {key:'status',label:'状态'},
  {key:'balance',label:'主余额',numeric:true},
  {key:'distribution',label:'分销余额',numeric:true,format:(r:Summary)=>money(r.distribution,6)},
  {key:'coverage',label:'覆盖率',numeric:true}
]
const load=()=>run(async()=>{ rows.value=await panel<Summary[]>('/admin/tenants') })
onMounted(load)
interface Candidate {id:number;name:string;email:string;balance:number}
const creating=ref(false), searching=ref(false), query=ref(''), owner=ref<number|''>(''), waive=ref(false), minimum=ref<string|number>('')
const choices=ref<Candidate[]>([]),groups=ref<Price[]>([]),rates=ref<Record<number,number>>({})
const selected=computed(()=>choices.value.find(u=>u.id===owner.value))
const afterFee = computed(() => (selected.value?.balance ?? 0) - (waive.value ? 0 : 50))
const insufficient = computed(() => !!selected.value && afterFee.value < Number(minimum.value || 0))
const groupsLoaded = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined
let ticket=0
async function candidates(){
  const current=++ticket
  searching.value=true
  try {
    const result=await panel<Candidate[]>('/admin/candidates?search='+encodeURIComponent(query.value))
    if(current===ticket) choices.value=result
  } catch { if(current===ticket) formError.value='无法读取账号列表。' }
  finally { if(current===ticket) searching.value=false }
}
function queueSearch(){ ++ticket; clearTimeout(timer); owner.value=''; choices.value=[]; formError.value=''; searching.value=true; timer=setTimeout(candidates,250) }
onBeforeUnmount(()=>clearTimeout(timer))
watch(owner,async uid=>{
  groups.value=[]; rates.value={}; groupsLoaded.value=false; formError.value=''
  if(!uid) return
  const current=++ticket
  searching.value=true
  try {
    const result=await panel<Price[]>('/admin/groups?user='+uid)
    if(current===ticket) { groups.value=result; groupsLoaded.value=true; rates.value=Object.fromEntries(result.map(g=>[g.id,g.take])) }
  } catch { if(current===ticket) formError.value='无法读取账号分组。' }
  finally { if(current===ticket) searching.value=false }
})
function open(){ clearTimeout(timer); creating.value=true; query.value=''; owner.value=''; waive.value=false; minimum.value=''; formError.value=''; void candidates() }
function create(){ if (insufficient.value || !groupsLoaded.value) return; void save(async()=>{
  const result=await panel<Tenant>('/admin/tenants','POST',{user:owner.value,waive:waive.value,minimum:minimum.value,rates:Object.fromEntries(groups.value.filter(g=>g.take!==rates.value[g.id]).map(g=>[g.id,rates.value[g.id]]))})
  creating.value=false
  await router.push({path:'/admin/resellers/detail',query:{id:result.id}})
}) }
</script>

<style scoped>
.rp-open-form { gap: 12px; }
.rp-opening-rates { min-width: 0; border-top: 1px solid var(--rp-line); padding-top: 4px; }
.rp-opening-rates legend { padding-inline-end: 8px; font-size: 13px; font-weight: 650; }
.rp-opening-rate { grid-template-columns: minmax(0, 1fr) min(105px, 42%); align-items: center; gap: 12px; padding-block: 4px; }
.rp-opening-rate span { overflow-wrap: anywhere; }
</style>
