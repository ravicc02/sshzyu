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
  it('shows base limits and only a compact available-models summary on the card', async () => {
    getMySubscriptions.mockResolvedValue([subscription()])
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    // Base limits area
    expect(text).toContain('userSubscriptions.baseLimits')
    expect(text).toContain('$4.00 / $10.00')
    // Compact summary only: title, count, logos, worst usage, hint.
    expect(wrapper.find('[data-test="model-limits-panel"]').exists()).toBe(true)
    expect(text).toContain('subscriptionModelLimits.title')
    expect(text).toContain('subscriptionModelLimits.count:2')
    expect(text).toContain('subscriptionModelLimits.summaryHint')
    expect(wrapper.findAll('svg.model-icon').length).toBeGreaterThanOrEqual(2)
    // No per-model detail rows laid out on the card itself.
    expect(wrapper.findAll('[data-test="available-models-popover-row"]')).toHaveLength(0)
    expect(text).not.toContain('$4.50')
    expect(document.querySelector('[data-test="available-models-popover"]')).toBeNull()
    // Only the two base quota bars are on the card.
    expect(wrapper.findAll('[role="progressbar"]')).toHaveLength(2)
    // Renew entry present for active subscription
    expect(text).toContain('payment.renewNow')
    wrapper.unmount()
  })

  it('hovering the daily quota bar pops over that window\'s available models', async () => {
    getMySubscriptions.mockResolvedValue([subscription()])
    const wrapper = mountView()
    await flushPromises()

    const triggers = wrapper.findAll('[data-test="available-models-popover-trigger"]')
    // Daily bar, monthly bar, compact summary.
    expect(triggers.length).toBe(3)
    await triggers[0].trigger('mouseenter')
    await flushPromises()

    const panel = document.querySelector('[data-test="available-models-popover"]')!
    expect(panel).not.toBeNull()
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.textContent).toContain('gpt-5')
    expect(panel.textContent).toContain('ChatGPT')
    expect(panel.textContent).toContain('$4.50')
    expect(panel.textContent).toContain('$5.00')
    // Unknown model falls back to a text badge, full name visible.
    expect(panel.textContent).toContain('Acme')
    expect(panel.textContent).toContain('acme-turbo-1')
    // Daily window only: the monthly cap is not shown here.
    expect(panel.textContent).not.toContain('$50.00')
    wrapper.unmount()
  })

  it('tapping the monthly quota bar pins its popover; tapping outside closes', async () => {
    getMySubscriptions.mockResolvedValue([subscription()])
    const wrapper = mount(SubscriptionsView, {
      attachTo: document.body,
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } }
    })
    await flushPromises()

    const triggers = wrapper.findAll('[data-test="available-models-popover-trigger"]')
    await triggers[1].trigger('click')
    await flushPromises()
    const panel = document.querySelector('[data-test="available-models-popover"]')!
    expect(panel).not.toBeNull()
    expect(panel.textContent).toContain('$10.00')
    expect(panel.textContent).toContain('$50.00')
    expect(triggers[1].attributes('aria-expanded')).toBe('true')

    document.body.dispatchEvent(new window.Event('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(document.querySelector('[data-test="available-models-popover"]')).toBeNull()
    wrapper.unmount()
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
