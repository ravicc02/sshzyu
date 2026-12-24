<template>
  <span
    class="inline-flex min-w-0 items-center gap-2"
    :data-provider="provider.label"
    :data-provider-known="provider.known ? 'true' : 'false'"
  >
    <span
      class="flex shrink-0 items-center justify-center rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-700"
      :style="{
        width: provider.known ? chipSize : 'auto',
        minWidth: chipSize,
        height: chipSize
      }"
      aria-hidden="true"
    >
      <ModelIcon v-if="provider.known" :model="model" :size="iconSize" />
      <span
        v-else
        class="px-1 text-center font-semibold leading-none text-gray-600 dark:text-gray-300"
        :style="{ fontSize: fallbackFontSize }"
      >
        {{ provider.label }}
      </span>
    </span>
    <span class="min-w-0">
      <span class="block break-all text-sm font-medium leading-snug text-gray-900 dark:text-white">
        {{ model }}
      </span>
      <span class="mt-0.5 inline-flex rounded-md bg-gray-100 px-1.5 py-px text-[11px] font-medium leading-4 text-gray-600 dark:bg-dark-700 dark:text-gray-300">
        {{ provider.label }}
      </span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { modelProviderInfo } from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    model: string
    /** Logo chip edge length in px. */
    size?: number
  }>(),
  { size: 36 }
)

const provider = computed(() => modelProviderInfo(props.model))
const chipSize = computed(() => `${props.size}px`)
const iconSize = computed(() => `${Math.round(props.size * 0.58)}px`)
const fallbackFontSize = computed(() =>
  provider.value.label.length > 6 ? '9px' : '11px'
)
</script>
