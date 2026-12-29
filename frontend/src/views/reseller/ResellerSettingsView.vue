<template>
  <template v-if="tenant">
  <header class="rp-page-head"><div><h1>店铺设置</h1></div>
    <div class="rp-actions"><a v-if="url(tenant.domain)" class="rp-button rp-primary" :href="url(tenant.domain)" target="_blank" rel="noopener">访问店铺 ↗</a></div></header>
  <div class="rp-tabs" role="tablist" aria-label="店铺设置分组">
    <button v-for="t in tabs" :key="t.key" type="button" role="tab" class="rp-tab" :aria-selected="tab===t.key" @click="tab=t.key">{{ t.label }}</button>
  </div>
  <div class="rp-split rp-store-edit">
    <form class="rp-form rp-card" @submit.prevent="save" @input="saved = false">
      <div><h2>{{ tab==='basic' ? '品牌信息' : tab==='notice' ? '网站公告' : '联系方式' }}</h2><p class="rp-card-sub">{{ tab==='basic' ? '保存后同步生效。' : tab==='notice' ? '显示在客户总览。' : '展示给子站客户。' }}</p></div>
      <label v-if="tab==='basic'" class="rp-field">站名<input v-model.trim="form.name" placeholder="代理店铺" maxlength="60" /></label>
      <div v-if="tab==='basic'" class="rp-field"><label for="store-logo">店铺 Logo</label><input id="store-logo" ref="file" type="file" accept="image/png,image/jpeg,image/webp" @change="readLogo" />
        <div class="rp-actions"><span class="rp-hint">PNG、JPEG、WebP，最大 450 KB。</span><button v-if="form.logo" class="rp-link" type="button" @click="clearLogo">移除 Logo</button></div>
      </div>
      <label v-if="tab==='notice'" class="rp-field">公告内容<textarea v-model.trim="form.announcement" rows="4" maxlength="600" placeholder="显示在客户总览" /></label>
      <div v-if="tab==='basic'" class="rp-recharge-settings">
        <label class="rp-field">
          充值网页地址
          <input v-model.trim="form.rechargeUrl" type="text" inputmode="url" autocomplete="off" spellcheck="false"
            :maxlength="RECHARGE_URL_MAX_LENGTH" placeholder="https://shop.example.com/recharge"
            aria-describedby="rp-recharge-hint rp-recharge-error" :aria-invalid="!!rechargeError" @input="rechargeError = ''" />
        </label>
        <p id="rp-recharge-hint" class="rp-hint mt-2">HTTPS 网址，留空隐藏充值页。</p>
        <p id="rp-recharge-error" class="rp-error mt-2" :role="rechargeError ? 'alert' : undefined">{{ rechargeError }}</p>
      </div>
      <fieldset v-if="tab==='contact'" class="rp-form rp-contacts">
        <label class="rp-field">QQ<input v-model.trim="form.qq" maxlength="60" /></label>
        <label class="rp-field">微信<input v-model.trim="form.wechat" maxlength="60" /></label>
        <label class="rp-field">邮箱<input v-model.trim="form.email" type="email" maxlength="120" /></label>
      </fieldset>
      <div class="rp-save-bar"><button class="rp-button rp-primary" :disabled="busy || uploading" type="submit">保存更改</button><span v-if="saved" class="rp-ok" role="status">已保存，客户刷新子站后可见。</span></div>
      <p v-if="logoError || error" class="rp-error" role="alert">{{ logoError || error }}</p>
    </form>
    <section class="rp-store-preview">
      <div class="rp-section-head"><h2>子站预览</h2><a v-if="url(tenant.domain)" :href="url(tenant.domain)" target="_blank" class="rp-link" rel="noopener">打开子站</a><RouterLink v-else-if="!tenant.domain" to="/reseller/domain" class="rp-link">去绑定域名</RouterLink></div>
      <div class="rp-store-card">
        <div class="rp-store-bar rp-wrap">{{ tenant.domain || '尚未绑定域名' }}</div>
        <div class="rp-store-content">
          <div class="rp-brand-line"><img v-if="form.logo" :src="form.logo" alt="店铺 Logo" /><span v-else class="rp-brand-mark" aria-hidden="true">{{ initial }}</span><h3 class="rp-wrap">{{ form.name || '代理店铺' }}</h3></div>
          <div v-if="form.announcement" class="rp-store-note"><h3>公告</h3><p>{{ form.announcement }}</p></div>
          <dl class="rp-facts rp-store-contact">
            <div><dt>充值入口</dt><dd>{{ rechargeStatus }}</dd></div>
            <div v-if="form.qq"><dt>QQ</dt><dd>{{ form.qq }}</dd></div>
            <div v-if="form.wechat"><dt>微信</dt><dd>{{ form.wechat }}</dd></div>
            <div v-if="form.email"><dt>邮箱</dt><dd>{{ form.email }}</dd></div>
          </dl>
        </div>
        <footer class="rp-store-footer rp-wrap">运营主体　{{ tenant.name }}</footer>
      </div>
    </section>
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

<style scoped>
.rp-store-edit { gap:clamp(20px,4vw,48px); }
.rp-store-edit form > h2 { margin-bottom: 3px; }
.rp-recharge-settings { border-top: 1px solid var(--rp-line); padding-top: 14px; }
.rp-recharge-settings .rp-error:empty { display: none; }
.rp-contacts { margin: 0; padding: 8px 0 0; border-top: 1px solid var(--rp-line); grid-template-columns:repeat(2,minmax(0,1fr)); }
.rp-contacts legend { padding-right:8px; font-weight: 620; }
.rp-contacts > label:last-child { grid-column:1/-1; }
.rp-store-card { background:var(--rp-bg); border:1px solid var(--rp-line); border-radius:8px; overflow:hidden; }
.rp-store-bar,.rp-store-footer { padding:10px 15px; color:var(--rp-muted); font:12px/1.6 ui-monospace,monospace; }
.rp-store-bar { border-bottom:1px solid var(--rp-line); }
.rp-store-footer { border-top:1px solid var(--rp-line); }
.rp-store-content { padding:24px 18px; }
.rp-store-preview h3.rp-wrap { font-size: 22px; }
.rp-brand-line { display:flex; align-items:center; gap:12px; }
.rp-brand-line > :is(img,span) { width:44px; height:44px; border-radius:8px; object-fit:contain; flex:none; }
.rp-brand-mark { display:grid; place-items:center; color:var(--rp-accent); background:var(--rp-soft); font-size:21px; font-weight:600; }
.rp-store-note { margin-top:17px; padding:12px; background:var(--rp-soft); border-radius:9px; }
.rp-store-note p { color:var(--rp-muted); white-space:pre-wrap; overflow-wrap:anywhere; font-size:13px; margin-top:5px; }
.rp-store-contact { margin-top:16px; }
@media (max-width:720px) { .rp-contacts { grid-template-columns:1fr; } }
</style>
