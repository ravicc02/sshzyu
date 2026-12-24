<template>
  <div class="space-y-2" data-test="model-limit-preset-picker">
    <label :for="selectId" class="input-label">
      {{ t('subscriptionModelLimits.preset.selectLabel') }}
    </label>

    <p
      v-if="loading"
      class="flex min-h-[44px] items-center rounded-xl border border-gray-200 px-4 text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400"
      role="status"
      aria-live="polite"
      data-test="preset-picker-loading"
    >
      {{ t('subscriptionModelLimits.preset.loading') }}
    </p>

    <div
      v-else-if="loadError"
      class="flex flex-wrap items-center gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-2 dark:border-red-900/50 dark:bg-red-900/20"
      role="alert"
      data-test="preset-picker-error"
    >
      <span class="text-sm text-red-600 dark:text-red-400">
        {{ t('subscriptionModelLimits.preset.loadFailed') }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-sm min-h-[44px]"
        :disabled="disabled"
        data-test="preset-picker-retry"
        @click="loadPresets"
      >
        <Icon name="refresh" size="sm" class="mr-1.5" />
        {{ t('subscriptionModelLimits.preset.retry') }}
      </button>
    </div>

    <template v-else>
      <select
        :id="selectId"
        class="input min-h-[44px]"
        :value="modelValue ?? ''"
        :disabled="disabled"
        data-test="preset-picker-select"
        @change="handleChange"
      >
        <option value="">{{ t('subscriptionModelLimits.preset.manual') }}</option>
        <option v-for="preset in presets" :key="preset.id" :value="preset.id">
          {{ preset.name }} · {{ t('subscriptionModelLimits.count', { count: preset.model_limits.length }) }} ·
          {{ t(`subscriptionModelLimits.unit.${preset.limit_type}`) }}
        </option>
      </select>

      <div
        v-if="presets.length === 0"
        class="flex flex-wrap items-center gap-3 rounded-lg border border-dashed border-gray-200 px-3 py-2 dark:border-dark-600"
        data-test="preset-picker-empty"
      >
        <span class="min-w-0 flex-1 text-xs leading-relaxed text-gray-500 dark:text-gray-400">
          {{ t('subscriptionModelLimits.preset.noneForGroup') }}
        </span>
        <button
          type="button"
          class="btn btn-secondary btn-sm min-h-[44px] shrink-0"
          :disabled="disabled"
          data-test="preset-picker-create"
          @click="emit('create')"
        >
          <Icon name="plus" size="sm" class="mr-1.5" />
          {{ t('subscriptionModelLimits.preset.createForGroup') }}
        </button>
      </div>
      <p v-else class="input-hint">{{ t('subscriptionModelLimits.preset.selectHint') }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import type { ModelLimitPreset } from '@/api/admin/subscriptions'

const props = withDefaults(
  defineProps<{
    /** Selected preset id, or null for manual custom limits. */
    modelValue: number | null
    /** Only presets of this group are offered. */
    groupId: number
    disabled?: boolean
    /** Bump to reload after presets were created/edited/deleted elsewhere. */
    reloadKey?: number
  }>(),
  { disabled: false, reloadKey: 0 }
)

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
  /** A preset was chosen (fill its limits) or manual mode was chosen (null). */
  select: [preset: ModelLimitPreset | null]
  /** Ask the parent to open preset management to create one for this group. */
  create: []
}>()

const { t } = useI18n()
const selectId = `model-limit-preset-${Math.random().toString(36).slice(2, 9)}`

const presets = ref<ModelLimitPreset[]>([])
const loading = ref(false)
const loadError = ref(false)
let loadSeq = 0

async function loadPresets() {
  const groupId = props.groupId
  const seq = ++loadSeq
  loading.value = true
  loadError.value = false
  try {
    const result = await adminAPI.subscriptions.listModelLimitPresets(groupId)
    if (seq !== loadSeq || props.groupId !== groupId) return
    // Defensive: only ever offer presets of the selected group.
    presets.value = (result || []).filter((preset) => preset.group_id === groupId)
    // The selected preset was deleted (or belongs to another group now):
    // fall back to manual, keeping whatever limits are already filled in.
    if (
      props.modelValue != null &&
      !presets.value.some((preset) => preset.id === props.modelValue)
    ) {
      emit('update:modelValue', null)
    }
  } catch {
    if (seq !== loadSeq || props.groupId !== groupId) return
    presets.value = []
    loadError.value = true
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

watch(
  () => [props.groupId, props.reloadKey] as const,
  () => {
    void loadPresets()
  },
  { immediate: true }
)

function handleChange(event: Event) {
  const raw = (event.target as HTMLSelectElement).value
  const preset = raw === '' ? null : presets.value.find((item) => item.id === Number(raw)) ?? null
  emit('update:modelValue', preset?.id ?? null)
  emit('select', preset)
}
</script>
