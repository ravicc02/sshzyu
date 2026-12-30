<template>
  <div class="flex flex-wrap items-center gap-2">
    <span v-if="row.manualStatus !== 'sealed' && row.balance < row.minimum" class="text-xs text-amber-600 dark:text-amber-400">低于预存，补足 50 后恢复</span>
    <button v-if="row.manualStatus !== 'sealed'" class="btn btn-secondary btn-sm" type="button" :disabled="busy" @click="transition(row.manualStatus === 'paused' ? 'active' : 'paused')">{{ row.manualStatus === 'paused' ? '恢复' : '停服' }}</button>
    <button v-if="row.manualStatus !== 'sealed'" class="btn btn-secondary btn-sm text-red-600 dark:text-red-400" type="button" :disabled="busy" @click="seal = true">封停</button>
    <button v-else class="btn btn-secondary btn-sm" type="button" :disabled="busy" @click="transition('active')">解封</button>
    <ConfirmDialog :show="seal" title="确认封停租户" :message="'封停 ' + row.name + ' 后，该租户的密钥暂停服务，库存兑换码将全部作废。解封不会恢复已作废的码。'" confirm-text="确认封停" danger @cancel="seal = false" @confirm="transition('sealed')" />
    <p v-if="error" class="w-full text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
  </div>
</template>
<script setup lang="ts">
import { type Summary, type Tenant, type Status, panel } from '@/composables/useReseller'
import { ref } from 'vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { useAction } from './useAction'
const props = defineProps<{ row: Summary }>()
const emit = defineEmits<{ changed: [tenant: Tenant] }>()
const seal = ref(false)
const { busy, error, run } = useAction()
function transition(status: Status) {
  seal.value = false
  void run(async () => { emit('changed', await panel<Tenant>('/admin/status', 'POST', { tenant: props.row.id, status })) })
}
</script>
