<template>
  <header class="rp-page-head">
    <div><h1>代理详情</h1><p v-if="row" class="rp-context">{{ row.brandName }} · 租户 {{ row.id }}</p></div>
    <label v-if="choices.length" class="rp-field">切换代理<select v-model="selected" :disabled="busy" @change="switchTenant"><option v-for="r in choices" :key="r.id" :value="r.id">{{ r.name }} · {{ r.id }}</option></select></label>
  </header>
  <p v-if="error" role="alert" class="rp-error">{{ error }} <button type="button" class="rp-link" @click="load">重试</button></p>
  <p v-else-if="!row && busy" class="rp-hint">正在读取代理…</p>
  <div v-else-if="!row" class="rp-empty">暂无代理。<RouterLink class="rp-link" to="/admin/resellers">前往代理列表开通</RouterLink></div>
  <template v-if="row">
    <section>
      <div class="rp-section-head"><h2>基本信息</h2><AdminStatus :row="row" @changed="setTenant" /></div>
      <dl class="rp-facts rp-pairs">
        <div><dt>主站账号</dt><dd>{{ row.name }}<span class="rp-hint block">{{ row.email }}</span></dd></div>
        <div><dt>服务状态</dt><dd :class="row.status==='active'?'rp-ok':'rp-danger'">{{ statusLabel[row.status] }}</dd></div>
        <div><dt>开通时间</dt><dd>{{ time(row.opened) }}<span class="rp-hint block">{{ row.method }} · 解锁费 {{ money(row.fee) }}</span></dd></div>
        <div><dt>域名与证书</dt><dd><template v-if="row.domains.length"><p v-for="d in row.domains" :key="d.host">{{ d.host }}<span class="rp-hint block">{{ dnsLabel[d.status] }} {{ d.expires ? '· '+date(d.expires)+' 到期' : '' }}</span></p></template><template v-else>待绑定</template></dd></div>
      </dl>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><h2>余额与分销</h2></div>
      <dl class="rp-grid rp-band">
        <div class="rp-metric"><dt>主余额</dt><dd :class="{ 'rp-danger': low(row) }">{{ money(row.balance) }}</dd><p class="rp-hint">今日零售扣费 {{ money(row.todayDebit) }}</p></div>
        <div class="rp-metric"><dt>分销余额</dt><dd>{{ money(row.distribution) }}</dd><p class="rp-hint">待提现 {{ money(row.pending) }}</p></div>
        <div class="rp-metric"><dt>客户未消耗预付</dt><dd>{{ money(row.prepaid) }}</dd><p class="rp-hint">{{ row.customers }} 位客户</p></div>
      </dl>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><div><h2>拿货倍率调整</h2><p class="rp-hint">保存会更新主站账号的分组倍率，并向该代理发送公告。</p></div></div>
      <RatesEditor :key="row.id" :groups="row.groups" wholesale @changed="updateRates" />
      <div class="rp-save-row"><button class="rp-button rp-primary" :disabled="busy || !valid || !Object.keys(rates).length" type="button" @click="saveRates">保存并通知代理</button></div>
      <div v-if="row.changes.length" class="mt-5"><h3 class="mb-3">变更记录</h3><ResellerTable label="变更记录" :rows="row.changes" :columns="historyCols" /></div>
    </section>
    <InventoryTable :tenant="row" admin />
    <section id="tickets" class="rp-section rp-anchor">
      <div class="rp-section-head"><h2>提现工单处理</h2></div>
      <ResellerTable :rows="withdrawals" :columns="withdrawColumns" :row-key="f=>f.id" label="提现工单" empty="暂无提现申请。代理提交后可在此处理。">
        <template #cell-status="{row:f}">{{ states[f.status] }}<span v-if="f.remark" class="rp-hint block">{{ f.remark }}</span></template>
        <template #actions="{row:f}"><button v-if="f.status==='pending'" class="rp-link" type="button" @click="inspect(f)">处理工单</button></template>
      </ResellerTable>
      <BaseDialog :show="!!pending" title="处理提现工单" @close="pending=undefined">
        <form v-if="pending" id="rp-ticket" class="rp-form rp-dialog" @submit.prevent="process">
          <p class="rp-wrap">{{ money(pending.amount) }} · {{ pending.method }}</p>
          <label class="rp-field">处理结果<select v-model="decision" required><option value="">请选择</option><option value="paid">已完成线下付款</option><option value="rejected">驳回并退回分销余额</option></select></label>
          <label class="rp-field">处理说明<textarea v-model.trim="remark" maxlength="300" rows="3" :required="decision==='rejected'"></textarea></label>
          <p class="rp-hint">确认后不能撤销。平台不会自动向收款账号付款。</p>
          <p v-if="ticketError" class="rp-error" role="alert">{{ ticketError }}</p>
        </form>
        <template #footer><div class="rp-actions justify-end"><button class="rp-button" :disabled="handling" @click="pending=undefined">取消</button><button form="rp-ticket" class="rp-button rp-primary" :disabled="handling || !decision">确认处理</button></div></template>
      </BaseDialog>
    </section>
    <CustomerDirectory :key="row.id" :customers="row.clients" :admin-tenant="row.id" />
    <section class="rp-section"><div class="rp-section-head"><h2>消耗与差价记录</h2></div><SettlementTable :rows="row.usage" /></section>
  </template>
</template>
<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { panel, type Summary, type Tenant, type Fund } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { date, dnsLabel, low, money, rate, statusLabel, time } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import RatesEditor from './RatesEditor.vue'
import InventoryTable from './InventoryTable.vue'
import SettlementTable from './SettlementTable.vue'
import CustomerDirectory from './CustomerDirectory.vue'
import { useAction } from './useAction'
const route=useRoute(), router=useRouter(), app=useAppStore()
const {busy,error,run}=useAction()
const {busy:handling,error:ticketError,run:handle}=useAction()
const choices=ref<Summary[]>([]), selected=ref(0), row=ref<Tenant>()
const valid=ref(true),rates=ref<Record<number,number>>({})
const pending=ref<Fund>(),decision=ref(''),remark=ref('')
const states={completed:'已完成',paid:'已付款',rejected:'已驳回',pending:'待处理'}
const withdrawals=computed(()=>row.value?.funds.filter(f=>f.action==='withdraw') || [])
const withdrawColumns=[{key:'id',label:'工单号'},{key:'time',label:'申请时间',format:(f:Fund)=>time(f.time)},{key:'amount',label:'金额',numeric:true,format:(f:Fund)=>money(f.amount)},{key:'method',label:'收款方式'},{key:'status',label:'状态'}]
const historyCols=[{key:'time',label:'变更时间',format:(r:{time:string})=>time(r.time)},{key:'group',label:'分组'},{key:'before',label:'原倍率',numeric:true,format:(r:{before:number})=>rate(r.before)},{key:'after',label:'新倍率',numeric:true,format:(r:{after:number})=>rate(r.after)}]
function setTenant(t:Tenant){row.value=t;rates.value={}}
async function loadTenant(){
  row.value=undefined;pending.value=undefined
  if(selected.value) setTenant(await panel<Tenant>('/admin/tenants/'+selected.value))
  if (route.hash==='#tickets') { await nextTick(); document.getElementById('tickets')?.scrollIntoView() }
}
const load=()=>run(async()=>{
  choices.value=await panel<Summary[]>('/admin/tenants')
  selected.value=choices.value.find(t=>t.id===Number(route.query.id))?.id || choices.value[0]?.id || 0
  await loadTenant()
})
function switchTenant(){ void router.replace({query:{id:selected.value}}); void run(loadTenant) }
function updateRates(changed: Record<number,number>,ok:boolean) {rates.value=changed;valid.value=ok}
function saveRates(){void run(async()=>{
  const changed=await panel<Tenant>('/admin/rates','POST',{tenant:selected.value,rates:rates.value})
  setTenant(changed);app.showSuccess('账号倍率已更新并发送公告。')
})}
function inspect(f:Fund){decision.value='';remark.value='';ticketError.value='';pending.value=f}
function process(){if(!pending.value || !decision.value)return; void handle(async()=>{
  const t=await panel<Tenant>('/admin/withdrawals','POST',{tenant:selected.value,id:pending.value?.id,status:decision.value,remark:remark.value})
  setTenant(t);pending.value=undefined;app.showSuccess('提现工单已处理。')
})}
onMounted(load)
</script>
