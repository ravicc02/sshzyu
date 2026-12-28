<template>
  <div class="rp-section-head">
    <label class="rp-field">查看代理<select v-model="selected" @change="switchTenant"><option v-for="r in choices" :key="r.id" :value="r.id">{{ r.name }} · {{ r.email }}</option></select></label>
    <div v-if="row" class="rp-actions"><RouterLink class="rp-button" :to="{path:'/admin/resellers/codes',query:{id:row.id}}">给该代理发码</RouterLink><AdminStatus :row="row" @changed="setTenant" /></div>
  </div>
  <p v-if="error" role="alert" class="rp-error">{{ error }} <button type="button" class="rp-link" @click="load">重试</button></p>
  <p v-if="!row && busy" class="rp-hint">正在读取租户…</p>
  <div v-else-if="!row && !error" class="rp-empty">暂无代理。<RouterLink class="rp-link" to="/admin/resellers">前往代理列表开通</RouterLink></div>
  <template v-if="row">
    <section class="rp-panel rp-soft">
      <div class="rp-section-head"><div><p class="rp-kicker">{{ row.id }} / {{ statusLabel[row.status] }}</p><h2 class="rp-wrap">{{ row.brandName }}</h2></div><p class="rp-hint">开通于 {{ time(row.opened) }}</p></div>
      <dl class="rp-facts rp-pairs">
        <div><dt>账号</dt><dd>{{ row.email }}</dd></div>
        <div><dt>域名</dt><dd>{{ row.domain || '待绑定' }}</dd></div>
        <div><dt>证书状态</dt><dd>{{ certificate }}</dd></div>
        <div><dt>开通方式</dt><dd>{{ row.method }} · {{ money(row.fee) }}</dd></div>
        <div><dt>最低主余额</dt><dd>{{ row.minimum === null ? '未设定' : money(row.minimum) }}</dd></div>
        <div><dt>今日官方价用量</dt><dd>{{ money(row.todayUsage,6) }}</dd></div>
      </dl>
    </section>
    <dl class="rp-grid rp-section rp-band" style="--rp-columns:4">
      <div class="rp-metric"><dt>主余额</dt><dd :class="{'rp-danger':low(row)}">{{ money(row.balance) }}</dd><p class="rp-hint">今日扣费 {{ money(row.todayDebit,6) }}</p></div>
      <div class="rp-metric"><dt>分销余额累计</dt><dd>{{ money(row.distribution) }}</dd><p class="rp-hint">累计 {{ row.sales.length }} 次客户兑换</p></div>
      <div class="rp-metric"><dt>覆盖率</dt><dd :class="{'rp-danger':atRisk(row)}">{{ coverage(row) }}</dd><p class="rp-hint">按已发生用量的倍率估算</p></div>
      <div class="rp-metric"><dt>客户数</dt><dd>{{ row.customers }}</dd><p class="rp-hint">今日新增 {{ row.added }}</p></div>
    </dl>
    <form class="rp-section" @submit.prevent="saveRates">
      <div class="rp-section-head"><div><p class="rp-kicker">ACCOUNT RATES</p><h3>账号分组倍率对照</h3><p class="rp-hint">本地修改只更新模拟账号倍率，影响后续调用。变更记录同步给代理。</p></div>
        <button v-if="row.groups.length" type="submit" class="rp-button rp-primary" :disabled="busy || !dirty">保存账号倍率</button>
      </div>
      <ResellerTable label="分组倍率对照" :rows="row.groups" :columns="groupCols" empty="暂无可售分组。">
        <template #cell-take="{row:g}"><input v-model="draft[g.id]" class="rp-rate" :aria-label="g.name + '账号倍率'" type="number" min="0" step="any" required /></template>
      </ResellerTable>
      <div v-if="row.changes.length" class="rp-section"><h3>倍率变更记录</h3><ResellerTable label="倍率变更记录" :rows="row.changes" :columns="historyCols" /></div>
    </form>
    <section class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">CUSTOMERS</p><h3>客户与余额</h3></div>
        <label class="rp-field">代查客户<input v-model.trim="customer" type="search" placeholder="客户邮箱" /></label>
      </div>
      <ResellerTable :rows="clients" :columns="clientCols" label="客户列表" empty="暂无符合条件的客户。">
        <template #actions="{row:u}"><a href="#debits" class="rp-link" @click="customer = u.email">查看用量</a></template>
      </ResellerTable>
    </section>
    <section id="debits" class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">USAGE</p><h3>主余额扣费流水</h3></div>
        <button v-if="customer" type="button" class="rp-link" @click="customer=''">查看全部客户</button>
      </div>
      <ResellerTable :rows="usage" :columns="usageCols" label="主余额扣费流水" />
    </section>
    <div class="rp-section rp-split">
      <section><div class="rp-section-head"><h3>兑换码库存与核销</h3><RouterLink class="rp-link" :to="{path:'/admin/resellers/codes',query:{id:row.id}}">查看明细</RouterLink></div>
        <ResellerTable :rows="stockByFace(row.codes)" :columns="stockCols" label="分面值库存与核销" />
      </section>
      <section><div class="rp-section-head"><h3>主余额充值</h3></div><ResellerTable :rows="row.credits" :columns="creditCols" label="主余额充值记录" /></section>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { panel, type Summary, type Tenant, type Price, type Debit } from '@/composables/useResellerMock'
import { atRisk, coverage, date, dnsLabel, low, money, statusLabel, stockByFace, time } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import { useAction } from './useAction'

const route=useRoute(), router=useRouter(), app=useAppStore()
const {busy,error,run}=useAction()
const choices=ref<Summary[]>([]), selected=ref(''), row=ref<Tenant>()
const draft=ref<Record<number,number>>({}), customer=ref('')
const certificate=computed(()=>{
  const d=row.value?.domains.find(d=>d.status==='active')||row.value?.domains[0]
  return d ? dnsLabel[d.status]+(d.expires?' · '+date(d.expires)+' 到期':'') : '待绑定'
})
const dirty=computed(()=>row.value?.groups.some(g=>g.take!==draft.value[g.id]))
const matches=(email:string)=>email.toLowerCase().includes(customer.value.toLowerCase())
const clients=computed(()=>row.value?.clients.filter(c=>matches(c.email))||[])
const usage=computed(()=>row.value?.usage.filter(u=>matches(u.customer))||[])
function setTenant(t:Tenant){ row.value=t; draft.value=Object.fromEntries(t.groups.map(g=>[g.id,g.take])) }
async function loadTenant(){
  row.value=undefined; customer.value=''
  if(selected.value) setTenant(await panel<Tenant>('/admin/tenants/'+encodeURIComponent(selected.value)))
}
const load=()=>run(async()=>{
  choices.value=await panel<Summary[]>('/admin/tenants')
  selected.value=choices.value.find(t=>t.id===route.query.id)?.id||choices.value[0]?.id||''
  await loadTenant()
})
function switchTenant(){ void router.replace({query:{id:selected.value}}); void run(loadTenant) }
function saveRates(){ void run(async()=>{
  const changed=await panel<Tenant>('/admin/rates','POST',{tenant:row.value?.id,rates:draft.value})
  setTenant(changed); app.showSuccess('账号倍率已更新，代理可在定价页查看记录。')
}) }
onMounted(load)
const groupCols=[{key:'name',label:'分组'},{key:'take',label:'账号倍率（拿货）'},{key:'retail',label:'代理零售倍率',format:(g:Price)=>g.retail+'×'}]
const historyCols=[{key:'time',label:'变更时间',format:(r:{time:string})=>time(r.time)},{key:'group',label:'分组'},{key:'before',label:'原倍率'},{key:'after',label:'新倍率'}]
const clientCols=[{key:'email',label:'邮箱'},{key:'joined',label:'注册时间',format:(u:{joined:string})=>time(u.joined)},{key:'balance',label:'客户余额',format:(u:{balance:number})=>money(u.balance,6)}]
const usageCols=[{key:'time',label:'时间',format:(u:Debit)=>time(u.time)},{key:'customer',label:'客户'},{key:'model',label:'模型'},
  {key:'official',label:'官方价用量',format:(u:Debit)=>money(u.official,6)},{key:'take',label:'账号倍率',format:(u:Debit)=>u.take+'×'},
  {key:'debit',label:'主余额扣费',format:(u:Debit)=>money(u.debit,6)}]
const stockCols=[{key:'face',label:'面值',format:(r:{face:number})=>money(r.face)},{key:'stock',label:'未售'},{key:'sold',label:'已售未兑'},{key:'redeemed',label:'已兑'},{key:'void',label:'作废'}]
const creditCols=[{key:'time',label:'时间',format:(r:{time:string})=>time(r.time)},{key:'value',label:'金额',format:(r:{value:number})=>money(r.value)}]
</script>
<style scoped>
.rp-pairs { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); column-gap:30px; }
.rp-rate { width:min(100%, 116px); }
#debits { scroll-margin-top:100px; }
@media(max-width:680px) { .rp-pairs { grid-template-columns:1fr; } .rp-section-head>.rp-field { width:100%; } }
</style>
