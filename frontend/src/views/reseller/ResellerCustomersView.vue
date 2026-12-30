<template>
  <CustomerDirectory v-if="tenant" :customers="tenant.clients" />
</template>
<script setup lang="ts">
import { useReseller } from '@/composables/useReseller'
import CustomerDirectory from './CustomerDirectory.vue'
const { tenant } = useReseller()
</script>
