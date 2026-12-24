<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <!-- Page header -->
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('userSubscriptions.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('userSubscriptions.description') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary min-h-[40px]"
          :disabled="loading"
          @click="loadSubscriptions"
        >
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
          <span class="ml-1.5">{{ t('common.refresh') }}</span>
        </button>
      </div>

      <!-- Loading skeleton -->
      <div
        v-if="loading && subscriptions.length === 0"
        class="grid gap-5 lg:grid-cols-2"
        aria-busy="true"
        data-test="subscriptions-loading"
      >
        <div
          v-for="i in 2"
          :key="i"
          class="animate-pulse space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800"
        >
          <div class="flex items-center gap-3">
            <div class="h-11 w-11 rounded-xl bg-gray-200 dark:bg-dark-700" />
            <div class="flex-1 space-y-2">
              <div class="h-4 w-2/5 rounded bg-gray-200 dark:bg-dark-700" />
              <div class="h-3 w-3/5 rounded bg-gray-100 dark:bg-dark-700/60" />
            </div>
          </div>
          <div v-for="j in 3" :key="j" class="space-y-2">
            <div class="h-3 w-1/3 rounded bg-gray-100 dark:bg-dark-700/60" />
            <div class="h-2 rounded-full bg-gray-100 dark:bg-dark-700/60" />
          </div>
        </div>
      </div>

      <!-- Error state (distinct from empty) -->
      <div
        v-else-if="loadError && subscriptions.length === 0"
        class="card p-12 text-center"
        role="alert"
        data-test="subscriptions-error"
      >
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-red-50 dark:bg-red-900/20">
          <Icon name="exclamationCircle" size="xl" class="text-red-500 dark:text-red-400" />
        </div>
        <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('userSubscriptions.failedToLoad') }}
        </h3>
        <p class="mx-auto max-w-sm text-sm text-gray-500 dark:text-dark-400">
          {{ t('userSubscriptions.failedToLoadDesc') }}
        </p>
        <button type="button" class="btn btn-primary mt-5 min-h-[44px]" @click="loadSubscriptions">
          {{ t('userSubscriptions.retry') }}
        </button>
      </div>

      <!-- Empty state -->
      <div v-else-if="subscriptions.length === 0" class="card p-12 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700">
          <Icon name="creditCard" size="xl" class="text-gray-400" />
        </div>
        <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('userSubscriptions.noActiveSubscriptions') }}
        </h3>
        <p class="mx-auto max-w-sm text-sm text-gray-500 dark:text-dark-400">
          {{ t('userSubscriptions.noActiveSubscriptionsDesc') }}
        </p>
        <button
          type="button"
          class="btn btn-primary mt-5 min-h-[44px]"
          @click="router.push({ path: '/purchase', query: { tab: 'subscription' } })"
        >
          {{ t('userSubscriptions.browsePlans') }}
        </button>
      </div>

      <!-- Subscriptions grid -->
      <div v-else class="grid items-start gap-5 lg:grid-cols-2">
        <article
          v-for="subscription in subscriptions"
          :key="subscription.id"
          class="overflow-hidden rounded-2xl border bg-white shadow-sm transition-shadow hover:shadow-md dark:bg-dark-800"
          :class="platformBorderClass(subscription.group?.platform || '')"
          data-test="subscription-card"
        >
          <!-- Header -->
          <header class="border-b border-gray-100 p-5 pb-4 dark:border-dark-700">
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-start gap-3">
                <span
                  class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-700"
                  aria-hidden="true"
                >
                  <ModelIcon :model="platformIconModel(subscription.group?.platform || '')" size="24px" />
                </span>
                <div class="min-w-0">
                  <h2 class="break-words text-base font-semibold leading-snug text-gray-900 dark:text-white">
                    {{ subscription.group?.name || `Group #${subscription.group_id}` }}
                  </h2>
                  <div class="mt-1.5 flex flex-wrap items-center gap-1.5">
                    <span :class="['rounded-md border px-2 py-0.5 text-[11px] font-medium', platformBadgeClass(subscription.group?.platform || '')]">
                      {{ platformLabel(subscription.group?.platform || '') }}
                    </span>
                    <span class="rounded-md bg-gray-100 px-2 py-0.5 text-[11px] font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                      {{ t('payment.planCard.rate') }} ×{{ subscription.group?.rate_multiplier ?? 1 }}
                    </span>
                    <span
                      v-if="subscriptionHasPeakRate(subscription)"
                      class="rounded-md bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                    >
                      {{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(subscription) }}
                    </span>
                  </div>
                  <p v-if="subscription.group?.description" class="mt-2 break-words text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                    {{ subscription.group.description }}
                  </p>
                </div>
              </div>
              <span
                :class="[
                  'shrink-0 rounded-full px-2.5 py-1 text-xs font-medium',
                  subscription.status === 'active'
                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                    : subscription.status === 'expired'
                      ? 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
                      : subscription.status === 'suspended'
                        ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
                        : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                ]"
              >
                {{ t(`userSubscriptions.status.${subscription.status}`) }}
              </span>
            </div>

            <!-- Expiry + renew -->
            <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-gray-50 px-3.5 py-2.5 dark:bg-dark-700/50">
              <div class="min-w-0 text-sm">
                <span class="text-gray-500 dark:text-dark-400">{{ t('userSubscriptions.expires') }}：</span>
                <span
                  v-if="subscription.expires_at"
                  class="break-words font-medium"
                  :class="getExpirationClass(subscription.expires_at)"
                >
                  {{ formatExpirationDate(subscription.expires_at) }}
                </span>
                <span v-else class="font-medium text-gray-700 dark:text-gray-300">
                  {{ t('userSubscriptions.noExpiration') }}
                </span>
              </div>
              <button
                v-if="subscription.status === 'active' || subscription.status === 'expired'"
                type="button"
                :class="['min-h-[40px] shrink-0 rounded-lg px-4 py-2 text-sm font-semibold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40', platformButtonClass(subscription.group?.platform || '')]"
                @click="router.push({ path: '/purchase', query: { tab: 'subscription', group: String(subscription.group_id) } })"
              >
                {{ t('payment.renewNow') }}
              </button>
            </div>
          </header>

          <!-- Base limits + available models -->
          <div class="space-y-4 p-5 pt-4">
            <section v-if="baseWindows(subscription).length > 0" :aria-label="t('userSubscriptions.baseLimits')">
              <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-gray-400 dark:text-gray-500">
                {{ t('userSubscriptions.baseLimits') }}
              </h3>
              <div class="space-y-3.5">
                <!-- Hover / tap / focus a quota bar to see that window's
                     available-model limits and usage in a popover. -->
                <AvailableModelsPopover
                  v-for="window in baseWindows(subscription)"
                  :key="window.key"
                  :limits="subscription.model_limits ?? []"
                  :kind="window.kind"
                  :window="window.window"
                  :disabled="!hasAvailableModelsFor(subscription, window)"
                  :aria-label="`${window.label} · ${t('subscriptionModelLimits.viewDetails')}`"
                >
                <div class="space-y-1.5" data-test="quota-bar-row">
                  <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
                    <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ window.label }}</span>
                    <span class="text-sm tabular-nums text-gray-500 dark:text-dark-400">
                      {{ window.usedLabel }} / {{ window.limitLabel }}
                      <span class="ml-1 text-xs text-gray-400 dark:text-gray-500">({{ Math.round(window.percent) }}%)</span>
                    </span>
                  </div>
                  <div
                    class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600"
                    role="progressbar"
                    :aria-label="window.label"
                    :aria-valuenow="Math.round(Math.min(window.percent, 100))"
                    aria-valuemin="0"
                    aria-valuemax="100"
                  >
                    <div
                      class="h-full rounded-full transition-[width] duration-300"
                      :class="getProgressBarClass(window.percent)"
                      :style="{ width: `${Math.min(window.percent, 100)}%` }"
                    />
                  </div>
                  <p v-if="window.resetLabel" class="text-xs text-gray-400 dark:text-gray-500">
                    {{ window.resetLabel }}
                  </p>
                </div>
                </AvailableModelsPopover>
              </div>
            </section>

            <!-- Compact available-models summary, directly under the base limits -->
            <ModelLimitsPanel
              v-if="subscription.model_limits?.length"
              :limits="subscription.model_limits"
              :group="subscription.group"
            />

            <!-- Unlimited -->
            <div
              v-if="baseWindows(subscription).length === 0 && !subscription.model_limits?.length"
              class="flex items-center justify-center rounded-xl bg-gradient-to-r from-emerald-50 to-teal-50 py-6 dark:from-emerald-900/20 dark:to-teal-900/20"
            >
              <div class="flex items-center gap-3">
                <span class="text-4xl leading-none text-emerald-600 dark:text-emerald-400" aria-hidden="true">∞</span>
                <div>
                  <p class="text-sm font-medium text-emerald-700 dark:text-emerald-300">
                    {{ t('userSubscriptions.unlimited') }}
                  </p>
                  <p class="text-xs text-emerald-600/70 dark:text-emerald-400/70">
                    {{ t('userSubscriptions.unlimitedDesc') }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </article>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import subscriptionsAPI from '@/api/subscriptions'
import type { UserSubscription } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import ModelLimitsPanel from '@/components/subscription/ModelLimitsPanel.vue'
import AvailableModelsPopover from '@/components/subscription/AvailableModelsPopover.vue'
import { formatDateTimeToMinute } from '@/utils/format'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import {
  formatModelLimitValue,
  inferModelLimitKind,
  type ModelLimitKind,
  type ModelLimitWindow
} from '@/utils/modelLimits'
import { platformBorderClass, platformBadgeClass, platformButtonClass, platformLabel } from '@/utils/platformColors'
import {
  getExpirationDateRelation,
  getRemainingDurationParts,
  isOneTimeDailyQuota,
  type RemainingDurationParts
} from '@/utils/subscriptionQuota'

const { t, locale } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const subscriptions = ref<UserSubscription[]>([])
const loading = ref(true)
const loadError = ref(false)

/** Representative model name so ModelIcon renders the platform's logo. */
function platformIconModel(platform: string): string {
  switch (platform) {
    case 'openai': return 'gpt'
    case 'anthropic': return 'claude'
    case 'gemini': return 'gemini'
    case 'grok': return 'grok'
    case 'deepseek': return 'deepseek'
    case 'zhipu': return 'glm'
    case 'kimi': return 'kimi'
    case 'minimax': return 'minimax'
    case 'antigravity': return 'gemini'
    default: return platform || '?'
  }
}

function subscriptionHasPeakRate(subscription: UserSubscription): boolean {
  return hasPeakRate(subscription.group)
}

function subscriptionPeakRateLabel(subscription: UserSubscription): string {
  return formatPeakRateWindow(subscription.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

async function loadSubscriptions() {
  try {
    loading.value = true
    loadError.value = false
    subscriptions.value = await subscriptionsAPI.getMySubscriptions()
  } catch (error) {
    console.error('Failed to load subscriptions:', error)
    loadError.value = true
    if (subscriptions.value.length > 0) {
      appStore.showError(t('userSubscriptions.failedToLoad'))
    }
  } finally {
    loading.value = false
  }
}

interface BaseWindow {
  key: string
  kind: ModelLimitKind
  window: ModelLimitWindow
  label: string
  usedLabel: string
  limitLabel: string
  percent: number
  resetLabel?: string
}

/** All configured base-limit windows (USD / token / request) in one list so
 * every kind gets the same label + progress-bar treatment. */
function baseWindows(subscription: UserSubscription): BaseWindow[] {
  const group = subscription.group
  if (!group) return []
  const windows: BaseWindow[] = []
  const kinds: Array<{
    kind: ModelLimitKind
    suffix: string
    labelKeys: Record<'daily' | 'weekly' | 'monthly', string>
    usage: Record<'daily' | 'weekly' | 'monthly', number>
  }> = [
    {
      kind: 'usd',
      suffix: 'limit_usd',
      labelKeys: {
        daily: 'userSubscriptions.daily',
        weekly: 'userSubscriptions.weekly',
        monthly: 'userSubscriptions.monthly'
      },
      usage: {
        daily: subscription.daily_usage_usd || 0,
        weekly: subscription.weekly_usage_usd || 0,
        monthly: subscription.monthly_usage_usd || 0
      }
    },
    {
      kind: 'tokens',
      suffix: 'token_limit',
      labelKeys: {
        daily: 'userSubscriptions.dailyTokens',
        weekly: 'userSubscriptions.weeklyTokens',
        monthly: 'userSubscriptions.monthlyTokens'
      },
      usage: {
        daily: subscription.daily_usage_tokens || 0,
        weekly: subscription.weekly_usage_tokens || 0,
        monthly: subscription.monthly_usage_tokens || 0
      }
    },
    {
      kind: 'requests',
      suffix: 'request_limit',
      labelKeys: {
        daily: 'userSubscriptions.dailyRequests',
        weekly: 'userSubscriptions.weeklyRequests',
        monthly: 'userSubscriptions.monthlyRequests'
      },
      usage: {
        daily: subscription.daily_usage_requests || 0,
        weekly: subscription.weekly_usage_requests || 0,
        monthly: subscription.monthly_usage_requests || 0
      }
    }
  ]
  for (const { kind, suffix, labelKeys, usage } of kinds) {
    for (const window of ['daily', 'weekly', 'monthly'] as const) {
      const limit = group[`${window}_${suffix}` as keyof typeof group] as number | null
      if (!limit) continue
      windows.push({
        key: `${kind}-${window}`,
        kind,
        window,
        label: t(labelKeys[window]),
        usedLabel: formatModelLimitValue(usage[window], kind, locale.value),
        limitLabel: formatModelLimitValue(limit, kind, locale.value),
        percent: (usage[window] / limit) * 100,
        resetLabel: kind === 'usd' ? usdResetLabel(subscription, window) : undefined
      })
    }
  }
  return windows
}

/** Model limits share the group's primary quota unit, so only that
 * unit's quota bars carry the available-models popover. */
function hasAvailableModelsFor(subscription: UserSubscription, window: BaseWindow): boolean {
  return (
    !!subscription.model_limits?.length &&
    window.kind === inferModelLimitKind(subscription.group)
  )
}

function usdResetLabel(
  subscription: UserSubscription,
  window: 'daily' | 'weekly' | 'monthly'
): string | undefined {
  if (window === 'daily') {
    return subscription.daily_window_start ? formatDailyUsageWindow(subscription) : undefined
  }
  const start = window === 'weekly' ? subscription.weekly_window_start : subscription.monthly_window_start
  if (!start) return undefined
  return t('userSubscriptions.resetIn', {
    time: formatResetTime(start, window === 'weekly' ? 168 : 720)
  })
}

function getProgressBarClass(percent: number): string {
  if (percent >= 90) return 'bg-red-500'
  if (percent >= 70) return 'bg-orange-500'
  return 'bg-emerald-500'
}

function formatExpirationDate(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  const relation = getExpirationDateRelation(expires, now)

  if (relation === null) return ''
  if (relation === 'expired') {
    return t('userSubscriptions.status.expired')
  }

  const dateStr = formatDateTimeToMinute(expires)
  if (relation === 'today') {
    return `${dateStr} (${t('common.today')})`
  }
  if (relation === 'tomorrow') {
    return `${dateStr} (${t('common.tomorrow')})`
  }
  return t('userSubscriptions.daysRemaining', { days }) + ` (${dateStr})`
}

function getExpirationClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))

  if (diff <= 0) return 'text-red-600 dark:text-red-400'
  if (days <= 3) return 'text-red-600 dark:text-red-400'
  if (days <= 7) return 'text-orange-600 dark:text-orange-400'
  return 'text-gray-700 dark:text-gray-300'
}

function formatDurationParts(parts: RemainingDurationParts): string {
  if (parts.days > 0) {
    return `${parts.days}d ${parts.hours}h`
  }
  if (parts.hours > 0) {
    return `${parts.hours}h ${parts.minutes}m`
  }
  return `${parts.minutes}m`
}

function formatDailyUsageWindow(subscription: UserSubscription): string {
  if (isOneTimeDailyQuota(subscription) && subscription.expires_at) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    if (!parts) return t('userSubscriptions.windowNotActive')
    return t('userSubscriptions.quotaEndsIn', { time: formatDurationParts(parts) })
  }
  return t('userSubscriptions.resetIn', {
    time: formatResetTime(subscription.daily_window_start, 24)
  })
}

function formatResetTime(windowStart: string | null, windowHours: number): string {
  if (!windowStart) return t('userSubscriptions.windowNotActive')

  const start = new Date(windowStart)
  const end = new Date(start.getTime() + windowHours * 60 * 60 * 1000)
  const parts = getRemainingDurationParts(end)

  return parts ? formatDurationParts(parts) : t('userSubscriptions.windowNotActive')
}

onMounted(() => {
  loadSubscriptions()
})
</script>
