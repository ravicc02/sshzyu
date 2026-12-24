<template>
  <BaseDialog
    :show="show"
    :title="t('subscriptionModelLimits.preset.title')"
    width="wide"
    :z-index="zIndex"
    @close="emit('close')"
  >
    <div class="space-y-4" data-test="model-limit-preset-manager">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <p class="min-w-0 max-w-xl text-sm leading-relaxed text-gray-500 dark:text-gray-400">
          {{ t('subscriptionModelLimits.preset.description') }}
        </p>
        <button
          type="button"
          class="btn btn-primary min-h-[44px] shrink-0"
          data-test="preset-create"
          @click="openCreate()"
        >
          <Icon name="plus" size="md" class="mr-2" />
          {{ t('subscriptionModelLimits.preset.create') }}
        </button>
      </div>

      <div class="flex flex-wrap items-end gap-3">
        <div class="min-w-[220px] flex-1 sm:max-w-xs">
          <label for="preset-group-filter" class="input-label">
            {{ t('subscriptionModelLimits.preset.groupFilter') }}
          </label>
          <select
            id="preset-group-filter"
            v-model="filterGroupId"
            class="input min-h-[44px]"
            data-test="preset-group-filter"
          >
            <option value="">{{ t('subscriptionModelLimits.preset.allGroups') }}</option>
            <option v-for="group in filterGroups" :key="group.id" :value="group.id">
              {{ group.name }}
            </option>
          </select>
        </div>
        <p v-if="!loading && !loadError" class="pb-2 text-sm text-gray-500 dark:text-gray-400" aria-live="polite">
          {{ t('subscriptionModelLimits.count', { count: filteredPresets.length }) }}
        </p>
      </div>

      <p
        v-if="loading"
        class="flex min-h-[44px] items-center text-sm text-gray-500 dark:text-gray-400"
        role="status"
        aria-live="polite"
        data-test="preset-loading"
      >
        {{ t('subscriptionModelLimits.preset.loading') }}
      </p>

      <div
        v-else-if="loadError"
        class="space-y-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 dark:border-red-900/50 dark:bg-red-900/20"
        role="alert"
        data-test="preset-load-error"
      >
        <p class="text-sm text-red-600 dark:text-red-400">
          {{ t('subscriptionModelLimits.preset.loadFailed') }}
        </p>
        <button
          type="button"
          class="btn btn-secondary btn-sm min-h-[44px]"
          data-test="preset-retry"
          @click="loadPresets"
        >
          <Icon name="refresh" size="sm" class="mr-1.5" />
          {{ t('subscriptionModelLimits.preset.retry') }}
        </button>
      </div>

      <div
        v-else-if="filteredPresets.length === 0"
        class="space-y-3 rounded-xl border border-dashed border-gray-200 px-4 py-6 text-center dark:border-dark-600"
        data-test="preset-empty"
      >
        <p class="text-sm font-medium text-gray-700 dark:text-gray-200">
          {{ presets.length === 0
            ? t('subscriptionModelLimits.preset.empty')
            : t('subscriptionModelLimits.preset.filterEmpty') }}
        </p>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          {{ presets.length === 0
            ? t('subscriptionModelLimits.preset.emptyHint')
            : t('subscriptionModelLimits.preset.filterEmptyHint') }}
        </p>
        <button
          type="button"
          class="btn btn-primary min-h-[44px]"
          data-test="preset-empty-create"
          @click="openCreate(filterGroupId === '' ? undefined : Number(filterGroupId))"
        >
          <Icon name="plus" size="md" class="mr-2" />
          {{ t('subscriptionModelLimits.preset.create') }}
        </button>
      </div>

      <!-- Every preset is shown fully expanded: name, group, unit and each
           model's daily/weekly/monthly caps, nothing folded away. -->
      <ul v-else class="space-y-3">
        <li
          v-for="preset in filteredPresets"
          :key="preset.id"
          class="rounded-xl border border-gray-200 p-4 dark:border-dark-700"
          data-test="preset-card"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <h4 class="break-words text-base font-semibold text-gray-900 dark:text-white">
                {{ preset.name }}
              </h4>
              <div class="mt-1.5 flex flex-wrap gap-1.5 text-[11px] font-medium">
                <span class="rounded-md bg-gray-100 px-1.5 py-0.5 text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                  {{ groupName(preset.group_id) }}
                </span>
                <span class="rounded-md bg-gray-100 px-1.5 py-0.5 text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                  {{ t('subscriptionModelLimits.unitHint', {
                    unit: t(`subscriptionModelLimits.unit.${preset.limit_type}`)
                  }) }}
                </span>
                <span class="rounded-md bg-gray-100 px-1.5 py-0.5 text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                  {{ t('subscriptionModelLimits.count', { count: preset.model_limits.length }) }}
                </span>
              </div>
            </div>
            <div class="flex shrink-0 gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-sm min-h-[44px]"
                data-test="preset-edit"
                @click="openEdit(preset)"
              >
                <Icon name="edit" size="sm" class="mr-1.5" />
                {{ t('common.edit') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-sm min-h-[44px] text-red-600 hover:bg-red-50 hover:text-red-700 dark:text-red-400 dark:hover:bg-red-900/20"
                data-test="preset-delete"
                @click="askDelete(preset)"
              >
                <Icon name="trash" size="sm" class="mr-1.5" />
                {{ t('common.delete') }}
              </button>
            </div>
          </div>

          <ul class="mt-3 space-y-2">
            <li
              v-for="limit in preset.model_limits"
              :key="limit.model"
              class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-700/40"
              data-test="preset-model-row"
            >
              <ModelProviderBadge :model="limit.model" :size="32" />
              <span class="flex flex-wrap gap-x-3 gap-y-1 text-xs tabular-nums text-gray-600 dark:text-gray-300">
                <span v-for="window in MODEL_LIMIT_WINDOWS" :key="window">
                  {{ t(`subscriptionModelLimits.${window}`) }}
                  <span class="font-medium text-gray-900 dark:text-white">
                    {{ limit[`${window}_limit`] != null
                      ? formatModelLimitValue(limit[`${window}_limit`], preset.limit_type, locale)
                      : t('subscriptionModelLimits.noCap') }}
                  </span>
                </span>
              </span>
            </li>
          </ul>
        </li>
      </ul>
    </div>
  </BaseDialog>

  <!-- Create / edit preset -->
  <BaseDialog
    :show="editorOpen"
    :title="editingPreset
      ? t('subscriptionModelLimits.preset.edit')
      : t('subscriptionModelLimits.preset.create')"
    width="wide"
    :z-index="zIndex + 10"
    @close="closeEditor"
  >
    <form id="model-limit-preset-form" class="space-y-5" @submit.prevent="savePreset">
      <!-- Section 1: configuration details -->
      <div class="space-y-4" data-test="preset-info-section">
        <h4 class="text-sm font-semibold text-gray-800 dark:text-gray-100">
          <span aria-hidden="true">① </span>{{ t('subscriptionModelLimits.preset.infoSection') }}
        </h4>
      <div>
        <label for="preset-name" class="input-label">
          {{ t('subscriptionModelLimits.preset.name') }}
        </label>
        <input
          id="preset-name"
          v-model="form.name"
          type="text"
          class="input min-h-[44px]"
          :placeholder="t('subscriptionModelLimits.preset.namePlaceholder')"
          maxlength="100"
          :disabled="saving"
          :aria-invalid="nameMissing ? 'true' : undefined"
          autocomplete="off"
          data-test="preset-name-input"
        />
      </div>
      <div>
        <label for="preset-group" class="input-label">
          {{ t('subscriptionModelLimits.preset.group') }}
        </label>
        <select
          id="preset-group"
          v-model="form.group_id"
          class="input min-h-[44px]"
          :disabled="saving"
          :aria-invalid="groupMissing ? 'true' : undefined"
          data-test="preset-group-select"
        >
          <option :value="null">{{ t('subscriptionModelLimits.preset.groupPlaceholder') }}</option>
          <option v-for="group in editorGroups" :key="group.id" :value="group.id">
            {{ group.name }}
          </option>
        </select>
        <p class="input-hint">{{ t('subscriptionModelLimits.preset.groupHint') }}</p>
      </div>
      </div>

      <ModelLimitEditor
        v-model="form.drafts"
        :kind="editorKind"
        :group-selected="form.group_id != null"
        :group-id="form.group_id"
        :group-caps="editorCaps"
        :disabled="saving"
        :show-errors="true"
        :numbered-sections="true"
        :focus-errors-key="focusErrorsKey"
      />

      <ul v-if="formIssues.length" class="space-y-0.5" aria-live="polite" data-test="preset-form-issues">
        <li v-for="issue in formIssues" :key="issue" class="text-xs text-amber-700 dark:text-amber-300">
          {{ issue }}
        </li>
      </ul>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button
          type="button"
          class="btn btn-secondary min-h-[44px]"
          :disabled="saving"
          @click="closeEditor"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="model-limit-preset-form"
          class="btn btn-primary min-h-[44px]"
          :disabled="saving || !canSave"
          data-test="preset-save"
        >
          {{ saving ? t('common.loading') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <ConfirmDialog
    :show="deletingPreset != null"
    :title="t('subscriptionModelLimits.preset.deleteTitle')"
    :message="t('subscriptionModelLimits.preset.deleteConfirm', { name: deletingPreset?.name ?? '' })"
    :confirm-text="t('common.delete')"
    :cancel-text="t('common.cancel')"
    :danger="true"
    :z-index="zIndex + 20"
    @confirm="confirmDelete"
    @cancel="deletingPreset = null"
  />
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type { ModelLimitPreset } from '@/api/admin/subscriptions'
import type { Group } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelLimitEditor from './ModelLimitEditor.vue'
import ModelProviderBadge from './ModelProviderBadge.vue'
import {
  MODEL_LIMIT_WINDOWS,
  formatModelLimitValue,
  groupModelLimitCaps,
  inferModelLimitKind,
  modelLimitDraftsToPayload,
  validateModelLimitDrafts,
  type ModelLimitDraft
} from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    show: boolean
    /** All groups; only active subscription groups can own a preset. */
    groups: Group[]
    /** When opening, jump straight into creating a preset for this group. */
    initialGroupId?: number | null
    zIndex?: number
  }>(),
  { initialGroupId: null, zIndex: 60 }
)

const emit = defineEmits<{
  close: []
  /** Presets changed; parents should reload any preset pickers. */
  changed: []
}>()

const { t, locale } = useI18n()
const appStore = useAppStore()

const presets = ref<ModelLimitPreset[]>([])
const loading = ref(false)
const loadError = ref(false)
const filterGroupId = ref<number | ''>('')

const subscriptionGroups = computed(() =>
  props.groups.filter((group) => group.subscription_type === 'subscription' && group.status === 'active')
)

/** Filter offers every group that owns a preset, plus all subscription groups. */
const filterGroups = computed(() => {
  const byId = new Map<number, { id: number; name: string }>()
  for (const group of subscriptionGroups.value) byId.set(group.id, { id: group.id, name: group.name })
  for (const preset of presets.value) {
    if (!byId.has(preset.group_id)) {
      byId.set(preset.group_id, { id: preset.group_id, name: groupName(preset.group_id) })
    }
  }
  return [...byId.values()]
})

const filteredPresets = computed(() =>
  filterGroupId.value === ''
    ? presets.value
    : presets.value.filter((preset) => preset.group_id === Number(filterGroupId.value))
)

function groupName(groupId: number): string {
  return (
    props.groups.find((group) => group.id === groupId)?.name ??
    t('subscriptionModelLimits.preset.unknownGroup', { id: groupId })
  )
}

async function loadPresets() {
  loading.value = true
  loadError.value = false
  try {
    presets.value = (await adminAPI.subscriptions.listModelLimitPresets()) || []
  } catch {
    presets.value = []
    loadError.value = true
  } finally {
    loading.value = false
  }
}

// ---- Editor -------------------------------------------------------------
const editorOpen = ref(false)
const editingPreset = ref<ModelLimitPreset | null>(null)
const saving = ref(false)
const focusErrorsKey = ref(0)
const form = reactive({
  name: '',
  group_id: null as number | null,
  drafts: [] as ModelLimitDraft[]
})

/** Keep the preset's current group selectable even if it was deactivated. */
const editorGroups = computed(() => {
  const groups = [...subscriptionGroups.value]
  if (form.group_id != null && !groups.some((group) => group.id === form.group_id)) {
    const current = props.groups.find((group) => group.id === form.group_id)
    if (current) groups.push(current)
  }
  return groups
})

const editorGroup = computed(
  () => props.groups.find((group) => group.id === form.group_id) ?? null
)
const editorKind = computed(() => inferModelLimitKind(editorGroup.value))
/** Group total quota per window, from the group DTO's limit fields. */
const editorCaps = computed(() => groupModelLimitCaps(editorGroup.value, editorKind.value))

const nameMissing = computed(() => !form.name.trim())
const groupMissing = computed(() => form.group_id == null)
const draftIssues = computed(() =>
  validateModelLimitDrafts(form.drafts, editorKind.value, editorCaps.value)
)
/** Live completeness checklist: saving stays disabled until this is empty. */
const formIssues = computed<string[]>(() => {
  const issues: string[] = []
  if (nameMissing.value) issues.push(t('subscriptionModelLimits.preset.nameRequired'))
  if (groupMissing.value) issues.push(t('subscriptionModelLimits.preset.groupRequired'))
  if (form.drafts.length === 0) {
    issues.push(t('subscriptionModelLimits.preset.limitsRequired'))
  } else if (draftIssues.value.length > 0) {
    issues.push(t('subscriptionModelLimits.preset.limitsInvalid'))
  }
  return issues
})
const canSave = computed(() => formIssues.value.length === 0)

function openCreate(groupId?: number) {
  editingPreset.value = null
  form.name = ''
  form.group_id = groupId ?? (filterGroupId.value === '' ? null : Number(filterGroupId.value))
  form.drafts = []
  editorOpen.value = true
}

function openEdit(preset: ModelLimitPreset) {
  editingPreset.value = preset
  form.name = preset.name
  form.group_id = preset.group_id
  form.drafts = preset.model_limits.map((limit) => ({ ...limit }))
  editorOpen.value = true
}

function closeEditor() {
  if (saving.value) return
  editorOpen.value = false
  editingPreset.value = null
}

async function savePreset() {
  if (saving.value) return
  if (!canSave.value || form.group_id == null) {
    // Inline errors are already visible; move focus to the first bad field.
    focusErrorsKey.value++
    return
  }

  const request = {
    name: form.name.trim(),
    group_id: form.group_id,
    model_limits: modelLimitDraftsToPayload(form.drafts) ?? []
  }
  saving.value = true
  try {
    const saved = editingPreset.value
      ? await adminAPI.subscriptions.updateModelLimitPreset(editingPreset.value.id, request)
      : await adminAPI.subscriptions.createModelLimitPreset(request)
    const index = presets.value.findIndex((preset) => preset.id === saved.id)
    if (index >= 0) presets.value.splice(index, 1, saved)
    else presets.value.unshift(saved)
    if (filterGroupId.value !== '' && Number(filterGroupId.value) !== saved.group_id) {
      filterGroupId.value = ''
    }
    appStore.showSuccess(
      t(
        editingPreset.value
          ? 'subscriptionModelLimits.preset.updated'
          : 'subscriptionModelLimits.preset.created'
      )
    )
    editorOpen.value = false
    editingPreset.value = null
    emit('changed')
  } catch (error: any) {
    appStore.showError(
      error?.response?.data?.detail || t('subscriptionModelLimits.preset.saveFailed')
    )
  } finally {
    saving.value = false
  }
}

// ---- Delete -------------------------------------------------------------
const deletingPreset = ref<ModelLimitPreset | null>(null)
const deleting = ref(false)

function askDelete(preset: ModelLimitPreset) {
  deletingPreset.value = preset
}

async function confirmDelete() {
  if (!deletingPreset.value || deleting.value) return
  deleting.value = true
  try {
    await adminAPI.subscriptions.deleteModelLimitPreset(deletingPreset.value.id)
    presets.value = presets.value.filter((preset) => preset.id !== deletingPreset.value!.id)
    deletingPreset.value = null
    appStore.showSuccess(t('subscriptionModelLimits.preset.deleted'))
    emit('changed')
  } catch (error: any) {
    appStore.showError(
      error?.response?.data?.detail || t('subscriptionModelLimits.preset.deleteFailed')
    )
  } finally {
    deleting.value = false
  }
}

watch(
  () => props.show,
  (show) => {
    if (show) {
      void loadPresets()
      if (props.initialGroupId != null) openCreate(props.initialGroupId)
    } else {
      editorOpen.value = false
      editingPreset.value = null
      deletingPreset.value = null
    }
  },
  { immediate: true }
)
</script>
