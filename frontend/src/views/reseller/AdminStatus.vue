<template>
  <div class="rp-actions rp-status-actions">
    <span v-if="row.manualStatus !== 'sealed' && row.spendable <= 0" class="rp-hint rp-warn">已到最低主余额</span>
    <button v-if="row.manualStatus !== 'sealed'" class="rp-link" type="button" :disabled="busy || (row.manualStatus === 'paused' && row.spendable <= 0)" @click="transition(row.manualStatus === 'paused' ? 'active' : 'paused')">{{ row.manualStatus === 'paused' ? '恢复' : '停服' }}</button>
    <button v-if="row.manualStatus !== 'sealed'" class="rp-link rp-danger" type="button" :disabled="busy" @click="seal = true">封停</button>
    <button v-else class="rp-link" type="button" :disabled="busy" @click="transition('active')">解封</button>
    <ConfirmDialog :show="seal" title="确认封停租户" :message="'封停 ' + row.name + ' 后，该租户的密钥暂停服务，库存和已售未兑的兑换码将全部作废。解封不会恢复已作废的码。'" confirm-text="确认封停" danger @cancel="seal = false" @confirm="transition('sealed')" />
  </div>
  <p v-if="error" class="rp-error" role="alert">{{ error }}</p>
</template>
<script setup lang="ts">
import { type Summary, type Tenant, type Status, panel } from '@/composables/useResellerMock'
import { ref } from 'vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { useAction } from './useAction'
const props = defineProps<{row:Summary}>()
const emit = defineEmits<{changed:[tenant:Tenant]}>()
const seal = ref(false)
const {busy,error,run}=useAction()
function transition(status:Status) {
  seal.value=false
  void run(async () => { emit('changed',await panel<Tenant>('/admin/status','POST',{tenant:props.row.id,status})) })
}
</script>
<style scoped>
.rp-status-actions { flex-wrap:wrap; }
.rp-status-actions .rp-link { min-width:44px; justify-content:center; }
</style>
