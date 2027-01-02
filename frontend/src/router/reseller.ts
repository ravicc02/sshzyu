import type { RouteRecordRaw } from 'vue-router'

const shell = () => import('@/views/reseller/ResellerShell.vue')
const pages = [
  ['/reseller', '开通代理', 'ResellerView'],
  ['/reseller/overview', '代理总览', 'ResellerView'],
  ['/reseller/customers', '用户管理', 'ResellerCustomersView'],
  ['/reseller/codes', '兑换码管理', 'ResellerCodesView'],
  ['/reseller/finance', '财务', 'ResellerFinanceView'],
  ['/reseller/domain', '自定义域名', 'ResellerDomainView'],
  ['/reseller/pricing', '分组与定价', 'ResellerPricingView'],
  ['/reseller/settings', '店铺设置', 'ResellerSettingsView'],
  ['/admin/resellers', '代理列表', 'AdminList'],
  ['/admin/resellers/groups', '分组分发', 'AdminGroups'],
  ['/admin/resellers/detail', '代理详情', 'AdminDetail'],
  ['/admin/resellers/codes', '发码', 'AdminCodes'],
  ['/admin/resellers/stats', '全局统计', 'AdminStats']
] as const
const views = import.meta.glob<{ default: import('vue').Component }>('../views/reseller/*.vue')
export const resellerRoutes: RouteRecordRaw[] = pages.map(([path, title, view]) => ({
  path, component: shell,
  meta: { title, requiresAuth: true, requiresAdmin: path.startsWith('/admin/'), reseller: true },
  // AdminGroups is already used by the main-site /admin/groups page. A
  // duplicate child name removes the earlier matcher but leaves its shell.
  children: [{
    path: '',
    name: view === 'AdminGroups' ? 'ResellerGroupDistribution' : view + (path === '/reseller' ? 'Unlock' : ''),
    component: views['../views/reseller/' + view + '.vue']
  }]
}))
