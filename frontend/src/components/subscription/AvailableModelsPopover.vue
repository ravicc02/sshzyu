<template>
  <!-- Trigger wraps a quota bar (or the compact summary). Hover, keyboard
       focus and tap all open the same popover; tap outside / Esc closes. -->
  <div v-if="disabled">
    <slot />
  </div>
  <div
    v-else
    ref="rootRef"
    class="relative"
    @focusin="onFocusIn"
    @focusout="onFocusOut"
  >
    <button
      ref="triggerRef"
      type="button"
      class="block min-h-[44px] w-full rounded-lg text-left focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50"
      :aria-haspopup="'dialog'"
      :aria-expanded="open"
      :aria-controls="panelId"
      :aria-label="ariaLabel"
      data-test="available-models-popover-trigger"
      @mouseenter="onHover(true)"
      @mouseleave="onHover(false)"
      @click="onTriggerClick"
      @keydown.esc="closeAndRefocus"
    >
      <slot />
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        :id="panelId"
        ref="panelRef"
        role="dialog"
        :aria-label="title"
        class="fixed z-[90] max-h-[min(24rem,calc(100vh-1rem))] overflow-y-auto rounded-xl border border-gray-200 bg-white p-3 shadow-xl dark:border-dark-600 dark:bg-dark-800"
        :style="panelStyle"
        data-test="available-models-popover"
        @mouseenter="onHover(true)"
        @mouseleave="onHover(false)"
        @focusin="onFocusIn"
        @focusout="onFocusOut"
        @keydown.esc="closeAndRefocus"
      >
        <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ title }}</h4>
          <span class="text-[11px] text-gray-500 dark:text-gray-400">
            {{ t('subscriptionModelLimits.unitHint', {
              unit: t(`subscriptionModelLimits.unit.${kind}`)
            }) }}
          </span>
        </div>

        <p
          v-if="limits.length === 0"
          class="pt-2 text-xs text-gray-500 dark:text-gray-400"
          data-test="available-models-popover-empty"
        >
          {{ t('subscriptionModelLimits.empty') }}
        </p>

        <ul v-else class="mt-2 space-y-2">
          <li
            v-for="limit in limits"
            :key="limit.model"
            class="rounded-lg bg-gray-50 px-2.5 py-2 dark:bg-dark-700/40"
            data-test="available-models-popover-row"
          >
            <ModelProviderBadge :model="limit.model" :size="28" />
            <div class="mt-2 space-y-1.5">
              <div v-for="w in shownWindows" :key="w" class="space-y-1">
                <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5 text-xs">
                  <span class="font-medium text-gray-600 dark:text-gray-300">
                    {{ t(`subscriptionModelLimits.${w}`) }}
                  </span>
                  <span class="tabular-nums text-gray-700 dark:text-gray-200">
                    <template v-if="limit[`${w}_limit`] != null">
                      {{ t('subscriptionModelLimits.usageOf', {
                        used: formatModelLimitValue(limit[`${w}_usage`], kind, locale),
                        limit: formatModelLimitValue(limit[`${w}_limit`], kind, locale)
                      }) }}
                      <span class="ml-1 text-gray-400 dark:text-gray-500">
                        ({{ Math.round(percent(limit, w)) }}%)
                      </span>
                    </template>
                    <template v-else>
                      {{ formatModelLimitValue(limit[`${w}_usage`], kind, locale) }}
                      <span class="text-gray-400 dark:text-gray-500">
                        / {{ t('subscriptionModelLimits.noCap') }}
                      </span>
                    </template>
                  </span>
                </div>
                <div
                  v-if="limit[`${w}_limit`] != null"
                  class="h-1.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600"
                  role="progressbar"
                  :aria-label="`${limit.model} ${t(`subscriptionModelLimits.${w}`)}`"
                  :aria-valuenow="Math.round(Math.min(percent(limit, w), 100))"
                  aria-valuemin="0"
                  aria-valuemax="100"
                >
                  <div
                    class="h-full rounded-full transition-[width] duration-300"
                    :class="barClass(percent(limit, w))"
                    :style="{ width: `${Math.min(percent(limit, w), 100)}%` }"
                  />
                </div>
              </div>
            </div>
          </li>
        </ul>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch, type CSSProperties } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelProviderBadge from './ModelProviderBadge.vue'
import type { SubscriptionModelLimit } from '@/types'
import {
  MODEL_LIMIT_WINDOWS,
  formatModelLimitValue,
  type ModelLimitKind,
  type ModelLimitWindow
} from '@/utils/modelLimits'

const props = withDefaults(
  defineProps<{
    limits: SubscriptionModelLimit[]
    kind: ModelLimitKind
    /** Show only this window (hovering that quota bar); null shows all. */
    window?: ModelLimitWindow | null
    /** Accessible name for the trigger; defaults to a generic label. */
    ariaLabel?: string
    /** Render the slot plainly (no trigger/popover), e.g. a quota bar
     * whose unit does not match the model limits. */
    disabled?: boolean
  }>(),
  { window: null, ariaLabel: undefined, disabled: false }
)

const { t, locale } = useI18n()

const panelId = `available-models-popover-${Math.random().toString(36).slice(2, 9)}`
const rootRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLElement | null>(null)
const panelRef = ref<HTMLElement | null>(null)

const open = ref(false)
// Click/tap pins the popover open (touch has no hover); hover and focus
// open it transiently. It closes only when none of the three holds it.
const pinned = ref(false)
const hovering = ref(false)
const focusWithin = ref(false)
let closeTimer: ReturnType<typeof setTimeout> | null = null

const shownWindows = computed<ModelLimitWindow[]>(() =>
  props.window ? [props.window] : MODEL_LIMIT_WINDOWS
)
const title = computed(() =>
  props.window
    ? t('subscriptionModelLimits.popoverTitle', {
        window: t(`subscriptionModelLimits.${props.window}`)
      })
    : t('subscriptionModelLimits.title')
)
const ariaLabel = computed(
  () => props.ariaLabel ?? `${title.value} · ${t('subscriptionModelLimits.viewDetails')}`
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

// ---- Open / close state --------------------------------------------------
function syncOpen() {
  const shouldOpen = pinned.value || hovering.value || focusWithin.value
  if (shouldOpen) {
    if (closeTimer) clearTimeout(closeTimer)
    closeTimer = null
    open.value = true
  } else if (open.value && !closeTimer) {
    // Small grace period so the pointer can travel into the popover.
    closeTimer = setTimeout(() => {
      closeTimer = null
      if (!pinned.value && !hovering.value && !focusWithin.value) open.value = false
    }, 150)
  }
}

function onHover(value: boolean) {
  hovering.value = value
  syncOpen()
}

function onFocusIn() {
  focusWithin.value = true
  syncOpen()
}

function onFocusOut(event: FocusEvent) {
  const next = event.relatedTarget as Node | null
  if (next && (rootRef.value?.contains(next) || panelRef.value?.contains(next))) return
  focusWithin.value = false
  syncOpen()
}

function onTriggerClick() {
  pinned.value = !pinned.value
  if (!pinned.value) {
    // Tapping the trigger again closes even while hover/focus would hold
    // it; the next hover/focus/click reopens.
    hovering.value = false
    focusWithin.value = false
  }
  syncOpen()
  if (!pinned.value && !hovering.value && !focusWithin.value) open.value = false
}

function closeAndRefocus() {
  pinned.value = false
  hovering.value = false
  focusWithin.value = false
  if (closeTimer) clearTimeout(closeTimer)
  closeTimer = null
  open.value = false
  triggerRef.value?.focus()
}

function onDocumentPointerDown(event: PointerEvent) {
  const target = event.target as Node
  if (rootRef.value?.contains(target) || panelRef.value?.contains(target)) return
  pinned.value = false
  hovering.value = false
  focusWithin.value = false
  open.value = false
}

watch(open, (isOpen) => {
  if (isOpen) {
    document.addEventListener('pointerdown', onDocumentPointerDown, true)
    window.addEventListener('resize', positionPanel)
    window.addEventListener('scroll', positionPanel, true)
    void nextTick(positionPanel)
  } else {
    document.removeEventListener('pointerdown', onDocumentPointerDown, true)
    window.removeEventListener('resize', positionPanel)
    window.removeEventListener('scroll', positionPanel, true)
  }
})

onBeforeUnmount(() => {
  if (closeTimer) clearTimeout(closeTimer)
  document.removeEventListener('pointerdown', onDocumentPointerDown, true)
  window.removeEventListener('resize', positionPanel)
  window.removeEventListener('scroll', positionPanel, true)
})

// ---- Positioning ---------------------------------------------------------
// Fixed + teleported so card overflow never clips it; flips above the
// trigger when there is not enough room below, clamped to the viewport.
const panelStyle = ref<CSSProperties>({ visibility: 'hidden' })

function positionPanel() {
  const trigger = triggerRef.value
  const panel = panelRef.value
  if (!trigger || !panel) return
  const rect = trigger.getBoundingClientRect()
  const margin = 8
  const width = Math.min(360, window.innerWidth - margin * 2)
  const left = Math.max(margin, Math.min(rect.left, window.innerWidth - width - margin))
  const panelHeight = panel.offsetHeight
  const below = rect.bottom + 6
  const fitsBelow = below + panelHeight <= window.innerHeight - margin
  const top = fitsBelow
    ? below
    : Math.max(margin, rect.top - panelHeight - 6)
  panelStyle.value = {
    left: `${left}px`,
    top: `${top}px`,
    width: `${width}px`,
    visibility: 'visible'
  }
}
</script>
