<template>
  <template v-if="account && !tenant">
    <header class="rp-page-head">
      <div><h1>开通代理</h1><p class="rp-lead">用自有域名经营 API 子站，自定售价。客户使用平台兑换码充值。</p></div>
    </header>
    <div class="rp-split rp-opening">
      <section class="rp-panel rp-unlock-fee" aria-labelledby="fee-title">
        <p id="fee-title" class="rp-amount-label">一次性解锁费</p>
        <p class="rp-amount">{{ account.fee }} <span class="rp-unit">余额单位</span></p>
        <dl class="rp-facts mt-5">
          <div><dt>当前余额</dt><dd>{{ money(account.balance) }}</dd></div>
          <div v-if="account.minimum"><dt>开户需保留</dt><dd>{{ money(account.minimum) }}</dd></div>
        </dl>
        <div class="rp-actions mt-3">
          <button class="rp-button rp-primary" type="button" :disabled="busy || !canUnlock" @click="confirm = true">解锁代理</button>
          <a v-if="!canUnlock" :href="recharge" class="rp-link">去充值</a>
        </div>
        <p v-if="!canUnlock" class="rp-warn mt-3" role="status">还差 {{ money(account.fee + account.minimum - account.balance) }}。</p>
        <p v-if="error" class="rp-error mt-3" role="alert">{{ error }}</p>
      </section>
      <section class="rp-opening-terms">
        <h2>开通须知</h2>
        <dl class="rp-facts mt-3">
          <div><dt>解锁费</dt><dd>一次性扣收，不退还。</dd></div>
          <div><dt>跑量扣费</dt><dd>从主余额扣除，逐组采用账号倍率。</dd></div>
          <div><dt>分销余额</dt><dd>记录已消耗兑换资金产生的差价。</dd></div>
          <div><dt>租户</dt><dd>一个账号一个租户，不可转让。</dd></div>
        </dl>
      </section>
    </div>
    <ConfirmDialog :show="confirm" title="确认解锁代理" :message="'将从演示账本扣除 ' + account.fee + '，并创建一个不可转让的租户。Sub 账号真实余额不变。'"
      confirm-text="确认解锁" @cancel="confirm = false" @confirm="openTenant" />
  </template>
  <template v-else-if="tenant">
    <header class="rp-page-head">
      <div><h1>代理总览</h1><p class="rp-context rp-wrap">{{ tenant.brandName }} · {{ tenant.id }}</p></div>
      <span class="rp-status" :class="tenant.status === 'active' ? 'rp-ok' : 'rp-warn'">{{ statusLabel[tenant.status] }}</span>
    </header>
    <p v-if="tenant.status !== 'active'" class="rp-notice" role="status">
      {{ tenant.manualStatus === 'active' ? '主余额已到服务门槛，充值后自动恢复。' : '子站密钥暂停服务，客户余额保留。' }}
    </p>
    <p v-else-if="low(tenant) || atRisk(tenant)" class="rp-notice" role="status">
      {{ low(tenant) ? '可扣余额不足近 7 天日均扣费的 3 倍。' : '可扣余额不足以覆盖客户预付的预计拿货成本。' }}
    </p>
    <div class="rp-split rp-overview-balances">
      <section class="rp-split-primary">
        <p class="rp-amount-label">主余额</p>
        <p class="rp-amount">{{ money(tenant.balance, 6) }}</p>
        <p class="rp-hint mt-2">可扣 {{ money(tenant.spendable, 6) }}<template v-if="tenant.minimum"> · 最低保留 {{ money(tenant.minimum) }}</template></p>
        <a :href="recharge" class="rp-button rp-primary mt-5">充值主余额</a>
      </section>
      <section class="rp-panel rp-settlement" aria-labelledby="distribution-title">
        <p id="distribution-title" class="rp-amount-label">分销余额</p>
        <p class="rp-distribution">{{ money(tenant.distribution, 6) }}</p>
        <p class="rp-hint">本月确认差价 {{ money(tenant.monthlyDistribution, 6) }}</p>
        <dl class="rp-facts mt-4"><div><dt>客户未消耗预付</dt><dd>{{ money(tenant.prepaid, 6) }}</dd></div></dl>
        <RouterLink class="rp-link" to="/reseller/finance">查看兑换与消耗</RouterLink>
      </section>
    </div>
    <div class="rp-section rp-split rp-split-even">
      <section>
        <div class="rp-section-head"><h2>余额与用量</h2></div>
        <dl class="rp-facts">
          <div><dt>近 7 天日均扣费</dt><dd>{{ money(tenant.daily) }}<span v-if="tenant.daily > 0" class="rp-hint block">可用约 {{ (tenant.spendable / tenant.daily).toFixed(1) }} 天</span></dd></div>
          <div><dt>覆盖率估算</dt><dd :class="{ 'rp-danger': atRisk(tenant) }">{{ coverage(tenant) }}</dd></div>
          <div><dt>今日官方价用量</dt><dd>{{ money(tenant.todayUsage) }}</dd></div>
          <div><dt>今日主余额扣费</dt><dd>{{ money(tenant.todayDebit) }}</dd></div>
          <div><dt>客户数</dt><dd>{{ tenant.customers }}<span class="rp-hint block">今日新增 {{ tenant.added }}</span></dd></div>
        </dl>
      </section>
      <section>
        <div class="rp-section-head"><h2>子站域名</h2><RouterLink class="rp-link" to="/reseller/domain">管理域名</RouterLink></div>
        <dl v-if="currentDomain" class="rp-facts">
          <div><dt>域名</dt><dd>{{ currentDomain.host }}</dd></div>
          <div><dt>解析状态</dt><dd>{{ dnsLabel[currentDomain.status] }}</dd></div>
          <div><dt>证书到期</dt><dd>{{ date(currentDomain.expires) }}</dd></div>
        </dl>
        <p v-else class="rp-empty">未绑定域名。请到域名页添加一个域名。</p>
        <ol v-if="!tenant.customers && !tenant.codes.length" class="rp-steps">
          <li><RouterLink class="rp-link" to="/reseller/domain">绑定自定义域名</RouterLink></li>
          <li><RouterLink class="rp-link" to="/reseller/pricing">设置分组零售倍率</RouterLink></li>
          <li><RouterLink class="rp-link" to="/reseller/finance">查看库存与领码说明</RouterLink></li>
        </ol>
      </section>
    </div>
    <section class="rp-section">
      <div class="rp-section-head"><h2>兑换码库存</h2>
        <button v-if="tenant.codes.some(c => c.state === 'stock')" class="rp-link" type="button" @click="exportCodes(tenant.codes, true)">导出未售兑换码</button>
      </div>
      <ResellerTable :rows="stockByFace(tenant.codes)" :columns="stockColumns" label="各面值兑换码库存" empty="暂无兑换码。请联系平台管理员发码。" />
    </section>
  </template>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { useResellerMock } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { atRisk, coverage, date, dnsLabel, exportCodes, low, money, statusLabel, stockByFace } from './format'
import { useAction } from './useAction'

const router = useRouter()
const { account, tenant, recharge, change } = useResellerMock()
const { busy, error, run } = useAction()
const confirm = ref(false)
const canUnlock = computed(() => !!account.value && account.value.balance >= account.value.fee + account.value.minimum)
const currentDomain = computed(() => tenant.value?.domains.find(d => d.status === 'active') || tenant.value?.domains[0])
const stockColumns = [
  { key: 'face', label: '面值', format: (row: { face: number }) => money(row.face) },
  { key: 'stock', label: '未售', numeric: true }, { key: 'sold', label: '已售未兑', numeric: true }, { key: 'redeemed', label: '已兑', numeric: true }
]
async function openTenant() {
  confirm.value = false
  await run(async () => {
    await change('/unlock', 'POST')
    await router.replace('/reseller/overview')
  })
}
</script>

<style scoped>
.rp-opening { max-width: 930px; }
.rp-unlock-fee { padding: clamp(20px, 3.2vw, 40px); }
.rp-opening-terms, .rp-split-primary { padding-top: 6px; }
.rp-settlement { background: var(--rp-soft); }
.rp-distribution { font-weight: 650; font-size: clamp(28px, 3.5vw, 46px); line-height: 1.2; letter-spacing: -.045em; overflow-wrap: anywhere; }
</style>
