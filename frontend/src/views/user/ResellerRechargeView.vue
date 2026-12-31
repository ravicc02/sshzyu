<template>
  <AppLayout>
    <div v-if="storefrontRechargeUrl" class="custom-page-layout">
      <div class="card flex-1 min-h-0 overflow-hidden">
        <div class="custom-embed-shell">
          <a
            :href="storefrontRechargeUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="btn btn-secondary btn-sm custom-open-fab"
          >
            <Icon name="externalLink" size="sm" class="mr-1.5" :stroke-width="2" />
            {{ t('customPage.openInNewTab') }}
          </a>
          <iframe
            :src="storefrontRechargeUrl"
            :title="t('storefrontRecharge.frameTitle')"
            class="custom-embed-frame"
            allowfullscreen
          ></iframe>
        </div>
      </div>
    </div>
    <section v-else class="tenant-recharge-empty">
      <p>{{ t('storefrontRecharge.contactHint') }}</p>
      <RouterLink to="/redeem" class="btn btn-primary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { storefrontRechargeUrl } from '@/composables/useReseller'
const { t } = useI18n()
// 与主站充值中心同一机制：直接 iframe 嵌入充值站（用户自己 IP 加载），新窗口按钮兜底。
</script>

<style scoped>
.custom-page-layout {
  @apply flex flex-col;
  height: calc(100vh - 64px - 4rem);
}
.custom-embed-shell {
  @apply relative;
  @apply h-full w-full overflow-hidden rounded-2xl;
  @apply bg-gradient-to-b from-gray-50 to-white dark:from-dark-900 dark:to-dark-950;
  @apply p-0;
}
.custom-open-fab {
  @apply absolute right-3 top-3 z-10;
  @apply shadow-sm backdrop-blur supports-[backdrop-filter]:bg-white/80 dark:supports-[backdrop-filter]:bg-dark-800/80;
}
.custom-embed-frame {
  display: block;
  margin: 0;
  width: 100%;
  height: 100%;
  border: 0;
  border-radius: 0;
  box-shadow: none;
  background: transparent;
}
.tenant-recharge-empty { display: grid; gap: 16px; justify-items: center; padding: 64px 24px; text-align: center; font-size: 14px; color: var(--workspace-muted, #6b7280); }
</style>
