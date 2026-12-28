<template>
  <template v-if="tenant">
    <header class="rp-page-head">
      <div><h1>财务</h1><p class="rp-lead">客户兑换先计入预付，消耗后产生的差价才计入分销余额。</p></div>
      <a class="rp-button rp-primary" :href="recharge">充值主余额</a>
    </header>
    <dl class="rp-grid rp-band">
      <div class="rp-metric"><dt>分销余额</dt><dd>{{ money(tenant.distribution, 6) }}</dd><p class="rp-hint">累计已确认差价</p></div>
      <div class="rp-metric"><dt>客户未消耗预付</dt><dd>{{ money(tenant.prepaid, 6) }}</dd></div>
      <div class="rp-metric"><dt>主余额</dt><dd>{{ money(tenant.balance, 6) }}</dd><p class="rp-hint">可扣 {{ money(tenant.spendable, 6) }}</p></div>
    </dl>
    <div class="rp-section rp-row-form rp-filters" aria-label="筛选流水和兑换码">
      <label class="rp-field">开始日期<input v-model="from" type="date" /></label>
      <label class="rp-field">结束日期<input v-model="to" type="date" :min="from || undefined" /></label>
      <label class="rp-field">客户邮箱<input v-model.trim="customer" type="search" /></label>
      <button v-if="from || to || customer" type="button" class="rp-link" @click="reset">清空筛选</button>
    </div>
    <section class="rp-ledger-block">
      <div class="rp-section-head">
        <div><h2>消耗与差价</h2><p class="rp-hint">筛选期间确认 {{ money(sum(usage, r => r.margin), 6) }}</p></div>
        <button v-if="usage.length" class="rp-link" type="button" @click="exportUsage">导出消耗</button>
      </div>
      <ResellerTable :rows="usage" :columns="usageColumns" label="已结算消耗" :row-key="r => r.id"
        :empty="hasFilter ? '没有符合条件的消耗记录。' : '暂无已结算消耗。客户使用已兑余额后，差价会显示在这里。'">
        <template #cell-customer="{ row }"><span>{{ row.customer }}</span><span class="rp-hint block">{{ row.model }}</span></template>
        <template #cell-debit="{ row }"><span>{{ money(row.debit, 6) }}</span><span class="rp-hint block">{{ rate(row.take) }}</span></template>
      </ResellerTable>
    </section>
    <section class="rp-section">
      <div class="rp-section-head">
        <div><h2>客户兑换</h2><p class="rp-hint">筛选期间入账 {{ money(sum(redemptions, r => r.value)) }}</p></div>
        <button v-if="redemptions.length" class="rp-link" type="button" @click="exportRedemptions">导出兑换</button>
      </div>
      <ResellerTable :rows="redemptions" :columns="redemptionColumns" label="客户兑换记录" :row-key="r => r.code"
        :empty="hasFilter ? '没有符合条件的兑换记录。' : '暂无客户兑换。发售兑换码后，可在此查看客户的入账记录。'" />
    </section>
    <section id="inventory" class="rp-section rp-anchor">
      <div class="rp-section-head">
        <h2>兑换码库存</h2>
        <div class="rp-actions">
          <button v-if="codes.length" class="rp-link" type="button" @click="exportCodes(codes)">导出记录</button>
          <button v-if="tenant.codes.some(c => c.state === 'stock')" class="rp-link" type="button" @click="exportCodes(tenant.codes, true)">导出未售兑换码</button>
        </div>
      </div>
      <label class="rp-field rp-inventory-filter">兑换码状态<select v-model="state"><option value="">全部状态</option><option v-for="(text, key) in codeLabel" :key="key" :value="key">{{ text }}</option></select></label>
      <ResellerTable :rows="codes" :columns="codeColumns" :row-key="c => c.code" label="兑换码库存"
        :empty="hasFilter || state ? '没有符合条件的兑换码。' : '暂无兑换码。请联系管理员发码。'">
        <template #cell-code="{row}"><code class="rp-mono">{{ row.code }}</code><span class="rp-hint block">{{ row.batch }}</span></template>
        <template #actions="{row}"><button v-if="row.state === 'stock'" class="rp-link" type="button" :disabled="busy" @click="sold(row.code)">标记已售</button></template>
      </ResellerTable>
      <p v-if="error" class="rp-error mt-2" role="alert">{{ error }}</p>
    </section>
    <div class="rp-section rp-split rp-split-even">
      <section>
        <div class="rp-section-head"><h2>主余额充值</h2><button v-if="credits.length" class="rp-link" type="button" @click="exportCredits">导出充值</button></div>
        <ResellerTable :rows="credits" :columns="creditColumns" label="主余额充值记录"><template #empty><a :href="recharge" class="rp-link">去充值</a></template></ResellerTable>
      </section>
      <section>
        <div class="rp-section-head"><h2>一次性解锁费</h2><button v-if="opening.length" class="rp-link" type="button" @click="exportOpening">导出开通流水</button></div>
        <ResellerTable :rows="opening" :columns="creditColumns" label="解锁费流水" />
      </section>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useResellerMock, type Code, type Debit, type Redemption } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { codeLabel, csv, exportCodes, matchesDate, money, rate, sum, time } from './format'
import { useAction } from './useAction'

const { tenant, recharge, change } = useResellerMock()
const { busy, error, run } = useAction()
const from = ref(''), to = ref(''), customer = ref(''), state = ref('')
const hasFilter = computed(() => Boolean(from.value || to.value || customer.value))
const inRange = (v: string) => matchesDate(v, from.value, to.value)
const matches = (v: string) => v.toLowerCase().includes(customer.value.toLowerCase())
const usage = computed(() => (tenant.value?.usage || []).filter(r => inRange(r.time) && matches(r.customer)))
const credits = computed(() => (tenant.value?.credits || []).filter(r => inRange(r.time)))
const opening = computed(() => tenant.value && inRange(tenant.value.opened) ? [{ time: tenant.value.opened, value: -tenant.value.fee, note: tenant.value.method }] : [])
const redemptions = computed(() => (tenant.value?.redemptions || []).filter(r => inRange(r.time) && matches(r.customer)))
const codes = computed(() => (tenant.value?.codes || []).filter(c => inRange(c.used || c.issued) && matches(c.customer) && (!state.value || c.state === state.value)))
const usageColumns = [
  { key: 'time', label: '结算时间', format: (r: Debit) => time(r.time) }, { key: 'customer', label: '客户 / 模型' },
  { key: 'official', label: '官方价', numeric: true, format: (r: Debit) => money(r.official, 6) },
  { key: 'retailCost', label: '客户扣费', numeric: true, format: (r: Debit) => money(r.retailCost, 6) },
  { key: 'prepaidConsumed', label: '已耗预付', numeric: true, format: (r: Debit) => money(r.prepaidConsumed, 6) },
  { key: 'debit', label: '主余额扣费', numeric: true },
  { key: 'margin', label: '确认差价', numeric: true, format: (r: Debit) => money(r.margin, 6) }
]
const redemptionColumns = [
  { key: 'time', label: '兑换时间', format: (r: Redemption) => time(r.time) }, { key: 'customer', label: '客户' },
  { key: 'value', label: '预付入账', numeric: true, format: (r: Redemption) => money(r.value) }
]
const codeColumns = [
  { key: 'code', label: '兑换码 / 批次' }, { key: 'face', label: '面值', numeric: true, format: (c: Code) => money(c.face) },
  { key: 'state', label: '状态', format: (c: Code) => codeLabel[c.state] },
  { key: 'customer', label: '兑换客户', format: (c: Code) => c.customer || '—' },
  { key: 'used', label: '兑换时间', format: (c: Code) => time(c.used) }
]
const creditColumns = [{ key: 'time', label: '时间', format: (r: { time: string }) => time(r.time) }, { key: 'note', label: '类型' }, { key: 'value', label: '金额', numeric: true, format: (r: { value: number }) => money(r.value) }]
function reset() { from.value = ''; to.value = ''; customer.value = '' }
const sold = (code: string) => run(() => change('/codes/sold', 'POST', { code }))
function exportUsage() {
  csv('消耗与差价', ['结算时间', '客户', '模型', '官方价', '客户扣费', '已耗预付', '账号倍率', '主余额扣费', '确认差价'],
    usage.value.map(r => [time(r.time), r.customer, r.model, r.official, r.retailCost, r.prepaidConsumed, r.take, r.debit, r.margin]))
}
function exportRedemptions() { csv('客户兑换', ['兑换时间', '客户', '兑换码', '预付入账'], redemptions.value.map(r => [time(r.time), r.customer, r.code, r.value])) }
function exportCredits() { csv('主余额充值记录', creditColumns.map(c => c.label), credits.value.map(r => [time(r.time), r.note, r.value])) }
function exportOpening() { csv('一次性解锁费', creditColumns.map(c => c.label), opening.value.map(r => [time(r.time), r.note, r.value])) }
</script>

<style scoped>
.rp-ledger-block { margin-top: 21px; }
.rp-inventory-filter { max-width: 220px; margin-bottom: 14px; }
@media (max-width: 720px) { .rp-inventory-filter { max-width: none; } }
</style>
