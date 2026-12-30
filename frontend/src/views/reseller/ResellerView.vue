<template>
  <template v-if="account && !tenant">
    <div class="grid gap-4 lg:grid-cols-2">
      <div class="card p-6">
        <p class="text-sm text-gray-500 dark:text-gray-400">当前主余额</p>
        <p class="mt-1 text-3xl font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(account.balance) }}</p>
        <p class="mt-3 text-sm text-gray-500 dark:text-gray-400">开通需要 {{ money(account.fee + account.minimum) }}，含一次性解锁费 {{ money(account.fee) }} 和预存 {{ money(account.minimum) }}。</p>
        <p v-if="!canUnlock" class="mt-2 text-sm text-amber-600 dark:text-amber-400" role="status">还差 {{ money(account.fee + account.minimum - account.balance) }}。</p>
        <div class="mt-5 flex flex-wrap items-center gap-3">
          <button class="btn btn-primary" type="button" :disabled="!canUnlock || busy" @click="confirm = true">支付 50 并开通</button>
          <RouterLink v-if="!canUnlock" :to="recharge" class="btn btn-secondary">去充值</RouterLink>
          <span v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</span>
        </div>
      </div>
      <div class="card divide-y divide-gray-100 p-6 dark:divide-dark-700">
        <div class="pb-4"><p class="font-medium text-gray-900 dark:text-white">解锁费</p><p class="mt-1 text-sm text-gray-500 dark:text-gray-400">仅扣一次，不退还。一个账号一个店铺，不可转让。</p></div>
        <div class="py-4"><p class="font-medium text-gray-900 dark:text-white">首批库存</p><p class="mt-1 text-sm text-gray-500 dark:text-gray-400">自动发放 500 张码，总面值 16,600，发码不扣费。</p></div>
        <div class="pt-4"><p class="font-medium text-gray-900 dark:text-white">消费结算</p><p class="mt-1 text-sm text-gray-500 dark:text-gray-400">主余额按零售价扣费，差价进入分销余额。主余额低于 50 暂停服务。</p></div>
      </div>
    </div>
    <ConfirmDialog :show="confirm" title="确认开通代理" :message="'本次从主余额扣除 50，开通后预计剩余 ' + money(account.balance - account.fee) + '。此费用不退还。'" confirm-text="确认扣费并开通" @cancel="confirm = false" @confirm="openTenant" />
  </template>
  <template v-else-if="tenant">
    <div class="space-y-4">
      <div class="card flex flex-wrap items-center justify-between gap-3 px-6 py-4">
        <div class="min-w-0">
          <p class="truncate text-lg font-semibold text-gray-900 dark:text-white">{{ tenant.brandName }}</p>
          <p class="truncate text-sm text-gray-500 dark:text-gray-400">{{ tenant.domain || '尚未绑定域名' }}</p>
        </div>
        <div class="flex items-center gap-3">
          <StatusBadge :status="tenant.status === 'active' && tenant.domain ? 'active' : 'warning'"
            :label="tenant.status === 'active' && !tenant.domain ? '待接入' : statusLabel[tenant.status]" />
          <a v-if="tenant.domain" class="btn btn-secondary" :href="url(tenant.domain)" target="_blank" rel="noopener noreferrer">打开子站</a>
        </div>
      </div>
      <div class="grid gap-4 md:grid-cols-3">
        <RouterLink :to="recharge" class="block"><StatCard :icon="DollarIcon" title="主余额" :value="money(tenant.balance)" :icon-variant="low(tenant) ? 'danger' : 'primary'" /></RouterLink>
        <RouterLink to="/reseller/finance" class="block"><StatCard :icon="DollarIcon" title="分销余额" :value="money(tenant.distribution)" icon-variant="success" /></RouterLink>
        <RouterLink to="/reseller/customers" class="block"><StatCard :icon="UsersIcon" :title="'客户未消耗预付 · ' + tenant.customers + ' 位客户'" :value="money(tenant.prepaid)" icon-variant="warning" /></RouterLink>
      </div>
      <div class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">待办</h2>
        </div>
        <div class="divide-y divide-gray-100 dark:divide-dark-700">
          <RouterLink v-if="tenant.lowStock" to="/reseller/codes" class="flex items-center justify-between px-6 py-3.5 text-sm text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-dark-800"><span>{{ tenant.lowStock }} 种面额库存不足</span><span class="text-primary-600 dark:text-primary-400">查看库存 →</span></RouterLink>
          <RouterLink v-if="unpriced || unavailable" to="/reseller/pricing" class="flex items-center justify-between px-6 py-3.5 text-sm text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-dark-800"><span>{{ unavailable ? unavailable + ' 个分组售价低于拿货价' : unpriced + ' 个分组未定价，差价为零' }}</span><span class="text-primary-600 dark:text-primary-400">设置定价 →</span></RouterLink>
          <RouterLink v-if="low(tenant)" :to="recharge" class="flex items-center justify-between px-6 py-3.5 text-sm hover:bg-gray-50 dark:hover:bg-dark-800"><span class="text-red-600 dark:text-red-400">主余额低于 50，补足后自动恢复</span><span class="text-primary-600 dark:text-primary-400">去充值 →</span></RouterLink>
          <RouterLink v-if="!tenant.domain" to="/reseller/domain" class="flex items-center justify-between px-6 py-3.5 text-sm text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-dark-800"><span>域名尚未生效</span><span class="text-primary-600 dark:text-primary-400">管理域名 →</span></RouterLink>
          <p v-if="tenant.manualStatus !== 'active'" class="px-6 py-3.5 text-sm text-amber-600 dark:text-amber-400">平台已{{ statusLabel[tenant.manualStatus] }}该店铺，请联系管理员。</p>
          <p v-else-if="!tenant.lowStock && !unpriced && !unavailable && !low(tenant) && tenant.domain" class="px-6 py-3.5 text-sm text-gray-500 dark:text-gray-400">暂无待办。</p>
        </div>
      </div>
      <div class="card">
        <div class="flex items-center justify-between border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">近期消耗与差价</h2>
          <RouterLink class="text-sm text-primary-600 hover:underline dark:text-primary-400" to="/reseller/finance">全部记录</RouterLink>
        </div>
        <SettlementTable :rows="tenant.usage.slice(0, 5)" />
      </div>
    </div>
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import StatCard from '@/components/common/StatCard.vue'
import { DollarIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useReseller } from '@/composables/useReseller'
import SettlementTable from './SettlementTable.vue'
import { low, money, statusLabel, url } from './format'
import { useAction } from './useAction'
const router = useRouter()
const { account, tenant, recharge, change } = useReseller()
const { busy, error, run } = useAction()
const confirm = ref(false)
const canUnlock = computed(() => !!account.value && account.value.balance >= account.value.fee + account.value.minimum)
const unpriced = computed(() => tenant.value?.groups.filter(g => !g.priced).length || 0)
const unavailable = computed(() => tenant.value?.groups.filter(g => !g.available).length || 0)
async function openTenant() {
  confirm.value = false
  if (!canUnlock.value) return
  await run(async () => {
    await change('/unlock', 'POST', { rates: {} })
    await router.replace('/reseller/overview')
  })
}
</script>
