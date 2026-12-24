<template>
  <!-- Compact entry summary only: title, count, logos, worst usage.
       Per-model limits/usage live in the popover (here for all windows,
       and on each quota bar for that window) so cards stay short. -->
  <section v-if="limits.length > 0" data-test="model-limits-panel">
    <AvailableModelsPopover :limits="limits" :kind="kind">
      <span
        class="flex min-h-[44px] w-full flex-col gap-2 rounded-xl border border-gray-200/80 bg-gray-50/60 px-3.5 py-2.5 transition-colors hover:bg-gray-100/70 dark:border-dark-700 dark:bg-dark-700/30 dark:hover:bg-dark-700/60"
        data-test="model-limits-summary"
      >
        <span class="flex flex-wrap items-center gap-x-3 gap-y-1.5" data-test="model-limits-summary-row">
        <span class="shrink-0 whitespace-nowrap text-sm font-semibold text-gray-800 dark:text-gray-100">
          {{ t('subscriptionModelLimits.title') }}
        </span>
        <span class="shrink-0 whitespace-nowrap rounded-full bg-white px-2 py-0.5 text-[11px] font-medium text-gray-600 ring-1 ring-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:ring-dark-600">
          {{ t('subscriptionModelLimits.count', { count: limits.length }) }}
        </span>
        <span class="flex shrink-0 flex-wrap items-center gap-1.5" aria-hidden="true" data-test="model-limits-logos">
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
          class="shrink-0 whitespace-nowrap text-xs font-medium" data-test="model-limits-max-usage"
          :class="maxPercent >= 90 ? 'text-red-600 dark:text-red-400' : maxPercent >= 70 ? 'text-orange-600 dark:text-orange-400' : 'text-gray-500 dark:text-gray-400'"
        >
          {{ t('subscriptionModelLimits.maxUsage', { percent: Math.round(maxPercent) }) }}
        </span>
        <span class="text-[11px] leading-snug text-gray-400 dark:text-gray-500">
          {{ t('subscriptionModelLimits.summaryHint') }}
        </span>
        </span>
      </span>
    </AvailableModelsPopover>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelIcon from '@/components/common/ModelIcon.vue'
import AvailableModelsPopover from './AvailableModelsPopover.vue'
import type { Group, SubscriptionModelLimit } from '@/types'
import {
  inferModelLimitKind,
  modelLimitMaxPercent,
  modelProviderInfo,
  type ModelLimitKind
} from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    limits: SubscriptionModelLimit[]
    group?: Group | null
    /** Explicit unit override; otherwise inferred from the group. */
    kind?: ModelLimitKind
  }>(),
  { group: null, kind: undefined }
)

const { t } = useI18n()

const kind = computed<ModelLimitKind>(() => props.kind ?? inferModelLimitKind(props.group))
const maxPercent = computed(() =>
  props.limits.reduce((max, limit) => Math.max(max, modelLimitMaxPercent(limit)), 0)
)
</script>
