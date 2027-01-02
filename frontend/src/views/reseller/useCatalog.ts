import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { panel } from '@/composables/useReseller'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import { useAppStore } from '@/stores/app'
import { brandOrder, mergeRule, sameTarget } from './catalog'
import type { Allocation, CatalogPage, CatalogProps, CatalogRow, Change, Edit, Patch, Preview, Rule } from './catalog'

function message(err: unknown) {
  const failure = err as {status?: number; message?: string}
  if (failure.status === 403) return failure.message || '没有访问此目录的权限。'
  return failure.message || '目录读取失败，请重试。'
}
export function useCatalog(props: CatalogProps) {
  // The caller keys this component by identity. A personal request has no
  // tenant parameter, even when its author also holds an administrator role.
  const global = !!props.admin && !props.tenantId
  const url = !props.admin ? '/catalog' : global ? '/admin/catalog' : '/admin/tenants/' + props.tenantId + '/catalog'
  const app = useAppStore()
  const stepUp = useStepUp()
  const filter = reactive({ search: '', provider: '', capability: '', unit: '', status: '' })
  const page = ref(1)
  const data = ref<CatalogPage>({ rows: [], counts: {}, providers: [], total: 0 })
  const loading = ref(true), error = ref(''), actionError = ref(''), saving = ref(false)
  const providers = computed(() => [...new Set([...brandOrder.filter(p => data.value.providers.includes(p)), ...data.value.providers])])
  const expanded = ref<number>()
  const details = ref<CatalogRow>()
  const loadingDetail = ref(false), detailError = ref('')
  const selected = reactive(new Map<number, CatalogRow>())
  const originals = reactive(new Map<number, CatalogRow>())
  const drafts = reactive(new Map<number, Edit>())
  const mode = ref<Allocation>(), modeVersion = ref('')
  const reason = ref('')
  const count = computed(() => drafts.size + Number(!!mode.value))
  const checked = computed(() => data.value.rows.length > 0 && data.value.rows.every(row => selected.has(row.id)))
  const partial = computed(() => !checked.value && data.value.rows.some(row => selected.has(row.id)))
  const conflict = ref(false)
  const review = ref<Preview>(), reviewed = ref<Patch>()
  const history = ref<Change[]>(), historyPage = ref(1)
  let ticket = 0, detailTicket = 0, revision = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  function collapse() {
    detailTicket++
    expanded.value = undefined
    details.value = undefined
    detailError.value = ''
    loadingDetail.value = false
  }
  function invalidate() {
    revision++
    actionError.value = ''
    review.value = undefined
    reviewed.value = undefined
  }
  function clearSelection() { selected.clear() }
  function toggle(row: CatalogRow) {
    if (selected.has(row.id)) selected.delete(row.id)
    else selected.set(row.id, row)
  }
  function togglePage() {
    const remove = checked.value
    for (const row of data.value.rows) {
      if (remove) selected.delete(row.id)
      else selected.set(row.id, row)
    }
  }
  function reset() {
    Object.assign(filter, { search:'', provider:'', capability:'', unit:'', status:'' })
    page.value = 1
  }
  async function load() {
    clearTimeout(timer)
    const id = ++ticket
    loading.value = true
    error.value = ''
    collapse()
    try {
      const query = new URLSearchParams({ page: String(page.value), limit: '10' })
      for (const [key, value] of Object.entries(filter)) if (value.trim()) query.set(key, value.trim())
      const result = await panel<CatalogPage>(url + '?' + query.toString())
      if (id !== ticket) return
      if (!Array.isArray(result?.rows)) throw new Error('目录数据不完整，请重新读取。')
      data.value = result
      for (const row of result.rows) {
        if (selected.has(row.id)) selected.set(row.id, row)
        if (drafts.has(row.id) && row.version !== drafts.get(row.id)?.version) conflict.value = true
      }
    } catch (e) {
      if (ticket === id) error.value = message(e)
    } finally {
      if (ticket === id) loading.value = false
    }
  }
  watch(filter, () => {
    ticket++
    page.value = 1
    clearTimeout(timer)
    loading.value = true
    timer = setTimeout(load, 220)
  }, { flush: 'sync' })
  watch(page, () => { if (!loading.value) void load() })
  onBeforeUnmount(() => { clearTimeout(timer); ticket++; detailTicket++; revision++ })
  void load()
  async function getItems(id: number) {
    const result = await panel<CatalogPage>(url + '/' + id + '/items')
    if (result.rows?.[0]?.id !== id) throw new Error('该组不可用，请重新读取。')
    return result.rows[0]
  }
  async function expand(row: CatalogRow, force = false) {
    if (expanded.value === row.id && !force) { collapse(); return }
    collapse()
    const id = ++detailTicket
    expanded.value = row.id
    loadingDetail.value = true
    try {
      const detail = await getItems(row.id)
      if (detailTicket !== id) return
      if (row.version !== detail.version) {
        if (drafts.has(row.id)) conflict.value = true
        Object.assign(row, { ...detail, items: undefined })
      }
      details.value = detail
    } catch (e) {
      if (id === detailTicket) detailError.value = message(e)
    } finally {
      if (id === detailTicket) loadingDetail.value = false
    }
  }
  function stage(row: CatalogRow, patch: Partial<Edit>) {
    invalidate()
    const old = drafts.get(row.id)
    if (!old) originals.set(row.id, { ...row, items: undefined })
    const edit: Edit = { group: row.id, version: row.version, ...old, ...patch }
    if (edit.listing === row.listed) { delete edit.listing; delete edit.confirmZero }
    if (!Object.keys(edit).some(k => k !== 'group' && k !== 'version' && edit[k as keyof Edit] !== undefined)) undo(row.id)
    else drafts.set(row.id, edit)
  }
  function stageRule(row: CatalogRow, rule: Rule) {
    const old = drafts.get(row.id)
    let rules = mergeRule(old?.rules || [], rule)
    if (rule.kind === 'clear' && !row.rules.some(r => sameTarget(r,rule))) rules = rules.filter(r => !sameTarget(r,rule))
    stage(row, { rules: rules.length ? rules : undefined })
  }
  function setMode(value: Allocation) {
    invalidate()
    mode.value = value === data.value.mode ? undefined : value
    modeVersion.value = data.value.modeVersion || ''
  }
  function undo(id?: number) {
    invalidate()
    if (id) { drafts.delete(id); originals.delete(id) }
    else { mode.value = undefined; drafts.clear(); originals.clear(); reason.value = '' }
    if (!count.value) conflict.value = false
  }
  async function rebase() {
    if (saving.value) return
    invalidate()
    saving.value = true
    try {
      await load()
      if (error.value) throw new Error(error.value)
      if (mode.value) modeVersion.value = data.value.modeVersion || ''
      for (const [id,draft] of drafts) {
        const row = await getItems(id)
        originals.set(id, row)
        draft.version = row.version
      }
      conflict.value = false
      app.showSuccess('已保留草稿，请对照最新价格重新预览。')
    } catch (e) { actionError.value = message(e) + ' 可撤销对应分组的草稿。' }
    finally { saving.value = false }
  }
  function failed(e: unknown) {
    if (isStepUpCancelled(e)) return
    actionError.value = message(e)
    if ((e as {status?: number}).status === 409 && /变化|重新读取|版本/.test(actionError.value)) {
      conflict.value = true
      review.value = undefined
    }
  }
  async function preview(ids?: number[], offOnly = false) {
    if (saving.value) return
    invalidate()
    const edits = [...drafts.values()].filter(e => !ids || ids.includes(e.group)).map(e => offOnly ? {group:e.group, version:e.version,listing:false} : e)
    if (!edits.length && !mode.value) return
    if (props.admin && !reason.value.trim()) { actionError.value = '请先填写操作原因。'; return }
    const patch: Patch = {operation: crypto.randomUUID(), reason: reason.value.trim() || '代理调整分组与定价', edits}
    if (mode.value && !ids) { patch.mode = mode.value; patch.modeVersion = modeVersion.value }
    const id = revision
    saving.value = true
    try {
      const immutable = JSON.parse(JSON.stringify(patch)) as Patch
      const result = await panel<Preview>(url + '/preview', 'POST', {patch:immutable})
      if (revision !== id) return
      reviewed.value = {...immutable, preview: result.token}
      review.value = result
    } catch (e) { failed(e) } finally { saving.value = false }
  }
  async function save() {
    if (!review.value || !reviewed.value?.preview || saving.value) return
    const patch = reviewed.value
    const send = () => panel<Preview>(url, 'PATCH', {patch})
    saving.value = true
    actionError.value = ''
    try {
      if (props.admin) await stepUp.run(send)
      else await send()
      for (const edit of patch.edits) {
        const draft = drafts.get(edit.group)
        if (edit.listing === false && draft?.rules?.length) {
          delete draft.listing
          delete draft.confirmZero
          conflict.value = true
        } else undo(edit.group)
      }
      if (patch.mode) mode.value = undefined
      invalidate()
      if (!count.value) { reason.value = ''; conflict.value = false }
      clearSelection()
      app.showSuccess('已保存，正在读取最新目录。')
      await load()
    } catch (e) { failed(e) } finally { saving.value = false }
  }
  async function showHistory(p = 1) {
    if (saving.value) return
    saving.value = true
    try { history.value = await panel<Change[]>(url + '/changes?page=' + p); historyPage.value = p }
    catch (e) { failed(e) } finally { saving.value = false }
  }
  const allowLeave = () => !saving.value && (!count.value || window.confirm('还有未保存的分组草稿，确定放弃并离开吗？'))
  onBeforeRouteLeave(allowLeave)
  onBeforeRouteUpdate((to,from) => to.query.tenant === from.query.tenant || allowLeave())
  return { global, url, page, data, loading, error, load, reset, providers, filter, expanded, details, expand, detailError, loadingDetail,
    selected, checked, partial, toggle, togglePage, clearSelection, mode, setMode, reason, drafts, originals, stage, stageRule, count,
    conflict, rebase, undo, preview, review, reviewed, save, saving, invalidate, actionError, history, historyPage, showHistory, stepUp }
}
