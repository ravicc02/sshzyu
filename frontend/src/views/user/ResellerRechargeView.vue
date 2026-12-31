<template>
  <AppLayout>
    <section v-if="storefrontRechargeUrl" class="tenant-recharge">
      <div class="tenant-recharge-card">
        <h2 class="tenant-recharge-title">{{ t('storefrontRecharge.frameTitle') }}</h2>
        <p class="tenant-recharge-desc">{{ t('storefrontRecharge.embedDesc') }}</p>
        <p class="tenant-recharge-desc">{{ t('storefrontRecharge.buyHint') }}</p>
        <p class="tenant-recharge-host">{{ rechargeHost }}</p>
        <div class="tenant-recharge-links">
          <a :href="storefrontRechargeUrl" target="_blank" rel="noopener noreferrer" class="btn btn-primary min-h-[44px]">
            {{ t('storefrontRecharge.openAction') }}
          </a>
          <RouterLink to="/redeem" class="btn btn-secondary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
        </div>
        <p class="tenant-recharge-desc">{{ t('storefrontRecharge.disclaimer') }}</p>
        <iframe :src="storefrontRechargeUrl" class="tenant-recharge-frame" allowfullscreen></iframe>
      </div>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { storefrontRechargeUrl } from '@/composables/useReseller'

const { t } = useI18n()
const rechargeHost = computed(() => {
  try { return new URL(storefrontRechargeUrl.value).host } catch { return '' }
})
</script>

<style scoped>
.tenant-recharge { max-width: 1120px; margin-inline: auto; }
.tenant-recharge-card { display: grid; gap: 12px; justify-items: center; padding: 48px 24px; text-align: center; border: 1px solid var(--workspace-divider); border-radius: 8px; background: var(--workspace-surface); }
.tenant-recharge-title { font-size: 18px; font-weight: 600; }
.tenant-recharge-desc { max-width: 480px; font-size: 14px; color: var(--workspace-muted, #6b7280); }
.tenant-recharge-host { font-size: 12px; color: var(--workspace-muted, #9ca3af); word-break: break-all; }
.tenant-recharge-frame { width: 100%; height: min(78vh, 900px); border: 0; border-radius: 8px; background: #fff; }
.tenant-recharge-links { display: flex; flex-wrap: wrap; gap: 12px; align-items: center; justify-content: center; margin-top: 8px; }
</style>
