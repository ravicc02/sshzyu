import type {
  Group,
  SubscriptionModelLimit,
  SubscriptionModelLimitInput
} from '@/types'

/**
 * Per-model subscription limits share the group's primary quota unit.
 * Inference mirrors the group editor (GroupsView.inferSubscriptionQuotaMode):
 * any USD limit wins, then token limits, then request limits; a group with
 * no base limits defaults to USD.
 */
export type ModelLimitKind = 'usd' | 'tokens' | 'requests'

export type ModelLimitWindow = 'daily' | 'weekly' | 'monthly'

export const MODEL_LIMIT_WINDOWS: ModelLimitWindow[] = ['daily', 'weekly', 'monthly']

type GroupQuotaFields = Pick<
  Group,
  | 'daily_limit_usd'
  | 'weekly_limit_usd'
  | 'monthly_limit_usd'
  | 'daily_token_limit'
  | 'weekly_token_limit'
  | 'monthly_token_limit'
  | 'daily_request_limit'
  | 'weekly_request_limit'
  | 'monthly_request_limit'
>

export function inferModelLimitKind(
  group: Partial<GroupQuotaFields> | null | undefined
): ModelLimitKind {
  if (!group) return 'usd'
  const hasUsd = [group.daily_limit_usd, group.weekly_limit_usd, group.monthly_limit_usd].some(
    (value) => value != null
  )
  const hasTokens = [
    group.daily_token_limit,
    group.weekly_token_limit,
    group.monthly_token_limit
  ].some((value) => value != null)
  const hasRequests = [
    group.daily_request_limit,
    group.weekly_request_limit,
    group.monthly_request_limit
  ].some((value) => value != null)
  if (hasRequests && !hasUsd && !hasTokens) return 'requests'
  return hasTokens && !hasUsd ? 'tokens' : 'usd'
}

/** Group total quota (总配额) per window, in the model-limit unit. A null
 * cap means the group sets no total for that window, so a single model's
 * limit is unbounded there (still must be > 0 when filled). */
export type ModelLimitGroupCaps = Record<ModelLimitWindow, number | null>

const GROUP_CAP_FIELDS: Record<ModelLimitKind, Record<ModelLimitWindow, keyof GroupQuotaFields>> = {
  usd: {
    daily: 'daily_limit_usd',
    weekly: 'weekly_limit_usd',
    monthly: 'monthly_limit_usd'
  },
  tokens: {
    daily: 'daily_token_limit',
    weekly: 'weekly_token_limit',
    monthly: 'monthly_token_limit'
  },
  requests: {
    daily: 'daily_request_limit',
    weekly: 'weekly_request_limit',
    monthly: 'monthly_request_limit'
  }
}

/**
 * Read the group's total quota for the model-limit unit from the group DTO
 * (daily/weekly/monthly × USD/token/request fields are all present).
 * A configured 0 is treated as "no total cap", matching how the rest of
 * the UI treats falsy group limits as unlimited.
 */
export function groupModelLimitCaps(
  group: Partial<GroupQuotaFields> | null | undefined,
  kind: ModelLimitKind = inferModelLimitKind(group)
): ModelLimitGroupCaps {
  const fields = GROUP_CAP_FIELDS[kind]
  const caps = {} as ModelLimitGroupCaps
  for (const window of MODEL_LIMIT_WINDOWS) {
    const value = group?.[fields[window]]
    caps[window] = value != null && value > 0 ? value : null
  }
  return caps
}

export function hasAnyGroupCap(caps: ModelLimitGroupCaps | null | undefined): boolean {
  return !!caps && MODEL_LIMIT_WINDOWS.some((window) => caps[window] != null)
}

/** Editable row in the assign form; '' comes from a cleared number input. */
export interface ModelLimitDraft {
  model: string
  daily_limit: number | string | null
  weekly_limit: number | string | null
  monthly_limit: number | string | null
}

export function emptyModelLimitDraft(): ModelLimitDraft {
  return { model: '', daily_limit: null, weekly_limit: null, monthly_limit: null }
}

export type ModelLimitErrorCode =
  | 'modelRequired'
  | 'duplicateModel'
  | 'limitRequired'
  | 'limitInvalid'
  | 'limitInteger'
  | 'exceedsGroupQuota'
  | 'tooMany'

export interface ModelLimitIssue {
  /** Row index, or -1 for a whole-list issue. */
  index: number
  code: ModelLimitErrorCode
  window?: ModelLimitWindow
  /** Offending value, for exceedsGroupQuota messages. */
  value?: number
  /** Group total quota the value exceeded, for exceedsGroupQuota. */
  cap?: number
}

export const MAX_MODEL_LIMITS = 50

function parseDraftLimit(value: number | string | null | undefined): number | null {
  if (value === null || value === undefined || value === '') return null
  const parsed = typeof value === 'number' ? value : Number(value)
  return parsed
}

/**
 * Validate editable rows. Rules per selected model: at least one of
 * daily/weekly/monthly filled with a value > 0; an empty window means no
 * cap for that window; 0 (or negative) is invalid, never "unlimited".
 * When group caps are given, a single model's limit may not exceed the
 * same window's group total quota. The sum across models may exceed the
 * total (see modelLimitQuotaWarnings) — the total stays a hard ceiling.
 */
export function validateModelLimitDrafts(
  drafts: ModelLimitDraft[],
  kind: ModelLimitKind,
  caps?: ModelLimitGroupCaps | null
): ModelLimitIssue[] {
  const issues: ModelLimitIssue[] = []
  if (drafts.length > MAX_MODEL_LIMITS) {
    issues.push({ index: -1, code: 'tooMany' })
  }
  const seen = new Set<string>()
  drafts.forEach((draft, index) => {
    const model = draft.model.trim()
    if (!model) {
      issues.push({ index, code: 'modelRequired' })
    } else if (seen.has(model)) {
      issues.push({ index, code: 'duplicateModel' })
    } else {
      seen.add(model)
    }
    let hasLimit = false
    for (const window of MODEL_LIMIT_WINDOWS) {
      const value = parseDraftLimit(draft[`${window}_limit`])
      if (value === null) continue
      hasLimit = true
      if (!Number.isFinite(value) || value <= 0) {
        issues.push({ index, code: 'limitInvalid', window })
      } else if (kind !== 'usd' && !Number.isInteger(value)) {
        issues.push({ index, code: 'limitInteger', window })
      } else if (caps?.[window] != null && value > caps[window]) {
        issues.push({ index, code: 'exceedsGroupQuota', window, value, cap: caps[window] })
      }
    }
    if (!hasLimit) {
      issues.push({ index, code: 'limitRequired' })
    }
  })
  return issues
}

export interface ModelLimitQuotaWarning {
  window: ModelLimitWindow
  /** Sum of all models' filled limits in this window. */
  sum: number
  cap: number
}

/**
 * Non-blocking warning: the models' limits in a window add up to more
 * than the group total quota. Saving is allowed; the total quota is the
 * hard ceiling, so whichever model reaches it first stops first.
 */
export function modelLimitQuotaWarnings(
  drafts: ModelLimitDraft[],
  caps: ModelLimitGroupCaps | null | undefined
): ModelLimitQuotaWarning[] {
  if (!caps) return []
  const warnings: ModelLimitQuotaWarning[] = []
  for (const window of MODEL_LIMIT_WINDOWS) {
    const cap = caps[window]
    if (cap == null) continue
    let sum = 0
    for (const draft of drafts) {
      const value = parseDraftLimit(draft[`${window}_limit`])
      if (value != null && Number.isFinite(value) && value > 0) sum += value
    }
    if (sum > cap) warnings.push({ window, sum, cap })
  }
  return warnings
}

/** Render one validation issue through the caller's i18n `t`, with the
 * window name and the concrete numbers for quota violations. */
export function formatModelLimitIssue(
  issue: ModelLimitIssue,
  kind: ModelLimitKind,
  locale: string | undefined,
  translate: (key: string, params?: Record<string, unknown>) => string
): string {
  const params: Record<string, unknown> = { max: MAX_MODEL_LIMITS }
  if (issue.window) {
    params.window = translate(`subscriptionModelLimits.${issue.window}`)
  }
  if (issue.value != null) params.value = formatModelLimitValue(issue.value, kind, locale)
  if (issue.cap != null) params.cap = formatModelLimitValue(issue.cap, kind, locale)
  return translate(`subscriptionModelLimits.errors.${issue.code}`, params)
}

/** Convert valid drafts to the API payload; returns undefined when empty so
 * the field is omitted entirely for plain assignments. */
export function modelLimitDraftsToPayload(
  drafts: ModelLimitDraft[]
): SubscriptionModelLimitInput[] | undefined {
  if (drafts.length === 0) return undefined
  return drafts.map((draft) => ({
    model: draft.model.trim(),
    daily_limit: parseDraftLimit(draft.daily_limit),
    weekly_limit: parseDraftLimit(draft.weekly_limit),
    monthly_limit: parseDraftLimit(draft.monthly_limit)
  }))
}

export function formatModelLimitValue(
  value: number | null | undefined,
  kind: ModelLimitKind,
  locale?: string
): string {
  const amount = value ?? 0
  if (kind === 'usd') {
    return `$${amount.toLocaleString(locale, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2
    })}`
  }
  if (kind === 'tokens') {
    if (amount >= 1_000_000_000) return `${trimAmount(amount / 1_000_000_000)}B`
    if (amount >= 1_000_000) return `${trimAmount(amount / 1_000_000)}M`
    if (amount >= 1_000) return `${trimAmount(amount / 1_000)}K`
    return amount.toLocaleString(locale)
  }
  return amount.toLocaleString(locale)
}

function trimAmount(value: number): string {
  return String(Number(value.toFixed(value >= 10 ? 1 : 2)))
}

/** Highest usage percentage across capped windows of one model limit. */
export function modelLimitMaxPercent(limit: SubscriptionModelLimit): number {
  let max = 0
  for (const window of MODEL_LIMIT_WINDOWS) {
    const cap = limit[`${window}_limit`]
    if (cap != null && cap > 0) {
      max = Math.max(max, ((limit[`${window}_usage`] || 0) / cap) * 100)
    }
  }
  return max
}

export interface ModelProviderInfo {
  /** Brand label shown next to the logo, e.g. ChatGPT for GPT models. */
  label: string
  /** True when ModelIcon has a real logo for this model. */
  known: boolean
}

const PROVIDER_RULES: Array<{ label: string; test: (model: string) => boolean }> = [
  {
    label: 'ChatGPT',
    test: (m) =>
      m.startsWith('gpt') ||
      m.startsWith('o1') ||
      m.startsWith('o3') ||
      m.startsWith('o4') ||
      m.includes('chatgpt') ||
      m.includes('codex') ||
      m.includes('dall-e') ||
      m.includes('whisper') ||
      m.includes('sora') ||
      m.includes('text-embedding-3')
  },
  { label: 'Claude', test: (m) => m.includes('claude') || m.includes('anthropic') },
  {
    label: 'Gemini',
    test: (m) => m.includes('gemini') || m.includes('gemma') || m.includes('imagen') || m.includes('veo-')
  },
  { label: 'Grok', test: (m) => m.includes('grok') },
  { label: 'DeepSeek', test: (m) => m.includes('deepseek') },
  {
    label: 'GLM',
    test: (m) => m.includes('glm') || m.includes('chatglm') || m.includes('cogview') || m.includes('cogvideo')
  },
  { label: 'Kimi', test: (m) => m.includes('kimi') || m.includes('moonshot') },
  { label: 'Qwen', test: (m) => m.includes('qwen') || m.includes('qwq') },
  { label: 'MiniMax', test: (m) => m.includes('minimax') || m.includes('abab') },
  { label: 'Doubao', test: (m) => m.includes('doubao') },
  { label: 'ERNIE', test: (m) => m.includes('ernie') || m.includes('wenxin') },
  { label: 'Hunyuan', test: (m) => m.includes('hunyuan') },
  { label: 'Spark', test: (m) => m.includes('spark') },
  { label: 'Llama', test: (m) => m.includes('llama') },
  {
    label: 'Mistral',
    test: (m) => m.includes('mistral') || m.includes('mixtral') || m.includes('codestral')
  },
  { label: 'Cohere', test: (m) => m.includes('command') || m.includes('c4ai-') },
  { label: 'Perplexity', test: (m) => m.includes('perplexity') || m.includes('pplx') },
  { label: 'Midjourney', test: (m) => m.includes('midjourney') || m.startsWith('mj_') },
  { label: 'Ollama', test: (m) => m.includes('ollama') },
  { label: 'Yi', test: (m) => m.startsWith('yi-') || m.startsWith('yi ') }
]

export function modelProviderInfo(model: string): ModelProviderInfo {
  const normalized = model.trim().toLowerCase()
  // Strip a vendor prefix like "openai/gpt-5" before matching rules that
  // anchor at the start, but keep the full string for substring rules.
  const bare = normalized.includes('/') ? normalized.split('/').pop() || normalized : normalized
  for (const rule of PROVIDER_RULES) {
    if (rule.test(bare) || rule.test(normalized)) {
      return { label: rule.label, known: true }
    }
  }
  // Text-badge fallback: first segment of the model name, e.g. "acme" from
  // "acme-turbo-1". Never empty so the badge always renders something.
  const head = bare.split(/[-_/\s.]/).filter(Boolean)[0] || bare || '?'
  return { label: head.charAt(0).toUpperCase() + head.slice(1), known: false }
}
