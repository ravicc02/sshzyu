<template>
  <section class="catalog space-y-3 text-sm" :aria-label="global ? '全局目录' : admin ? '按代理分配' : '分组与定价'">
    <div v-if="admin && !global && data.mode" class="flex flex-wrap items-center gap-3">
      <strong class="font-medium">分配方式</strong>
      <label v-for="(text,key) in modeNames" :key="key" class="inline-flex items-center gap-1.5">
        <input name="allocation" type="radio" :checked="(mode || data.mode) === key" :disabled="saving" @change="setMode(key)" />{{ text }}
      </label>
      <span class="muted">{{ (mode || data.mode) === 'selected' ? '保留现有授权，新增组不会自动加入。' : '自动继承有权使用的全局组，排除项除外。' }}</span>
    </div>
    <fieldset class="card min-w-0 overflow-hidden" :disabled="saving">
      <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-gray-100 px-4 dark:border-dark-700 sm:px-5">
        <div class="flex max-w-full gap-4 overflow-x-auto" role="group" aria-label="状态筛选">
          <button v-for="key in statuses" :key="key" type="button" class="status-tab" :aria-pressed="filter.status === key" @click="filter.status=key">
            {{ statusNames[key] || '全部' }} <span class="ml-1 tabular-nums">{{ data.counts[key || 'all_rows'] ?? (loading ? '…' : 0) }}</span>
          </button>
        </div>
        <div class="flex gap-3 pb-2 xl:py-2">
          <button v-if="!admin" class="text-link" :aria-pressed="customer" @click="viewCustomer">{{ customer ? '返回编辑' : '客户视角预览' }}</button>
          <button v-if="!customer" class="text-link" :aria-pressed="batch" @click="toggleBatch">{{ batch ? '退出批量' : '批量设置' }}</button>
          <button class="text-link" :disabled="readingHistory" :aria-expanded="!!history" @click="history ? history=undefined : showHistory()">{{ history ? '收起记录' : '变更记录' }}</button>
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
      <div v-if="history" class="detail-pane max-h-80 overflow-y-auto">
        <p v-if="!history.length" class="muted">暂无变更记录。</p>
        <div v-for="record in history" :key="record.id" class="border-b border-gray-100 py-3 text-sm dark:border-dark-700">
        <p class="break-all font-medium">{{ actionNames[record.action] || record.action }} · {{ record.group || '分配方式' }} {{ admin && record.tenant ? ' · '+shopName(record.tenant) : '' }}</p>
        <p class="my-1 break-all">{{ logText(record.before) }} → {{ logText(record.after) }}</p>
        <p class="break-all text-xs text-gray-500 dark:text-gray-400">{{ time(record.time) }} · 操作人 #{{ record.actor }} · {{ record.reason }}</p>
      </div>
        <div v-if="historyPage>1 || history.length===30" class="flex justify-end gap-3 pt-2">
          <button class="text-link" :disabled="readingHistory || historyPage<=1" @click="showHistory(historyPage-1)">上一页</button>
          <button class="text-link" :disabled="readingHistory || history.length!==30" @click="showHistory(historyPage+1)">下一页</button>
        </div>
      </div>
      <div v-if="customer" class="notice-line">当前已上架分组的普通售价，不含客户专属价。</div>
      <div v-else-if="!admin && !(data.counts.listed ?? 0)" class="notice-line flex flex-wrap items-center gap-x-4 gap-y-2">
        <span>还没有上架的分组，客户现在看不到任何模型。</span>
        <button type="button" class="btn btn-primary !px-3 !py-1.5 text-sm" :disabled="quickBusy || loading || !!count" @click="quickList">{{ quickBusy ? '上架中…' : '一键上架全部有价分组（+20%）' }}</button>
        <span class="muted">按拿货价加 20% 售价，缺价分组自动跳过；上架后随时可改价或下架。也可以打开售价旁的开关手动上架。</span>
        <span v-if="quickNote" role="status">{{ quickNote }}</span>
      </div>
      <div v-else-if="batch" class="notice-line space-y-3">
        <div class="flex flex-wrap items-center gap-3">
          <strong>已选 {{ selected.size }} 组</strong>
          <span v-if="!selected.size" class="muted">勾选要批量设置的分组</span>
          <template v-else>
            <button class="text-link" @click="setMany(true)">{{ global ? '恢复供货' : admin ? '批量授权' : '批量上架' }}</button>
            <button class="text-link" @click="setMany(false)">{{ global ? '停止供货' : admin ? '批量排除' : '批量下架' }}</button>
            <button class="text-link ml-auto" @click="clearSelection">取消选择</button>
          </template>
        </div>
        <template v-if="selected.size">
          <DistributionFields v-if="admin" :key="selectionKey" batch :rows="batchRows" :global="global" :mode="mode || data.mode" :tenants="tenants || []" @update="update" />
          <div v-else class="flex flex-wrap items-center gap-3">
            <select v-model="batchUnit" aria-label="批量计价单位" class="input !h-9 !w-auto">
              <option v-if="batchUnits.length>1" value="">所有已选单位</option>
              <option v-for="u in batchUnits" :key="u" :value="u">{{ unitNames[u] }}</option>
            </select>
            <PriceRuleFields v-if="batchUnits.length" :key="selectionKey + batchUnit" batch label="批量" :unit="batchUnit" @change="setBatchRule" />
            <span class="muted">只改所选单位的默认价，保留单项定价。</span>
          </div>
        </template>
      </div>
      <p v-if="error" class="p-8 text-center text-red-600 dark:text-red-400" role="alert">{{ error }} <button class="underline" @click="load">重新读取</button></p>
      <div v-else-if="loading" class="p-10 text-center text-gray-500 dark:text-gray-400" role="status">正在读取分组及价卡…</div>
      <div v-else-if="!rows.length" class="p-10 text-center text-gray-500 dark:text-gray-400" role="status">
        <p>{{ hasFilter ? '没有符合条件的分组。' : customer ? '当前页没有已上架的分组。' : admin ? '暂无启用的标准分组。' : '还没有获授权的分组，请联系平台管理员。' }}</p>
        <button v-if="hasFilter" class="text-link mt-2" @click="reset">清空筛选</button>
      </div>
      <div v-else class="catalog-list" :class="{owner:!admin,customer,'owner-toggle':!admin && !customer && !batch}" role="table" :aria-label="admin ? '分组分发目录' : '分组定价目录'">
        <div role="row" class="catalog-row catalog-head">
          <label v-if="!customer && (admin || batch)" role="columnheader" class="inline-flex cursor-pointer items-center gap-1.5">
            <input type="checkbox" :aria-label="'本页全部'+checkLabel" :checked="allOn" :indeterminate="someOn" :disabled="!selectable.length" @change="checkPage" />
            <span>{{ checkLabel }}</span>
          </label>
          <div role="columnheader">分组 / 模型</div>
          <div role="columnheader">计价单位</div>
          <div v-if="!customer" role="columnheader">{{ global ? '默认拿货' : '拿货' }}</div>
          <div v-if="!customer" role="columnheader">{{ global ? '供货范围' : admin ? '授权来源' : '加价方式' }}</div>
          <div role="columnheader">{{ global ? '授权 / 上架' : admin ? '上架状态' : '售价' }}</div>
          <div v-if="!admin && !customer" role="columnheader">加价率</div>
          <div role="columnheader" class="text-right">明细</div>
        </div>
        <div v-for="row in rows" :key="row.id" role="rowgroup" class="group-wrap">
          <div role="row" class="catalog-row" :class="{'changed': !customer && edits.has(row.id)}">
            <label v-if="!customer && (admin || batch)" role="cell" class="pick inline-flex cursor-pointer items-center gap-1.5">
              <input type="checkbox" :aria-label="checkLabel+' '+row.name" :checked="isOn(row)" :disabled="!canCheck(row)" @change="checkRow(row,!isOn(row))" />
              <span class="mobile-label">{{ checkLabel }}</span>
            </label>
            <div role="cell" class="group-name min-w-0">
              <button class="flex max-w-full items-start gap-1.5 text-left font-medium" :aria-expanded="expanded === row.id" :aria-label="'查看 '+row.name+' 明细'" @click="expand(row)">
                <svg class="mt-1 h-3.5 w-3.5 shrink-0 transition-transform" :class="{'rotate-90':expanded===row.id}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="m5 3 5 5-5 5"/></svg>
                <span class="break-all hover:text-primary-600 dark:hover:text-primary-400">{{ row.name }}</span>
              </button>
              <p class="muted ml-5 mt-1 break-words">{{ row.models }} 个模型 · {{ row.providers.join(' / ') }} <span v-if="row.exclusive">· 专属</span></p>
              <p class="muted ml-5 mt-0.5">{{ row.capabilities.map(c => capabilities[c] || c).join(' / ') }}<span v-if="!customer"> · {{ row.platform }} · #{{ row.id }}</span></p>
              <p v-if="!customer && !admin" class="ml-5 mt-0.5 text-xs" :class="listing(row) ? 'text-emerald-700 dark:text-emerald-400' : 'muted'">{{ edits.get(row.id)?.listing != null ? listing(row) ? '将上架' : '将下架' : statusNames[row.status] }}</p>
              <p v-if="row.issue && !customer" class="ml-5 mt-1 text-xs text-amber-700 dark:text-amber-400">{{ row.issue }}{{ !admin && !row.listed ? '，平台补齐价卡后才能上架' : '' }}</p>
            </div>
            <div role="cell" data-title="计价单位">
              <span v-if="!row.units.length" class="muted">待核对</span>
              <p v-else>{{ row.units.length>1 ? '多种计费' : unitNames[row.units[0]] }}</p>
              <p v-if="row.units.length>1" class="muted mt-1">{{ row.units.map(u => unitNames[u]).join(' / ') }}</p>
            </div>
            <div v-if="!customer" role="cell" data-title="拿货" class="tabular-nums">
              <template v-if="admin">
                <span>{{ edits.get(row.id)?.take === '' ? '跟随默认' : trimPrice(edits.get(row.id)?.take ?? row.take)+'×' }}</span>
                <p class="muted">{{ edits.get(row.id)?.take != null ? '调整中' : sources[row.takeSource] || row.takeSource }}</p>
              </template>
              <span v-else-if="tokenOnly(row)">{{ trimPrice(row.take) }}×</span>
              <button v-else class="text-link" @click="expand(row)">按规格</button>
            </div>
            <div v-if="admin" role="cell" :data-title="global ? '供货范围' : '授权来源'">
              <button type="button" class="text-link text-left" :aria-expanded="configId===row.id" @click="configure(row)">
                {{ global ? scopeNames[scopeOf(row)] : accessLabel(row) }} <span aria-hidden="true">⌄</span>
              </button>
              <p v-if="global && scopeOf(row)==='selected'" class="muted">{{ edits.get(row.id)?.nominees?.length ?? row.nominees?.length ?? 0 }} 位指定代理</p>
              <p v-if="!global" class="muted">{{ scopeNames[row.scope!] }}</p>
            </div>
            <div v-else-if="!customer" role="cell" data-title="加价方式" class="min-w-0">
              <PriceRuleFields v-if="row.units.length === 1" :unit="row.units[0]" :label="row.name" :take="tokenOnly(row) ? row.take : undefined"
                :rule="targetRule(row, edits.get(row.id), row.units[0])" :inherited="groupRule(row,row.units[0])" @change="value => setPrice(row,row.units[0],value)" />
              <button v-else-if="row.units.length" class="text-link" @click="expand(row)">按单位设置</button>
              <span v-else>—</span>
            </div>
            <div v-if="admin" role="cell" :data-title="global ? '授权 / 上架' : '上架状态'">
              <span v-if="global" class="tabular-nums">{{ row.granted ?? 0 }} <span class="muted">/</span> {{ row.published ?? 0 }}</span>
              <span v-else>{{ authorized(row) ? row.authorized ? statusNames[row.status] : '待上架' : '未授权' }}</span>
            </div>
            <template v-else>
              <div role="cell" data-title="售价" class="tabular-nums">
                <span class="inline-flex items-center gap-2.5">
                  <span v-if="tokenOnly(row) && !hasFineTuning(row)" :class="{'text-red-500':tokenPrice(row)?.below}">{{ amount(tokenPrice(row)?.price,'token') }}</span>
                  <button v-else class="text-link" @click="expand(row)">按规格</button>
                  <button v-if="!customer && !batch" type="button" role="switch" :aria-checked="listing(row)"
                    :aria-label="(listing(row) ? '下架 ' : '上架 ') + row.name" :disabled="!canCheck(row)"
                    class="listing-toggle" :class="{on: listing(row)}" @click="checkRow(row, !listing(row))">
                    <span class="listing-knob" />
                  </button>
                  <span v-if="!customer && !batch" class="text-xs" :class="listing(row) ? 'text-emerald-700 dark:text-emerald-400' : 'muted'">{{ listing(row) ? '已上架' : '未上架' }}</span>
                </span>
              </div>
              <div v-if="!customer" role="cell" data-title="加价率">{{ tokenOnly(row) && !hasFineTuning(row) ? tokenPrice(row)?.markup || '—' : '分项' }}</div>
            </template>
            <div role="cell" class="actions flex items-center justify-end gap-1.5">
              <button v-if="admin" class="text-link" :aria-expanded="configId===row.id" @click="configure(row)">{{ configId===row.id ? '收起设置' : '设置' }}</button>
              <button type="button" class="small-btn" :aria-expanded="expanded===row.id" @click="expand(row)">{{ expanded===row.id ? '收起' : '明细' }}</button>
            </div>
          </div>
          <div v-if="admin && configId===row.id" class="detail-pane">
            <DistributionFields :key="row.id + ':' + version" :rows="[row]" :global="global" :mode="mode || data.mode" :tenants="tenants || []" :edit="edits.get(row.id)" @update="update" />
          </div>
          <div v-if="expanded === row.id" class="detail-pane">
            <p v-if="loadingDetail" role="status">正在读取模型与规格…</p>
            <p v-else-if="detailError" class="text-red-600 dark:text-red-400" role="alert">{{ detailError }} <button class="underline" @click="expand(row,true)">重试</button></p>
            <template v-else-if="details">
              <div v-if="!admin && !customer && row.units.length>1" class="mb-4 flex flex-wrap gap-4">
                <div v-for="u in row.units" :key="u" class="flex min-w-0 flex-wrap items-center gap-2">
                  <span class="muted">{{ unitNames[u] }}默认</span>
                  <PriceRuleFields :unit="u" :label="row.name + ' '+unitNames[u]" :take="u==='token'?row.take:undefined" :rule="targetRule(row,edits.get(row.id),u)" :inherited="groupRule(row,u)" @change="value=>setPrice(row,u,value)" />
                </div>
              </div>
              <CatalogItems :row="details" :edit="customer ? undefined : edits.get(row.id)" :admin="admin" :customer="customer" :unit="filter.unit" :capability="filter.capability" @rule="rule=>updateRule(row,rule)" />
            </template>
          </div>
        </div>
      </div>
      <ListPager v-model="page" :total="data.total" />
    </fieldset>
    <footer v-if="!customer" class="save-bar" :aria-busy="saving">
      <div class="save-main">
        <div class="min-w-0 flex-1" aria-live="polite">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <strong v-if="count" class="font-medium">{{ summary }}</strong>
            <span v-else class="muted">{{ status || (batch ? '已选择 ' + selected.size + ' 组' : global ? '勾选供货，取消勾选停供' : admin ? '勾选授权，取消勾选排除' : loading ? '正在读取…' : '已上架 ' + (data.counts.listed ?? 0) + ' 组') }}</span>
            <span v-if="checking" class="muted">核对中…</span>
            <button v-if="count" type="button" class="text-link" :aria-expanded="showChanges" @click="showChanges=!showChanges">{{ showChanges ? '收起' : '查看变更' }}</button>
          </div>
          <p v-if="impact && count && impactText" class="muted mt-1">{{ impactText }}</p>
        </div>
        <div class="flex shrink-0 items-center gap-3">
          <button v-if="count" type="button" :disabled="saving" class="text-link" @click="resetAll">撤销</button>
          <button v-if="conflict" type="button" class="btn btn-secondary" :disabled="saving" @click="rebase">重新读取</button>
          <button v-else-if="actionError && !impact && !checking && count && !problem" type="button" class="btn btn-secondary" @click="check">重试</button>
          <button type="button" class="btn btn-primary" :disabled="!count || saving || checking || conflict || !!problem || !impact" @click="commitChanges">
            {{ saving ? '保存中…' : impact?.zeroMargin ? '保存并确认零差价上架' : '保存' }}
          </button>
        </div>
      </div>
      <p v-if="conflict || problem || actionError" role="alert" class="mt-2 break-words text-xs text-red-600 dark:text-red-400">{{ conflict ? '价格或授权已变化，请重新读取。本次修改会保留。' : problem || actionError }}</p>
      <label v-if="specialGrants.length && (specialGrants.length>1 || configId!==specialGrants[0] || !rows.some(r=>r.id===configId))" class="mt-2 flex items-center gap-2 text-xs">
        <input type="checkbox" :disabled="saving" :checked="specialGrants.every(id => edits.get(id)?.siteOnly)" @change="confirmSpecial" />
        仅授权子站使用这 {{ specialGrants.length }} 个受限分组
      </label>
      <div v-if="count && showChanges" class="mt-3 max-h-48 space-y-2 overflow-auto border-t border-gray-200 pt-3 dark:border-dark-600">
        <input v-if="admin" v-model.trim="reason" :disabled="saving" class="input max-w-md" aria-label="操作备注" placeholder="操作备注（可选）" maxlength="300" />
        <div v-if="mode" class="flex items-center justify-between text-xs">{{ modeNames[mode] }} <button class="text-link" :disabled="saving" @click="setMode(data.mode!)">撤销</button></div>
        <div v-for="[id,edit] in edits" :key="id" class="flex items-start justify-between gap-3 text-xs">
          <span class="break-all">{{ originals.get(id)?.name }} · {{ describe(edit) }}</span>
          <button class="text-link shrink-0" :disabled="saving" @click="revert(id)">撤销</button>
        </div>
        <div v-if="impact" class="space-y-1">
          <p class="muted">原已上架 {{ impact.listed }} 组 · 原价格规则 {{ impact.prices }} 项 · 客户专属价 {{ impact.customers }} 项 · 在途任务 {{ impact.tasks }} 个</p>
          <p v-for="c in impact.changes" :key="c.tenant+'-'+c.group" class="muted break-all">{{ admin ? shopName(c.tenant)+' · ' : '' }}{{ c.name }} · {{ stateText(c.before) }} → {{ stateText(c.after) }}</p>
        </div>
      </div>
    </footer>
    <TotpStepUpDialog v-if="admin" :controller="stepUp" />
  </section>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import ListPager from './ListPager.vue'
import CatalogItems from './CatalogItems.vue'
import DistributionFields from './DistributionFields.vue'
import PriceRuleFields, {type RuleInput} from './PriceRuleFields.vue'
import { useCatalog } from './useCatalog'
import { panel } from '@/composables/useReseller'
import { time } from './format'
import { accessNames, accessText, amount, capabilities, effectiveRule, modeNames, project, ruleText, scopeNames, sources, statusNames, trimPrice, unitNames, units } from './catalog'
import type { Allocation, CatalogProps, CatalogRow, Edit, GroupState, Unit } from './catalog'
import { accessEnabled, changeAccess, changeScope, targetRule, validAmount } from './catalogEdits'

const props = defineProps<CatalogProps>()
const {global,page,data,loading,error,load,reset,providers,filter,expanded,details,expand,detailError,loadingDetail,
  selected,checked,partial,toggle,togglePage,clearSelection,mode,setMode,reason,edits,originals,update,updateRule,count,
  conflict,rebase,undo,impact,save,saving,actionError,history,historyPage,readingHistory,showHistory,stepUp,problem,checking,status,check} = useCatalog(props)
const customer = ref(false), batch = ref(false), showChanges = ref(false)
const quickBusy = ref(false), quickNote = ref('')
async function quickList() {
  if (quickBusy.value || count.value) return
  quickBusy.value = true; quickNote.value = ''
  try {
    const result = await panel<{listed:number,skipped:number}>('/catalog/quick-list', 'POST', { operation: crypto.randomUUID() })
    quickNote.value = '已上架 ' + result.listed + ' 组' + (result.skipped ? '，跳过缺价 ' + result.skipped + ' 组（平台补齐价卡后再上架）' : '') + '。'
    await load()
  } catch (e) { quickNote.value = (e as {message?:string}).message || '一键上架失败，请重试。' }
  finally { quickBusy.value = false }
}
const version = ref(0), configId = ref<number>()
const batchUnit = ref<Unit | ''>('')
const rows = computed(() => customer.value ? data.value.rows.filter(row => row.listed) : data.value.rows)
const hasFilter = computed(() => Object.values(filter).some(Boolean))
const allTypes: Record<string,string> = { '':'全部', ...capabilities }
const statuses = computed(() => global ? ['','all','selected','off'] : customer.value ? ['listed'] : ['', 'listed','pending','unlisted','issue', ...(props.admin ? ['denied'] : [])])
const actionNames: Record<string,string> = { catalog:'全局供货', distribution:'分组分发', grant:'追加授权', withdraw:'撤回', pricing:'调整价格', list:'上架', unlist:'下架', mode:'分配方式', take:'拿货价',legacy_retail:'兼容零售价' }
const shopName = (id:number) => props.tenants?.find(s => s.id === id)?.brandName || '代理 #'+id
const listing = (r:CatalogRow) => edits.get(r.id)?.listing ?? r.listed
const scopeOf = (r:CatalogRow) => edits.get(r.id)?.scope ?? r.scope ?? (r.exclusive ? 'selected' : 'all')
const allocation = computed(() => mode.value || data.value.mode)
watch(allocation, () => { configId.value=undefined;version.value++ })
const authorized = (r:CatalogRow) => accessEnabled(r,allocation.value,edits.get(r.id)?.access)
const accessLabel = (r:CatalogRow) => {
  const access = edits.get(r.id)?.access
  if (access==='inherit' && allocation.value==='selected') return '取消选定'
  return access ? accessNames[access] : accessText({...r, authorized:authorized(r)})
}
const tokenOnly = (r:CatalogRow) => r.units.length===1 && r.units[0]==='token'
const groupRule = (r:CatalogRow,unit:Unit) => effectiveRule(r,customer.value ? undefined : edits.get(r.id)?.rules?.filter(rule=>rule.kind==='clear' || validAmount(rule.value)),unit)
const tokenPrice = (r:CatalogRow) => project(r.take, groupRule(r,'token'))
const hasFineTuning = (r:CatalogRow) => r.rules.some(x => !!x.model) || (!customer.value && edits.get(r.id)?.rules?.some(x => !!x.model))
const checkLabel = computed(() => batch.value ? '选择' : global ? '供货' : props.admin ? '授权' : '上架')
const canCheck = (row: CatalogRow) => batch.value || (global ? row.scope!=='off' || !row.exclusive || !!row.nominees?.length : props.admin ? row.scope!=='off' : listing(row) || (!row.issue && row.models > 0))
const selectable = computed(() => rows.value.filter(canCheck))
function businessOn(row: CatalogRow) {
  if (global) return scopeOf(row) !== 'off'
  return props.admin ? authorized(row) : listing(row)
}
const isOn = (row: CatalogRow) => batch.value ? selected.has(row.id) : businessOn(row)
const allOn = computed(() => batch.value ? checked.value : selectable.value.length>0 && selectable.value.every(businessOn))
const someOn = computed(() => batch.value ? partial.value : !allOn.value && selectable.value.some(businessOn))
const batchRows = computed(() => [...selected.values()])
const batchUnits = computed(() => [...new Set(batchRows.value.flatMap(r => r.units))])
const selectionKey = computed(() => [...selected.keys()].join('-') + ':' + version.value)
watch(selectionKey, () => {
  const available = batchUnits.value
  batchUnit.value = available.length===1 ? available[0] : available.find(v => v===filter.unit) || ''
})
const specialGrants = computed(() => [...edits.values()].filter(e => {
  const row = originals.get(e.group)
  return e.access==='append' && row && !row.mainAllowed && !row.siteOnly
}).map(e=>e.group))
function confirmSpecial(event:Event) {
  const enabled = (event.target as HTMLInputElement).checked
  for (const id of specialGrants.value) update(originals.get(id)!, {siteOnly:enabled})
}
const summary = computed(() => {
  if (props.admin) return count.value+' 项修改'
  const list = [...edits.values()]
  const on = list.filter(e => e.listing===true).length, off = list.filter(e => e.listing===false).length
  const prices = list.filter(e => e.rules?.length).length
  return [on && '上架 '+on+' 组',off && '下架 '+off+' 组',prices && '调价 '+prices+' 组'].filter(Boolean).join(' · ')
})
const impactText = computed(() => {
  const v = impact.value
  if (!v) return ''
  return [v.added && '新增授权 '+v.added,v.withdrawn && '撤回授权 '+v.withdrawn, v.keys && '关联 '+v.keys+' 把 Key',
    v.tasks && '在途 '+v.tasks+' 个',v.customers && '专属价 '+v.customers+' 项',v.paused && '需处理 '+v.paused+' 项',
    v.zeroMargin && '含 '+v.zeroMargin+' 项零差价'].filter(Boolean).join(' · ')
})
function viewCustomer() {
  customer.value=!customer.value
  filter.status = customer.value ? 'listed' : ''
  batch.value=false
  clearSelection()
}
function toggleBatch() {
  batch.value=!batch.value
  clearSelection()
  configId.value=undefined
}
function configure(row:CatalogRow) {
  configId.value=configId.value===row.id ? undefined : row.id
}
function setBusiness(row:CatalogRow,value:boolean) {
  if (businessOn(row)===value) return
  if (global) {
    const target = row.scope==='off' ? row.exclusive || row.nominees?.length ? 'selected' : 'all' : row.scope!
    if (value && row.scope==='off' && target==='selected' && !row.nominees?.length) {configId.value=row.id; return}
    update(row,changeScope(row,value ? target : 'off'))
    if (configId.value===row.id) configId.value=undefined
  } else if (props.admin) {
    const patch = changeAccess(row,allocation.value,value)
    update(row,patch)
    if (patch.access==='append' && !row.mainAllowed && !row.siteOnly && !batch.value) configId.value=row.id
  } else update(row,{listing:value})
}
function checkRow(row:CatalogRow,value:boolean) {
  if (batch.value) toggle(row)
  else setBusiness(row,value)
}
function checkPage() {
  if (batch.value) togglePage()
  else setMany(!allOn.value,selectable.value)
}
function setMany(value:boolean,list=batchRows.value) {
  for (const row of list) {
    if (props.admin && !global && row.scope==='off') continue
    if (value && !props.admin && !row.models) continue
    setBusiness(row,value)
  }
}
function setPrice(row: CatalogRow,unit:Unit,input:RuleInput) {
  if (input.kind === 'convert') {
    if (unit!=='token') return
    const price = validAmount(input.value) ? project(row.take,{unit,kind:'percent',value:input.value})?.price : undefined
    updateRule(row,{unit,kind:'multiplier',value:price ?? ''})
  } else updateRule(row,{unit,kind:input.kind,value:input.value})
}
function setBatchRule(input:RuleInput) {
  for (const row of batchRows.value) {
    for (const unit of row.units) {
      if (batchUnit.value && batchUnit.value !== unit) continue
      if (!batchUnit.value && !['follow','percent','clear'].includes(input.kind)) continue
      setPrice(row,unit,input)
    }
  }
}
function resetAll() {
  undo()
  version.value++
  configId.value=undefined
}
function revert(id:number) { undo(id);version.value++ }
async function commitChanges() {
  await save()
  if (!count.value) { configId.value=undefined;showChanges.value=false;batch.value=false;version.value++ }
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
.pill[aria-pressed=true], .changed, .notice-line { background: var(--workspace-selected); }
.pill[aria-pressed=true] { color: var(--workspace-accent); font-weight: 600; }
.text-link { color: var(--workspace-accent); font-size: 13px; }
.text-link:hover { text-decoration: underline; }
.small-btn { border: 1px solid var(--workspace-divider); border-radius: 8px; padding: 5px 9px; font-size: 12px; }
.notice-line { padding: 12px 20px; font-size: 13px; }
.catalog-row { display: grid; grid-template-columns: 62px minmax(150px,2.35fr) 1fr .9fr 1fr .9fr 112px; gap: 10px; align-items: center; padding: 14px 20px; }
.owner .catalog-row { grid-template-columns: 60px minmax(146px,2fr) minmax(66px,.86fr) minmax(56px,.8fr) minmax(156px,2.35fr) minmax(72px,1fr) minmax(55px,.72fr) 54px; }
.customer .catalog-row { grid-template-columns: minmax(140px,2.5fr) 1fr 1fr 80px; }
.catalog-head, .detail-pane { background: var(--workspace-soft); }
.catalog-head { color: var(--workspace-muted); font-size: 12px; padding-block: 10px; }
.group-wrap { border-top: 1px solid var(--workspace-divider); }
.detail-pane { padding: 16px 20px; }
.catalog fieldset { padding:0; min-inline-size:0; }
.catalog-row > * { min-width:0; }
.catalog-row .pick { min-height:36px; }
.owner-toggle .catalog-row { grid-template-columns: minmax(146px,2fr) minmax(66px,.86fr) minmax(56px,.8fr) minmax(156px,2.35fr) minmax(150px,1.4fr) minmax(55px,.72fr) 54px; }
.listing-toggle { position:relative; width:38px; height:22px; flex-shrink:0; border-radius:999px; background:#d1d5db; transition:background .15s; cursor:pointer; }
.listing-toggle.on { background:#10b981; }
.listing-toggle:disabled { cursor:not-allowed; opacity:.4; }
.listing-knob { position:absolute; top:3px; left:3px; width:16px; height:16px; border-radius:50%; background:#fff; transition:transform .15s; box-shadow:0 1px 2px rgb(0 0 0 / 25%); }
.listing-toggle.on .listing-knob { transform:translateX(16px); }
.mobile-label { display:none; font-size:12px; }
.save-bar { position:sticky; bottom:12px; z-index:12; background:var(--workspace-surface); border:1px solid var(--workspace-divider); border-radius:14px; padding:12px 18px; box-shadow:0 -4px 18px rgb(0 0 0 / 5%); }
.save-main { display:flex; align-items:center; justify-content:space-between; gap:16px; }
.save-main .btn-primary { min-width:88px; }
.catalog button:disabled { cursor:not-allowed; opacity:.45; }
.catalog .text-link:disabled:hover { text-decoration:none; }
.catalog-head label { min-height:24px; }
@container (max-width: 815px) {
  .catalog-row, .owner .catalog-row, .customer .catalog-row { display: flex; flex-direction: column; position: relative; padding: 15px 16px; align-items: stretch; gap: 9px; }
  .catalog-head > div:not(:first-child), .customer .catalog-head { display: none; }
  .catalog-head > label:first-child { display: flex; align-items: center; }
  .mobile-label { display: inline; }
  .catalog-row .pick { position: absolute; right: 16px; top: 16px; }
  .group-name { padding-right: 65px; }
  .catalog-row [data-title] { display: flex; flex-wrap: wrap; gap: 5px; align-items: center; font-size: 13px; }
  .catalog-row [data-title]::before { content: attr(data-title); margin-right: auto; color: var(--workspace-muted); font-size: 12px; }
  .catalog-row [data-title] p { margin-top: 0; }
  .actions { justify-content: space-between; min-height: 34px; }
  .detail-pane { padding: 14px; }
  .save-main { flex-wrap:wrap; gap:8px; }
  .save-bar { padding:10px 12px; bottom:6px; }
  .save-main > div:first-child { min-width:136px; }
  .save-main > div:last-child { margin-left:auto; }
  .save-main button { font-size:13px; }
  .catalog-head { padding-block:10px; }
  .catalog-row .pick { padding:5px 0; top:10px; }
  .catalog-row [data-title]:has(.rule-fields) { gap:8px; }
  .catalog-row [data-title] .rule-fields { justify-content:flex-end; width:100%; }
}
</style>
