import { describe, expect, it } from 'vitest'
import { DEFAULT_STUDIO_CONFIG, normalizeStudioConfig } from './studioConfig'

describe('normalizeStudioConfig', () => {
  it('falls back to defaults for missing config', () => {
    expect(normalizeStudioConfig(undefined)).toEqual(DEFAULT_STUDIO_CONFIG)
  })

  it('keeps admin values and clamps ranges', () => {
    const cfg = normalizeStudioConfig({
      stream_mode: 'force_off',
      partial_images: 9,
      default_size: '3840x2160',
      size_tiers: ['2K', '4K', '8K'],
      default_format: 'webp',
      default_quality: 'high',
      default_moderation: 'low',
      default_n: 8,
      max_n: 4,
    })
    expect(cfg.stream_mode).toBe('force_off')
    expect(cfg.partial_images).toBe(3)
    expect(cfg.size_tiers).toEqual(['2K', '4K'])
    expect(cfg.default_n).toBe(4)
    expect(cfg.max_n).toBe(4)
  })
})
