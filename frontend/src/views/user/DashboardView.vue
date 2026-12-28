<template>
  <AppLayout>
    <div class="user-dashboard">
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <section v-if="isStorefront" class="grid items-start gap-5 md:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
          <div class="min-w-0 space-y-3 break-words">
            <p v-if="site.brand?.announcement" class="whitespace-pre-wrap text-sm leading-6">{{ site.brand.announcement }}</p>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t(storefrontRechargeUrl ? 'storefrontRecharge.buyHint' : 'storefrontRecharge.contactHint') }} {{ app.contactInfo }}</p>
            <div class="flex flex-wrap gap-3">
              <RouterLink v-if="storefrontRechargeUrl" class="btn btn-primary" to="/recharge">{{ t('nav.recharge') }}</RouterLink>
              <RouterLink class="btn" :class="storefrontRechargeUrl ? 'btn-secondary' : 'btn-primary'" to="/redeem">{{ t('storefrontRecharge.redeemAction') }}</RouterLink>
              <RouterLink class="btn btn-secondary" to="/keys">创建 API 密钥</RouterLink>
            </div>
          </div>
          <div class="space-y-2 text-sm">
            <h2 class="font-semibold">可用分组与零售倍率</h2>
            <div v-for="g in groups" :key="g.id" class="flex justify-between gap-4 border-b border-gray-100 py-2 dark:border-dark-700"><span class="break-all">{{ g.name }}</span><span class="tabular-nums">{{ g.rate_multiplier }}×</span></div>
            <p v-if="!groups.length">暂无可用分组，请联系店铺客服。</p>
          </div>
        </section>
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas">
          <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
        </UserDashboardStats>
        <div class="dashboard-activity-grid">
          <div class="min-w-0"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
          <div class="min-w-0"><UserDashboardQuickActions /></div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'; import { useAuthStore } from '@/stores/auth'; import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'; import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'; import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'; import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { getMyPlatformQuotas } from '@/api/user'
import { isStorefront, site, storefrontRechargeUrl } from '@/composables/useResellerMock'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { userGroupsAPI } from '@/api/groups'
import type { Group } from '@/types'
import { formatDateLocalInput } from '@/utils/format'

const { t } = useI18n()
const authStore = useAuthStore(); const user = computed(() => authStore.user)
const app = useAppStore()
const groups = ref<Group[]>([])
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatDateLocalInput(new Date())); const granularity = ref('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
const loadCharts = async () => { loadingCharts.value = true; try { const res = await Promise.all([usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }), usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })]); trendData.value = res[0].trend || []; modelStats.value = res[1].models || [] } catch (error) { console.error('Failed to load charts:', error) } finally { loadingCharts.value = false } }
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const loadPlatformQuotas = async () => { try { const data = await getMyPlatformQuotas(); platformQuotas.value = data.platform_quotas ?? [] } catch (error) { console.warn('Failed to load platform quotas:', error); platformQuotas.value = [] } }
const refreshAll = () => { loadStats(); loadCharts(); loadRecent(); loadPlatformQuotas() }

onMounted(() => {
  refreshAll()
  if (isStorefront.value) void userGroupsAPI.getAvailable().then(rows => { groups.value = rows }).catch(() => app.showError('读取分组失败'))
})
</script>
