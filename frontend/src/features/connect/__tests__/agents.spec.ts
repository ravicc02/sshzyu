import { describe, expect, it } from 'vitest'
import { buildCcSwitchDeeplink, buildMagpieDeeplink } from '../agents'

describe('connect deeplinks', () => {
  it('builds CC Switch provider link in the verified KeysView format', () => {
    const url = new URL(buildCcSwitchDeeplink('claude', 'sk-test'))
    expect(url.protocol).toBe('ccswitch:')
    expect(url.host).toBe('v1')
    expect(url.pathname).toBe('/import')
    expect(url.searchParams.get('resource')).toBe('provider')
    expect(url.searchParams.get('app')).toBe('claude')
    expect(url.searchParams.get('endpoint')).toBe('https://sshzyu.com')
    expect(url.searchParams.get('apiKey')).toBe('sk-test')
    expect(url.searchParams.get('model')).toBe('claude-sonnet-4-5')
    expect(url.searchParams.get('configFormat')).toBe('json')
    expect(url.searchParams.get('enabled')).toBeNull()
  })

  it('defaults app to claude on the overview page', () => {
    const url = new URL(buildCcSwitchDeeplink(undefined, 'sk-test'))
    expect(url.searchParams.get('app')).toBe('claude')
  })

  it('builds magpie link unchanged', () => {
    const url = new URL(buildMagpieDeeplink('sk-test', 'codex'))
    expect(url.protocol).toBe('magpie:')
    expect(url.searchParams.get('apiKey')).toBe('sk-test')
  })
})
