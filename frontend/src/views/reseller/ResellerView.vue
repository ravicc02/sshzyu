<template>
  <template v-if="account && !tenant">
    <header class="rp-page-head"><div><h1>开通代理</h1><p class="rp-lead">绑定自己的域名，按分组定价，销售仅限本站使用的兑换码。</p></div></header>
    <div class="rp-split rp-opening">
      <section>
        <p class="rp-amount-label">当前主余额</p><p class="rp-amount">{{ money(account.balance) }}</p>
        <p class="rp-hint mt-2">开通需要 {{ money(account.fee + account.minimum) }}，含一次性解锁费 {{ money(account.fee) }} 和预存 {{ money(account.minimum) }}。</p>
        <p v-if="!canUnlock" class="rp-warn mt-3" role="status">还差 {{ money(account.fee + account.minimum - account.balance) }}。</p>
      </section>
      <dl class="rp-facts">
        <div><dt>解锁费</dt><dd>仅扣一次，不退还。一个账号一个店铺，不可转让。</dd></div>
        <div><dt>首批库存</dt><dd>自动发放 500 张码，总面值 16,600，发码不扣费。</dd></div>
        <div><dt>消费结算</dt><dd>主余额按零售价扣费，差价进入分销余额。主余额低于 50 暂停服务。</dd></div>
      </dl>
    </div>
    <section v-if="canUnlock" class="rp-section">
      <div class="rp-section-head"><div><h2>设置零售倍率</h2><p class="rp-hint">可以先开通。未定价分组跟随拿货倍率，差价为零。</p></div></div>
      <RatesEditor :groups="account.groups || []" @changed="update" />
    </section>
    <div class="rp-save-row">
      <button class="rp-button rp-primary" type="button" :disabled="!canUnlock || busy || !valid" @click="confirm=true">支付 50 并开通</button>
      <RouterLink v-if="!canUnlock" :to="recharge" class="rp-link">去充值</RouterLink>
      <span v-if="error" class="rp-error" role="alert">{{ error }}</span>
    </div>
    <ConfirmDialog :show="confirm" title="确认开通代理" :message="'本次从主余额扣除 50，开通后预计剩余 ' + money(account.balance-account.fee) + '。此费用不退还。'" confirm-text="确认扣费并开通" @cancel="confirm=false" @confirm="openTenant" />
  </template>
  <template v-else-if="tenant">
    <header class="rp-page-head">
      <div><h1>{{ tenant.brandName }}</h1><p class="rp-context rp-wrap">{{ tenant.domain || '尚未绑定域名' }}</p></div>
      <div class="rp-actions"><span class="rp-status" :class="tenant.status === 'active' && tenant.domain ? 'rp-ok' : 'rp-warn'">{{ tenant.status === 'active' && !tenant.domain ? '待接入' : statusLabel[tenant.status] }}</span>
        <a v-if="tenant.domain" class="rp-link" :href="url(tenant.domain)" target="_blank" rel="noopener noreferrer">打开子站</a></div>
    </header>
    <dl class="rp-grid rp-band rp-wallet">
      <div class="rp-metric"><dt>主余额</dt><dd :class="{ 'rp-danger': low(tenant) }">{{ money(tenant.balance) }}</dd><RouterLink class="rp-link" :to="recharge">充值主余额</RouterLink></div>
      <div class="rp-metric"><dt>分销余额</dt><dd>{{ money(tenant.distribution) }}</dd><RouterLink class="rp-link" to="/reseller/finance">查看财务</RouterLink></div>
      <div class="rp-metric"><dt>客户未消耗预付</dt><dd>{{ money(tenant.prepaid) }}</dd><a class="rp-link" href="#customers">查看 {{ tenant.customers }} 位客户</a></div>
    </dl>
    <section class="rp-section">
      <div class="rp-section-head"><h2>待办</h2></div>
      <div class="rp-tasks">
        <RouterLink v-if="tenant.lowStock" to="/reseller/finance#inventory" class="rp-task"><span>{{ tenant.lowStock }} 种面额库存不足</span><span>查看库存 →</span></RouterLink>
        <RouterLink v-if="unpriced || unavailable" to="/reseller/pricing" class="rp-task"><span>{{ unavailable ? unavailable+' 个分组售价低于拿货价' : unpriced+' 个分组未定价，差价为零' }}</span><span>设置定价 →</span></RouterLink>
        <RouterLink v-if="low(tenant)" :to="recharge" class="rp-task"><span class="rp-danger">主余额低于 50，补足后自动恢复</span><span>去充值 →</span></RouterLink>
        <RouterLink v-if="!tenant.domain" to="/reseller/domain" class="rp-task"><span>域名尚未生效</span><span>管理域名 →</span></RouterLink>
        <p v-if="tenant.manualStatus !== 'active'" class="rp-warn">平台已{{ statusLabel[tenant.manualStatus] }}该店铺，请联系管理员。</p>
        <p v-else-if="!tenant.lowStock && !unpriced && !unavailable && !low(tenant) && tenant.domain" class="rp-muted">暂无待办。</p>
      </div>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><h2>近期消耗与差价</h2><RouterLink class="rp-link" to="/reseller/finance">全部记录</RouterLink></div>
      <SettlementTable :rows="tenant.usage.slice(0,5)" />
    </section>
    <div id="customers" class="rp-anchor"><CustomerDirectory :customers="tenant.clients" /></div>
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { useReseller } from '@/composables/useReseller'
import RatesEditor from './RatesEditor.vue'
import SettlementTable from './SettlementTable.vue'
import CustomerDirectory from './CustomerDirectory.vue'
import { low, money, statusLabel, url } from './format'
import { useAction } from './useAction'
const router = useRouter()
const { account, tenant, recharge, change } = useReseller()
const { busy, error, run } = useAction()
const confirm = ref(false), valid = ref(true), rates = ref<Record<number,number>>({})
const canUnlock = computed(() => !!account.value && account.value.balance >= account.value.fee + account.value.minimum)
const unpriced = computed(() => tenant.value?.groups.filter(g => !g.priced).length || 0)
const unavailable = computed(() => tenant.value?.groups.filter(g => !g.available).length || 0)
function update(values: Record<number,number>, ok: boolean) { rates.value=values; valid.value=ok }
async function openTenant() {
  confirm.value = false
  if (!valid.value || !canUnlock.value) return
  await run(async () => {
    await change('/unlock', 'POST', { rates: rates.value })
    await router.replace('/reseller/overview')
  })
}
</script>
