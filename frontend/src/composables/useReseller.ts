import { computed, reactive, shallowRef, ref } from 'vue'
import { apiClient } from '@/api/client'
import { buildApiUrl } from '@/api/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { MAIN_RECHARGE_MENU, resellerRechargeUrl } from '@/utils/resellerRecharge'

export interface Brand { name: string; logo: string; announcement: string; qq: string; wechat: string; email: string; rechargeUrl?: string; applicationReason?: string }
export type Status = 'active' | 'paused' | 'sealed'
export interface Site { mode: 'main' | 'tenant' | 'unbound' | 'unavailable'; enabled?: boolean; target?: string; brand?: Brand; owner?: string; tenant?: number; status?: Status }
export interface Domain { host: string; status: 'pending' | 'issuing' | 'active'; bound: string; expires: string; token: string }
export interface Price { id: number; name: string; platform: string; take: number; retail: number; weekly: number; available: boolean; priced: boolean; listed: boolean; listing: 'listed' | 'pending' | 'unlisted' }
export interface Code { id: number; code: string; face: number; batch: string; issued: string; allocated: number; state: 'stock' | 'redeemed' | 'void'; customer: string; used: string }
export interface Debit { id: number; time: string; request: string; user: number; customer: string; official: number; model: string; take: number | null; retail: number | null; debit: number; cost: number; margin: number; unit: string; spec: string; quantity?: string; version?: string; kind: 'amount' | 'rate'; grantConsumed: number; ownerDebit: number }
export interface Redemption { id: number; time: string; user: number; customer: string; value: number; code: string }
export interface Fund { id: number; time: string; action: 'open' | 'transfer' | 'withdraw'; amount: number; method: string; status: 'completed' | 'paid' | 'pending' | 'rejected'; handled: string | null; remark: string }
export interface Customer { id: number; email: string; name: string; joined: string; balance: number; grantOutstanding: number; recharged: number; status: string; keys: number; requests: number; spent: number; lastActive: string | null; lastLogin: string | null; notes: string; signupSource: string; totp: boolean; concurrency: number; rpm: number }
export interface Summary {
  id: number; ownerId: number; name: string; email: string; brandName: string; domain: string; status: Status; manualStatus: Status; opened: string
  balance: number; minimum: number; prepaid: number; distribution: number; monthlyDistribution: number; pending: number; lowStock: number
  daily: number; customers: number; added: number; todayUsage: number; todayDebit: number
}
export interface Tenant extends Summary {
  fee: number; method: string; domains: Domain[]; brand: Brand
  groups: Price[]; redemptions: Redemption[]; usage: Debit[]; codes: Code[]; funds: Fund[]; clients: Customer[]
  changes: { group: string; before: number; after: number; time: string }[]
}
export interface Stats { id: number; name: string; domain: string; customers: number; requests: number; debit: number; distributed: number; issued: number; redeemed: number }
export interface Account { balance: number; fee: number; minimum: number; groups?: Price[]; tenant: Tenant | null }
export const site = reactive<Site>({ mode: 'unavailable' })
export const isStorefront = computed(() => site.mode === 'tenant')
export const storefrontRechargeUrl = computed(() => isStorefront.value ? resellerRechargeUrl(site.brand?.rechargeUrl ?? '') : '')
export const hasPanel = computed(() => site.mode === 'main' && site.enabled === true)

export async function initResellerSite() {
  try {
    const response = await fetch(buildApiUrl('/reseller/site'), { signal: AbortSignal.timeout(8000), cache: 'no-store' })
    if (!response.ok || !response.headers.get('content-type')?.includes('application/json')) throw new Error()
    const result = await response.json()
    if (!['main', 'tenant', 'unbound'].includes(result?.data?.mode)) throw new Error()
    Object.assign(site, result.data)
  } catch {
    site.mode = 'unavailable'
  }
}

export async function panel<T>(path: string, method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE' = 'GET', data?: unknown): Promise<T> {
  if (!hasPanel.value) throw new Error('请在主站管理代理业务。')
  const url = path.startsWith('/admin/') ? '/admin/resellers' + path.slice(6) : '/reseller' + path
  const response = await apiClient.request<T>({ url, method, data })
  return response.data
}

const current = shallowRef<Account | null>(null)
const userId = ref<number>()
const loadError = ref('')
let loading: Promise<void> | null = null
let revision = 0
const identity = shallowRef<{ user: number; tenant?: number }>()
let identityRevision = 0

export function useReseller() {
  const auth = useAuthStore()
  const app = useAppStore()
  const account = computed(() => auth.user?.id === userId.value ? current.value : null)
  const tenant = computed(() => account.value?.tenant ?? null)
  const shopId = computed(() => identity.value?.user === auth.user?.id ? identity.value?.tenant : undefined)
  async function loadIdentity(force = false) {
    const id = auth.user?.id
    if (!hasPanel.value || !id) return
    if (!force && identity.value?.user === id) return
    const ticket = ++identityRevision
    loadError.value = ''
    try {
      const result = await panel<{ tenant: { id: number } | null }>('/summary')
      if (ticket !== identityRevision || id !== auth.user?.id) return
      identity.value = { user: id, tenant: result.tenant?.id }
      if (result.tenant?.id !== current.value?.tenant?.id || userId.value !== id) current.value = null
    } catch (e) {
      if (ticket === identityRevision) {
        identity.value = undefined
        loadError.value = (e as Error).message || '未能读取代理身份。'
      }
    }
  }
  const recharge = computed(() => {
    const settings = app.cachedPublicSettings
    const center = settings?.custom_menu_items?.find(item =>
      item.visibility === 'user' && item.id === MAIN_RECHARGE_MENU && resellerRechargeUrl(item.url)
    )
    if (center) return '/custom/' + center.id
    return settings?.payment_enabled && !settings.payment_balance_disabled ? '/purchase' : '/redeem'
  })

  function load(force = false) {
    const id = auth.user?.id
    if (!hasPanel.value || !id) return Promise.resolve()
    if (userId.value !== id) {
      userId.value = id
      current.value = null
      loading = null
    }
    if (loading) return loading
    if (current.value && !force) return Promise.resolve()
    loadError.value = ''
    const version = ++revision
    loading = panel<Account>('/me').then(value => {
      if (version === revision && id === auth.user?.id) current.value = value
    }).catch(err => {
      if (version === revision) loadError.value = err.message || '未能读取代理信息。'
    }).finally(() => { if (version === revision) loading = null })
    return loading
  }

  async function change(path: string, method: 'POST' | 'PUT' | 'DELETE', body?: unknown) {
    const id = auth.user?.id
    const result = path === '/unlock' ? await panel<Account>(path, 'POST', body ?? {})
      : { ...account.value!, tenant: await panel<Tenant>(path, method, body) }
    if (id !== auth.user?.id) return
    revision++
    loading = null
    loadError.value = ''
    current.value = result
    if (id) identity.value = {user: id, tenant: result.tenant?.id}
    if (path === '/unlock' || path === '/funds') void auth.refreshUser().catch(() => app.showWarning('请刷新页面查看最新余额。'))
  }
  return { account, tenant, shopId, loadIdentity, recharge, load, loadError, change }
}
