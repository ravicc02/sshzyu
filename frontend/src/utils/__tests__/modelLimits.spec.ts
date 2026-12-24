import { describe, expect, it } from 'vitest'
import {
  formatModelLimitValue,
  inferModelLimitKind,
  modelLimitDraftsToPayload,
  modelLimitMaxPercent,
  modelProviderInfo,
  validateModelLimitDrafts
} from '../modelLimits'

describe('inferModelLimitKind', () => {
  it('defaults to usd without a group or base limits', () => {
    expect(inferModelLimitKind(null)).toBe('usd')
    expect(inferModelLimitKind({})).toBe('usd')
  })

  it('usd wins over tokens and requests, tokens win over requests', () => {
    expect(
      inferModelLimitKind({ daily_limit_usd: 5, daily_token_limit: 100, daily_request_limit: 10 })
    ).toBe('usd')
    expect(inferModelLimitKind({ weekly_token_limit: 100, daily_request_limit: 10 })).toBe('tokens')
    expect(inferModelLimitKind({ monthly_request_limit: 10 })).toBe('requests')
  })

  it('treats a configured 0 as present, like the group editor', () => {
    expect(inferModelLimitKind({ daily_limit_usd: 0, daily_token_limit: 100 })).toBe('usd')
  })
})

describe('validateModelLimitDrafts', () => {
  it('accepts a valid row with an empty window', () => {
    expect(
      validateModelLimitDrafts(
        [{ model: 'gpt-5', daily_limit: 2.5, weekly_limit: null, monthly_limit: '' }],
        'usd'
      )
    ).toEqual([])
  })

  it('flags missing model, duplicates, and rows without any limit', () => {
    const issues = validateModelLimitDrafts(
      [
        { model: ' ', daily_limit: 1, weekly_limit: null, monthly_limit: null },
        { model: 'gpt-5', daily_limit: null, weekly_limit: null, monthly_limit: null },
        { model: 'gpt-5', daily_limit: 1, weekly_limit: null, monthly_limit: null }
      ],
      'usd'
    )
    expect(issues).toContainEqual({ index: 0, code: 'modelRequired' })
    expect(issues).toContainEqual({ index: 1, code: 'limitRequired' })
    expect(issues).toContainEqual({ index: 2, code: 'duplicateModel' })
  })

  it('rejects non-positive limits and fractional token/request limits', () => {
    expect(
      validateModelLimitDrafts(
        [{ model: 'glm-4', daily_limit: 0, weekly_limit: -1, monthly_limit: 1.5 }],
        'tokens'
      )
    ).toEqual([
      { index: 0, code: 'limitInvalid', window: 'daily' },
      { index: 0, code: 'limitInvalid', window: 'weekly' },
      { index: 0, code: 'limitInteger', window: 'monthly' }
    ])
    // Fractional USD limits are fine.
    expect(
      validateModelLimitDrafts(
        [{ model: 'gpt-5', daily_limit: 0.5, weekly_limit: null, monthly_limit: null }],
        'usd'
      )
    ).toEqual([])
  })
})

describe('modelLimitDraftsToPayload', () => {
  it('omits the field entirely when there are no rows', () => {
    expect(modelLimitDraftsToPayload([])).toBeUndefined()
  })

  it('trims model names and normalizes empty windows to null', () => {
    expect(
      modelLimitDraftsToPayload([
        { model: ' claude-sonnet-4-5 ', daily_limit: '3', weekly_limit: '', monthly_limit: null }
      ])
    ).toEqual([
      { model: 'claude-sonnet-4-5', daily_limit: 3, weekly_limit: null, monthly_limit: null }
    ])
  })
})

describe('formatModelLimitValue', () => {
  it('formats each unit', () => {
    expect(formatModelLimitValue(2.5, 'usd', 'en-US')).toBe('$2.50')
    expect(formatModelLimitValue(0, 'usd', 'en-US')).toBe('$0.00')
    expect(formatModelLimitValue(1_500_000, 'tokens', 'en-US')).toBe('1.5M')
    expect(formatModelLimitValue(2_000_000_000, 'tokens', 'en-US')).toBe('2B')
    expect(formatModelLimitValue(0, 'tokens', 'en-US')).toBe('0')
    expect(formatModelLimitValue(1200, 'requests', 'en-US')).toBe('1,200')
  })
})

describe('modelLimitMaxPercent', () => {
  it('uses the most-consumed capped window and ignores uncapped ones', () => {
    expect(
      modelLimitMaxPercent({
        model: 'gpt-5',
        daily_limit: 10,
        weekly_limit: null,
        monthly_limit: 100,
        daily_usage: 9,
        weekly_usage: 999,
        monthly_usage: 10
      })
    ).toBe(90)
  })
})

describe('modelProviderInfo', () => {
  it('maps GPT models to ChatGPT and known families to their brand', () => {
    expect(modelProviderInfo('gpt-5-codex')).toEqual({ label: 'ChatGPT', known: true })
    expect(modelProviderInfo('claude-sonnet-4-5').label).toBe('Claude')
    expect(modelProviderInfo('gemini-2.5-pro').label).toBe('Gemini')
    expect(modelProviderInfo('grok-4').label).toBe('Grok')
    expect(modelProviderInfo('deepseek-v3').label).toBe('DeepSeek')
    expect(modelProviderInfo('glm-4.6').label).toBe('GLM')
    expect(modelProviderInfo('kimi-k2').label).toBe('Kimi')
    expect(modelProviderInfo('openai/gpt-5').label).toBe('ChatGPT')
  })

  it('falls back to a text badge for unknown models', () => {
    expect(modelProviderInfo('acme-turbo-1')).toEqual({ label: 'Acme', known: false })
  })
})
