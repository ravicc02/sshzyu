<template>
  <div class="space-y-4">
    <div class="grid gap-4 md:grid-cols-3">
      <StatCard :icon="TicketIcon" title="库存" :value="codes.filter(c => c.state === 'stock').length" />
      <StatCard :icon="CheckIcon" title="已兑换" :value="codes.filter(c => c.state === 'redeemed').length" icon-variant="success" />
      <StatCard :icon="BanIcon" title="作废" :value="codes.filter(c => c.state === 'void').length" icon-variant="danger" />
    </div>
    <div class="card">
      <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">发放兑换码</h2>
      </div>
      <form class="flex flex-wrap items-end gap-3 px-6 py-4" @submit.prevent="issue">
        <label class="block min-w-52 flex-1">
          <span class="input-label">发放给</span>
          <Select v-model="recipient" :options="recipientOptions" class="w-full" aria-label="发放给" />
        </label>
        <label class="block">
          <span class="input-label">单张面值</span>
          <Select v-model="face" :options="faceOptions" class="w-32" aria-label="单张面值" />
        </label>
        <label class="block">
          <span class="input-label">数量</span>
          <input v-model="count" class="input w-28" type="number" min="1" max="100" step="1" required />
        </label>
        <button class="btn btn-primary" type="submit" :disabled="!recipient || busy || !Number(face)">生成兑换码</button>
      </form>
      <p v-if="error" class="px-6 pb-4 text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
      <div v-if="issued.length" class="flex flex-wrap items-center gap-3 px-6 pb-4 text-sm text-gray-700 dark:text-gray-200" role="status">
        <span>已发放 {{ issued.length }} 张，批次 {{ issued[0].batch }}。</span>
        <button class="btn btn-secondary" type="button" @click="exportCodes(issued)">导出本批</button>
      </div>
    </div>
    <div class="card">
      <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">各代理库存</h2>
      </div>
      <ResellerTable :rows="summary" :columns="summaryCols" label="各代理库存" empty="暂无代理。">
        <template #actions="{ row }"><a class="btn btn-secondary btn-sm" href="#code-register" @click="agent = row.id">查看明细</a></template>
        <template #empty><RouterLink class="btn btn-secondary" to="/admin/resellers">开通代理</RouterLink></template>
      </ResellerTable>
    </div>
    <div id="code-register" class="card scroll-mt-6">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
        <h2 class="font-semibold text-gray-900 dark:text-white">兑换码明细</h2>
        <button type="button" class="btn btn-secondary" v-if="filtered.length" @click="exportCodes(filtered)">导出明细</button>
      </div>
      <div class="flex flex-wrap items-center gap-3 px-6 py-4">
        <Select v-model="agent" :options="agentOptions" class="w-44" aria-label="代理" />
        <Select v-model="amount" :options="amountOptions" class="w-36" aria-label="面值" />
        <Select v-model="state" :options="stateOptions" class="w-36" aria-label="状态" />
        <div class="w-full sm:w-64"><SearchInput v-model="search" placeholder="批次或尾号" /></div>
        <button v-if="agent || amount || state || search" class="btn btn-secondary" type="button" @click="agent = ''; amount = ''; state = ''; search = ''">清空筛选</button>
      </div>
      <ResellerTable :rows="pageRows" :columns="columns" :row-key="r => r.id" label="兑换码明细" :empty="busy ? '正在读取…' : '暂无符合条件的兑换码。请调整筛选或在上方发码。'">
        <template #cell-batch="{ row }">
          <p class="text-gray-900 dark:text-white">{{ row.batch }}</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ names[row.allocated] }}</p>
        </template>
        <template #cell-customer="{ row }">
          <p>{{ row.customer || '—' }}</p>
          <p v-if="row.used" class="text-xs text-gray-500 dark:text-gray-400">{{ time(row.used) }}</p>
        </template>
        <template #cell-code="{ row }"><code class="font-mono text-xs">{{ row.code }}</code></template>
        <template #cell-state="{ row }">
          <StatusBadge :status="row.state === 'stock' ? 'active' : row.state === 'redeemed' ? 'inactive' : 'error'" :label="codeLabel[row.state as Code['state']]" />
        </template>
        <template #actions="{ row }">
          <div v-if="row.state === 'stock'" class="flex gap-2">
            <button class="btn btn-secondary btn-sm" type="button" @click="ask(row, false)">作废</button>
            <button class="btn btn-secondary btn-sm text-red-600 dark:text-red-400" type="button" @click="ask(row, true)">作废整批</button>
          </div>
        </template>
      </ResellerTable>
      <div class="px-6 py-4"><ListPager v-model="page" :total="filtered.length" /></div>
    </div>
    <ConfirmDialog :show="!!pending" :title="batch ? '确认作废整批库存码' : '确认作废兑换码'" :message="'将作废 ' + (batch ? pending?.batch + ' 批次内的所有库存码' : pending?.code) + '，已兑换记录保留。'" danger confirm-text="确认作废" @cancel="pending = undefined" @confirm="voidCodes" />
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { type Code, type Summary, panel } from '@/composables/useReseller'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import StatCard from '@/components/common/StatCard.vue'
import { BanIcon, CheckIcon, TicketIcon } from './icons'
import StatusBadge from '@/components/common/StatusBadge.vue'
import ResellerTable from './ResellerTable.vue'
import ListPager, {pageSize} from './ListPager.vue'
import { codeLabel, exportCodes, money, time } from './format'
import { useAction } from './useAction'
const {busy,error,run}=useAction()
const agents=ref<Summary[]>([]), codes=ref<Code[]>([]), issued=ref<Code[]>([])
const initial=Number(useRoute().query.id) || ''
const page=ref(1)
const recipient=ref<number|''>(initial), face=ref<number>(10),count=ref(1)
const agent=ref<number|''>(initial), amount=ref<number|string>(''), state=ref(''), search=ref('')
const pending=ref<Code>(), batch=ref(false)
const names=computed(()=>Object.fromEntries(agents.value.map(t=>[t.id,t.name])))
const faces=computed(()=>[...new Set(codes.value.map(c=>c.face))].sort((a,b)=>a-b))
const filtered=computed(()=>codes.value.filter(c=>(!agent.value||c.allocated===agent.value)&&(!amount.value||c.face===amount.value)&&(!state.value||c.state===state.value)&&(c.batch+c.code).includes(search.value.toUpperCase())))
const pageRows=computed(()=>filtered.value.slice((page.value-1)*pageSize,page.value*pageSize))
watch([agent,amount,state,search],()=>{page.value=1})
const summary=computed(()=>agents.value.map(t=>{
  const items=codes.value.filter(c=>c.allocated===t.id)
  const count=(s:Code['state'])=>items.filter(c=>c.state===s).length
  return {id:t.id,name:t.name,stock:count('stock'),redeemed:count('redeemed'),void:count('void')}
}))
const summaryCols=[{key:'name',label:'代理'},{key:'stock',label:'库存',numeric:true},{key:'redeemed',label:'已兑换',numeric:true},{key:'void',label:'作废',numeric:true}]
const recipientOptions=computed(()=>[{value:'',label:'选择代理'},...agents.value.map(t=>({value:t.id,label:t.name+' · '+t.id,disabled:t.status==='sealed'}))])
const faceOptions=[1,5,10,50,100].map(value=>({value,label:money(value)}))
const agentOptions=computed(()=>[{value:'',label:'全部代理'},...agents.value.map(t=>({value:t.id,label:t.name}))])
const amountOptions=computed(()=>[{value:'',label:'全部面值'},...faces.value.map(v=>({value:v,label:money(v)}))])
const stateOptions=[{value:'',label:'全部状态'},...Object.entries(codeLabel).map(([value,label])=>({value,label}))]
const columns=[{key:'batch',label:'批次 / 代理'},{key:'code',label:'兑换码尾号'},{key:'face',label:'面值',format:(r:Code)=>money(r.face)},
  {key:'state',label:'状态'}, {key:'customer',label:'兑换客户与时间'}]
async function load(){
  const [list,items]=await Promise.all([panel<Summary[]>('/admin/tenants'),panel<Code[]>('/admin/codes')])
  agents.value=list; codes.value=items
}
onMounted(()=>run(load))
function issue(){ void run(async()=>{
  issued.value=await panel<Code[]>('/admin/codes','POST',{tenant:recipient.value,face:face.value,count:count.value})
  agent.value=recipient.value; amount.value=''; state.value=''
  await load()
}) }
function ask(c:Code,all:boolean){pending.value=c;batch.value=all}
function voidCodes(){void run(async()=>{
  const c=pending.value
  pending.value=undefined
  if(!c)return
  await panel('/admin/codes/void','POST',batch.value?{tenant:c.allocated,batch:c.batch}:{tenant:c.allocated,id:c.id})
  issued.value=[]; await load()
})}
</script>

