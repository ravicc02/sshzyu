<template>
  <div class="space-y-3 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <strong class="font-medium">{{ customer ? '客户可见售价' : '模型与规格' }} · {{ visible.length }} 项</strong>
      <span v-if="!customer && row.customers" class="muted">{{ row.customers }} 位客户有专属倍率</span>
      <input v-if="(row.items?.length ?? 0) > 8" v-model.trim="query" type="search" class="input w-full sm:w-56" aria-label="搜索明细" placeholder="搜索模型或规格" />
    </div>
    <p v-if="!visible.length" class="muted py-3">{{ row.items?.length ? '没有符合条件的报价。' : '暂无可解析的模型，请检查模型映射和白名单。' }}</p>
    <ul v-else class="divide-y divide-gray-100 rounded-xl bg-white px-4 dark:divide-dark-700 dark:bg-dark-900">
      <li v-for="{item,rule,price,issue} in visible" :key="JSON.stringify([item.model,item.unit,item.spec])" class="space-y-2 py-3">
        <div class="item-line">
          <div class="min-w-0 flex-1">
            <p class="break-all font-medium">{{ item.model }} <span class="muted">{{ displaySpec(item) }} · {{ unitNames[item.unit] }}</span></p>
            <p v-if="!customer" class="muted mt-1 break-all">{{ item.provider }} · {{ sources[item.source] || item.source }}<template v-if="item.alias"> · 映射 {{ item.alias }}</template></p>
            <p v-if="!customer" class="mt-1 text-xs tabular-nums">拿货 {{ amount(item.take,item.unit) }}<template v-if="admin && item.take != null"> · {{ ruleText(rule) }}</template></p>
          </div>
          <PriceRuleFields v-if="!admin && !customer && item.take != null" class="item-rule" :unit="item.unit" :take="item.take"
            :label="item.model + ' ' + displaySpec(item)" :rule="targetRule(row, edit, item.unit, item.model, item.spec)" :inherited="rule"
            @change="input => setRule(item, input)" />
          <div class="item-price min-w-0 text-xs leading-5 tabular-nums">
            <p v-if="issue" class="text-amber-700 dark:text-amber-400">{{ issue }}</p>
            <p v-else-if="!price" class="muted">—</p>
            <template v-else-if="price">
              <p><strong class="text-sm font-semibold">{{ amount(price.price,item.unit) }}</strong></p>
              <p v-if="!customer" class="muted">差额 {{ amount(price.margin,item.unit) }} · {{ price.markup }}</p>
              <p v-if="!customer && item.price && trimPrice(item.price) !== price.price" class="muted">原价 {{ amount(item.price,item.unit) }}</p>
            </template>
          </div>
        </div>
        <div v-if="item.tokenPrices && price && !issue" class="muted flex flex-wrap gap-x-3">
          <span>每百万 Token</span>
          <span v-for="(value,key) in item.tokenPrices" :key="key">{{ components[key] || key }} ${{ tokenPrice(value,price.price) }}</span>
        </div>
      </li>
    </ul>
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import PriceRuleFields, { type RuleInput } from './PriceRuleFields.vue'
import { targetRule, validAmount } from './catalogEdits'
import { amount, tokenPrice, components, effectiveRule, project, sources, unitNames, ruleText, trimPrice, tag, type CatalogRow, type Edit, type Item, type Rule } from './catalog'
const props = defineProps<{row: CatalogRow; edit?: Edit; admin?: boolean; customer: boolean; unit: string; capability: string}>()
const emit = defineEmits<{rule: [value: Rule]}>()
const query = ref('')
const completeRules = computed(() => props.edit?.rules?.filter(rule => rule.kind === 'clear' || validAmount(rule.value)))
const tiered = computed(() => new Set((props.row.items || []).filter(i => i.spec).map(i => i.unit + ':' + i.model)))
function displaySpec(item: Item) {
  return item.spec || (tiered.value.has(item.unit + ':' + item.model) ? '模型默认' : '默认')
}
const visible = computed(() => (props.row.items || []).filter(item =>
  (!props.unit || item.unit === props.unit) && (!props.capability || item.capability === props.capability || !props.row.items?.some(i => i.capability === props.capability)) &&
  tag([item.model,item.alias,item.spec].join(' ')).includes(tag(query.value))
).map(item => {
  // Incomplete edits stay in their own fields. Other tiers keep their last
  // valid inherited price until the operator completes the default value.
  const rule = effectiveRule(props.row,completeRules.value,item.unit,item.model,item.spec)
  const price = project(item.take,rule)
  const issue = item.take == null ? item.issue || '缺少报价' : price?.below ? '售价低于拿货价' : undefined
  return {item,rule,price,issue}
}).filter(x => !props.customer || !x.issue))
function setRule(item: Item, input: RuleInput) {
  if (input.kind === 'convert') return
  emit('rule',{unit:item.unit, model:tag(item.model), spec:tag(item.spec), kind:input.kind, value:input.value})
}
</script>
<style scoped>
.item-line { display:flex; align-items:center; gap:14px; }
.item-rule { flex: 0 1 250px; }
.item-price { min-width: 128px; text-align:right; }
.muted { @apply text-xs leading-5 text-gray-500 dark:text-gray-400; }
@container (max-width: 815px) {
  .item-line { align-items:stretch; flex-direction:column; gap:9px; }
  .item-rule { flex:auto; }
  .item-price { min-width:0; text-align:left; }
}
</style>
