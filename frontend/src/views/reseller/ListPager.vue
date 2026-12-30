<template>
  <Pagination v-if="total > pageSize" :total="total" :page="modelValue" :page-size="pageSize"
    :show-page-size-selector="false" @update:page="emit('update:modelValue', $event)" />
</template>
<script lang="ts">
export const pageSize = 10
</script>
<script setup lang="ts">
import { watch } from 'vue'
import Pagination from '@/components/common/Pagination.vue'
const props = defineProps<{ total: number; modelValue: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
watch(() => props.total, total => {
  const pages = Math.max(1, Math.ceil(total / pageSize))
  if (props.modelValue > pages) emit('update:modelValue', pages)
})
</script>
