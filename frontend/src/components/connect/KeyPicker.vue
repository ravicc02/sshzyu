<template>
  <div>
    <!-- 加载骨架，防闪烁 -->
    <div v-if="state === 'loading'" class="flex flex-wrap items-center gap-2" aria-busy="true">
      <div class="h-10 w-64 animate-pulse rounded-lg bg-gray-200 dark:bg-gray-700" />
      <div class="h-10 w-24 animate-pulse rounded-lg bg-gray-200 dark:bg-gray-700" />
      <div class="h-10 w-28 animate-pulse rounded-lg bg-gray-200 dark:bg-gray-700" />
    </div>

    <!-- 无密钥 -->
    <div v-else-if="state === 'empty'" class="flex flex-wrap items-center gap-3">
      <p class="text-sm text-gray-500 dark:text-gray-400">还没有 API 密钥，先创建一把再导入。</p>
      <button class="btn btn-primary" :disabled="creating" @click="createKey">
        {{ creating ? '创建中…' : '+ 创建密钥' }}
      </button>
      <RouterLink to="/keys" class="text-sm text-gray-500 underline-offset-2 hover:underline dark:text-gray-400">去密钥页管理</RouterLink>
    </div>

    <!-- 有密钥：未解锁 / 已解锁 -->
    <div v-else class="flex flex-wrap items-center gap-2">
      <select
        v-model="selectedId"
        class="input w-64 max-w-full"
        aria-label="选择 API 密钥"
        @change="onSelect"
      >
        <option v-for="k in keys" :key="k.id" :value="k.id">
          {{ k.name }} · {{ mask(k.key) }}
        </option>
      </select>
      <button v-if="!unlockedKey" class="btn btn-secondary" @click="unlock">解锁密钥</button>
      <span v-else class="inline-flex items-center gap-1 text-sm font-medium text-emerald-600 dark:text-emerald-400">
        ✓ 已解锁，将自动填入下方配置
      </span>
      <button class="btn btn-secondary" :disabled="creating" @click="createKey">
        {{ creating ? '创建中…' : '+ 创建密钥' }}
      </button>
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
const unlockedKey = ref<string | null>(null)
const creating = ref(false)
const error = ref('')

function mask(key: string): string {
  if (!key) return ''
  return key.length > 10 ? `${key.slice(0, 6)}…${key.slice(-4)}` : '••••'
}

function selected(): ApiKey | undefined {
  return keys.value.find((k) => k.id === selectedId.value)
}

function onSelect() {
  unlockedKey.value = null
  emit('update:key', null)
}

function unlock() {
  const k = selected()
  if (!k) return
  unlockedKey.value = k.key
  emit('update:key', k.key)
}

async function load() {
  state.value = 'loading'
  error.value = ''
  try {
    const res = await keysAPI.list(1, 100)
    keys.value = (res.items || []).filter((k) => k.status === 'active')
    if (keys.value.length === 0) {
      state.value = 'empty'
    } else {
      selectedId.value = keys.value[0].id
      state.value = 'ready'
    }
  } catch {
    error.value = '密钥列表加载失败，刷新页面重试。'
    state.value = 'empty'
  }
}

async function createKey() {
  creating.value = true
  error.value = ''
  try {
    const created = await keysAPI.create('接入指南')
    keys.value = [created, ...keys.value]
    selectedId.value = created.id
    state.value = 'ready'
    unlockedKey.value = created.key
    emit('update:key', created.key)
  } catch {
    error.value = '创建失败，可去密钥页手动创建后再回来。'
  } finally {
    creating.value = false
  }
}

onMounted(load)
defineExpose({ unlock, unlockedKey })
</script>
