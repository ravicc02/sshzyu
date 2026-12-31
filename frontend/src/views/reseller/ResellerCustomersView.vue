<template>
  <CustomerDirectory v-if="tenant" :customers="tenant.clients" @changed="load(true)" />
</template>
<script setup lang="ts">
import { useReseller } from '@/composables/useReseller'
import CustomerDirectory from './CustomerDirectory.vue'
const { tenant, load } = useReseller()
</script>
