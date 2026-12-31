import { describe, expect, it } from 'vitest'
import { AGENT_GUIDES, buildCcSwitchDeeplink, buildMagpieDeeplink } from '../agents'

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

  it('builds pi and dsh CC Switch links with /v1 endpoint, model and apiFormat', () => {
    const pi = new URL(buildCcSwitchDeeplink('pi', 'sk-test'))
    expect(pi.searchParams.get('app')).toBe('pi')
    expect(pi.searchParams.get('endpoint')).toBe('https://sshzyu.com/v1')
    expect(pi.searchParams.get('model')).toBe('claude-sonnet-4-5')
    expect(pi.searchParams.get('apiFormat')).toBe('openai_responses')
    const dsh = new URL(buildCcSwitchDeeplink('dsh', 'sk-test'))
    expect(dsh.searchParams.get('app')).toBe('dsh')
    expect(dsh.searchParams.get('endpoint')).toBe('https://sshzyu.com/v1')
    expect(dsh.searchParams.get('model')).toBe('deepseek-v4.1-flash')
    expect(dsh.searchParams.get('apiFormat')).toBe('openai_chat')
  })

  it('offers both import tools on pi and DeepSeek Harness guides', () => {
    for (const slug of ['pi', 'deepseek-harness']) {
      const guide = AGENT_GUIDES.find((g) => g.slug === slug)
      expect(guide?.importTools).toEqual(['cc-switch', 'magpie'])
      expect(guide?.ccApp).toBe(slug === 'pi' ? 'pi' : 'dsh')
    }
  })

  it('builds magpie link unchanged', () => {
    const url = new URL(buildMagpieDeeplink('sk-test', 'codex'))
    expect(url.protocol).toBe('magpie:')
    expect(url.searchParams.get('apiKey')).toBe('sk-test')
  })
})
