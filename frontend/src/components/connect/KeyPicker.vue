<template>
  <div>
    <div v-if="state === 'loading'" class="flex flex-wrap items-center gap-2" aria-busy="true">
      <div class="h-10 w-64 animate-pulse rounded-full bg-gray-100 dark:bg-[#262626]" />
      <div class="h-10 w-28 animate-pulse rounded-full bg-gray-100 dark:bg-[#262626]" />
    </div>
    <div v-else-if="state === 'empty'" class="flex flex-wrap items-center gap-3">
      <p class="text-sm text-gray-500 dark:text-gray-400">还没有 API 密钥，先创建一把再导入。</p>
      <RouterLink to="/keys" class="inline-flex h-10 items-center rounded-full bg-gray-900 px-5 text-sm font-semibold text-white transition hover:bg-gray-700 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200">+ 创建密钥</RouterLink>
    </div>
    <div v-else class="flex flex-wrap items-center gap-2">
      <select v-model="selectedId" class="h-10 w-72 max-w-full rounded-full border border-gray-300 bg-white px-4 text-sm text-gray-900 outline-none transition focus:border-gray-900 dark:border-[#3a3a3a] dark:bg-[#171717] dark:text-white dark:focus:border-white" aria-label="选择 API 密钥" @change="emitSelected">
        <option v-for="k in keys" :key="k.id" :value="k.id">{{ k.name }} · {{ mask(k.key) }}</option>
      </select>
      <RouterLink to="/keys" class="inline-flex h-10 items-center rounded-full bg-white px-5 text-sm font-medium text-gray-900 ring-1 ring-gray-300 transition hover:bg-gray-50 dark:bg-transparent dark:text-white dark:ring-[#3a3a3a] dark:hover:bg-[#262626]">+ 创建密钥</RouterLink>
    </div>
    <p v-if="error" class="mt-2 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { keysAPI } from '@/api/keys'
import type { ApiKey } from '@/types'

const emit = defineEmits<{ (e: 'update:key', value: string | null): void }>()
const state = ref<'loading' | 'empty' | 'ready'>('loading')
const keys = ref<ApiKey[]>([])
const selectedId = ref<number | null>(null)
const error = ref('')

function mask(key: string): string {
  if (!key) return ''
  return key.length > 10 ? `${key.slice(0, 6)}…${key.slice(-4)}` : '••••'
}
function emitSelected() {
  emit('update:key', keys.value.find((k) => k.id === selectedId.value)?.key ?? null)
}
async function load() {
  state.value = 'loading'
  error.value = ''
  try {
    const res = await keysAPI.list(1, 100)
    keys.value = (res.items || []).filter((k) => k.status === 'active')
    if (keys.value.length === 0) {
      state.value = 'empty'
      emit('update:key', null)
    } else {
      selectedId.value = keys.value[0].id
      state.value = 'ready'
      emitSelected()
    }
  } catch {
    error.value = '密钥列表加载失败，刷新页面重试。'
    state.value = 'empty'
  }
}
onMounted(load)
</script>
