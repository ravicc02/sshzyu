<template>
  <header class="rp-page-head">
    <div><h1>发放兑换码</h1></div>
  </header>
  <section>
    <form class="rp-issue" @submit.prevent="issue">
      <label class="rp-field">发放给<select v-model="recipient" required><option value="">选择代理</option><option v-for="t in agents" :key="t.id" :value="t.id" :disabled="t.status === 'sealed'">{{ t.name }} · {{ t.id }}</option></select></label>
      <label class="rp-field">单张面值<select v-model="face" required><option v-for="value in [1,5,10,50,100]" :key="value" :value="value">{{ money(value) }}</option></select></label>
      <label class="rp-field">数量<input v-model="count" type="number" min="1" max="100" step="1" required /></label>
      <button class="rp-button rp-primary" type="submit" :disabled="!recipient || busy || !Number(face)">生成兑换码</button>
    </form>
    <p v-if="error" class="rp-error mt-3" role="alert">{{ error }}</p>
    <div v-if="issued.length" class="rp-actions mt-3" role="status"><span>已发放 {{ issued.length }} 张，批次 {{ issued[0].batch }}。</span><button class="rp-link" type="button" @click="exportCodes(issued)">导出本批</button></div>
  </section>
  <section class="rp-section">
    <div class="rp-section-head"><h2>各代理库存</h2></div>
    <ResellerTable :rows="summary" :columns="summaryCols" label="各代理库存" empty="暂无代理。">
      <template #actions="{row}"><a class="rp-link" href="#code-register" @click="agent = row.id">查看明细</a></template>
      <template #empty><RouterLink class="rp-link" to="/admin/resellers">开通代理</RouterLink></template>
    </ResellerTable>
  </section>
  <section id="code-register" class="rp-section rp-anchor">
    <div class="rp-section-head"><h2>兑换码明细</h2><button type="button" class="rp-link" v-if="filtered.length" @click="exportCodes(filtered)">导出明细</button></div>
    <div class="rp-row-form rp-filters">
      <label class="rp-field">代理<select v-model="agent"><option value="">全部代理</option><option v-for="t in agents" :key="t.id" :value="t.id">{{ t.name }}</option></select></label>
      <label class="rp-field">面值<select v-model="amount"><option value="">全部面值</option><option v-for="v in faces" :key="v" :value="v">{{ money(v) }}</option></select></label>
      <label class="rp-field">状态<select v-model="state"><option value="">全部状态</option><option v-for="(label,key) in codeLabel" :key="key" :value="key">{{ label }}</option></select></label>
      <label class="rp-field">批次或尾号<input v-model.trim="search" type="search" /></label><button v-if="agent || amount || state || search" class="rp-link" type="button" @click="agent = ''; amount = ''; state = ''; search = ''">清空筛选</button>
    </div>
    <ResellerTable :rows="pageRows" :columns="columns" :row-key="r=>r.id" label="兑换码明细" :empty="busy?'正在读取…':'暂无符合条件的兑换码。请调整筛选或在上方发码。'">
      <template #cell-batch="{row}"><span>{{ row.batch }}</span><span class="rp-hint block">{{ names[row.allocated] }}</span></template>
      <template #cell-customer="{row}"><span>{{ row.customer || '—' }}</span><span v-if="row.used" class="rp-hint block">{{ time(row.used) }}</span></template>
      <template #cell-code="{row}"><code class="rp-mono">{{ row.code }}</code></template>
      <template #actions="{row}"><div v-if="['sold','stock'].includes(row.state)" class="rp-actions rp-code-operations"><button class="rp-link" type="button" @click="ask(row, false)">作废</button><button class="rp-link rp-danger" type="button" @click="ask(row, true)">作废整批</button></div></template>
    </ResellerTable>
    <ListPager v-model="page" :total="filtered.length" />
  </section>
  <ConfirmDialog :show="!!pending" :title="batch ? '确认作废整批未兑码' : '确认作废兑换码'" :message="'将作废 ' + (batch ? pending?.batch + ' 批次内的所有未兑码' : pending?.code) + '，已兑换记录保留。'" danger confirm-text="确认作废" @cancel="pending = undefined" @confirm="voidCodes" />
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { type Code, type Summary, panel } from '@/composables/useReseller'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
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
  return {id:t.id,name:t.name,stock:count('stock'),sold:count('sold'),redeemed:count('redeemed'),void:count('void')}
}))
const summaryCols=[{key:'name',label:'代理'},{key:'stock',label:'未售'},{key:'sold',label:'已售未兑'},{key:'redeemed',label:'已兑'},{key:'void',label:'作废'}]
const columns=[{key:'batch',label:'批次 / 代理'},{key:'code',label:'兑换码尾号'},{key:'face',label:'面值',format:(r:Code)=>money(r.face)},
  {key:'state',label:'状态',format:(r:Code)=>codeLabel[r.state]}, {key:'customer',label:'兑换客户与时间'}]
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

<style scoped>
.rp-issue { display: grid; grid-template-columns: minmax(0,1.7fr) minmax(0,1fr) minmax(0,.7fr) auto; gap: 16px; align-items: end; padding-bottom: 24px; border-bottom: 1px solid var(--rp-line); }
.rp-code-operations { min-width: 116px; }
@media (max-width: 720px) { .rp-issue { grid-template-columns: minmax(0,1fr); } }
</style>
