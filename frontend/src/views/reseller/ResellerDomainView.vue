<template>
  <template v-if="tenant">
    <header class="rp-page-head">
      <div><h1>自定义域名</h1><p class="rp-lead">为子站设置访问地址并查看证书状态。</p></div>
    </header>
    <div class="rp-domain-layout">
      <div class="rp-domain-main">
        <p v-if="error" class="rp-error mb-4" role="alert">{{ error }}</p>
        <section v-for="domain in tenant.domains" :key="domain.host" class="rp-domain-entry">
          <div class="rp-section-head">
            <div><h2 class="rp-mono rp-wrap">{{ domain.host }}</h2><p class="rp-hint">绑定于 {{ time(domain.bound) }}</p></div>
            <span class="rp-status" :class="domain.status === 'active' ? 'rp-ok' : 'rp-warn'">{{ dnsLabel[domain.status] }}</span>
          </div>
          <dl class="rp-facts">
            <div><dt>DNS 验证</dt><dd>{{ domain.status === 'pending' ? '待验证' : '已验证' }}</dd></div>
            <div><dt>HTTPS 证书</dt><dd>{{ domain.status === 'active' ? '已签发' : domain.status === 'issuing' ? '签发中' : '待解析验证' }}<span v-if="domain.expires" class="rp-hint block">{{ date(domain.expires) }} 到期</span></dd></div>
          </dl>
          <div class="rp-dns-records">
            <h3>DNS 解析记录</h3>
            <ResellerTable :rows="records(domain)" :columns="columns" label="DNS 解析记录" :row-key="r => r.kind">
              <template #cell-name="{row}"><code class="rp-mono rp-wrap">{{ row.name }}</code></template>
              <template #cell-value="{row}"><code class="rp-mono rp-wrap">{{ row.value }}</code></template>
              <template #actions="{row}"><button type="button" class="rp-link" :aria-label="'复制 ' + row.kind + ' 记录值'" @click="copy(row.value)">复制值</button></template>
            </ResellerTable>
            <p class="rp-hint mt-3">Cloudflare 的 CNAME 请选「仅 DNS」（灰云）。</p>
          </div>
          <div class="rp-actions mt-4">
            <button v-if="domain.status === 'pending'" type="button" class="rp-button rp-primary" :disabled="busy" @click="verify(domain.host)">模拟验证 DNS</button>
            <span v-else-if="domain.status === 'issuing'" class="rp-hint" role="status">正在模拟签发证书…</span>
            <a v-else-if="url(domain.host)" :href="url(domain.host)" target="_blank" rel="noopener" class="rp-button rp-primary">打开本地子站</a>
            <button type="button" class="rp-link rp-danger" :disabled="busy" @click="removing = domain.host">解绑域名</button>
          </div>
        </section>
        <section v-if="tenant.domains.length < 2" :class="{ 'rp-section': tenant.domains.length }">
          <div class="rp-section-head">
            <div><h2>{{ tenant.domains.length ? '更换域名' : '绑定新域名' }}</h2><p v-if="tenant.domains.length" class="rp-hint">新域名生效后再解绑旧域名，客户数据保留。</p></div>
          </div>
          <form class="rp-domain-form" @submit.prevent="bind">
            <label class="rp-field">完整域名<input v-model.trim="host" autocomplete="off" placeholder="shop.example.com" maxlength="253" required /></label>
            <button class="rp-button" :class="{ 'rp-primary': !tenant.domains.length }" :disabled="busy || !host" type="submit">生成解析记录</button>
          </form>
        </section>
      </div>
      <aside class="rp-panel rp-soft rp-domain-guide">
        <h2>接入步骤</h2>
        <ol class="rp-steps">
          <li>提交域名，复制生成的 CNAME 和 TXT 记录。</li>
          <li>在 DNS 服务商添加记录，再回本页验证。</li>
          <li>验证通过后等待证书签发。</li>
        </ol>
        <p class="rp-hint rp-guide-note">DNS 校验和 HTTPS 证书为模拟状态。使用 <code>.localhost</code> 域名可预览子站。</p>
      </aside>
    </div>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 会显示未开通，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </template>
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
.rp-domain-layout { display: grid; grid-template-columns: minmax(0, 1fr) minmax(245px, .34fr); gap: clamp(24px, 4vw, 48px); align-items: start; }
.rp-domain-entry + .rp-domain-entry { margin-top: 40px; }
.rp-domain-entry h2 { font-size: clamp(20px, 2.4vw, 31px); }
.rp-dns-records { margin-top: 22px; }
.rp-dns-records h3 { margin-bottom: 10px; }
.rp-domain-form { display: grid; grid-template-columns: minmax(0, 1fr) max-content; gap: 12px; align-items: end; }
.rp-domain-guide h2 { font-size: 19px; }
.rp-guide-note { border-top: 1px solid var(--rp-line); padding-top: 12px; }
@media (max-width: 1050px) { .rp-domain-layout { grid-template-columns: minmax(0, 1fr); } }
@media (max-width: 720px) { .rp-domain-form { grid-template-columns: minmax(0, 1fr); } }
</style>
