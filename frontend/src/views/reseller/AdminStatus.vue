<template>
  <div class="flex flex-wrap items-center gap-2">
    <span v-if="row.manualStatus !== 'sealed' && row.balance < row.minimum" class="text-xs text-amber-600 dark:text-amber-400">低于预存，补足 50 后恢复</span>
    <button v-if="row.manualStatus !== 'sealed'" class="btn btn-secondary btn-sm" type="button" :disabled="busy" @click="transition(row.manualStatus === 'paused' ? 'active' : 'paused')">{{ row.manualStatus === 'paused' ? '解冻' : '冻结' }}</button>
    <button v-if="row.manualStatus !== 'sealed'" class="btn btn-secondary btn-sm text-red-600 dark:text-red-400" type="button" :disabled="busy" @click="seal = true">取消资格</button>
    <button v-else class="btn btn-secondary btn-sm" type="button" :disabled="busy" @click="transition('active')">恢复资格</button>
    <ConfirmDialog :show="seal" title="确认取消代理资格" :message="'取消 ' + row.name + ' 的代理资格后，子站停服、客户密钥暂停服务，全部未用兑换码将被禁用。恢复资格不会恢复已禁用的兑换码。'" confirm-text="确认取消资格" danger @cancel="seal = false" @confirm="transition('sealed')" />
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
