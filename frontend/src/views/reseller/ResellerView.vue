<template>
  <div v-if="account && !tenant" class="rp-unlock">
    <div class="rp-unlock-intro">
      <p class="rp-kicker">SSHZYU / RESELLER</p>
      <h2>用自己的域名<br />经营 API 子站</h2>
      <p class="rp-lead">绑定自有域名，独立设置品牌、分组售价和客服。平台提供兑换码与底层服务，由你销售兑换码并服务客户。</p>
      <dl class="rp-facts rp-principles">
        <div><dt>主余额</dt><dd>客户调用按你的账号分组倍率扣费。</dd></div>
        <div><dt>分销余额</dt><dd>累计客户兑换面值，只记账，不扣费。</dd></div>
        <div><dt>租户</dt><dd>一个账号一个租户，开通后不可转让。</dd></div>
      </dl>
    </div>
    <section class="rp-panel rp-soft rp-unlock-fee" aria-labelledby="fee-title">
      <h3 id="fee-title">一次性解锁费</h3>
      <p class="rp-big">{{ account.fee }}<span> 余额单位</span></p>
      <p class="rp-hint">从主余额划扣。开通后不重复收费，解锁费不退。</p>
      <dl class="rp-facts"><div><dt>当前可用余额</dt><dd>{{ money(account.balance) }}</dd></div></dl>
      <button class="rp-button rp-primary rp-full" type="button" :disabled="busy || account.balance < account.fee" @click="confirm = true">解锁代理</button>
      <div v-if="account.balance < account.fee" class="rp-actions mt-2">
        <span class="rp-hint rp-warn">余额不足 {{ account.fee }}</span>
        <a :href="recharge" class="rp-link">去充值</a>
      </div>
      <p v-if="error" class="rp-error mt-3" role="alert">{{ error }}</p>
      <p class="rp-hint mt-3">本地模拟开通，Sub 账号余额不会实际扣减。</p>
    </section>
    <ConfirmDialog :show="confirm" title="确认解锁代理" :message="'演示主余额将扣除 ' + account.fee + '，并创建一个不可转让的租户。'"
      confirm-text="确认解锁" @cancel="confirm = false" @confirm="openTenant" />
  </div>
  <template v-else-if="tenant">
    <div class="rp-section-head rp-overview-head">
      <div><p class="rp-kicker">RESELLER / {{ tenant.id }}</p><h2 class="rp-wrap">{{ tenant.brandName }}</h2></div>
      <div class="rp-actions"><a :href="recharge" class="rp-button rp-primary">充值主余额</a><RouterLink class="rp-button" to="/reseller/finance">查看财务</RouterLink></div>
    </div>
    <p v-if="tenant.status !== 'active'" class="rp-notice" role="status">当前租户{{ statusLabel[tenant.status] }}。子站密钥暂停服务，客户余额保留。</p>
    <p v-else-if="low(tenant) || atRisk(tenant)" class="rp-notice" role="status">
      <template v-if="low(tenant)">主余额不足近 7 天日均扣费的 3 倍，请及时 <a :href="recharge" class="underline">充值</a>。</template>
      <template v-else>覆盖率低于 100%，请关注客户余额对应的拿货成本。</template>
    </p>
    <dl class="rp-grid rp-band" style="--rp-columns: 4">
      <div class="rp-metric"><dt>主余额</dt><dd>{{ money(tenant.balance) }}</dd><p class="rp-hint">跑量扣费使用此余额</p></div>
      <div class="rp-metric"><dt>近 7 天日均扣费</dt><dd>{{ money(tenant.daily) }}</dd><p class="rp-hint">预计可用 {{ tenant.daily > 0 ? (tenant.balance / tenant.daily).toFixed(1) + ' 天' : '—' }}</p></div>
      <div class="rp-metric"><dt>覆盖率</dt><dd :class="{ 'rp-danger': atRisk(tenant) }">{{ coverage(tenant) }}</dd><p class="rp-hint">主余额 ÷ 客户余额折算成本</p></div>
      <div class="rp-metric"><dt>分销余额累计</dt><dd>{{ money(tenant.distribution) }}</dd><p class="rp-hint">本月新增 {{ money(monthly) }} · 只计入台账</p></div>
    </dl>
    <div class="rp-section rp-split">
      <section class="rp-panel">
        <div class="rp-section-head"><div><p class="rp-kicker">ACTIVITY</p><h3>客户与用量</h3></div></div>
        <dl class="rp-grid">
          <div class="rp-metric"><dt>客户数</dt><dd class="rp-number-sm">{{ tenant.customers }}</dd><p class="rp-hint">今日新增 {{ tenant.added }}</p></div>
          <div class="rp-metric"><dt>今日官方价用量</dt><dd class="rp-number-sm">{{ money(tenant.todayUsage) }}</dd></div>
          <div class="rp-metric"><dt>今日主余额扣费</dt><dd class="rp-number-sm">{{ money(tenant.todayDebit) }}</dd></div>
        </dl>
      </section>
      <section class="rp-panel">
        <div class="rp-section-head"><div><p class="rp-kicker">DOMAIN</p><h3>子站域名</h3></div><RouterLink class="rp-link" to="/reseller/domain">管理域名</RouterLink></div>
        <dl v-if="tenant.domains.length" class="rp-facts">
          <div><dt>绑定域名</dt><dd>{{ activeDomain?.host || tenant.domains[0].host }}</dd></div>
          <div><dt>解析状态</dt><dd>{{ dnsLabel[(activeDomain || tenant.domains[0]).status] }}</dd></div>
          <div><dt>证书到期</dt><dd>{{ date(activeDomain?.expires || '') }}</dd></div>
        </dl>
        <p v-else class="rp-hint">未绑定。添加域名后即可配置子站入口。</p>
      </section>
    </div>
    <section v-if="!tenant.customers && !tenant.codes.length" class="rp-section rp-panel rp-soft">
      <h3>开店准备</h3>
      <ol class="rp-steps">
        <li><RouterLink class="rp-link" to="/reseller/domain">绑定自定义域名</RouterLink></li>
        <li><RouterLink class="rp-link" to="/reseller/pricing">设置分组零售倍率</RouterLink></li>
        <li><RouterLink class="rp-link" to="/reseller/finance">联系平台管理员领取兑换码</RouterLink></li>
      </ol>
    </section>
    <section class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">INVENTORY</p><h3>兑换码库存</h3></div>
        <button class="rp-button" type="button" :disabled="!tenant.codes.some(c => c.state === 'stock')" @click="exportCodes(tenant.codes, true)">导出未售兑换码</button>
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
import { atRisk, coverage, date, dnsLabel, exportCodes, low, money, statusLabel, stockByFace, sum } from './format'
import { useAction } from './useAction'

const router = useRouter()
const { account, tenant, recharge, change } = useResellerMock()
const { busy, error, run } = useAction()
const confirm = ref(false)
const activeDomain = computed(() => tenant.value?.domains.find(d => d.status === 'active'))
const month = new Date().toLocaleDateString('sv-SE').slice(0,7)
const monthly = computed(() => sum(tenant.value?.sales.filter(s => s.time.startsWith(month)) || [], r => r.value))
const stockColumns = [
  { key: 'face', label: '面值', format: (row: {face: number}) => money(row.face) },
  { key: 'stock', label: '未售' }, { key: 'sold', label: '已售未兑' }, { key: 'redeemed', label: '已兑' }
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
.rp-unlock { display: grid; grid-template-columns: minmax(0,1.35fr) minmax(295px,.85fr); gap: clamp(26px,6vw,78px); align-items: start; max-width: 1060px; padding-block: clamp(18px,7vh,65px); }
.rp-unlock-intro h2 { margin: 11px 0 15px; font-size: clamp(34px,4.4vw,62px); line-height: 1.14; letter-spacing: -.055em; }
.rp-principles { margin-top: 30px; }
.rp-unlock-fee { padding: clamp(20px,3vw,34px); }
.rp-big { margin: 7px 0; font-size: clamp(44px,6vw,72px); font-weight: 650; letter-spacing: -.06em; line-height: 1; }
.rp-big span { font-size: 13px; letter-spacing: 0; color: var(--rp-muted); }
.rp-unlock-fee dl { margin: 21px 0 10px; }
.rp-overview-head { margin-bottom: 20px; }
@media (max-width: 820px) { .rp-unlock { grid-template-columns: 1fr; } }
</style>
