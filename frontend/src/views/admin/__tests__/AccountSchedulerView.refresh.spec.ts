import { flushPromises, shallowMount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import AccountSchedulerView from '../AccountSchedulerView.vue'

const { getOverview } = vi.hoisted(() => ({ getOverview: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { accountScheduler: { getOverview } } }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
const emptyOverview = { groups: [], recent_probes: [], total_accounts: 0, available_accounts: 0, enabled_groups: 0, tested_groups: 0 }
const mountView = () => shallowMount(AccountSchedulerView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
let wrapper: ReturnType<typeof mountView> | undefined
let hidden: boolean
beforeEach(() => {
 vi.useFakeTimers(); hidden = false
 vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden)
 getOverview.mockReset().mockResolvedValue(emptyOverview)
})
afterEach(() => { wrapper?.unmount(); wrapper = undefined; vi.useRealTimers(); vi.restoreAllMocks() })

describe('account scheduler background refresh', () => {
 it('pauses requests in a hidden tab and refreshes immediately when visible', async () => {
  wrapper = mountView(); await flushPromises(); expect(getOverview).toHaveBeenCalledTimes(1)
  hidden = true; document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(60000); expect(getOverview).toHaveBeenCalledTimes(1)
  hidden = false; document.dispatchEvent(new Event('visibilitychange')); await flushPromises()
  expect(getOverview).toHaveBeenCalledTimes(2)
 })
 it('does not overlap focus, visibility and timer requests', async () => {
  let finish!: (value: typeof emptyOverview) => void
  getOverview.mockReturnValue(new Promise(resolve => { finish = resolve }))
  wrapper = mountView()
  window.dispatchEvent(new Event('focus')); document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(30000); expect(getOverview).toHaveBeenCalledTimes(1)
  finish(emptyOverview); await flushPromises()
  await vi.advanceTimersByTimeAsync(15000); expect(getOverview).toHaveBeenCalledTimes(2)
 })
 it('removes timers and listeners when the page is closed', async () => {
  wrapper = mountView(); await flushPromises(); wrapper.unmount(); wrapper = undefined
  window.dispatchEvent(new Event('focus')); document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(60000); expect(getOverview).toHaveBeenCalledTimes(1)
 })
})

describe('account scheduler current-group membership', () => {
 const row = (id: number, group_id: number, name: string) => ({
  id, group_id, name, platform: 'openai', credential_type: 'apikey', oauth: false,
  status: 'active', schedulable: true,
  available: true, availability_reason: '', testable: true, dispatch_count: 0,
  active_dispatches: 0, sample_count: 0, pass_count: 0, degraded_count: 0,
  error_count: 0, latest_status: '', average_latency_ms: 0, rank: id, score: 1,
  score_weight: 0, degradation_factor: 0.5, lowest_degradation: false
 })
 const group = (id: number, accounts: unknown[]) => ({
  id, name: `分组${id}`, platform: 'openai', degradation_supported: true, status: 'active',
  degradation_enabled: false, degradation_factor_enabled: true, interval_seconds: 600,
  test_model: '', test_reasoning_effort: 'medium', score_max: 10, model_candidates: [],
  oauth_first: false, accounts
 })
 const overview = {
  ...emptyOverview, advanced_enabled: true, total_accounts: 2, available_accounts: 2,
  generated_at: '2026-12-24T00:00:00Z',
  groups: [
   // 账号 11 已移出分组 1（group_id 指向分组 2），不得残留在分组 1 列表/探测记录中
   group(1, [row(10, 1, '在组账号'), row(11, 2, '已移出账号')]),
   group(2, [row(11, 2, '已移出账号')])
  ],
  recent_probes: [
   { id: 1, account_id: 10, account_name: '在组账号', group_id: 1, model: 'm', reasoning_effort: 'medium', status: 'pass', response_text: 'ok', error_message: '', latency_ms: 1, checked_at: '2026-12-24T00:00:00Z' },
   { id: 2, account_id: 11, account_name: '已移出账号', group_id: 1, model: 'm', reasoning_effort: 'medium', status: 'pass', response_text: 'ok', error_message: '', latency_ms: 1, checked_at: '2026-12-24T00:00:00Z' }
  ]
 }

 it('shows only current-group accounts and probes, and refreshes on group switch', async () => {
  getOverview.mockResolvedValue(overview)
  wrapper = mountView(); await flushPromises()
  expect(wrapper.text()).toContain('在组账号')
  expect(wrapper.text()).not.toContain('已移出账号')
  expect(getOverview).toHaveBeenCalledTimes(1)

  const select = wrapper.get('select[aria-label="选择调度分组"]')
  await select.setValue('2'); await flushPromises()
  // 切换分组立即刷新，不等轮询
  expect(getOverview).toHaveBeenCalledTimes(2)
  expect(wrapper.text()).toContain('已移出账号')
  expect(wrapper.text()).not.toContain('在组账号')
 })
})
