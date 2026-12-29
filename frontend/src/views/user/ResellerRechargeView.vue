<template>
  <AppLayout>
    <section v-if="storefrontRechargeUrl" class="tenant-recharge">
      <div class="tenant-recharge-actions">
        <div><p class="tenant-recharge-note">{{ t('storefrontRecharge.buyHint') }}</p>
          <p class="tenant-recharge-disclaimer">{{ t('storefrontRecharge.disclaimer') }}</p></div>
        <div class="tenant-recharge-links">
          <RouterLink to="/redeem" class="btn btn-secondary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
          <a :href="storefrontRechargeUrl" target="_blank" rel="noopener noreferrer" class="tenant-recharge-link">
            {{ t('storefrontRecharge.openAction') }}
          </a>
        </div>
      </div>
      <iframe
        :key="storefrontRechargeUrl"
        :src="storefrontRechargeUrl"
        :title="t('storefrontRecharge.frameTitle')"
        class="tenant-recharge-frame"
        sandbox="allow-forms allow-scripts allow-popups allow-popups-to-escape-sandbox"
        referrerpolicy="no-referrer"
      ></iframe>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { storefrontRechargeUrl } from '@/composables/useReseller'

const { t } = useI18n()
</script>

<style scoped>
.tenant-recharge-disclaimer { margin-top: 4px; font-size: 13px; color: var(--workspace-ink); }
.tenant-recharge { max-width: 1120px; margin-inline: auto; }
.tenant-recharge-actions { display: grid; gap: 12px; margin-bottom: 16px; }
.tenant-recharge-note { color: var(--workspace-muted); font-size: 14px; line-height: 1.6; }
.tenant-recharge-frame { display: block; width: 100%; height: clamp(480px, 74dvh, 850px); border: 1px solid var(--workspace-divider); border-radius: 8px; background: var(--workspace-surface); }
.tenant-recharge-links { display: flex; flex-wrap: wrap; gap: 4px 16px; align-items: center; }
.tenant-recharge-link { display: inline-flex; min-height: 44px; align-items: center; color: var(--workspace-accent); font-size: 13px; font-weight: 600; text-underline-offset: 3px; }
.tenant-recharge-link:hover { text-decoration: underline; }
@media (max-width: 639px) {
  .tenant-recharge-frame { height: clamp(460px, 71dvh, 720px); }
}
</style>
