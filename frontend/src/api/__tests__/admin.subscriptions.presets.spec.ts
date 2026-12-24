import { beforeEach, describe, expect, it, vi } from 'vitest'
import { subscriptionsAPI } from '../admin/subscriptions'

const { get, post, put, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  del: vi.fn()
}))
vi.mock('../client', () => ({ apiClient: { get, post, put, delete: del } }))

const preset = {
  id: 5,
  name: 'Token Pro',
  group_id: 7,
  limit_type: 'tokens',
  model_limits: [{ model: 'glm-4.6', daily_limit: 2_000_000, weekly_limit: null, monthly_limit: null }],
  created_at: '2026-12-24T00:00:00Z',
  updated_at: '2026-12-24T00:00:00Z'
}
const request = { name: 'Token Pro', group_id: 7, model_limits: preset.model_limits }

describe('admin model limit preset APIs', () => {
  beforeEach(() => vi.clearAllMocks())

  it('lists presets, optionally filtered by group', async () => {
    get.mockResolvedValue({ data: [preset] })
    expect(await subscriptionsAPI.listModelLimitPresets()).toEqual([preset])
    expect(get).toHaveBeenCalledWith('/admin/subscriptions/model-limit-presets', {
      params: undefined
    })

    expect(await subscriptionsAPI.listModelLimitPresets(7)).toEqual([preset])
    expect(get).toHaveBeenLastCalledWith('/admin/subscriptions/model-limit-presets', {
      params: { group_id: 7 }
    })
  })

  it('creates, updates and deletes presets', async () => {
    post.mockResolvedValue({ data: preset })
    expect(await subscriptionsAPI.createModelLimitPreset(request)).toEqual(preset)
    expect(post).toHaveBeenCalledWith('/admin/subscriptions/model-limit-presets', request)

    put.mockResolvedValue({ data: preset })
    expect(await subscriptionsAPI.updateModelLimitPreset(5, request)).toEqual(preset)
    expect(put).toHaveBeenCalledWith('/admin/subscriptions/model-limit-presets/5', request)

    del.mockResolvedValue({ data: { message: 'ok' } })
    expect(await subscriptionsAPI.deleteModelLimitPreset(5)).toEqual({ message: 'ok' })
    expect(del).toHaveBeenCalledWith('/admin/subscriptions/model-limit-presets/5')
  })
})
