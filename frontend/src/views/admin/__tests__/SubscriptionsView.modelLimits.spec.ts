import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'

const {
  list,
  assign,
  bulkAssign,
  listUsers,
  getAllGroups,
  showError,
  listPresets,
  createPreset,
  updatePreset,
  deletePreset,
  getAvailableModels
} = vi.hoisted(() => ({
  list: vi.fn(),
  assign: vi.fn(),
  bulkAssign: vi.fn(),
  listUsers: vi.fn(),
  getAllGroups: vi.fn(),
  showError: vi.fn(),
  listPresets: vi.fn(),
  createPreset: vi.fn(),
  updatePreset: vi.fn(),
  deletePreset: vi.fn(),
  getAvailableModels: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    subscriptions: {
      list,
      assign,
      bulkAssign,
      bulkAction: vi.fn(),
      listModelLimitPresets: listPresets,
      createModelLimitPreset: createPreset,
      updateModelLimitPreset: updatePreset,
      deleteModelLimitPreset: deletePreset
    },
    groups: { getAll: getAllGroups },
    users: { list: listUsers }
  }
}))
vi.mock('@/api/admin/groups', () => ({ getAvailableModels }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${Object.values(params).join('/')}` : key,
    locale: { value: 'en-US' }
  })
}))

const tokenGroup = {
  id: 7,
  name: 'Token Group',
  description: null,
  platform: 'zhipu',
  subscription_type: 'subscription',
  status: 'active',
  rate_multiplier: 1,
  daily_limit_usd: null,
  weekly_limit_usd: null,
  monthly_limit_usd: null,
  daily_token_limit: 10_000_000,
  weekly_token_limit: null,
  monthly_token_limit: null,
  daily_request_limit: null,
  weekly_request_limit: null,
  monthly_request_limit: null
}

function mountView() {
  return mount(SubscriptionsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: { name: 'DataTable', props: ['data', 'selectedKeys'], template: '<div />' },
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        Pagination: true,
        Select: true,
        ConfirmDialog: true,
        Icon: true,
        GroupBadge: true,
        GroupOptionItem: true,
        EmptyState: true,
        Teleport: true,
        RouterLink: true
      }
    }
  })
}

async function openAssignWithUserAndGroup(wrapper: ReturnType<typeof mountView>) {
  await wrapper
    .findAll('button')
    .find((button) => button.text() === 'admin.subscriptions.assignSubscription')!
    .trigger('click')
  const form = wrapper.get('#assign-subscription-form')
  form.getComponent({ name: 'Select' }).vm.$emit('update:modelValue', 7)
  await flushPromises()
  listUsers.mockResolvedValue({ items: [{ id: 11, email: 'user11@example.com' }] })
  const search = form.get('[data-assign-user-search] input')
  await search.trigger('focus')
  await search.setValue('user11')
  await new Promise((resolve) => setTimeout(resolve, 350))
  await flushPromises()
  await form.get('[data-assign-user-search] button').trigger('click')
  return form
}

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  list.mockResolvedValue({ items: [], total: 0, pages: 0 })
  getAllGroups.mockResolvedValue([tokenGroup])
  assign.mockResolvedValue({})
  bulkAssign.mockResolvedValue({ success_count: 1, failed_count: 0, subscriptions: [{ user_id: 11 }], errors: [] })
  listPresets.mockResolvedValue([])
  getAvailableModels.mockResolvedValue([])
})

const tokenPreset = {
  id: 5,
  name: 'Token Pro',
  group_id: 7,
  limit_type: 'tokens',
  model_limits: [
    { model: 'glm-4.6', daily_limit: 2000000, weekly_limit: null, monthly_limit: 20000000 }
  ],
  created_at: '2026-12-24T00:00:00Z',
  updated_at: '2026-12-24T00:00:00Z'
}

describe('admin assign subscription model limits', () => {
  it('sends model_limits with the token unit inferred from the group', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    // Unit follows the selected group's primary type (tokens here).
    expect(form.text()).toContain('subscriptionModelLimits.unit.tokens')

    await form.get('[data-test="model-limit-add"]').trigger('click')
    const row = form.get('[data-test="model-limit-editor-row"]')
    await row.get('input[type="text"]').setValue('glm-4.6')
    const numbers = row.findAll('input[type="number"]')
    await numbers[0].setValue('2000000')
    await numbers[2].setValue('20000000')

    await form.trigger('submit')
    await flushPromises()
    expect(assign).toHaveBeenCalledWith({
      user_id: 11,
      group_id: 7,
      validity_days: 30,
      model_limits: [
        { model: 'glm-4.6', daily_limit: 2000000, weekly_limit: null, monthly_limit: 20000000 }
      ]
    })
  })

  it('blocks submit and shows errors for an invalid row', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    await form.get('[data-test="model-limit-add"]').trigger('click')
    await form.trigger('submit')
    await flushPromises()
    expect(assign).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('subscriptionModelLimits.errors.modelRequired:50')
    expect(form.text()).toContain('subscriptionModelLimits.errors.limitRequired')
  })

  it('blocks manual limits above the group total quota with inline numbers', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    // Token group daily total quota is 10M; a single model may not exceed it.
    expect(form.find('[data-test="group-quota-caps"]').exists()).toBe(true)
    await form.get('[data-test="model-limit-add"]').trigger('click')
    const row = form.get('[data-test="model-limit-editor-row"]')
    await row.get('input[type="text"]').setValue('glm-4.6')
    await row.findAll('input[type="number"]')[0].setValue('20000000')

    await form.trigger('submit')
    await flushPromises()
    expect(assign).not.toHaveBeenCalled()
    const errors = form.get('[data-test="model-limit-row-errors"]')
    expect(errors.text()).toContain('subscriptionModelLimits.errors.exceedsGroupQuota')
    expect(errors.text()).toContain('20M')
    expect(errors.text()).toContain('10M')
  })

  it('warns but submits when manual limits sum above the group total', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    for (const model of ['glm-4.6', 'kimi-k2']) {
      await form.get('[data-test="model-limit-add"]').trigger('click')
      const rows = form.findAll('[data-test="model-limit-editor-row"]')
      const row = rows[rows.length - 1]
      await row.get('input[type="text"]').setValue(model)
      await row.findAll('input[type="number"]')[0].setValue('6000000')
    }
    // 6M + 6M > 10M daily total: warning only.
    expect(form.find('[data-test="quota-sum-warning"]').exists()).toBe(true)
    await form.trigger('submit')
    await flushPromises()
    expect(assign).toHaveBeenCalledWith({
      user_id: 11,
      group_id: 7,
      validity_days: 30,
      model_limits: [
        { model: 'glm-4.6', daily_limit: 6000000, weekly_limit: null, monthly_limit: null },
        { model: 'kimi-k2', daily_limit: 6000000, weekly_limit: null, monthly_limit: null }
      ]
    })
  })

  it('omits model_limits when no rows are added', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)
    await form.trigger('submit')
    await flushPromises()
    expect(assign).toHaveBeenCalledWith({ user_id: 11, group_id: 7, validity_days: 30 })
  })
})


describe('admin assign subscription model limit presets', () => {
  it('fills limits from the chosen preset, allows fine-tuning and submits preset id + limits', async () => {
    listPresets.mockResolvedValue([tokenPreset])
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    expect(listPresets).toHaveBeenCalledWith(7)
    const picker = form.get('[data-test="preset-picker-select"]')
    expect(picker.text()).toContain('Token Pro')
    expect(picker.text()).toContain('subscriptionModelLimits.preset.manual')

    await picker.setValue('5')
    const row = form.get('[data-test="model-limit-editor-row"]')
    expect((row.get('input[type="text"]').element as HTMLInputElement).value).toBe('glm-4.6')
    // Fine-tune the daily cap before submitting.
    await row.findAll('input[type="number"]')[0].setValue('3000000')

    await form.trigger('submit')
    await flushPromises()
    expect(assign).toHaveBeenCalledWith({
      user_id: 11,
      group_id: 7,
      validity_days: 30,
      model_limit_preset_id: 5,
      model_limits: [
        { model: 'glm-4.6', daily_limit: 3000000, weekly_limit: null, monthly_limit: 20000000 }
      ]
    })
  })

  it('validates preset-filled limits against the group total right away', async () => {
    // Preset saved when the total was higher: daily 20M > current 10M total.
    listPresets.mockResolvedValue([
      {
        ...tokenPreset,
        model_limits: [
          { model: 'glm-4.6', daily_limit: 20000000, weekly_limit: null, monthly_limit: null }
        ]
      }
    ])
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    await form.get('[data-test="preset-picker-select"]').setValue('5')
    // Error is visible immediately after filling, before any submit.
    const errors = form.get('[data-test="model-limit-row-errors"]')
    expect(errors.text()).toContain('subscriptionModelLimits.errors.exceedsGroupQuota')
    expect(errors.text()).toContain('20M')
    expect(errors.text()).toContain('10M')

    await form.trigger('submit')
    await flushPromises()
    expect(assign).not.toHaveBeenCalled()
  })

  it('clears the selected preset and reloads when the group changes', async () => {
    listPresets.mockResolvedValue([tokenPreset])
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)
    await form.get('[data-test="preset-picker-select"]').setValue('5')
    expect(
      (form.get('[data-test="preset-picker-select"]').element as HTMLSelectElement).value
    ).toBe('5')

    // Switch to another group: selection cleared, presets reloaded for it.
    listPresets.mockResolvedValue([])
    form.getComponent({ name: 'Select' }).vm.$emit('update:modelValue', 8)
    await flushPromises()
    expect(listPresets).toHaveBeenLastCalledWith(8)
    expect(
      (form.get('[data-test="preset-picker-select"]').element as HTMLSelectElement).value
    ).toBe('')
    expect(form.find('[data-test="preset-picker-empty"]').exists()).toBe(true)
  })

  it('shows the empty state and opens preset creation for the group', async () => {
    listPresets.mockResolvedValue([])
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)

    const empty = form.get('[data-test="preset-picker-empty"]')
    expect(empty.text()).toContain('subscriptionModelLimits.preset.noneForGroup')
    await empty.get('[data-test="preset-picker-create"]').trigger('click')
    await flushPromises()
    // Manager opens (list load without group) with the create editor prefilled.
    expect(listPresets).toHaveBeenCalledWith()
    expect(
      (wrapper.get('[data-test="preset-group-select"]').element as HTMLSelectElement).value
    ).toBe('7')
  })

  it('bulk assign also sends the preset id with the filled limits', async () => {
    listPresets.mockResolvedValue([tokenPreset])
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'admin.subscriptions.assignSubscription')!
      .trigger('click')
    const form = wrapper.get('#assign-subscription-form')
    // Enable batch mode, pick the group and the preset.
    await form.get('input[type="checkbox"]').setValue(true)
    form.getComponent({ name: 'Select' }).vm.$emit('update:modelValue', 7)
    await flushPromises()
    await form.get('[data-test="preset-picker-select"]').setValue('5')

    listUsers.mockResolvedValue({ items: [{ id: 11, email: 'user11@example.com' }] })
    const search = form.get('[data-assign-user-search] input')
    await search.trigger('focus')
    await search.setValue('user11')
    await new Promise((resolve) => setTimeout(resolve, 350))
    await flushPromises()
    await form.get('[data-assign-user-search] button').trigger('click')

    await form.trigger('submit')
    await flushPromises()
    expect(bulkAssign).toHaveBeenCalledWith({
      user_ids: [11],
      group_id: 7,
      validity_days: 30,
      model_limit_preset_id: 5,
      model_limits: [
        { model: 'glm-4.6', daily_limit: 2000000, weekly_limit: null, monthly_limit: 20000000 }
      ]
    })
  })

  it('opens preset management from the toolbar', async () => {
    listPresets.mockResolvedValue([tokenPreset])
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="open-model-limit-presets"]').trigger('click')
    await flushPromises()
    expect(listPresets).toHaveBeenCalledWith()
    const cards = wrapper.findAll('[data-test="preset-card"]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain('Token Pro')
    expect(cards[0].text()).toContain('Token Group')
  })
})
