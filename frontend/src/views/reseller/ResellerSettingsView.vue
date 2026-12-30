<template>
  <template v-if="tenant">
    <div class="space-y-4">
      <div class="card flex flex-wrap items-center justify-between gap-3 px-6 py-3">
        <div class="flex gap-1" role="tablist" aria-label="店铺设置分组">
          <button v-for="t in tabs" :key="t.key" type="button" role="tab" :aria-selected="tab === t.key"
            class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
            :class="tab === t.key ? 'bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-400' : 'text-gray-600 hover:bg-gray-50 dark:text-gray-300 dark:hover:bg-dark-800'"
            @click="tab = t.key">{{ t.label }}</button>
        </div>
        <a v-if="url(tenant.domain)" class="btn btn-secondary" :href="url(tenant.domain)" target="_blank" rel="noopener">访问店铺 ↗</a>
      </div>
      <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_360px]">
        <form class="card" @submit.prevent="save" @input="saved = false">
          <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">{{ tab === 'basic' ? '品牌信息' : tab === 'notice' ? '网站公告' : '联系方式' }}</h2>
          </div>
          <div class="space-y-5 px-6 py-5">
            <label v-if="tab === 'basic'" class="block">
              <span class="input-label">站名</span>
              <input v-model.trim="form.name" class="input" placeholder="代理店铺" maxlength="60" />
            </label>
            <div v-if="tab === 'basic'">
              <label class="input-label" for="store-logo">店铺 Logo</label>
              <input id="store-logo" ref="file" class="input" type="file" accept="image/png,image/jpeg,image/webp" @change="readLogo" />
              <div class="mt-2 flex items-center gap-3">
                <span class="text-xs text-gray-500 dark:text-gray-400">PNG、JPEG、WebP，最大 450 KB。</span>
                <button v-if="form.logo" class="text-sm text-red-600 hover:underline dark:text-red-400" type="button" @click="clearLogo">移除 Logo</button>
              </div>
            </div>
            <div v-if="tab === 'basic'" class="border-t border-gray-100 pt-5 dark:border-dark-700">
              <label class="block">
                <span class="input-label">充值网页地址</span>
                <input v-model.trim="form.rechargeUrl" class="input" type="text" inputmode="url" autocomplete="off" spellcheck="false"
                  :maxlength="RECHARGE_URL_MAX_LENGTH" placeholder="https://shop.example.com/recharge"
                  aria-describedby="reseller-recharge-hint reseller-recharge-error" :aria-invalid="!!rechargeError" @input="rechargeError = ''" />
              </label>
              <p id="reseller-recharge-hint" class="mt-2 text-xs text-gray-500 dark:text-gray-400">HTTPS 网址，留空隐藏充值页。</p>
              <p id="reseller-recharge-error" class="mt-2 text-sm text-red-600 dark:text-red-400" :role="rechargeError ? 'alert' : undefined">{{ rechargeError }}</p>
            </div>
            <label v-if="tab === 'notice'" class="block">
              <span class="input-label">公告内容</span>
              <textarea v-model.trim="form.announcement" class="input" rows="4" maxlength="600" placeholder="显示在客户总览"></textarea>
            </label>
            <div v-if="tab === 'contact'" class="grid gap-5 md:grid-cols-2">
              <label class="block"><span class="input-label">QQ</span><input v-model.trim="form.qq" class="input" maxlength="60" /></label>
              <label class="block"><span class="input-label">微信</span><input v-model.trim="form.wechat" class="input" maxlength="60" /></label>
              <label class="block md:col-span-2"><span class="input-label">邮箱</span><input v-model.trim="form.email" class="input" type="email" maxlength="120" /></label>
            </div>
            <p v-if="logoError || error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ logoError || error }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-3 border-t border-gray-100 px-6 py-4 dark:border-dark-700">
            <button class="btn btn-primary" :disabled="busy || uploading" type="submit">保存更改</button>
            <span v-if="saved" class="text-sm text-green-600 dark:text-green-400" role="status">已保存，客户刷新子站后可见。</span>
          </div>
        </form>
        <div class="card">
          <div class="flex items-center justify-between border-b border-gray-100 px-6 py-4 dark:border-dark-700">
            <h2 class="font-semibold text-gray-900 dark:text-white">子站预览</h2>
            <a v-if="url(tenant.domain)" :href="url(tenant.domain)" target="_blank" class="text-sm text-primary-600 hover:underline dark:text-primary-400" rel="noopener">打开子站</a>
            <RouterLink v-else to="/reseller/domain" class="text-sm text-primary-600 hover:underline dark:text-primary-400">去绑定域名</RouterLink>
          </div>
          <div class="px-6 py-3 font-mono text-xs text-gray-500 dark:text-gray-400">{{ tenant.domain || '尚未绑定域名' }}</div>
          <div class="border-t border-gray-100 px-6 py-5 dark:border-dark-700">
            <div class="flex items-center gap-3">
              <img v-if="form.logo" :src="form.logo" alt="店铺 Logo" class="h-11 w-11 flex-none rounded-lg object-contain" />
              <span v-else class="flex h-11 w-11 flex-none items-center justify-center rounded-lg bg-primary-50 text-lg font-semibold text-primary-600 dark:bg-primary-500/10 dark:text-primary-400" aria-hidden="true">{{ initial }}</span>
              <h3 class="break-all text-lg font-semibold text-gray-900 dark:text-white">{{ form.name || '代理店铺' }}</h3>
            </div>
            <div v-if="form.announcement" class="mt-4 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
              <p class="text-sm font-medium text-gray-900 dark:text-white">公告</p>
              <p class="mt-1 whitespace-pre-wrap break-words text-sm text-gray-600 dark:text-gray-300">{{ form.announcement }}</p>
            </div>
            <dl class="mt-4 space-y-2 text-sm">
              <div class="flex justify-between gap-4"><dt class="text-gray-500 dark:text-gray-400">充值入口</dt><dd class="text-gray-900 dark:text-white">{{ rechargeStatus }}</dd></div>
              <div v-if="form.qq" class="flex justify-between gap-4"><dt class="text-gray-500 dark:text-gray-400">QQ</dt><dd class="break-all text-gray-900 dark:text-white">{{ form.qq }}</dd></div>
              <div v-if="form.wechat" class="flex justify-between gap-4"><dt class="text-gray-500 dark:text-gray-400">微信</dt><dd class="break-all text-gray-900 dark:text-white">{{ form.wechat }}</dd></div>
              <div v-if="form.email" class="flex justify-between gap-4"><dt class="text-gray-500 dark:text-gray-400">邮箱</dt><dd class="break-all text-gray-900 dark:text-white">{{ form.email }}</dd></div>
            </dl>
          </div>
          <div class="border-t border-gray-100 px-6 py-3 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">运营主体　{{ tenant.name }}</div>
        </div>
      </div>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useReseller, type Brand } from '@/composables/useReseller'
import { url } from './format'
import { useAction } from './useAction'
import { RECHARGE_URL_MAX_LENGTH, resellerRechargeUrl } from '@/utils/resellerRecharge'

const { tenant, change } = useReseller()
const { busy, error, run } = useAction()
const form = reactive<Brand & { rechargeUrl: string }>({name:'',logo:'',announcement:'',qq:'',wechat:'',email:'',...tenant.value?.brand,rechargeUrl:tenant.value?.brand.rechargeUrl ?? ''})
const rechargeStatus = computed(() => !form.rechargeUrl ? '隐藏' : resellerRechargeUrl(form.rechargeUrl) ? '显示' : '地址无效')
const tab = ref<'basic'|'notice'|'contact'>('basic')
const tabs = [{key:'basic',label:'基础配置'},{key:'notice',label:'网站公告'},{key:'contact',label:'联系方式配置'}] as const
const rechargeError = ref('')
const saved = ref(false)
const file = ref<HTMLInputElement>()
const logoError = ref('')
const uploading = ref(false)
const initial = computed(() => Array.from(form.name || '代')[0]?.toUpperCase())
function clearLogo() { form.logo = ''; saved.value = false; logoError.value = ''; if (file.value) file.value.value = '' }
function readLogo(e: Event) {
  const input = e.target as HTMLInputElement
  const blob = input.files?.[0]
  if (!blob) return
  saved.value = false
  logoError.value = ''
  if (!['image/png','image/jpeg','image/webp'].includes(blob.type) || blob.size > 450 * 1024) {
    logoError.value = '请选择 450 KB 以内的 PNG、JPEG 或 WebP。'; input.value = ''; return
  }
  uploading.value = true
  const reader = new FileReader()
  reader.onload = () => { form.logo = String(reader.result || ''); uploading.value = false }
  reader.onerror = () => { logoError.value = 'Logo 读取失败，请重新选择。'; uploading.value = false }
  reader.readAsDataURL(blob)
}
function save() {
  saved.value = false
  const raw = form.rechargeUrl.trim()
  const rechargeUrl = resellerRechargeUrl(raw)
  if (raw && !rechargeUrl) {
    rechargeError.value = '请输入完整的 HTTPS 网页地址。'
    return
  }
  rechargeError.value = ''
  return run(async () => { await change('/brand', 'PUT', { ...form, rechargeUrl }); saved.value = true })
}
</script>

