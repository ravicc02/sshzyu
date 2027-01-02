<template>
  <BaseDialog :show="true" :title="item ? '调整明细售价' : '设置分组定价'" @close="emit('close')">
    <form id="set-rule" class="space-y-4 text-sm" @submit.prevent="apply">
      <p class="break-all font-medium">{{ rows.length === 1 ? rows[0].name : '已勾选 ' + rows.length + ' 个分组' }}</p>
      <p v-if="item" class="break-all">{{ item.model }} · {{ item.spec || '默认规格' }} · {{ unitNames[item.unit] }} · 拿货 {{ amount(item.take, item.unit) }}</p>
      <label v-else class="block"><span class="input-label">计价单位</span>
        <select v-model="unit" class="input w-full">
          <option v-if="available.length > 1" value="">所有已选单位</option>
          <option v-for="u in available" :key="u" :value="u">{{ unitNames[u] }}</option>
        </select>
      </label>
      <p v-if="!item" class="text-xs leading-5 text-gray-500 dark:text-gray-400">仅修改所选单位的组默认规则。已单独设置的模型、规格及客户专属价继续优先。{{ applicable.length }} 个分组适用。</p>
      <label class="block"><span class="input-label">加价方式</span>
        <select v-model="kind" class="input w-full">
          <option value="percent">按拿货价动态加百分比</option>
          <option v-if="unit === 'token'" value="convert">按本次拿货价计算成固定倍率</option>
          <option v-if="unit === 'token'" value="multiplier">固定零售倍率</option>
          <option v-if="unit && unit !== 'token'" value="add">{{ unitNames[unit] }}加额（美元）</option>
          <option v-if="unit && unit !== 'token'" value="fixed">{{ unitNames[unit] }}固定售价（美元）</option>
          <option value="follow">跟随拿货，零差价</option>
          <option value="clear">清除本层规则，恢复上层价格</option>
        </select>
      </label>
      <label v-if="needsValue" class="block"><span class="input-label">{{ valueLabel }}</span>
        <input v-model.trim="value" class="input w-full tabular-nums" inputmode="decimal" required :placeholder="kind === 'multiplier' ? '最多四位小数' : '请输入非负数值'" />
      </label>
      <p class="text-xs leading-5 text-gray-500 dark:text-gray-400">{{ explanation }}</p>
      <div v-if="sample && unit" class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
        <p :class="sample.below ? 'text-red-600 dark:text-red-400' : ''">{{ rows.length > 1 ? '首个匹配组' : '草稿' }} · 售价 {{ amount(sample.price,unit) }} · 加价率 {{ sample.markup }}</p>
      </div>
      <p v-if="error" class="text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
    </form>
    <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" @click="emit('close')">取消</button><button class="btn btn-primary" form="set-rule">加入草稿</button></div></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { amount, project, sameTarget, tag, trimPrice, unitNames, type CatalogRow, type Edit, type Item, type Kind, type Rule, type Unit } from './catalog'
const props = defineProps<{rows: CatalogRow[]; item?:Item; filterUnit:string; drafts:Map<number,Edit>}>()
const emit = defineEmits<{ close: []; apply: [changes: {row:CatalogRow; rule:Rule}[]] }>()
const available = [...new Set(props.rows.flatMap(r => r.units))]
const unit = ref<Unit|''>(props.item?.unit ?? (available.length === 1 ? available[0] : available.find(u => u === props.filterUnit) ?? ''))
const applicable = computed(() => props.rows.filter(r => unit.value ? r.units.includes(unit.value) : r.units.length))
const target = { model: tag(props.item?.model), spec: tag(props.item?.spec) }
const initial = props.rows.length === 1 && unit.value ? [...(props.drafts.get(props.rows[0].id)?.rules ?? []),...props.rows[0].rules].find(r => sameTarget(r,{unit: unit.value as Unit,...target})) : undefined
const kind = ref<Kind | 'convert'>(initial?.kind || 'percent')
const value = ref(initial ? trimPrice(initial.value) : ''), error = ref('')
const needsValue = computed(() => !['clear','follow'].includes(kind.value))
const valueLabel = computed(() => kind.value === 'percent' || kind.value === 'convert' ? '加价率（%）' : kind.value === 'multiplier' ? '零售倍率' : kind.value === 'fixed' ? '固定单价（美元）' : '单位加额（美元）')
const explanation = computed(() => ({ percent:'拿货价变化时，保持相同的加价百分比。', convert:'保存为四位小数的固定倍率，之后不会跟随拿货价变化。', multiplier:'拿货上涨导致倒挂时，暂停受影响的报价。', fixed:'每个实际计费单位按固定售价结算，低于拿货价将暂停。', add:'按实际计费数量加额。不同单位须分别设置。', follow:'跟随拿货价变动。需要另行确认才能上架。', clear:'清除后依次使用同单位组默认、兼容原倍率或跟随拿货。',legacy:'' })[kind.value])
watch(unit, () => { kind.value = 'percent'; value.value = ''; error.value = '' })
function ruleFor(u:Unit):Rule {
  return {unit:u, ...target, kind:kind.value === 'convert' ? 'percent' : kind.value, value: needsValue.value ? value.value : '0'}
}
const sample = computed(() => {
  if (!unit.value || !applicable.value.length) return null
  const take = props.item?.take ?? (unit.value === 'token' ? applicable.value[0].take : undefined)
  return project(take,ruleFor(unit.value))
})
function apply() {
  error.value = ''
  if (needsValue.value && !/^(0|[1-9][0-9]{0,5})([.][0-9]{1,10})?$/.test(value.value)) { error.value = '请填写有效的十进制数值。'; return }
  if (kind.value === 'multiplier' && (Number(value.value) <= 0 || (value.value.split('.')[1]?.length ?? 0) > 4)) { error.value = '倍率须大于零且最多四位小数。'; return }
  if (!unit.value && ['fixed','add','multiplier','convert'].includes(kind.value)) { error.value = '请选择同一个计价单位。'; return }
  const changes: {row:CatalogRow; rule:Rule}[] = []
  for (const row of applicable.value) {
    for (const u of unit.value ? [unit.value] : row.units) {
      const rule = ruleFor(u)
      if (rule.kind === 'clear' && ![...row.rules,...(props.drafts.get(row.id)?.rules ?? [])].some(r => sameTarget(r,rule))) continue
      const projected = project(props.item?.take ?? (u === 'token' ? row.take : undefined),rule)
      if (projected?.below) { error.value = row.name + ' 的售价低于拿货价。'; return }
      if (kind.value === 'convert') {
        if (!projected) { error.value = '无法读取拿货价。'; return }
        rule.kind = 'multiplier'
        rule.value = projected.price
      }
      changes.push({row,rule})
    }
  }
  if (changes.length === 0) { error.value = '没有符合条件的报价或可清除的规则。'; return }
  emit('apply',changes)
}
</script>
