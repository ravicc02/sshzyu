<template>
  <template v-if="tenant">
    <header class="rp-page-head"><h1>财务</h1></header>
    <section class="rp-split rp-split-even rp-finance-lead">
      <div>
        <p class="rp-amount-label">分销余额</p><p class="rp-amount">{{ money(tenant.distribution) }}</p>
        <div class="rp-actions mt-4">
          <button class="rp-button rp-primary" type="button" :disabled="!eligible" @click="start('transfer')">划转至主余额</button>
          <button class="rp-button" type="button" :disabled="!eligible" @click="start('withdraw')">申请提现</button>
        </div>
        <p class="rp-hint mt-2">分销余额须大于 100 才可划转或提现。<template v-if="tenant.pending">处理中 {{ money(tenant.pending) }} 已暂扣。</template></p>
      </div>
      <div><p class="rp-amount-label">客户未消耗预付</p><p class="rp-secondary-amount">{{ money(tenant.prepaid) }}</p>
        <p class="rp-hint">仅在客户消耗时确认分销差价。</p>
        <RouterLink class="rp-link mt-3" :to="recharge">充值主余额</RouterLink>
      </div>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><h2>消耗与差价记录</h2><button v-if="usage.length" type="button" class="rp-link" @click="downloadUsage">导出消耗</button></div>
      <div class="rp-row-form rp-filters" aria-label="筛选消耗与兑换记录">
        <label class="rp-field">开始日期<input v-model="from" type="date" /></label>
        <label class="rp-field">结束日期<input v-model="to" type="date" :min="from || undefined" /></label>
        <label class="rp-field">客户邮箱<input v-model.trim="email" type="search" /></label>
        <button v-if="filtered" type="button" class="rp-link" @click="reset">清空筛选</button>
      </div>
      <SettlementTable :rows="usage" :empty="filtered ? '未找到匹配的消耗记录，请清空筛选。' : undefined" />
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><h2>客户兑换记录</h2><button v-if="redemptions.length" type="button" class="rp-link" @click="downloadRedemptions">导出兑换</button></div>
      <ResellerTable :rows="redemptions" :columns="redemptionColumns" label="客户兑换记录" :row-key="r=>r.id" :empty="filtered ? '未找到匹配的兑换记录，请清空筛选。' : '还没有客户兑换，请从库存导出本站兑换码。'" />
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><h2>开通、划转与提现</h2></div>
      <ResellerTable :rows="tenant.funds" :columns="fundColumns" :row-key="r=>r.id" label="资金流水" empty="尚无资金流水。">
        <template #cell-status="{ row }">{{ states[row.status] }}<span v-if="row.remark" class="rp-hint block">{{ row.remark }}</span></template>
      </ResellerTable>
    </section>
    <div id="inventory" class="rp-anchor"><InventoryTable :tenant="tenant" /></div>
    <BaseDialog :show="!!action" :title="action==='transfer'?'划转至主余额':'申请提现'" @close="close">
      <form id="rp-funds" class="rp-dialog rp-form" @submit.prevent="submit">
        <div>可用分销余额 {{ money(tenant.distribution) }}</div>
        <label class="rp-field">金额<input v-model="amount" type="number" min="0.00000001" step="0.00000001" :max="tenant.distribution" inputmode="decimal" required /></label>
        <label v-if="action==='withdraw'" class="rp-field">收款方式及账号<textarea v-model.trim="method" maxlength="300" rows="3" required></textarea></label>
        <p class="rp-hint">{{ action === 'withdraw' ? '提交后暂扣申请金额。管理员确认付款后结单，驳回会原额退回分销余额。' : '确认后立即转入主余额，无法撤销。' }}</p>
        <p v-if="error" class="rp-error" role="alert">{{ error }}</p>
      </form>
      <template #footer><div class="rp-actions justify-end"><button class="rp-button" :disabled="busy" @click="close">取消</button><button class="rp-button rp-primary" type="submit" form="rp-funds" :disabled="!eligible || busy">{{ action==='transfer'?'确认划转':'提交工单' }}</button></div></template>
    </BaseDialog>
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import { useReseller, type Redemption, type Fund } from '@/composables/useReseller'
import { csv, matchesDate, money, time } from './format'
import { useAction } from './useAction'
import SettlementTable from './SettlementTable.vue'
import InventoryTable from './InventoryTable.vue'
import ResellerTable from './ResellerTable.vue'
const { tenant, recharge, change } = useReseller()
const app = useAppStore()
const { busy, error, run } = useAction()
const eligible = computed(() => !!tenant.value && tenant.value.distribution > 100 && tenant.value.manualStatus !== 'sealed')
const action = ref<'transfer'|'withdraw'|''>(''), method = ref(''), amount = ref<number|''>(''), operation = ref('')
const from = ref(''), to = ref(''), email = ref('')
const filtered = computed(() => !!(from.value||to.value||email.value))
const matches = (r: {time:string;customer:string}) => matchesDate(r.time,from.value,to.value) && r.customer.toLowerCase().includes(email.value.toLowerCase())
const usage = computed(() => tenant.value?.usage.filter(matches) || [])
const redemptions = computed(() => tenant.value?.redemptions.filter(matches) || [])
const redemptionColumns = [{key:'time',label:'兑换时间',format:(r:Redemption)=>time(r.time)},{key:'customer',label:'客户'},{key:'code',label:'兑换码尾号'},{key:'value',label:'预付入账',numeric:true,format:(r:Redemption)=>money(r.value)}]
const actions = { open:'一次性解锁费',transfer:'划转至主余额',withdraw:'提现工单' }
const states = { completed:'已完成',pending:'待处理',paid:'已付款',rejected:'已驳回并退回' }
const fundColumns = [{ key:'time',label:'发起时间',format:(r:Fund)=>time(r.time) },{key:'action',label:'类型',format:(r:Fund)=>actions[r.action]},{key:'amount',label:'金额',numeric:true,format:(r:Fund)=>money(r.amount)},{key:'status',label:'处理状态'}]
function reset() { from.value='';to.value='';email.value='' }
function start(kind:'withdraw'|'transfer') {
  if (!eligible.value) return
  operation.value=crypto.randomUUID();action.value=kind;amount.value='';method.value='';error.value=''
}
function close() { if (!busy.value) action.value='' }
function submit() {
  if (!eligible.value || !action.value || amount.value==='' || (action.value==='withdraw' && !method.value)) return
  void run(async()=>{
    await change('/funds','POST',{action:action.value,amount:String(amount.value),method:method.value,operation:operation.value})
    app.showSuccess(action.value==='transfer' ? '已转入主余额。' : '提现工单已提交。')
    action.value='';method.value=''
  })
}
function downloadUsage() {
  csv('消耗与差价',['结算时间','客户','模型','官方价','拿货倍率','零售倍率','零售扣费','拿货成本','确认差价','请求编号'],usage.value.map(r=>[time(r.time),r.customer,r.model,r.official,r.take,r.retail,r.debit,r.cost,r.margin,r.request]))
}
function downloadRedemptions() {
  csv('客户兑换记录',redemptionColumns.map(c=>c.label),redemptions.value.map(r=>[time(r.time),r.customer,r.code,r.value]))
}
</script>
