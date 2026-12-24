<template>
  <section ref="rootRef" class="space-y-4" data-test="model-limit-editor" :aria-label="t('subscriptionModelLimits.title')">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <div class="min-w-0">
        <span class="mr-2 text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('subscriptionModelLimits.title') }}
        </span>
        <span class="inline-flex rounded-md bg-gray-100 px-1.5 py-0.5 text-[11px] font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300">
          {{ groupSelected
            ? t('subscriptionModelLimits.unitHint', { unit: t(`subscriptionModelLimits.unit.${kind}`) })
            : t('subscriptionModelLimits.unitPending') }}
        </span>
        <p class="pt-1 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('subscriptionModelLimits.hint') }}
        </p>
      </div>
    </div>

    <!-- Section: choose available models. Checked = open for requests,
         unchecked = cannot be requested. -->
    <div class="space-y-3" data-test="available-models-section">
      <div class="flex flex-wrap items-start justify-between gap-2">
        <div class="min-w-0">
          <h4 class="text-sm font-semibold text-gray-800 dark:text-gray-100">
            <span v-if="numberedSections" aria-hidden="true">② </span>{{ t('subscriptionModelLimits.sections.availableModels') }}
          </h4>
          <p class="pt-0.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
            {{ t('subscriptionModelLimits.sections.availableModelsHint') }}
          </p>
        </div>
      <div class="flex shrink-0 flex-wrap gap-2">
        <button
          v-if="groupId != null"
          type="button"
          class="btn btn-secondary btn-sm min-h-[44px]"
          :disabled="disabled"
          :aria-expanded="groupModelsOpen"
          data-test="model-limit-fetch-group-models"
          @click="toggleGroupModels"
        >
          <Icon name="refresh" size="sm" class="mr-1.5" />
          {{ groupModelsOpen
            ? t('subscriptionModelLimits.groupModels.collapse')
            : t('subscriptionModelLimits.groupModels.fetch') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm min-h-[44px]"
          :disabled="disabled || modelValue.length >= MAX_MODEL_LIMITS"
          data-test="model-limit-add"
          @click="addRow"
        >
          <Icon name="plus" size="sm" class="mr-1.5" />
          {{ t('subscriptionModelLimits.add') }}
        </button>
      </div>
      </div>

    <!-- Group model picker: checking a model adds a limit row, unchecking
         removes it. Manual rows not in the catalog are left alone. -->
    <div
      v-if="groupId != null && groupModelsOpen"
      class="space-y-3 rounded-xl border border-gray-200 bg-gray-50/60 p-3 dark:border-dark-700 dark:bg-dark-700/30"
      data-test="group-models-panel"
    >
      <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">
        {{ t('subscriptionModelLimits.groupModels.hint') }}
      </p>

      <p
        v-if="groupModelsLoading"
        class="py-2 text-sm text-gray-500 dark:text-gray-400"
        role="status"
        aria-live="polite"
        data-test="group-models-loading"
      >
        {{ t('subscriptionModelLimits.groupModels.loading') }}
      </p>

      <div v-else-if="groupModelsError" class="space-y-2" role="alert" data-test="group-models-error">
        <p class="text-sm text-red-600 dark:text-red-400">
          {{ t('subscriptionModelLimits.groupModels.loadFailed') }}
        </p>
        <button
          type="button"
          class="btn btn-secondary btn-sm min-h-[44px]"
          :disabled="disabled"
          data-test="group-models-retry"
          @click="fetchGroupModels"
        >
          <Icon name="refresh" size="sm" class="mr-1.5" />
          {{ t('subscriptionModelLimits.groupModels.retry') }}
        </button>
      </div>

      <template v-else-if="groupModels != null">
        <p
          v-if="groupModels.length === 0"
          class="py-1 text-sm text-gray-500 dark:text-gray-400"
          data-test="group-models-empty"
        >
          {{ t('subscriptionModelLimits.groupModels.empty') }}
        </p>
        <template v-else>
          <div class="flex flex-wrap items-center gap-2">
            <input
              v-model="groupModelsSearch"
              type="search"
              class="input min-h-[44px] min-w-0 flex-1"
              :placeholder="t('subscriptionModelLimits.groupModels.searchPlaceholder')"
              :aria-label="t('subscriptionModelLimits.groupModels.searchPlaceholder')"
              :disabled="disabled"
              data-test="group-models-search"
            />
            <button
              type="button"
              class="btn btn-secondary btn-sm min-h-[44px]"
              :disabled="disabled || filteredGroupModels.length === 0"
              data-test="group-models-select-all"
              @click="selectAllGroupModels"
            >
              {{ t('subscriptionModelLimits.groupModels.selectAll') }}
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm min-h-[44px]"
              :disabled="disabled || checkedGroupModelCount === 0"
              data-test="group-models-clear"
              @click="clearGroupModels"
            >
              {{ t('subscriptionModelLimits.groupModels.clearSelection') }}
            </button>
            <button
              type="button"
              class="btn btn-ghost btn-sm min-h-[44px]"
              :disabled="disabled"
              data-test="group-models-refetch"
              @click="fetchGroupModels"
            >
              <Icon name="refresh" size="sm" class="mr-1.5" />
              {{ t('subscriptionModelLimits.groupModels.refetch') }}
            </button>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400" aria-live="polite">
            {{ t('subscriptionModelLimits.groupModels.selectedCount', { count: checkedGroupModelCount }) }}
          </p>
          <p
            v-if="filteredGroupModels.length === 0"
            class="py-1 text-sm text-gray-500 dark:text-gray-400"
            data-test="group-models-no-match"
          >
            {{ t('subscriptionModelLimits.groupModels.noMatch', { keyword: groupModelsSearch.trim() }) }}
          </p>
          <ul v-else class="max-h-80 space-y-1 overflow-y-auto pr-1">
            <li v-for="model in filteredGroupModels" :key="model">
              <label
                class="flex min-h-[44px] cursor-pointer items-center gap-3 rounded-lg px-2 py-1.5 transition-colors hover:bg-gray-100 dark:hover:bg-dark-700"
                :class="disabled ? 'cursor-not-allowed opacity-60' : ''"
                data-test="group-model-option"
              >
                <input
                  type="checkbox"
                  class="h-5 w-5 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800"
                  :checked="isGroupModelChecked(model)"
                  :disabled="disabled"
                  :aria-label="model"
                  @change="toggleGroupModel(model, ($event.target as HTMLInputElement).checked)"
                />
                <ModelProviderBadge :model="model" :size="32" />
              </label>
            </li>
          </ul>
        </template>
      </template>

      <p v-if="groupModelsNotice" class="text-xs text-red-600 dark:text-red-400" role="alert">
        {{ groupModelsNotice }}
      </p>
    </div>

    </div>

    <!-- Section: per-model limits. Only selected models appear here. -->
    <div class="space-y-3" data-test="model-limits-section">
      <div>
        <h4 class="text-sm font-semibold text-gray-800 dark:text-gray-100">
          <span v-if="numberedSections" aria-hidden="true">③ </span>{{ t('subscriptionModelLimits.sections.limits') }}
        </h4>
        <p class="pt-0.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('subscriptionModelLimits.sections.limitsHint') }}
        </p>
        <p
          v-if="groupSelected && hasCaps"
          class="flex flex-wrap gap-1.5 pt-2 text-[11px] font-medium text-gray-600 dark:text-gray-300"
          data-test="group-quota-caps"
        >
          <span class="rounded-md bg-gray-100 px-1.5 py-0.5 dark:bg-dark-700">
            {{ t('subscriptionModelLimits.groupQuota.label') }}
          </span>
          <span
            v-for="window in MODEL_LIMIT_WINDOWS"
            :key="window"
            class="rounded-md bg-gray-100 px-1.5 py-0.5 tabular-nums dark:bg-dark-700"
          >
            {{ t(`subscriptionModelLimits.${window}`) }}
            {{ groupCaps?.[window] != null
              ? formatModelLimitValue(groupCaps[window], kind, locale)
              : t('subscriptionModelLimits.noCap') }}
          </span>
        </p>
        <p
          v-else-if="groupSelected"
          class="pt-1 text-xs text-gray-500 dark:text-gray-400"
          data-test="group-quota-none"
        >
          {{ t('subscriptionModelLimits.groupQuota.noCap') }}
        </p>
      </div>

      <div
        v-for="warning in quotaWarnings"
        :key="warning.window"
        class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2.5 text-xs leading-relaxed text-amber-800 dark:border-amber-900/50 dark:bg-amber-900/20 dark:text-amber-200"
        role="status"
        data-test="quota-sum-warning"
      >
        {{ t('subscriptionModelLimits.groupQuota.sumWarning', {
          window: t(`subscriptionModelLimits.${warning.window}`),
          sum: formatModelLimitValue(warning.sum, kind, locale),
          cap: formatModelLimitValue(warning.cap, kind, locale)
        }) }}
      </div>

    <p
      v-if="modelValue.length === 0"
      class="rounded-lg border border-dashed border-gray-200 px-3 py-2.5 text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400"
    >
      {{ numberedSections ? t('subscriptionModelLimits.sections.limitsEmpty') : t('subscriptionModelLimits.empty') }}
    </p>

    <div
      v-for="(row, index) in modelValue"
      :key="rowKeys[index]"
      class="space-y-2.5 rounded-xl border border-gray-200 bg-gray-50/60 p-3 dark:border-dark-700 dark:bg-dark-700/30"
      data-test="model-limit-editor-row"
    >
      <div class="flex items-start gap-2">
        <div class="min-w-0 flex-1">
          <label :for="`model-limit-model-${rowKeys[index]}`" class="input-label">
            {{ t('subscriptionModelLimits.model') }}
          </label>
          <div class="relative">
            <span
              v-if="row.model.trim()"
              class="pointer-events-none absolute left-2.5 top-1/2 flex -translate-y-1/2 items-center"
              aria-hidden="true"
            >
              <ModelIcon v-if="modelProviderInfo(row.model).known" :model="row.model" size="16px" />
              <span v-else class="rounded bg-gray-200 px-1 text-[10px] font-semibold text-gray-600 dark:bg-dark-600 dark:text-gray-200">
                {{ modelProviderInfo(row.model).label }}
              </span>
            </span>
            <input
              :id="`model-limit-model-${rowKeys[index]}`"
              :value="row.model"
              type="text"
              class="input min-h-[44px] w-full"
              :class="[
                row.model.trim() ? 'pl-9' : '',
                hasIssue(index, 'modelRequired') || hasIssue(index, 'duplicateModel')
                  ? 'border-red-400 dark:border-red-500'
                  : ''
              ]"
              :placeholder="t('subscriptionModelLimits.modelPlaceholder')"
              :disabled="disabled"
              :aria-invalid="hasIssue(index, 'modelRequired') || hasIssue(index, 'duplicateModel') ? 'true' : undefined"
              autocomplete="off"
              spellcheck="false"
              @input="updateRow(index, { model: ($event.target as HTMLInputElement).value })"
            />
          </div>
          <p v-if="row.model.trim()" class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
            {{ modelProviderInfo(row.model).label }}
          </p>
        </div>
        <button
          type="button"
          class="mt-6 flex h-11 w-11 shrink-0 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-red-50 hover:text-red-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-red-500/40 dark:hover:bg-red-900/20 dark:hover:text-red-400"
          :disabled="disabled"
          :aria-label="t('subscriptionModelLimits.remove')"
          :title="t('subscriptionModelLimits.remove')"
          data-test="model-limit-remove"
          @click="removeRow(index)"
        >
          <Icon name="trash" size="md" />
        </button>
      </div>

      <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
        <div v-for="window in MODEL_LIMIT_WINDOWS" :key="window">
          <label :for="`model-limit-${window}-${rowKeys[index]}`" class="input-label">
            {{ t(`subscriptionModelLimits.${window}`) }}
            <span class="font-normal text-gray-400 dark:text-gray-500">
              ({{ unitSuffix }})
            </span>
          </label>
          <input
            :id="`model-limit-${window}-${rowKeys[index]}`"
            :value="row[`${window}_limit`] ?? ''"
            type="number"
            class="input min-h-[44px] w-full tabular-nums"
            :class="windowIssue(index, window) ? 'border-red-400 dark:border-red-500' : ''"
            min="0"
            :step="kind === 'usd' ? '0.01' : '1'"
            :placeholder="t('subscriptionModelLimits.unlimitedPlaceholder')"
            :disabled="disabled"
            :aria-invalid="windowIssue(index, window) ? 'true' : undefined"
            :aria-describedby="rowIssues(index).length ? `model-limit-errors-${rowKeys[index]}` : undefined"
            @input="updateLimit(index, window, $event)"
          />
          <p
            v-if="groupCaps?.[window] != null"
            class="pt-1 text-[11px] tabular-nums text-gray-500 dark:text-gray-400"
          >
            {{ t('subscriptionModelLimits.groupQuota.windowCap', {
              cap: formatModelLimitValue(groupCaps[window], kind, locale)
            }) }}
          </p>
        </div>
      </div>

      <ul v-if="rowIssues(index).length" :id="`model-limit-errors-${rowKeys[index]}`" class="space-y-0.5" role="alert" data-test="model-limit-row-errors">
        <li
          v-for="issue in rowIssues(index)"
          :key="`${issue.code}-${issue.window ?? ''}`"
          class="text-xs text-red-600 dark:text-red-400"
        >
          {{ issueText(issue) }}
        </li>
      </ul>
    </div>

    <p v-if="listIssue" class="text-xs text-red-600 dark:text-red-400" role="alert">
      {{ issueText(listIssue) }}
    </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import ModelProviderBadge from './ModelProviderBadge.vue'
import { getAvailableModels } from '@/api/admin/groups'
import {
  MAX_MODEL_LIMITS,
  MODEL_LIMIT_WINDOWS,
  emptyModelLimitDraft,
  formatModelLimitIssue,
  formatModelLimitValue,
  hasAnyGroupCap,
  modelLimitQuotaWarnings,
  modelProviderInfo,
  validateModelLimitDrafts,
  type ModelLimitDraft,
  type ModelLimitGroupCaps,
  type ModelLimitErrorCode,
  type ModelLimitIssue,
  type ModelLimitKind,
  type ModelLimitWindow
} from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    modelValue: ModelLimitDraft[]
    kind: ModelLimitKind
    groupSelected?: boolean
    /** When set, offer fetching this group's available models to check
     * into limit rows instead of typing model names by hand. */
    groupId?: number | null
    disabled?: boolean
    /** Only surface validation messages after a submit attempt. */
    showErrors?: boolean
    /** Group total quota per window; a single model may not exceed it. */
    groupCaps?: ModelLimitGroupCaps | null
    /** Number the sections ②/③ (preset create/edit, after ① details). */
    numberedSections?: boolean
    /** Bump on each failed save attempt to focus the first invalid field. */
    focusErrorsKey?: number
  }>(),
  {
    groupSelected: true,
    groupId: null,
    disabled: false,
    showErrors: false,
    groupCaps: null,
    numberedSections: false,
    focusErrorsKey: 0
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: ModelLimitDraft[]]
}>()

const { t, locale } = useI18n()
const rootRef = ref<HTMLElement | null>(null)

// Stable keys so removing a middle row does not reuse another row's inputs.
let nextKey = 1
const rowKeys = ref<number[]>(props.modelValue.map(() => nextKey++))
watch(
  () => props.modelValue.length,
  (length) => {
    while (rowKeys.value.length < length) rowKeys.value.push(nextKey++)
    rowKeys.value.length = length
  }
)

const unitSuffix = computed(() =>
  props.kind === 'usd' ? '$' : t(`subscriptionModelLimits.unit.${props.kind}`)
)

const issues = computed(() =>
  props.showErrors
    ? validateModelLimitDrafts(props.modelValue, props.kind, props.groupCaps)
    : []
)
const hasCaps = computed(() => hasAnyGroupCap(props.groupCaps))
/** Sum-over-total is a warning only; the total quota stays a hard ceiling. */
const quotaWarnings = computed(() => modelLimitQuotaWarnings(props.modelValue, props.groupCaps))
const listIssue = computed(() => issues.value.find((issue) => issue.index === -1))

function rowIssues(index: number): ModelLimitIssue[] {
  return issues.value.filter((issue) => issue.index === index)
}
function hasIssue(index: number, code: ModelLimitErrorCode): boolean {
  return issues.value.some((issue) => issue.index === index && issue.code === code)
}
function windowIssue(index: number, window: ModelLimitWindow): boolean {
  return issues.value.some((issue) => issue.index === index && issue.window === window)
}
function issueText(issue: ModelLimitIssue): string {
  return formatModelLimitIssue(issue, props.kind, locale.value, t)
}

/** Locate the first invalid field for the admin after a failed save. */
watch(
  () => props.focusErrorsKey,
  async (key) => {
    if (!key) return
    await nextTick()
    const target = rootRef.value?.querySelector<HTMLElement>('[aria-invalid="true"]')
    if (!target) return
    if (typeof target.scrollIntoView === 'function') {
      target.scrollIntoView({ block: 'center', behavior: 'smooth' })
    }
    target.focus({ preventScroll: true })
  }
)

function addRow() {
  rowKeys.value.push(nextKey++)
  emit('update:modelValue', [...props.modelValue, emptyModelLimitDraft()])
}
function removeRow(index: number) {
  rowKeys.value.splice(index, 1)
  emit(
    'update:modelValue',
    props.modelValue.filter((_, i) => i !== index)
  )
}
function updateRow(index: number, patch: Partial<ModelLimitDraft>) {
  emit(
    'update:modelValue',
    props.modelValue.map((row, i) => (i === index ? { ...row, ...patch } : row))
  )
}
function updateLimit(index: number, window: ModelLimitWindow, event: Event) {
  const raw = (event.target as HTMLInputElement).value
  updateRow(index, {
    [`${window}_limit`]: raw === '' ? null : Number(raw)
  } as Partial<ModelLimitDraft>)
}

// ---- Group model picker -------------------------------------------------
// The fetched catalog is per-group state only: switching groups resets it
// (and closes the panel) but never deletes rows the admin already filled.
const groupModelsOpen = ref(false)
const groupModelsLoading = ref(false)
const groupModelsError = ref(false)
const groupModels = ref<string[] | null>(null)
const groupModelsSearch = ref('')
const groupModelsNotice = ref('')
let groupModelsFetchSeq = 0

watch(
  () => props.groupId,
  () => {
    groupModelsFetchSeq++
    groupModelsOpen.value = false
    groupModelsLoading.value = false
    groupModelsError.value = false
    groupModels.value = null
    groupModelsSearch.value = ''
    groupModelsNotice.value = ''
  }
)

const filteredGroupModels = computed(() => {
  const keyword = groupModelsSearch.value.trim().toLowerCase()
  const models = groupModels.value ?? []
  return keyword ? models.filter((model) => model.toLowerCase().includes(keyword)) : models
})

function normalizeModel(model: string): string {
  return model.trim().toLowerCase()
}

function isGroupModelChecked(model: string): boolean {
  const target = normalizeModel(model)
  return props.modelValue.some((row) => normalizeModel(row.model) === target)
}

const checkedGroupModelCount = computed(
  () => (groupModels.value ?? []).filter((model) => isGroupModelChecked(model)).length
)

async function fetchGroupModels() {
  if (props.groupId == null) return
  const groupId = props.groupId
  const seq = ++groupModelsFetchSeq
  groupModelsLoading.value = true
  groupModelsError.value = false
  groupModelsNotice.value = ''
  try {
    const models = await getAvailableModels(groupId)
    if (seq !== groupModelsFetchSeq || props.groupId !== groupId) return
    const seen = new Set<string>()
    groupModels.value = (models || []).filter((model) => {
      const key = normalizeModel(model)
      if (!key || seen.has(key)) return false
      seen.add(key)
      return true
    })
  } catch {
    if (seq !== groupModelsFetchSeq || props.groupId !== groupId) return
    groupModelsError.value = true
    groupModels.value = null
  } finally {
    if (seq === groupModelsFetchSeq) groupModelsLoading.value = false
  }
}

function toggleGroupModels() {
  groupModelsOpen.value = !groupModelsOpen.value
  if (groupModelsOpen.value && groupModels.value == null && !groupModelsLoading.value) {
    void fetchGroupModels()
  }
}

function emitRows(rows: ModelLimitDraft[]) {
  // Keep row keys aligned with the new list length; content edits keep keys.
  while (rowKeys.value.length < rows.length) rowKeys.value.push(nextKey++)
  rowKeys.value.length = rows.length
  emit('update:modelValue', rows)
}

/** Remove rows matching the predicate, splicing their keys too so the
 * remaining rows keep their own inputs. */
function removeRowsWhere(match: (row: ModelLimitDraft) => boolean) {
  const kept: ModelLimitDraft[] = []
  const keptKeys: number[] = []
  props.modelValue.forEach((row, index) => {
    if (!match(row)) {
      kept.push(row)
      keptKeys.push(rowKeys.value[index])
    }
  })
  rowKeys.value = keptKeys
  emit('update:modelValue', kept)
}

function toggleGroupModel(model: string, checked: boolean) {
  groupModelsNotice.value = ''
  if (!checked) {
    const target = normalizeModel(model)
    removeRowsWhere((row) => normalizeModel(row.model) === target)
    return
  }
  if (isGroupModelChecked(model)) return
  if (props.modelValue.length >= MAX_MODEL_LIMITS) {
    groupModelsNotice.value = t('subscriptionModelLimits.groupModels.tooMany', {
      max: MAX_MODEL_LIMITS
    })
    return
  }
  emitRows([...props.modelValue, { ...emptyModelLimitDraft(), model }])
}

function selectAllGroupModels() {
  groupModelsNotice.value = ''
  const rows = [...props.modelValue]
  let skipped = false
  for (const model of filteredGroupModels.value) {
    if (rows.some((row) => normalizeModel(row.model) === normalizeModel(model))) continue
    if (rows.length >= MAX_MODEL_LIMITS) {
      skipped = true
      break
    }
    rows.push({ ...emptyModelLimitDraft(), model })
  }
  if (skipped) {
    groupModelsNotice.value = t('subscriptionModelLimits.groupModels.tooMany', {
      max: MAX_MODEL_LIMITS
    })
  }
  if (rows.length !== props.modelValue.length) emitRows(rows)
}

function clearGroupModels() {
  groupModelsNotice.value = ''
  const catalog = new Set((groupModels.value ?? []).map(normalizeModel))
  removeRowsWhere((row) => catalog.has(normalizeModel(row.model)))
}
</script>
