<template>
  <div class="overflow-hidden rounded-xl bg-gray-950 text-gray-100 ring-1 ring-gray-800">
    <div class="flex items-center justify-between px-4 py-2 text-xs text-gray-400">
      <span class="truncate">{{ title }}</span>
      <button
        class="shrink-0 rounded-md px-2 py-1 font-medium text-gray-300 transition hover:bg-gray-800 hover:text-white"
        @click="copy"
      >
        {{ copied ? '已复制 ✓' : '复制' }}
      </button>
    </div>
    <pre class="overflow-x-auto px-4 pb-4 text-[13px] leading-6"><code>{{ code }}</code></pre>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ title: string; code: string }>()
const copied = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  try {
    await navigator.clipboard.writeText(props.code)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = props.code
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
