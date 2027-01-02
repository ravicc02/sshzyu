import { describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { resellerRoutes } from '../reseller'

describe('reseller workspace routes', () => {
  it('keeps both group pages and the reseller child when the main-site group route registers last', () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [...resellerRoutes, { path: '/admin/groups', name: 'AdminGroups', component: {} }]
    })
    const distribution = router.resolve('/admin/resellers/groups?tenant=8')
    expect(distribution.name).toBe('ResellerGroupDistribution')
    expect(distribution.meta.requiresAdmin).toBe(true)
    expect(distribution.matched).toHaveLength(2)
    expect(distribution.matched[1].components?.default).toBeTypeOf('function')
    expect(router.resolve({ name: 'AdminGroups' }).path).toBe('/admin/groups')
    for (const record of resellerRoutes) {
      expect(router.resolve(record.path).matched).toHaveLength(2)
    }
  })
})
