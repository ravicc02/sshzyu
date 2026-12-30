<template>
  <template v-if="tenant">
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
                <span>{{ d.status === 'pending' ? '等待 CNAME 和 TXT 验证' : d.status === 'issuing' ? 'DNS 已验证，证书签发中' : 'DNS 已验证' }}</span>
                <span v-if="d.expires">HTTPS 证书 {{ date(d.expires) }} 到期</span>
              </p>
            </div>
            <div class="flex items-center gap-2">
              <a v-if="d.status === 'active'" class="btn btn-primary" :href="url(d.host)" target="_blank" rel="noopener noreferrer">打开子站</a>
              <button v-else type="button" class="btn btn-secondary" @click="select(d.host)">查看记录 / 继续验证</button>
              <button type="button" class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="busy" @click="removing = d.host">解绑</button>
            </div>
          </div>
        </div>
        <p v-else class="px-6 py-10 text-center text-sm text-gray-500 dark:text-gray-400">尚未绑定域名。</p>
      </div>

      <div class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">绑定域名</h2>
          <ol class="mt-3 flex flex-wrap items-center gap-2 text-sm" aria-label="绑定步骤">
            <li class="flex items-center gap-2" :aria-current="step === 1 ? 'step' : undefined">
              <span class="flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold" :class="step === 1 ? 'bg-primary-600 text-white' : 'bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-400'">1</span>
              <span :class="step === 1 ? 'font-medium text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400'">输入域名</span>
            </li>
            <li aria-hidden="true" class="h-px w-8 bg-gray-200 dark:bg-dark-600" />
            <li class="flex items-center gap-2" :aria-current="step === 2 ? 'step' : undefined">
              <span class="flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold" :class="step === 2 ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-gray-400'">2</span>
              <span :class="step === 2 ? 'font-medium text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400'">添加解析并验证</span>
            </li>
          </ol>
        </div>

        <div v-if="step === 1" class="px-6 py-5">
          <form v-if="tenant.domains.length < 2" class="flex flex-wrap items-end gap-3" @submit.prevent="bind">
            <label class="block min-w-64 flex-1">
              <span class="input-label">完整域名</span>
              <input v-model.trim="host" class="input" autocomplete="off" spellcheck="false" placeholder="api.example.com" maxlength="240" required />
            </label>
            <button type="submit" class="btn btn-primary" :disabled="busy || !host">{{ busy ? '处理中…' : '下一步' }}</button>
          </form>
          <p v-else class="text-sm text-gray-500 dark:text-gray-400">已绑定 2 个域名，解绑后可添加新域名。</p>
          <p v-if="error" class="mt-3 text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
        </div>

        <div v-else-if="current" class="space-y-4 px-6 py-5">
          <p class="text-sm text-gray-500 dark:text-gray-400">在 DNS 控制台为 <span class="break-all font-medium text-gray-900 dark:text-white">{{ current.host }}</span> 添加这两条记录：</p>
          <p class="rounded-lg bg-amber-50 px-4 py-3 text-sm text-amber-700 dark:bg-amber-500/10 dark:text-amber-300">Cloudflare 解析提醒：添加 CNAME 时选择「仅 DNS」（灰色云朵），不开小黄云代理。</p>
          <div class="overflow-hidden rounded-lg border border-gray-100 dark:border-dark-700">
            <ResellerTable :rows="records(current)" :columns="columns" label="DNS 解析记录" :row-key="r => r.kind">
              <template #cell-name="{ row }"><code class="break-all font-mono text-xs">{{ row.name }}</code></template>
              <template #cell-value="{ row }"><code class="break-all font-mono text-xs">{{ row.value }}</code></template>
              <template #actions="{ row }"><button type="button" class="btn btn-secondary btn-sm" :aria-label="'复制 ' + row.kind + ' 记录值'" @click="copy(row.value)">复制值</button></template>
            </ResellerTable>
          </div>
          <p v-if="current.status === 'issuing'" class="text-sm text-gray-500 dark:text-gray-400">DNS 已验证，正在签发 HTTPS 证书。</p>
          <p v-else-if="current.status === 'active'" class="text-sm text-emerald-600 dark:text-emerald-400">验证通过，HTTPS 证书已签发。</p>
          <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
          <div class="flex flex-wrap items-center gap-3">
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="back">返回上一步</button>
            <button v-if="current.status !== 'active'" type="button" class="btn btn-primary" :disabled="busy" @click="verify(current.host)">
              {{ busy ? '正在校验…' : current.status === 'issuing' ? '重试签发' : '我已添加，验证解析' }}
            </button>
            <a v-else class="btn btn-primary" :href="url(current.host)" target="_blank" rel="noopener noreferrer">打开子站</a>
          </div>
        </div>
      </div>
    </div>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 将停止访问，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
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
const host = ref(''), removing = ref(''), selected = ref(''), step = ref<1 | 2>(1)
const columns = [{ key: 'kind', label: '类型' }, { key: 'name', label: '记录名' }, { key: 'value', label: '记录值' }, { key: 'ttl', label: 'TTL' }]
const current = computed(() => tenant.value?.domains.find(d => d.host === selected.value))
const records = (d: Domain) => [
  { kind: 'CNAME', name: d.host, value: site.target || '', ttl: '自动' },
  { kind: 'TXT', name: '_sshzyu.' + d.host, value: d.token, ttl: '自动' }
]
function select(name: string) { selected.value = name; step.value = 2 }
function back() { step.value = 1 }
async function verify(name: string) {
  await run(() => change('/domains/verify', 'POST', { host: name }))
  if (error.value) await load(true)
  else if (current.value?.status === 'active') step.value = 1
}
const bind = () => run(async () => {
  const name = host.value
  await change('/domains', 'POST', { host: name })
  selected.value = name
  host.value = ''
  step.value = 2
})
const unbind = () => run(async () => {
  const name = removing.value; removing.value = ''
  if (selected.value === name) { selected.value = ''; step.value = 1 }
  await change('/domains', 'DELETE', { host: name })
})
async function copy(value: string) {
  try { await navigator.clipboard.writeText(value); app.showSuccess('已复制记录值') }
  catch { app.showInfo('可选中记录值手动复制。') }
}
</script>
