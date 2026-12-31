<template>
  <!-- Administrator-provided content takes precedence over both built-in home modes. -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe v-if="isHomeContentUrl" :src="homeContent.trim()" :title="siteName" class="h-screen w-full border-0" allowfullscreen></iframe>
    <!-- SECURITY: homeContent is an administrator-only setting. -->
    <div v-else v-html="homeContent"></div>
  </div>

  <div v-else :data-testid="compactHomeEnabled ? 'compact-home' : undefined" class="brand-home" :class="{ 'compact-home': compactHomeEnabled, 'motion-paused': motionPaused }">
    <header class="home-header">
      <nav class="home-nav" :aria-label="copy.navigation">
        <div class="home-brand">
          <span class="home-brand-symbol" aria-hidden="true"><img :src="siteLogo || BRAND_LOGO" alt="" class="home-brand-mark" /></span>
          <span>{{ siteName }}</span>
        </div>
        <div class="home-nav-actions">
          <a v-if="!compactHomeEnabled" href="#home-title" class="home-nav-link home-current-link">{{ copy.home }}</a>
          <LocaleSwitcher />
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="home-nav-link" :title="t('home.viewDocs')" :aria-label="t('home.viewDocs')">
            <Icon name="book" size="md" class="sm:hidden" /><span class="hidden sm:inline">{{ t('home.docs') }}</span>
          </a>
                    <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="home-nav-link" :title="t('nav.modelPlaza')">
            <Icon name="grid" size="md" class="sm:hidden" /><span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button type="button" class="home-icon-link" :title="isDark ? t('home.switchToLight') : t('home.switchToDark')" :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')" @click="toggleTheme">
            <Icon v-if="isDark" name="sun" size="md" /><Icon v-else name="moon" size="md" />
          </button>
          <button v-if="!compactHomeEnabled" type="button" class="home-icon-link home-motion-toggle" :title="motionPaused ? copy.resumeMotion : copy.pauseMotion" :aria-label="motionPaused ? copy.resumeMotion : copy.pauseMotion" :aria-pressed="motionPaused" @click="motionPaused = !motionPaused">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path v-if="motionPaused" d="m9 5 11 7-11 7Z" /><path v-else d="M8 5v14M16 5v14" /></svg>
          </button>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-nav-console">
            <span v-if="isAuthenticated && userInitial" class="home-user-initial">{{ userInitial }}</span>
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}<Icon name="arrowRight" size="sm" />
          </router-link>
        </div>
      </nav>
    </header>

    <main v-if="compactHomeEnabled" class="compact-main">
      <div class="compact-content">
        <img :src="siteLogo || BRAND_LOGO" alt="" class="compact-mark" />
        <h1>{{ siteName }}</h1><p>{{ siteSubtitle }}</p>
        <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-primary-action">{{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}<Icon name="arrowRight" size="md" /></router-link>
      </div>
    </main>

    <main v-else>
      <section class="home-hero" aria-labelledby="home-title">
        <div class="hero-intro">
          <div class="hero-emblem" aria-hidden="true">
            <svg v-if="!siteLogo" viewBox="0 0 380 264" fill="none">
              <circle class="emblem-orbit" cx="190" cy="132" r="118" />
              <path class="emblem-orbit" d="M310 55a143 143 0 0 1 0 154M70 209a143 143 0 0 1 0-154" />
              <g class="emblem-satellite"><path class="emblem-orbit-trail" d="M190 14a118 118 0 0 1 59 15.8" /><circle cx="249" cy="29.8" r="3.5" /></g>
              <path class="emblem-secondary" d="M240 71h-71a40 40 0 0 0 0 80h37a19 19 0 0 1 0 38h-69" />
              <path class="emblem-primary" d="M137 189h69a40 40 0 0 0 0-80h-37a19 19 0 0 1 0-38h71" />
              <circle class="emblem-node" cx="246" cy="71" r="5.5" />
              <circle class="emblem-node-ring" cx="246" cy="71" r="10" />
              <path class="emblem-tick" d="M190 7v8M190 249v8M65 132h8M307 132h8" />
            </svg>
            <img v-else :src="siteLogo" alt="" class="hero-custom-logo" />
          </div>
          <p class="hero-welcome">{{ copy.welcome }}</p>
          <h1 id="home-title">{{ siteName }}</h1>
          <p class="hero-subtitle">{{ siteSubtitle }}</p>
          <p class="hero-description">{{ copy.description }}</p>
          <div class="hero-actions">
            <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="hero-btn hero-btn-primary">{{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}<Icon name="arrowRight" size="md" /></router-link>
            <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="hero-btn hero-btn-secondary">{{ t('home.viewDocs') }}</a>
          </div>
          <div class="tool-marquee" :aria-label="copy.toolsLabel">
            <div class="tool-row tool-row-left">
              <div class="tool-track">
                <span v-for="(tool, index) in marqueeRow1" :key="`r1-${tool}-${index}`" class="tool-chip" :aria-hidden="index >= toolRow1.length || undefined"><BrandIcon :brand="tool" :size="16" />{{ tool }}</span>
              </div>
            </div>
            <div class="tool-row tool-row-right">
              <div class="tool-track">
                <span v-for="(tool, index) in marqueeRow2" :key="`r2-${tool}-${index}`" class="tool-chip" :aria-hidden="index >= toolRow2.length || undefined"><BrandIcon :brand="tool" :size="16" />{{ tool }}</span>
              </div>
            </div>
          </div>
          <p class="hero-compat">{{ copy.compat }}</p>
          <div class="hero-import">
            <router-link to="/connect/cc-switch" class="tool-chip tool-chip-link"><BrandIcon brand="cc-switch" :size="16" />CC Switch</router-link>
            <router-link to="/connect/magpie" class="tool-chip tool-chip-link"><BrandIcon brand="magpie" :size="16" />magpie</router-link>
            <span class="hero-import-note">{{ copy.importNote }}</span>
          </div>
        </div>
      </section>

      <section v-if="plazaGroups.length" id="pricing" class="home-pricing section-inner" aria-labelledby="pricing-title">
        <div class="pricing-head">
          <div class="section-heading">
            <p class="home-eyebrow"><span>01</span>{{ copy.pricingLabel }}</p>
            <h2 id="pricing-title">{{ copy.pricingTitle }}</h2>
            <p>{{ copy.pricingDescription }}</p>
          </div>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="pricing-more">{{ copy.pricingMore }}<Icon name="arrowRight" size="sm" /></router-link>
        </div>

        <div class="rate-table" role="table" :aria-label="copy.pricingTitle">
          <div class="rate-row rate-head" role="row">
            <span role="columnheader">{{ copy.groupColumn }}</span>
            <span role="columnheader">{{ copy.platformColumn }}</span>
            <span role="columnheader" class="rate-num">{{ copy.rateColumn }}</span>
            <span role="columnheader" class="rate-num">{{ copy.modelsColumn }}</span>
          </div>
          <button
            v-for="group in plazaGroups" :key="group.id" type="button" role="row"
            class="rate-row rate-item" :class="{ 'rate-selected': group.id === selectedGroupId }"
            :aria-pressed="group.id === selectedGroupId" @click="selectedGroupId = group.id"
          >
            <span class="rate-group"><i aria-hidden="true" />{{ group.name }}</span>
            <span class="rate-platform"><BrandIcon :brand="group.platform" :size="15" />{{ platformLabel(group.platform) }}</span>
            <span class="rate-num rate-value">{{ formatRate(effectiveRate(group)) }}</span>
            <span class="rate-num">{{ group.models.length }}</span>
          </button>
        </div>
        <p class="pricing-note">{{ copy.pricingNote }}</p>

        <div v-if="selectedGroup" class="model-list">
          <div class="model-list-head">
            <h3>{{ selectedGroup.name }}</h3>
            <span>{{ copy.modelCount(selectedGroup.models.length) }}</span>
          </div>
          <ul>
            <li v-for="model in selectedGroup.models" :key="model.name">
              <BrandIcon :brand="model.platform" :size="15" />
              <span>{{ model.name }}</span>
            </li>
          </ul>
        </div>
      </section>
    </main>

    <footer v-if="compactHomeEnabled" class="compact-footer">&copy; {{ currentYear }} {{ siteName }}</footer>
    <footer v-else class="home-footer">
      <div class="section-inner footer-main">
        <div class="footer-brand">
          <div class="home-brand">
            <span class="home-brand-symbol" aria-hidden="true"><img :src="siteLogo || BRAND_LOGO" alt="" class="home-brand-mark" /></span>
            <span>{{ siteName }}</span>
          </div>
          <p>{{ copy.footerDescription }}</p>
        </div>
        <nav class="footer-col" :aria-label="copy.footerProduct">
          <h3>{{ copy.footerProduct }}</h3>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ t('nav.modelPlaza') }}</router-link>
          <a href="#pricing">{{ copy.pricingTitle }}</a>
          <router-link to="/connect/cc-switch">{{ copy.footerConnect }}</router-link>
          <router-link to="/monitor">{{ copy.footerStatus }}</router-link>
        </nav>
        <nav class="footer-col" :aria-label="copy.footerResources">
          <h3>{{ copy.footerResources }}</h3>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="docsLink('guide/pricing')" target="_blank" rel="noopener noreferrer">{{ copy.footerPricing }}</a>
          <a :href="docsLink('guide/faq')" target="_blank" rel="noopener noreferrer">{{ copy.footerFaq }}</a>
          <a :href="docsLink('ref/chat')" target="_blank" rel="noopener noreferrer">{{ copy.footerApiRef }}</a>
        </nav>
        <nav class="footer-col" :aria-label="copy.footerAccount">
          <h3>{{ copy.footerAccount }}</h3>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'">{{ isAuthenticated ? t('home.dashboard') : t('home.login') }}</router-link>
          <router-link v-if="!isAuthenticated" to="/register">{{ copy.footerRegister }}</router-link>
          <router-link to="/keys">{{ copy.footerKeys }}</router-link>
          <router-link to="/redeem">{{ copy.footerRedeem }}</router-link>
        </nav>
      </div>
      <div class="section-inner footer-bottom">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import BrandIcon from '@/components/common/BrandIcon.vue'
import { sanitizeUrl } from '@/utils/url'
import { BRAND_LOGO, resolveBrandName, resolveBrandSubtitle } from '@/utils/brandIdentity'
import { getHomePricing, type HomePricingGroup } from '@/api/modelPlaza'

const { t, locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const siteName = computed(() => resolveBrandName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => resolveBrandSubtitle(appStore.cachedPublicSettings?.site_subtitle))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})
const copy = computed(() => (locale?.value || 'zh').startsWith('zh') ? {
  navigation: '主导航', sections: '页面章节', home: '首页', welcome: '欢迎使用',
  description: '连接所需的模型，专注想做的事。', toolsLabel: '支持的工具', compat: '一个 API 入口，连接 Claude、GPT、Gemini、DeepSeek 等主流模型。', importNote: '一键导入到常用工具',
  pauseMotion: '暂停页面动效', resumeMotion: '播放页面动效',
  pricingLabel: '倍率与模型', pricingTitle: '倍率表', pricingMore: '模型广场',
  pricingDescription: '倍率是实际扣费比例：官方价 $1 的用量，0.12× 分组扣 $0.12。点选分组查看可用模型。',
  groupColumn: '分组', platformColumn: '平台', rateColumn: '倍率', modelsColumn: '模型数',
  pricingNote: '分组与倍率以控制台创建密钥页和模型广场为准。',
  modelCount: (n: number) => `${n} 个模型`,
  footerDescription: '一个 API 入口，连接 Claude、GPT、Gemini、DeepSeek 等主流模型。',
  footerProduct: '产品', footerConnect: '接入指南', footerStatus: '渠道状态',
  footerResources: '资源', footerPricing: '模型与价格', footerFaq: '常见问题', footerApiRef: 'API 参考',
  footerAccount: '账户', footerRegister: '注册', footerKeys: 'API 密钥', footerRedeem: '兑换余额',
} : {
  navigation: 'Main navigation', sections: 'Page sections', home: 'Home', welcome: 'WELCOME TO',
  description: 'Connect to the models you need. Focus on what you create.', toolsLabel: 'Supported tools', compat: 'One API gateway for Claude, GPT, Gemini, DeepSeek and more.', importNote: 'Import into your tools in one click',
  pauseMotion: 'Pause page animations', resumeMotion: 'Play page animations',
  pricingLabel: 'RATES & MODELS', pricingTitle: 'Rate table', pricingMore: 'Model plaza',
  pricingDescription: 'The multiplier is what you pay: $1 of official usage costs $0.12 in a 0.12x group. Select a group to see its models.',
  groupColumn: 'Group', platformColumn: 'Platform', rateColumn: 'Rate', modelsColumn: 'Models',
  pricingNote: 'Groups and rates follow the console key page and model plaza.',
  modelCount: (n: number) => `${n} models`,
  footerDescription: 'One API gateway for Claude, GPT, Gemini, DeepSeek and more.',
  footerProduct: 'Product', footerConnect: 'Connect guide', footerStatus: 'Channel status',
  footerResources: 'Resources', footerPricing: 'Models & pricing', footerFaq: 'FAQ', footerApiRef: 'API reference',
  footerAccount: 'Account', footerRegister: 'Register', footerKeys: 'API keys', footerRedeem: 'Redeem balance',
})
const plazaGroups = ref<HomePricingGroup[]>([])
const selectedGroupId = ref<number | null>(null)
const selectedGroup = computed(() => plazaGroups.value.find(g => g.id === selectedGroupId.value) ?? plazaGroups.value[0] ?? null)
function effectiveRate(group: HomePricingGroup) {
  return group.rate_multiplier
}
function formatRate(value: number) {
  return `${Number(value.toFixed(4))}×`
}
function platformLabel(platform: string) {
  return ({ openai: 'OpenAI', anthropic: 'Anthropic', gemini: 'Gemini', deepseek: 'DeepSeek', zhipu: 'GLM', kimi: 'Kimi', grok: 'Grok', kiro: 'Kiro', composite: 'Composite' } as Record<string, string>)[platform] || platform
}
function docsLink(path: string) {
  const base = docUrl.value || 'https://sshzyu.com/docs/'
  return `${base.replace(/\/?$/, '/')}${path}`
}
async function loadPlaza() {
  try {
    const data = await getHomePricing()
    plazaGroups.value = [...(data.groups || [])]
      .filter(g => g.models?.length)
      .sort((a, b) => effectiveRate(a) - effectiveRate(b))
    selectedGroupId.value = plazaGroups.value[0]?.id ?? null
  } catch {
    plazaGroups.value = []
  }
}
// Tool marquee rows; each duplicated once for a seamless loop.
const toolRow1 = ['Claude Code', 'Codex', 'DeepSeek Harness', 'pi', 'Gemini CLI', 'OpenCode', 'Claude Desktop']
const toolRow2 = ['Cursor', 'VS Code', 'OpenClaw', 'Chatbox', 'Kelivo', 'RikkaHub', 'Cherry Studio']
const marqueeRow1 = [...toolRow1, ...toolRow1]
const marqueeRow2 = [...toolRow2, ...toolRow2]
const motionPaused = ref(false)
const isDark = ref(document.documentElement.classList.contains('dark'))
const githubUrl = 'https://github.com/Wei-Shaw/sub2api'
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(() => appStore.cachedPublicSettings?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(() => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value))
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})
const currentYear = computed(() => new Date().getFullYear())
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark' || (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}
onMounted(() => {
  initTheme()
  void loadPlaza()
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
})
</script>

<style scoped>
.brand-home { --home-canvas: #fafaf8; --home-soft: #f3f3f1; --home-ink: #1d1d1f; --home-muted: #72726e; --home-line: #e3e3df; --home-grid: rgb(70 70 60 / 3%); --home-accent: #0071e3; min-height: 100vh; overflow: clip; background: var(--home-canvas); color: var(--home-ink); font-family: 'PingFang SC', -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Microsoft YaHei', sans-serif; -webkit-font-smoothing: antialiased; }
:global(.dark .brand-home) { --home-canvas: #18181a; --home-soft: #1e1e20; --home-ink: #f5f5f7; --home-muted: #a1a1a6; --home-line: #343437; --home-grid: rgb(220 220 210 / 3%); --home-accent: #2997ff; }
.home-header { position: relative; z-index: 20; border-bottom: 1px solid var(--home-line); }
.home-nav { max-width: 1400px; min-height: 68px; margin: 0 auto; padding: 10px 40px; display: flex; align-items: center; justify-content: space-between; gap: 24px; }
.home-brand { min-width: 0; display: flex; align-items: center; gap: 10px; font-size: 18px; font-weight: 600; letter-spacing: -.5px; }
.home-brand > span:last-child { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.home-brand-symbol { position: relative; display: flex; flex: none; border-radius: 9px; isolation: isolate; animation: brand-breathe 4.8s ease-in-out infinite; }
.home-brand-symbol::after { content: ''; position: absolute; inset: 0; border-radius: inherit; background: linear-gradient(110deg, transparent 20%, rgb(255 255 255 / 25%) 48%, transparent 75%); background-size: 300% 100%; pointer-events: none; animation: brand-sheen 4.8s ease-in-out infinite; }
.home-brand-mark { width: 30px; height: 30px; object-fit: contain; flex: none; border-radius: 9px; }
.home-motion-toggle svg { width: 16px; height: 16px; }
.home-nav-actions { display: flex; flex: none; align-items: center; gap: 7px; }
.home-nav-link, .home-icon-link { display: inline-flex; align-items: center; justify-content: center; min-height: 40px; padding: 0 10px; gap: 6px; border-radius: 10px; font-size: 12px; font-weight: 500; color: var(--home-muted); transition: color 160ms, background 160ms; }
.home-icon-link { width: 38px; padding: 0; }
.home-nav-link:hover, .home-icon-link:hover { color: var(--home-ink); background: var(--home-soft); }
.home-current-link { color: var(--home-ink); }
.home-nav-console { display: inline-flex; align-items: center; justify-content: center; gap: 8px; min-height: 36px; margin-left: 5px; padding: 8px 14px; border-radius: 11px; background: var(--home-ink); color: var(--home-canvas); font-size: 12px; font-weight: 500; transition: opacity 160ms; }
.home-nav-console:hover { opacity: .82; }
.home-user-initial { display: flex; width: 18px; height: 18px; align-items: center; justify-content: center; border: 1px solid currentColor; border-radius: 50%; font-size: 10px; }
.home-hero { position: relative; width: 100%; padding: 40px 0 72px; text-align: center; background-image: linear-gradient(var(--home-grid) 1px, transparent 1px), linear-gradient(90deg, var(--home-grid) 1px, transparent 1px); background-size: 28px 28px; }
:global(.dark .home-hero) { background-color: #09090b; }
.hero-intro { width: min(1152px, 100%); margin: 0 auto; padding: 0 24px; animation: home-enter 600ms both; }
.hero-emblem { width: clamp(210px, 24vw, 300px); height: clamp(146px, 16.7vw, 208px); margin: 0 auto 18px; display: flex; align-items: center; justify-content: center; }
.hero-emblem svg { width: 100%; height: 100%; overflow: visible; }
.hero-custom-logo { width: 130px; height: 130px; object-fit: contain; animation: brand-breathe 4.8s ease-in-out infinite; }
.emblem-orbit, .emblem-tick { stroke: var(--home-line); stroke-width: 1; }
.emblem-primary { stroke: var(--home-ink); stroke-width: 7; stroke-linecap: round; stroke-dasharray: 470; animation: emblem-draw 1000ms 100ms both; }
.emblem-secondary { stroke: var(--home-ink); stroke-opacity: .28; stroke-width: 2; stroke-linecap: round; }
.emblem-node { fill: var(--home-accent); }
.emblem-satellite { fill: var(--home-accent); transform-origin: 190px 132px; animation: emblem-orbit 16s linear infinite; }
.emblem-orbit-trail { stroke: var(--home-accent); stroke-width: 1.5; stroke-linecap: round; opacity: .38; }
.emblem-node-ring { fill: none; stroke: var(--home-accent); stroke-width: 1; transform-box: fill-box; transform-origin: center; animation: emblem-signal 4.8s ease-out infinite; }
.hero-welcome { margin: 0 0 14px; color: var(--home-accent); font-size: 12px; font-weight: 500; letter-spacing: .13em; }
.hero-description { margin: 12px auto 0; color: var(--home-muted); font-size: 14px; line-height: 1.8; }
.home-hero h1 { margin: 0; font-size: clamp(34px, 5vw, 60px); line-height: 1.15; font-weight: 600; letter-spacing: -.02em; white-space: nowrap; }
.hero-subtitle { margin: 24px auto 0; max-width: 672px; color: var(--home-muted); font-size: 18px; line-height: 1.65; }
.hero-actions { margin-top: 36px; display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 12px; }
.hero-btn { display: inline-flex; justify-content: center; align-items: center; gap: 10px; height: 48px; padding: 0 28px; border-radius: 999px; font-size: 15px; font-weight: 500; transition: opacity 160ms, transform 160ms; }
.hero-btn:active { transform: scale(.985); }
.hero-btn-primary { background: #171717; color: #fff; }
:global(.dark .hero-btn-primary) { background: #fafafa; color: #09090b; }
.hero-btn-primary:hover { opacity: .85; }
.hero-btn-secondary { background: #fff; color: var(--home-ink); border: 1px solid var(--home-line); }
:global(.dark .hero-btn-secondary) { background: transparent; border-color: #3f3f46; }
.hero-btn-secondary:hover { opacity: .8; }
.tool-marquee { width: min(960px, 100%); margin: 56px auto 0; display: flex; flex-direction: column; gap: 16px; -webkit-mask-image: linear-gradient(90deg, transparent, #000 10%, #000 90%, transparent); mask-image: linear-gradient(90deg, transparent, #000 10%, #000 90%, transparent); }
.tool-row { overflow: hidden; }
.tool-track { display: flex; width: max-content; gap: 12px; padding-right: 12px; }
.tool-row-left .tool-track { animation: tool-marquee-left 55s linear infinite; }
.tool-row-right .tool-track { animation: tool-marquee-right 45s linear infinite; }
.tool-marquee:hover .tool-track { animation-play-state: paused; }
@keyframes tool-marquee-left { to { transform: translateX(-50%); } }
@keyframes tool-marquee-right { from { transform: translateX(-50%); } to { transform: translateX(0); } }
.tool-chip { flex: none; display: inline-flex; align-items: center; gap: 8px; height: 36px; padding: 0 16px; border-radius: 999px; background: #fff; border: 1px solid var(--home-line); font-size: 14px; font-weight: 500; white-space: nowrap; }
:global(.dark .tool-chip) { background: #18181b; border-color: #27272a; }
.hero-compat { margin: 36px auto 0; max-width: 820px; color: var(--home-muted); font-size: 14px; line-height: 1.7; }
.hero-import { margin-top: 20px; display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 12px; }
.tool-chip-link { color: var(--home-ink); transition: opacity 160ms; }
.tool-chip-link:hover { opacity: .8; }
.hero-import-note { color: var(--home-muted); font-size: 13px; }
.section-inner { width: min(1152px, 100%); margin: 0 auto; padding-left: 32px; padding-right: 32px; }
.home-eyebrow { display: flex; align-items: center; gap: 12px; margin: 0 0 22px; color: var(--home-muted); font-size: 11px; font-weight: 500; letter-spacing: .04em; }
.home-eyebrow > span { color: var(--home-accent); font-variant-numeric: tabular-nums; }
.section-heading h2 { margin: 0; font-size: clamp(27px, 3vw, 37px); font-weight: 500; line-height: 1.3; letter-spacing: -.05em; }
.section-heading > p:last-child { margin-top: 21px; color: var(--home-muted); font-size: 14px; line-height: 1.9; }
.home-pricing { padding-top: 88px; padding-bottom: 96px; scroll-margin-top: 36px; }
.pricing-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 32px; }
.pricing-head .section-heading > p:last-child { max-width: 560px; }
.pricing-more { display: inline-flex; flex: none; align-items: center; gap: 6px; padding-bottom: 4px; color: var(--home-muted); font-size: 13px; font-weight: 500; transition: color 160ms; }
.pricing-more:hover { color: var(--home-ink); }
.rate-table { margin-top: 48px; border-top: 1px solid var(--home-line); }
.rate-row { display: grid; grid-template-columns: minmax(0, 1fr) 180px 110px 110px; align-items: center; gap: 24px; width: 100%; padding: 15px 12px; border-bottom: 1px solid var(--home-line); text-align: left; }
.rate-head { padding-top: 0; padding-bottom: 10px; border-bottom: none; color: var(--home-muted); font-size: 11px; font-weight: 500; letter-spacing: .04em; }
.rate-item { font: inherit; font-size: 14px; color: var(--home-ink); background: transparent; border-left: none; border-right: none; border-top: none; cursor: pointer; transition: background 160ms; }
.rate-item:hover { background: var(--home-soft); }
.rate-group { display: flex; align-items: center; gap: 10px; min-width: 0; font-weight: 500; letter-spacing: -.2px; overflow-wrap: anywhere; }
.rate-group i { flex: none; width: 6px; height: 6px; border-radius: 50%; background: transparent; transition: background 160ms; }
.rate-selected .rate-group i { background: var(--home-accent); }
.rate-platform { display: inline-flex; align-items: center; gap: 8px; color: var(--home-muted); font-size: 13px; }
.rate-num { text-align: right; font-variant-numeric: tabular-nums; color: var(--home-muted); }
.rate-value { color: var(--home-ink); font-weight: 600; }
.pricing-note { margin: 16px 12px 0; color: var(--home-muted); font-size: 12px; line-height: 1.7; }
.model-list { margin-top: 64px; }
.model-list-head { display: flex; align-items: baseline; justify-content: space-between; gap: 24px; padding-bottom: 14px; border-bottom: 1px solid var(--home-line); }
.model-list-head h3 { margin: 0; font-size: 16px; font-weight: 500; letter-spacing: -.3px; overflow-wrap: anywhere; }
.model-list-head span { flex: none; color: var(--home-muted); font-size: 12px; font-variant-numeric: tabular-nums; }
.model-list ul { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); column-gap: 40px; margin: 0; padding: 8px 0 0; list-style: none; }
.model-list li { display: flex; align-items: center; gap: 9px; min-width: 0; padding: 9px 12px; border-radius: 8px; color: var(--home-muted); font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12.5px; transition: background 160ms, color 160ms; }
.model-list li:hover { background: var(--home-soft); color: var(--home-ink); }
.model-list li span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.home-footer { border-top: 1px solid var(--home-line); }
.footer-main { display: grid; grid-template-columns: minmax(0, 1.6fr) repeat(3, minmax(0, .7fr)); gap: 48px; padding-top: 64px; padding-bottom: 56px; }
.footer-brand p { margin: 18px 0 0; max-width: 300px; color: var(--home-muted); font-size: 13px; line-height: 1.8; }
.footer-col { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; }
.footer-col h3 { margin: 4px 0 14px; font-size: 12px; font-weight: 600; letter-spacing: .02em; }
.footer-col a { padding: 5px 0; color: var(--home-muted); font-size: 13px; transition: color 160ms; }
.footer-col a:hover { color: var(--home-ink); }
.footer-bottom { display: flex; justify-content: space-between; align-items: center; gap: 20px; min-height: 72px; border-top: 1px solid var(--home-line); color: var(--home-muted); font-size: 12px; }
.footer-bottom > div { display: flex; gap: 24px; }
.footer-bottom a { display: inline-block; padding: 10px 0; transition: color 160ms; }
.footer-bottom a:hover { color: var(--home-ink); }
.compact-home { display: flex; flex-direction: column; background: var(--home-soft); }
.compact-main { display: flex; flex: 1; align-items: center; justify-content: center; padding: 64px 24px; }
.compact-content { width: min(100%, 640px); text-align: center; animation: home-enter 500ms both; }
.compact-mark { width: 72px; height: 72px; margin: 0 auto 28px; object-fit: contain; border-radius: 20px; }
.compact-content h1 { font-size: clamp(38px, 7vw, 64px); font-weight: 600; letter-spacing: -.04em; line-height: 1.15; overflow-wrap: anywhere; }
.compact-content p { margin: 22px auto 32px; font-size: 17px; color: var(--home-muted); line-height: 1.8; white-space: pre-wrap; overflow-wrap: anywhere; }
.compact-footer { padding: 24px; border-top: 1px solid var(--home-line); text-align: center; font-size: 12px; color: var(--home-muted); overflow-wrap: anywhere; }
.brand-home a:focus-visible, .brand-home button:focus-visible { outline: 3px solid var(--home-accent); outline-offset: 4px; }
@keyframes home-enter { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: translateY(0); } }
@keyframes emblem-draw { from { stroke-dashoffset: 470; } to { stroke-dashoffset: 0; } }
@keyframes brand-breathe { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-2px); } }
@keyframes brand-sheen { 0%, 12% { background-position: 150% 0; opacity: 0; } 28% { opacity: 1; } 48%, 100% { background-position: -50% 0; opacity: 0; } }
@keyframes emblem-orbit { to { transform: rotate(360deg); } }
@keyframes emblem-signal { 0%, 70%, 100% { opacity: 0; transform: scale(.65); } 15% { opacity: .65; } 55% { opacity: 0; transform: scale(1.65); } }
.motion-paused *, .motion-paused *::before, .motion-paused *::after { animation-play-state: paused !important; }
@media (max-width: 1000px) {
  .home-nav { padding-left: 24px; padding-right: 24px; gap: 12px; }
  .home-brand { max-width: 220px; }
  .home-nav-actions { gap: 1px; }
  .home-nav-link { padding: 0 8px; }
}
@media (max-width: 640px) {
  .home-nav { flex-wrap: wrap; padding: 10px 16px; gap: 6px 8px; min-height: 64px; }
  .home-brand { max-width: 100%; font-size: 15px; gap: 8px; flex: 1; }
  .home-brand-mark { width: 26px; height: 26px; border-radius: 8px; }
  .home-nav-actions { margin-left: auto; }
  .home-current-link { display: none; }
  .home-nav-link, .home-icon-link { width: 32px; padding: 0; }
  .home-nav-console { min-height: 34px; padding: 7px 10px; font-size: 11px; gap: 5px; }
  .home-user-initial, .home-nav-console > :deep(svg) { display: none; }
  .home-hero { padding-top: 32px; padding-bottom: 56px; }
  .hero-emblem { width: 210px; height: 146px; margin-bottom: 16px; }
  .home-hero h1 { font-size: clamp(28px, 8.4vw, 40px); white-space: normal; }
  .hero-subtitle { font-size: 15px; margin-top: 18px; }
  .hero-actions { margin-top: 28px; }
  .tool-marquee { margin-top: 40px; }
  .home-primary-action { min-height: 44px; padding: 12px 17px; font-size: 12px; border-radius: 12px; }
  .home-text-action { font-size: 12px; }
  .section-inner { padding-left: 24px; padding-right: 24px; }
  .home-eyebrow { margin-bottom: 16px; }
  .section-heading h2 { font-size: 29px; }
  .section-heading > p:last-child { max-width: 100%; margin-top: 16px; font-size: 13px; }
  .home-pricing { padding-top: 52px; padding-bottom: 60px; }
  .pricing-head { flex-direction: column; align-items: flex-start; gap: 18px; }
  .rate-table { margin-top: 36px; }
  .rate-row { grid-template-columns: minmax(0, 1fr) 76px 64px; gap: 14px; padding: 13px 4px; }
  .rate-platform { display: none; }
  .rate-head span:nth-child(2) { display: none; }
  .pricing-note { margin-left: 4px; margin-right: 4px; }
  .model-list { margin-top: 44px; }
  .model-list ul { grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 12px; }
  .model-list li { padding: 8px 4px; font-size: 11.5px; }
  .footer-main { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 36px 24px; padding-top: 48px; padding-bottom: 44px; }
  .footer-brand { grid-column: 1 / -1; }
  .footer-bottom { flex-direction: column; justify-content: center; align-items: flex-start; gap: 2px; padding-top: 16px; padding-bottom: 16px; }
  .compact-main { padding-top: 48px; padding-bottom: 48px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; }
  .home-motion-toggle, .home-brand-symbol::after, .emblem-node-ring { display: none; }
}
</style>
