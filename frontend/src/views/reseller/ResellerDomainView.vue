<template>
  <div v-if="tenant" class="rp-split">
    <div class="rp-flow">
      <section v-for="domain in tenant.domains" :key="domain.host" class="rp-panel">
        <p class="rp-kicker">CUSTOM DOMAIN</p>
        <div class="rp-section-head rp-domain-title">
          <h2 class="rp-wrap">{{ domain.host }}</h2>
          <span class="rp-status" :class="domain.status === 'active' ? 'rp-ok' : 'rp-warn'">{{ dnsLabel[domain.status] }}</span>
        </div>
        <dl class="rp-facts rp-domain-facts">
          <div><dt>绑定时间</dt><dd>{{ time(domain.bound) }}</dd></div>
          <div><dt>DNS 验证</dt><dd>{{ domain.status === 'pending' ? '待验证' : '已验证（模拟）' }}</dd></div>
          <div><dt>HTTPS 证书</dt><dd>{{ domain.status === 'active' ? '已签发（模拟）' : domain.status === 'issuing' ? '签发中' : '待解析验证' }}<span v-if="domain.expires" class="rp-hint"> · {{ date(domain.expires) }} 到期</span></dd></div>
        </dl>
        <div class="rp-panel rp-soft rp-dns-box">
          <h3>DNS 解析记录</h3>
          <p class="rp-hint mb-2">在域名服务商的 DNS 控制台添加以下记录。</p>
          <ResellerTable :rows="records(domain)" :columns="columns" label="DNS 解析记录">
            <template #cell-value="{row}"><code class="rp-mono">{{ row.value }}</code></template>
            <template #actions="{row}"><button type="button" class="rp-link" :aria-label="'复制 ' + row.kind + ' 记录值'" @click="copy(row.value)">复制值</button></template>
          </ResellerTable>
          <p class="rp-notice rp-cloud mt-4 mb-0"><strong>Cloudflare</strong>　CNAME 请选择「仅 DNS」（灰云）。</p>
        </div>
        <div class="rp-actions mt-4">
          <button v-if="domain.status === 'pending'" type="button" class="rp-button rp-primary" :disabled="busy" @click="verify(domain.host)">模拟验证 DNS</button>
          <span v-else-if="domain.status === 'issuing'" class="rp-hint" role="status">正在模拟签发证书…</span>
          <a v-else-if="url(domain.host)" :href="url(domain.host)" target="_blank" rel="noopener" class="rp-button rp-primary">打开本地子站</a>
          <button type="button" class="rp-link rp-danger" :disabled="busy" @click="removing = domain.host">解绑域名</button>
        </div>
      </section>
      <section v-if="tenant.domains.length < 2" class="rp-panel" :class="{ 'rp-soft': tenant.domains.length }">
        <div class="rp-section-head"><div><p v-if="!tenant.domains.length" class="rp-kicker">CUSTOM DOMAIN</p><h2>{{ tenant.domains.length ? '换绑域名' : '绑定自定义域名' }}</h2><p class="rp-hint">{{ tenant.domains.length ? '先验证新域名，生效后可解绑旧域名，客户数据保留。' : '提交域名后生成 CNAME 和 TXT 记录。' }}</p></div></div>
        <form class="rp-domain-form" @submit.prevent="bind">
          <label class="rp-field">完整域名<input v-model.trim="host" autocomplete="off" placeholder="shop.example.com" maxlength="253" required /></label>
          <button class="rp-button" :class="{ 'rp-primary': !tenant.domains.length }" :disabled="busy" type="submit">{{ tenant.domains.length ? '添加新域名' : '生成解析记录' }}</button>
        </form>
      </section>
      <p v-if="error" class="rp-error" role="alert">{{ error }}</p>
    </div>
    <aside class="rp-panel rp-soft">
      <p class="rp-kicker">SETUP GUIDE</p>
      <h2 class="mt-2">域名接入步骤</h2>
      <ol class="rp-steps">
        <li><h3>添加 CNAME 和 TXT</h3><p>CNAME 指向 <code class="rp-mono rp-wrap">{{ site.target }}</code>。TXT 验证域名所有权，提交后会生成记录值。</p></li>
        <li><h3>等待解析生效</h3><p>保存 DNS 记录后回本页验证。解析生效时间取决于域名服务商和缓存。</p></li>
        <li><h3>等待 HTTPS 证书签发</h3><p>验证成功后进入签发中。证书就绪后可查看到期日期。</p></li>
      </ol>
      <p class="rp-hint border-t border-[var(--rp-line)] pt-3">本轮模拟 DNS 验证、签发和到期日期。用 <code>.localhost</code> 域名可打开本机子站，无需修改 DNS。</p>
    </aside>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 会显示未开通，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { site, useResellerMock, type Domain } from '@/composables/useResellerMock'
import { useAppStore } from '@/stores/app'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import ResellerTable from './ResellerTable.vue'
import { date, dnsLabel, time, url } from './format'
import { useAction } from './useAction'

const app = useAppStore()
const { tenant, change, load } = useResellerMock()
const { busy, error, run } = useAction()
const host = ref('')
const removing = ref('')
const columns = [{key:'kind',label:'类型'},{key:'name',label:'记录名'},{key:'value',label:'记录值'},{key:'ttl',label:'TTL'}]
const records = (d: Domain) => [
  {kind: 'CNAME', name: d.host, value: site.target || '', ttl: '自动'},
  {kind: 'TXT', name: '_sshzyu.' + d.host, value: d.token, ttl: '自动'}
]
let poll: ReturnType<typeof setInterval> | undefined
watch(() => tenant.value?.domains.some(d => d.status === 'issuing'), active => {
  clearInterval(poll)
  if (active) poll = setInterval(() => { void load(true) }, 1000)
}, {immediate:true})
onBeforeUnmount(() => clearInterval(poll))
const verify = (host: string) => run(() => change('/domains/verify','POST',{host}))
const bind = () => run(async () => { await change('/domains','POST',{host:host.value}); host.value = '' })
const unbind = () => run(async () => { const host = removing.value; removing.value = ''; await change('/domains','DELETE',{host}) })
async function copy(value: string) {
  try { await navigator.clipboard.writeText(value); app.showSuccess('已复制记录值') }
  catch { app.showInfo('可选中记录值手动复制。') }
}
</script>

<style scoped>
.rp-domain-title { align-items:center; margin-top: 6px; }
.rp-domain-title .rp-status { flex: none; }
.rp-dns-box { margin-top: 15px; padding: 16px; }
.rp-domain-form { display: grid; grid-template-columns: minmax(0,1fr) max-content; gap: 12px; align-items: end; }
.rp-domain-facts dd { font-size: 13px; }
.rp-cloud { margin-top: 16px; margin-bottom: 0; }
@media (max-width: 680px) { .rp-domain-form { grid-template-columns: 1fr; } }
</style>
