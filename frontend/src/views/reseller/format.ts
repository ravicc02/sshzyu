import type { Code, Domain, Status, Summary } from '@/composables/useResellerMock'

export const statusLabel: Record<Status,string> = { active: '正常', paused: '停服', sealed: '封停' }
export const dnsLabel: Record<Domain['status'],string> = { active: '已生效', pending: '待解析', issuing: '签发中' }
export const codeLabel: Record<Code['state'],string> = { stock: '库存', sold: '已售未兑', redeemed: '已兑', void: '作废' }
export const low = (t: Summary) => t.spendable <= 0 || t.spendable < t.daily * 3
export const atRisk = (t: Summary) => t.coverage !== null && t.coverage < 100
export const coverage = (t: Summary) => t.coverage === null ? '—' : t.coverage.toFixed(1) + '%'
export const money = (v: number, precision = 2) => v.toLocaleString('en-US', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: precision })
export const time = (v: string) => v ? v.slice(0,16).replace('T',' ') : '—'
export const rate = (v: number) => v.toLocaleString('en-US', { maximumFractionDigits: 8, useGrouping: false }) + '×'
export const date = (v: string) => v ? v.slice(0,10) : '—'
export const url = (host: string) => host.endsWith('.localhost') ? 'http://' + host + ':' + location.port + '/dashboard' : ''
export const matchesDate = (v: string, from: string, to: string) => (!from || date(v) >= from) && (!to || date(v) <= to)
export const sum = <T>(rows: T[], read: (row: T) => number) => rows.reduce((acc,row) => acc + read(row), 0)

export function stockByFace(codes: Code[]) {
  const faces = [...new Set(codes.map(c => c.face))].sort((a,b) => a-b)
  return faces.map(face => {
    const count = (state: Code['state']) => codes.filter(c => c.face === face && c.state === state).length
    return {face, stock: count('stock'), sold: count('sold'), redeemed: count('redeemed'), void: count('void')}
  })
}

export function csv(name: string, columns: string[], rows: (string|number)[][]) {
  function escape(v: string | number) {
    let cell = String(v)
    if (typeof v === 'string' && /^\s*[=+@-]/.test(cell)) cell = "'" + cell
    return '"' + cell.replace(/"/g, '""') + '"'
  }
  const content = [columns, ...rows].map(row => row.map(escape).join(',')).join('\r\n')
  const anchor = document.createElement('a')
  anchor.download = name + '.csv'
  anchor.href = URL.createObjectURL(new Blob(['\ufeff',content], {type:'text/csv;charset=utf-8'}))
  anchor.click()
  setTimeout(() => URL.revokeObjectURL(anchor.href),1000)
}

export function exportCodes(codes: Code[], stockOnly = false) {
  const items = stockOnly ? codes.filter(c => c.state === 'stock') : codes
  csv(stockOnly ? '未售兑换码' : '兑换码明细', ['批次','发放去向','发放时间','兑换码','面值','状态','兑换客户','兑换时间'],
    items.map(c => [c.batch,c.allocated,time(c.issued),c.code,c.face,codeLabel[c.state],c.customer,time(c.used)]))
}
