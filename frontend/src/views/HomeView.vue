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

      <section id="connections" class="home-connections section-inner" aria-labelledby="connections-title">
        <div class="section-heading">
          <p class="home-eyebrow"><span>01</span>{{ copy.connectionLabel }}</p>
          <h2 id="connections-title">{{ t('home.features.unifiedGateway') }}</h2><p>{{ t('home.features.unifiedGatewayDesc') }}</p>
        </div>
        <!-- Conceptual connection diagram, not simulated traffic or service metrics. -->
        <div class="connection-visual terminal-container" role="img" :aria-label="copy.diagramDescription">
          <svg class="connection-lines" viewBox="0 0 560 248" fill="none" aria-hidden="true">
            <path v-for="route in connectionRoutes" :key="`track-${route.id}`" class="connection-track" :d="route.path" />
            <g v-for="(route, index) in connectionRoutes" :key="route.id" :style="{ '--route-delay': `${index * 2.4}s` }">
              <path class="connection-active" :data-route="route.id" :d="route.path" pathLength="100" />
              <circle class="connection-endpoint" cx="445" :cy="route.y" r="3" />
            </g>
          </svg>
          <div class="connection-origin"><span aria-hidden="true">&lt;/&gt;</span><small>{{ copy.yourApplication }}</small></div>
          <div class="connection-hub"><img :src="siteLogo || BRAND_LOGO" alt="" /></div>
          <div class="connection-destinations" aria-hidden="true"><span v-for="(route, index) in connectionRoutes" :key="route.id" :style="{ '--route-delay': `${index * 2.4}s`, top: `${route.y / 248 * 100}%` }"><BrandIcon :brand="route.id" :size="16" />{{ route.label }}</span></div>
          <span class="connection-caption">{{ copy.oneConnection }}</span>
        </div>
      </section>

      <section id="workspace" class="home-workspace">
        <div class="section-inner workspace-inner">
          <div class="section-heading"><p class="home-eyebrow"><span>02</span>{{ copy.workspaceLabel }}</p><h2>{{ copy.workspaceTitle }}</h2><p>{{ copy.workspaceDescription }}</p></div>
          <div class="capability-list">
            <article class="capability-row"><Icon name="users" size="lg" class="capability-icon" /><div><h3>{{ t('home.features.multiAccount') }}</h3><p>{{ t('home.features.multiAccountDesc') }}</p></div></article>
            <article class="capability-row"><Icon name="chart" size="lg" class="capability-icon" /><div><h3>{{ t('home.features.balanceQuota') }}</h3><p>{{ t('home.features.balanceQuotaDesc') }}</p></div></article>
            <div class="workspace-details">
              <span><Icon name="swap" size="sm" />{{ t('home.tags.subscriptionToApi') }}</span><span><Icon name="shield" size="sm" />{{ t('home.tags.stickySession') }}</span><span><Icon name="chart" size="sm" />{{ t('home.tags.realtimeBilling') }}</span>
            </div>
          </div>
        </div>
      </section>

      <section class="home-closing section-inner">
        <p class="home-eyebrow">{{ siteName }}</p><h2>{{ copy.closingTitle }}</h2>
        <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-primary-action">{{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}<Icon name="arrowRight" size="md" /></router-link>
        <p class="providers-more">{{ t('home.providers.description') }}<br />{{ t('home.providers.more') }} · {{ t('home.providers.soon') }}</p>
      </section>
    </main>

    <footer v-if="compactHomeEnabled" class="compact-footer">&copy; {{ currentYear }} {{ siteName }}</footer>
    <footer v-else class="home-footer">
      <div class="section-inner footer-inner"><p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p><div><a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a><a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a></div></div>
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
  description: '连接所需的模型，专注想做的事。', explore: '向下探索', connectionLabel: '统一接入', toolsLabel: '支持的工具', compat: '一个 API 入口，连接 Claude、GPT、Gemini、DeepSeek 等主流模型。', importNote: '一键导入到常用工具',
  yourApplication: '你的应用', oneConnection: '一个 API 入口',
  diagramDescription: '你的应用通过统一 API 入口，依次连接 Claude、GPT、Gemini 和 Grok。',
  pauseMotion: '暂停页面动效', resumeMotion: '播放页面动效',
  workspaceLabel: '日常工作台', workspaceTitle: '连接有序，管理自如。',
  workspaceDescription: '从模型接入到用量查看，让日常操作清晰、直接。', closingTitle: '开始你的下一次连接。',
} : {
  navigation: 'Main navigation', sections: 'Page sections', home: 'Home', welcome: 'WELCOME TO',
  description: 'Connect to the models you need. Focus on what you create.', explore: 'Explore', connectionLabel: 'ONE CONNECTION', toolsLabel: 'Supported tools', compat: 'One API gateway for Claude, GPT, Gemini, DeepSeek and more.', importNote: 'Import into your tools in one click',
  yourApplication: 'Your application', oneConnection: 'One API gateway',
  diagramDescription: 'Your application connects to Claude, GPT, Gemini and Grok in sequence through one API gateway.',
  pauseMotion: 'Pause page animations', resumeMotion: 'Play page animations',
  workspaceLabel: 'YOUR WORKSPACE', workspaceTitle: 'Connected. Under control.',
  workspaceDescription: 'Connect models, manage access, and understand your usage in one place.', closingTitle: 'Your next connection starts here.',
})
// Four 2.4-second phases share one CSS timeline, including their labels.
const connectionRoutes = [
  { id: 'claude', label: 'Claude', y: 22, path: 'M102 124H358Q382 124 382 100V46Q382 22 406 22H445' },
  { id: 'gpt', label: 'GPT', y: 90, path: 'M102 124H358Q382 124 382 100Q382 90 406 90H445' },
  { id: 'gemini', label: 'Gemini', y: 158, path: 'M102 124H358Q382 124 382 148Q382 158 406 158H445' },
  { id: 'grok', label: 'Grok', y: 226, path: 'M102 124H358Q382 124 382 148V202Q382 226 406 226H445' },
]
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
.home-connections { display: grid; grid-template-columns: .85fr 1.15fr; gap: 70px; align-items: center; padding-top: 92px; padding-bottom: 92px; scroll-margin-top: 36px; }
.home-eyebrow { display: flex; align-items: center; gap: 12px; margin: 0 0 22px; color: var(--home-muted); font-size: 11px; font-weight: 500; letter-spacing: .04em; }
.home-eyebrow > span { color: var(--home-accent); font-variant-numeric: tabular-nums; }
.section-heading h2 { margin: 0; font-size: clamp(27px, 3vw, 37px); font-weight: 500; line-height: 1.3; letter-spacing: -.05em; }
.section-heading > p:last-child { margin-top: 21px; max-width: 350px; color: var(--home-muted); font-size: 14px; line-height: 1.9; }
.connection-visual { position: relative; width: 100%; aspect-ratio: 560 / 248; }
.connection-lines { position: absolute; inset: 0; width: 100%; height: 100%; }
.connection-track { stroke: var(--home-line); stroke-width: 1.5; }
.connection-active { stroke: var(--home-accent); stroke-width: 2; stroke-linecap: round; stroke-dasharray: 100; stroke-dashoffset: 100; opacity: 0; animation: connection-flow 9.6s linear infinite; animation-delay: var(--route-delay); }
.connection-endpoint { fill: var(--home-accent); opacity: 0; animation: connection-arrival 9.6s linear infinite; animation-delay: var(--route-delay); }
.connection-origin { position: absolute; left: 8%; top: 50%; transform: translate(-50%, -50%); display: flex; flex-direction: column; gap: 10px; align-items: center; color: var(--home-muted); white-space: nowrap; }
.connection-origin > span { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--home-ink); font-size: 27px; letter-spacing: -3px; line-height: 1; }
.connection-origin small { font-size: 10px; }
.connection-hub { position: absolute; left: 50%; top: 50%; display: flex; width: 68px; height: 68px; padding: 16px; align-items: center; justify-content: center; transform: translate(-50%, -50%); background: var(--home-soft); border: 1px solid var(--home-line); border-radius: 20px; }
.connection-hub img { width: 100%; height: 100%; object-fit: contain; border-radius: 9px; }
.connection-destinations { position: absolute; inset: 0 0 0 82%; font-size: 15px; font-weight: 500; letter-spacing: -.3px; line-height: 22px; }
.connection-destinations > span { display: inline-flex; align-items: center; gap: 7px; position: absolute; transform: translateY(-50%); color: var(--home-muted); animation: connection-label 9.6s linear infinite; animation-delay: var(--route-delay); }
.connection-caption { position: absolute; top: calc(50% + 48px); left: 50%; transform: translateX(-50%); font-size: 10px; white-space: nowrap; color: var(--home-muted); }
.home-workspace { background: var(--home-soft); border-top: 1px solid var(--home-line); border-bottom: 1px solid var(--home-line); padding: 78px 0; scroll-margin-top: 36px; }
.workspace-inner { display: grid; grid-template-columns: .85fr 1.15fr; gap: 70px; }
.capability-row { display: flex; align-items: flex-start; gap: 23px; padding: 27px 0; border-bottom: 1px solid var(--home-line); }
.capability-row:first-child { padding-top: 0; }
.capability-row h3 { margin: 0; font-size: 17px; line-height: 1.5; font-weight: 500; letter-spacing: -.35px; }
.capability-row p { margin: 9px 0 0; color: var(--home-muted); font-size: 13px; line-height: 1.8; }
.capability-icon { flex: none; margin-top: 2px; color: var(--home-muted); }
.workspace-details { display: flex; flex-wrap: wrap; gap: 14px 24px; padding-top: 23px; }
.workspace-details > span { display: inline-flex; align-items: center; gap: 6px; color: var(--home-muted); font-size: 10px; }
.home-closing { padding-top: 75px; padding-bottom: 65px; text-align: center; }
.home-closing .home-eyebrow { justify-content: center; margin-bottom: 16px; }
.home-closing h2 { margin: 0 0 29px; font-size: clamp(25px, 3vw, 36px); font-weight: 500; letter-spacing: -.8px; line-height: 1.4; }
.providers-more { margin: 28px auto 0; color: var(--home-muted); font-size: 10px; line-height: 1.9; }
.home-footer { border-top: 1px solid var(--home-line); }
.footer-inner { display: flex; justify-content: space-between; align-items: center; gap: 20px; min-height: 86px; color: var(--home-muted); font-size: 10px; }
.footer-inner > div { display: flex; gap: 24px; }
.home-footer a { display: inline-block; padding: 12px 0; transition: color 160ms; }
.home-footer a:hover { color: var(--home-ink); }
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
@keyframes connection-flow { 0% { stroke-dashoffset: 100; opacity: 1; } 12.5%, 21% { stroke-dashoffset: 0; opacity: 1; } 24.9%, 100% { stroke-dashoffset: 0; opacity: 0; } }
@keyframes connection-arrival { 0%, 10%, 25%, 100% { opacity: 0; } 13%, 21% { opacity: 1; } }
@keyframes connection-label { 0%, 10%, 25%, 100% { color: var(--home-muted); } 13%, 21% { color: var(--home-accent); } }
.motion-paused *, .motion-paused *::before, .motion-paused *::after { animation-play-state: paused !important; }
@media (max-width: 1000px) {
  .home-nav { padding-left: 24px; padding-right: 24px; gap: 12px; }
  .home-brand { max-width: 220px; }
  .home-nav-actions { gap: 1px; }
  .home-nav-link { padding: 0 8px; }
  .home-connections, .workspace-inner { gap: 40px; }
  .connection-destinations { font-size: 13px; }
  .connection-hub { width: 60px; height: 60px; padding: 14px; border-radius: 18px; }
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
  .home-connections { grid-template-columns: 1fr; gap: 36px; padding-top: 48px; padding-bottom: 43px; }
  .home-eyebrow { margin-bottom: 16px; }
  .section-heading h2 { font-size: 29px; }
  .section-heading > p:last-child { max-width: 100%; margin-top: 16px; font-size: 13px; }
  .connection-visual { max-width: 480px; margin: 0 auto; }
  .connection-origin > span { font-size: 24px; }
  .connection-origin small { font-size: 9px; }
  .connection-hub { width: 55px; height: 55px; padding: 13px; border-radius: 17px; }
  .connection-destinations { font-size: 12px; }
  .connection-caption { font-size: 9px; top: calc(50% + 40px); }
  .home-workspace { padding-top: 46px; padding-bottom: 42px; }
  .workspace-inner { grid-template-columns: 1fr; gap: 32px; }
  .capability-row { gap: 17px; padding: 22px 0; }
  .capability-row h3 { font-size: 16px; }
  .capability-row p { font-size: 13px; }
  .capability-icon { width: 22px; height: 22px; }
  .workspace-details { gap: 13px 19px; }
  .home-closing { padding-top: 48px; padding-bottom: 43px; }
  .home-closing h2 { font-size: 25px; margin-bottom: 24px; }
  .footer-inner { min-height: 100px; flex-direction: column; justify-content: center; align-items: flex-start; gap: 5px; padding-top: 20px; padding-bottom: 20px; line-height: 1.6; }
  .compact-main { padding-top: 48px; padding-bottom: 48px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; }
  .home-motion-toggle, .home-brand-symbol::after, .emblem-node-ring { display: none; }
  .connection-destinations > span { color: var(--home-ink); }
}
</style>
