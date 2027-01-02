<template>
  <div class="space-y-4">
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-semibold text-gray-900 dark:text-white">分组分发</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">管理供货范围和拿货价。新增授权由代理确认上架。</p>
      </div>
      <div class="flex rounded-xl bg-gray-100 p-1 dark:bg-dark-800" role="group" aria-label="目录视图">
        <button type="button" class="view-switch" :aria-pressed="!targeted" @click="go()">全局目录</button>
        <button type="button" class="view-switch" :aria-pressed="targeted" @click="go(current?.id ?? tenants[0]?.id ?? 'choose')">按代理分配</button>
      </div>
    </header>
    <div v-if="targeted" class="card flex flex-wrap items-center justify-between gap-3 p-4">
      <label class="flex w-full min-w-0 flex-wrap items-center gap-3 text-sm sm:w-auto">
        <span>选择代理</span>
        <select class="input w-full min-w-0 sm:w-72" :value="current?.id || ''" @change="selectTenant">
          <option value="" disabled>{{ loading ? '正在读取代理…' : '请选择代理' }}</option>
          <option v-for="shop in tenants" :key="shop.id" :value="shop.id">{{ shop.brandName }} · {{ shop.name }} · #{{ shop.id }}</option>
        </select>
      </label>
      <RouterLink v-if="current" class="btn btn-secondary btn-sm" :to="{path:'/admin/resellers/detail',query:{id:current.id}}">查看代理详情</RouterLink>
      <p v-if="!current && !loading && !error" class="text-sm text-gray-500" role="status">{{ tenants.length ? '请选择有效代理。' : '暂无代理，可前往代理列表开通。' }}</p>
    </div>
    <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }} <button class="underline" @click="load">重试</button></p>
    <RatesEditor v-if="!targeted || current" :key="current?.id || 'global'" admin :tenant-id="current?.id" :tenants="tenants" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { panel, type Summary } from '@/composables/useReseller'
import RatesEditor from './RatesEditor.vue'
import { useAction } from './useAction'

const route = useRoute()
const router = useRouter()
const tenants = ref<Summary[]>([])
const targeted = computed(() => route.query.tenant !== undefined)
const current = computed(() => tenants.value.find(t => t.id === Number(route.query.tenant)))
const { run, busy: loading, error } = useAction()
function go(id?: number | 'choose') {
  void router.replace({ path: '/admin/resellers/groups', query: id ? {tenant: id} : {} })
}
function selectTenant(event: Event) {
  const select = event.target as HTMLSelectElement
  const next = Number(select.value)
  select.value = String(current.value?.id || '')
  if (tenants.value.some(t => t.id === next)) go(next)
}
function load() {
  void run(async () => {
    tenants.value = await panel<Summary[]>('/admin/tenants')
    if (route.query.tenant === 'choose' && tenants.value.length) go(tenants.value[0].id)
  })
}
onMounted(load)
</script>
<style scoped>
.view-switch { @apply rounded-lg px-4 py-2 text-sm font-medium text-gray-500 dark:text-gray-400; }
.view-switch[aria-pressed=true] { @apply bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white; }
</style>
