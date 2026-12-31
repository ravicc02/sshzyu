<template>
  <template v-if="tenant">
    <div class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h1 class="text-xl font-semibold text-gray-900 dark:text-white">域名管理</h1>
        <div class="flex items-center gap-2">
          <a v-if="primary?.status === 'active'" class="btn btn-primary" :href="url(primary.host)" target="_blank" rel="noopener noreferrer">访问店铺</a>
          <button v-else type="button" class="btn btn-primary" disabled>访问店铺</button>
          <button type="button" class="btn btn-secondary" :disabled="refreshing" @click="refresh">{{ refreshing ? '刷新中…' : '刷新' }}</button>
        </div>
      </div>

      <div v-if="tenant.domains.length" class="grid items-start gap-4 lg:grid-cols-2">
        <div class="space-y-4">
          <section v-for="d in tenant.domains" :key="d.host" class="card">
            <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
              <h2 class="font-semibold text-gray-900 dark:text-white">自定义域名</h2>
              <span class="rounded-full bg-gray-100 px-2.5 py-1 text-xs text-gray-600 dark:bg-dark-800 dark:text-gray-300">{{ tenant.domains.length }} / 1 已绑定</span>
            </div>
            <div class="space-y-4 px-6 py-5">
              <p class="text-sm text-gray-500 dark:text-gray-400">将你的域名解析到平台接入地址，客户即可通过该域名访问你的店铺。</p>
              <div>
                <p class="flex flex-wrap items-center gap-2">
                  <span class="break-all font-medium text-gray-900 dark:text-white">{{ d.host }}</span>
                  <span v-if="d.status === 'active'" class="rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-600 dark:bg-emerald-500/10 dark:text-emerald-400">已启用</span>
                  <StatusBadge v-else status="warning" :label="dnsLabel[d.status]" />
                </p>
                <p class="mt-1 text-sm" :class="d.status === 'active' ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-500 dark:text-gray-400'">
                  {{ d.status === 'active' ? '已通过审核，可正常访问' : d.status === 'issuing' ? 'DNS 已验证，HTTPS 证书签发中' : '等待 CNAME 和 TXT 验证' }}
                  <span v-if="d.expires" class="text-gray-500 dark:text-gray-400"> · HTTPS 证书 {{ date(d.expires) }} 到期</span>
                </p>
              </div>
              <p class="rounded-lg bg-gray-50 px-4 py-3 text-sm text-gray-600 dark:bg-dark-800 dark:text-gray-300">审核说明：域名完成 DNS 解析验证并签发 HTTPS 证书后自动通过审核，无需另行提交申请。</p>

              <div class="overflow-hidden rounded-lg border border-gray-100 dark:border-dark-700">
                <p class="border-b border-gray-100 px-4 py-3 text-sm font-medium text-gray-900 dark:border-dark-700 dark:text-white">DNS 解析记录</p>
                <dl class="divide-y divide-gray-100 dark:divide-dark-700">
                  <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                    <dt class="text-gray-500 dark:text-gray-400">类型</dt>
                    <dd class="font-medium text-gray-900 dark:text-white">CNAME</dd>
                  </div>
                  <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                    <dt class="text-gray-500 dark:text-gray-400">待验证域名</dt>
                    <dd class="break-all font-mono text-xs leading-5 text-gray-900 dark:text-white">{{ d.host }}</dd>
                  </div>
                  <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                    <dt class="text-gray-500 dark:text-gray-400">记录值</dt>
                    <dd class="flex flex-wrap items-center gap-2">
                      <code class="break-all font-mono text-xs text-gray-900 dark:text-white">{{ target }}</code>
                      <button type="button" class="btn btn-secondary btn-sm" aria-label="复制 CNAME 记录值" @click="copy(target)">复制</button>
                    </dd>
                  </div>
                  <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                    <dt class="text-gray-500 dark:text-gray-400">TTL</dt>
                    <dd class="text-gray-900 dark:text-white">自动</dd>
                  </div>
                  <template v-if="d.status !== 'active'">
                    <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                      <dt class="text-gray-500 dark:text-gray-400">类型</dt>
                      <dd class="font-medium text-gray-900 dark:text-white">TXT</dd>
                    </div>
                    <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                      <dt class="text-gray-500 dark:text-gray-400">待验证域名</dt>
                      <dd class="break-all font-mono text-xs leading-5 text-gray-900 dark:text-white">_sshzyu.{{ d.host }}</dd>
                    </div>
                    <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                      <dt class="text-gray-500 dark:text-gray-400">记录值</dt>
                      <dd class="flex flex-wrap items-center gap-2">
                        <code class="break-all font-mono text-xs text-gray-900 dark:text-white">{{ d.token }}</code>
                        <button type="button" class="btn btn-secondary btn-sm" aria-label="复制 TXT 记录值" @click="copy(d.token)">复制</button>
                      </dd>
                    </div>
                    <div class="grid grid-cols-[7rem_1fr] gap-3 px-4 py-3 text-sm">
                      <dt class="text-gray-500 dark:text-gray-400">TTL</dt>
                      <dd class="text-gray-900 dark:text-white">自动</dd>
                    </div>
                  </template>
                </dl>
              </div>

              <p class="rounded-lg bg-amber-50 px-4 py-3 text-sm text-amber-700 dark:bg-amber-500/10 dark:text-amber-300">Cloudflare 解析提醒：添加 CNAME 时选择「仅 DNS」（灰色云朵），不开小黄云代理。</p>
              <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
              <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 pt-4 dark:border-dark-700">
                <p class="text-sm text-gray-500 dark:text-gray-400">每分站可绑定 1 个域名</p>
                <div class="flex items-center gap-2">
                  <button v-if="d.status !== 'active'" type="button" class="btn btn-primary" :disabled="busy" @click="verify(d.host)">
                    {{ busy ? '正在校验…' : d.status === 'issuing' ? '重试签发' : '我已添加，验证解析' }}
                  </button>
                  <button type="button" class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="busy" @click="removing = d.host">解绑域名</button>
                </div>
              </div>
            </div>
          </section>
        </div>

        <section class="card">
          <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">连接你的专属域名</h2>
          </div>
          <ol class="space-y-6 px-6 py-5">
            <li class="flex gap-4">
              <span class="text-sm font-semibold text-primary-600 dark:text-primary-400">01</span>
              <div>
                <p class="font-medium text-gray-900 dark:text-white">添加 CNAME 与 TXT</p>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">在域名 DNS 控制台按左侧记录添加 CNAME 解析与 TXT 所有权验证。</p>
              </div>
            </li>
            <li class="flex gap-4">
              <span class="text-sm font-semibold text-primary-600 dark:text-primary-400">02</span>
              <div>
                <p class="font-medium text-gray-900 dark:text-white">等待解析生效</p>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">解析生效后点击「验证解析」，平台校验记录并签发 HTTPS 证书。</p>
              </div>
            </li>
            <li class="flex gap-4">
              <span class="text-sm font-semibold text-primary-600 dark:text-primary-400">03</span>
              <div>
                <p class="font-medium text-gray-900 dark:text-white">通过审核后访问</p>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">审核通过后即可通过你的专属域名访问店铺。</p>
              </div>
            </li>
          </ol>
          <p class="mx-6 mb-5 rounded-lg bg-gray-50 px-4 py-3 text-sm text-gray-600 dark:bg-dark-800 dark:text-gray-300">DNS 更新提示：解析记录修改后通常数分钟内生效，个别服务商可能需要更久；未生效时稍后再验证。</p>
        </section>
      </div>

      <div v-else class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">绑定域名</h2>
          <ol class="mt-3 flex flex-wrap items-center gap-2 text-sm" aria-label="绑定步骤">
            <li class="flex items-center gap-2" aria-current="step">
              <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary-600 text-xs font-semibold text-white">1</span>
              <span class="font-medium text-gray-900 dark:text-white">输入域名</span>
            </li>
            <li aria-hidden="true" class="h-px w-8 bg-gray-200 dark:bg-dark-600" />
            <li class="flex items-center gap-2">
              <span class="flex h-6 w-6 items-center justify-center rounded-full bg-gray-100 text-xs font-semibold text-gray-500 dark:bg-dark-800 dark:text-gray-400">2</span>
              <span class="text-gray-500 dark:text-gray-400">添加解析并验证</span>
            </li>
          </ol>
        </div>
        <div class="px-6 py-5">
          <form class="flex flex-wrap items-end gap-3" @submit.prevent="bind">
            <label class="block min-w-64 flex-1">
              <span class="input-label">完整域名</span>
              <input v-model.trim="host" class="input" autocomplete="off" spellcheck="false" placeholder="api.example.com" maxlength="240" required />
            </label>
            <button type="submit" class="btn btn-primary" :disabled="busy || !host">{{ busy ? '处理中…' : '下一步' }}</button>
          </form>
          <p class="mt-3 text-sm text-gray-500 dark:text-gray-400">每分站可绑定 1 个域名，下一步按提示添加 CNAME 与 TXT 记录并验证。</p>
          <p v-if="error" class="mt-3 text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
        </div>
      </div>
    </div>
    <ConfirmDialog :show="!!removing" title="解绑自定义域名" :message="'解绑后 ' + removing + ' 将停止访问，账号和记录仍保留。'" confirm-text="确认解绑" danger @cancel="removing = ''" @confirm="unbind" />
  </template>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { site, useReseller } from '@/composables/useReseller'
import { useAppStore } from '@/stores/app'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { date, dnsLabel, url } from './format'
import { useAction } from './useAction'
const app = useAppStore()
const { tenant, change, load } = useReseller()
const { busy, error, run } = useAction()
const host = ref(''), removing = ref(''), refreshing = ref(false)
const target = computed(() => site.target || 'edge.sshzyu.com')
const primary = computed(() => tenant.value?.domains.find(d => d.status === 'active') ?? tenant.value?.domains[0])
async function refresh() {
  refreshing.value = true
  try { await load(true) } finally { refreshing.value = false }
}
async function verify(name: string) {
  await run(() => change('/domains/verify', 'POST', { host: name }))
  if (error.value) await load(true)
}
const bind = () => run(async () => {
  await change('/domains', 'POST', { host: host.value })
  host.value = ''
})
const unbind = () => run(async () => {
  const name = removing.value; removing.value = ''
  await change('/domains', 'DELETE', { host: name })
})
async function copy(value: string) {
  try { await navigator.clipboard.writeText(value); app.showSuccess('已复制记录值') }
  catch { app.showInfo('可选中记录值手动复制。') }
}
</script>
