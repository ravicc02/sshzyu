<template>
  <AppLayout>
    <section v-if="storefrontRechargeUrl" class="tenant-recharge">
      <div class="tenant-recharge-bar">
        <p class="tenant-recharge-hint">{{ t('storefrontRecharge.buyHint') }}</p>
        <div class="tenant-recharge-links">
          <a :href="storefrontRechargeUrl" target="_blank" rel="noopener noreferrer" class="btn btn-secondary min-h-[44px]">
            {{ t('customPage.openInNewTab') }}
          </a>
          <RouterLink to="/redeem" class="btn btn-primary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
        </div>
      </div>
      <div class="tenant-recharge-shell">
        <iframe :src="embedUrl" :title="t('storefrontRecharge.frameTitle')" class="tenant-recharge-frame" allowfullscreen></iframe>
        <div v-if="showHint" class="tenant-recharge-blank" role="status">
          <span>{{ t('customPage.embedBlankHint') }}</span>
          <a :href="storefrontRechargeUrl" target="_blank" rel="noopener noreferrer">{{ t('customPage.openInNewTab') }}</a>
        </div>
      </div>
    </section>
    <section v-else class="tenant-recharge-empty">
      <p>{{ t('storefrontRecharge.contactHint') }}</p>
      <RouterLink to="/redeem" class="btn btn-primary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { storefrontRechargeUrl } from '@/composables/useReseller'
import { rechargeEmbedUrl } from '@/utils/resellerRecharge'
import { computed } from 'vue'

const { t } = useI18n()
const embedUrl = computed(() => rechargeEmbedUrl(storefrontRechargeUrl.value))
// wzyp 走同源代理嵌入（直嵌被 WAF 挑战挡成空白）；6 秒后给一条不挡内容的兜底提示。
const showHint = ref(false)
let hintTimer: ReturnType<typeof setTimeout> | null = null
onMounted(() => { hintTimer = setTimeout(() => { showHint.value = true }, 6000) })
onUnmounted(() => { if (hintTimer) clearTimeout(hintTimer) })
</script>

<style scoped>
.tenant-recharge { display: grid; gap: 12px; max-width: 1120px; margin-inline: auto; }
.tenant-recharge-bar { display: flex; flex-wrap: wrap; gap: 12px; align-items: center; justify-content: space-between; }
.tenant-recharge-hint { font-size: 13px; color: var(--workspace-muted, #6b7280); }
.tenant-recharge-links { display: flex; gap: 12px; align-items: center; }
.tenant-recharge-shell { position: relative; }
.tenant-recharge-frame { display: block; width: 100%; height: min(78vh, 900px); border: 1px solid var(--workspace-divider); border-radius: 12px; background: #fff; }
.tenant-recharge-blank { position: absolute; bottom: 12px; left: 50%; transform: translateX(-50%); display: flex; gap: 8px; align-items: center; white-space: nowrap; padding: 8px 16px; border-radius: 999px; background: rgba(17, 24, 39, .88); color: #fff; font-size: 12px; box-shadow: 0 8px 24px rgba(0,0,0,.25); }
.tenant-recharge-blank a { font-weight: 600; text-decoration: underline; text-underline-offset: 2px; }
.tenant-recharge-empty { display: grid; gap: 16px; justify-items: center; padding: 64px 24px; text-align: center; font-size: 14px; color: var(--workspace-muted, #6b7280); }
</style>
