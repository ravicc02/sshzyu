export const MAIN_RECHARGE_MENU = 'ed47558cbb4346a5'
export const RECHARGE_URL_MAX_LENGTH = 2048

export function resellerRechargeUrl(value: string): string {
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

// wzyp 充值页直嵌 iframe 会被 WAF 挑战挡成空白，走本站同源代理转发显示；
// 其他域名保持直嵌。新窗口打开仍用原链接。
export function rechargeEmbedUrl(value: string): string {
  const raw = resellerRechargeUrl(value)
  if (!raw) return ''
  try {
    const url = new URL(raw)
    const host = url.hostname.toLowerCase()
    if (host === 'wzyp.cn' || host.endsWith('.wzyp.cn')) {
      return `/api/v1/recharge-proxy/${host}${url.pathname}${url.search}`
    }
    return raw
  } catch {
    return ''
  }
}
