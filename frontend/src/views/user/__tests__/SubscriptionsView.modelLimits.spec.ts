import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'

const { getMySubscriptions, push } = vi.hoisted(() => ({
  getMySubscriptions: vi.fn(),
  push: vi.fn()
}))

vi.mock('@/api/subscriptions', () => ({ default: { getMySubscriptions } }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), cachedPublicSettings: null })
}))
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${Object.values(params).join('/')}` : key,
    locale: { value: 'en-US' }
  })
}))

function subscription(overrides: Record<string, unknown> = {}) {
  return {
    id: 1,
    user_id: 7,
    group_id: 3,
    status: 'active',
    starts_at: '2026-01-01T00:00:00Z',
    expires_at: '2099-01-01T00:00:00Z',
    daily_usage_usd: 4,
    weekly_usage_usd: 10,
    monthly_usage_usd: 20,
    daily_usage_tokens: 0,
    weekly_usage_tokens: 0,
    monthly_usage_tokens: 0,
    daily_usage_requests: 0,
    weekly_usage_requests: 0,
    monthly_usage_requests: 0,
    daily_window_start: null,
    weekly_window_start: null,
    monthly_window_start: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    group: {
      id: 3,
      name: 'Pro 套餐',
      description: null,
      platform: 'openai',
      rate_multiplier: 1,
      daily_limit_usd: 10,
      weekly_limit_usd: null,
      monthly_limit_usd: 100,
      daily_token_limit: null,
      weekly_token_limit: null,
      monthly_token_limit: null,
      daily_request_limit: null,
      weekly_request_limit: null,
      monthly_request_limit: null,
      peak_rate_enabled: false
    },
    model_limits: [
      {
        model: 'gpt-5',
        daily_limit: 5,
        weekly_limit: null,
        monthly_limit: 50,
        daily_usage: 4.5,
        weekly_usage: 9,
        monthly_usage: 10
      },
      {
        model: 'acme-turbo-1',
        daily_limit: 2,
        weekly_limit: null,
        monthly_limit: null,
        daily_usage: 0,
        weekly_usage: 0,
        monthly_usage: 0
      }
    ],
    ...overrides
  }
}

function mountView() {
  return mount(SubscriptionsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Icon: true
      }
    }
  })
}

beforeEach(() => {
  vi.clearAllMocks()
})

describe('user SubscriptionsView model limits', () => {
  it('shows base limits, then model limits with logos, usage and progress', async () => {
    getMySubscriptions.mockResolvedValue([subscription()])
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    // Base limits area
    expect(text).toContain('userSubscriptions.baseLimits')
    expect(text).toContain('$4.00 / $10.00')
    // Model limits entry expanded by default, provider logos + labels
    expect(wrapper.find('[data-test="model-limits-panel"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-test="model-limit-row"]')).toHaveLength(2)
    expect(text).toContain('ChatGPT')
    expect(text).toContain('gpt-5')
    expect(text).toContain('$4.50')
    // Unknown model falls back to a text badge, full name visible
    expect(text).toContain('Acme')
    expect(text).toContain('acme-turbo-1')
    expect(wrapper.findAll('svg.model-icon').length).toBeGreaterThanOrEqual(2)
    expect(wrapper.findAll('[role="progressbar"]').length).toBeGreaterThanOrEqual(4)
    // Renew entry present for active subscription
    expect(text).toContain('payment.renewNow')
  })

  it('does not call a subscription unlimited when only model limits exist', async () => {
    const sub = subscription()
    ;(sub.group as Record<string, unknown>).daily_limit_usd = null
    ;(sub.group as Record<string, unknown>).monthly_limit_usd = null
    getMySubscriptions.mockResolvedValue([sub])
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).not.toContain('userSubscriptions.unlimitedDesc')
    expect(wrapper.find('[data-test="model-limits-panel"]').exists()).toBe(true)
  })

  it('shows token base limits with progress bars', async () => {
    const sub = subscription({ model_limits: [] })
    const group = sub.group as Record<string, unknown>
    group.daily_limit_usd = null
    group.monthly_limit_usd = null
    group.daily_token_limit = 2_000_000
    sub.daily_usage_tokens = 1_000_000
    getMySubscriptions.mockResolvedValue([sub])
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('userSubscriptions.dailyTokens')
    expect(wrapper.text()).toContain('1M / 2M')
    expect(wrapper.findAll('[role="progressbar"]')).toHaveLength(1)
  })

  it('distinguishes load failure from the empty state and can retry', async () => {
    getMySubscriptions.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-test="subscriptions-error"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('userSubscriptions.noActiveSubscriptions')

    getMySubscriptions.mockResolvedValueOnce([])
    await wrapper.get('[data-test="subscriptions-error"] button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('userSubscriptions.noActiveSubscriptions')
    expect(wrapper.text()).toContain('userSubscriptions.browsePlans')
  })
})
