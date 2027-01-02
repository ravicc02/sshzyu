<template>
  <section class="catalog space-y-3 text-sm" :aria-label="global ? '全局目录' : admin ? '按代理分配' : '分组与定价'">
    <div v-if="admin && !global && data.mode" class="flex flex-wrap items-center gap-3">
      <strong class="font-medium">分配方式</strong>
      <label v-for="(text,key) in modeNames" :key="key" class="inline-flex items-center gap-1.5">
        <input name="allocation" type="radio" :checked="(mode || data.mode) === key" :disabled="saving" @change="setMode(key)" />{{ text }}
      </label>
      <span class="muted">{{ (mode || data.mode) === 'selected' ? '保留现有授权，新增组不会自动加入。' : '自动继承有权使用的全局组，排除项除外。' }}</span>
    </div>
    <div class="card overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-gray-100 px-4 dark:border-dark-700 sm:px-5">
        <div class="flex max-w-full gap-4 overflow-x-auto" role="group" aria-label="状态筛选">
          <button v-for="key in statuses" :key="key" type="button" class="status-tab" :aria-pressed="filter.status === key" @click="filter.status=key">
            {{ statusNames[key] || '全部' }} <span class="ml-1 tabular-nums">{{ data.counts[key || 'all_rows'] ?? (loading ? '…' : 0) }}</span>
          </button>
        </div>
        <div class="flex gap-3 pb-2 xl:py-2">
          <button v-if="!admin" class="text-link" :aria-pressed="customer" @click="viewCustomer">{{ customer ? '返回编辑' : '客户视角预览' }}</button>
          <button class="text-link" :disabled="saving" @click="showHistory()">变更记录</button>
          <button class="text-link" :disabled="loading || saving" @click="load">刷新</button>
        </div>
      </div>
      <div class="space-y-3 p-4 sm:p-5">
        <div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="供应商筛选">
          <span class="muted mr-1">供应商</span>
          <button v-for="brand in ['',...providers]" :key="brand" type="button" class="pill" :aria-pressed="filter.provider===brand" @click="filter.provider=brand">{{ brand || '全部' }}</button>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="能力筛选">
            <span class="muted mr-1">类型</span>
            <button v-for="(name,id) in allTypes" :key="id" type="button" class="pill" :aria-pressed="filter.capability===id" @click="filter.capability=String(id)">{{ name }}</button>
          </div>
          <div class="flex min-w-0 grow flex-wrap items-center gap-2 sm:justify-end">
            <select v-model="filter.unit" class="input !w-auto max-w-full" aria-label="计价单位">
              <option value="">全部单位</option><option v-for="u in units" :key="u" :value="u">{{ unitNames[u] }}</option>
            </select>
            <input v-model="filter.search" class="input min-w-0 flex-1 sm:max-w-60" type="search" placeholder="搜索分组或模型" aria-label="搜索分组或模型" />
            <button v-if="hasFilter" class="text-link" @click="reset">清空</button>
          </div>
        </div>
      </div>
      <div v-if="customer" class="notice-line">客户视角只显示当前已上架分组的普通售价。展开查看各个规格，不含草稿和客户专属价。</div>
      <div v-else-if="selected.size" class="notice-line flex flex-wrap items-center gap-3">
        <span>已选 {{ selected.size }} 组（含跨页）</span>
        <button class="text-link" :disabled="saving" @click="editRows([...selected.values()])">{{ admin ? '批量调整分发' : '批量定价' }}</button>
        <template v-if="!admin"><button class="text-link" @click="listRows([...selected.values()],true)">整组上架</button><button class="text-link" @click="listRows([...selected.values()],false)">整组下架</button></template>
        <button class="text-link ml-auto" @click="clearSelection">取消选择</button>
      </div>
      <p v-if="error" class="p-8 text-center text-red-600 dark:text-red-400" role="alert">{{ error }} <button class="underline" @click="load">重新读取</button></p>
      <div v-else-if="loading" class="p-10 text-center text-gray-500 dark:text-gray-400" role="status">正在读取分组及价卡…</div>
      <div v-else-if="!rows.length" class="p-10 text-center text-gray-500 dark:text-gray-400" role="status">
        <p>{{ hasFilter ? '没有符合条件的分组。' : customer ? '当前页没有已上架的分组。' : admin ? '暂无启用的标准分组。' : '还没有获授权的分组，请联系平台管理员。' }}</p>
        <button v-if="hasFilter" class="text-link mt-2" @click="reset">清空筛选</button>
      </div>
      <div v-else class="catalog-list" :class="{owner:!admin, customer}" role="table" :aria-label="admin?'分组分发目录':'分组定价目录'">
        <div role="row" class="catalog-row catalog-head">
          <div v-if="!customer" role="columnheader"><input type="checkbox" aria-label="全选本页" :checked="checked" :indeterminate="partial" @change="togglePage" /><span class="ml-2 lg:hidden">全选本页</span></div>
          <div role="columnheader">分组 / 可售模型</div><div role="columnheader">计价单位</div>
          <div v-if="!customer" role="columnheader">{{ global ? '默认拿货' : '拿货' }}</div>
          <div v-if="admin" role="columnheader">{{ global ? '分发范围' : '授权来源' }}</div>
          <div v-if="!admin && !customer" role="columnheader">加价方式</div>
          <div role="columnheader">{{ global ? '授权 / 上架' : admin ? '上架状态' : '售价' }}</div>
          <div v-if="!admin && !customer" role="columnheader">加价率</div>
          <div v-if="!admin && !customer" role="columnheader">状态</div>
          <div role="columnheader" class="text-right">{{ admin ? '操作' : customer ? '明细' : '整组上架' }}</div>
        </div>
        <div v-for="row in rows" :key="row.id" role="rowgroup" class="group-wrap">
          <div role="row" class="catalog-row" :class="{'has-draft': !customer && drafts.has(row.id)}">
            <div v-if="!customer" role="cell" class="pick"><input type="checkbox" :aria-label="'选择 '+row.name" :checked="selected.has(row.id)" @change="toggle(row)" /></div>
            <div role="cell" class="group-name min-w-0">
              <button class="flex max-w-full items-start gap-1.5 text-left font-medium" :aria-expanded="expanded === row.id" :aria-label="'查看 '+row.name+' 明细'" @click="expand(row)">
                <svg class="mt-1 h-3.5 w-3.5 shrink-0 transition-transform" :class="{'rotate-90':expanded===row.id}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="m5 3 5 5-5 5"/></svg>
                <span class="break-all hover:text-primary-600 dark:hover:text-primary-400">{{ row.name }}</span>
              </button>
              <p class="muted ml-5 mt-1 break-words">{{ row.models }} 个模型 · {{ row.providers.join(' / ') }} <span v-if="row.exclusive">· 专属</span></p>
              <p class="muted ml-5 mt-0.5">{{ row.capabilities.map(c => capabilities[c] || c).join(' / ') }}<span v-if="!customer"> · {{ row.platform }} · #{{ row.id }}</span></p>
              <p v-if="row.issue && !customer" class="ml-5 mt-1 text-xs text-amber-700 dark:text-amber-400">{{ row.issue }}</p>
            </div>
            <div role="cell" data-title="计价单位">
              <span v-if="!row.units.length" class="muted">待核对</span>
              <p v-else>{{ row.units.length>1 ? '多种计费' : unitNames[row.units[0]] }}</p>
              <p v-if="row.units.length>1" class="muted mt-1">{{ row.units.map(u => unitNames[u]).join(' / ') }}</p>
            </div>
            <div v-if="!customer" role="cell" data-title="拿货" class="tabular-nums">
              <span v-if="admin || tokenOnly(row)">{{ trimPrice(row.take) }}×</span>
              <button v-else class="text-link" @click="expand(row)">按规格查看</button>
              <p class="muted mt-1">{{ sources[row.takeSource] || row.takeSource }}</p>
            </div>
            <div v-if="admin" role="cell" :data-title="global ? '分发范围' : '授权来源'">
              <span class="dot" :class="(global ? row.scope!=='off' : row.authorized) ? 'on' : ''"></span>{{ global ? scopeNames[row.scope!] : accessText(row) }}
              <p v-if="global && row.scope==='selected'" class="muted mt-1">{{ row.nominees?.length || 0 }} 位指定代理</p>
              <p v-else-if="!global" class="muted mt-1">{{ scopeNames[row.scope!] }}</p>
            </div>
            <div v-else-if="!customer" role="cell" data-title="加价方式">
              <button class="text-link text-left" @click="editRows([row])">{{ tokenOnly(row) ? ruleText(tokenRule(row)) : '分项定价' }}</button>
            </div>
            <div v-if="admin" role="cell" :data-title="global ? '授权 / 上架' : '上架状态'">
              <span v-if="global" class="tabular-nums">{{ row.granted ?? 0 }} <span class="muted">/</span> {{ row.published ?? 0 }}</span>
              <span v-else>{{ row.authorized ? statusNames[row.status] : '未授权' }}</span>
            </div>
            <template v-else>
              <div role="cell" data-title="售价" class="tabular-nums">
                <span v-if="tokenOnly(row) && !hasFineTuning(row)">{{ amount(tokenPrice(row)?.price,'token') }}</span>
                <button v-else class="text-link" @click="expand(row)">查看明细</button>
              </div>
              <div v-if="!customer" role="cell" data-title="加价率">{{ tokenOnly(row) && !hasFineTuning(row) ? tokenPrice(row)?.markup || '—' : '分项' }}</div>
              <div v-if="!customer" role="cell" data-title="状态">{{ statusNames[row.status] }}</div>
            </template>
            <div role="cell" class="actions flex flex-wrap items-center justify-end gap-2">
              <button v-if="admin" class="text-link" @click="editRows([row])">{{ global ? '调整分发' : '调整授权' }}</button>
              <button v-else-if="!customer" type="button" role="switch" class="listing-switch" :aria-label="row.name+' 整组上架'" :aria-checked="listing(row)" @click="listRows([row],!listing(row))"><span /></button>
              <button type="button" class="small-btn" :aria-expanded="expanded===row.id" @click="expand(row)">{{ expanded === row.id ? '收起' : '明细' }}</button>
            </div>
          </div>
          <div v-if="expanded === row.id" class="detail-pane">
            <p v-if="loadingDetail" role="status">正在读取模型与规格…</p>
            <p v-else-if="detailError" class="text-red-600 dark:text-red-400" role="alert">{{ detailError }} <button class="underline" @click="expand(row,true)">重试</button></p>
            <CatalogItems v-else-if="details" :row="details" :url="url" :draft="customer ? undefined : drafts.get(row.id)" :admin="admin" :customer="customer" :unit="filter.unit" :capability="filter.capability" @edit="item => editRows([row],item)" />
          </div>
        </div>
      </div>
      <ListPager v-model="page" :total="data.total" />
    </div>
    <div v-if="count && !customer" class="card sticky bottom-3 z-10 space-y-3 p-4 shadow-lg">
      <div class="flex flex-wrap items-center gap-3">
        <strong class="font-medium">{{ count }} 项待保存</strong>
        <input v-if="admin" v-model.trim="reason" class="input min-w-0 flex-1 basis-48" aria-label="操作原因" placeholder="请填写操作原因" maxlength="300" @input="invalidate" />
        <button class="text-link ml-auto" :disabled="saving" @click="undo()">全部撤销</button>
        <button class="btn btn-primary" :disabled="saving" @click="preview()">预览变更</button>
      </div>
      <p v-if="mode" class="text-xs">分配方式改为{{ modeNames[mode] }} <button class="text-link" @click="setMode(data.mode!)">撤销</button></p>
      <ul class="max-h-32 space-y-2 overflow-auto">
        <li v-for="[id,edit] in drafts" :key="id" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
          <span class="break-all font-medium">{{ originals.get(id)?.name }}</span><span class="muted break-all">{{ describe(edit) }}</span>
          <button class="text-link ml-auto" :disabled="saving" @click="undo(id)">撤销</button>
          <button v-if="drafts.size>1 && !mode" class="text-link" :disabled="saving" @click="preview([id])">仅预览此组</button>
        </li>
      </ul>
      <div v-if="offIds.length" class="flex flex-wrap items-center gap-3 text-xs">
        <span>下架时保留现有价格，未保存的调价仍在草稿中。</span>
        <button class="text-link" :disabled="saving" @click="preview(offIds,true)">仅预览下架</button>
      </div>
      <p v-if="conflict" class="text-amber-700 dark:text-amber-400" role="alert">价格或授权已变化。<button class="text-link" :disabled="saving" @click="rebase">保留草稿，重新读取</button></p>
      <p v-if="actionError && !review" role="alert" class="text-red-600 dark:text-red-400">{{ actionError }}</p>
    </div>
    <p v-else-if="actionError" role="alert" class="text-red-600 dark:text-red-400">{{ actionError }}</p>
    <DistributionDialog v-if="admin && editing.length" :rows="editing" :global="global" :mode="mode || data.mode" :tenants="tenants || []" :draft="editing.length===1 ? drafts.get(editing[0].id) : undefined" @apply="applyDistribution" @close="editing=[]" />
    <PriceRuleDialog v-if="!admin && editing.length" :rows="editing" :item="editingItem" :drafts="drafts" :filter-unit="filter.unit" @apply="applyRules" @close="editing=[]" />
    <BaseDialog :show="!!listingChange" :title="listingChange?.value ? '确认整组上架' : '确认整组下架'" @close="listingChange=undefined">
      <div v-if="listingChange" class="space-y-4 text-sm">
        <p class="break-all">{{ listingChange.rows.map(r => r.name).join('、') }}</p>
        <p>本次操作涵盖上述分组的全部模型、计价单位和规格，包括筛选范围以外的明细。</p>
        <label v-if="listingChange.value" class="flex items-start gap-2"><input v-model="zero" type="checkbox" class="mt-1" />我同意按拿货价上架零差价的项目。存在零差价时须勾选。</label>
        <p v-else>下架后立即停止新请求。保留 Key、已保存价格和历史交易，已受理任务按原报价结算。</p>
      </div>
      <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" @click="listingChange=undefined">取消</button><button class="btn btn-primary" @click="stageListing">加入草稿</button></div></template>
    </BaseDialog>
    <BaseDialog :show="!!review" title="确认变更范围" width="wide" @close="!saving && invalidate()">
      <div v-if="review && reviewed" class="space-y-4 text-sm">
        <p v-if="reviewed.mode">分配方式 · {{ modeNames[reviewed.mode] }}</p>
        <p class="break-all">{{ reviewed.reason }}</p>
        <div class="grid grid-cols-2 gap-3 rounded-xl bg-gray-50 p-4 dark:bg-dark-800 sm:grid-cols-4">
          <div v-for="(label,field) in impactLabels" :key="field"><p class="text-xs text-gray-500 dark:text-gray-400">{{ label }}</p><strong class="mt-1 block text-lg tabular-nums">{{ review[field] ?? '暂不可用' }}</strong></div>
        </div>
        <p v-if="review.withdrawn || reviewed.edits.some(e => e.listing===false)" class="text-amber-700 dark:text-amber-400">撤回或下架会停止新请求。重新授权后，代理须重新上架。</p>
        <ul class="space-y-2"><li v-for="e in reviewed.edits" :key="e.group" class="break-all"><strong>{{ originals.get(e.group)?.name }}</strong> · {{ describe(e) }}</li></ul>
        <div class="max-h-72 divide-y divide-gray-100 overflow-auto dark:divide-dark-700">
          <div v-for="change in review.changes" :key="change.tenant+'-'+change.group" class="space-y-1 py-3">
            <p class="break-all font-medium">{{ admin ? shopName(change.tenant)+' · ' : '' }}{{ change.name }}</p>
            <p>{{ stateText(change.before) }} → {{ stateText(change.after) }}</p>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ change.keys }} 把 Key · {{ change.customers }} 项客户专属价 · {{ change.tasks }} 个在途任务 · {{ change.paused }} 项需处理</p>
          </div>
        </div>
        <p v-if="actionError" role="alert" class="text-red-600 dark:text-red-400">{{ actionError }}</p>
      </div>
      <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" :disabled="saving" @click="invalidate">返回修改</button><button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '正在保存…' : '确认保存' }}</button></div></template>
    </BaseDialog>
    <BaseDialog :show="!!history" title="变更记录" width="wide" @close="history=undefined">
      <div v-if="!history?.length" class="py-8 text-center text-sm text-gray-500 dark:text-gray-400">本页暂无变更记录。</div>
      <div v-for="record in history" :key="record.id" class="border-b border-gray-100 py-3 text-sm dark:border-dark-700">
        <p class="break-all font-medium">{{ actionNames[record.action] || record.action }} · {{ record.group || '分配方式' }} {{ admin && record.tenant ? ' · '+shopName(record.tenant) : '' }}</p>
        <p class="my-1 break-all">{{ logText(record.before) }} → {{ logText(record.after) }}</p>
        <p class="break-all text-xs text-gray-500 dark:text-gray-400">{{ time(record.time) }} · 操作人 #{{ record.actor }} · {{ record.reason }}</p>
      </div>
      <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" :disabled="saving || historyPage<=1" @click="showHistory(historyPage-1)">上一页</button><button class="btn btn-secondary" :disabled="saving || history?.length!==30" @click="showHistory(historyPage+1)">下一页</button></div></template>
    </BaseDialog>
    <TotpStepUpDialog v-if="admin" :controller="stepUp" />
  </section>
</template>
<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import ListPager from './ListPager.vue'
import CatalogItems from './CatalogItems.vue'
import DistributionDialog from './DistributionDialog.vue'
import PriceRuleDialog from './PriceRuleDialog.vue'
import { useCatalog } from './useCatalog'
import { time } from './format'
import { accessNames, accessText, amount, capabilities, effectiveRule, modeNames, project, ruleText, scopeNames, sources, statusNames, trimPrice, unitNames, units } from './catalog'
import type { Allocation, CatalogProps, CatalogRow, Edit, GroupState, Item, Rule } from './catalog'

const props = defineProps<CatalogProps>()
const {global,url,page,data,loading,error,load,reset,providers,filter,expanded,details,expand,detailError,loadingDetail,
  selected,checked,partial,toggle,togglePage,clearSelection,mode,setMode,reason,drafts,originals,stage,stageRule,count,
  conflict,rebase,undo,preview,review,reviewed,save,saving,invalidate,actionError,history,historyPage,showHistory,stepUp} = useCatalog(props)
const customer = ref(false), zero = ref(false)
const rows = computed(() => customer.value ? data.value.rows.filter(row => row.listed) : data.value.rows)
const editing = shallowRef<CatalogRow[]>([]), editingItem = shallowRef<Item>()
const listingChange = shallowRef<{ rows: CatalogRow[]; value: boolean }>()
const hasFilter = computed(() => Object.values(filter).some(Boolean))
const allTypes: Record<string,string> = { '':'全部', ...capabilities }
const statuses = computed(() => global ? ['','all','selected','off'] : customer.value ? ['listed'] : ['', 'listed','pending','unlisted','issue', ...(props.admin ? ['denied'] : [])])
const actionNames: Record<string,string> = { catalog:'全局供货', distribution:'分组分发', grant:'追加授权', withdraw:'撤回', pricing:'调整价格', list:'上架', unlist:'下架', mode:'分配方式', take:'拿货价',legacy_retail:'兼容零售价' }
const impactLabels = { added:'新增授权', withdrawn:'撤回授权', listed:'原已上架', keys:'关联 Key', prices:'原价格规则', customers:'客户专属价',tasks:'在途任务',paused:'需处理报价' } as const
const offIds = computed(() => [...drafts.values()].filter(e => e.listing===false).map(e => e.group))
const shopName = (id:number) => props.tenants?.find(s => s.id === id)?.brandName || '代理 #'+id
const listing = (r:CatalogRow) => drafts.get(r.id)?.listing ?? r.listed
const tokenOnly = (r:CatalogRow) => r.units.length===1 && r.units[0]==='token'
const tokenRule = (r:CatalogRow) => effectiveRule(r,customer.value ? undefined : drafts.get(r.id)?.rules,'token')
const tokenPrice = (r:CatalogRow) => project(r.take, tokenRule(r))
const hasFineTuning = (r:CatalogRow) => r.rules.some(x => !!x.model) || (!customer.value && drafts.get(r.id)?.rules?.some(x => !!x.model))
function viewCustomer() {
  customer.value=!customer.value
  filter.status = customer.value ? 'listed' : ''
  clearSelection()
}
function editRows(groupRows: CatalogRow[], item?: Item) {
  editing.value = groupRows
  editingItem.value = item
}
function applyDistribution(patch: Partial<Edit>) {
  for (const row of editing.value) {
    const merged = {...patch}
    if (patch.scope || patch.append || patch.access) {
      if (!patch.scope) merged.scope=undefined
      if (!patch.nominees) merged.nominees=undefined
      if (!patch.append) merged.append=undefined
      if (patch.siteOnly == null) merged.siteOnly=undefined
    }
    stage(row,merged)
  }
  editing.value=[]
}
function applyRules(changes: {row: CatalogRow; rule: Rule}[]) {
  for (const change of changes) stageRule(change.row,change.rule)
  editing.value=[]
}
function listRows(list: CatalogRow[], value: boolean) {
  const changes = list.filter(r => listing(r) !== value)
  if (!changes.length) { actionError.value='所选分组均已处于目标状态。'; return }
  zero.value=false
  listingChange.value={rows:changes,value}
}
function stageListing() {
  if (!listingChange.value) return
  const { rows: list, value } = listingChange.value
  for (const row of list) stage(row,{listing:value,confirmZero:value && zero.value})
  listingChange.value=undefined
}
function stateText(s: Partial<GroupState>) {
  const label = s.authorized === false ? '未授权' : s.listed ? '已上架' : '未上架'
  return [label,s.take != null ? '拿货 '+trimPrice(s.take)+'×' : '',s.retail != null ? '默认 '+trimPrice(s.retail)+'×' : ''].filter(Boolean).join(' · ')
}
function logText(s: Partial<GroupState> | string) {
  if (typeof s === 'string') return modeNames[s as Allocation] || s
  if (!s) return '—'
  if (s.authorized == null) return describe(s as Edit) || '保留原配置'
  return [stateText(s),...(s.rules || []).map(r => [r.model,r.spec,ruleText(r)].filter(Boolean).join(' '))].join(' · ')
}
function describe(e: Edit) {
  const notes:string[]=[]
  if (e.scope) notes.push(scopeNames[e.scope])
  if (e.nominees) notes.push('指定 '+e.nominees.map(shopName).join('、'))
  if (e.append) notes.push('追加给 '+e.append.map(shopName).join('、'))
  if (e.access) notes.push(accessNames[e.access])
  if (e.siteOnly) notes.push('仅子站特批')
  if (e.take != null) notes.push(e.take === '' ? '恢复默认拿货' : '拿货 '+e.take+'×')
  if (e.providers) notes.push('供应商 '+(e.providers.join('、') || '自动'))
  if (e.capabilities) notes.push('类型 '+(e.capabilities.map(c => capabilities[c]).join('、') || '自动'))
  if (e.listing != null) notes.push(e.listing ? '整组上架' : '整组下架')
  for (const r of e.rules || []) notes.push([r.model,r.spec,unitNames[r.unit],ruleText(r)].filter(Boolean).join(' '))
  return notes.join(' · ')
}
</script>
<style scoped>
.catalog { color: var(--workspace-ink); container-type: inline-size; }
.catalog button:focus-visible, .catalog input:focus-visible, .catalog select:focus-visible { outline: 2px solid var(--workspace-accent); outline-offset: 2px; }
.catalog input[type=checkbox], .catalog input[type=radio] { width: 16px; height: 16px; accent-color: var(--workspace-accent); cursor: pointer; }
.muted { @apply text-xs leading-5 text-gray-500 dark:text-gray-400; }
.status-tab { padding: 15px 0 13px; white-space: nowrap; border-bottom: 2px solid transparent; color: var(--workspace-muted); }
.status-tab[aria-pressed=true] { color: var(--workspace-accent); border-color: currentColor; font-weight: 600; }
.pill { @apply rounded-lg px-3 py-1.5 text-sm; }
.pill:hover, .small-btn:hover { background: var(--workspace-soft); }
.pill[aria-pressed=true], .has-draft, .notice-line { background: var(--workspace-selected); }
.pill[aria-pressed=true] { color: var(--workspace-accent); font-weight: 600; }
.text-link { color: var(--workspace-accent); font-size: 13px; }
.text-link:hover { text-decoration: underline; }
.small-btn { border: 1px solid var(--workspace-divider); border-radius: 8px; padding: 5px 9px; font-size: 12px; }
.notice-line { padding: 12px 20px; font-size: 13px; }
.catalog-row { display: grid; grid-template-columns: 20px minmax(170px,2.5fr) 1fr .95fr 1.15fr .95fr 125px; gap: 10px; align-items: center; padding: 14px 20px; }
.owner .catalog-row { grid-template-columns: 20px minmax(144px,2.5fr) .9fr .95fr 1.05fr 1fr .75fr .8fr 96px; }
.customer .catalog-row { grid-template-columns: minmax(140px,2.5fr) 1fr 1fr 80px; }
.catalog-head, .detail-pane { background: var(--workspace-soft); }
.catalog-head { color: var(--workspace-muted); font-size: 12px; padding-block: 10px; }
.group-wrap { border-top: 1px solid var(--workspace-divider); }
.detail-pane { padding: 16px 20px; }
.dot { display:inline-block; width:6px; height:6px; margin:0 6px 2px 0; border-radius:100%; background:var(--workspace-muted); }
.dot.on { background:#19a57d; }
.listing-switch { width: 35px; padding: 3px; border-radius: 16px; background-color: var(--workspace-muted); }
.listing-switch span { display: block; width: 14px; height: 14px; border-radius: 100%; background: white; }
.listing-switch[aria-checked=true] { background-color: #168464; }
.listing-switch[aria-checked=true] span { transform: translateX(15px); }
@container (max-width: 815px) {
  .catalog-row, .owner .catalog-row, .customer .catalog-row { display: flex; flex-direction: column; position: relative; padding: 15px 16px; align-items: stretch; gap: 9px; }
  .catalog-head > div:not(:first-child), .customer .catalog-head { display: none; }
  .catalog-head > div:first-child { display: flex; align-items: center; }
  .catalog-head > div:first-child span { display: inline; }
  .catalog-row .pick { position: absolute; right: 16px; top: 16px; }
  .group-name { padding-right: 26px; }
  .catalog-row [data-title] { display: flex; flex-wrap: wrap; gap: 5px; align-items: center; font-size: 13px; }
  .catalog-row [data-title]::before { content: attr(data-title); margin-right: auto; color: var(--workspace-muted); font-size: 12px; }
  .catalog-row [data-title] p { margin-top: 0; }
  .actions { justify-content: space-between; min-height: 34px; }
  .detail-pane { padding: 14px; }
}
</style>
