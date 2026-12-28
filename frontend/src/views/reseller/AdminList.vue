<template>
  <div class="rp-section-head">
    <div><p class="rp-kicker">RESELLERS / {{ rows.length }}</p><h2>代理与租户</h2></div>
    <button class="rp-button rp-primary" type="button" @click="open">开通代理</button>
  </div>
  <div class="rp-row-form rp-panel rp-soft">
    <label class="rp-field">账号或域名<input v-model.trim="search" type="search" placeholder="名称、邮箱或域名" /></label>
    <label class="rp-field">状态<select v-model="state"><option value="">全部状态</option><option v-for="(label,key) in statusLabel" :key="key" :value="key">{{ label }}</option></select></label>
    <label class="rp-field">主余额<select v-model="risk"><option value="">全部余额</option><option value="low">不足 3 天用量</option><option value="coverage">覆盖率低于 100%</option><option value="empty">余额为零</option></select></label>
    <button class="rp-button" type="button" @click="search = ''; state = ''; risk = ''">清空筛选</button>
  </div>
  <p v-if="error" role="alert" class="rp-error mt-4">{{ error }} <button type="button" class="rp-link" @click="load">重试</button></p>
  <section class="rp-section">
    <ResellerTable :rows="shown" :columns="columns" :row-key="r=>r.id" label="代理列表" :empty="busy ? '正在读取代理…' : rows.length ? '没有符合筛选条件的代理。' : '暂无代理，选择现有账号即可开通。'">
      <template #cell-name="{row}"><RouterLink class="rp-link" :to="{path:'/admin/resellers/detail',query:{id:row.id}}">{{ row.name }}</RouterLink><span class="rp-hint block">{{ row.email }}</span></template>
      <template #cell-domain="{row}">{{ row.domain || '未绑定' }}</template>
      <template #cell-status="{row}"><span class="rp-status" :class="row.status==='active'?'rp-ok':row.status==='sealed'?'rp-danger':'rp-warn'">{{ statusLabel[row.status] }}</span></template>
      <template #cell-balance="{row}"><span :class="{'rp-danger': low(row)}">{{ money(row.balance) }}</span></template>
      <template #cell-coverage="{row}"><span :class="{'rp-danger': atRisk(row)}">{{ coverage(row) }}</span></template>
      <template #actions="{row}"><AdminStatus :row="row" @changed="load" /></template>
      <template #empty><button v-if="!rows.length && !busy" class="rp-link" @click="open">开通代理</button></template>
    </ResellerTable>
  </section>
  <BaseDialog :show="creating" title="代开通代理" @close="creating = false">
    <form id="rp-open" class="rp-dialog rp-form" @submit.prevent="create">
      <label class="rp-field">查找现有账号<input v-model.trim="query" type="search" placeholder="名称或邮箱" @input="queueSearch" /></label>
      <label class="rp-field">开通账号<select v-model="owner" required><option value="">请选择账号</option><option v-for="u in choices" :key="u.id" :value="u.id">{{ u.name }} · {{ u.email }} · {{ money(u.balance) }}</option></select></label>
      <p v-if="!choices.length && !searching" class="rp-hint">暂无可开通账号。已有租户的账号不会重复出现。</p>
      <label class="rp-actions min-h-[44px]"><input v-model="waive" type="checkbox" />免收一次性 50 解锁费</label>
      <label class="rp-field">最低主余额（可选）<input v-model="minimum" type="number" min="0" step="any" placeholder="未设定" /></label>
      <h3 v-if="groups.length">初始账号分组倍率</h3>
      <label v-for="g in groups" :key="g.id" class="rp-field">{{ g.name }}<input v-model="rates[g.id]" type="number" min="0" step="any" required /></label>
      <p class="rp-hint">本地模拟。每个账号只开通一个租户，不可转让。{{ waive ? '本次免收解锁费。' : '将从该账号演示主余额划扣 50。' }}</p>
      <p v-if="formError || (selected && !waive && selected.balance < 50)" role="alert" class="rp-error">{{ formError || '当前账号余额不足 50。' }}</p>
    </form>
    <template #footer><div class="rp-actions justify-end"><button class="rp-button" @click="creating=false">取消</button><button class="rp-button rp-primary" form="rp-open" type="submit" :disabled="!selected || searching || saving || (!waive && selected.balance < 50)">确认开通</button></div></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { panel, type Summary, type Tenant, type Price } from '@/composables/useResellerMock'
import { atRisk, coverage, date, low, money, statusLabel } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import { useAction } from './useAction'
const rows=ref<Summary[]>([])
const router=useRouter()
const {busy,error,run}=useAction()
const {busy:saving,error:formError,run:save}=useAction()
const search=ref(''),state=ref(''),risk=ref('')
const shown=computed(()=>rows.value.filter(t=>(!state.value||t.status===state.value)&&
  (!risk.value||(risk.value==='low'?low(t):risk.value==='empty'?t.balance===0:atRisk(t)))&&
  [t.email,t.name,t.domain,t.brandName].join(' ').toLowerCase().includes(search.value.toLowerCase())))
const columns=[{key:'name',label:'代理账号'},{key:'domain',label:'域名'},{key:'status',label:'状态'},{key:'customers',label:'客户数'},
  {key:'balance',label:'主余额'},{key:'distribution',label:'分销余额累计',format:(r:Summary)=>money(r.distribution)},
  {key:'coverage',label:'覆盖率'},{key:'todayDebit',label:'今日扣费',format:(r:Summary)=>money(r.todayDebit,6)},
  {key:'opened',label:'开通时间',format:(r:Summary)=>date(r.opened)}]
const load=()=>run(async()=>{ rows.value=await panel<Summary[]>('/admin/tenants') })
onMounted(load)
interface Candidate {id:number;name:string;email:string;balance:number}
const creating=ref(false), searching=ref(false), query=ref(''), owner=ref<number|''>(''), waive=ref(false), minimum=ref<string|number>('')
const choices=ref<Candidate[]>([]),groups=ref<Price[]>([]),rates=ref<Record<number,number>>({})
const selected=computed(()=>choices.value.find(u=>u.id===owner.value))
let timer: ReturnType<typeof setTimeout> | undefined
let ticket=0
async function candidates(){
  const current=++ticket
  searching.value=true
  try {
    const result=await panel<Candidate[]>('/admin/candidates?search='+encodeURIComponent(query.value))
    if(current===ticket) choices.value=result
  } catch { formError.value='无法读取账号列表。' }
  finally { if(current===ticket) searching.value=false }
}
function queueSearch(){ clearTimeout(timer); owner.value=''; timer=setTimeout(candidates,250) }
onBeforeUnmount(()=>clearTimeout(timer))
watch(owner,async uid=>{
  groups.value=[]; rates.value={}
  if(!uid) return
  const current=++ticket
  searching.value=true
  try {
    const result=await panel<Price[]>('/admin/groups?user='+uid)
    if(current===ticket) { groups.value=result; rates.value=Object.fromEntries(result.map(g=>[g.id,g.take])) }
  } catch { formError.value='无法读取账号分组。' }
  finally { if(current===ticket) searching.value=false }
})
function open(){ creating.value=true; query.value=''; owner.value=''; waive.value=false; minimum.value=''; formError.value=''; void candidates() }
function create(){ void save(async()=>{
  const result=await panel<Tenant>('/admin/tenants','POST',{user:owner.value,waive:waive.value,minimum:minimum.value,rates:rates.value})
  creating.value=false
  await router.push({path:'/admin/resellers/detail',query:{id:result.id}})
}) }
</script>
