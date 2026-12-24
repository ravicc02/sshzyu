import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ModelLimitPresetManager from '../ModelLimitPresetManager.vue'
import type { ModelLimitPreset } from '@/api/admin/subscriptions'
import type { Group } from '@/types'

const { listPresets, createPreset, updatePreset, deletePreset, showSuccess, showError } =
  vi.hoisted(() => ({
    listPresets: vi.fn(),
    createPreset: vi.fn(),
    updatePreset: vi.fn(),
    deletePreset: vi.fn(),
    showSuccess: vi.fn(),
    showError: vi.fn()
  }))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    subscriptions: {
      listModelLimitPresets: listPresets,
      createModelLimitPreset: createPreset,
      updateModelLimitPreset: updatePreset,
      deleteModelLimitPreset: deletePreset
    }
  }
}))
vi.mock('@/api/admin/groups', () => ({ getAvailableModels: vi.fn().mockResolvedValue([]) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess, showError }) }))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${Object.values(params).join('/')}` : key,
    locale: { value: 'en-US' }
  })
}))

function makeGroup(overrides: Partial<Group>): Group {
  return {
    id: 1,
    name: 'Group',
    description: null,
    platform: 'openai',
    rate_multiplier: 1,
    is_exclusive: false,
    status: 'active',
    subscription_type: 'subscription',
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    daily_token_limit: null,
    weekly_token_limit: null,
    monthly_token_limit: null,
    daily_request_limit: null,
    weekly_request_limit: null,
    monthly_request_limit: null,
    long_context_pricing_enabled: false,
    allow_image_generation: false,
    allow_batch_image_generation: false,
    image_count_billing: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    batch_image_discount_multiplier: 1,
    batch_image_hold_multiplier: 1,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    video_price_480p: null,
    video_price_720p: null,
    video_price_1080p: null,
    ...overrides
  } as Group
}

const tokenGroup = makeGroup({
  id: 7,
  name: 'Token Group',
  platform: 'zhipu' as Group['platform'],
  daily_token_limit: 10_000_000
})
const usdGroup = makeGroup({ id: 8, name: 'USD Group', daily_limit_usd: 20 })
const standardGroup = makeGroup({ id: 9, name: 'Standard Group', subscription_type: 'standard' })
const groups = [tokenGroup, usdGroup, standardGroup]

const tokenPreset: ModelLimitPreset = {
  id: 1,
  name: 'Token Pro',
  group_id: 7,
  limit_type: 'tokens',
  model_limits: [
    { model: 'glm-4.6', daily_limit: 2_000_000, weekly_limit: null, monthly_limit: 20_000_000 },
    { model: 'kimi-k2', daily_limit: 1_000_000, weekly_limit: 5_000_000, monthly_limit: null }
  ],
  created_at: '2026-12-24T00:00:00Z',
  updated_at: '2026-12-24T00:00:00Z'
}
const usdPreset: ModelLimitPreset = {
  id: 2,
  name: 'USD Basic',
  group_id: 8,
  limit_type: 'usd',
  model_limits: [{ model: 'gpt-5', daily_limit: 10, weekly_limit: null, monthly_limit: 100 }],
  created_at: '2026-12-24T00:00:00Z',
  updated_at: '2026-12-24T00:00:00Z'
}

function mountManager(props: Record<string, unknown> = {}) {
  return mount(ModelLimitPresetManager, {
    props: { show: true, groups, ...props },
    global: {
      stubs: {
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>'
        },
        ConfirmDialog: {
          props: ['show', 'title', 'message'],
          emits: ['confirm', 'cancel'],
          template:
            '<div v-if="show" data-test="confirm-dialog"><p>{{ message }}</p>' +
            '<button data-test="confirm-delete" @click="$emit(\'confirm\')">confirm</button>' +
            '<button data-test="cancel-delete" @click="$emit(\'cancel\')">cancel</button></div>'
        },
        Icon: true
      }
    }
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  listPresets.mockResolvedValue([tokenPreset, usdPreset])
  createPreset.mockResolvedValue({ ...tokenPreset, id: 3, name: 'New Preset' })
  updatePreset.mockResolvedValue(tokenPreset)
  deletePreset.mockResolvedValue({ message: 'ok' })
})

describe('ModelLimitPresetManager', () => {
  it('lists presets expanded with group, unit, logos and daily/weekly/monthly caps', async () => {
    const wrapper = mountManager()
    await flushPromises()

    expect(listPresets).toHaveBeenCalledWith()
    const cards = wrapper.findAll('[data-test="preset-card"]')
    expect(cards).toHaveLength(2)
    // Token preset: name, group name, unit, model count, logos, formatted caps.
    expect(cards[0].text()).toContain('Token Pro')
    expect(cards[0].text()).toContain('Token Group')
    expect(cards[0].text()).toContain('subscriptionModelLimits.unit.tokens')
    expect(cards[0].text()).toContain('subscriptionModelLimits.count:2')
    expect(cards[0].findAll('svg.model-icon').length).toBe(2)
    expect(cards[0].text()).toContain('GLM')
    expect(cards[0].text()).toContain('2M')
    expect(cards[0].text()).toContain('20M')
    expect(cards[0].text()).toContain('subscriptionModelLimits.noCap')
    // USD preset formats money.
    expect(cards[1].text()).toContain('USD Group')
    expect(cards[1].text()).toContain('$10.00')
    expect(cards[1].text()).toContain('$100.00')
  })

  it('filters presets by group', async () => {
    const wrapper = mountManager()
    await flushPromises()

    const filter = wrapper.get('[data-test="preset-group-filter"]')
    // Only subscription groups are offered (no Standard Group).
    expect(filter.text()).toContain('Token Group')
    expect(filter.text()).not.toContain('Standard Group')

    await filter.setValue('8')
    const cards = wrapper.findAll('[data-test="preset-card"]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain('USD Basic')

    await filter.setValue('7')
    expect(wrapper.findAll('[data-test="preset-card"]')).toHaveLength(1)
    expect(wrapper.text()).toContain('Token Pro')
    expect(wrapper.text()).not.toContain('USD Basic')
  })

  it('shows empty state and error state with retry', async () => {
    listPresets.mockResolvedValueOnce([])
    const wrapper = mountManager()
    await flushPromises()
    expect(wrapper.get('[data-test="preset-empty"]').text()).toContain(
      'subscriptionModelLimits.preset.empty'
    )

    listPresets.mockRejectedValueOnce(new Error('boom'))
    const failing = mountManager()
    await flushPromises()
    expect(failing.find('[data-test="preset-load-error"]').exists()).toBe(true)
    listPresets.mockResolvedValue([tokenPreset])
    await failing.get('[data-test="preset-retry"]').trigger('click')
    await flushPromises()
    expect(failing.findAll('[data-test="preset-card"]')).toHaveLength(1)
  })

  it('asks for delete confirmation explaining assigned subscriptions are unaffected', async () => {
    const wrapper = mountManager()
    await flushPromises()

    await wrapper.findAll('[data-test="preset-delete"]')[0].trigger('click')
    const dialog = wrapper.get('[data-test="confirm-dialog"]')
    expect(dialog.text()).toContain('subscriptionModelLimits.preset.deleteConfirm:Token Pro')
    expect(deletePreset).not.toHaveBeenCalled()

    // Cancel keeps the preset.
    await dialog.get('[data-test="cancel-delete"]').trigger('click')
    expect(wrapper.find('[data-test="confirm-dialog"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-test="preset-card"]')).toHaveLength(2)

    await wrapper.findAll('[data-test="preset-delete"]')[0].trigger('click')
    await wrapper.get('[data-test="confirm-delete"]').trigger('click')
    await flushPromises()
    expect(deletePreset).toHaveBeenCalledWith(1)
    expect(wrapper.findAll('[data-test="preset-card"]')).toHaveLength(1)
    expect(wrapper.emitted('changed')).toHaveLength(1)
    expect(showSuccess).toHaveBeenCalledWith('subscriptionModelLimits.preset.deleted')
  })

  it('creates a preset with name, subscription group and editor limits', async () => {
    const wrapper = mountManager()
    await flushPromises()

    await wrapper.get('[data-test="preset-create"]').trigger('click')
    const groupSelect = wrapper.get('[data-test="preset-group-select"]')
    expect(groupSelect.text()).toContain('Token Group')
    expect(groupSelect.text()).not.toContain('Standard Group')

    await wrapper.get('[data-test="preset-name-input"]').setValue('New Preset')
    await groupSelect.setValue('7')
    // Token unit follows the chosen group.
    expect(wrapper.text()).toContain('subscriptionModelLimits.unit.tokens')

    await wrapper.get('[data-test="model-limit-add"]').trigger('click')
    const row = wrapper.get('[data-test="model-limit-editor-row"]')
    await row.get('input[type="text"]').setValue('glm-4.6')
    await row.findAll('input[type="number"]')[0].setValue('2000000')

    await wrapper.get('#model-limit-preset-form').trigger('submit')
    await flushPromises()
    expect(createPreset).toHaveBeenCalledWith({
      name: 'New Preset',
      group_id: 7,
      model_limits: [
        { model: 'glm-4.6', daily_limit: 2000000, weekly_limit: null, monthly_limit: null }
      ]
    })
    expect(wrapper.emitted('changed')).toHaveLength(1)
    expect(showSuccess).toHaveBeenCalledWith('subscriptionModelLimits.preset.created')
  })

  it('blocks saving without name, group or limits and shows the issues', async () => {
    const wrapper = mountManager()
    await flushPromises()
    await wrapper.get('[data-test="preset-create"]').trigger('click')
    // Sectioned create flow: ① details, ② available models, ③ limits.
    expect(wrapper.find('[data-test="preset-info-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="available-models-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="model-limits-section"]').exists()).toBe(true)
    // Save stays disabled until the form is complete.
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(true)
    await wrapper.get('#model-limit-preset-form').trigger('submit')
    await flushPromises()
    expect(createPreset).not.toHaveBeenCalled()
    const issues = wrapper.get('[data-test="preset-form-issues"]').text()
    expect(issues).toContain('subscriptionModelLimits.preset.nameRequired')
    expect(issues).toContain('subscriptionModelLimits.preset.groupRequired')
    expect(issues).toContain('subscriptionModelLimits.preset.limitsRequired')
  })

  it('blocks saving when a single model exceeds the group total quota', async () => {
    const wrapper = mountManager()
    await flushPromises()
    await wrapper.get('[data-test="preset-create"]').trigger('click')
    await wrapper.get('[data-test="preset-name-input"]').setValue('Too Big')
    // USD group daily total quota is $20.
    await wrapper.get('[data-test="preset-group-select"]').setValue('8')
    expect(wrapper.find('[data-test="group-quota-caps"]').exists()).toBe(true)
    await wrapper.get('[data-test="model-limit-add"]').trigger('click')
    const row = wrapper.get('[data-test="model-limit-editor-row"]')
    await row.get('input[type="text"]').setValue('gpt-5')
    await row.findAll('input[type="number"]')[0].setValue('25')

    const errors = wrapper.get('[data-test="model-limit-row-errors"]')
    expect(errors.text()).toContain('subscriptionModelLimits.errors.exceedsGroupQuota')
    expect(errors.text()).toContain('$25.00')
    expect(errors.text()).toContain('$20.00')
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(true)
    await wrapper.get('#model-limit-preset-form').trigger('submit')
    await flushPromises()
    expect(createPreset).not.toHaveBeenCalled()

    // Lowering to the total quota unblocks saving.
    await row.findAll('input[type="number"]')[0].setValue('20')
    expect(wrapper.find('[data-test="model-limit-row-errors"]').exists()).toBe(false)
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(false)
  })

  it('warns but allows saving when model limits sum above the group total', async () => {
    createPreset.mockResolvedValue({ ...usdPreset, id: 9, name: 'Shared' })
    const wrapper = mountManager()
    await flushPromises()
    await wrapper.get('[data-test="preset-create"]').trigger('click')
    await wrapper.get('[data-test="preset-name-input"]').setValue('Shared')
    await wrapper.get('[data-test="preset-group-select"]').setValue('8')
    for (const model of ['gpt-5', 'claude-sonnet-4-5']) {
      await wrapper.get('[data-test="model-limit-add"]').trigger('click')
      const rows = wrapper.findAll('[data-test="model-limit-editor-row"]')
      const row = rows[rows.length - 1]
      await row.get('input[type="text"]').setValue(model)
      await row.findAll('input[type="number"]')[0].setValue('15')
    }
    // $15 + $15 > $20 daily total: warning only, save stays enabled.
    expect(wrapper.find('[data-test="quota-sum-warning"]').exists()).toBe(true)
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(false)
    await wrapper.get('#model-limit-preset-form').trigger('submit')
    await flushPromises()
    expect(createPreset).toHaveBeenCalled()
  })

  it('requires at least one filled window per selected model before saving', async () => {
    const wrapper = mountManager()
    await flushPromises()
    await wrapper.get('[data-test="preset-create"]').trigger('click')
    await wrapper.get('[data-test="preset-name-input"]').setValue('Empty Limits')
    await wrapper.get('[data-test="preset-group-select"]').setValue('8')
    await wrapper.get('[data-test="model-limit-add"]').trigger('click')
    const row = wrapper.get('[data-test="model-limit-editor-row"]')
    await row.get('input[type="text"]').setValue('gpt-5')
    // No window filled yet, and 0 is invalid rather than unlimited.
    expect(wrapper.get('[data-test="model-limit-row-errors"]').text()).toContain(
      'subscriptionModelLimits.errors.limitRequired'
    )
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(true)
    await row.findAll('input[type="number"]')[0].setValue('0')
    expect(wrapper.get('[data-test="model-limit-row-errors"]').text()).toContain(
      'subscriptionModelLimits.errors.limitInvalid'
    )
    expect(
      (wrapper.get('[data-test="preset-save"]').element as HTMLButtonElement).disabled
    ).toBe(true)
  })

  it('opens the create editor prefilled when initialGroupId is given', async () => {
    const wrapper = mountManager({ initialGroupId: 8 })
    await flushPromises()
    expect(
      (wrapper.get('[data-test="preset-group-select"]').element as HTMLSelectElement).value
    ).toBe('8')
    expect(wrapper.text()).toContain('subscriptionModelLimits.unit.usd')
  })

  it('edits an existing preset through update', async () => {
    const wrapper = mountManager()
    await flushPromises()
    await wrapper.findAll('[data-test="preset-edit"]')[1].trigger('click')
    expect(
      (wrapper.get('[data-test="preset-name-input"]').element as HTMLInputElement).value
    ).toBe('USD Basic')
    await wrapper.get('[data-test="preset-name-input"]').setValue('USD Plus')
    await wrapper.get('#model-limit-preset-form').trigger('submit')
    await flushPromises()
    expect(updatePreset).toHaveBeenCalledWith(2, {
      name: 'USD Plus',
      group_id: 8,
      model_limits: [{ model: 'gpt-5', daily_limit: 10, weekly_limit: null, monthly_limit: 100 }]
    })
  })
})
