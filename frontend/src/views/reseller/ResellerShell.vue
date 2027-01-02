<template>
  <AppLayout>
    <div v-if="!route.meta.requiresAdmin && (!ready || loadError)" class="card p-10 text-center" role="status">
      <p class="text-sm text-gray-500 dark:text-gray-400">{{ loadError || '正在读取代理信息…' }}</p>
      <button v-if="loadError" type="button" class="btn btn-secondary mt-4" @click="retry">重新读取</button>
    </div>
    <RouterView v-else :key="route.path" />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useReseller } from '@/composables/useReseller'

const route = useRoute()
const router = useRouter()
const { account, shopId, loadIdentity, load, loadError } = useReseller()
const ready = ref(false)
let revision = 0
async function display() {
  const ticket = ++revision
  ready.value = false
  if (route.meta.requiresAdmin || loadError.value) return
  const pricing = route.path === '/reseller/pricing'
  if (!pricing) await load(true)
  if (ticket === revision) ready.value = pricing ? !!shopId.value : !!account.value
}
watch(() => route.path, display, { immediate: true })
async function retry() {
  await loadIdentity(true)
  if (loadError.value) return
  if (shopId.value && route.path === '/reseller') await router.replace('/reseller/overview')
  else if (!shopId.value && route.path !== '/reseller') await router.replace('/reseller')
  else await display()
}
</script>
