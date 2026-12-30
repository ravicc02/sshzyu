<template>
  <template v-if="tenant">
    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_320px]">
      <div class="space-y-4">
        <div class="card">
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">自定义域名</h2>
            <span class="rounded-full bg-gray-100 px-2.5 py-1 text-xs text-gray-600 dark:bg-dark-800 dark:text-gray-300">{{ tenant.domains.length }} / 2 已绑定</span>
          </div>
          <div v-if="tenant.domains.length" class="divide-y divide-gray-100 dark:divide-dark-700">
            <div v-for="d in tenant.domains" :key="d.host" class="flex flex-wrap items-center justify-between gap-3 px-6 py-4">
              <div class="min-w-0">
                <p class="break-all font-medium text-gray-900 dark:text-white">{{ d.host }}</p>
                <p class="mt-1 flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
                  <StatusBadge :status="d.status === 'active' ? 'active' : 'warning'" :label="dnsLabel[d.status]" />
                  <span>{{ time(d.bound) }} 添加</span>
                  <span>{{ d.status === 'pending' ? '等待 CNAME 和 TXT 验证' : 'DNS 已验证' }}</span>
                  <span v-if="d.expires">HTTPS 证书 {{ date(d.expires) }} 到期</span>
                </p>
              </div>
              <div class="flex items-center gap-2">
                <a v-if="d.status === 'active'" class="btn btn-primary" :href="url(d.host)" target="_blank" rel="noopener noreferrer">打开子站</a>
                <button v-else type="button" class="btn btn-primary" :disabled="busy" @click="verify(d.host)">{{ busy ? '正在校验…' : d.status === 'issuing' ? '重试签发' : '验证解析' }}</button>
                <button type="button" class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="busy" @click="removing = d.host">解绑</button>
              </div>
            </div>
          </div>
          <p v-else class="px-6 py-10 text-center text-sm text-gray-500 dark:text-gray-400">尚未绑定域名。</p>
          <p v-if="error" class="px-6 pb-4 text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
        </div>
        <div v-if="tenant.domains.length < 2" class="card">
          <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">绑定新域名</h2>
          </div>
          <form class="flex flex-wrap items-end gap-3 px-6 py-4" @submit.prevent="bind">
            <label class="block min-w-64 flex-1">
              <span class="input-label">完整域名</span>
              <input v-model.trim="host" class="input" autocomplete="off" spellcheck="false" placeholder="api.example.com" maxlength="240" required />
            </label>
            <button type="submit" class="btn btn-primary" :disabled="busy || !host">获取解析记录</button>
          </form>
        </div>
        <div class="card">
          <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">DNS 解析记录</h2>
          </div>
          <div class="px-6 py-4">
            <p class="rounded-lg bg-amber-50 px-4 py-3 text-sm text-amber-700 dark:bg-amber-500/10 dark:text-amber-300">Cloudflare 解析提醒：添加 CNAME 时选择「仅 DNS」（灰色云朵），不开小黄云代理。</p>
            <p v-if="!tenant.domains.length" class="mt-4 break-all text-sm text-gray-600 dark:text-gray-300">CNAME 指向 {{ site.target }}。添加域名后可获取专属 TXT 验证值。</p>
          </div>
          <div v-for="d in tenant.domains" :key="d.host" class="border-t border-gray-100 dark:border-dark-700">
            <ResellerTable :rows="records(d)" :columns="columns" label="DNS 解析记录" :row-key="r => r.kind">
              <template #cell-name="{ row }"><code class="break-all font-mono text-xs">{{ row.name }}</code></template>
              <template #cell-value="{ row }"><code class="break-all font-mono text-xs">{{ row.value }}</code></template>
              <template #actions="{ row }"><button type="button" class="btn btn-secondary btn-sm" :aria-label="'复制 ' + row.kind + ' 记录值'" @click="copy(row.value)">复制值</button></template>
            </ResellerTable>
          </div>
          <p v-if="tenant.domains.some(d => d.status !== 'active')" class="px-6 py-4 text-xs text-gray-500 dark:text-gray-400">保存记录后点击「验证解析」。校验通过后系统会申请 HTTPS 证书。</p>
        </div>
      </div>
      <div class="card p-6">
        <h2 class="font-semibold text-gray-900 dark:text-white">连接你的专属域名</h2>
        <ol class="mt-5 space-y-5">
          <li class="flex gap-3"><span class="flex h-7 w-7 flex-none items-center justify-center rounded-full bg-primary-50 text-xs font-semibold text-primary-600 dark:bg-primary-500/10 dark:text-primary-400">01</span><div><p class="text-sm font-medium text-gray-900 dark:text-white">添加 CNAME 与 TXT 记录</p><p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">在 DNS 控制台添加左侧两条记录。</p></div></li>
          <li class="flex gap-3"><span class="flex h-7 w-7 flex-none items-center justify-center rounded-full bg-primary-50 text-xs font-semibold text-primary-600 dark:bg-primary-500/10 dark:text-primary-400">02</span><div><p class="text-sm font-medium text-gray-900 dark:text-white">等待解析生效</p><p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">保存后回本页点击验证解析。</p></div></li>
          <li class="flex gap-3"><span class="flex h-7 w-7 flex-none items-center justify-center rounded-full bg-primary-50 text-xs font-semibold text-primary-600 dark:bg-primary-500/10 dark:text-primary-400">03</span><div><p class="text-sm font-medium text-gray-900 dark:text-white">通过验证后访问</p><p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">验证通过后系统自动申请 HTTPS 证书。</p></div></li>
        </ol>
      </div>
    </div>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 将停止访问，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </template>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { site, useReseller, type Domain } from '@/composables/useReseller'
import { useAppStore } from '@/stores/app'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import ResellerTable from './ResellerTable.vue'
import { date, dnsLabel, time, url } from './format'
import { useAction } from './useAction'
const app = useAppStore()
const { tenant, change, load } = useReseller()
const { busy, error, run } = useAction()
const host = ref(''), removing = ref('')
const columns = [{ key: 'kind', label: '类型' }, { key: 'name', label: '记录名' }, { key: 'value', label: '记录值' }, { key: 'ttl', label: 'TTL' }]
const records = (d: Domain) => [
  { kind: 'CNAME', name: d.host, value: site.target || '', ttl: '自动' },
  { kind: 'TXT', name: '_sshzyu.' + d.host, value: d.token, ttl: '自动' }
]
async function verify(name: string) {
  await run(() => change('/domains/verify', 'POST', { host: name }))
  if (error.value) await load(true)
}
const bind = () => run(async () => { await change('/domains', 'POST', { host: host.value }); host.value = '' })
const unbind = () => run(async () => { const name = removing.value; removing.value = ''; await change('/domains', 'DELETE', { host: name }) })
async function copy(value: string) {
  try { await navigator.clipboard.writeText(value); app.showSuccess('已复制记录值') }
  catch { app.showInfo('可选中记录值手动复制。') }
}
</script>
