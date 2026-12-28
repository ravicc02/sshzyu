<template>
  <header class="rp-page-head">
    <div><h1>代理详情</h1><p v-if="row" class="rp-context rp-wrap">{{ row.brandName }} · {{ row.name }} · {{ row.id }}</p></div>
    <label v-if="choices.length" class="rp-field">切换代理<select v-model="selected" :disabled="busy" @change="switchTenant"><option v-for="r in choices" :key="r.id" :value="r.id">{{ r.name }} · {{ r.id }}</option></select></label>
  </header>
  <p v-if="error" role="alert" class="rp-error">{{ error }} <button type="button" class="rp-link" @click="load">重新读取</button></p>
  <p v-if="!row && busy" class="rp-hint">正在读取租户…</p>
  <div v-else-if="!row && !error" class="rp-empty">暂无代理。<RouterLink class="rp-link" to="/admin/resellers">前往代理列表开通</RouterLink></div>
  <template v-if="row">
    <div class="rp-split rp-split-even">
      <section>
        <div class="rp-section-head"><h2>服务状态</h2><span class="rp-status" :class="row.status === 'active' ? 'rp-ok' : 'rp-warn'">{{ statusLabel[row.status] }}</span></div>
        <dl class="rp-facts">
          <div><dt>账号</dt><dd>{{ row.email }}</dd></div>
          <div><dt>域名</dt><dd>{{ row.domain || '待绑定' }}</dd></div>
          <div><dt>证书</dt><dd>{{ certificate }}</dd></div>
          <div><dt>开通</dt><dd>{{ time(row.opened) }}<span class="rp-hint block">{{ row.method }} · {{ money(row.fee) }}</span></dd></div>
        </dl>
        <AdminStatus :row="row" @changed="setTenant" />
      </section>
      <section>
        <div class="rp-section-head"><h2>资金与用量</h2><RouterLink v-if="row.status !== 'sealed'" class="rp-link" :to="{path:'/admin/resellers/codes',query:{id:row.id}}">给该代理发码</RouterLink></div>
        <dl class="rp-facts">
          <div><dt>主余额</dt><dd :class="{ 'rp-danger': low(row) }">{{ money(row.balance) }}<span class="rp-hint block">可扣 {{ money(row.spendable) }}</span></dd></div>
          <div><dt>分销余额</dt><dd>{{ money(row.distribution, 6) }}</dd></div>
          <div><dt>客户未消耗预付</dt><dd>{{ money(row.prepaid, 6) }}</dd></div>
          <div><dt>覆盖率估算</dt><dd :class="{ 'rp-danger': atRisk(row) }">{{ coverage(row) }}</dd></div>
          <div><dt>今日官方价用量</dt><dd>{{ money(row.todayUsage, 6) }}<span class="rp-hint block">主余额扣费 {{ money(row.todayDebit, 6) }}</span></dd></div>
        </dl>
      </section>
    </div>
    <form class="rp-section rp-limit" @submit.prevent="saveMinimum">
      <div><h2>最低主余额</h2><p class="rp-hint mt-2">达到门槛后自动停服。单次调用不得使余额低于门槛。</p></div>
      <label class="rp-field">保留金额<input v-model="minimum" type="number" min="0" step="0.000001" required /></label>
      <button class="rp-button" type="submit" :disabled="busy || minimum === row.minimum">保存门槛</button>
      <p v-if="minimum !== '' && Number(minimum) >= row.balance" class="rp-warn rp-limit-warning">该金额将暂停子站调用，充值超过门槛后恢复。</p>
    </form>
    <form class="rp-section" @submit.prevent="saveRates">
      <div class="rp-section-head"><div><h2>账号分组倍率</h2><p class="rp-hint">{{ site.mode === 'main' ? '保存后会写入本地 Sub 账号。' : '保存后更新演示账号。' }}拿货倍率高于零售价时，该组暂停销售。</p></div>
        <button v-if="row.groups.length" type="submit" class="rp-button rp-primary" :disabled="busy || !dirty">保存账号倍率</button>
      </div>
      <ResellerTable label="账号分组倍率对照" :rows="row.groups" :columns="groupCols" empty="暂无可售分组。请先为该账号配置分组。">
        <template #cell-take="{row:g}"><input v-model="draft[g.id]" class="rp-rate" :aria-label="g.name + '账号倍率'" type="number" min="0.000001" step="any" required /><span v-if="Number(draft[g.id]) > g.retail" class="rp-warn block">高于零售价</span></template>
      </ResellerTable>
      <div v-if="row.changes.length" class="rp-section"><h3>倍率变更记录</h3><ResellerTable label="倍率变更记录" :rows="row.changes" :columns="historyCols" /></div>
    </form>
    <section class="rp-section">
      <div class="rp-section-head"><h2>客户与余额（{{ row.customers }}）</h2>
        <label class="rp-field">代查客户<input v-model.trim="customer" type="search" placeholder="客户邮箱" /></label>
      </div>
      <ResellerTable :rows="clients" :columns="clientCols" label="客户列表" :empty="customer ? '未找到客户，请更换邮箱或清空搜索。' : '暂无客户。请先为该代理绑定域名并开放注册。'">
        <template #actions="{row:u}"><a href="#debits" class="rp-link" @click="customer = u.email">查看用量</a></template>
      </ResellerTable>
    </section>
    <section id="debits" class="rp-section">
      <div class="rp-section-head"><h2>主余额扣费流水</h2>
        <button v-if="customer" type="button" class="rp-link" @click="customer=''">查看全部客户</button>
      </div>
      <ResellerTable :rows="usage" :columns="usageCols" label="主余额扣费流水" empty="暂无扣费流水。客户开始调用后会在这里显示。" />
    </section>
    <div class="rp-section rp-split">
      <section><div class="rp-section-head"><h3>兑换码库存与核销</h3><RouterLink class="rp-link" :to="{path:'/admin/resellers/codes',query:{id:row.id}}">查看明细</RouterLink></div>
        <ResellerTable :rows="stockByFace(row.codes)" :columns="stockCols" label="分面值库存与核销" empty="暂无兑换码。可在发码页生成。" />
      </section>
      <section><div class="rp-section-head"><h3>主余额充值</h3></div><ResellerTable :rows="row.credits" :columns="creditCols" label="主余额充值记录" empty="暂无充值。代理可在主站充值。" /></section>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { panel, site, type Summary, type Tenant, type Price, type Debit } from '@/composables/useResellerMock'
import { atRisk, coverage, date, dnsLabel, low, money, rate, statusLabel, stockByFace, time } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import { useAction } from './useAction'

const route=useRoute(), router=useRouter(), app=useAppStore()
const {busy,error,run}=useAction()
const choices=ref<Summary[]>([]), selected=ref(''), row=ref<Tenant>()
const draft=ref<Record<number,number>>({}), customer=ref('')
const minimum=ref<number|string>(0)
const certificate=computed(()=>{
  const d=row.value?.domains.find(d=>d.status==='active')||row.value?.domains[0]
  return d ? dnsLabel[d.status]+(d.expires?' · '+date(d.expires)+' 到期':'') : '待绑定'
})
const dirty=computed(()=>row.value?.groups.some(g=>g.take!==draft.value[g.id]))
const matches=(email:string)=>email.toLowerCase().includes(customer.value.toLowerCase())
const clients=computed(()=>row.value?.clients.filter(c=>matches(c.email))||[])
const usage=computed(()=>row.value?.usage.filter(u=>matches(u.customer))||[])
function setTenant(t:Tenant){ row.value=t; minimum.value=t.minimum; draft.value=Object.fromEntries(t.groups.map(g=>[g.id,g.take])) }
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
function saveMinimum(){ void run(async()=>{
  if (!row.value) return
  const changed = await panel<Tenant>('/admin/minimum', 'POST', {tenant: row.value.id, minimum: minimum.value})
  row.value = changed; minimum.value = changed.minimum
  app.showSuccess('最低主余额已更新。')
}) }
function saveRates(){ void run(async()=>{
  const changed=await panel<Tenant>('/admin/rates','POST',{tenant:row.value?.id,rates:Object.fromEntries((row.value?.groups || []).filter(g=>g.take!==draft.value[g.id]).map(g=>[g.id,draft.value[g.id]]))})
  setTenant(changed); app.showSuccess('账号倍率已更新。')
}) }
onMounted(load)
const groupCols=[{key:'name',label:'分组'},{key:'take',label:'账号倍率（拿货）'},{key:'retail',label:'代理零售倍率',format:(g:Price)=>rate(g.retail)}]
const historyCols=[{key:'time',label:'变更时间',format:(r:{time:string})=>time(r.time)},{key:'group',label:'分组'},{key:'before',label:'原倍率'},{key:'after',label:'新倍率'}]
const clientCols=[{key:'email',label:'邮箱'},{key:'joined',label:'注册时间',format:(u:{joined:string})=>time(u.joined)},{key:'balance',label:'客户余额',format:(u:{balance:number})=>money(u.balance,6)}]
const usageCols=[{key:'time',label:'时间',format:(u:Debit)=>time(u.time)},{key:'customer',label:'客户'},{key:'model',label:'模型'},
  {key:'official',label:'官方价用量',format:(u:Debit)=>money(u.official,6)},{key:'take',label:'账号倍率',format:(u:Debit)=>rate(u.take)},
  {key:'debit',label:'主余额扣费',format:(u:Debit)=>money(u.debit,6)}]
const stockCols=[{key:'face',label:'面值',format:(r:{face:number})=>money(r.face)},{key:'stock',label:'未售'},{key:'sold',label:'已售未兑'},{key:'redeemed',label:'已兑'},{key:'void',label:'作废'}]
const creditCols=[{key:'time',label:'时间',format:(r:{time:string})=>time(r.time)},{key:'value',label:'金额',format:(r:{value:number})=>money(r.value)}]
</script>
<style scoped>
.rp-limit { border-block: 1px solid var(--rp-line); padding-block: 20px; display: grid; grid-template-columns: minmax(0,1fr) 155px auto; gap: 12px; align-items: end; }
.rp-limit-warning { grid-column: 1 / -1; }
.rp-rate { width:min(100%, 116px); }
#debits { scroll-margin-top:100px; }
@media(max-width:720px) { .rp-limit { grid-template-columns:minmax(0,1fr); } .rp-section-head>.rp-field { width:100%; } }
</style>
