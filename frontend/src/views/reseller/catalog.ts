import type { Summary } from '@/composables/useReseller'

export type Unit = 'token' | 'image' | 'request' | 'second'
export type Scope = 'all' | 'selected' | 'off'
export type Allocation = 'inherit' | 'selected'
export type Access = 'append' | 'exclude' | 'inherit' | 'select' | 'withdraw'
export type Kind = 'follow' | 'percent' | 'multiplier' | 'add' | 'fixed' | 'clear' | 'legacy'
export interface Rule { unit: Unit; model?: string; spec?: string; kind: Kind; value: string }
export interface Item {
  model: string; alias?: string; unit: Unit; spec?: string; provider: string; capability: string
  source: string; base?: string; tokenPrices?: Record<string, string>; issue?: string
  take?: string; price?: string; margin?: string; markup?: string; rule: Rule
}
export interface CatalogRow {
  id: number; name: string; platform: string; exclusive: boolean; scope?: Scope
  providers: string[]; capabilities: string[]; units: Unit[]; models: number; granted?: number; published?: number
  nominees?: number[]; authorized: boolean; nominated?: boolean; selected?: boolean; excluded?: boolean
  mainAllowed?: boolean; siteOnly?: boolean; take: string; takeSource: string; retail: string; legacy: string
  priced: boolean; listed: boolean; status: string; customers: number; rules: Rule[]; version: string; issue?: string; items?: Item[]
}
export interface CatalogPage {
  rows: CatalogRow[]; total: number; counts: Record<string, number>; providers: string[]; mode?: Allocation; modeVersion?: string
}
export interface CatalogProps { admin?: boolean; tenantId?: number; tenants?: Summary[]; compact?: boolean }
export interface Edit {
  group: number; version: string; scope?: Scope; nominees?: number[]; append?: number[]; access?: Access; siteOnly?: boolean
  take?: string; providers?: string[]; capabilities?: string[]; listing?: boolean; confirmZero?: boolean; rules?: Rule[]
}
export interface Patch { operation: string; reason: string; edits: Edit[]; preview?: string; mode?: Allocation; modeVersion?: string }
export interface GroupState {
  authorized: boolean; listed: boolean; nominated: boolean; selected: boolean; excluded: boolean; siteOnly: boolean
  mode: Allocation; scope: Scope; take: string; takeSource: string; retail: string; legacy: string; rules: Rule[]
}
export interface Impact {
  tenant: number; group: number; name: string; before: GroupState; after: GroupState
  keys: number; prices: number; customers: number; paused: number; tasks: number; zeroMargin?: number
}
export interface Preview {
  added: number; withdrawn: number; listed: number; keys: number; prices: number; customers: number
  tasks: number; paused: number; zeroMargin?: number; changes: Impact[]; token: string
}
export interface Change {
  id: number; time: string; actor: number; tenant?: number; group?: string; groupId?: number
  action: string; reason: string; before: Partial<GroupState> | string; after: Partial<GroupState & Edit> | string
}
export const unitNames: Record<Unit, string> = { token: 'Token', image: '每张', request: '每次', second: '每秒' }
export const units = Object.keys(unitNames) as Unit[]
export const capabilities: Record<string,string> = { text: '大模型', image: '生图', video: '视频' }
export const scopeNames: Record<Scope,string> = { all: '所有代理', selected: '指定代理', off: '停止供货' }
export const modeNames: Record<Allocation,string> = { inherit: '跟随全局', selected: '仅选定分组' }
export const accessNames: Record<Access,string> = { append: '追加授权', exclude: '排除', inherit: '恢复继承', select: '选定分组', withdraw: '撤回' }
export const statusNames: Record<string,string> = { ...scopeNames, listed: '已上架', pending: '待上架', unlisted: '已下架', denied: '未授权', issue: '需处理' }
export const sources: Record<string,string> = { group:'分组默认', catalog:'目录默认', tenant:'单代理覆盖', legacy:'兼容旧拿货价', group_image:'分组图片价', group_video:'分组视频价', base_image:'基础图片价',base_video:'基础视频价',channel:'渠道价卡',litellm:'基础价卡',fallback:'基础价卡' }
export const kinds: Record<Kind,string> = { follow:'跟随拿货', percent:'动态加价 %', multiplier:'固定倍率', add:'单位加额', fixed:'固定单价', clear:'清除覆盖', legacy:'兼容原倍率' }
export const components: Record<string,string> = {input:'输入',output:'输出',cacheRead:'缓存读取',cacheWrite:'缓存写入',imageInput:'图片输入',imageOutput:'图片输出'}
export const brandOrder = ['Claude','GPT','Gemini','Grok','豆包']
export const perUnit = (unit: string) => ({ token:'Token', image:'张', request:'次', second:'秒', mixed:'多项', legacy:'旧倍率', other:'其他' }[unit] ?? unit)
export const tag = (value?: string) => value?.trim().toLowerCase() ?? ''
export function sameTarget(a: Pick<Rule, 'model'|'spec'|'unit'>, b: Pick<Rule, 'model'|'spec'|'unit'>) {
  return a.unit === b.unit && tag(a.model) === tag(b.model) && tag(a.spec) === tag(b.spec)
}
export function mergeRule(rules: Rule[], rule: Rule): Rule[] {
  return [...rules.filter(r => !sameTarget(r, rule)), { ...rule, model: tag(rule.model), spec: tag(rule.spec) }]
}
export function ruleText(rule: Rule) {
  switch (rule.kind) {
    case 'percent': return '动态 +' + trimPrice(rule.value) + '%'
    case 'add': return '加 $' + trimPrice(rule.value) + ' / ' + perUnit(rule.unit)
    case 'fixed': return '固定 ' + amount(rule.value, rule.unit)
    case 'multiplier': case 'legacy': return kinds[rule.kind] + ' ' + amount(rule.value, 'token')
    default: return kinds[rule.kind]
  }
}
export function accessText(row: CatalogRow) {
  if (row.scope === 'off') return '已停供'
  if (row.excluded) return '已排除'
  if (row.authorized) return row.siteOnly ? '仅子站特批' : row.nominated || row.selected ? '单独下发' : '继承全局'
  if (row.scope === 'selected' && !row.nominated) return '不在指定名单'
  if (!row.mainAllowed && !row.siteOnly) return '主站权限受限'
  return '未选定'
}
export function trimPrice(v?: string | number | null) {
  if (v == null || v === '') return '—'
  const value = String(v)
  return value.includes('.') ? value.replace(/0+$/, '').replace(/[.]$/, '') : value
}
export function amount(v: string | number | null | undefined, unit: Unit) {
  if (v == null || v === '') return '—'
  return unit === 'token' ? trimPrice(v)+'×' : '$'+trimPrice(v)+' / '+perUnit(unit)
}

// Integer decimal arithmetic keeps the live display independent of floating
// point rounding. The server rechecks the current price at save time.
const scale = 10n ** 10n
function scaled(v?: string) {
  if (!v || v.length > 32 || !/^[0-9]+(?:[.][0-9]{1,10})?$/.test(v)) return null
  const [whole, fraction = ''] = v.split('.')
  return BigInt(whole) * scale + BigInt(fraction.padEnd(10, '0'))
}
function decimal(n: bigint) {
  const sign = n < 0n ? '-' : ''
  const abs = n < 0n ? -n : n
  return sign + trimPrice(String(abs / scale) + '.' + String(abs % scale).padStart(10, '0'))
}
export function tokenPrice(value: string, multiplier: string) {
  const v = scaled(value), m = scaled(multiplier)
  return v == null || m == null ? '—' : decimal((v * m + scale / 2n) / scale)
}
export function project(take: string | undefined, rule: Rule) {
  const base = scaled(take)
  const v = scaled(rule.kind === 'follow' ? '0' : rule.value)
  if (base == null || v == null || rule.kind === 'clear') return null
  let price = v
  if (rule.kind === 'follow') price = base
  if (rule.kind === 'percent') {
    price = (base * (100n * scale + v) + 50n * scale) / (100n * scale)
    if (rule.unit === 'token') price = ((price + 500000n) / 1000000n) * 1000000n
  }
  if (rule.kind === 'add') price = base + v
  const delta = price - base
  const markup = base === 0n ? '—' : trimPrice((Number(delta * 1000000n / base) / 10000).toFixed(2)) + '%'
  return { price: decimal(price), margin: decimal(delta), markup, below: delta < 0n }
}
export function effectiveRule(row: CatalogRow, changes: Rule[] | undefined, unit: Unit, model = '', spec = ''): Rule {
  let rules = row.rules ?? []
  for (const r of changes ?? []) rules = r.kind === 'clear' ? rules.filter(x => !sameTarget(x, r)) : mergeRule(rules, r)
  return rules.find(r => sameTarget(r, { unit, model, spec }))
    ?? rules.find(r => sameTarget(r, { unit, model }))
    ?? rules.find(r => sameTarget(r, { unit }))
    ?? { unit, kind: row.legacy === row.take && !row.priced ? 'follow' : 'legacy', value: row.legacy }
}
