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
        </template>
        <template #cell-status="{ row }">
          <StatusBadge :status="row.status === 'active' ? 'active' : 'disabled'" :label="row.status === 'active' ? '正常' : '已停用'" />
        </template>
        <template #actions="{ row }">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="inspect(row)">查看资料</button>
        </template>
      </ResellerTable>
    </div>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <BaseDialog :show="!!selected" title="客户资料" width="wide" @close="selected = undefined">
      <div v-if="selected && details" class="space-y-5">
        <h3 class="break-all text-lg font-semibold text-gray-900 dark:text-white">{{ selected.name || selected.email }}</h3>
        <dl class="grid grid-cols-2 gap-x-6 gap-y-3 md:grid-cols-3">
          <div v-for="item in fields" :key="item[0]">
            <dt class="text-xs text-gray-500 dark:text-gray-400">{{ item[0] }}</dt>
            <dd class="mt-0.5 break-all text-sm text-gray-900 dark:text-white">{{ item[1] }}</dd>
          </div>
        </dl>
        <div>
          <h3 class="mb-2 font-semibold text-gray-900 dark:text-white">API 密钥</h3>
          <ResellerTable :rows="details.keys" :columns="keys" label="客户密钥" empty="该客户尚未创建密钥。" />
        </div>
        <div>
          <h3 class="mb-2 font-semibold text-gray-900 dark:text-white">请求明细</h3>
          <ResellerTable :rows="details.usage" :columns="usage" label="客户用量" empty="该客户尚未发起调用。" />
        </div>
      </div>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { panel, type Customer } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import StatCard from '@/components/common/StatCard.vue'
import { DollarIcon, TrendIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import ResellerTable from './ResellerTable.vue'
import { money, sum, time } from './format'
import { useAction } from './useAction'
const props = defineProps<{ customers: Customer[]; adminTenant?: number }>()
type Key = { id: number; name: string; status: string; group_id: number; created_at: string; last_used_at: string }
type Usage = { time: string; model: string; input_tokens: number; output_tokens: number; actual_cost: number; ip_address: string }
interface Details { keys: Key[]; usage: Usage[]; user: { frozen_balance: number } }
const selected = ref<Customer>(), search = ref(''), details = ref<Details>()
const { busy, error, run } = useAction()
const filtered = computed(() => props.customers.filter(c => (c.email + ' ' + c.name).toLowerCase().includes(search.value.toLowerCase())))
const columns = [
  { key: 'email', label: '账号' }, { key: 'status', label: '状态' },
  { key: 'balance', label: '余额', numeric: true, format: (c: Customer) => money(c.balance) },
  { key: 'recharged', label: '累计充值', numeric: true, format: (c: Customer) => money(c.recharged) },
  { key: 'requests', label: '调用次数', numeric: true },
  { key: 'spent', label: '累计消耗', numeric: true, format: (c: Customer) => money(c.spent) },
  { key: 'keys', label: '密钥数', numeric: true },
  { key: 'joined', label: '注册时间', format: (c: Customer) => time(c.joined) }
]
const keys = [{ key: 'name', label: '名称' }, { key: 'group_id', label: '分组 ID' }, { key: 'status', label: '状态', format: (k: Key) => k.status === 'active' ? '正常' : '已停用' }, { key: 'created_at', label: '创建时间', format: (k: Key) => time(k.created_at) }, { key: 'last_used_at', label: '最后使用', format: (k: Key) => time(k.last_used_at) }]
const usage = [{ key: 'time', label: '时间', format: (r: Usage) => time(r.time) }, { key: 'model', label: '模型' }, { key: 'input_tokens', label: '输入', numeric: true }, { key: 'output_tokens', label: '输出', numeric: true }, { key: 'actual_cost', label: '扣费', numeric: true, format: (r: Usage) => money(r.actual_cost) }, { key: 'ip_address', label: '请求 IP' }]
const fields = computed(() => {
  const c = selected.value
  if (!c) return []
  return [['用户 ID', String(c.id)], ['邮箱', c.email], ['账号状态', c.status === 'active' ? '正常' : '已停用'], ['注册来源', c.signupSource],
    ['注册时间', time(c.joined)], ['最近登录', time(c.lastLogin || '')], ['最近活跃', time(c.lastActive || '')], ['两步验证', c.totp ? '已开启' : '未开启'],
    ['当前余额', money(c.balance)], ['累计充值', money(c.recharged)], ['冻结余额', money(details.value?.user.frozen_balance ?? 0)], ['并发上限', String(c.concurrency)], ['RPM 上限', c.rpm ? String(c.rpm) : '不限'], ['备注', c.notes || '—']]
})
function inspect(c: Customer) {
  void run(async () => {
    const prefix = props.adminTenant ? '/admin/tenants/' + props.adminTenant : ''
    details.value = await panel<Details>(prefix + '/customers/' + c.id)
    selected.value = c
  })
}
</script>
