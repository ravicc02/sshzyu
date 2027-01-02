<template>
  <div class="rule-fields">
    <select class="input" :aria-label="label + ' 加价方式'" :value="kind" @change="choose">
      <option v-if="batch" value="" disabled>选择加价方式</option>
      <option v-else value="">{{ inheritedLabel }}</option>
      <option value="percent">动态加价 %</option>
      <option v-if="unit === 'token'" value="multiplier">固定倍率</option>
      <option v-if="unit === 'token'" value="convert">加价转固定倍率</option>
      <template v-if="unit && unit !== 'token'">
        <option value="add">{{ ruleLabel('add', unit) }}</option>
        <option value="fixed">{{ ruleLabel('fixed', unit) }}</option>
      </template>
      <option v-if="batch || rule || inherited?.kind !== 'follow' || kind==='follow'" value="follow">跟随拿货</option>
      <option v-if="batch" value="clear">恢复默认</option>
    </select>
    <label v-if="numeric" class="value-wrap">
      <input class="input tabular-nums" :aria-label="label + ' ' + valueLabel" inputmode="decimal" maxlength="17"
        :value="value" :placeholder="valueLabel" :aria-invalid="!!issue" @input="input" />
      <span aria-hidden="true">{{ suffix }}</span>
    </label>
    <span v-if="issue" class="rule-note text-red-600 dark:text-red-400" role="alert">{{ issue }}</span>
    <span v-else-if="kind === 'convert' && converted" class="rule-note text-gray-500 dark:text-gray-400">保存为 {{ converted }}×</span>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { project, ruleText, trimPrice, type Kind, type Rule, type Unit } from './catalog'
import { normalizedAmount, ruleLabel, validAmount, validRate } from './catalogEdits'

export type RuleInput = { kind: Exclude<Kind, 'legacy'> | 'convert'; value: string }
const props = defineProps<{
  label: string
  unit: Unit | ''
  take?: string
  rule?: Rule
  inherited?: Rule
  batch?: boolean
}>()
const emit = defineEmits<{ change: [input: RuleInput] }>()
const kind = ref<RuleInput['kind'] | ''>('')
const value = ref('')
const numeric = computed(() => !!kind.value && kind.value !== 'follow' && kind.value !== 'clear')
const inheritedLabel = computed(() => {
  if (props.rule) return '恢复默认'
  if (props.inherited?.kind === 'follow') return '默认跟随拿货'
  return props.inherited ? '默认 · ' + ruleText(props.inherited) : '默认'
})
const suffix = computed(() => kind.value === 'multiplier' ? '×' : ['add','fixed'].includes(kind.value) ? '$' : '%')
const valueLabel = computed(() => suffix.value === '%' ? '加价率' : suffix.value === '×' ? '倍率' : kind.value === 'add' ? '加额' : '单价')
const converted = computed(() => kind.value === 'convert' && props.take && validAmount(normalizedAmount(value.value))
  ? project(props.take, {unit:'token',kind:'percent',value:normalizedAmount(value.value)})?.price : undefined)
const issue = computed(() => {
  if (!numeric.value || !value.value) return ''
  const v = normalizedAmount(value.value)
  if (!validAmount(v)) return '请填有效数值'
  if (kind.value === 'multiplier' && !validRate(v)) return '倍率最多四位小数且大于零'
  if (props.take && ['fixed','multiplier'].includes(kind.value) && Number(v) < Number(props.take)) return '低于拿货价'
  return ''
})
function sync() {
  const rule = props.rule
  kind.value = rule && rule.kind !== 'legacy' && rule.kind !== 'clear' ? rule.kind : ''
  value.value = rule?.value ? trimPrice(rule.value) : ''
}
watch(() => props.unit, sync, {immediate:true})
watch(() => props.rule, rule => {
  if (props.batch) return
  if (kind.value === 'convert' && rule?.kind === 'multiplier' && rule.value === (converted.value ?? '')) return
  if (kind.value && rule?.kind === kind.value && trimPrice(rule.value) === trimPrice(normalizedAmount(value.value))) return
  if (!kind.value && !rule) return
  sync()
})
function publish() {
  const next = kind.value || 'clear'
  if (next === 'convert' && !props.batch) {
    emit('change', {kind:'multiplier',value:converted.value ?? ''})
  } else {
    emit('change', {kind:next,value:numeric.value ? normalizedAmount(value.value) : '0'})
  }
}
function choose(e: Event) {
  kind.value = (e.target as HTMLSelectElement).value as typeof kind.value
  value.value = ''
  if (!kind.value && props.batch) return
  publish()
}
function input(e: Event) {
  value.value = (e.target as HTMLInputElement).value
  publish()
}
</script>
<style scoped>
.rule-fields { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; min-width: 0; }
.rule-fields .input { font-size: 13px; line-height: 1.4; border-radius: 8px; height: 34px; padding: 5px 8px; }
.rule-fields select { min-width: 0; width: 100%; flex: 1 1 120px; max-width: 172px; }
.value-wrap { position: relative; flex: 1 1 84px; min-width: 76px; max-width: 126px; }
.value-wrap .input { width: 100%; padding-right: 22px; }
.value-wrap span { position: absolute; right: 8px; top: 50%; transform: translateY(-50%); font-size: 12px; color: var(--workspace-muted); }
.rule-note { flex-basis: 100%; font-size: 12px; }
</style>
