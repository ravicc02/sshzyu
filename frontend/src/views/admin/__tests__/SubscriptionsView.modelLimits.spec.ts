import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'

const { list, assign, bulkAssign, listUsers, getAllGroups, showError } = vi.hoisted(() => ({
  list: vi.fn(),
  assign: vi.fn(),
  bulkAssign: vi.fn(),
  listUsers: vi.fn(),
  getAllGroups: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    subscriptions: { list, assign, bulkAssign, bulkAction: vi.fn() },
    groups: { getAll: getAllGroups },
    users: { list: listUsers }
  }
}))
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
})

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

  it('omits model_limits when no rows are added', async () => {
    const wrapper = mountView()
    await flushPromises()
    const form = await openAssignWithUserAndGroup(wrapper)
    await form.trigger('submit')
    await flushPromises()
    expect(assign).toHaveBeenCalledWith({ user_id: 11, group_id: 7, validity_days: 30 })
  })
})
