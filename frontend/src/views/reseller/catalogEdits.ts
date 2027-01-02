import { mergeRule, sameTarget, tag, trimPrice } from './catalog'
import type { Access, Allocation, CatalogRow, Edit, Patch, Preview, Rule, Scope, Unit } from './catalog'

export type ChangeFields = Omit<Edit, 'version' | 'group'>
export const sameSet = <T>(a: T[], b: T[]) => a.length === b.length && a.every(x => b.includes(x))
export const normalizedAmount = (value: string) => value.trim().replace(/^[.]/, '0.').replace(/^0+(?=[0-9])/, '')
export const validAmount = (value: string) => /^(0|[1-9][0-9]{0,5})([.][0-9]{1,10})?$/.test(value)
export const validRate = (value: string) => validAmount(value) && Number(value) > 0 && (trimPrice(value).split('.')[1]?.length || 0) <= 4

export function changedRules(row: CatalogRow, current: Rule[] = [], next: Rule) {
  const original = row.rules.find(r => sameTarget(r, next))
  const restored = next.kind === 'clear' ? !original : original && next.kind === original.kind && trimPrice(next.value) === trimPrice(original.value)
  const result = restored || next.kind === 'legacy'
    ? current.filter(r => !sameTarget(r, next))
    : mergeRule(current, next)
  return result.length ? result : undefined
}

// Each checkbox mirrors business state. A batch selection is never a sale.
export function accessEnabled(row: CatalogRow, mode: Allocation | undefined, access?: Access) {
  if (row.scope === 'off') return false
  if (access === 'append' || access === 'select') return true
  if (access === 'withdraw' || access === 'exclude') return false
  if (access === 'inherit' || mode === 'inherit') {
    return (access === 'inherit' || !row.excluded) && mode !== 'selected' &&
      (row.scope === 'all' || !!row.nominated) && !!(row.mainAllowed || row.siteOnly)
  }
  // Switching into selected mode keeps the current authorized set.
  return row.authorized
}
export function changeAccess(row: CatalogRow, mode: Allocation | undefined, enabled: boolean): ChangeFields {
  if (enabled === accessEnabled(row,mode)) return { access: undefined, siteOnly: undefined }
  if (!enabled) return { access: mode === 'selected' ? 'inherit' : 'exclude', siteOnly: undefined }
  const append = (row.scope === 'selected' && !row.nominated) || !(row.mainAllowed || row.siteOnly)
  return { access: append ? 'append' : mode === 'selected' ? 'select' : 'inherit', siteOnly: undefined }
}
export function changeScope(row: CatalogRow, scope: Scope, nominees = row.nominees || []): ChangeFields {
  const changed = scope !== row.scope || (scope === 'selected' && !sameSet(nominees, row.nominees || []))
  return { scope: changed ? scope : undefined, nominees: changed && scope === 'selected' ? nominees : undefined, append: undefined, siteOnly: undefined }
}
export function ruleLabel(kind: Rule['kind'] | 'convert', unit: Unit) {
  const count = ({ token: 'Token', image:'每张', request:'每次', second:'每秒' })[unit]
  return { follow:'跟随拿货', percent:'动态加价', multiplier:'固定倍率', convert:'加价转固定倍率', add:count+'加额', fixed:count+'固定售价', clear:'恢复默认', legacy:'原倍率' }[kind]
}
export function normalizeEdit(row: CatalogRow, previous: Edit | undefined, patch: ChangeFields): Edit | undefined {
  const edit: Edit = { group:row.id, version:row.version, ...previous, ...patch }
  if (edit.listing === row.listed) delete edit.listing
  if (edit.access !== 'append' && !edit.append && !edit.nominees) delete edit.siteOnly
  if (!edit.siteOnly) delete edit.siteOnly
  if (edit.rules?.length === 0) delete edit.rules
  if (edit.take !== undefined && edit.take !== '' && validRate(edit.take) &&
      row.takeSource === 'tenant' && trimPrice(row.take) === trimPrice(edit.take)) delete edit.take
  for (const key of Object.keys(edit) as (keyof Edit)[]) if (edit[key] === undefined) delete edit[key]
  return Object.keys(edit).length > 2 ? edit : undefined
}
export function editProblem(row: CatalogRow, edit: Edit) {
  if (edit.take != null && edit.take !== '' && !validRate(edit.take)) return '拿货倍率须大于零，最多四位小数。'
  if (edit.scope === 'selected' && !edit.nominees?.length) return '请勾选指定代理，或选择停止供货。'
  if (edit.access === 'append' && !row.mainAllowed && !row.siteOnly && !edit.siteOnly) return '请勾选仅子站授权。'
  for (const rule of edit.rules || []) {
    if (rule.kind === 'clear' || rule.kind === 'follow') continue
    if (!validAmount(rule.value)) return '请填写有效的非负数值。'
    if (rule.kind === 'multiplier' && !validRate(rule.value)) return '零售倍率须大于零，最多四位小数。'
    if (rule.kind === 'multiplier' && Number(rule.value) < Number(row.take)) return '零售倍率低于拿货倍率。'
  }
  return ''
}
export function writePatch(patch: Patch, impact: Preview): Patch {
  // Only the explicit, labelled save action can supply zero-margin consent.
  const zero = new Set(impact.changes.filter(c => c.zeroMargin).map(c => c.group))
  return { ...patch, preview: impact.token, edits: patch.edits.map(edit => edit.listing && zero.has(edit.group)
    ? {...edit, confirmZero:true} : edit) }
}
export function targetRule(row: CatalogRow, edit: Edit | undefined, unit:Unit, model = '', spec = '') {
  const key = {unit, model: tag(model), spec: tag(spec)}
  const change = edit?.rules?.find(r => sameTarget(r,key))
  if (change) return change.kind === 'clear' ? undefined : change
  return row.rules.find(r => sameTarget(r,key))
}
