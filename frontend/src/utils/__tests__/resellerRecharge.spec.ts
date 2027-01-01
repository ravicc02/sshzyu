import { describe, expect, it } from 'vitest'
import { resellerRechargeUrl } from '../resellerRecharge'

describe('reseller recharge', () => {
  it.each(['', ' ', 'http://localhost:8443/', '//store.example.com', 'data:text/html,a', 'https://user:pass@example.com', 'javascript:void(0)', 'https://x.example/a b'])('rejects %s', value => {
    expect(resellerRechargeUrl(value)).toBe('')
  })
  it.each([undefined, null])('returns empty for %s', value => {
    expect(resellerRechargeUrl(value)).toBe('')
  })
  it('does not add customer data to the store URL', () => {
    const url = 'https://store.example.org/checkout?product=7'
    expect(resellerRechargeUrl('  ' + url + ' ')).toBe(url)
  })
})
