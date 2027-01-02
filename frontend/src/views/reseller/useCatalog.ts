import { computed, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { panel } from '@/composables/useReseller'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import { brandOrder } from './catalog'
import type { Allocation, CatalogPage, CatalogProps, CatalogRow, Change, Edit, Patch, Preview, Rule } from './catalog'
import { changedRules, editProblem, normalizeEdit, writePatch, type ChangeFields } from './catalogEdits'

function message(err: unknown) {
  const failure = err as {status?: number; message?: string}
  if (failure.status === 403) return failure.message || '没有访问此目录的权限。'
  return failure.message || '无法连接服务，请重试。'
}

export function useCatalog(props: CatalogProps) {
  // The caller keys this component by identity. A personal request has no
  // tenant parameter, even when its author also holds an administrator role.
  const global = !!props.admin && !props.tenantId
  const url = !props.admin ? '/catalog' : global ? '/admin/catalog' : '/admin/tenants/' + props.tenantId + '/catalog'
  const stepUp = useStepUp()
  const filter = reactive({ search: '', provider: '', capability: '', unit: '', status: '' })
  const page = ref(1)
  const data = ref<CatalogPage>({ rows: [], counts: {}, providers: [], total: 0 })
  const loading = ref(true), error = ref(''), actionError = ref(''), saving = ref(false)
  const providers = computed(() => [...new Set([...brandOrder.filter(p => data.value.providers.includes(p)), ...data.value.providers])])
  const expanded = ref<number>(), details = ref<CatalogRow>()
  const loadingDetail = ref(false), detailError = ref('')
  const selected = reactive(new Map<number, CatalogRow>())
  const originals = reactive(new Map<number, CatalogRow>())
  const edits = reactive(new Map<number, Edit>())
  const mode = ref<Allocation>(), modeVersion = ref('')
  const reason = ref('')
  const count = computed(() => edits.size + Number(!!mode.value))
  const checked = computed(() => data.value.rows.length > 0 && data.value.rows.every(row => selected.has(row.id)))
  const partial = computed(() => !checked.value && data.value.rows.some(row => selected.has(row.id)))
  const conflict = ref(false), checking = ref(false), status = ref('')
  const impact = shallowRef<Preview>()
  const history = ref<Change[]>(), historyPage = ref(1), readingHistory = ref(false)
  const problem = computed(() => {
    for (const [id, edit] of edits) {
      const row = originals.get(id)!
      const detail = editProblem(row,edit)
      if (detail) return row.name + ' · ' + detail
    }
    return ''
  })
  let ticket = 0, detailTicket = 0, revision = 0, historyTicket = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let checkTimer: ReturnType<typeof setTimeout> | undefined
  let ready: Patch | undefined
  let pending: Promise<void> | undefined
  let alive = true
  function collapse() {
    detailTicket++
    expanded.value = undefined
    details.value = undefined
    detailError.value = ''
    loadingDetail.value = false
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
        if (edits.has(row.id) && row.version !== edits.get(row.id)?.version) conflict.value = true
      }
      if (mode.value && modeVersion.value !== result.modeVersion) conflict.value = true
      if (!result.rows.length && result.total && page.value > Math.ceil(result.total/10)) {
        page.value = Math.ceil(result.total/10)
        await load()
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
  onBeforeUnmount(() => {
    alive=false
    clearTimeout(timer)
    clearTimeout(checkTimer)
    ticket++; detailTicket++; revision++; historyTicket++
    stepUp.onCancel()
  })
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
        if (edits.has(row.id)) conflict.value = true
        Object.assign(row, { ...detail, items: undefined })
      }
      details.value = detail
    } catch (e) {
      if (id === detailTicket) detailError.value = message(e)
    } finally {
      if (id === detailTicket) loadingDetail.value = false
    }
  }
  function update(row: CatalogRow, patch: ChangeFields) {
    if (saving.value) return
    const original = originals.get(row.id) ?? { ...row, items: undefined }
    const edit = normalizeEdit(original, edits.get(row.id), patch)
    if (!edit) { undo(row.id); return }
    originals.set(row.id, original)
    edits.set(row.id, edit)
    changed()
  }
  function updateRule(row: CatalogRow, rule: Rule) {
    const rules = changedRules(originals.get(row.id) ?? row, edits.get(row.id)?.rules, rule)
    update(row, {rules})
  }
  function setMode(value: Allocation) {
    if (saving.value) return
    mode.value = value === data.value.mode ? undefined : value
    modeVersion.value = data.value.modeVersion || ''
    changed()
  }
  function clear() {
    mode.value = undefined
    edits.clear()
    originals.clear()
    reason.value = ''
    conflict.value = false
    changed()
  }
  function undo(id?: number) {
    if (saving.value) return
    if (id == null) { clear(); return }
    edits.delete(id)
    originals.delete(id)
    if (!count.value) conflict.value = false
    changed()
  }
  function failed(e: unknown) {
    if (isStepUpCancelled(e)) return
    actionError.value = message(e)
    if ((e as {status?:number}).status === 409 && /变化|重新读取|版本/.test(actionError.value)) conflict.value = true
  }
  function changed() {
    revision++
    clearTimeout(checkTimer)
    pending = undefined
    ready = undefined
    impact.value = undefined
    actionError.value = ''
    status.value = ''
    checking.value = !!count.value && !problem.value && !conflict.value
    if (checking.value) checkTimer = setTimeout(check, 240)
  }
  watch(reason, () => { if (!saving.value && count.value) changed() }, {flush:'sync'})
  // Preview is read-only. Ignore out-of-order responses, and use only the
  // exact request that produced the displayed impact when submitting.
  function check(): Promise<void> {
    clearTimeout(checkTimer)
    if (pending) return pending
    if (!count.value || problem.value || conflict.value) { checking.value=false; return Promise.resolve() }
    const current = revision
    const patch: Patch = {
      operation: crypto.randomUUID(),
      reason: reason.value.trim() || (global ? '调整全局分组供货' : props.admin ? '调整代理分组授权与拿货价' : '调整分组上架与定价'),
      edits: JSON.parse(JSON.stringify([...edits.values()])) as Edit[]
    }
    if (mode.value) { patch.mode = mode.value; patch.modeVersion = modeVersion.value }
    checking.value = true
    actionError.value = ''
    pending = panel<Preview>(url + '/preview', 'POST', {patch}).then(result => {
      if (current !== revision) return
      if (!result?.token || !Array.isArray(result.changes)) throw new Error('影响范围读取失败，请重试。')
      impact.value = result
      ready = patch
    }).catch(e => { if (current === revision) failed(e) }).finally(() => {
      if (current === revision) { pending = undefined; checking.value = false }
    })
    return pending
  }
  async function rebase() {
    if (saving.value) return
    saving.value = true
    try {
      await load()
      if (error.value) throw new Error(error.value)
      const items = new Map<number,CatalogRow>()
      for (const id of edits.keys()) items.set(id, await getItems(id))
      for (const [id,row] of items) {
        originals.set(id,row)
        edits.get(id)!.version = row.version
      }
      modeVersion.value = data.value.modeVersion || ''
      conflict.value = false
      changed()
      status.value = '已更新基础价格，保留了本次修改。'
    } catch (e) { actionError.value = message(e) }
    finally { saving.value = false }
  }
  async function save() {
    if (!count.value || saving.value || conflict.value || problem.value || checking.value || !ready || !impact.value) return
    const patch = writePatch(ready, impact.value)
    saving.value = true
    actionError.value = ''
    try {
      const send = () => panel<Preview>(url, 'PATCH', {patch})
      if (props.admin) await stepUp.run(send)
      else await send()
      if (!alive) return
      clear()
      clearSelection()
      historyTicket++
      readingHistory.value = false
      history.value = undefined
      status.value = '已保存'
      await load()
    } catch (e) { if (alive) failed(e) } finally { saving.value = false }
  }
  async function showHistory(p = 1) {
    if (readingHistory.value) return
    const id = ++historyTicket
    readingHistory.value = true
    try {
      const rows = await panel<Change[]>(url + '/changes?page=' + p)
      if (id===historyTicket) { history.value=rows; historyPage.value=p }
    } catch (e) { failed(e) } finally { if (id===historyTicket) readingHistory.value=false }
  }
  // No browser confirmation or autosave when leaving the page. Keep the
  // active tenant stable during an in-flight save (including admin TOTP).
  onBeforeRouteLeave(() => !saving.value)
  onBeforeRouteUpdate(() => !saving.value)
  return {global,page,data,loading,error,load,reset,providers,filter,expanded,details,expand,detailError,loadingDetail,
    selected,checked,partial,toggle,togglePage,clearSelection,mode,setMode,reason,edits,originals,update,updateRule,count,
    conflict,rebase,undo,impact,save,saving,actionError,history,historyPage,readingHistory,showHistory,stepUp,problem,checking,status,check}
}
