<template>
  <section class="rp-section">
    <div class="rp-section-head"><h2>客户（{{ customers.length }}）</h2>
      <label v-if="customers.length" class="rp-field"><span class="sr-only">查找客户</span><input v-model.trim="search" type="search" placeholder="姓名或邮箱" /></label>
    </div>
    <ResellerTable :rows="filtered" :columns="columns" :row-key="r => r.id" label="客户列表" :empty="search ? '没有匹配的客户，请更换关键词。' : '暂无客户。请将已绑定的子站地址发给客户注册。'">
      <template #cell-email="{row}"><strong>{{ row.name || row.email }}</strong><span v-if="row.name" class="rp-hint block">{{ row.email }}</span></template>
      <template #actions="{row}"><button type="button" class="rp-link" :disabled="busy" @click="inspect(row)">查看资料</button></template>
    </ResellerTable>
    <p v-if="error" role="alert" class="rp-error">{{ error }}</p>
    <BaseDialog :show="!!selected" title="客户资料" width="wide" @close="selected = undefined">
      <div v-if="selected && details" class="rp-dialog rp-flow">
        <h3 class="rp-wrap">{{ selected.name || selected.email }}</h3>
        <dl class="rp-facts rp-pairs">
          <div v-for="item in fields" :key="item[0]"><dt>{{ item[0] }}</dt><dd>{{ item[1] }}</dd></div>
        </dl>
        <h3>API 密钥</h3>
        <ResellerTable :rows="details.keys" :columns="keys" label="客户密钥" empty="该客户尚未创建密钥。" />
        <h3>请求明细</h3>
        <ResellerTable :rows="details.usage" :columns="usage" label="客户用量" empty="该客户尚未发起调用。" />
      </div>
    </BaseDialog>
  </section>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { panel, type Customer } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ResellerTable from './ResellerTable.vue'
import { money, time } from './format'
import { useAction } from './useAction'
const props = defineProps<{ customers: Customer[]; adminTenant?: number }>()
type Key = { id: number; name: string; status: string; group_id: number; created_at: string; last_used_at: string }
type Usage = { time: string; model: string; input_tokens: number; output_tokens: number; actual_cost: number; ip_address: string }
interface Details { keys: Key[]; usage: Usage[]; user: { frozen_balance: number } }
const selected = ref<Customer>(), search = ref(''), details = ref<Details>()
const { busy, error, run } = useAction()
const filtered = computed(() => props.customers.filter(c => (c.email + ' ' + c.name).toLowerCase().includes(search.value.toLowerCase())))
const columns = [
  { key: 'email', label: '账号' }, { key: 'joined', label: '注册时间', format: (c: Customer) => time(c.joined) },
  { key: 'balance', label: '余额', numeric: true, format: (c: Customer) => money(c.balance) },
  { key: 'requests', label: '调用次数', numeric: true }, { key: 'spent', label: '累计消耗', numeric: true, format: (c: Customer) => money(c.spent) }
]
const keys = [{ key:'name',label:'名称' },{key:'group_id',label:'分组 ID'},{key:'status',label:'状态',format:(k:Key)=>k.status==='active'?'正常':'已停用'}, {key:'created_at',label:'创建时间',format:(k:Key)=>time(k.created_at)}, {key:'last_used_at',label:'最后使用',format:(k:Key)=>time(k.last_used_at)}]
const usage = [{key:'time',label:'时间',format:(r:Usage)=>time(r.time)},{key:'model',label:'模型'},{key:'input_tokens',label:'输入',numeric:true},{key:'output_tokens',label:'输出',numeric:true},{key:'actual_cost',label:'扣费',numeric:true,format:(r:Usage)=>money(r.actual_cost)}, {key:'ip_address',label:'请求 IP'}]
const fields = computed(() => {
  const c = selected.value
  if (!c) return []
  return [['用户 ID', String(c.id)], ['邮箱', c.email], ['账号状态', c.status === 'active' ? '正常' : '已停用'], ['注册来源', c.signupSource],
    ['注册时间', time(c.joined)], ['最近登录', time(c.lastLogin || '')], ['最近活跃', time(c.lastActive || '')], ['两步验证', c.totp ? '已开启' : '未开启'],
    ['当前余额', money(c.balance)], ['累计充值', money(c.recharged)], ['冻结余额', money(details.value?.user.frozen_balance ?? 0)], ['并发上限', String(c.concurrency)], ['RPM 上限', c.rpm ? String(c.rpm) : '不限'], ['备注', c.notes || '—']]
})
function inspect(c: Customer) {
  void run(async () => {
    const prefix = props.adminTenant ? '/admin/tenants/' + props.adminTenant : ''
    details.value = await panel<Details>(prefix + '/customers/' + c.id)
    selected.value = c
  })
}
</script>
