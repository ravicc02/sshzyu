<template>
  <div class="space-y-4">
    <header>
      <h1 class="text-xl font-semibold text-gray-900 dark:text-white">分组与定价</h1>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">按计价单位设置售价。保存价格不会自动上架，上下架对整组生效。</p>
    </header>
    <RatesEditor v-if="shopId" :key="shopId" />
    <p v-else class="card p-5" role="status">暂无店铺权限，请先<RouterLink class="underline" to="/reseller">开通代理</RouterLink>。</p>
  </div>
</template>
<script setup lang="ts">
import { useReseller } from '@/composables/useReseller'
import RatesEditor from './RatesEditor.vue'
const { shopId } = useReseller()
</script>
