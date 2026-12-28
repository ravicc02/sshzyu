<template>
  <header class="rp-page-head">
    <div><h1>代理列表</h1><p class="rp-context">{{ rows.length }} 家店铺 · {{ rows.filter(t=>t.status==='active').length }} 家正常服务</p></div>
    <button class="rp-button rp-primary" type="button" @click="open">开通代理</button>
  </header>
  <div class="rp-row-form rp-filters">
    <label class="rp-field">查找代理<input v-model.trim="search" type="search" placeholder="名称、邮箱或域名" /></label>
    <label class="rp-field">状态<select v-model="state"><option value="">全部状态</option><option v-for="(label,key) in statusLabel" :key="key" :value="key">{{ label }}</option></select></label>
    <label class="rp-field">待处理<select v-model="risk"><option value="">全部</option><option value="balance">主余额低于 50</option><option value="inventory">库存不足</option><option value="withdraw">待处理提现</option></select></label>
    <button v-if="search || state || risk" class="rp-link" type="button" @click="reset">清空筛选</button>
  </div>
  <p v-if="error" role="alert" class="rp-error">{{ error }} <button type="button" class="rp-link" @click="load">重试</button></p>
  <ResellerTable :rows="shown" :columns="columns" :row-key="r=>r.id" label="代理列表" :empty="busy ? '正在读取代理…' : rows.length ? '没有符合条件的代理。' : '还没有代理。请选择已有账号开通。'">
    <template #cell-name="{row}">
      <RouterLink class="rp-link" :to="{path:'/admin/resellers/detail',query:{id:row.id}}">{{ row.name }}</RouterLink>
      <p class="rp-hint">{{ row.email }}</p><p class="rp-hint">{{ row.domain || '未绑定域名' }}</p>
    </template>
    <template #cell-status="{row}"><span class="rp-status" :class="row.status==='active'?'rp-ok':'rp-danger'">{{ statusLabel[row.status] }}</span><span v-if="low(row)" class="rp-hint block">低于预存</span></template>
    <template #cell-balance="{row}"><span :class="{'rp-danger':low(row)}">{{ money(row.balance) }}</span></template>
    <template #cell-distribution="{row}">{{ money(row.distribution) }}<RouterLink v-if="row.pending" class="rp-link block" :to="{path:'/admin/resellers/detail',query:{id:row.id},hash:'#tickets'}">待提现 {{ money(row.pending) }}</RouterLink></template>
    <template #cell-stock="{row}"><span :class="{'rp-warn':row.lowStock}">{{ row.lowStock ? row.lowStock+' 种面额不足' : '充足' }}</span></template>
    <template #empty><button v-if="!busy" class="rp-link" @click="rows.length ? reset() : open()">{{ rows.length ? '清空筛选' : '开通代理' }}</button></template>
  </ResellerTable>
  <BaseDialog :show="creating" title="为主站账号开通代理" @close="close">
    <form id="rp-open" class="rp-dialog rp-form" @submit.prevent="create">
      <label class="rp-field">查找主站账号<input v-model.trim="query" type="search" placeholder="姓名或邮箱" @input="queueSearch" /></label>
      <label class="rp-field">开通账号<select v-model="owner" required><option value="">选择账号</option><option v-for="u in choices" :key="u.id" :value="u.id">{{ u.name }} · {{ money(u.balance) }}</option></select></label>
      <p v-if="!choices.length && !searching" class="rp-hint">暂无匹配的未开通账号，请更换关键词。</p>
      <p v-if="selected" class="rp-wrap">{{ selected.email }}</p>
      <p>从该账号扣除 50 解锁费，另需预存 50。开通后自动发放 500 张兑换码，分组默认按拿货倍率销售。</p>
      <p v-if="selected && selected.balance < 100" role="alert" class="rp-error">账号主余额不足 100，请先充值。</p>
      <p v-if="formError" role="alert" class="rp-error">{{ formError }}</p>
    </form>
    <template #footer><div class="rp-actions justify-end"><button type="button" class="rp-button" @click="close">取消</button><button class="rp-button rp-primary" form="rp-open" :disabled="!selected || searching || saving || selected.balance < 100">确认扣费并开通</button></div></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { panel, type Summary, type Tenant } from '@/composables/useReseller'
import { low, money, statusLabel } from './format'
import ResellerTable from './ResellerTable.vue'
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
const load=()=>run(async()=>{rows.value=await panel<Summary[]>('/admin/tenants')})
onMounted(load)
const creating=ref(false),searching=ref(false),query=ref(''),owner=ref<number|''>('')
const choices=ref<Candidate[]>([])
const selected=computed(()=>choices.value.find(u=>u.id===owner.value))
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
function open(){clearTimeout(timer);creating.value=true;query.value='';owner.value='';formError.value='';void candidates()}
function create(){
  if(!selected.value || selected.value.balance<100) return
  void save(async()=>{
    const t=await panel<Tenant>('/admin/tenants','POST',{user:owner.value})
    creating.value=false
    await router.push({path:'/admin/resellers/detail',query:{id:t.id}})
  })
}
</script>
