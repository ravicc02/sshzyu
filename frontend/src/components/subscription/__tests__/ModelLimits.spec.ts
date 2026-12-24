import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import ModelLimitEditor from '../ModelLimitEditor.vue'
import ModelLimitsPanel from '../ModelLimitsPanel.vue'
import AvailableModelsPopover from '../AvailableModelsPopover.vue'
import ModelProviderBadge from '../ModelProviderBadge.vue'
import type { ModelLimitDraft } from '@/utils/modelLimits'

const { getAvailableModels } = vi.hoisted(() => ({ getAvailableModels: vi.fn() }))
vi.mock('@/api/admin/groups', () => ({ getAvailableModels }))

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

  it('is sectioned: choose available models, then per-model limits for selected only', async () => {
    const wrapper = mount(ModelLimitEditor, {
      props: {
        modelValue: [
          { model: 'gpt-5', daily_limit: 5, weekly_limit: null, monthly_limit: null }
        ] as ModelLimitDraft[],
        kind: 'usd' as const,
        groupId: 7,
        numberedSections: true
      },
      global: { stubs }
    })
    expect(wrapper.find('[data-test="available-models-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="model-limits-section"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('subscriptionModelLimits.sections.availableModels')
    expect(wrapper.text()).toContain('subscriptionModelLimits.sections.limits')
    expect(wrapper.text()).toContain('②')
    expect(wrapper.text()).toContain('③')
    // Only the selected model appears in the limits section.
    const limitsSection = wrapper.get('[data-test="model-limits-section"]')
    expect(limitsSection.findAll('[data-test="model-limit-editor-row"]')).toHaveLength(1)
    expect(limitsSection.text()).not.toContain('claude-sonnet-4-5')
  })

  it('shows group total quota and inline error when a single model exceeds it', async () => {
    const wrapper = mount(ModelLimitEditor, {
      props: {
        modelValue: [
          { model: 'gpt-5', daily_limit: 15, weekly_limit: null, monthly_limit: null }
        ] as ModelLimitDraft[],
        kind: 'usd' as const,
        groupCaps: { daily: 10, weekly: null, monthly: 100 },
        showErrors: true
      },
      global: { stubs }
    })
    expect(wrapper.find('[data-test="group-quota-caps"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('$10.00')
    const errors = wrapper.get('[data-test="model-limit-row-errors"]')
    expect(errors.text()).toContain('subscriptionModelLimits.errors.exceedsGroupQuota')
    expect(errors.text()).toContain('$15.00')
    expect(errors.text()).toContain('$10.00')
    const dailyInput = wrapper.findAll('input[type="number"]')[0]
    expect(dailyInput.attributes('aria-invalid')).toBe('true')
    expect(dailyInput.attributes('aria-describedby')).toBe(errors.attributes('id'))
  })

  it('warns (without blocking) when model limits sum above the group total', () => {
    const wrapper = mount(ModelLimitEditor, {
      props: {
        modelValue: [
          { model: 'gpt-5', daily_limit: 8, weekly_limit: null, monthly_limit: null },
          { model: 'claude-sonnet-4-5', daily_limit: 8, weekly_limit: null, monthly_limit: null }
        ] as ModelLimitDraft[],
        kind: 'usd' as const,
        groupCaps: { daily: 10, weekly: null, monthly: null }
      },
      global: { stubs }
    })
    const warning = wrapper.get('[data-test="quota-sum-warning"]')
    expect(warning.text()).toContain('subscriptionModelLimits.groupQuota.sumWarning')
    expect(warning.text()).toContain('$16.00')
    expect(warning.text()).toContain('$10.00')
    // No validation error is shown for the sum itself.
    expect(wrapper.find('[data-test="model-limit-row-errors"]').exists()).toBe(false)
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

  it('renders only a compact summary on the card, no expanded detail list', () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: { limits, group: { daily_limit_usd: 20 } as never },
      global: { stubs }
    })
    expect(wrapper.text()).toContain('subscriptionModelLimits.title')
    expect(wrapper.text()).toContain('subscriptionModelLimits.count:2')
    expect(wrapper.text()).toContain('subscriptionModelLimits.maxUsage:90')
    expect(wrapper.text()).toContain('subscriptionModelLimits.summaryHint')
    expect(wrapper.findAll('svg.model-icon').length).toBe(2)
    // Details are not laid out on the card anymore.
    expect(wrapper.findAll('[data-test="available-models-popover-row"]')).toHaveLength(0)
    expect(document.querySelector('[data-test="available-models-popover"]')).toBeNull()
  })

  it('summary wraps instead of squeezing logos against max usage (regression)', () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: { limits: [...limits, ...limits], kind: 'usd' as const },
      global: { stubs }
    })
    const summary = wrapper.get('[data-test="model-limits-summary"]')
    expect(summary.classes()).toContain('flex-col')
    const row = wrapper.get('[data-test="model-limits-summary-row"]')
    expect(row.classes()).toContain('flex-wrap')
    const logos = wrapper.get('[data-test="model-limits-logos"]')
    expect(logos.classes()).toContain('shrink-0')
    expect(logos.classes()).toContain('flex-wrap')
    expect(logos.classes()).not.toContain('flex-1')
    expect(logos.classes()).not.toContain('min-w-0')
    const max = wrapper.get('[data-test="model-limits-max-usage"]')
    expect(max.classes()).toContain('whitespace-nowrap')
    expect(max.classes()).toContain('shrink-0')
  })

  it('opens the all-windows popover from the summary on hover', async () => {
    const wrapper = mount(ModelLimitsPanel, {
      props: { limits, kind: 'usd' as const },
      attachTo: document.body,
      global: { stubs }
    })
    const trigger = wrapper.get('[data-test="available-models-popover-trigger"]')
    expect(trigger.attributes('aria-haspopup')).toBe('dialog')
    expect(trigger.attributes('aria-expanded')).toBe('false')

    await trigger.trigger('mouseenter')
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('true')
    const panel = document.querySelector('[data-test="available-models-popover"]')!
    expect(panel).not.toBeNull()
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.textContent).toContain('gpt-5')
    expect(panel.textContent).toContain('ChatGPT')
    expect(panel.textContent).toContain('claude-sonnet-4-5')
    expect(panel.textContent).toContain('$9.00')
    expect(panel.textContent).toContain('$10.00')
    // All three windows per model in the summary popover.
    expect(panel.querySelectorAll('[role="progressbar"]')).toHaveLength(4)
    wrapper.unmount()
  })

  it('formats token-kind limits in token units inside the popover', async () => {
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
      attachTo: document.body,
      global: { stubs }
    })
    await wrapper.get('[data-test="available-models-popover-trigger"]').trigger('click')
    await flushPromises()
    const panel = document.querySelector('[data-test="available-models-popover"]')!
    expect(panel.textContent).toContain('GLM')
    expect(panel.textContent).toContain('500K')
    expect(panel.textContent).toContain('2M')
    expect(panel.textContent).toContain('subscriptionModelLimits.unit.tokens')
    wrapper.unmount()
  })
})

describe('AvailableModelsPopover', () => {
  const limits = [
    {
      model: 'gpt-5',
      daily_limit: 10,
      weekly_limit: 40,
      monthly_limit: 100,
      daily_usage: 9,
      weekly_usage: 3,
      monthly_usage: 25
    },
    {
      model: 'acme-very-long-model-name-that-must-not-be-truncated-v2',
      daily_limit: null,
      weekly_limit: null,
      monthly_limit: null,
      daily_usage: 1,
      weekly_usage: 1,
      monthly_usage: 1
    }
  ]

  function mountPopover(props: Record<string, unknown> = {}) {
    return mount(AvailableModelsPopover, {
      props: { limits, kind: 'usd' as const, window: 'daily' as const, ...props },
      slots: { default: '<span>每日 $4.00 / $10.00</span>' },
      attachTo: document.body,
      global: { stubs }
    })
  }

  function panel() {
    return document.querySelector('[data-test="available-models-popover"]')
  }

  it('shows only the hovered window: logo, full name, used/limit, small bar', async () => {
    const wrapper = mountPopover()
    await wrapper.get('[data-test="available-models-popover-trigger"]').trigger('mouseenter')
    await flushPromises()

    const el = panel()!
    expect(el).not.toBeNull()
    expect(el.textContent).toContain('subscriptionModelLimits.popoverTitle')
    expect(el.textContent).toContain('gpt-5')
    expect(el.textContent).toContain('ChatGPT')
    expect(el.textContent).toContain('$9.00')
    expect(el.textContent).toContain('$10.00')
    expect(el.textContent).toContain('90%')
    // Daily only: weekly/monthly caps are not in this popover.
    expect(el.textContent).not.toContain('$40.00')
    expect(el.textContent).not.toContain('$100.00')
    expect(el.querySelectorAll('[role="progressbar"]')).toHaveLength(1)
    // Long names are never truncated.
    expect(el.textContent).toContain('acme-very-long-model-name-that-must-not-be-truncated-v2')
    expect(el.innerHTML).toContain('break-all')
    wrapper.unmount()
  })

  it('tap pins it open, tap outside closes, tap trigger again closes', async () => {
    const wrapper = mountPopover()
    const trigger = wrapper.get('[data-test="available-models-popover-trigger"]')

    await trigger.trigger('click')
    await flushPromises()
    expect(panel()).not.toBeNull()
    expect(trigger.attributes('aria-expanded')).toBe('true')

    // Outside pointerdown closes (mobile tap-outside).
    document.body.dispatchEvent(new window.Event('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(panel()).toBeNull()
    expect(trigger.attributes('aria-expanded')).toBe('false')

    await trigger.trigger('click')
    await flushPromises()
    expect(panel()).not.toBeNull()
    await trigger.trigger('click')
    await flushPromises()
    expect(panel()).toBeNull()
    wrapper.unmount()
  })

  it('keyboard focus opens, Esc closes and refocuses the trigger', async () => {
    const wrapper = mountPopover()
    const trigger = wrapper.get('[data-test="available-models-popover-trigger"]')
    ;(trigger.element as HTMLElement).focus()
    await flushPromises()
    expect(panel()).not.toBeNull()
    expect(trigger.attributes('aria-controls')).toBe(panel()!.id)

    await trigger.trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(panel()).toBeNull()
    expect(document.activeElement).toBe(trigger.element)
    wrapper.unmount()
  })

  it('hover leaving closes after a short grace period', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mountPopover()
      const trigger = wrapper.get('[data-test="available-models-popover-trigger"]')
      await trigger.trigger('mouseenter')
      expect(panel()).not.toBeNull()
      await trigger.trigger('mouseleave')
      vi.advanceTimersByTime(200)
      await flushPromises()
      expect(panel()).toBeNull()
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('disabled renders the slot plainly without a trigger', () => {
    const wrapper = mountPopover({ disabled: true })
    expect(wrapper.find('[data-test="available-models-popover-trigger"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('每日 $4.00 / $10.00')
    wrapper.unmount()
  })
})

describe('ModelLimitEditor group models', () => {
  const catalog = ['gpt-5', 'claude-sonnet-4-5', 'glm-4.6', 'acme-very-long-model-name-v2']

  function mountEditor(initial: ModelLimitDraft[] = [], groupId: number | null = 7) {
    const Harness = defineComponent({
      setup() {
        const rows = ref<ModelLimitDraft[]>(initial)
        const group = ref<number | null>(groupId)
        return () =>
          h(ModelLimitEditor, {
            modelValue: rows.value,
            kind: 'tokens' as const,
            groupId: group.value,
            'onUpdate:modelValue': (value: ModelLimitDraft[]) => {
              rows.value = value
            }
          })
      }
    })
    return mount(Harness, { global: { stubs } })
  }

  beforeEach(() => {
    vi.clearAllMocks()
    getAvailableModels.mockResolvedValue(catalog)
  })

  it('fetches and renders group models with logos and full names', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()

    expect(getAvailableModels).toHaveBeenCalledWith(7)
    const options = wrapper.findAll('[data-test="group-model-option"]')
    expect(options).toHaveLength(4)
    expect(wrapper.findAll('svg.model-icon').length).toBeGreaterThanOrEqual(3)
    expect(wrapper.text()).toContain('ChatGPT')
    expect(wrapper.text()).toContain('Claude')
    expect(wrapper.text()).toContain('acme-very-long-model-name-v2')
    expect(wrapper.text()).toContain('subscriptionModelLimits.groupModels.hint')
  })

  it('pre-checks models already in limit rows (case-insensitive)', async () => {
    const wrapper = mountEditor([
      { model: 'GPT-5', daily_limit: 100, weekly_limit: null, monthly_limit: null }
    ])
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()

    const boxes = wrapper.findAll('[data-test="group-model-option"] input[type="checkbox"]')
    expect((boxes[0].element as HTMLInputElement).checked).toBe(true)
    expect((boxes[1].element as HTMLInputElement).checked).toBe(false)
    expect(wrapper.text()).toContain('subscriptionModelLimits.groupModels.selectedCount:1')
  })

  it('checking adds a limit row and unchecking removes it', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()

    const boxes = () => wrapper.findAll('[data-test="group-model-option"] input[type="checkbox"]')
    await boxes()[2].setValue(true)
    let rows = wrapper.findAll('[data-test="model-limit-editor-row"]')
    expect(rows).toHaveLength(1)
    expect((rows[0].get('input[type="text"]').element as HTMLInputElement).value).toBe('glm-4.6')

    await boxes()[2].setValue(false)
    rows = wrapper.findAll('[data-test="model-limit-editor-row"]')
    expect(rows).toHaveLength(0)
  })

  it('filters by search keyword', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-test="group-models-search"]').setValue('CLAUDE')
    const options = wrapper.findAll('[data-test="group-model-option"]')
    expect(options).toHaveLength(1)
    expect(options[0].text()).toContain('claude-sonnet-4-5')

    await wrapper.get('[data-test="group-models-search"]').setValue('nope')
    expect(wrapper.find('[data-test="group-models-no-match"]').exists()).toBe(true)
  })

  it('select-all adds the filtered models and clear removes only catalog rows', async () => {
    const wrapper = mountEditor([
      { model: 'manual-model', daily_limit: 5, weekly_limit: null, monthly_limit: null }
    ])
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-test="group-models-search"]').setValue('gpt')
    await wrapper.get('[data-test="group-models-select-all"]').trigger('click')
    expect(wrapper.findAll('[data-test="model-limit-editor-row"]')).toHaveLength(2)

    await wrapper.get('[data-test="group-models-search"]').setValue('')
    await wrapper.get('[data-test="group-models-select-all"]').trigger('click')
    expect(wrapper.findAll('[data-test="model-limit-editor-row"]')).toHaveLength(5)

    await wrapper.get('[data-test="group-models-clear"]').trigger('click')
    const rows = wrapper.findAll('[data-test="model-limit-editor-row"]')
    expect(rows).toHaveLength(1)
    expect((rows[0].get('input[type="text"]').element as HTMLInputElement).value).toBe(
      'manual-model'
    )
  })

  it('shows error with retry and empty state', async () => {
    getAvailableModels.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountEditor()
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="group-models-error"]').exists()).toBe(true)

    getAvailableModels.mockResolvedValueOnce([])
    await wrapper.get('[data-test="group-models-retry"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="group-models-empty"]').exists()).toBe(true)
  })

  it('hides the fetch button without a group', () => {
    const wrapper = mountEditor([], null)
    expect(wrapper.find('[data-test="model-limit-fetch-group-models"]').exists()).toBe(false)
  })
})

describe('ModelLimitEditor group switch', () => {
  it('resets the fetched catalog on group switch without deleting rows', async () => {
    getAvailableModels.mockResolvedValue(['gpt-5'])
    const rows: ModelLimitDraft[] = [
      { model: 'gpt-5', daily_limit: 10, weekly_limit: null, monthly_limit: null }
    ]
    const wrapper = mount(ModelLimitEditor, {
      props: { modelValue: rows, kind: 'usd' as const, groupId: 7 },
      global: { stubs }
    })
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="group-models-panel"]').exists()).toBe(true)

    await wrapper.setProps({ groupId: 8 })
    expect(wrapper.find('[data-test="group-models-panel"]').exists()).toBe(false)
    // Filled rows are untouched by the switch.
    expect(wrapper.findAll('[data-test="model-limit-editor-row"]')).toHaveLength(1)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()

    getAvailableModels.mockResolvedValue(['claude-sonnet-4-5'])
    await wrapper.get('[data-test="model-limit-fetch-group-models"]').trigger('click')
    await flushPromises()
    expect(getAvailableModels).toHaveBeenLastCalledWith(8)
    expect(wrapper.text()).toContain('claude-sonnet-4-5')
  })
})
