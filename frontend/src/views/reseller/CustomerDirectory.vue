<template>
  <div class="space-y-4">
    <div class="grid gap-4 md:grid-cols-3">
      <StatCard :icon="UsersIcon" title="客户总数" :value="customers.length" />
      <StatCard :icon="DollarIcon" title="客户余额合计" :value="money(sum(customers, c => c.balance))" icon-variant="success" />
      <StatCard :icon="TrendIcon" title="累计消耗" :value="money(sum(customers, c => c.spent))" icon-variant="warning" />
    </div>
    <div class="card">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">客户（{{ customers.length }}）</h2>
        <div v-if="customers.length" class="w-full sm:w-64">
          <SearchInput v-model="search" placeholder="姓名或邮箱" />
        </div>
      </div>
      <ResellerTable :rows="filtered" :columns="columns" :row-key="r => r.id" label="客户列表" :empty="search ? '没有匹配的客户，请更换关键词。' : '暂无客户。'">
        <template #cell-email="{ row }">
          <p class="font-medium text-gray-900 dark:text-white">{{ row.name || row.email }}</p>
          <p v-if="row.name" class="text-xs text-gray-500 dark:text-gray-400">{{ row.email }}</p>
          <p v-if="row.notes" class="text-xs text-gray-500 dark:text-gray-400">{{ row.notes }}</p>
        </template>
        <template #cell-status="{ row }">
          <StatusBadge :status="row.status === 'active' ? 'active' : 'disabled'" :label="row.status === 'active' ? '正常' : '已停用'" />
        </template>
        <template #actions="{ row }">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="inspect(row)">管理</button>
        </template>
      </ResellerTable>
    </div>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <BaseDialog :show="!!selected" title="客户管理" width="wide" @close="close">
      <div v-if="selected && details" class="space-y-6">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h3 class="break-all text-lg font-semibold text-gray-900 dark:text-white">{{ selected.name || selected.email }}</h3>
          <StatusBadge :status="details.user.status === 'active' ? 'active' : 'disabled'" :label="details.user.status === 'active' ? '正常' : '已停用'" />
        </div>
        <dl class="grid grid-cols-2 gap-x-6 gap-y-3 md:grid-cols-4">
          <div v-for="item in fields" :key="item[0]">
            <dt class="text-xs text-gray-500 dark:text-gray-400">{{ item[0] }}</dt>
            <dd class="mt-0.5 break-all text-sm text-gray-900 dark:text-white">{{ item[1] }}</dd>
          </div>
        </dl>

        <section class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">余额</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400">发余额从你的主余额划给客户，客户实际消耗时不再重复扣主余额；扣回只限尚未消耗的发放额。兑换码余额不能扣回主余额。</p>
          <div class="flex flex-wrap items-end gap-3">
            <label class="block"><span class="input-label">金额（$）</span><input v-model="amount" class="input w-36" type="number" min="0" step="any" inputmode="decimal" placeholder="0.00" /></label>
            <label class="block grow"><span class="input-label">备注</span><input v-model.trim="remark" class="input" maxlength="200" placeholder="可选" /></label>
            <button type="button" class="btn btn-primary" :disabled="busy || !validAmount" @click="transfer('grant')">发余额</button>
            <button type="button" class="btn btn-secondary" :disabled="busy || !validAmount" @click="transfer('clawback')">扣回</button>
          </div>
          <ResellerTable v-if="details.transfers.length" :rows="details.transfers" :columns="transferCols" label="余额划转记录" empty="" />
        </section>

        <section class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">账号与限额</h3>
          <div class="flex flex-wrap items-end gap-3">
            <label class="block"><span class="input-label">并发上限</span><input v-model.number="concurrency" class="input w-28" type="number" min="0" step="1" /></label>
            <label class="block"><span class="input-label">RPM 上限（0 不限）</span><input v-model.number="rpm" class="input w-36" type="number" min="0" step="1" /></label>
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="saveLimits">保存限额</button>
            <button v-if="details.user.status === 'active'" type="button" class="btn btn-secondary" :disabled="busy" @click="setStatus('disabled')">停用账号</button>
            <button v-else type="button" class="btn btn-secondary" :disabled="busy" @click="setStatus('active')">启用账号</button>
          </div>
          <div class="flex flex-wrap items-end gap-3">
            <label class="block grow"><span class="input-label">重置密码（留空自动生成临时密码）</span><input v-model="password" class="input" type="text" autocomplete="off" placeholder="留空自动生成" /></label>
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="resetPassword">重置密码</button>
          </div>
          <p v-if="temporaryPassword" class="text-sm text-gray-900 dark:text-white">临时密码：<code class="select-all font-mono">{{ temporaryPassword }}</code>（只显示这一次，请转交客户后提醒修改）</p>
          <div class="flex flex-wrap items-end gap-3">
            <label class="block grow"><span class="input-label">备注</span><input v-model="notes" class="input" maxlength="500" placeholder="客户备注" /></label>
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="saveNotes">保存备注</button>
          </div>
        </section>

        <section class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">分组倍率</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400">给单个客户设置的绝对倍率将替代该组所有分项售价。留空可清除，恢复普通售价。仅已上架分组可新增专属价。</p>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead><tr class="text-left text-xs text-gray-500 dark:text-gray-400"><th class="py-2 pr-4 font-medium">分组</th><th class="py-2 pr-4 font-medium">拿货</th><th class="py-2 pr-4 font-medium">零售</th><th class="py-2 font-medium">客户专属</th></tr></thead>
              <tbody>
                <tr v-for="g in details.groupRates.filter(g => g.listed || g.customer_rate != null)" :key="g.group_id" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="py-2 pr-4 text-gray-900 dark:text-white">{{ g.name }}<span class="ml-2 text-xs text-gray-500">{{ g.platform }}</span></td>
                  <td class="py-2 pr-4 tabular-nums">{{ rate(g.take) }}</td>
                  <td class="py-2 pr-4 tabular-nums">{{ g.advanced ? '按分项定价' : rate(g.retail) }}<p v-if="!g.listed" class="text-xs text-gray-500">未上架</p><p v-else-if="!g.available" class="text-xs text-amber-600">已暂停</p></td>
                  <td class="py-2"><input v-model="rateDraft[g.group_id]" class="input w-32 text-right tabular-nums" type="text" :disabled="!g.listed && g.customer_rate == null" inputmode="decimal" :placeholder="g.advanced ? '跟随分项' : String(g.retail)" :aria-label="g.name + '客户专属倍率'" /></td>
                </tr>
              </tbody>
            </table>
          </div>
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="saveRates">保存分组倍率</button>
        </section>

        <section class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">API 密钥</h3>
          <ResellerTable :rows="details.keys" :columns="keyCols" label="客户密钥" empty="该客户尚未创建密钥。">
            <template #cell-status="{ row }">
              <StatusBadge :status="row.status === 'active' ? 'active' : 'disabled'" :label="row.status === 'active' ? '正常' : '已禁用'" />
            </template>
            <template #actions="{ row }">
              <button v-if="row.status === 'active'" type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="setKeyStatus(row, 'disabled')">禁用</button>
              <button v-else type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="setKeyStatus(row, 'active')">启用</button>
            </template>
          </ResellerTable>
        </section>

        <section class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">用量明细</h3>
          <ResellerTable :rows="details.usage" :columns="usageCols" label="客户用量" empty="该客户尚未发起调用。" />
        </section>
        <section v-if="details.events.length" class="space-y-3">
          <h3 class="font-semibold text-gray-900 dark:text-white">管理记录</h3>
          <ResellerTable :rows="details.events" :columns="eventCols" label="管理记录" empty="" />
        </section>
        <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      </div>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { panel, type Customer } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import StatCard from '@/components/common/StatCard.vue'
import { DollarIcon, TrendIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import ResellerTable from './ResellerTable.vue'
import { money, rate, sum, time } from './format'
import { useAction } from './useAction'
const props = defineProps<{ customers: Customer[]; adminTenant?: number }>()
const emit = defineEmits<{ changed: [] }>()
type Key = { id: number; name: string; masked_key: string; status: string; group_id: number; group_name: string; created_at: string; last_used_at: string; quota: number; quota_used: number }
type Usage = { time: string; model: string; input_tokens: number; output_tokens: number; actual_cost: number; duration_ms: number; ip_address: string }
type Transfer = { time: string; direction: string; amount: number; remark: string; customer_balance_after: number }
type Event = { time: string; action: string }
type GroupRate = { listed: boolean; advanced: boolean; available: boolean; group_id: number; name: string; platform: string; take: number; retail: number; customer_rate: number | null; effective_rate: number }
interface Details {
  keys: Key[]; usage: Usage[]; transfers: Transfer[]; events: Event[]; groupRates: GroupRate[]
  user: { balance: number; grant_outstanding: number; frozen_balance: number; status: string; concurrency: number; rpm_limit: number; notes: string }
  temporaryPassword?: string
}
const selected = ref<Customer>(), search = ref(''), details = ref<Details>()
const amount = ref(''), remark = ref(''), password = ref(''), temporaryPassword = ref('')
const concurrency = ref(0), rpm = ref(0), notes = ref('')
const rateDraft = reactive<Record<number, string>>({})
const { busy, error, run } = useAction()
const filtered = computed(() => props.customers.filter(c => (c.email + ' ' + c.name).toLowerCase().includes(search.value.toLowerCase())))
const validAmount = computed(() => Number(amount.value) > 0)
const columns = [
  { key: 'email', label: '账号' }, { key: 'status', label: '状态' },
  { key: 'balance', label: '余额', numeric: true, format: (c: Customer) => money(c.balance) },
  { key: 'recharged', label: '累计充值', numeric: true, format: (c: Customer) => money(c.recharged) },
  { key: 'requests', label: '调用次数', numeric: true },
  { key: 'spent', label: '累计消耗', numeric: true, format: (c: Customer) => money(c.spent) },
  { key: 'keys', label: '密钥数', numeric: true },
  { key: 'joined', label: '注册时间', format: (c: Customer) => time(c.joined) }
]
const keyCols = [
  { key: 'name', label: '名称' }, { key: 'masked_key', label: '密钥' },
  { key: 'group_name', label: '分组', format: (k: Key) => k.group_name || String(k.group_id) },
  { key: 'status', label: '状态' },
  { key: 'quota_used', label: '已用额度', numeric: true, format: (k: Key) => money(k.quota_used) },
  { key: 'created_at', label: '创建时间', format: (k: Key) => time(k.created_at) },
  { key: 'last_used_at', label: '最后使用', format: (k: Key) => time(k.last_used_at) }
]
const usageCols = [
  { key: 'time', label: '时间', format: (r: Usage) => time(r.time) }, { key: 'model', label: '模型' },
  { key: 'input_tokens', label: '输入', numeric: true }, { key: 'output_tokens', label: '输出', numeric: true },
  { key: 'actual_cost', label: '扣费', numeric: true, format: (r: Usage) => money(r.actual_cost) },
  { key: 'duration_ms', label: '耗时', numeric: true, format: (r: Usage) => r.duration_ms ? (r.duration_ms / 1000).toFixed(1) + 's' : '—' },
  { key: 'ip_address', label: '请求 IP' }
]
const transferCols = [
  { key: 'time', label: '时间', format: (r: Transfer) => time(r.time) },
  { key: 'direction', label: '方向', format: (r: Transfer) => r.direction === 'grant' ? '发放' : '扣回' },
  { key: 'amount', label: '金额', numeric: true, format: (r: Transfer) => money(r.amount) },
  { key: 'customer_balance_after', label: '客户余额', numeric: true, format: (r: Transfer) => money(r.customer_balance_after) },
  { key: 'remark', label: '备注' }
]
const eventCols = [
  { key: 'time', label: '时间', format: (r: Event) => time(r.time) },
  { key: 'action', label: '操作', format: (r: Event) => eventLabel[r.action] || r.action }
]
const eventLabel: Record<string, string> = {
  'balance.grant': '发余额', 'balance.clawback': '扣回余额', status: '账号状态', 'password.reset': '重置密码',
  limits: '限额', notes: '备注', group_rates: '分组倍率', 'key.status': '密钥状态'
}
const fields = computed(() => {
  const c = selected.value, u = details.value?.user
  if (!c || !u) return []
  return [['用户 ID', String(c.id)], ['邮箱', c.email], ['注册来源', c.signupSource],
    ['注册时间', time(c.joined)], ['最近登录', time(c.lastLogin || '')], ['最近活跃', time(c.lastActive || '')],
    ['两步验证', c.totp ? '已开启' : '未开启'], ['当前余额', money(u.balance)],
    ['未消耗发放额', money(u.grant_outstanding)], ['累计充值', money(c.recharged)],
    ['冻结余额', money(u.frozen_balance)], ['累计消耗', money(c.spent)]]
})
function prefix() { return props.adminTenant ? '/admin/tenants/' + props.adminTenant : '' }
function apply(d: Details) {
  details.value = d
  concurrency.value = d.user.concurrency
  rpm.value = d.user.rpm_limit
  notes.value = d.user.notes || ''
  for (const g of d.groupRates) rateDraft[g.group_id] = g.customer_rate == null ? '' : String(g.customer_rate)
  if (d.temporaryPassword) temporaryPassword.value = d.temporaryPassword
}
function inspect(c: Customer) {
  temporaryPassword.value = ''
  void run(async () => {
    apply(await panel<Details>(prefix() + '/customers/' + c.id))
    selected.value = c
  })
}
function close() { selected.value = undefined; temporaryPassword.value = '' }
function action(path: string, body: unknown) {
  const c = selected.value
  if (!c) return
  void run(async () => {
    apply(await panel<Details>(prefix() + '/customers/' + c.id + path, 'POST', body))
    emit('changed')
  })
}
function transfer(direction: string) {
  action('/balance', { direction, amount: amount.value, remark: remark.value, operationId: crypto.randomUUID() })
  amount.value = ''; remark.value = ''
}
function setStatus(status: string) { action('/status', { status }) }
function saveLimits() { action('/limits', { concurrency: concurrency.value, rpmLimit: rpm.value }) }
function saveNotes() { action('/notes', { notes: notes.value }) }
function resetPassword() { action('/password', { password: password.value }); password.value = '' }
function setKeyStatus(k: Key, status: string) { action('/keys/' + k.id + '/status', { status }) }
function saveRates() {
  const groupRates: Record<string, string | null> = {}
  for (const g of details.value?.groupRates ?? []) {
    const v = (rateDraft[g.group_id] ?? '').trim()
    if (v === (g.customer_rate == null ? '' : String(g.customer_rate))) continue
    groupRates[g.group_id] = v === '' ? null : v
  }
  if (Object.keys(groupRates).length) action('/group-rates', { groupRates })
}
</script>
