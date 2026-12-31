<template>
  <AppLayout>
    <section v-if="storefrontRechargeUrl" class="tenant-recharge-empty">
      <p>{{ t('customPage.rechargeRedirect') }}</p>
      <div class="tenant-recharge-links">
        <a :href="storefrontRechargeUrl" class="btn btn-primary min-h-[44px]">{{ t('customPage.rechargeOpen') }}</a>
        <RouterLink to="/redeem" class="btn btn-secondary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
      </div>
    </section>
    <section v-else class="tenant-recharge-empty">
      <p>{{ t('storefrontRecharge.contactHint') }}</p>
      <RouterLink to="/redeem" class="btn btn-primary min-h-[44px]">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { storefrontRechargeUrl } from '@/composables/useReseller'

const { t } = useI18n()
// 直接跳转充值站（用户自己 IP），不嵌入不代理。
onMounted(() => {
  if (storefrontRechargeUrl.value) window.location.replace(storefrontRechargeUrl.value)
})
</script>

<style scoped>
.tenant-recharge-links { display: flex; gap: 12px; align-items: center; }
.tenant-recharge-empty { display: grid; gap: 16px; justify-items: center; padding: 64px 24px; text-align: center; font-size: 14px; color: var(--workspace-muted, #6b7280); }
</style>
