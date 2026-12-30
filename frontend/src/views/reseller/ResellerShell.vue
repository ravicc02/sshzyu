<template>
  <AppLayout>
    <div v-if="!route.meta.requiresAdmin && !account" class="card p-10 text-center" role="status">
      <p class="text-sm text-gray-500 dark:text-gray-400">{{ loadError || '正在读取代理信息…' }}</p>
      <button v-if="loadError" type="button" class="btn btn-secondary mt-4" @click="retry">重新读取</button>
    </div>
    <RouterView v-else :key="route.path" />
  </AppLayout>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useReseller } from '@/composables/useReseller'

const route = useRoute()
const router = useRouter()
const { account, tenant, load, loadError } = useReseller()
async function retry() {
  await load(true)
  if (tenant.value && route.path === '/reseller') await router.replace('/reseller/overview')
}
</script>
