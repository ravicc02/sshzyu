<template>
  <template v-if="tenant">
    <div class="space-y-4">
      <div class="grid gap-4 md:grid-cols-3">
        <StatCard :icon="DollarIcon" title="分销余额" :value="money(tenant.distribution)" icon-variant="success" />
        <StatCard :icon="UsersIcon" title="客户未消耗预付" :value="money(tenant.prepaid)" icon-variant="warning" />
        <StatCard :icon="DollarIcon" title="主余额" :value="money(tenant.balance)" />
      </div>
      <div class="card flex flex-wrap items-center gap-3 px-6 py-4">
        <button :class="eligible ? 'btn btn-primary' : 'btn btn-secondary opacity-50'" type="button" :disabled="!eligible" @click="start('transfer')">划转至主余额</button>
        <button class="btn btn-secondary" type="button" :disabled="!eligible" @click="start('withdraw')">申请提现</button>
        <RouterLink class="btn btn-secondary" :to="recharge">充值主余额</RouterLink>
        <span v-if="tenant.pending" class="text-sm text-gray-500 dark:text-gray-400">处理中 {{ money(tenant.pending) }} 已暂扣。</span>
        <span v-if="!eligible" class="text-sm text-gray-500 dark:text-gray-400">分销余额大于 100 后可划转或提现。</span>
      </div>
      <div class="card">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">消耗与差价记录</h2>
          <button v-if="usage.length" type="button" class="btn btn-secondary" @click="downloadUsage">导出消耗</button>
        </div>
        <div class="flex flex-wrap items-end gap-3 px-6 py-4" aria-label="筛选消耗与兑换记录">
          <label class="block"><span class="input-label">开始日期</span><input v-model="from" class="input" type="date" /></label>
          <label class="block"><span class="input-label">结束日期</span><input v-model="to" class="input" type="date" :min="from || undefined" /></label>
          <label class="block"><span class="input-label">客户邮箱</span><input v-model.trim="email" class="input" type="search" /></label>
          <button v-if="filtered" type="button" class="btn btn-secondary" @click="reset">清空筛选</button>
        </div>
        <SettlementTable :rows="usage" :empty="filtered ? '未找到匹配的消耗记录，请清空筛选。' : undefined" />
      </div>
      <div class="card">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">客户兑换记录</h2>
          <button v-if="redemptions.length" type="button" class="btn btn-secondary" @click="downloadRedemptions">导出兑换</button>
        </div>
        <ResellerTable :rows="redemptions" :columns="redemptionColumns" label="客户兑换记录" :row-key="r => r.id" :empty="filtered ? '未找到匹配的兑换记录，请清空筛选。' : '暂无兑换记录。'" />
      </div>
      <div class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">开通、划转与提现</h2>
        </div>
        <ResellerTable :rows="tenant.funds" :columns="fundColumns" :row-key="r => r.id" label="资金流水" empty="尚无资金流水。">
          <template #cell-status="{ row }">
            <StatusBadge :status="row.status === 'completed' || row.status === 'paid' ? 'active' : row.status === 'pending' ? 'warning' : 'error'" :label="states[row.status as keyof typeof states]" />
            <p v-if="row.remark" class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ row.remark }}</p>
          </template>
        </ResellerTable>
      </div>
    </div>
    <BaseDialog :show="!!action" :title="action === 'transfer' ? '划转至主余额' : '申请提现'" @close="close">
      <form id="reseller-funds" class="space-y-4" @submit.prevent="submit">
        <p class="text-sm text-gray-700 dark:text-gray-200">可用分销余额 {{ money(tenant.distribution) }}</p>
        <label class="block"><span class="input-label">金额</span><input v-model="amount" class="input" type="number" min="0.00000001" step="0.00000001" :max="tenant.distribution" inputmode="decimal" required /></label>
        <label v-if="action === 'withdraw'" class="block"><span class="input-label">收款方式及账号</span><textarea v-model.trim="method" class="input" maxlength="300" rows="3" required></textarea></label>
        <p class="text-xs text-gray-500 dark:text-gray-400">{{ action === 'withdraw' ? '提交后暂扣申请金额。管理员确认付款后结单，驳回会原额退回分销余额。' : '确认后立即转入主余额，无法撤销。' }}</p>
        <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" :disabled="busy" @click="close">取消</button>
          <button class="btn btn-primary" type="submit" form="reseller-funds" :disabled="!eligible || busy">{{ action === 'transfer' ? '确认划转' : '提交工单' }}</button>
        </div>
      </template>
    </BaseDialog>
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import StatCard from '@/components/common/StatCard.vue'
import { DollarIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useAppStore } from '@/stores/app'
import { useReseller, type Redemption, type Fund } from '@/composables/useReseller'
import { csv, matchesDate, money, time } from './format'
import { useAction } from './useAction'
import SettlementTable from './SettlementTable.vue'
import ResellerTable from './ResellerTable.vue'
const { tenant, recharge, change } = useReseller()
const app = useAppStore()
const { busy, error, run } = useAction()
const eligible = computed(() => !!tenant.value && tenant.value.distribution > 100 && tenant.value.manualStatus !== 'sealed')
const action = ref<'transfer' | 'withdraw' | ''>(''), method = ref(''), amount = ref<number | ''>(''), operation = ref('')
const from = ref(''), to = ref(''), email = ref('')
const filtered = computed(() => !!(from.value || to.value || email.value))
const matches = (r: { time: string; customer: string }) => matchesDate(r.time, from.value, to.value) && r.customer.toLowerCase().includes(email.value.toLowerCase())
const usage = computed(() => tenant.value?.usage.filter(matches) || [])
const redemptions = computed(() => tenant.value?.redemptions.filter(matches) || [])
const redemptionColumns = [{ key: 'time', label: '兑换时间', format: (r: Redemption) => time(r.time) }, { key: 'customer', label: '客户' }, { key: 'code', label: '兑换码尾号' }, { key: 'value', label: '预付入账', numeric: true, format: (r: Redemption) => money(r.value) }]
const actions = { open: '一次性解锁费', transfer: '划转至主余额', withdraw: '提现工单' }
const states = { completed: '已完成', pending: '待处理', paid: '已付款', rejected: '已驳回并退回' }
const fundColumns = [{ key: 'time', label: '发起时间', format: (r: Fund) => time(r.time) }, { key: 'action', label: '类型', format: (r: Fund) => actions[r.action] }, { key: 'amount', label: '金额', numeric: true, format: (r: Fund) => money(r.amount) }, { key: 'status', label: '处理状态' }]
function reset() { from.value = ''; to.value = ''; email.value = '' }
function start(kind: 'withdraw' | 'transfer') {
  if (!eligible.value) return
  operation.value = crypto.randomUUID(); action.value = kind; amount.value = ''; method.value = ''; error.value = ''
}
function close() { if (!busy.value) action.value = '' }
function submit() {
  if (!eligible.value || !action.value || amount.value === '' || (action.value === 'withdraw' && !method.value)) return
  void run(async () => {
    await change('/funds', 'POST', { action: action.value, amount: String(amount.value), method: method.value, operation: operation.value })
    app.showSuccess(action.value === 'transfer' ? '已转入主余额。' : '提现工单已提交。')
    action.value = ''; method.value = ''
  })
}
function downloadUsage() {
  csv('消耗与差价', ['结算时间', '客户', '模型', '单位', '规格', '数量', '基准费用', '拿货倍率', '零售倍率', '零售扣费', '拿货成本', '划入抵扣', '主余额扣费', '确认差价', '报价版本', '请求编号'], usage.value.map(r => [time(r.time), r.customer, r.model, r.unit, r.spec, r.quantity ?? '', r.official, r.take ?? '', r.retail ?? '', r.debit, r.cost, r.grantConsumed, r.ownerDebit, r.margin, r.version ?? '', r.request]))
}
function downloadRedemptions() {
  csv('客户兑换记录', redemptionColumns.map(c => c.label), redemptions.value.map(r => [time(r.time), r.customer, r.code, r.value]))
}
</script>
