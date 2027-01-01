<template>
  <div class="space-y-4">
    <div class="card flex flex-wrap items-center justify-between gap-3 px-6 py-4">
      <div class="min-w-0">
        <p class="truncate text-lg font-semibold text-gray-900 dark:text-white">{{ row ? row.brandName : '代理详情' }}</p>
        <p v-if="row" class="text-sm text-gray-500 dark:text-gray-400">租户 {{ row.id }} · {{ row.name }} · {{ row.email }}</p>
      </div>
      <Select v-if="choices.length" v-model="selected" :options="choiceOptions" class="w-56" aria-label="切换代理" @change="switchTenant" />
    </div>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }} <button type="button" class="underline" @click="load">重试</button></p>
    <div v-else-if="!row && busy" class="card p-10 text-center text-sm text-gray-500 dark:text-gray-400">正在读取代理…</div>
    <div v-else-if="!row" class="card p-10 text-center text-sm text-gray-500 dark:text-gray-400">
      暂无代理。<RouterLink class="text-primary-600 hover:underline dark:text-primary-400" to="/admin/resellers">前往代理列表开通</RouterLink>
    </div>
    <template v-if="row">
      <div class="card">
        <div class="flex justify-end px-6 pt-4"><RouterLink class="btn btn-secondary btn-sm" :to="{path:'/admin/resellers/groups',query:{tenant:row?.id}}">分配分组</RouterLink></div>
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">基本信息</h2>
          <AdminStatus :row="row" @changed="setTenant" />
        </div>
        <dl class="grid gap-x-6 gap-y-4 px-6 py-5 md:grid-cols-2 xl:grid-cols-4">
          <div>
            <dt class="text-xs text-gray-500 dark:text-gray-400">主站账号</dt>
            <dd class="mt-1 break-all text-sm text-gray-900 dark:text-white">{{ row.name }}<span class="block text-xs text-gray-500 dark:text-gray-400">{{ row.email }}</span></dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-gray-400">服务状态</dt>
            <dd class="mt-1"><StatusBadge :status="row.status === 'active' ? 'active' : 'error'" :label="statusLabel[row.status]" /></dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-gray-400">开通时间</dt>
            <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ time(row.opened) }}<span class="block text-xs text-gray-500 dark:text-gray-400">{{ row.method }} · 解锁费 {{ money(row.fee) }}</span></dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-gray-400">域名与证书</dt>
            <dd class="mt-1 break-all text-sm text-gray-900 dark:text-white">
              <template v-if="row.domains.length">
                <p v-for="d in row.domains" :key="d.host">{{ d.host }}<span class="block text-xs text-gray-500 dark:text-gray-400">{{ dnsLabel[d.status] }} {{ d.expires ? '· ' + date(d.expires) + ' 到期' : '' }}</span></p>
              </template>
              <template v-else>待绑定</template>
            </dd>
          </div>
        </dl>
      </div>
      <div class="grid gap-4 md:grid-cols-3">
        <StatCard :icon="ChartIcon" :title="'主余额 · 今日零售扣费 ' + money(row.todayDebit)" :value="money(row.balance)" :icon-variant="low(row) ? 'danger' : 'primary'" />
        <StatCard :icon="DollarIcon" :title="'分销余额 · 待提现 ' + money(row.pending)" :value="money(row.distribution)" icon-variant="success" />
        <StatCard :icon="UsersIcon" :title="'客户未消耗预付 · ' + row.customers + ' 位客户'" :value="money(row.prepaid)" icon-variant="warning" />
      </div>
      <div class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">拿货倍率调整</h2>
        </div>
        <RatesEditor :key="row.id" :groups="row.groups" wholesale @changed="updateRates" />
        <div class="border-t border-gray-100 px-6 py-4 dark:border-dark-700">
          <button class="btn btn-primary" :disabled="busy || !valid || !Object.keys(rates).length" type="button" @click="saveRates">保存并通知代理</button>
        </div>
        <div v-if="row.changes.length" class="border-t border-gray-100 dark:border-dark-700">
          <h3 class="px-6 pt-4 font-semibold text-gray-900 dark:text-white">变更记录</h3>
          <ResellerTable label="变更记录" :rows="row.changes" :columns="historyCols" />
        </div>
      </div>
      <InventoryTable :tenant="row" admin />
      <div id="tickets" class="card scroll-mt-6">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">提现工单处理</h2>
        </div>
        <ResellerTable :rows="withdrawals" :columns="withdrawColumns" :row-key="f => f.id" label="提现工单" empty="暂无提现申请。代理提交后可在此处理。">
          <template #cell-status="{ row: f }">
            <StatusBadge :status="f.status === 'pending' ? 'warning' : f.status === 'rejected' ? 'error' : 'active'" :label="states[f.status as keyof typeof states]" />
            <p v-if="f.remark" class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ f.remark }}</p>
          </template>
          <template #actions="{ row: f }"><button v-if="f.status === 'pending'" class="btn btn-secondary btn-sm" type="button" @click="inspect(f)">处理工单</button></template>
        </ResellerTable>
        <BaseDialog :show="!!pending" title="处理提现工单" @close="pending = undefined">
          <form v-if="pending" id="reseller-ticket" class="space-y-4" @submit.prevent="process">
            <p class="break-all text-sm text-gray-700 dark:text-gray-200">{{ money(pending.amount) }} · {{ pending.method }}</p>
            <label class="block">
              <span class="input-label">处理结果</span>
              <Select v-model="decision" :options="decisionOptions" class="w-full" aria-label="处理结果" />
            </label>
            <label class="block">
              <span class="input-label">处理说明</span>
              <textarea v-model.trim="remark" class="input" maxlength="300" rows="3" :required="decision === 'rejected'"></textarea>
            </label>
            <p class="text-xs text-gray-500 dark:text-gray-400">确认后不能撤销。平台不会自动向收款账号付款。</p>
            <p v-if="ticketError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ ticketError }}</p>
          </form>
          <template #footer>
            <div class="flex justify-end gap-3">
              <button class="btn btn-secondary" :disabled="handling" @click="pending = undefined">取消</button>
              <button form="reseller-ticket" class="btn btn-primary" :disabled="handling || !decision">确认处理</button>
            </div>
          </template>
        </BaseDialog>
      </div>
      <CustomerDirectory :key="row.id" :customers="row.clients" :admin-tenant="row.id" @changed="loadTenant" />
      <div class="card">
        <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="font-semibold text-gray-900 dark:text-white">消耗与差价记录</h2>
        </div>
        <SettlementTable :rows="row.usage" />
      </div>
    </template>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { panel, type Summary, type Tenant, type Fund } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import StatCard from '@/components/common/StatCard.vue'
import { ChartIcon, DollarIcon, UsersIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { date, dnsLabel, low, money, rate, statusLabel, time } from './format'
import ResellerTable from './ResellerTable.vue'
import AdminStatus from './AdminStatus.vue'
import RatesEditor from './RatesEditor.vue'
import InventoryTable from './InventoryTable.vue'
import SettlementTable from './SettlementTable.vue'
import CustomerDirectory from './CustomerDirectory.vue'
import { useAction } from './useAction'
const route=useRoute(), router=useRouter(), app=useAppStore()
const {busy,error,run}=useAction()
const {busy:handling,error:ticketError,run:handle}=useAction()
const choices=ref<Summary[]>([]), selected=ref(0), row=ref<Tenant>()
const valid=ref(true),rates=ref<Record<number,number>>({})
const pending=ref<Fund>(),decision=ref(''),remark=ref('')
const states={completed:'已完成',paid:'已付款',rejected:'已驳回',pending:'待处理'}
const withdrawals=computed(()=>row.value?.funds.filter(f=>f.action==='withdraw') || [])
const withdrawColumns=[{key:'id',label:'工单号'},{key:'time',label:'申请时间',format:(f:Fund)=>time(f.time)},{key:'amount',label:'金额',numeric:true,format:(f:Fund)=>money(f.amount)},{key:'method',label:'收款方式'},{key:'status',label:'状态'}]
const historyCols=[{key:'time',label:'变更时间',format:(r:{time:string})=>time(r.time)},{key:'group',label:'分组'},{key:'before',label:'原倍率',numeric:true,format:(r:{before:number})=>rate(r.before)},{key:'after',label:'新倍率',numeric:true,format:(r:{after:number})=>rate(r.after)}]
const choiceOptions=computed(()=>choices.value.map(r=>({value:r.id,label:r.name+' · '+r.id})))
const decisionOptions=[{value:'',label:'请选择'},{value:'paid',label:'已完成线下付款'},{value:'rejected',label:'驳回并退回分销余额'}]
function setTenant(t:Tenant){row.value=t;rates.value={}}
async function loadTenant(){
  row.value=undefined;pending.value=undefined
  if(selected.value) setTenant(await panel<Tenant>('/admin/tenants/'+selected.value))
  if (route.hash==='#tickets') { await nextTick(); document.getElementById('tickets')?.scrollIntoView() }
}
const load=()=>run(async()=>{
  choices.value=await panel<Summary[]>('/admin/tenants')
  selected.value=choices.value.find(t=>t.id===Number(route.query.id))?.id || choices.value[0]?.id || 0
  await loadTenant()
})
function switchTenant(){ void router.replace({query:{id:selected.value}}); void run(loadTenant) }
function updateRates(changed: Record<number,number>,ok:boolean) {rates.value=changed;valid.value=ok}
function saveRates(){void run(async()=>{
  const changed=await panel<Tenant>('/admin/rates','POST',{tenant:selected.value,rates:rates.value})
  setTenant(changed);app.showSuccess('账号倍率已更新并发送公告。')
})}
function inspect(f:Fund){decision.value='';remark.value='';ticketError.value='';pending.value=f}
function process(){if(!pending.value || !decision.value)return; void handle(async()=>{
  const t=await panel<Tenant>('/admin/withdrawals','POST',{tenant:selected.value,id:pending.value?.id,status:decision.value,remark:remark.value})
  setTenant(t);pending.value=undefined;app.showSuccess('提现工单已处理。')
})}
onMounted(load)
</script>
