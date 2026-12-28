<template>
  <template v-if="tenant">
    <div class="rp-section-head"><p class="rp-lead">主余额用于跑量扣费，分销余额累计记录客户兑换面值。</p><a class="rp-button rp-primary" :href="recharge">充值主余额</a></div>
    <dl class="rp-grid rp-band">
      <div class="rp-metric"><dt>代理主余额</dt><dd>{{ money(tenant.balance) }}</dd><p class="rp-hint">按代理账号分组倍率扣费</p></div>
      <div class="rp-metric"><dt>分销余额累计</dt><dd>{{ money(tenant.distribution) }}</dd><p class="rp-hint">客户兑换累计 · 台账</p></div>
      <div class="rp-metric"><dt>一次性解锁费</dt><dd>{{ money(tenant.fee) }}</dd><p class="rp-hint">{{ tenant.method }} · 单列流水</p></div>
    </dl>
    <div class="rp-section rp-panel rp-soft rp-row-form" aria-label="筛选流水与兑换码">
      <label class="rp-field">开始日期<input v-model="from" type="date" /></label>
      <label class="rp-field">结束日期<input v-model="to" type="date" :min="from || undefined" /></label>
      <label class="rp-field">客户邮箱<input v-model.trim="customer" type="search" placeholder="查找客户" /></label>
      <label class="rp-field">兑换码状态<select v-model="state"><option value="">全部状态</option><option v-for="(text, key) in codeLabel" :key="key" :value="key">{{ text }}</option></select></label>
      <button type="button" class="rp-button" @click="reset">清空筛选</button>
    </div>
    <section class="rp-section" id="inventory">
      <div class="rp-section-head">
        <div><p class="rp-kicker">INVENTORY</p><h3>兑换码库存与核销</h3></div>
        <div class="rp-actions"><button class="rp-button" type="button" :disabled="!codes.length" @click="exportCodes(codes)">导出记录</button><button class="rp-button" type="button" :disabled="!tenant.codes.some(c => c.state === 'stock')" @click="exportCodes(tenant.codes, true)">导出未售兑换码</button></div>
      </div>
      <ResellerTable :rows="codes" :columns="codeColumns" :row-key="c => c.code" label="兑换码库存" :empty="hasFilter ? '没有符合筛选条件的兑换码。' : '暂无兑换码。请联系管理员发码。'">
        <template #cell-code="{row}"><code class="rp-mono">{{ row.code }}</code></template>
        <template #actions="{row}"><button v-if="row.state === 'stock'" class="rp-link" type="button" :disabled="busy" @click="sold(row.code)">标记已售</button></template>
      </ResellerTable>
      <p v-if="error" class="rp-error mt-2" role="alert">{{ error }}</p>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">WHOLESALE DEBITS</p><h3>主余额扣费流水</h3></div><button class="rp-button" :disabled="!usage.length" type="button" @click="exportDebits">导出扣费</button></div>
      <ResellerTable :rows="usage" :columns="debitColumns" label="主余额扣费流水" :row-key="r => r.id" />
    </section>
    <section class="rp-section rp-split">
      <div><div class="rp-section-head"><div><p class="rp-kicker">TOP-UPS</p><h3>主余额充值记录</h3></div><button class="rp-button" :disabled="!credits.length" type="button" @click="exportCredits">导出充值</button></div>
        <ResellerTable :rows="credits" :columns="creditColumns" label="主余额充值记录"><template #empty><a :href="recharge" class="rp-link">去充值</a></template></ResellerTable>
      </div>
      <div><div class="rp-section-head"><div><p class="rp-kicker">ACTIVATION</p><h3>一次性开通流水</h3></div><button class="rp-button" :disabled="!opening.length" type="button" @click="exportOpening">导出开通流水</button></div>
        <ResellerTable :rows="opening" :columns="creditColumns" label="解锁费流水" />
      </div>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">REDEMPTIONS</p><h3>分销记录</h3><p class="rp-hint">客户兑换面值及累计台账</p></div><button class="rp-button" type="button" :disabled="!sales.length" @click="exportSales">导出分销记录</button></div>
      <div v-if="sales.length" class="rp-panel rp-soft rp-plot">
        <div><p class="rp-hint">当前筛选 · 客户兑换面值</p><p class="rp-plot-total">{{ money(sum(sales, r => r.value)) }}</p></div>
        <svg viewBox="0 0 640 94" preserveAspectRatio="none" role="img" aria-label="筛选区间内分销余额累计曲线">
          <path d="M0 24H640M0 55H640M0 86H640" stroke="var(--rp-line)" fill="none" vector-effect="non-scaling-stroke" />
          <polyline :points="plot" stroke="var(--rp-accent)" stroke-width="2" fill="none" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
        </svg>
      </div>
      <ResellerTable :rows="sales" :columns="saleColumns" label="客户兑换记录" :row-key="r => r.code" />
    </section>
  </template>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useResellerMock, type Code, type Debit, type Sale } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { codeLabel, csv, exportCodes, matchesDate, money, sum, time } from './format'
import { useAction } from './useAction'

const { tenant, recharge, change } = useResellerMock()
const { busy, error, run } = useAction()
const from = ref(''), to = ref(''), customer = ref(''), state = ref('')
const hasFilter = computed(() => Boolean(from.value || to.value || customer.value || state.value))
const inRange = (v: string) => matchesDate(v, from.value, to.value)
const matches = (v: string) => v.toLowerCase().includes(customer.value.toLowerCase())
const usage = computed(() => (tenant.value?.usage || []).filter(r => inRange(r.time) && matches(r.customer)))
const credits = computed(() => (tenant.value?.credits || []).filter(r => inRange(r.time)))
const opening = computed(() => tenant.value && inRange(tenant.value.opened) ? [{time:tenant.value.opened, value:-tenant.value.fee,note:tenant.value.method}] : [])
const sales = computed(() => (tenant.value?.sales || []).filter(r => inRange(r.time) && matches(r.customer)))
const codes = computed(() => (tenant.value?.codes || []).filter(c => inRange(c.used || c.issued) && matches(c.customer) && (!state.value || c.state === state.value)))
const plot = computed(() => {
  const total = sum(sales.value, r => r.value)
  let value = 0
  return '0,86 ' + [...sales.value].reverse().map((r,i) => {
    value += r.value
    return ((i + 1) / sales.value.length * 640) + ',' + (86 - value / total * 75)
  }).join(' ')
})
const codeColumns = [
  {key:'batch',label:'发放批次'}, {key:'code',label:'兑换码'}, {key:'face',label:'面值',format:(c: Code) => money(c.face)},
  {key:'state',label:'状态',format:(c: Code) => codeLabel[c.state]}, {key:'customer',label:'兑换客户',format:(c: Code) => c.customer || '—'},
  {key:'used',label:'兑换时间',format:(c: Code) => time(c.used)}
]
const debitColumns = [
  {key:'time',label:'时间',format:(r: Debit) => time(r.time)}, {key:'customer',label:'客户'}, {key:'model',label:'模型'},
  {key:'official',label:'官方价用量',format:(r: Debit) => money(r.official,6)}, {key:'take',label:'账号倍率',format:(r: Debit) => r.take + '×'},
  {key:'debit',label:'扣费额',format:(r: Debit) => money(r.debit,6)}
]
const creditColumns = [{key:'time',label:'时间',format:(r:{time:string}) => time(r.time)}, {key:'note',label:'类型'}, {key:'value',label:'金额',format:(r:{value:number}) => money(r.value)}]
const saleColumns = [{key:'time',label:'兑换时间',format:(r: Sale) => time(r.time)}, {key:'customer',label:'客户'}, {key:'value',label:'兑换面值',format:(r: Sale) => money(r.value)}]
function reset() { from.value = ''; to.value = ''; customer.value = ''; state.value = '' }
const sold = (code: string) => run(() => change('/codes/sold','POST',{code}))
function exportDebits() { csv('主余额扣费流水', debitColumns.map(c => c.label), usage.value.map(r => [time(r.time),r.customer,r.model,r.official,r.take,r.debit])) }
function exportCredits() { csv('主余额充值记录',creditColumns.map(c => c.label),credits.value.map(r => [time(r.time),r.note,r.value])) }
function exportOpening() { csv('一次性开通流水',creditColumns.map(c => c.label),opening.value.map(r => [time(r.time),r.note,r.value])) }
function exportSales() { csv('分销记录',saleColumns.map(c => c.label),sales.value.map(r => [time(r.time),r.customer,r.value])) }
</script>

<style scoped>
.rp-plot { display: grid; grid-template-columns: minmax(150px,.32fr) minmax(0,1fr); align-items:center; gap:20px; margin-bottom:12px; }
.rp-plot svg { width:100%; min-width:0; height:94px; }
.rp-plot-total { font-size: 26px; font-variant-numeric:tabular-nums; letter-spacing:-.04em; font-weight:600; }
@media (max-width:680px) { .rp-plot { grid-template-columns:1fr; gap:8px; } }
</style>
