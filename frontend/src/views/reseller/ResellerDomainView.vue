<template>
  <template v-if="tenant">
    <header class="rp-page-head"><div><h1>域名管理</h1></div><div class="rp-actions"><a v-if="tenant.domain" class="rp-button rp-primary" :href="url(tenant.domain)" target="_blank" rel="noopener noreferrer">访问店铺 ↗</a></div></header><div class="rp-split">
    <div><section class="rp-card" aria-label="已绑定域名"><div class="rp-section-head"><div><h2>自定义域名</h2><p class="rp-card-sub">客户通过该域名访问店铺。</p></div><span class="rp-pill">{{ tenant.domains.length }} / 2 已绑定</span></div>
      <div v-for="d in tenant.domains" :key="d.host" class="rp-bound">
        <div>
          <h2 class="rp-wrap">{{ d.host }}</h2>
          <p class="rp-context"><span :class="d.status==='active'?'rp-ok':'rp-warn'">{{ dnsLabel[d.status] }}</span> · {{ time(d.bound) }} 添加</p>
          <p class="rp-hint">{{ d.status==='pending' ? '等待 CNAME 和 TXT 验证' : 'DNS 已验证' }}<template v-if="d.expires"> · HTTPS 证书 {{ date(d.expires) }} 到期</template></p>
        </div>
        <div class="rp-actions">
          <a v-if="d.status==='active'" class="rp-button rp-primary" :href="url(d.host)" target="_blank" rel="noopener noreferrer">打开子站</a>
          <button v-else type="button" class="rp-button rp-primary" :disabled="busy" @click="verify(d.host)">{{ busy ? '正在校验…' : d.status==='issuing'?'重试签发':'验证解析' }}</button>
          <button type="button" class="rp-link rp-danger" :disabled="busy" @click="removing=d.host">解绑</button>
        </div>
      </div>
      <p v-if="!tenant.domains.length" class="rp-empty">尚未绑定域名。添加客户将要访问的完整域名。</p>
      <p v-if="error" class="rp-error mt-3" role="alert">{{ error }}</p>
    </section>
    <section v-if="tenant.domains.length < 2" class="rp-card" style="margin-top:18px">
      <div class="rp-section-head"><div><h2>绑定新域名</h2><p v-if="tenant.domain" class="rp-hint">新域名和证书生效后可解绑旧域名，客户数据保留。</p></div></div>
      <form class="rp-domain-form" @submit.prevent="bind">
        <label class="rp-field">完整域名<input v-model.trim="host" autocomplete="off" spellcheck="false" placeholder="api.example.com" maxlength="240" required /></label>
        <button type="submit" class="rp-button" :class="{ 'rp-primary': !tenant.domains.length }" :disabled="busy || !host">获取解析记录</button>
      </form>
    </section>
    <section class="rp-card" style="margin-top:18px">
      <div class="rp-section-head"><div><h2>DNS 解析记录</h2><p class="rp-card-sub">在域名服务商处配置。</p></div></div>
      <p class="rp-amber">Cloudflare 解析提醒：添加 CNAME 时选择「仅 DNS」（灰色云朵），不开小黄云代理。</p>
      <p v-if="!tenant.domains.length" class="rp-wrap">CNAME 指向 {{ site.target }}。添加域名后可获取专属 TXT 验证值。</p>
      <div v-for="d in tenant.domains" :key="d.host" class="rp-dns-records">
        <ResellerTable :rows="records(d)" :columns="columns" label="DNS 解析记录" :row-key="r => r.kind">
          <template #cell-name="{row}"><code class="rp-mono rp-wrap">{{ row.name }}</code></template>
          <template #cell-value="{row}"><code class="rp-mono rp-wrap">{{ row.value }}</code></template>
          <template #actions="{row}"><button type="button" class="rp-link" :aria-label="'复制 ' + row.kind + ' 记录值'" @click="copy(row.value)">复制值</button></template>
        </ResellerTable>
      </div>
      <p v-if="tenant.domains.some(d=>d.status!=='active')" class="rp-hint mt-3">保存记录后点击「验证解析」。校验通过后系统会申请 HTTPS 证书。</p>
    </section>
    </div>
    <aside class="rp-card"><h2>连接你的专属域名</h2><p class="rp-card-sub">先配置解析，再回来完成验证。</p>
      <ol class="rp-guide" style="margin-top:20px;list-style:none;padding:0">
        <li><span class="rp-guide-num">01</span><div><h3>添加 CNAME 与 TXT 记录</h3><p>在 DNS 控制台添加左侧两条记录。</p></div></li>
        <li><span class="rp-guide-num">02</span><div><h3>等待解析生效</h3><p>保存后回本页点击验证解析。</p></div></li>
        <li><span class="rp-guide-num">03</span><div><h3>通过验证后访问</h3><p>验证通过后系统自动申请 HTTPS 证书。</p></div></li>
      </ol></aside>
    </div>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 将停止访问，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </template>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { site, useReseller, type Domain } from '@/composables/useReseller'
import { useAppStore } from '@/stores/app'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import ResellerTable from './ResellerTable.vue'
import { date, dnsLabel, time, url } from './format'
import { useAction } from './useAction'
const app=useAppStore()
const { tenant,change,load }=useReseller()
const { busy,error,run }=useAction()
const host=ref(''), removing=ref('')
const columns=[{key:'kind',label:'类型'},{key:'name',label:'记录名'},{key:'value',label:'记录值'},{key:'ttl',label:'TTL'}]
const records=(d:Domain)=>[
  {kind:'CNAME',name:d.host,value:site.target || '',ttl:'自动'},
  {kind:'TXT',name:'_sshzyu.' + d.host,value:d.token,ttl:'自动'}
]
async function verify(name:string) {
  await run(()=>change('/domains/verify','POST',{host:name}))
  if (error.value) await load(true)
}
const bind=()=>run(async()=>{ await change('/domains','POST',{host:host.value}); host.value='' })
const unbind=()=>run(async()=>{ const name=removing.value;removing.value='';await change('/domains','DELETE',{host:name}) })
async function copy(value:string) {
  try {await navigator.clipboard.writeText(value);app.showSuccess('已复制记录值')}
  catch {app.showInfo('可选中记录值手动复制。')}
}
</script>
<style scoped>
.rp-bound { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding-block: 22px; border-block: 1px solid var(--rp-line); }
.rp-bound > div:first-child { min-width: 0; }
.rp-bound h2 { font-size: clamp(24px, 3vw, 36px); margin-bottom: 8px; }
.rp-bound .rp-actions { flex-shrink: 0; }
.rp-domain-form { display: grid; grid-template-columns: minmax(0,1fr) max-content; gap: 16px; align-items: end; max-width: 760px; }
.rp-dns-records + .rp-dns-records { margin-top: 20px; }
@media(max-width:720px) { .rp-bound, .rp-domain-form { display: grid; grid-template-columns: minmax(0,1fr); } }
</style>
