<template>
  <div class="workspace-shell min-h-screen" :class="{ 'tenant-site': isStorefront, 'reseller-workspace': route.meta.reseller }">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content Area -->
    <div
      class="workspace-body relative"
      :class="{ 'workspace-body-collapsed': sidebarCollapsed }"
    >
      <!-- Header -->
      <AppHeader />

      <!-- Main Content -->
      <main class="workspace-content min-w-0">
        <p v-if="isStorefront && site.status !== 'active'" role="status" class="mb-6 text-sm text-amber-700 dark:text-amber-300">站点维护中，API 密钥暂停服务。账号余额和用量记录保留。</p>
        <slot />
        <footer v-if="isStorefront" class="mt-10 border-t border-gray-200 pt-5 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">运营主体　{{ site.owner }}　·　本地模拟</footer>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import '@/styles/workspace-shell.css'
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { isPreview, isStorefront, site } from '@/composables/useResellerMock'
import { useRoute } from 'vue-router'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')

const route = useRoute()

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: !isPreview.value && !route.meta.reseller
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>
