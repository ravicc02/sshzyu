<template>
  <template v-if="account && !tenant">
    <div class="space-y-4">
      <section class="card p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">开通资格与费用说明（二选一）</h2>
              <span class="rounded border border-emerald-500/40 bg-emerald-500/10 px-1.5 py-0.5 text-xs text-emerald-600 dark:text-emerald-400">自动审核 · 立即开通</span>
            </div>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">主余额达标后提交申请，系统自动审核，无需人工等待，立即开通分站工作台。</p>
          </div>
          <div class="rounded-lg border border-gray-200 px-4 py-2 text-sm dark:border-dark-600">
            <span class="text-gray-500 dark:text-gray-400">当前可用余额</span>
            <span class="ml-2 font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(account.balance) }}</span>
          </div>
        </div>
        <div class="mt-5 grid gap-4 lg:grid-cols-2">
          <div class="rounded-xl border p-5" :class="canUnlock ? 'border-emerald-500/50' : 'border-gray-200 dark:border-dark-600'">
            <div class="flex items-center justify-between gap-3">
              <p class="font-semibold text-gray-900 dark:text-white"><span class="mr-1 text-emerald-500">✓</span>主余额达标开通</p>
              <span class="rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-400">{{ canUnlock ? '已达标' : '未达标' }}</span>
            </div>
            <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">主余额达到 {{ money(required) }} 即可开通，其中 {{ money(account.fee) }} 为一次性解锁费，{{ money(account.minimum) }} 为预存保留。</p>
            <div class="mt-5 flex items-end justify-between gap-3 text-sm">
              <span class="text-gray-500 dark:text-gray-400">当前主余额</span>
              <span class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(account.balance) }} / {{ money(required) }}</span>
            </div>
            <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700" role="progressbar" :aria-valuenow="Math.round(progress)" aria-valuemin="0" aria-valuemax="100">
              <div class="h-full rounded-full bg-gray-900 transition-all dark:bg-white" :style="{ width: progress + '%' }" />
            </div>
          </div>
          <div class="rounded-xl border p-5" :class="canUnlock ? 'border-gray-300 dark:border-dark-500' : 'border-gray-200 dark:border-dark-600'">
            <div class="flex items-center justify-between gap-3">
              <p class="font-semibold text-gray-900 dark:text-white">扣除解锁费 {{ money(account.fee) }}</p>
              <span class="rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-400">本次适用</span>
            </div>
            <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">提交申请时将原子扣除解锁费 {{ money(account.fee) }}，开通后主余额保留预存 {{ money(account.minimum) }}，低于 {{ money(account.minimum) }} 暂停服务。</p>
            <div class="mt-5 flex items-center justify-between rounded-lg bg-gray-50 px-4 py-3 text-sm dark:bg-dark-800">
              <span class="text-gray-500 dark:text-gray-400">本次提交需扣除余额</span>
              <span class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(account.fee) }}</span>
            </div>
          </div>
        </div>
        <div v-if="!canUnlock" class="mt-4 rounded-xl border border-amber-500/40 bg-amber-500/10 px-5 py-4" role="alert">
          <p class="text-sm text-amber-700 dark:text-amber-300">⚠ 当前可用余额为 {{ money(account.balance) }}，不足以开通（需 {{ money(required) }}，还差 {{ money(required - account.balance) }}），请先充值后再提交。</p>
          <RouterLink :to="recharge" class="mt-3 inline-block rounded-md bg-amber-500/20 px-3 py-1.5 text-sm font-medium text-amber-800 hover:bg-amber-500/30 dark:text-amber-200">前往充值</RouterLink>
        </div>
      </section>
      <section class="card p-6">
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">填写分站申请信息</h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">请填写清晰的分站名称与开通说明，提交后将自动审核并立即开通分站工作台。开通后自动发放 500 张兑换码，总面值 16,600，发码不扣费。</p>
        <form class="mt-6 space-y-5" novalidate @submit.prevent="submit">
          <div>
            <div class="mb-1.5 flex items-center justify-between">
              <label for="apply-name" class="text-sm font-medium text-gray-700 dark:text-gray-200">分站名称 <span class="text-red-500">*</span></label>
              <span class="text-xs tabular-nums text-gray-400">{{ name.length }}/120</span>
            </div>
            <input id="apply-name" v-model="name" class="input w-full" type="text" maxlength="120" placeholder="例如：星河 AI 开放平台（最多 120 字）" />
            <p v-if="tried && !name.trim()" class="mt-1.5 text-sm text-red-600 dark:text-red-400" role="alert">请填写分站名称。</p>
          </div>
          <div>
            <div class="mb-1.5 flex items-center justify-between">
              <label for="apply-reason" class="text-sm font-medium text-gray-700 dark:text-gray-200">申请理由 <span class="text-red-500">*</span></label>
              <span class="text-xs tabular-nums text-gray-400">{{ reason.length }}/1000</span>
            </div>
            <textarea id="apply-reason" v-model="reason" class="input w-full" rows="4" maxlength="1000" placeholder="请简要说明您的业务场景、预计用户规模或运营计划（最多 1000 字）" />
            <p v-if="tried && !reason.trim()" class="mt-1.5 text-sm text-red-600 dark:text-red-400" role="alert">请填写申请理由。</p>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 pt-5 dark:border-dark-700">
            <p class="text-sm text-gray-500 dark:text-gray-400">点击提交将从可用余额扣除 {{ money(account.fee) }} 解锁费，并自动审核立即开通分站工作台。</p>
            <div class="flex items-center gap-3">
              <span v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</span>
              <button class="btn btn-primary" type="submit" :disabled="busy">支付 {{ money(account.fee) }} 并立即开通</button>
            </div>
          </div>
        </form>
      </section>
    </div>
    <ConfirmDialog :show="confirm" title="确认开通代理" :message="'本次从主余额扣除 ' + money(account.fee) + '，开通后预计剩余 ' + money(account.balance - account.fee) + '。此费用不退还。'" confirm-text="确认扣费并开通" @cancel="confirm = false" @confirm="openTenant" />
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
          <RouterLink v-if="pendingGroups || unavailable" to="/reseller/pricing" class="flex items-center justify-between px-6 py-3.5 text-sm text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-dark-800"><span>{{ unavailable ? unavailable + ' 个分组报价需处理' : pendingGroups + ' 个分组待上架' }}</span><span class="text-primary-600 dark:text-primary-400">分组与定价 →</span></RouterLink>
          <RouterLink v-if="low(tenant)" :to="recharge" class="flex items-center justify-between px-6 py-3.5 text-sm hover:bg-gray-50 dark:hover:bg-dark-800"><span class="text-red-600 dark:text-red-400">主余额低于 50，补足后自动恢复</span><span class="text-primary-600 dark:text-primary-400">去充值 →</span></RouterLink>
          <RouterLink v-if="!tenant.domain" to="/reseller/domain" class="flex items-center justify-between px-6 py-3.5 text-sm text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-dark-800"><span>域名尚未生效</span><span class="text-primary-600 dark:text-primary-400">管理域名 →</span></RouterLink>
          <p v-if="tenant.manualStatus !== 'active'" class="px-6 py-3.5 text-sm text-amber-600 dark:text-amber-400">平台已{{ statusLabel[tenant.manualStatus] }}该店铺，请联系管理员。</p>
          <p v-else-if="!tenant.lowStock && !pendingGroups && !unavailable && !low(tenant) && tenant.domain" class="px-6 py-3.5 text-sm text-gray-500 dark:text-gray-400">暂无待办。</p>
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
const name = ref('')
const reason = ref('')
const tried = ref(false)
const required = computed(() => account.value ? account.value.fee + account.value.minimum : 0)
const canUnlock = computed(() => !!account.value && account.value.balance >= required.value)
const progress = computed(() => required.value > 0 && account.value ? Math.min(100, account.value.balance / required.value * 100) : 0)
const pendingGroups = computed(() => tenant.value?.groups.filter(g => g.listing === 'pending').length || 0)
const unavailable = computed(() => tenant.value?.groups.filter(g => !g.available).length || 0)
function submit() {
  tried.value = true
  if (!name.value.trim() || !reason.value.trim() || !canUnlock.value) return
  confirm.value = true
}
async function openTenant() {
  confirm.value = false
  if (!canUnlock.value) return
  await run(async () => {
    await change('/unlock', 'POST', { rates: {}, name: name.value.trim(), reason: reason.value.trim() })
    await router.replace('/reseller/overview')
  })
}
</script>
