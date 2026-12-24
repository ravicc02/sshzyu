import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import ModelLimitEditor from '../ModelLimitEditor.vue'
import ModelLimitsPanel from '../ModelLimitsPanel.vue'
import ModelProviderBadge from '../ModelProviderBadge.vue'
import type { ModelLimitDraft } from '@/utils/modelLimits'

vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${Object.values(params).join('/')}` : key,
    locale: { value: 'en-US' }
  })
}))

const stubs = { Icon: true }

describe('ModelProviderBadge', () => {
  it('shows the ChatGPT logo and label for GPT models, not just the name', () => {
    const wrapper = mount(ModelProviderBadge, { props: { model: 'gpt-5' }, global: { stubs } })
    expect(wrapper.find('svg.model-icon').exists()).toBe(true)
    expect(wrapper.text()).toContain('gpt-5')
    expect(wrapper.text()).toContain('ChatGPT')
    expect(wrapper.attributes('data-provider-known')).toBe('true')
  })

  it('shows brand logos for Claude / GLM / Kimi', () => {
    for (const [model, label] of [
      ['claude-sonnet-4-5', 'Claude'],
      ['glm-4.6', 'GLM'],
      ['kimi-k2', 'Kimi'],
      ['deepseek-v3', 'DeepSeek'],
      ['gemini-2.5-pro', 'Gemini'],
      ['grok-4', 'Grok']
    ] as const) {
      const wrapper = mount(ModelProviderBadge, { props: { model }, global: { stubs } })
      expect(wrapper.find('svg.model-icon').exists(), model).toBe(true)
      expect(wrapper.text(), model).toContain(label)
    }
  })

  it('uses a text badge fallback for unknown models and never truncates the name', () => {
    const model = 'acme-very-long-model-name-that-must-not-be-truncated-v2'
    const wrapper = mount(ModelProviderBadge, { props: { model }, global: { stubs } })
    expect(wrapper.find('svg.model-icon').exists()).toBe(false)
    expect(wrapper.text()).toContain('Acme')
    expect(wrapper.text()).toContain(model)
    expect(wrapper.html()).toContain('break-all')
    expect(wrapper.html()).not.toContain('class="truncate')
  })
})

describe('ModelLimitEditor', () => {
  it('adds and removes rows', async () => {
    const wrapper = mount(ModelLimitEditor, {
      props: { modelValue: [] as ModelLimitDraft[], kind: 'usd' as const },
      global: { stubs }
    })
    await wrapper.get('[data-test="model-limit-add"]').trigger('click')
    const emitted = wrapper.emitted('update:modelValue')!
    expect(emitted[0][0]).toEqual([
      { model: '', daily_limit: null, weekly_limit: null, monthly_limit: null }
    ])

    await wrapper.setProps({ modelValue: emitted[0][0] as ModelLimitDraft[] })
    expect(wrapper.findAll('[data-test="model-limit-editor-row"]')).toHaveLength(1)
    await wrapper.get('[data-test="model-limit-remove"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')!.at(-1)![0]).toEqual([])
  })

  it('shows the unit following the group kind and edits values', async () => {
    const rows: ModelLimitDraft[] = [
      { model: 'gpt-5', daily_limit: null, weekly_limit: null, monthly_limit: null }
    ]
    const wrapper = mount(ModelLimitEditor, {
      props: { modelValue: rows, kind: 'tokens' as const },
      global: { stubs }
    })
    expect(wrapper.text()).toContain('subscriptionModelLimits.unit.tokens')
    const inputs = wrapper.findAll('input[type="number"]')
    expect(inputs).toHaveLength(3)
    expect(inputs[0].attributes('step')).toBe('1')
    await inputs[0].setValue('1000000')
    expect(wrapper.emitted('update:modelValue')!.at(-1)![0]).toEqual([
      { model: 'gpt-5', daily_limit: 1000000, weekly_limit: null, monthly_limit: null }
    ])
    // Clearing a window goes back to null (no cap), not 0.
    await wrapper.setProps({
      modelValue: [{ model: 'gpt-5', daily_limit: 5, weekly_limit: null, monthly_limit: null }]
    })
    await wrapper.findAll('input[type="number"]')[0].setValue('')
    expect(wrapper.emitted('update:modelValue')!.at(-1)![0]).toEqual([
      { model: 'gpt-5', daily_limit: null, weekly_limit: null, monthly_limit: null }
    ])
  })

  it('surfaces validation errors only after a submit attempt', async () => {
    const rows: ModelLimitDraft[] = [
      { model: '', daily_limit: null, weekly_limit: null, monthly_limit: null }
    ]
    const wrapper = mount(ModelLimitEditor, {
      props: { modelValue: rows, kind: 'usd' as const },
      global: { stubs }
    })
    expect(wrapper.text()).not.toContain('errors.modelRequired')
    await wrapper.setProps({ showErrors: true })
    expect(wrapper.text()).toContain('subscriptionModelLimits.errors.modelRequired')
    expect(wrapper.text()).toContain('subscriptionModelLimits.errors.limitRequired')
  })
})

describe('ModelLimitsPanel', () => {
  const limits = [
    {
      model: 'gpt-5',
      daily_limit: 10,
      weekly_limit: null,
      monthly_limit: 100,
      daily_usage: 9,
      weekly_usage: 3,
      monthly_usage: 25
    },
    {
      model: 'claude-sonnet-4-5',
      daily_limit: 5,
      weekly_limit: 20,
      monthly_limit: null,
      daily_usage: 1,
      weekly_usage: 2,
      monthly_usage: 0
    }
  ]

  it('is expanded by default with logos, usage and progress bars', () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: { limits, group: { daily_limit_usd: 20 } as never },
      global: { stubs }
    })
    const rows = wrapper.findAll('[data-test="model-limit-row"]')
    expect(rows).toHaveLength(2)
    expect(wrapper.findAll('svg.model-icon').length).toBeGreaterThanOrEqual(2)
    expect(wrapper.text()).toContain('ChatGPT')
    expect(wrapper.text()).toContain('Claude')
    expect(wrapper.text()).toContain('$9.00')
    expect(wrapper.text()).toContain('$10.00')
    const bars = wrapper.findAll('[role="progressbar"]')
    // gpt daily+monthly, claude daily+weekly; uncapped windows have no bar.
    expect(bars).toHaveLength(4)
    expect(bars[0].attributes('aria-valuenow')).toBe('90')
  })

  it('keeps the summary visible when collapsed', async () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: { limits, kind: 'usd' as const, defaultExpanded: false },
      global: { stubs }
    })
    expect(wrapper.findAll('[data-test="model-limit-row"]')).toHaveLength(0)
    // Core summary (title, count, logos, worst usage) is not hidden.
    expect(wrapper.text()).toContain('subscriptionModelLimits.title')
    expect(wrapper.text()).toContain('subscriptionModelLimits.count:2')
    expect(wrapper.text()).toContain('subscriptionModelLimits.maxUsage:90')
    expect(wrapper.findAll('svg.model-icon').length).toBe(2)
    await wrapper.get('[data-test="model-limits-toggle"]').trigger('click')
    expect(wrapper.findAll('[data-test="model-limit-row"]')).toHaveLength(2)
    expect(wrapper.get('[data-test="model-limits-toggle"]').attributes('aria-expanded')).toBe('true')
  })

  it('formats token-kind limits in token units', () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: {
        limits: [
          {
            model: 'glm-4.6',
            daily_limit: 2_000_000,
            weekly_limit: null,
            monthly_limit: null,
            daily_usage: 500_000,
            weekly_usage: 0,
            monthly_usage: 0
          }
        ],
        group: { daily_token_limit: 10_000_000 } as never
      },
      global: { stubs }
    })
    expect(wrapper.text()).toContain('GLM')
    expect(wrapper.text()).toContain('500K')
    expect(wrapper.text()).toContain('2M')
    expect(wrapper.text()).toContain('subscriptionModelLimits.unit.tokens')
  })
})
