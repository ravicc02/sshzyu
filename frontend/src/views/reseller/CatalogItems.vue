<template>
  <div class="space-y-3 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <strong class="font-medium">{{ customer ? '客户可见售价' : '模型与规格' }} · {{ visible.length }} 项</strong>
      <span v-if="!customer" class="text-xs text-gray-500 dark:text-gray-400">{{ row.customers }} 位客户有专属倍率 · {{ admin ? '上架和售价由代理确认' : '单项调价只影响当前模型和规格' }}</span>
      <input v-if="(row.items?.length ?? 0) > 8" v-model.trim="query" type="search" class="input w-full sm:w-56" aria-label="搜索明细" placeholder="在本组内搜索模型或规格" />
    </div>
    <p v-if="!visible.length" class="py-3 text-sm text-gray-500 dark:text-gray-400">{{ row.items?.length ? '没有符合条件的报价。' : '暂无可解析的可调用模型，请检查模型映射和白名单。' }}</p>
    <ul v-else class="divide-y divide-gray-100 rounded-xl bg-white px-4 dark:divide-dark-700 dark:bg-dark-900">
      <li v-for="{item,rule,price,issue} in visible" :key="JSON.stringify([item.model,item.unit,item.spec])" class="py-3">
        <div class="flex flex-col gap-2 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0 flex-1">
            <p class="break-all font-medium">{{ item.model }} <span class="text-xs text-gray-500 dark:text-gray-400">{{ item.spec || '默认' }} · {{ unitNames[item.unit] }}</span></p>
            <p v-if="!customer" class="mt-1 break-all text-xs text-gray-500 dark:text-gray-400">{{ item.provider }} · {{ capabilities[item.capability] }} · {{ sources[item.source] || item.source }}<template v-if="item.alias"> · 映射 {{ item.alias }}</template></p>
          </div>
          <div class="min-w-0 text-xs leading-6 tabular-nums lg:text-right">
            <p v-if="issue" class="text-amber-700 dark:text-amber-400">{{ issue }}</p>
            <template v-else-if="price">
              <p v-if="!customer">拿货 {{ amount(item.take,item.unit) }} · {{ ruleText(rule) }}</p>
              <p><strong class="text-sm font-semibold">{{ amount(price.price,item.unit) }}</strong><span v-if="!customer"> · 差额 {{ amount(price.margin,item.unit) }} · {{ price.markup }}</span></p>
              <p v-if="!customer && item.price && trimPrice(item.price) !== price.price" class="text-gray-500 dark:text-gray-400">当前售价 {{ amount(item.price,item.unit) }}</p>
              <p v-if="item.tokenPrices" class="break-all text-gray-600 dark:text-gray-300">每百万 Token <span v-for="(value,key) in item.tokenPrices" :key="key" class="ml-1">{{ components[key] || key }} ${{ tokenPrice(value,price.price) }}</span></p>
            </template>
          </div>
          <div v-if="!customer" class="flex flex-wrap gap-2">
            <button v-if="!admin" type="button" class="btn btn-secondary btn-sm" :disabled="item.base == null" @click="emit('edit',item)">调价</button>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="!!issue" @click="startTrial(item)">试算</button>
          </div>
        </div>
      </li>
    </ul>
    <BaseDialog :show="!!trial" title="报价试算" @close="trial=undefined">
      <form v-if="trial" id="price-trial" class="space-y-4 text-sm" @submit.prevent="calculate">
        <p class="break-all">{{ trial.model }} · {{ trial.spec || '默认' }} · {{ unitNames[trial.unit] }}</p>
        <label v-if="trial.unit==='token'" class="block"><span class="input-label">计费项目</span>
          <select v-model="component" class="input w-full" @change="result=undefined"><option v-for="k in Object.keys(trial.tokenPrices || {})" :key="k" :value="k">{{ components[k] || k }}</option></select>
        </label>
        <label class="block"><span class="input-label">{{ trial.unit==='second' ? '实际计费秒数' : '计费数量（'+perUnit(trial.unit)+'）' }}</span>
          <input v-model.number="quantity" type="number" min="1" max="1000000000" step="1" required class="input w-full" @input="result=undefined" />
        </label>
        <p class="text-xs leading-5 text-gray-500 dark:text-gray-400">{{ admin ? '使用当前已生效的拿货和零售规则。' : '使用当前价格及本组草稿，不含客户专属倍率。' }}仅计算金额，不发起模型调用。</p>
        <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
        <dl v-if="result" class="space-y-2 rounded-xl bg-gray-50 p-4 tabular-nums dark:bg-dark-800" aria-live="polite">
          <div class="flex justify-between"><dt>拿货成本</dt><dd>${{ result.cost }}</dd></div>
          <div class="flex justify-between"><dt>客户扣费</dt><dd>${{ result.debit }}</dd></div>
          <div class="flex justify-between font-medium"><dt>分销差价</dt><dd>${{ result.margin }}</dd></div>
        </dl>
      </form>
      <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" @click="trial=undefined">关闭</button><button class="btn btn-primary" form="price-trial" :disabled="busy">计算</button></div></template>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { panel } from '@/composables/useReseller'
import { useAction } from './useAction'
import { amount, tokenPrice, components, capabilities, effectiveRule, project, sources, unitNames, ruleText, trimPrice, perUnit, tag, type CatalogRow, type Edit, type Item } from './catalog'
const props = defineProps<{ row: CatalogRow; draft?: Edit; admin?: boolean; customer: boolean; url: string; unit: string; capability: string }>()
const emit = defineEmits<{ edit: [item: Item] }>()
const query = ref('')
const visible = computed(() => (props.row.items || []).filter(item =>
  (!props.unit || item.unit === props.unit) && (!props.capability || item.capability === props.capability || !props.row.items?.some(i => i.capability === props.capability)) &&
  tag([item.model,item.alias,item.spec].join(' ')).includes(tag(query.value))
).map(item => {
  const rule = effectiveRule(props.row,props.draft?.rules,item.unit,item.model,item.spec)
  const price = project(item.take,rule)
  const issue = item.take == null ? item.issue || '缺少报价' : !price || price.below ? '售价低于拿货价' : undefined
  return {item,rule,price,issue}
}).filter(x => !props.customer || !x.issue))

const trial = ref<Item>(), quantity = ref(1), component = ref('')
const result = ref<{cost:string;debit:string;margin:string}>()
const {run, busy, error} = useAction()
function startTrial(item: Item) {
  trial.value=item
  component.value=Object.keys(item.tokenPrices || {})[0] || ''
  quantity.value=1
  result.value=undefined
  error.value=''
}
function calculate() {
  const item = trial.value
  if (!item) return
  void run(async () => {
    const data = await panel<{cost:string;debit:string;margin:string}>(props.url+'/trial','POST',{trial:{group:props.row.id,model:item.model,spec:item.spec,unit:item.unit,quantity:quantity.value,component:component.value,rules:props.draft?.rules || []}})
    if (trial.value === item) result.value=data
  })
}
</script>
