<template>
  <InventoryTable v-if="tenant" :tenant="tenant" />
</template>
<script setup lang="ts">
import { useReseller } from '@/composables/useReseller'
import InventoryTable from './InventoryTable.vue'
const { tenant } = useReseller()
</script>
