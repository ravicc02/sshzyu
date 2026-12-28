import { computed, reactive, ref } from 'vue'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { resellerRechargeUrl } from '@/utils/resellerRecharge'

export interface Brand { name: string; logo: string; announcement: string; qq: string; wechat: string; email: string; rechargeUrl?: string }
export type Status = 'active' | 'paused' | 'sealed'
export interface Site { mode: 'off' | 'main' | 'demo' | 'tenant' | 'unbound'; target?: string; brand?: Brand; owner?: string; tenant?: string; status?: Status }
export interface Domain { host: string; status: 'pending' | 'issuing' | 'active'; bound: string; expires: string; token: string }
export interface Price { id: number; name: string; platform: string; take: number; retail: number; weekly: number; available: boolean }
export interface Code { code: string; face: number; batch: string; issued: string; allocated: string; state: 'stock' | 'sold' | 'redeemed' | 'void'; customer: string; used: string; redeemedTenant: string }
export interface Debit { id: number; time: string; user: number; customer: string; official: number; model: string; take: number; debit: number; retailCost: number; prepaidConsumed: number; margin: number }
export interface Redemption { time: string; user: number; customer: string; value: number; code: string }
export interface Summary {
  id: string; name: string; email: string; brandName: string; domain: string; status: Status; manualStatus: Status; opened: string
  balance: number; minimum: number; spendable: number; prepaid: number; distribution: number; monthlyDistribution: number; coverage: number | null; daily: number; customers: number; added: number
  todayUsage: number; todayDebit: number
}
export interface Tenant extends Summary {
  fee: number; method: string; domains: Domain[]; brand: Brand; priced: boolean
  groups: Price[]; redemptions: Redemption[]; usage: Debit[]; codes: Code[]
  credits: {time: string; value: number; note: string}[]
  clients: {id: number; email: string; joined: string; balance: number}[]
  changes: {group: string; before: number; after: number; time: string}[]
}
export interface Stats extends Summary { requests: number; debit: number; distributed: number; issued: number; redeemed: number }
interface Account { balance: number; fee: number; minimum: number; tenant: Tenant | null }
export const site = reactive<Site>({ mode: 'off' })
export const isStorefront = computed(() => site.mode === 'tenant')
export const storefrontRechargeUrl = computed(() => isStorefront.value ? resellerRechargeUrl(site.brand?.rechargeUrl ?? '') : '')
export const isPreview = computed(() => isStorefront.value || site.mode === 'demo')
export const hasPanel = computed(() => site.mode === 'main' || site.mode === 'demo')

// The opt-in simulator has no production endpoint. Detect it before the router
// loads the first page so an unknown shop never renders the main site's login.
export async function initResellerSite() {
  const host = location.hostname
  const shop = host.endsWith('.localhost')
  if (!shop && host !== 'localhost' && host !== '127.0.0.1') return
  try {
    const response = await fetch('/__reseller/site', { signal: AbortSignal.timeout(2500), cache: 'no-store' })
    if (!response.ok || !response.headers.get('content-type')?.includes('application/json')) throw new Error()
    const result = await response.json()
    if (!result?.data?.mode) throw new Error()
    Object.assign(site, result.data)
  } catch {
    site.mode = shop ? 'unbound' : 'off'
  }
}

export async function panel<T>(path: string, method: 'GET' | 'POST' | 'PUT' | 'DELETE' = 'GET', data?: unknown): Promise<T> {
  if (!hasPanel.value) throw new Error('本地预览服务未开启。')
  const response = await apiClient.request<T>({ baseURL: '/__reseller', url: path, method, data })
  return response.data
}

const current = ref<Account | null>(null)
const userId = ref<number>()
const loadError = ref('')
let loading: Promise<void> | null = null
let revision = 0

export function useResellerMock() {
  const auth = useAuthStore()
  const app = useAppStore()
  const account = computed(() => auth.user?.id === userId.value ? current.value : null)
  const tenant = computed(() => account.value?.tenant ?? null)
  const recharge = computed(() => site.mode === 'demo' ? 'http://127.0.0.1:' + location.port + '/redeem'
    : app.cachedPublicSettings?.payment_enabled && !app.cachedPublicSettings.payment_balance_disabled ? '/purchase' : '/redeem')

  function load(force = false) {
    const id = auth.user?.id
    if (!hasPanel.value || !id || auth.isAdmin) return Promise.resolve()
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
    const result = path === '/unlock' ? await panel<Account>(path, 'POST')
      : { ...account.value!, tenant: await panel<Tenant>(path, method, body) }
    if (id !== auth.user?.id) return
    revision++
    loading = null
    loadError.value = ''
    current.value = result
  }
  return { account, tenant, recharge, load, loadError, change }
}
