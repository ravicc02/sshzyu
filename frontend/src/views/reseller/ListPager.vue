<template>
  <div v-if="total > pageSize" class="rp-pager">
    <span class="rp-hint">共 {{ total }} 条 · {{ modelValue }} / {{ pages }}</span>
    <button type="button" class="rp-link" :disabled="modelValue <= 1" @click="emit('update:modelValue',modelValue - 1)">上一页</button>
    <button type="button" class="rp-link" :disabled="modelValue >= pages" @click="emit('update:modelValue',modelValue + 1)">下一页</button>
  </div>
</template>
<script lang="ts">
export const pageSize = 10
</script>
<script setup lang="ts">
import { computed, watch } from 'vue'
const props = defineProps<{ total:number; modelValue:number }>()
const emit = defineEmits<{ 'update:modelValue': [value:number] }>()
const pages = computed(() => Math.max(1, Math.ceil(props.total / pageSize)))
watch(pages, n => { if (props.modelValue > n) emit('update:modelValue', n) })
</script>
