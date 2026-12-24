import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ModelLimitPresetPicker from '../ModelLimitPresetPicker.vue'
import type { ModelLimitPreset } from '@/api/admin/subscriptions'

const { listPresets } = vi.hoisted(() => ({ listPresets: vi.fn() }))

vi.mock('@/api/admin', () => ({
  adminAPI: { subscriptions: { listModelLimitPresets: listPresets } }
}))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${Object.values(params).join('/')}` : key,
    locale: { value: 'en-US' }
  })
}))

function makePreset(overrides: Partial<ModelLimitPreset>): ModelLimitPreset {
  return {
    id: 1,
    name: 'Preset',
    group_id: 7,
    limit_type: 'tokens',
    model_limits: [{ model: 'glm-4.6', daily_limit: 2_000_000, weekly_limit: null, monthly_limit: null }],
    created_at: '2026-12-24T00:00:00Z',
    updated_at: '2026-12-24T00:00:00Z',
    ...overrides
  }
}

const groupPreset = makePreset({ id: 1, name: 'Token Pro', group_id: 7 })
const otherGroupPreset = makePreset({ id: 2, name: 'Other Group Preset', group_id: 8 })

function mountPicker(props: Record<string, unknown> = {}) {
  return mount(ModelLimitPresetPicker, {
    props: { modelValue: null, groupId: 7, ...props },
    global: { stubs: { Icon: true } }
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  listPresets.mockResolvedValue([groupPreset, otherGroupPreset])
})

describe('ModelLimitPresetPicker', () => {
  it('loads only the selected group presets plus the manual option', async () => {
    const wrapper = mountPicker()
    await flushPromises()

    expect(listPresets).toHaveBeenCalledWith(7)
    const select = wrapper.get('[data-test="preset-picker-select"]')
    expect(select.text()).toContain('subscriptionModelLimits.preset.manual')
    expect(select.text()).toContain('Token Pro')
    expect(select.text()).not.toContain('Other Group Preset')
  })

  it('emits the chosen preset and manual mode', async () => {
    const wrapper = mountPicker()
    await flushPromises()

    await wrapper.get('[data-test="preset-picker-select"]').setValue('1')
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([1])
    expect(wrapper.emitted('select')!.at(-1)).toEqual([groupPreset])

    await wrapper.setProps({ modelValue: 1 })
    await wrapper.get('[data-test="preset-picker-select"]').setValue('')
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([null])
    expect(wrapper.emitted('select')!.at(-1)).toEqual([null])
  })

  it('shows the empty state with a create shortcut when the group has no presets', async () => {
    listPresets.mockResolvedValue([])
    const wrapper = mountPicker()
    await flushPromises()

    const empty = wrapper.get('[data-test="preset-picker-empty"]')
    expect(empty.text()).toContain('subscriptionModelLimits.preset.noneForGroup')
    await empty.get('[data-test="preset-picker-create"]').trigger('click')
    expect(wrapper.emitted('create')).toHaveLength(1)
  })

  it('shows an error with retry', async () => {
    listPresets.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountPicker()
    await flushPromises()
    expect(wrapper.find('[data-test="preset-picker-error"]').exists()).toBe(true)

    listPresets.mockResolvedValue([groupPreset])
    await wrapper.get('[data-test="preset-picker-retry"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="preset-picker-select"]').text()).toContain('Token Pro')
  })

  it('reloads when the group changes or reloadKey bumps', async () => {
    const wrapper = mountPicker()
    await flushPromises()
    expect(listPresets).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ groupId: 8 })
    await flushPromises()
    expect(listPresets).toHaveBeenLastCalledWith(8)
    expect(wrapper.get('[data-test="preset-picker-select"]').text()).toContain('Other Group Preset')

    await wrapper.setProps({ reloadKey: 1 })
    await flushPromises()
    expect(listPresets).toHaveBeenCalledTimes(3)
  })

  it('falls back to manual when the selected preset no longer exists', async () => {
    listPresets.mockResolvedValue([])
    const wrapper = mountPicker({ modelValue: 99 })
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([null])
  })
})
