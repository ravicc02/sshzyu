export const MAIN_RECHARGE_MENU = 'ed47558cbb4346a5'
export const RECHARGE_URL_MAX_LENGTH = 2048

export function resellerRechargeUrl(value?: string | null): string {
  if (!value) return ''
  const raw = value.trim()
  if (!raw || raw.length > RECHARGE_URL_MAX_LENGTH || /[\s\u0000-\u001f\u007f\\]/u.test(raw) || !/^https:\/\//i.test(raw)) return ''

  try {
    const url = new URL(raw)
    if (!url.hostname || url.username || url.password) return ''
    return url.protocol === 'https:' ? url.href : ''
  } catch {
    return ''
  }
}

