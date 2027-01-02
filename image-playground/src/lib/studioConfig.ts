import { create } from 'zustand'

// 管理员在主站后台配置的生图工作台参数，经公开设置接口下发。
// 拉不到时用默认值，工作台照常可用。
export interface StudioConfig {
  stream_mode: 'user_default_on' | 'user_default_off' | 'force_off'
  partial_images: number
  default_size: string
  size_tiers: string[]
  default_format: 'png' | 'jpeg' | 'webp'
  default_quality: 'auto' | 'low' | 'medium' | 'high'
  default_moderation: 'auto' | 'low'
  default_n: number
  max_n: number
}

export const DEFAULT_STUDIO_CONFIG: StudioConfig = {
  stream_mode: 'user_default_off',
  partial_images: 2,
  default_size: 'auto',
  size_tiers: ['1K', '2K', '4K'],
  default_format: 'png',
  default_quality: 'auto',
  default_moderation: 'auto',
  default_n: 1,
  max_n: 4,
}

export function normalizeStudioConfig(raw: unknown): StudioConfig {
  const cfg = (raw && typeof raw === 'object' ? raw : {}) as Partial<StudioConfig>
  const tiers = Array.isArray(cfg.size_tiers)
    ? cfg.size_tiers.filter((t) => ['1K', '2K', '4K'].includes(t))
    : []
  const maxN = Math.min(10, Math.max(1, Math.floor(cfg.max_n ?? DEFAULT_STUDIO_CONFIG.max_n) || DEFAULT_STUDIO_CONFIG.max_n))
  return {
    stream_mode: ['user_default_on', 'user_default_off', 'force_off'].includes(cfg.stream_mode ?? '')
      ? cfg.stream_mode as StudioConfig['stream_mode']
      : DEFAULT_STUDIO_CONFIG.stream_mode,
    partial_images: Math.min(3, Math.max(0, Math.floor(cfg.partial_images ?? DEFAULT_STUDIO_CONFIG.partial_images) || 0)),
    default_size: typeof cfg.default_size === 'string' && cfg.default_size.trim() ? cfg.default_size.trim() : 'auto',
    size_tiers: tiers.length ? tiers : [...DEFAULT_STUDIO_CONFIG.size_tiers],
    default_format: ['png', 'jpeg', 'webp'].includes(cfg.default_format ?? '') ? cfg.default_format as StudioConfig['default_format'] : 'png',
    default_quality: ['auto', 'low', 'medium', 'high'].includes(cfg.default_quality ?? '') ? cfg.default_quality as StudioConfig['default_quality'] : 'auto',
    default_moderation: cfg.default_moderation === 'low' ? 'low' : 'auto',
    default_n: Math.min(maxN, Math.max(1, Math.floor(cfg.default_n ?? 1) || 1)),
    max_n: maxN,
  }
}

interface StudioConfigState {
  config: StudioConfig
  loaded: boolean
  setConfig: (config: StudioConfig) => void
}

export const useStudioConfig = create<StudioConfigState>((set) => ({
  config: DEFAULT_STUDIO_CONFIG,
  loaded: false,
  setConfig: (config) => set({ config, loaded: true }),
}))

export async function fetchStudioConfig(): Promise<StudioConfig> {
  try {
    const res = await fetch('/api/v1/settings/public', { headers: { Accept: 'application/json' } })
    if (!res.ok) return DEFAULT_STUDIO_CONFIG
    const body = await res.json()
    const config = normalizeStudioConfig(body?.data?.image_studio_config ?? body?.image_studio_config)
    useStudioConfig.getState().setConfig(config)
    return config
  } catch {
    return DEFAULT_STUDIO_CONFIG
  }
}
