<template>
  <section>
    <div class="rp-section-head"><div><p class="rp-kicker">RESELLER ACTIVITY</p><h2>分售业务概况</h2><p class="rp-hint">仅统计代理业务。代理和客户为当前存量，金额按筛选时段统计。</p></div><button class="rp-button" type="button" :disabled="!rows.length" @click="download">导出 CSV</button></div>
    <form class="rp-row-form rp-panel rp-soft mb-6" @submit.prevent="load">
      <label class="rp-field">开始日期<input v-model="from" type="date" /></label>
      <label class="rp-field">结束日期<input v-model="to" type="date" :min="from || undefined" /></label>
      <button class="rp-button rp-primary" :disabled="busy" type="submit">应用日期范围</button>
      <button class="rp-button" type="button" @click="from=''; to=''; load()">全部时间</button>
    </form>
    <p v-if="error" class="rp-error" role="alert">{{ error }}</p>
    <dl class="rp-grid rp-band">
      <div class="rp-metric"><dt>代理总数</dt><dd>{{ rows.length }}</dd></div>
      <div class="rp-metric"><dt>活跃租户</dt><dd>{{ rows.filter(r=>r.requests > 0).length }}</dd><p class="rp-hint">时段内有调用记录</p></div>
      <div class="rp-metric"><dt>客户总数</dt><dd>{{ sum(rows,r=>r.customers) }}</dd></div>
    </dl>
    <div class="rp-section rp-split">
      <section class="rp-panel"><div class="rp-section-head"><div><p class="rp-kicker">LEDGERS</p><h3>扣费与分销台账</h3></div></div>
        <dl class="rp-grid" style="--rp-columns:2">
          <div class="rp-metric"><dt>主余额总扣费</dt><dd>{{ money(sum(rows,r=>r.debit),6) }}</dd><p class="rp-hint">只含跑量扣费</p></div>
          <div class="rp-metric"><dt>分销余额总累计</dt><dd>{{ money(sum(rows,r=>r.distributed)) }}</dd><p class="rp-hint">按客户兑换时间归集</p></div>
        </dl>
      </section>
      <section class="rp-panel rp-soft"><div class="rp-section-head"><div><p class="rp-kicker">REDEMPTION</p><h3>兑换码核销</h3></div></div>
        <dl class="rp-facts"><div><dt>发放总面值</dt><dd>{{ money(issued) }}</dd></div><div><dt>已核销面值</dt><dd>{{ money(redeemed) }}</dd></div><div><dt>核销率</dt><dd>{{ issued ? (redeemed/issued*100).toFixed(1)+'%' : '—' }}</dd></div></dl>
        <p class="rp-hint">按期内发码面值计算，截至所选结束日。</p>
      </section>
    </div>
    <section class="rp-section">
      <div class="rp-section-head"><div><p class="rp-kicker">RANKING</p><h3>代理消耗排行</h3></div></div>
      <ResellerTable :rows="ranking" :columns="columns" label="代理消耗排行" :empty="busy?'正在读取…':'暂无代理。'">
        <template #cell-name="{row}"><RouterLink class="rp-link" :to="{path:'/admin/resellers/detail',query:{id:row.id}}">{{ row.name }}</RouterLink></template>
        <template #cell-debit="{row}"><span>{{ money(row.debit,6) }}</span><span v-if="row.debit" class="rp-consumption" :style="{width:Math.max(1,row.debit/rows[0].debit*100)+'%'}"></span></template>
      </ResellerTable>
    </section>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { panel, type Stats } from '@/composables/useResellerMock'
import ResellerTable from './ResellerTable.vue'
import { csv, money, sum } from './format'
import { useAction } from './useAction'
const rows=ref<Stats[]>([]),from=ref(''),to=ref('')
const {busy,error,run}=useAction()
const issued=computed(()=>sum(rows.value,r=>r.issued)),redeemed=computed(()=>sum(rows.value,r=>r.redeemed))
const ranking=computed(()=>rows.value.map((r,i)=>({...r,rank:i+1})))
const columns=[{key:'rank',label:'排名'},{key:'name',label:'代理'},{key:'domain',label:'域名',format:(r:Stats)=>r.domain||'未绑定'},
  {key:'requests',label:'请求数'},{key:'debit',label:'主余额扣费'},{key:'distributed',label:'客户兑换面值',format:(r:Stats)=>money(r.distributed)}]
function load(){ void run(async()=>{rows.value=await panel<Stats[]>('/admin/stats?start='+from.value+'&end='+to.value)}) }
function download(){ csv('分售业务统计',[...columns.map(c=>c.label),'发放面值','已核销面值','客户数'],ranking.value.map(r=>[r.rank,r.name,r.domain,r.requests,r.debit,r.distributed,r.issued,r.redeemed,r.customers])) }
onMounted(load)
</script>
<style scoped>
.rp-consumption { display:block; height:3px; border-radius:2px; background:var(--rp-accent); margin-top:6px; }
</style>
