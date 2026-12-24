<template>
  <section
    v-if="limits.length > 0"
    class="overflow-hidden rounded-xl border border-gray-200/80 bg-gray-50/60 dark:border-dark-700 dark:bg-dark-700/30"
    data-test="model-limits-panel"
  >
    <!-- Entry row: core summary (count, logos, worst usage) stays visible
         even when the detail list is collapsed. -->
    <button
      type="button"
      class="flex min-h-[44px] w-full items-center gap-3 px-3.5 py-2.5 text-left transition-colors hover:bg-gray-100/70 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500/40 dark:hover:bg-dark-700/60"
      :aria-expanded="expanded"
      :aria-label="expanded ? t('subscriptionModelLimits.collapse') : t('subscriptionModelLimits.expand')"
      data-test="model-limits-toggle"
      @click="expanded = !expanded"
    >
      <span class="text-sm font-semibold text-gray-800 dark:text-gray-100">
        {{ t('subscriptionModelLimits.title') }}
      </span>
      <span class="rounded-full bg-white px-2 py-0.5 text-[11px] font-medium text-gray-600 ring-1 ring-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:ring-dark-600">
        {{ t('subscriptionModelLimits.count', { count: limits.length }) }}
      </span>
      <span class="flex min-w-0 flex-1 items-center gap-1.5" aria-hidden="true">
        <span
          v-for="limit in limits.slice(0, 5)"
          :key="limit.model"
          class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800"
          :title="limit.model"
        >
          <ModelIcon v-if="modelProviderInfo(limit.model).known" :model="limit.model" size="14px" />
          <span v-else class="text-[9px] font-semibold text-gray-600 dark:text-gray-300">
            {{ modelProviderInfo(limit.model).label.slice(0, 2) }}
          </span>
        </span>
        <span v-if="limits.length > 5" class="text-[11px] text-gray-500 dark:text-gray-400">
          +{{ limits.length - 5 }}
        </span>
      </span>
      <span
        v-if="maxPercent > 0"
        class="shrink-0 text-xs font-medium"
        :class="maxPercent >= 90 ? 'text-red-600 dark:text-red-400' : maxPercent >= 70 ? 'text-orange-600 dark:text-orange-400' : 'text-gray-500 dark:text-gray-400'"
      >
        {{ t('subscriptionModelLimits.maxUsage', { percent: Math.round(maxPercent) }) }}
      </span>
      <Icon
        name="chevronDown"
        size="sm"
        class="shrink-0 text-gray-400 transition-transform duration-200"
        :class="expanded ? 'rotate-180' : ''"
      />
    </button>

    <div v-if="expanded" class="space-y-3 border-t border-gray-200/80 px-3.5 py-3 dark:border-dark-700">
      <article
        v-for="limit in limits"
        :key="limit.model"
        class="rounded-lg bg-white p-3 ring-1 ring-gray-200/70 dark:bg-dark-800 dark:ring-dark-700"
        data-test="model-limit-row"
      >
        <ModelProviderBadge :model="limit.model" :size="compact ? 32 : 36" />
        <div class="mt-3 space-y-2.5">
          <div v-for="window in MODEL_LIMIT_WINDOWS" :key="window" class="space-y-1">
            <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5 text-xs">
              <span class="font-medium text-gray-600 dark:text-gray-300">
                {{ t(`subscriptionModelLimits.${window}`) }}
                <span class="ml-1 font-normal text-gray-400 dark:text-gray-500">
                  {{ t(`subscriptionModelLimits.unit.${kind}`) }}
                </span>
              </span>
              <span class="tabular-nums text-gray-700 dark:text-gray-200">
                <template v-if="limit[`${window}_limit`] != null">
                  {{ t('subscriptionModelLimits.usageOf', {
                    used: formatModelLimitValue(limit[`${window}_usage`], kind, locale),
                    limit: formatModelLimitValue(limit[`${window}_limit`], kind, locale)
                  }) }}
                  <span class="ml-1 text-gray-400 dark:text-gray-500">
                    ({{ Math.round(percent(limit, window)) }}%)
                  </span>
                </template>
                <template v-else>
                  {{ formatModelLimitValue(limit[`${window}_usage`], kind, locale) }}
                  <span class="text-gray-400 dark:text-gray-500">/ {{ t('subscriptionModelLimits.noCap') }}</span>
                </template>
              </span>
            </div>
            <div
              v-if="limit[`${window}_limit`] != null"
              class="h-1.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600"
              role="progressbar"
              :aria-label="`${limit.model} ${t(`subscriptionModelLimits.${window}`)}`"
              :aria-valuenow="Math.round(Math.min(percent(limit, window), 100))"
              aria-valuemin="0"
              aria-valuemax="100"
            >
              <div
                class="h-full rounded-full transition-[width] duration-300"
                :class="barClass(percent(limit, window))"
                :style="{ width: `${Math.min(percent(limit, window), 100)}%` }"
              />
            </div>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import ModelProviderBadge from './ModelProviderBadge.vue'
import type { Group, SubscriptionModelLimit } from '@/types'
import {
  MODEL_LIMIT_WINDOWS,
  formatModelLimitValue,
  inferModelLimitKind,
  modelLimitMaxPercent,
  modelProviderInfo,
  type ModelLimitKind,
  type ModelLimitWindow
} from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    limits: SubscriptionModelLimit[]
    group?: Group | null
    /** Explicit unit override; otherwise inferred from the group. */
    kind?: ModelLimitKind
    compact?: boolean
    defaultExpanded?: boolean
  }>(),
  { group: null, kind: undefined, compact: false, defaultExpanded: true }
)

const { t, locale } = useI18n()
const expanded = ref(props.defaultExpanded)

const kind = computed<ModelLimitKind>(() => props.kind ?? inferModelLimitKind(props.group))
const maxPercent = computed(() =>
  props.limits.reduce((max, limit) => Math.max(max, modelLimitMaxPercent(limit)), 0)
)

function percent(limit: SubscriptionModelLimit, window: ModelLimitWindow): number {
  const cap = limit[`${window}_limit`]
  if (cap == null || cap <= 0) return 0
  return ((limit[`${window}_usage`] || 0) / cap) * 100
}

function barClass(value: number): string {
  if (value >= 90) return 'bg-red-500'
  if (value >= 70) return 'bg-orange-500'
  return 'bg-emerald-500'
}
</script>
