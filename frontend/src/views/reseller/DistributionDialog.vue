<template>
  <BaseDialog :show="true" :title="rows.length === 1 ? rows[0].name : '批量调整 ' + rows.length + ' 个分组'" @close="emit('close')">
    <form id="distribution-editor" class="space-y-4 text-sm" @submit.prevent="apply">
      <p v-if="rows.length > 1" class="max-h-24 overflow-auto break-all text-xs text-gray-500 dark:text-gray-400">{{ rows.map(r => r.name).join('、') }}</p>
      <label class="block">
        <span class="input-label">{{ global ? '供货范围' : '代理授权' }}</span>
        <select v-model="action" class="input w-full">
          <option value="">保持不变</option>
          <template v-if="global">
            <option value="all" :disabled="rows.some(r => r.exclusive)">所有代理</option>
            <option value="selected">仅指定代理（替换名单）</option>
            <option value="append" :disabled="hasStopped">追加给代理（保留原名单）</option>
            <option value="off">停止供货</option>
          </template>
          <template v-else>
            <option value="append" :disabled="hasStopped">追加授权</option>
            <option v-if="mode === 'selected'" value="select">选定已获许可的分组</option>
            <option value="exclude">排除，保留指定资格</option>
            <option value="inherit">{{ mode === 'selected' ? '取消选定，保留指定资格' : '恢复继承' }}</option>
            <option value="withdraw">撤回授权并移出名单</option>
          </template>
        </select>
      </label>
      <p v-if="global && rows.some(r => r.exclusive)" class="hint">专属分组只能定向分发。超出主站范围时，请明确确认仅子站生效。</p>
      <p v-if="hasStopped" class="hint">停供中的分组不能直接追加，请先在全局目录恢复供货。</p>
      <fieldset v-if="global && ['selected','append'].includes(action)" class="space-y-2">
        <legend class="input-label">目标代理 · 已选 {{ targets.length }} 位</legend>
        <p v-if="action === 'selected'" class="text-amber-700 dark:text-amber-400">未选代理将失去该组供货资格，重新授权后需再次确认上架。</p>
        <input v-model.trim="search" type="search" class="input w-full" placeholder="代理名称或编号" aria-label="搜索代理" />
        <div class="max-h-48 divide-y divide-gray-100 overflow-auto rounded-lg border border-gray-200 dark:divide-dark-700 dark:border-dark-600">
          <label v-for="shop in shops" :key="shop.id" class="flex items-center gap-3 px-3 py-2.5">
            <input v-model="targets" type="checkbox" :value="shop.id" />
            <span class="min-w-0 break-all">{{ shop.brandName }} · {{ shop.name }} <small class="text-gray-500">#{{ shop.id }}</small></span>
          </label>
          <p v-if="!shops.length" class="p-4 text-gray-500">没有符合条件的代理。</p>
        </div>
      </fieldset>
      <label v-if="action === 'append' || action === 'selected'" class="flex items-start gap-2">
        <input v-model="siteOnly" type="checkbox" class="mt-1" />
        <span>对超出店主主站权限的分组，仅授权子站使用。店主主站权限保持不变。</span>
      </label>
      <p v-if="action === 'off' || action === 'withdraw' || action === 'exclude'" class="text-amber-700 dark:text-amber-400">生效后停止新请求，保留原价格和 Key。已受理任务按原报价结算。</p>
      <label class="block"><span class="input-label">{{ global ? '目录默认拿货价' : '分售专用拿货价' }}</span>
        <select v-model="takeMode" class="input w-full">
          <option value="keep">保持不变</option><option value="inherit">{{ global ? '跟随分组' : '取消覆盖，跟随目录' }}</option>
          <option value="set">设置固定拿货倍率</option>
        </select>
      </label>
      <label v-if="takeMode === 'set'" class="block"><span class="input-label">拿货倍率</span>
        <input v-model.trim="take" class="input w-full" inputmode="decimal" placeholder="大于零，最多四位小数" required />
      </label>
      <template v-if="global">
        <label class="flex items-center gap-2"><input v-model="classify" type="checkbox" />调整展示分类</label>
        <fieldset v-if="classify" class="space-y-3 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
          <label class="block"><span class="input-label">供应商，多个名称用逗号分隔</span><input v-model.trim="brands" class="input w-full" placeholder="留空恢复自动识别" /></label>
          <div class="flex flex-wrap gap-4"><label v-for="(label,id) in capabilities" :key="id" class="flex items-center gap-2"><input v-model="types" type="checkbox" :value="id" />{{ label }}</label></div>
          <p class="hint">未勾选时自动识别能力。分类仅影响展示，计费单位由价卡决定。</p>
        </fieldset>
      </template>
      <p v-if="error" class="text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
    </form>
    <template #footer><div class="flex justify-end gap-2"><button class="btn btn-secondary" @click="emit('close')">取消</button><button form="distribution-editor" class="btn btn-primary">加入草稿</button></div></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Summary } from '@/composables/useReseller'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { capabilities, type Access, type Allocation, type CatalogRow, type Edit, type Scope } from './catalog'

const props = defineProps<{rows: CatalogRow[]; global: boolean; tenants: Summary[]; mode?: Allocation; draft?: Edit}>()
const emit = defineEmits<{ close: []; apply: [patch: Partial<Edit>] }>()
const first = props.rows[0]
const single = props.rows.length === 1
const action = ref<Scope | Access | ''>(props.draft?.scope || props.draft?.access || (props.draft?.append ? 'append' : ''))
const siteOnly = ref(!!props.draft?.siteOnly)
const search = ref(''), error = ref('')
const targets = ref<number[]>([...(props.draft?.nominees || props.draft?.append || [])])
const takeMode = ref(props.draft?.take == null ? 'keep' : props.draft.take ? 'set' : 'inherit')
const take = ref(props.draft?.take ?? (single ? first.take : ''))
const classify = ref(!!props.draft?.providers)
const brands = ref((props.draft?.providers ?? (single ? first.providers : [])).join('，'))
const types = ref([...(props.draft?.capabilities ?? (single ? first.capabilities : []))])
const hasStopped = computed(() => props.rows.some(r => r.scope === 'off'))
const shops = computed(() => props.tenants.filter(t => (t.name + ' ' + t.brandName + ' ' + t.id).toLowerCase().includes(search.value.toLowerCase())))
watch(action, value => {
  targets.value = value === 'selected' && single ? [...(first.nominees ?? [])] : []
  siteOnly.value = false
})
function apply() {
  error.value = ''
  const patch: Partial<Edit> = {}
  if (!action.value && takeMode.value === 'keep' && !classify.value) { error.value = '请至少选择一项变更。'; return }
  if (action.value) {
    if (props.global) {
      if (action.value === 'selected' || action.value === 'append') {
        if (!targets.value.length) { error.value = '请选择目标代理。若要全部撤回，请选择停止供货。'; return }
        if (action.value === 'selected') patch.nominees = [...targets.value]
        else patch.append = [...targets.value]
      }
      if (action.value !== 'append') patch.scope = action.value as Scope
    } else patch.access = action.value as Access
    if (action.value === 'append' || action.value === 'selected') {
      if (!props.global && props.rows.some(r => !r.mainAllowed && !r.siteOnly) && !siteOnly.value) {
        error.value = '所选分组超出主站权限，请明确确认仅子站授权。'; return
      }
      patch.siteOnly = siteOnly.value
    }
  }
  if (takeMode.value === 'set') {
    if (!/^(0|[1-9][0-9]{0,5})([.][0-9]{1,4})?$/.test(take.value) || Number(take.value) <= 0) { error.value = '倍率须大于零且最多四位小数。'; return }
    patch.take = take.value
  } else if (takeMode.value === 'inherit') patch.take = ''
  if (props.global && classify.value) {
    patch.providers = [...new Set(brands.value.split(/[,，、]/).map(x => x.trim()).filter(Boolean))]
    patch.capabilities = types.value
  }
  emit('apply', patch)
}
</script>
<style scoped>.hint { @apply text-xs leading-5 text-gray-500 dark:text-gray-400; }</style>
