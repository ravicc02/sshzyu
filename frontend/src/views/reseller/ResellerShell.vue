<template>
  <AppLayout>
    <div class="rp-page">
      <div v-if="!route.meta.requiresAdmin && !account" class="rp-panel rp-empty" role="status">
        <p>{{ loadError || '正在读取代理信息…' }}</p>
        <button v-if="loadError" type="button" class="rp-button" @click="retry">重新读取</button>
      </div>
      <RouterView v-else :key="route.path" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useReseller } from '@/composables/useReseller'
import './reseller.css'

const route = useRoute()
const router = useRouter()
const { account, tenant, load, loadError } = useReseller()
async function retry() {
  await load(true)
  if (tenant.value && route.path === '/reseller') await router.replace('/reseller/overview')
}
</script>
