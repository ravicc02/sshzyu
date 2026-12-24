import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import ModelLimitEditor from '../ModelLimitEditor.vue'
import ModelLimitsPanel from '../ModelLimitsPanel.vue'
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
