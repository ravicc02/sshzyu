import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { Chart as ChartJS } from 'chart.js'
import App from './App.vue'
import router from './router'
import i18n, { initI18n } from './i18n'
import { useAppStore } from '@/stores/app'
import { updateFavicon } from '@/utils/branding'
import { BRAND_LOGO, resolveBrandName } from '@/utils/brandIdentity'
import { isIOSDevice } from '@/utils/device'
import { initResellerSite, isStorefront, site } from '@/composables/useReseller'
import './style.css'

ChartJS.defaults.font.family =
  "'PingFang SC', 'Microsoft YaHei UI', 'Microsoft YaHei', system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
ChartJS.defaults.font.size = 12
ChartJS.defaults.font.lineHeight = 1.45

function initIOSViewportZoomFix() {
  // iOS Safari 在输入框字号小于 16px 时聚焦会自动放大页面，且失焦后不会恢复。
  // 限制 maximum-scale 可阻止该行为；iOS 10+ 用户仍可双指手动缩放，不影响可访问性。
  // 仅在 iOS 设备上注入，避免影响 Android Chrome 的手动缩放能力。
  if (!isIOSDevice()) return

  const viewport = document.querySelector('meta[name="viewport"]')
  if (!viewport) return

  const content = viewport.getAttribute('content') || ''
  if (/maximum-scale/i.test(content)) return
  viewport.setAttribute('content', `${content}, maximum-scale=1.0`)
}

function initThemeClass() {
  const savedTheme = localStorage.getItem('theme')
  const shouldUseDark =
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', shouldUseDark)
}

function initVitePreloadErrorRecovery() {
  // 热升级/滚动发版后，已打开的旧标签页按需加载已被新版本替换的静态资源时，
  // 后端对缺失的 /assets/* 返回 404 + no-store，此处与 router.onError 共享
  // 10 秒防死循环保护，自动刷新一次拉取最新 index.html。
  window.addEventListener('vite:preloadError', (event) => {
    const reloadKey = 'chunk_reload_attempted'
    const lastReload = sessionStorage.getItem(reloadKey)
    const now = Date.now()
    if (!lastReload || now - parseInt(lastReload, 10) > 10000) {
      event.preventDefault()
      sessionStorage.setItem(reloadKey, now.toString())
      window.location.reload()
    }
  })
}

async function bootstrap() {
  // Apply theme class globally before app mount to keep all routes consistent.
  initThemeClass()
  initIOSViewportZoomFix()
  initVitePreloadErrorRecovery()

  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)

  // Initialize settings from injected config BEFORE mounting (prevents flash)
  // This must happen after pinia is installed but before router and i18n
  const appStore = useAppStore()
  await initResellerSite()
  if (site.mode === 'unbound' || site.mode === 'unavailable') {
    document.title = site.mode === 'unbound' ? '域名未开通' : '站点暂时不可用'
    const root = document.getElementById('app')!
    root.className = 'grid min-h-screen place-items-center bg-white text-gray-800 dark:bg-dark-900 dark:text-gray-100'
    const notice = document.createElement('section')
    notice.className = 'max-w-lg p-8 text-center leading-8'
    notice.textContent = site.mode === 'unbound' ? location.hostname + ' 尚未开通，请联系店铺运营方确认域名绑定状态。' : '暂时无法读取站点信息，请刷新重试。'
    root.replaceChildren(notice)
    return
  }
  if (isStorefront.value) await appStore.fetchPublicSettings(true)
  else appStore.initFromInjectedConfig()

  // Set document title immediately after config is loaded
  document.title = `${resolveBrandName(appStore.siteName)} - AI API Gateway`
  updateFavicon(appStore.siteLogo || BRAND_LOGO)

  await initI18n()

  app.use(router)
  app.use(i18n)

  // 等待路由器完成初始导航后再挂载，避免竞态条件导致的空白渲染
  await router.isReady()
  app.mount('#app')
}

bootstrap()
