<template>
  <div class="overflow-hidden rounded-2xl border border-gray-200 bg-white dark:border-[#262626] dark:bg-[#171717]">
    <div class="flex h-11 items-center justify-between gap-3 border-b border-gray-100 px-3 dark:border-[#262626]">
      <div v-if="tabs.length > 1" class="flex min-w-0 gap-1 overflow-x-auto" role="tablist" :aria-label="title">
        <button
          v-for="(t, i) in tabs"
          :key="t.label"
          role="tab"
          :aria-selected="active === i"
          class="h-[26px] shrink-0 rounded-full px-3 text-[13px] font-medium transition"
          :class="active === i
            ? 'bg-white text-gray-900 ring-1 ring-gray-300 dark:bg-[#262626] dark:text-white dark:ring-[#3a3a3a]'
            : 'text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="active = i"
        >{{ t.label }}</button>
      </div>
      <span v-else class="truncate px-1 text-[13px] font-medium text-gray-500 dark:text-gray-400">{{ tabs[0]?.label || title }}</span>
      <button
        class="shrink-0 rounded-full px-2.5 py-1 text-[13px] font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-[#262626] dark:hover:text-white"
        @click="copy"
      >{{ copied ? '✓ 已复制' : '复制' }}</button>
    </div>
    <pre class="overflow-x-auto px-5 py-4 font-mono text-[13px] leading-[1.7] text-gray-800 dark:text-gray-200"><code>{{ currentCode }}</code></pre>
    <Teleport to="body">
      <Transition name="connect-toast">
        <div
          v-if="copied"
          class="fixed bottom-6 right-6 z-[100] overflow-hidden rounded-xl border border-gray-200 bg-white shadow-lg dark:border-[#262626] dark:bg-[#171717]"
          role="status"
        >
          <div class="flex items-center gap-2 px-4 py-3 text-sm font-medium text-gray-900 dark:text-white">
            <span class="flex h-5 w-5 items-center justify-center rounded-full bg-green-500 text-[11px] font-bold text-white">✓</span>
            已复制到剪贴板
          </div>
          <div class="connect-toast-bar h-0.5 bg-green-500" />
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

export interface CodeTab { label: string; code: string }

const props = withDefaults(defineProps<{ title?: string; code?: string; tabs?: CodeTab[] }>(), {
  title: '',
  code: '',
  tabs: undefined
})
const tabs = computed<CodeTab[]>(() => props.tabs?.length ? props.tabs : [{ label: props.title, code: props.code }])
const active = ref(0)
watch(tabs, () => { if (active.value >= tabs.value.length) active.value = 0 })
const currentCode = computed(() => tabs.value[active.value]?.code || '')
const copied = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  try {
    await navigator.clipboard.writeText(currentCode.value)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = currentCode.value
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
  copied.value = true
  clearTimeout(timer)
  timer = setTimeout(() => (copied.value = false), 2000)
}
</script>

<style scoped>
.connect-toast-enter-active, .connect-toast-leave-active { transition: opacity .2s ease, transform .2s ease; }
.connect-toast-enter-from, .connect-toast-leave-to { opacity: 0; transform: translateY(8px); }
.connect-toast-bar { animation: connect-toast-shrink 2s linear forwards; }
@keyframes connect-toast-shrink { from { width: 100%; } to { width: 0; } }
</style>
