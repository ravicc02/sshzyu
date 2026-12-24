import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LotteryManageView from '../LotteryManageView.vue'

const mocks = vi.hoisted(() => ({
  listDraws: vi.fn(),
  getActivities: vi.fn(),
  getPrizes: vi.fn(),
  approveDraw: vi.fn(),
  rejectDraw: vi.fn(),
  retryFulfillment: vi.fn(),
  reverseGrant: vi.fn(),
  updatePrize: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin/lottery', () => ({
  listDraws: mocks.listDraws,
  getActivities: mocks.getActivities,
  getPrizes: mocks.getPrizes,
  updateActivity: vi.fn(),
  updatePrize: mocks.updatePrize,
  updatePrizeWeights: vi.fn(),
  retryFulfillment: mocks.retryFulfillment,
  adjustDraws: vi.fn(),
  approveDraw: mocks.approveDraw,
  rejectDraw: mocks.rejectDraw,
  reverseGrant: mocks.reverseGrant
}))

vi.mock('@/api/admin/usage', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/admin/usage')>()
  return { ...actual, searchUsers: vi.fn().mockResolvedValue([]) }
})
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess: mocks.showSuccess, showError: mocks.showError })
}))
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

const draws = [
  {
    id: 1, user_id: 10, activity_id: 1, prize_id: 2, prize_name: 'Balance', prize_type: 'balance_bonus',
    prize_value: 1, rules_version: 1, source: 'first', balance_spent_at_draw: 0,
    fulfillment_status: 'pending_review', fulfilled_at: null, created_at: '2026-10-03T00:00:00Z'
  },
  {
    id: 2, user_id: 11, activity_id: 1, prize_id: 3, prize_name: 'Granted', prize_type: 'balance_bonus',
    prize_value: 1, rules_version: 1, source: 'threshold', balance_spent_at_draw: 1,
    fulfillment_status: 'granted', fulfilled_at: '2026-10-03T00:00:00Z', created_at: '2026-10-03T00:00:00Z'
  }
]

function mountView() {
  return mount(LotteryManageView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
        BaseDialog: { template: '<div v-if="show"><slot /><slot name="footer" /></div>', props: ['show'] },
        EmptyState: { template: '<div />' },
        Icon: true,
        Pagination: true,
        Select: true
      }
    }
  })
}

describe('LotteryManageView bulk actions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.listDraws.mockResolvedValue({ items: draws, total: draws.length, page: 1, page_size: 20, pages: 1 })
    mocks.getActivities.mockResolvedValue({ activities: [] })
    mocks.getPrizes.mockResolvedValue({ prizes: [] })
    mocks.approveDraw.mockImplementation(async (id: number) => ({ draw: { ...draws[0], id, fulfillment_status: 'granted' } }))
  })

  it('runs a bulk approve only for selected rows eligible for approval', async () => {
    const wrapper = mountView()
    await flushPromises()

    const rowCheckboxes = wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')
    expect(rowCheckboxes).toHaveLength(2)
    await rowCheckboxes[0].setValue(true)
    await rowCheckboxes[1].setValue(true)

    const approve = wrapper.get('[data-test="bulk-approve"]')
    expect(approve.text()).toContain('1')
    await approve.trigger('click')
    await flushPromises()

    expect(mocks.approveDraw).toHaveBeenCalledTimes(1)
    expect(mocks.approveDraw).toHaveBeenCalledWith(1)
    expect(mocks.showSuccess).toHaveBeenCalled()
  })
})

describe('LotteryManageView prize stock reset action', () => {
  const activity = {
    id: 1, name: '活动', status: 'active', tier_mode: 'fixed', tier_definitions: [],
    starts_at: null, ends_at: null, rules_version: 1
  }
  const prize = (id: number, stock: number) => ({
    id, activity_id: 1, name: `奖品${id}`, prize_type: 'balance_bonus', value: 1,
    weight: 10, min_tier: 0, tier_weights: {}, stock, stock_issued: stock > 0 ? stock : 0,
    enabled: true, sort_order: id
  })

  beforeEach(() => {
    mocks.getActivities.mockResolvedValue({ activities: [activity] })
    mocks.getPrizes.mockResolvedValue({ prizes: [prize(1, 5), prize(2, -1)] })
    mocks.updatePrize.mockResolvedValue({ updated: true })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
  })

  it('resets stock from the actions column and disables it for unlimited stock', async () => {
    const wrapper = mountView()
    await flushPromises()
    const configTab = wrapper.findAll('button').find((b) => b.text().includes('admin.lottery.tabConfig'))
    await configTab!.trigger('click')
    await flushPromises()

    const resetButtons = wrapper.findAll('[data-test="reset-prize-stock"]')
    expect(resetButtons).toHaveLength(2)
    expect((resetButtons[1].element as HTMLButtonElement).disabled).toBe(true)

    await resetButtons[0].trigger('click')
    await flushPromises()

    expect(window.confirm).toHaveBeenCalled()
    expect(mocks.updatePrize).toHaveBeenCalledWith(
      1,
      { stock: 5, reset_stock: true },
      expect.any(String)
    )
    expect(mocks.showSuccess).toHaveBeenCalled()
    // 重置后刷新奖品列表（挂载时已加载一次）
    expect(mocks.getPrizes.mock.calls.length).toBeGreaterThan(1)
  })

  it('does not offer a reset-stock checkbox in the prize edit dialog', async () => {
    const wrapper = mountView()
    await flushPromises()
    const configTab = wrapper.findAll('button').find((b) => b.text().includes('admin.lottery.tabConfig'))
    await configTab!.trigger('click')
    await flushPromises()

    const editButton = wrapper.findAll('button').find((b) => b.text().includes('common.edit'))
    await editButton!.trigger('click')
    await flushPromises()

    // 编辑弹窗已打开（BaseDialog stub 不渲染 title prop，以表单字段为准）
    expect(wrapper.text()).toContain('admin.lottery.prizeStockHint')
    expect(wrapper.findAll('input[type="checkbox"]')).toHaveLength(0)
  })
})
