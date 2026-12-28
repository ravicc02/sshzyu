export const RECHARGE_URL_MAX_LENGTH = 2048

/** The preview also accepts HTTP fixtures on the local machine. */
export function resellerRechargeUrl(value: string): string {
  const raw = value.trim()
  if (!raw || raw.length > RECHARGE_URL_MAX_LENGTH || /[\s\u0000-\u001f\u007f\\]/u.test(raw) || !/^https?:\/\//i.test(raw)) return ''

  try {
    const url = new URL(raw)
    if (!url.hostname || url.username || url.password) return ''
    if (url.protocol === 'https:') return url.href
    const local = url.hostname === 'localhost' || url.hostname === '127.0.0.1' || url.hostname === '[::1]' || url.hostname.endsWith('.localhost')
    return url.protocol === 'http:' && local ? url.href : ''
  } catch {
    return ''
  }
}
