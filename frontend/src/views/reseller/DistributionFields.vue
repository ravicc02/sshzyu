<template>
  <div class="distribution-fields space-y-3">
    <div class="flex flex-wrap items-center gap-3">
      <label class="flex flex-wrap items-center gap-2">
        <span class="muted">{{ global ? '供货范围' : '授权方式' }}</span>
        <select class="input !w-auto max-w-full" :value="action" @change="setAction">
          <option value="">{{ batch ? '保持不变' : '原设置' }}</option>
          <template v-if="global">
            <option value="all" :disabled="rows.some(r => r.exclusive)">所有代理</option>
            <option value="selected">指定代理</option>
            <option value="append" :disabled="stopped">追加给代理</option>
            <option value="off">停止供货</option>
          </template>
          <template v-else>
            <option value="append" :disabled="stopped">追加授权</option>
            <option v-if="mode === 'selected'" value="select" :disabled="stopped">选定已有授权</option>
            <option value="exclude">排除</option>
            <option value="inherit">{{ mode === 'selected' ? '取消选定' : '恢复继承' }}</option>
            <option value="withdraw">撤回并移出名单</option>
          </template>
        </select>
      </label>
      <label class="flex flex-wrap items-center gap-2">
        <span class="muted">拿货倍率</span>
        <select class="input !w-auto max-w-full" :value="takeMode" @change="chooseTake">
          <option value="keep">保持不变</option><option value="inherit">{{ global ? '跟随分组' : '跟随目录' }}</option><option value="set">固定倍率</option>
        </select>
      </label>
      <label v-if="takeMode==='set'" class="flex items-center gap-1">
        <input class="input !w-28 tabular-nums" :value="take" inputmode="decimal" maxlength="11" aria-label="拿货倍率数值" placeholder="最多四位" @input="setTake" />×
      </label>
      <button v-if="global" type="button" class="link" :aria-expanded="classify" @click="classify = !classify">{{ classify ? '收起分类' : '展示分类' }}</button>
    </div>
    <fieldset v-if="global && (action==='selected' || action==='append')" class="space-y-2">
      <legend class="muted">{{ action === 'append' ? '追加给以下代理，原授权保留' : '仅勾选的代理可获授权，其余撤回' }} · 已选 {{ targets.length }} 位</legend>
      <input v-if="tenants.length>8" v-model.trim="search" type="search" class="input sm:max-w-60" placeholder="搜索代理名称或编号" />
      <div class="grid max-h-48 gap-2 overflow-y-auto sm:grid-cols-2 lg:grid-cols-3">
        <label v-for="shop in shops" :key="shop.id" class="flex cursor-pointer items-center gap-2 break-all">
          <input type="checkbox" :checked="targets.includes(shop.id)" @change="pick(shop.id)" />
          <span>{{ shop.brandName }} <span class="muted">#{{ shop.id }} · {{ shop.name }}</span></span>
        </label>
        <p v-if="!shops.length" class="muted">没有符合条件的代理。</p>
      </div>
    </fieldset>
    <label v-if="canSpecial && (global || !batch)" class="flex items-center gap-2">
      <input type="checkbox" :checked="siteOnly" @change="special" />超出主站权限的分组仅授权给子站
    </label>
    <div v-if="global && classify" class="flex flex-wrap items-center gap-3">
      <input v-model="brands" class="input sm:max-w-64" aria-label="供应商展示分类" placeholder="供应商，多个用逗号分隔" @input="updateBrands" />
      <label v-for="(label,id) in capabilities" :key="id" class="inline-flex items-center gap-1.5">
        <input type="checkbox" :checked="types.includes(String(id))" @change="setType(String(id))" />{{ label }}
      </label>
      <button type="button" class="link" @click="resetLabels">恢复自动分类</button>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Summary } from '@/composables/useReseller'
import { capabilities, type Access, type Allocation, type CatalogRow, type Edit, type Scope } from './catalog'
import { changeScope, normalizedAmount, type ChangeFields } from './catalogEdits'

const props = defineProps<{rows: CatalogRow[]; global: boolean; tenants: Summary[]; mode?: Allocation; edit?: Edit; batch?: boolean}>()
const emit = defineEmits<{ update: [row: CatalogRow, patch: ChangeFields] }>()
const single = computed(() => !props.batch && props.rows.length === 1)
const first = computed(() => props.rows[0])
const initial = () => props.edit?.append ? 'append' : props.edit?.access || props.edit?.scope || (props.global && single.value ? first.value.scope : '') || ''
const action = ref<Scope | Access | ''>(initial())
const siteOnly = ref(!!props.edit?.siteOnly)
const search = ref('')
const targets = ref<number[]>([...(props.edit?.nominees || props.edit?.append || (single.value ? first.value.nominees || [] : []))])
const takeMode = ref(props.edit?.take == null ? 'keep' : props.edit.take ? 'set' : 'inherit')
const take = ref(props.edit?.take ?? (single.value ? first.value.take : ''))
const classify = ref(false)
const brands = ref((props.edit?.providers ?? (single.value ? first.value.providers : [])).join('，'))
const types = ref([...(props.edit?.capabilities ?? (single.value ? first.value.capabilities : []))])
const stopped = computed(() => props.rows.some(r => r.scope === 'off'))
const shops = computed(() => props.tenants.filter(t => (t.name + ' ' + t.brandName + ' ' + t.id).toLowerCase().includes(search.value.toLowerCase())))
const canSpecial = computed(() => props.global ? ['selected','append'].includes(action.value) && targets.value.length : action.value==='append' && props.rows.some(r => !r.mainAllowed && !r.siteOnly))
watch(() => props.edit?.access, v => { if (!props.global && single.value) action.value = v || '' })
watch(() => props.edit?.siteOnly, v => { if (single.value) siteOnly.value = !!v })
function all(patch:ChangeFields) { for (const row of props.rows) emit('update',row,patch) }
function writeAccess() {
  for (const row of props.rows) {
    let patch: ChangeFields
    if (!action.value) patch={scope:undefined,nominees:undefined,append:undefined,access:undefined}
    else if (!props.global) patch={access:action.value as Access}
    else if (action.value==='append') patch={scope:undefined,nominees:undefined,append:targets.value.length ? [...targets.value] : undefined}
    else patch=changeScope(row,action.value as Scope,[...targets.value])
    patch.siteOnly = !!canSpecial.value && siteOnly.value
    emit('update',row,patch)
  }
}
function setAction(event: Event) {
  action.value=(event.target as HTMLSelectElement).value as typeof action.value
  siteOnly.value=false
  targets.value=action.value==='selected' && single.value ? [...(first.value.nominees ?? [])] : []
  search.value=''
  writeAccess()
}
function pick(id:number) {
  targets.value=targets.value.includes(id) ? targets.value.filter(v => v!==id) : [...targets.value,id]
  writeAccess()
}
function special(event:Event) { siteOnly.value=(event.target as HTMLInputElement).checked;writeAccess() }
function chooseTake(event: Event) {
  takeMode.value=(event.target as HTMLSelectElement).value
  if (takeMode.value==='set') take.value=''
  all({take:takeMode.value==='inherit' ? '' : undefined})
}
function setTake(event:Event) {
  take.value=(event.target as HTMLInputElement).value
  all({take:normalizedAmount(take.value) || undefined})
}
function updateBrands(event:Event) {
  const raw=(event.target as HTMLInputElement).value
  all({providers:[...new Set(raw.split(/[,，、]/).map(x=>x.trim()).filter(Boolean))]})
}
function setType(id:string) {
  types.value=types.value.includes(id) ? types.value.filter(t=>t!==id) : [...types.value,id]
  all({capabilities:[...types.value]})
}
function resetLabels() { brands.value='';types.value=[];all({providers:[],capabilities:[]}) }
</script>
<style scoped>
.muted { @apply text-xs leading-5 text-gray-500 dark:text-gray-400; }
.link { color:var(--workspace-accent); font-size:13px; }
.distribution-fields .input { font-size:13px; height:34px; padding:5px 9px; border-radius:8px; }
.distribution-fields input[type=checkbox] { width:16px; height:16px; flex:none; accent-color:var(--workspace-accent); }
</style>
