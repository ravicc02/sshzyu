<template>
  <!-- Administrator-provided content takes precedence over both built-in home modes. -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe v-if="isHomeContentUrl" :src="homeContent.trim()" :title="siteName" class="h-screen w-full border-0" allowfullscreen></iframe>
    <!-- SECURITY: homeContent is an administrator-only setting. -->
    <div v-else v-html="homeContent"></div>
  </div>

  <div v-else id="home-top" :data-testid="compactHomeEnabled ? 'compact-home' : undefined" class="brand-home" :class="{ 'compact-home': compactHomeEnabled, 'motion-paused': motionPaused }">

    <header class="home-header" :class="{ floating: scrolled }">
      <nav class="home-nav" :aria-label="copy.navigation">
        <button v-if="!compactHomeEnabled" type="button" class="home-icon-link mobile-menu" :aria-label="copy.navigation" aria-haspopup="dialog" @click="menu?.showModal()"><Icon name="menu" /></button>
        <a class="home-brand" href="#home-top">
          <span class="home-brand-symbol"><img :src="siteLogo || BRAND_LOGO" alt="" class="home-brand-mark" /></span>{{ siteName }}
        </a>
        <div v-if="!compactHomeEnabled" class="nav-links">
          <a v-for="link in sections" :key="link.title" :href="link.href">{{ link.title }}</a>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ copy.pricingMore }}</router-link>
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
        </div>
        <div class="home-nav-actions">
          <LocaleSwitcher />
          <button type="button" class="home-icon-link" :aria-label="themeLabel" :title="themeLabel" @click="toggleTheme">
            <Icon :name="isDark ? 'sun' : 'moon'" size="md" />
          </button>
          <button v-if="!compactHomeEnabled" type="button" class="home-icon-link home-motion-toggle" :title="motionLabel" :aria-label="motionLabel" :aria-pressed="motionPaused" @click="motionPaused = !motionPaused">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path v-if="motionPaused" d="m9 5 11 7-11 7Z" /><path v-else d="M8 5v14M16 5v14" /></svg>
          </button>
          <router-link v-if="!compactHomeEnabled && canRegister" class="sign-in" to="/login">{{ t('home.login') }}</router-link>
          <router-link :to="compactHomeEnabled ? consolePath : startPath" class="home-nav-console">
            <span v-if="userInitial" class="home-user-initial">{{ userInitial }}</span>
            {{ isAuthenticated ? t('home.dashboard') : compactHomeEnabled || !canRegister ? t('home.login') : tr('开始使用', 'Get started') }}
          </router-link>
          <router-link v-if="compactHomeEnabled && showModelPlazaEntry" to="/model-plaza" :aria-label="copy.pricingMore" class="home-icon-link"><Icon name="grid" /></router-link>
        </div>
      </nav>
      <dialog ref="menu" class="home-drawer" :aria-label="copy.navigation" @click.self="menu?.close()">
        <div>
          <div class="drawer-head">{{ siteName }}<button type="button" class="home-icon-link" :aria-label="tr('关闭菜单', 'Close menu')" @click="menu?.close()"><Icon name="x" /></button></div>
          <nav @click="menu?.close()">
            <a v-for="link in sections" :key="link.title" :href="link.href">{{ link.title }}</a>
            <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ copy.pricingMore }}</router-link>
            <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
            <router-link :to="consolePath">{{ isAuthenticated ? t('home.dashboard') : t('home.login') }}</router-link>
            <router-link v-if="canRegister" to="/register">{{ copy.footerRegister }}</router-link>
          </nav>
        </div>
      </dialog>
    </header>

    <main v-if="compactHomeEnabled" class="compact-main">
      <div class="compact-content">
        <img :src="siteLogo || BRAND_LOGO" alt="" class="compact-mark" />
        <h1>{{ siteName }}</h1><p>{{ siteSubtitle }}</p>
        <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-primary-action">{{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}<Icon name="arrowRight" size="md" /></router-link>
      </div>
    </main>
    <main v-else>
      <section class="home-hero brand-sky" aria-labelledby="home-title">
        <div class="wrap hero-intro">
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
          <h1 id="home-title"><span>{{ siteName }}</span> <span>{{ siteSubtitle }}</span></h1>
          <div class="tool-marquee" role="group" :aria-label="tr('支持的工具', 'Supported tools')">
            <div v-for="(row, i) in toolRows" :key="i" class="tool-row">
              <div class="tool-track">
                <div v-for="n in 2" :key="n" class="tool-set" :aria-hidden="n > 1">
                  <span v-for="tool in row" :key="tool" class="tool-chip">
                    <BrandIcon :brand="tool" :size="16" aria-hidden="true" />{{ tool }}
                  </span>
                </div>
              </div>
            </div>
          </div>
          <p class="hero-description">{{ copy.description }}</p>
          <div class="hero-actions">
            <router-link :to="startPath" class="hero-btn primary">{{ startLabel }}</router-link>
            <a class="hero-btn secondary" href="#pricing">{{ tr('查看模型', 'See models') }}<span><Icon name="arrowRight" size="sm" /></span></a>
          </div>
          <div id="code" ref="sampleFrame" class="sample-frame">
            <div class="sample-card">
              <div class="sample-bar">
                <div role="tablist" :aria-label="tr('接入示例', 'API examples')" @keydown="moveTab">
                  <button v-for="(name, i) in protocols" :id="'protocol-' + i" :key="name" type="button" role="tab" :aria-selected="protocol === i" aria-controls="sample-panel" :tabindex="protocol === i ? 0 : -1" @click="protocol = i">{{ name }}</button>
                </div>
                <button type="button" class="copy-snippet" :aria-label="copyLabel" :title="copyLabel" @click="copyExample">
                  <Icon :name="copied === 'ok' ? 'check' : 'copy'" size="sm" /><span aria-live="polite">{{ copyLabel }}</span>
                </button>
              </div>
              <pre id="sample-panel" ref="samplePanel" role="tabpanel" tabindex="0" :aria-labelledby="'protocol-' + protocol"><code><span v-for="(line, index) in codeLines" :key="index" class="sample-line" :class="{ highlighted: line.highlight }"><span v-for="(token, n) in line.parts" :key="n" :class="token.kind">{{ token.value }}</span>{{ index < codeLines.length - 1 ? '\n' : '' }}</span></code></pre>
            </div>
          </div>
        </div>
      </section>

      <section v-if="orbitPlatforms.length" id="models" class="model-orbit" aria-labelledby="orbit-title">
        <div class="wrap orbit-intro">
          <div>
            <h2 id="orbit-title">{{ tr('各家模型，', 'Many models, ') }}<span>{{ tr('都围着你转。', 'one workspace.') }}</span></h2>
          </div>
        </div>
        <div ref="orbitStage" class="orbit-stage" @pointerdown="startOrbitDrag" @pointermove="moveOrbitDrag"
          @pointerup="stopOrbitDrag" @pointercancel="stopOrbitDrag" @lostpointercapture.self="stopOrbitDrag"
          @pointerleave="leaveOrbit"
          @click.self="orbitActive = ''" @keydown.esc="orbitActive = ''">
          <canvas ref="orbitCanvas" class="orbit-canvas" aria-hidden="true"></canvas>
          <div class="orbit-plane">
            <button v-for="vendor in orbitPlatforms" :key="vendor.brand" class="orbit-node" type="button"
              :aria-expanded="orbitActive === vendor.brand" @pointerenter="hoverOrbitNode($event, vendor.brand)"
              @pointerleave="hoverOrbitNode($event, '')"
              @click="openOrbitNode($event, vendor.brand)" @blur="orbitActive = ''">
              <BrandIcon :brand="vendor.brand" :size="23" />
              <span class="orbit-name">{{ platformLabel(vendor.brand) }}</span>
              <span v-show="orbitActive === vendor.brand" class="orbit-info">
                <span v-for="name in vendor.names" :key="name">{{ name }}</span>
              </span>
            </button>
          </div>
        </div>
      </section>

      <section id="examples" class="scene terminal">
        <div class="wrap split">
          <div>
            <h2>{{ tr('各家模型，', 'Pick a model. ') }}<span>{{ tr('各有拿手好戏。', 'Put it to work.') }}</span></h2>
          </div>
          <article ref="agentCard" class="agent-chat" aria-labelledby="agent-card-title" @focusin="agentIntroPlaying = false">
            <div class="agent-bar">
              <Icon name="terminal" size="md" aria-hidden="true" />
              <strong id="agent-card-title">{{ tr('订单列表优化', 'Optimize orders') }}</strong>
            </div>
            <div class="agent-thread" :class="{ 'agent-intro-playing': agentIntroPlaying }">
              <p class="agent-prompt">{{ tr('订单列表打开太慢了，帮我优化一下。返回的字段别动。', 'The orders page is slow. Can you speed it up without changing the response fields?') }}</p>
              <div class="agent-identity">
                <img :src="siteLogo || BRAND_LOGO" alt="" width="22" height="22" />
                <strong>Agent</strong><span>{{ examples[0] }}</span>
              </div>
              <details class="agent-log">
                <summary>
                  <Icon name="search" size="sm" aria-hidden="true" />
                  {{ tr('已检查请求日志', 'Inspected logs') }}
                  <code>GET /orders</code><Icon name="chevronDown" size="sm" aria-hidden="true" />
                </summary>
                <pre>GET /orders    200 OK    842 ms
SELECT … FROM orders      12 ms
SELECT … FROM users        8 ms × 100</pre>
              </details>
              <p>{{ tr('查订单只花了 12 毫秒，慢在每条订单都要再查一次用户表。我改成一次查出订单和用户。', 'The orders query took 12 ms, but each row triggered another user lookup. I joined the two tables instead.') }}</p>
              <details class="agent-diff" open>
                <summary>
                  <Icon name="document" size="sm" aria-hidden="true" /><code>orders/views.py</code>
                  <span class="diff-add">+1</span><span class="diff-remove">−1</span>
                  <Icon name="chevronDown" size="sm" aria-hidden="true" />
                </summary>
                <code class="diff-remove">- orders = Order.objects.all()</code>
                <code class="diff-add">+ orders = Order.objects.select_related("user")</code>
              </details>
              <p>{{ tr('同一页 100 笔订单，查询从 101 次降到 1 次。返回字段不变。', 'The same 100 orders now take one query instead of 101. The response fields are unchanged.') }}</p>
              <button v-if="!agentFollowUp" type="button" class="agent-follow" @click="sendAgentFollowUp"
                @animationend.self="agentIntroPlaying = false" @animationcancel.self="agentIntroPlaying = false">
                {{ followUpPrompt }}<span><Icon name="arrowUp" size="sm" aria-hidden="true" /></span>
              </button>
              <div aria-live="polite">
                <template v-if="agentFollowUp">
                  <p class="agent-prompt">{{ followUpPrompt }}</p>
                  <p class="agent-answer">{{ tr('给订单列表加个回归测试。分别取 1 条和 100 条订单，用 assertNumQueries(1) 确认读取订单和用户都只执行一条 SQL。', 'Add a regression test with 1 and 100 orders. In both cases, use assertNumQueries(1) to check that loading orders and users runs a single query.') }}</p>
                </template>
              </div>
            </div>
          </article>
        </div>
      </section>

      <section id="pricing" class="wrap block home-pricing" aria-labelledby="pricing-title">
        <h2 id="pricing-title">{{ tr('输入 100 万 Token，', '1M input tokens, ') }}<span>{{ tr(minimumInputPrice + ' 起。', 'from ' + minimumInputPrice + '.') }}</span></h2>
        <div class="price-sheet">
          <table aria-labelledby="pricing-title" aria-describedby="price-note">
            <thead>
              <tr>
                <th scope="col">{{ tr('模型', 'Model') }}</th>
                <th scope="col">{{ tr('输入', 'Input') }}</th>
                <th scope="col">{{ tr('输出', 'Output') }}</th>
                <th scope="col" class="price-cache">{{ tr('缓存输入', 'Cached input') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in modelPrices" :key="row.name">
                <th scope="row">
                  <span class="price-model">
                    <span class="price-model-icon"><BrandIcon :brand="row.platform" :size="18" aria-hidden="true" /></span>
                    <span>{{ row.name }}</span>
                  </span>
                </th>
                <td class="price-input">{{ formatHomePrice(row.input) }}</td>
                <td>{{ formatHomePrice(row.output) }}</td>
                <td class="price-cache">{{ formatHomePrice(row.cacheRead) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="modelPlazaEnabled" class="price-actions">
          <router-link to="/model-plaza" class="hero-btn primary">{{ tr('查看全部模型', 'See all models') }}</router-link>
        </div>
        <p id="price-note" class="price-note">
          {{ tr('价格可能变动，按请求开始时的价格扣费。表中为各模型最低倍率公开分组的首档标准价。', 'Prices can change. You pay the price in effect when a request starts. This table shows the first standard tier for each model’s lowest-multiplier public group.') }}
        </p>
      </section>

      <section id="closing" class="wrap closing" aria-labelledby="closing-title">
        <h2 id="closing-title" ref="closingTitle" class="closing-title" :class="{ 'closing-title-entered': closingTitleEntered }">
          <span>{{ tr('下一个想法，', 'Your next idea,') }}</span> <span class="closing-title-accent">{{ tr('从一行代码开始。', 'one line at a time.') }}</span>
        </h2>
        <p class="lead">{{ copy.description }}</p>
        <router-link :to="startPath" class="hero-btn primary">{{ startLabel }}</router-link>
      </section>
    </main>

    <footer v-if="compactHomeEnabled" class="compact-footer">&copy; {{ currentYear }} {{ siteName }}</footer>
    <footer v-else class="home-footer">
      <div class="wrap footer-main">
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
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="docsLink('guide/pricing')" target="_blank" rel="noopener noreferrer">{{ copy.footerPricing }}</a>
          <a :href="docsLink('guide/faq')" target="_blank" rel="noopener noreferrer">{{ copy.footerFaq }}</a>
          <a :href="docsLink('ref/chat')" target="_blank" rel="noopener noreferrer">{{ copy.footerApiRef }}</a>
        </nav>
        <nav class="footer-col" :aria-label="copy.footerAccount">
          <h3>{{ copy.footerAccount }}</h3>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'">{{ isAuthenticated ? t('home.dashboard') : t('home.login') }}</router-link>
          <router-link v-if="canRegister" to="/register">{{ copy.footerRegister }}</router-link>
          <router-link to="/keys">{{ copy.footerKeys }}</router-link>
          <router-link to="/redeem">{{ copy.footerRedeem }}</router-link>
        </nav>
      </div>
      <div class="wrap footer-bottom">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div>
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script lang="ts">
// Keep this across routes in the same tab and reset it on a full page load.
let agentIntroPlayed = false
</script>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useTitle } from '@vueuse/core'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import BrandIcon from '@/components/common/BrandIcon.vue'
import { sanitizeUrl } from '@/utils/url'
import { BRAND_LOGO, BRAND_NAME, resolveBrandName, resolveBrandSubtitle } from '@/utils/brandIdentity'
import { getHomePricing, type HomePricingGroup } from '@/api/modelPlaza'
import { formatScaled } from '@/utils/pricing'

const { t, locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const tr = (zh: string, en: string) => (locale?.value || 'zh').startsWith('zh') ? zh : en
const siteName = computed(() => {
  const name = resolveBrandName(appStore.cachedPublicSettings?.site_name || appStore.siteName)
  return name === BRAND_NAME || name.toLowerCase() === 'sshzyu' ? tr(BRAND_NAME, 'Sshzyu') : name
})
// App.vue writes the shared title again after loading public settings.
const pageTitle = useTitle(null, { observe: true, restoreOnUnmount: false })
watch([siteName, pageTitle], ([name, title]) => {
  if (title?.startsWith('Home - ')) pageTitle.value = tr('首页', 'Home') + ' - ' + name
}, { immediate: true })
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
  navigation: '主导航', welcome: '欢迎使用',
  description: '连接所需的模型，专注想做的事。',
  pauseMotion: '暂停页面动效', resumeMotion: '播放页面动效',
  pricingTitle: '模型价格', pricingMore: '模型广场',
  footerDescription: '一个 API 入口，连接 Claude、GPT、Gemini、DeepSeek 等主流模型。',
  footerProduct: '产品', footerConnect: '接入指南', footerStatus: '渠道状态',
  footerResources: '资源', footerPricing: '模型与价格', footerFaq: '常见问题', footerApiRef: 'API 参考',
  footerAccount: '账户', footerRegister: '注册', footerKeys: 'API 密钥', footerRedeem: '兑换余额',
} : {
  navigation: 'Main navigation', welcome: 'WELCOME TO',
  description: 'Connect to the models you need. Focus on what you create.',
  pauseMotion: 'Pause page animations', resumeMotion: 'Play page animations',
  pricingTitle: 'Model pricing', pricingMore: 'Model plaza',
  footerDescription: 'One API gateway for Claude, GPT, Gemini, DeepSeek and more.',
  footerProduct: 'Product', footerConnect: 'Connect guide', footerStatus: 'Channel status',
  footerResources: 'Resources', footerPricing: 'Models & pricing', footerFaq: 'FAQ', footerApiRef: 'API reference',
  footerAccount: 'Account', footerRegister: 'Register', footerKeys: 'API keys', footerRedeem: 'Redeem balance',
})
const publicModelGroups = ref<HomePricingGroup[]>([])
function platformLabel(platform: string) {
  return ({ openai: 'OpenAI', anthropic: 'Anthropic', gemini: 'Gemini', deepseek: 'DeepSeek', zhipu: 'GLM', kimi: 'Kimi', grok: 'Grok', kiro: 'Kiro', composite: 'Composite', bytedance: tr('字节跳动', 'ByteDance'), video: tr('字节跳动', 'ByteDance') } as Record<string, string>)[platform] || platform
}
function docsLink(path: string) {
  const base = docUrl.value || 'https://sshzyu.com/docs/'
  return `${base.replace(/\/?$/, '/')}${path}`
}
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

const canRegister = computed(() => !isAuthenticated.value && appStore.cachedPublicSettings?.registration_enabled !== false)
const consolePath = computed(() => isAuthenticated.value ? dashboardPath.value : '/login')
const startPath = computed(() => canRegister.value ? '/register' : consolePath.value)
const startLabel = computed(() => isAuthenticated.value ? t('home.goToDashboard') : canRegister.value ? tr('创建账户', 'Create an account') : t('home.login'))
const themeLabel = computed(() => isDark.value ? t('home.switchToLight') : t('home.switchToDark'))
const motionLabel = computed(() => motionPaused.value ? copy.value.resumeMotion : copy.value.pauseMotion)
const sections = computed(() => [
  { href: '#code', title: tr('接入示例', 'Examples') },
  { href: models.value.length ? '#models' : '#pricing', title: tr('模型', 'Models') },
  { href: '#pricing', title: copy.value.pricingTitle },
])
const menu = ref<HTMLDialogElement>()
const scrolled = ref(false)
const sampleFrame = ref<HTMLElement>()
const samplePanel = ref<HTMLElement>()
function updateScroll() {
  scrolled.value = window.scrollY > 32
  const frame = sampleFrame.value
  if (!frame) return
  // Keep the card tilted on entry, then flatten it as it approaches the sticky header.
  const lean = Math.min(1, Math.max(0, (frame.getBoundingClientRect().top - 140) / 460))
  frame.style.setProperty('--lean', String(lean))
}

// The orbit and code samples only need the public model names.
const models = computed(() => {
  const unique = new Map<string, HomePricingGroup['models'][number]>()
  for (const group of publicModelGroups.value) {
    for (const model of group.models) unique.set(model.name, model)
  }
  return [...unique.values()]
})
async function loadPublicModels() {
  try {
    const { groups } = await getHomePricing()
    publicModelGroups.value = groups
      .filter(g => g.models?.length && g.name.trim().toLowerCase() !== 'sd')
      .sort((a, b) => a.rate_multiplier - b.rate_multiplier)
  } catch {
    publicModelGroups.value = []
  }
}

// Production pricing snapshot, 2027-01-01. CNY per 1M tokens at the site's 1:1 recharge rate.
const modelPrices = [
  { name: 'gpt-6.1-sol', platform: 'openai', input: 0.24, output: 1.2, cacheRead: 0.012 },
  { name: 'gpt-6.1-terra', platform: 'openai', input: 0.24, output: 1.2, cacheRead: 0.012 },
  { name: 'gpt-6.2-astra', platform: 'openai', input: 0.96, output: 4.8, cacheRead: 0.048 },
  { name: 'gpt-6.2-sol', platform: 'openai', input: 0.24, output: 1.2, cacheRead: 0.012 },
  { name: 'gpt-6.3-astra', platform: 'openai', input: 0.96, output: 4.8, cacheRead: 0.048 },
  { name: 'claude-fable-5-1', platform: 'anthropic', input: 7, output: 35, cacheRead: 0.175 },
  { name: 'claude-fable-5-2', platform: 'anthropic', input: 5.6, output: 28, cacheRead: 0.14 },
  { name: 'claude-haiku-5-5', platform: 'anthropic', input: 0.07, output: 0.35, cacheRead: 0.007 },
  { name: 'claude-opus-5-5', platform: 'anthropic', input: 2.8, output: 14, cacheRead: 0.14 },
  { name: 'claude-opus-5-6', platform: 'anthropic', input: 6.72, output: 33.6, cacheRead: 0.336 },
  { name: 'claude-sonnet-5-5', platform: 'anthropic', input: 1.4, output: 7, cacheRead: 0.07 },
  { name: 'gemini-4-argon', platform: 'gemini', input: 3.2, output: 16, cacheRead: 0.16 },
  { name: 'gemini-4-carbon', platform: 'gemini', input: 3.2, output: 16, cacheRead: 0.16 },
  { name: 'gemini-4-hydrogen', platform: 'gemini', input: 1.2, output: 6, cacheRead: 0.06 },
  { name: 'gemini-4-neon', platform: 'gemini', input: 2.4, output: 12, cacheRead: 0.12 },
  { name: 'deepseek-v4.1-flash', platform: 'deepseek', input: 0.8, output: 3.2, cacheRead: 0.016 },
  { name: 'glm-5.3-flash', platform: 'zhipu', input: 0.32, output: 1.12, cacheRead: 0.092 },
  { name: 'kimi-k3.1-pro', platform: 'kimi', input: 5.2, output: 27.2, cacheRead: 0.52 },
]

function formatHomePrice(value: number): string {
  return formatScaled(value, 1, 2, 'cny')
}

const minimumInputPrice = formatHomePrice(Math.min(...modelPrices.map(row => row.input)))

const protocols = ['OpenAI', 'Anthropic', 'Gemini']
const protocol = ref(0)
const apiRoot = computed(() => {
  const url = sanitizeUrl(appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || '')
  return (url || 'https://sshzyu.com').replace(/(?:\/v1(?:beta)?)?\/?$/, '')
})
const examples = computed(() => {
  const match = (platform: string, pattern: RegExp) => models.value.find(m => m.platform === platform && pattern.test(m.name))?.name
  return [match('openai', /^gpt-[0-9]/i), match('anthropic', /^claude-sonnet/i) || match('anthropic', /^claude-/i), match('gemini', /^gemini-.*image/i) || match('gemini', /^gemini-/i)]
})
const snippet = computed(() => {
  const model = examples.value[protocol.value]
  const id = model ? JSON.stringify(model) : 'os.environ["MODEL_ID"]'
  const base = JSON.stringify(apiRoot.value)
  const task = tr('用 Python 写一个去重函数，保留原顺序。', 'Remove duplicates in Python while preserving order.')
  if (protocol.value === 1) return `import os
from anthropic import Anthropic

client = Anthropic(
    base_url=${base},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.messages.create(
    model=${id}, max_tokens=1024,
    messages=[{"role": "user", "content": "${task}"}],
)
print(reply.content[0].text)`
  if (protocol.value === 2) {
    const image = model?.includes('image')
    const prompt = image ? tr('为代码编辑器画一个蓝色的像素图标。', 'Draw a blue pixel icon for a code editor.') : task
    return `import os
from google import genai

client = genai.Client(
    http_options={"base_url": ${base}},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.models.generate_content(
    model=${id},
    contents="${prompt}",
)
${image ? 'for part in reply.parts:\n    if part.inline_data:\n        part.as_image().save("icon.png")' : 'print(reply.text)'}`
  }
  return `import os
from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(apiRoot.value + '/v1')},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.chat.completions.create(
    model="gpt-6.3-astra",
    messages=[{"role": "user", "content": "${task}"}],
)
print(reply.choices[0].message.content)`
})
const codeLines = computed(() => snippet.value.split('\n').map(line => ({
  highlight: /^(base_url|api_key|http_options)=/.test(line.trimStart()),
  parts: line.split(/("(?:[^"\\]|\\.)*"|\b(?:import|from|if|for|in|print)\b)/g).map((value, i) => ({
    value, kind: i % 2 ? value.startsWith('"') ? 'literal' : 'keyword' : '',
  })),
})))
function moveTab(event: KeyboardEvent) {
  const count = protocols.length
  const next = ({ ArrowLeft: (protocol.value + count - 1) % count, ArrowRight: (protocol.value + 1) % count, Home: 0, End: count - 1 } as Record<string, number>)[event.key]
  if (next === undefined) return
  event.preventDefault()
  protocol.value = next
  document.getElementById('protocol-' + next)?.focus()
}
const copied = ref<'ok' | 'manual' | ''>('')
const copyLabel = computed(() => {
  if (copied.value === 'manual') return tr('请手动复制', 'Copy manually')
  return copied.value === 'ok' ? tr('已复制', 'Copied') : tr('复制', 'Copy')
})
let clearCopy: number | undefined
watch(snippet, () => {
  copied.value = ''
  if (samplePanel.value) samplePanel.value.scrollLeft = 0
})
async function copyExample() {
  const code = snippet.value
  try {
    await navigator.clipboard.writeText(code)
    if (code !== snippet.value) return
    copied.value = 'ok'
  } catch {
    if (!samplePanel.value) return
    window.getSelection()?.selectAllChildren(samplePanel.value)
    copied.value = document.execCommand('copy') ? 'ok' : 'manual'
  }
  window.clearTimeout(clearCopy)
  clearCopy = window.setTimeout(() => { copied.value = '' }, 2300)
}

onMounted(() => {
  initTheme()
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
  if (!compactHomeEnabled.value && !hasHomeContent.value) void loadPublicModels()
  updateScroll()
  window.addEventListener('scroll', updateScroll, { passive: true })
  window.addEventListener('resize', updateScroll)
})
onUnmounted(() => {
  window.clearTimeout(clearCopy)
  window.removeEventListener('scroll', updateScroll)
  window.removeEventListener('resize', updateScroll)
})

const toolRows = [
  ['Claude Code', 'Codex', 'DeepSeek Harness', 'pi', 'Gemini CLI', 'OpenCode', 'Claude Desktop'],
  ['Cursor', 'VS Code', 'OpenClaw', 'Chatbox', 'Kelivo', 'RikkaHub', 'Cherry Studio'],
]

// Local demo only. The home page never submits a request to Agent.
const agentCard = ref<HTMLElement | null>(null)
const agentIntroPlaying = ref(false)
const agentFollowUp = ref(false)
const followUpPrompt = computed(() => tr('怎么防止以后又变慢？', 'How do we prevent a regression?'))
function sendAgentFollowUp() {
  agentIntroPlaying.value = false
  agentFollowUp.value = true
}
watch(agentCard, (card, _, onCleanup) => {
  if (!card || agentIntroPlayed || typeof IntersectionObserver === 'undefined') return
  const observer = new IntersectionObserver(([entry]) => {
    if (entry.intersectionRatio < .22) return
    observer.disconnect()
    agentIntroPlayed = true
    if (motionPaused.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches || card.contains(document.activeElement)) return
    agentIntroPlaying.value = true
  }, { threshold: .22 })
  observer.observe(card)
  onCleanup(() => observer.disconnect())
}, { flush: 'post' })

const closingTitle = ref<HTMLElement | null>(null)
const closingTitleEntered = ref(false)
watch(closingTitle, (title, _, onCleanup) => {
  if (!title || closingTitleEntered.value || typeof IntersectionObserver === 'undefined') return
  const observer = new IntersectionObserver(([entry]) => {
    if (entry.intersectionRatio < .4) return
    observer.disconnect()
    if (!motionPaused.value) closingTitleEntered.value = true
  }, { threshold: .4 })
  observer.observe(title)
  onCleanup(() => observer.disconnect())
}, { flush: 'post' })

// Group the public catalog by provider for the interactive model preview.
const orbitPlatforms = computed(() => {
  const providers = new Map<string, string[]>()
  for (const model of models.value) {
    const brand = /^seed(?:ance|ream)/i.test(model.name) ? 'bytedance' : model.platform
    if (!brand) continue
    const names = providers.get(brand) ?? []
    if (names.length < 3) names.push(model.name)
    providers.set(brand, names)
  }
  return Array.from(providers, ([brand, names]) => ({ brand, names }))
})
const orbitStage = ref<HTMLElement | null>(null)
const orbitCanvas = ref<HTMLCanvasElement | null>(null)
const orbitActive = ref('')
const orbitRadii = [.51, .77, 1]
const orbitPhases = [.32, 1.4, .8]
const fullTurn = Math.PI * 2
let orbitAngle = 0
let orbitInclination = 0
let orbitMomentum = 0
let orbitMoved = false
let orbitPointer: { x: number; y: number } | null = null
let orbitDrag: { id: number; x: number; y: number; angle: number; inclination: number; lastX: number; lastTime: number; speed: number } | null = null
let wakeOrbit = () => {}

function startOrbitDrag(event: PointerEvent) {
  if (event.button !== 0 || !event.isPrimary) return
  orbitMoved = false
  orbitMomentum = 0
  orbitDrag = {
    id: event.pointerId, x: event.clientX, y: event.clientY, angle: orbitAngle, inclination: orbitInclination,
    lastX: event.clientX, lastTime: event.timeStamp, speed: 0,
  }
}
function moveOrbitDrag(event: PointerEvent) {
  const stage = orbitStage.value
  if (!stage || !event.isPrimary) return
  const bounds = stage.getBoundingClientRect()
  if (event.pointerType !== 'touch' || orbitDrag?.id === event.pointerId) {
    orbitPointer = { x: event.clientX - bounds.left, y: event.clientY - bounds.top }
    wakeOrbit()
  }
  const drag = orbitDrag
  if (!drag || drag.id !== event.pointerId) return
  const dx = event.clientX - drag.x
  const dy = event.clientY - drag.y
  if (!orbitMoved) {
    const distance = event.pointerType === 'touch' ? Math.abs(dx) : Math.hypot(dx, dy)
    if (distance < 6) return
    orbitActive.value = ''
    stage.setPointerCapture(event.pointerId)
    orbitMoved = true
  }
  const radiansPerPixel = 3.6 / Math.min(bounds.width, 960)
  const elapsed = Math.max(8, event.timeStamp - drag.lastTime)
  drag.speed = (event.clientX - drag.lastX) * radiansPerPixel / elapsed
  drag.lastX = event.clientX
  drag.lastTime = event.timeStamp
  orbitAngle = drag.angle + dx * radiansPerPixel
  orbitInclination = Math.max(-.3, Math.min(.42, drag.inclination + dy / 410))
}
function stopOrbitDrag(event: PointerEvent) {
  if (!orbitDrag || orbitDrag.id !== event.pointerId) return
  if (orbitMoved && event.type === 'pointerup' && event.timeStamp - orbitDrag.lastTime < 85) {
    orbitMomentum = Math.max(-.0038, Math.min(.0038, orbitDrag.speed * .65))
  }
  if (event.pointerType === 'touch' || event.type === 'pointercancel') orbitPointer = null
  orbitDrag = null
  wakeOrbit()
}
function leaveOrbit() {
  orbitPointer = null
  if (orbitDrag && !orbitMoved) orbitDrag = null
  wakeOrbit()
}
function hoverOrbitNode(event: PointerEvent, brand: string) {
  if (event.pointerType === 'mouse' && !orbitDrag) orbitActive.value = brand
}
function openOrbitNode(event: MouseEvent, brand: string) {
  if (orbitMoved && event.detail) return
  const toggle = !event.detail || (event as PointerEvent).pointerType === 'touch'
  orbitActive.value = orbitActive.value === brand && toggle ? '' : brand
}

// Sample the Shiyu mark once so the same particles can gather and disperse.
function sampleOrbitMark() {
  const mask = document.createElement('canvas')
  mask.width = mask.height = 148
  const context = mask.getContext('2d', { willReadFrequently: true })
  if (!context) return []
  context.lineWidth = 13
  context.lineCap = 'round'
  context.stroke(new Path2D('M21 131h69a40 40 0 0 0 0-80H53a19 19 0 0 1 0-38h64'))
  context.beginPath()
  context.arc(130, 13, 8, 0, fullTurn)
  context.fill()
  const pixels = context.getImageData(0, 0, 148, 148).data
  const points = []
  for (let y = 0; y < 148; y++) {
    for (let x = 0; x < 148; x++) {
      if (pixels[(y * 148 + x) * 4 + 3] < 150 || Math.random() < .21) continue
      points.push({ x: (x + Math.random() - 74) / 148, y: (y + Math.random() - 74) / 148, angle: Math.random() * fullTurn, seed: Math.random() })
    }
  }
  return points
}

watch(orbitStage, (stage, _, cleanup) => {
  if (!stage || !orbitCanvas.value) return
  const canvas = orbitCanvas.value
  const context = canvas.getContext('2d')
  const mark = sampleOrbitMark()
  const dust = Array.from({ length: 6100 }, (_, index) => {
    const angle = Math.random() * fullTurn
    const radius = orbitRadii[index % orbitRadii.length] + (Math.random() - Math.random()) * .29
    return { x: Math.cos(angle) * radius, y: Math.sin(angle) * radius, height: (Math.random() - .5) * .15, seed: Math.random() }
  })
  const nodes = stage.getElementsByTagName('button')
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)')
  const palette = { dust: '#3f80d9', ring: '#3975c0', spark: '#86c8ff', mark: '#297ce1' }
  let frame = 0
  let previous = 0
  let elapsed = 0
  let visible = false
  let width = 0
  let height = 0
  let scatter = 0
  let pointerX = 0
  let pointerY = 0
  let pitch = .56
  let roll = .16

  function draw(delta: number) {
    if (!width || !height) return
    const desktop = window.innerWidth >= 1024
    const centerX = width * (desktop ? .665 : .5)
    const centerY = height * (desktop ? .53 : .48)
    const radius = desktop ? Math.min(width * .33, 580) : Math.min(width * .41, 335)
    const viewPitch = Math.sin(pitch) * (desktop ? 1 : 1.1)
    const viewDepth = Math.cos(pitch) * (desktop ? .24 : .13)
    const cosRoll = Math.cos(roll)
    const sinRoll = Math.sin(roll)
    const orbitHeight = radius * Math.hypot(sinRoll, viewPitch * cosRoll) / (1 - viewDepth)
    const verticalScale = Math.min(1, (Math.min(centerY, height - centerY) - 66) / orbitHeight)
    const logoSize = radius * (desktop ? .31 : .72)
    const moving = !motionPaused.value && !reduced.matches
    const dark = isDark.value

    // Rings, dust and clickable nodes share this camera and stay aligned while dragging.
    function project(x: number, y: number, elevation = 0) {
      const size = 1 / (1 - y * viewDepth)
      const vertical = y * viewPitch + elevation
      return {
        x: centerX + (x * cosRoll - vertical * sinRoll) * radius * size,
        y: centerY + (x * sinRoll + vertical * cosRoll) * radius * size * verticalScale,
        size,
      }
    }
    for (let i = 0; i < nodes.length; i++) {
      const ring = i % orbitRadii.length
      const count = Math.ceil((nodes.length - ring) / orbitRadii.length)
      const a = orbitAngle * (1 - ring * .19) + orbitPhases[ring] + Math.floor(i / orbitRadii.length) * fullTurn / count
      const depth = Math.sin(a)
      const point = project(Math.cos(a) * orbitRadii[ring], depth * orbitRadii[ring])
      const node = nodes[i]
      node.style.transform = 'translate(' + point.x + 'px,' + point.y + 'px) translate(-50%,-50%) scale(' + Math.max(.69, Math.min(1.12, point.size * .94)) + ')'
      const textOverlap = desktop ? Math.max(0, (width * .41 - point.x) / 175) : 0
      node.style.setProperty('--orbit-depth', String(Math.max(.42, .73 + .27 * (depth + 1) / 2 - textOverlap)))
      node.style.setProperty('--orbit-layer', String(2 + Math.round((depth + 1) * 10)))
      node.classList.toggle('orbit-right', point.x > width * .76)
      node.classList.toggle('orbit-left', point.x < width * .26)
      node.classList.toggle('orbit-bottom', point.y > height * .63)
    }
    if (!context) return
    context.clearRect(0, 0, width, height)
    context.strokeStyle = dark ? palette.spark : palette.ring
    context.lineWidth = .85
    for (const r of orbitRadii) {
      for (let side = 0; side < 2; side++) {
        context.beginPath()
        for (let i = 0; i <= 72; i++) {
          const angle = side * Math.PI + i * Math.PI / 72
          const point = project(Math.cos(angle) * r, Math.sin(angle) * r)
          if (i === 0) context.moveTo(point.x, point.y)
          else context.lineTo(point.x, point.y)
        }
        context.globalAlpha = side === 0 ? .36 : .16
        context.stroke()
      }
    }
    context.beginPath()
    for (let i = 0; i < 96; i++) {
      const a = i * fullTurn / 96
      const x = Math.cos(a), y = Math.sin(a)
      const start = project(x * 1.022, y * 1.022)
      const end = project(x * (i % 4 ? 1.033 : 1.052), y * (i % 4 ? 1.033 : 1.052))
      context.moveTo(start.x, start.y)
      context.lineTo(end.x, end.y)
    }
    context.globalAlpha = .26
    context.stroke()

    const dustAngle = orbitAngle * .61
    const cosDust = Math.cos(dustAngle), sinDust = Math.sin(dustAngle)
    const dustCount = width < 640 ? 1900 : dust.length
    let lastSpark = false
    context.fillStyle = palette.dust
    for (let i = 0; i < dustCount; i++) {
      const star = dust[i]
      const x = star.x * cosDust - star.y * sinDust
      const y = star.x * sinDust + star.y * cosDust
      const point = project(x, y, star.height)
      const spark = star.seed > .93
      if (spark !== lastSpark) context.fillStyle = spark && dark ? palette.spark : palette.dust
      lastSpark = spark
      context.globalAlpha = (spark ? .74 : .22 + star.seed * .31) * (.72 + y * .24) * (dark ? 1 : .78)
      const size = (.52 + star.seed * (spark ? 1.1 : .6)) * point.size
      context.fillRect(point.x, point.y, size, size)
    }

    const markX = centerX
    const markY = centerY - logoSize * .04
    const activePointer = moving && orbitPointer && Math.hypot(orbitPointer.x - markX, orbitPointer.y - markY) < logoSize * .83
    if (activePointer && orbitPointer) {
      pointerX = orbitPointer.x
      pointerY = orbitPointer.y
    }
    const ease = Math.min(1, delta / (activePointer ? 72 : 215))
    scatter += (Number(!!activePointer) - scatter) * ease
    if (!moving) scatter = 0
    const gather = moving ? (1 - Math.min(1, elapsed / 860)) ** 2 : 0
    const sweep = (elapsed % 5600) / 5600 * 1.65 - .82
    const scatterRadius = logoSize * .59
    context.fillStyle = dark ? palette.spark : palette.mark
    for (let i = 0; i < mark.length; i += width < 640 ? 2 : 1) {
      const pixel = mark[i]
      let x = markX + pixel.x * logoSize
      let y = markY + pixel.y * logoSize
      const dx = x - pointerX, dy = y - pointerY
      const distance = Math.hypot(dx, dy)
      const force = scatter * Math.max(0, 1 - distance / scatterRadius) ** 1.65
      const burst = logoSize * (force * (.20 + pixel.seed * .55) + gather * pixel.seed * .68)
      x += (force && distance > .1 ? dx / distance : Math.cos(pixel.angle)) * burst
      y += (force && distance > .1 ? dy / distance : Math.sin(pixel.angle)) * burst
      const shine = Math.max(0, 1 - Math.abs(pixel.x - sweep + pixel.y * .24) * 6)
      context.globalAlpha = Math.min(1, (.50 + pixel.seed * .46 + shine * .34) * (1 - force * .43))
      const size = (desktop ? .83 : .72) + pixel.seed * (desktop ? .63 : .43) + shine * .23
      context.fillRect(x, y, size, size)
    }
    context.globalAlpha = 1
  }

  function animate(now: number) {
    if (previous && now - previous < 28) {
      frame = requestAnimationFrame(animate)
      return
    }
    frame = 0
    const delta = previous ? Math.min(now - previous, 55) : 32
    const moving = !reduced.matches && !motionPaused.value
    if (moving && visible) {
      elapsed += delta
      if (!orbitDrag && !orbitActive.value) {
        orbitAngle += delta * (.00016 + orbitMomentum)
        orbitMomentum *= Math.exp(-delta / 460)
      }
    }
    const targetPitch = .53 + orbitInclination + (moving ? Math.sin(elapsed / 6400) * .055 : 0)
    const targetRoll = .14 + Math.sin(orbitAngle * .48) * .16
    pitch += (targetPitch - pitch) * (moving ? .18 : 1)
    roll += (targetRoll - roll) * (moving ? .16 : 1)
    draw(delta)
    previous = moving && visible ? now : 0
    if (previous) wakeOrbit()
  }
  wakeOrbit = () => {
    if (!frame && visible) frame = requestAnimationFrame(animate)
  }
  const resize = new ResizeObserver(() => {
    width = stage.clientWidth
    height = stage.clientHeight
    const ratio = Math.min(window.devicePixelRatio || 1, 1.65)
    canvas.width = Math.round(width * ratio)
    canvas.height = Math.round(height * ratio)
    context?.setTransform(ratio, 0, 0, ratio, 0, 0)
    draw(1000)
  })
  const visibility = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting
    if (visible) wakeOrbit()
    else {
      cancelAnimationFrame(frame)
      frame = 0
      previous = 0
      orbitPointer = null
    }
  })
  resize.observe(stage)
  visibility.observe(stage)
  reduced.addEventListener('change', wakeOrbit)
  const stop = watch([isDark, motionPaused, orbitPlatforms], () => { draw(32); wakeOrbit() }, { flush: 'post' })
  cleanup(() => {
    stop()
    resize.disconnect()
    visibility.disconnect()
    reduced.removeEventListener('change', wakeOrbit)
    cancelAnimationFrame(frame)
    wakeOrbit = () => {}
    orbitDrag = null
    orbitPointer = null
  })
}, { flush: 'post' })

</script>

<style scoped>

/* Page layout and theme */
.brand-home {
  --home-canvas: #fafaf8;
  --home-soft: #f1f2f4;
  --home-ink: #111216;
  --home-muted: #595e68;
  --home-accent: #1264db;
  --home-line: #dfe1e6;
  --panel: #fff;
  --mono: 'Rain Mono', Consolas, 'Microsoft YaHei', monospace;
  --lift: 0 18px 36px -22px #172b502e, 0 4px 10px -6px #172b5012;
  --tint: color-mix(in srgb, var(--home-accent) 8%, transparent);
  --home-section-fade: clamp(84px, 9vw, 144px);
  --home-section-edge: 10px;
  --home-section-mask: linear-gradient(to bottom,
    transparent var(--home-section-edge), #000 var(--home-section-fade),
    #000 calc(100% - var(--home-section-fade)), transparent calc(100% - var(--home-section-edge)));
  min-height: 100vh;
  color: var(--home-ink);
  background: var(--home-canvas);
  font-family: 'Rain Geist', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  -webkit-font-smoothing: antialiased;
}
:global(.dark .brand-home) {
  --home-canvas: #09090b;
  --home-soft: #1b1c20;
  --home-ink: #fafafa;
  --home-muted: #a6a9b4;
  --home-accent: #5aa1ff;
  --home-line: #2c2d32;
  --panel: #141417;
  --lift: 0 24px 46px -25px #0009;
}
.wrap { width: min(100%, 1152px); margin-inline: auto; padding-inline: 24px; }
.block { padding-block: 112px; }
.brand-home [id] { scroll-margin-top: 84px; }
.brand-home h1, .brand-home h2 { font-family: 'Rain Archivo', 'PingFang SC', 'Microsoft YaHei', sans-serif; font-weight: 600; line-height: 1.42; letter-spacing: -.045em; text-wrap: balance; overflow-wrap: anywhere; }
.brand-home h2 { font-size: 48px; }
.brand-home h2 > span, .hero-intro h1 > span + span { color: var(--home-accent); }
.brand-home h2, .hero-intro h1 { transform: skewX(-5deg); }
.lead { max-width: 672px; margin-top: 16px; color: var(--home-muted); font-size: 18px; line-height: 32px; text-wrap: pretty; }
.brand-home code { font-family: var(--mono); }
.brand-home :is(a, button, summary, pre):focus-visible { outline: 2px solid var(--home-accent); outline-offset: 3px; }
.brand-home button, .brand-home summary { cursor: pointer; }
.brand-home button:disabled { cursor: wait; opacity: .65; }
.brand-home ::selection { color: var(--home-ink); background: color-mix(in srgb, var(--home-accent) 26%, transparent); }

/* Condense the fixed-width navigation on scroll. */
.home-header { position: sticky; top: 0; z-index: 20; height: 56px; padding: 8px 16px 0; }
.home-nav, .home-nav-actions, .nav-links, .home-icon-link, .home-nav-console, .home-brand, .drawer-head { display: flex; align-items: center; }
.home-nav { margin-inline: auto; width: 100%; max-width: 1800px; height: 48px; padding: 0 18px; border-radius: 30px; gap: 32px; border: 1px solid transparent; font-size: 14px; font-weight: 500; transition: max-width .45s, background .35s, box-shadow .35s, border-color .35s; }
.floating .home-nav { max-width: 992px; border-color: var(--home-line); background: color-mix(in srgb, var(--home-canvas) 85%, transparent); backdrop-filter: blur(20px); box-shadow: var(--lift); }
.home-brand { gap: 10px; font-size: 18px; font-weight: 650; letter-spacing: -.04em; white-space: nowrap; }
.home-brand-symbol { position: relative; flex: none; display: flex; border-radius: 9px; animation: brand-breathe 4.8s ease-in-out infinite; }
.home-brand-symbol::after { content: ''; position: absolute; inset: 0; border-radius: inherit; background: linear-gradient(110deg, transparent 20%, #ffffff50 48%, transparent 75%); background-size: 300% 100%; animation: brand-sheen 4.8s ease-in-out infinite; }
.home-brand-mark { width: 30px; height: 30px; object-fit: contain; border-radius: 9px; }
.home-nav-actions { margin-left: auto; gap: 4px; }
.nav-links { gap: 24px; }
.nav-links a, .sign-in { padding-block: 10px; }
.nav-links a:hover, .sign-in:hover, .home-drawer a:hover { color: var(--home-accent); }
.sign-in { margin: 0 12px; }
.home-icon-link { width: 36px; height: 36px; justify-content: center; border-radius: 50%; }
.home-icon-link:hover { background: var(--home-soft); }
.home-motion-toggle svg { width: 16px; height: 16px; }
.home-nav-console { min-height: 32px; margin-left: 4px; gap: 8px; padding: 0 14px; color: var(--home-canvas); background: var(--home-ink); border-radius: 10px; }
.home-nav-console:hover { opacity: .8; }
.home-user-initial { border: 1px solid currentColor; border-radius: 50%; width: 18px; line-height: 16px; font-size: 10px; text-align: center; }
.mobile-menu { display: none; }
.home-drawer { margin: 0; width: min(300px, 85vw); height: 100dvh; max-height: none; background: var(--home-canvas); color: var(--home-ink); }
.home-drawer::backdrop { background: #09090b70; }
.home-drawer > div { padding: 16px 22px; }
.drawer-head { justify-content: space-between; font-size: 19px; font-weight: 650; margin-bottom: 24px; }
.home-drawer nav a { display: block; padding-block: 15px; border-bottom: 1px solid var(--home-line); }

/* Brand and code sample */
.scene { position: relative; isolation: isolate; }
.home-hero { text-align: center; padding: clamp(24px, 4vh, 40px) 0 72px; }
.scene::before, .terminal::after, .orbit-stage::before { content: ''; position: absolute; inset: 0; z-index: -1; pointer-events: none; }
.scene::before { mask-size: cover; mask-position: center; }
.hero-emblem { margin: 0 auto 5px; width: 240px; height: 166px; display: grid; place-items: center; }
.hero-emblem svg { width: 100%; height: 100%; overflow: visible; }
.hero-custom-logo { width: 135px; height: 135px; object-fit: contain; animation: brand-breathe 4.8s ease-in-out infinite; }
.emblem-orbit, .emblem-tick { stroke: var(--home-line); stroke-width: 1; }
.emblem-primary { stroke: var(--home-ink); stroke-width: 7; stroke-linecap: round; stroke-dasharray: 470; animation: emblem-draw 1000ms 100ms both; }
.emblem-secondary { stroke: var(--home-ink); stroke-opacity: .28; stroke-width: 2; stroke-linecap: round; }
.emblem-node { fill: var(--home-accent); }
.emblem-satellite { fill: var(--home-accent); transform-origin: 190px 132px; animation: emblem-orbit 16s linear infinite; }
.emblem-orbit-trail { stroke: var(--home-accent); stroke-width: 1.5; stroke-linecap: round; opacity: .38; }
.emblem-node-ring { fill: none; stroke: var(--home-accent); stroke-width: 1; transform-box: fill-box; transform-origin: center; animation: emblem-signal 4.8s ease-out infinite; }
.hero-welcome { color: var(--home-muted); letter-spacing: .16em; font-size: 14px; font-weight: 500; }
.hero-intro h1 { margin-top: 6px; font-size: clamp(42px, 5vw, 72px); line-height: 1.3; }
.hero-intro h1 span { display: inline-block; animation: resolve .95s .08s cubic-bezier(.16,1,.3,1) backwards; }
.hero-intro h1 span + span { animation-delay: .33s; }
@keyframes resolve { from { opacity: 0; filter: blur(16px); transform: translateY(.35em); } }
.hero-description { color: var(--home-muted); font-size: 20px; line-height: 32px; }
.hero-actions, .price-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; margin-top: 36px; }
.hero-actions { justify-content: center; }
.hero-btn, .home-primary-action { display: inline-flex; justify-content: center; align-items: center; gap: 10px; padding-inline: 28px; min-height: 44px; border-radius: 999px; font-size: 15px; font-weight: 600; transition: box-shadow .22s, transform .22s; }
.primary, .home-primary-action { background: var(--home-ink); color: var(--home-canvas); box-shadow: inset 0 0 9px #468aff66, 0 4px 14px -9px var(--home-accent); }
.secondary { background: var(--panel); border: 1px solid var(--home-line); }
.hero-actions .secondary { padding: 0 9px 0 21px; }
.secondary > span { display: grid; place-items: center; width: 28px; height: 28px; border: 1px solid var(--home-line); border-radius: 50%; transform: rotate(-45deg); }
@property --home-cta-angle { syntax: '<angle>'; inherits: false; initial-value: 35deg; }
.hero-actions .hero-btn { position: relative; isolation: isolate; }
.hero-actions .primary {
  border: 1.5px solid transparent;
  background: linear-gradient(var(--home-ink), var(--home-ink)) padding-box,
    conic-gradient(from var(--home-cta-angle, 35deg), #4f96ff, #b9dcff 64deg, #547bc054 124deg 203deg,
      #60a7ff 256deg, #d2e6ff 292deg, #4f96ff) border-box;
  animation: home-cta-outline 7s linear infinite;
}
.hero-actions .secondary { overflow: hidden; transition: border-color .26s, box-shadow .26s, transform .22s; }
.hero-actions .secondary::before {
  position: absolute;
  z-index: -1;
  top: 50%;
  left: 12%;
  width: 72px;
  aspect-ratio: 1;
  border-radius: 50%;
  background: color-mix(in srgb, var(--home-accent) 19%, var(--panel));
  content: '';
  transform: translate(-50%, -50%) scale(0);
  transition: transform .48s cubic-bezier(.2, .7, .2, 1);
}
.hero-actions .secondary > span { transition: border-color .24s, background-color .24s, rotate .32s; }
.hero-actions .secondary:is(:hover, :focus-visible) { border-color: color-mix(in srgb, var(--home-accent) 66%, var(--home-line)); }
.hero-actions .secondary:is(:hover, :focus-visible)::before { transform: translate(-50%, -50%) scale(10); }
.hero-actions .secondary:is(:hover, :focus-visible) > span { border-color: var(--home-accent); background: var(--panel); rotate: 45deg; }
@keyframes home-cta-outline { from { --home-cta-angle: 35deg; } to { --home-cta-angle: 395deg; } }
.hero-btn:hover { transform: translateY(-2px); box-shadow: 0 7px 18px -11px var(--home-accent), inset 0 0 12px #468aff50; }
.hero-btn:active { transform: scale(.98); }
.sample-frame { --tilt: 12deg; margin: 48px auto 0; max-width: 896px; perspective: 1250px; text-align: left; }
.sample-card {
  border: 1px solid color-mix(in srgb, var(--home-accent) 24%, var(--home-line));
  border-radius: 18px;
  box-shadow: 0 40px 90px -43px color-mix(in srgb, var(--home-accent) 34%, transparent), var(--lift);
  overflow: hidden;
  background: linear-gradient(115deg, var(--panel), color-mix(in srgb, var(--home-accent) 3%, var(--panel)));
  transform-origin: 50% 0;
  transform: scale(calc(1 - var(--lean, 0) * .05)) rotateX(calc(var(--lean, 0) * var(--tilt)));
}
.sample-bar, .sample-bar [role=tablist], .sample-bar button { display: flex; align-items: center; }
.sample-bar { padding: 8px 12px; gap: 8px; justify-content: space-between; border-bottom: 1px solid var(--home-line); }
.sample-bar [role=tablist] { gap: 4px; }
.sample-bar button { padding-inline: 12px; border-radius: 8px; min-height: 36px; gap: 6px; font-size: 14px; font-weight: 500; color: var(--home-muted); }
.sample-bar button:hover { color: var(--home-ink); }
.sample-bar button[aria-selected=true] { background: var(--home-soft); color: var(--home-ink); }
.sample-card pre { margin: 0; padding: 20px 0; overflow-x: auto; font: 14px/32px var(--mono); }
.sample-card code { display: block; min-width: max-content; }
.sample-line { display: block; padding-inline: 22px; }
.highlighted { background: var(--tint); box-shadow: inset 2px 0 var(--home-accent); }
.keyword { color: var(--home-accent); }
.literal { color: #156675; }
:global(.dark .sample-line .literal) { color: #82d2dd; }

/* Original two-row tool marquee. Each repeated set includes its trailing gap. */
.tool-marquee { width: min(832px, 100%); margin: 26px auto 22px; display: grid; gap: 12px; mask-image: linear-gradient(90deg, transparent, #000 10% 90%, transparent); }
.tool-row { overflow: hidden; }
.tool-track, .tool-set { display: flex; width: max-content; }
.tool-track { animation: tool-marquee 55s linear infinite; }
.tool-set { gap: 12px; justify-content: space-around; min-width: 960px; padding-right: 12px; }
.tool-row:nth-child(2) .tool-track { animation-duration: 45s; animation-direction: reverse; }
.tool-marquee:hover .tool-track { animation-play-state: paused; }
@keyframes tool-marquee { to { transform: translateX(-50%); } }
.tool-chip { flex: none; display: inline-flex; align-items: center; gap: 8px; height: 36px; padding: 0 16px; border-radius: 999px; background: var(--panel); border: 1px solid var(--home-line); font-size: 14px; font-weight: 500; white-space: nowrap; }

.model-orbit { position: relative; isolation: isolate; overflow: clip; padding-top: 80px; }
.orbit-intro { position: relative; z-index: 2; pointer-events: none; text-align: center; }
.orbit-stage {
  position: relative;
  isolation: isolate;
  height: 430px;
  touch-action: pan-y;
  cursor: grab;
  user-select: none;
  --orbit-center: 50%;
}
.orbit-stage::before {
  mask-image: var(--home-section-mask);
  background: radial-gradient(ellipse 54% 60% at var(--orbit-center) 70%,
    color-mix(in srgb, var(--home-accent) 13%, transparent), transparent 80%),
    radial-gradient(ellipse 75% 49% at var(--orbit-center) 84%,
      color-mix(in srgb, var(--home-accent) 9%, transparent), transparent 83%);
}
.orbit-stage:active { cursor: grabbing; }
.orbit-plane, .orbit-canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }
.orbit-canvas { display: block; mask-image: var(--home-section-mask); }
.orbit-node { position: absolute; left: 0; top: 0; z-index: var(--orbit-layer, 1); opacity: var(--orbit-depth, 0); display: grid; place-items: center; width: 39px; height: 39px; border: 1px solid color-mix(in srgb, var(--home-accent) 28%, var(--home-line)); border-radius: 31%; background: color-mix(in srgb, var(--panel) 83%, var(--home-accent)); color: var(--home-ink); box-shadow: inset 0 1px 0 #ffffff22, 0 8px 26px -13px var(--home-accent); pointer-events: auto; cursor: pointer; transition: box-shadow .2s, border-color .2s; }
.orbit-node :deep(svg), .orbit-node :deep(img) { width: 48%; height: auto; pointer-events: none; }
.orbit-node[aria-expanded="true"], .orbit-node:focus-visible { z-index: 30; opacity: 1; border-color: var(--home-accent); box-shadow: 0 0 24px color-mix(in srgb, var(--home-accent) 34%, transparent); }
.orbit-name { position: absolute; top: calc(100% + 5px); font-size: 11px; font-weight: 600; white-space: nowrap; }
.orbit-info { position: absolute; top: calc(100% + 30px); left: 50%; transform: translateX(-50%); display: grid; width: max-content; max-width: min(220px, 54vw); padding: 12px 15px; gap: 5px; border: 1px solid var(--home-line); border-radius: 14px; text-align: left; color: var(--home-ink); background: var(--panel); box-shadow: 0 14px 34px -15px #0004; font: 13px/1.45 var(--mono); overflow-wrap: anywhere; pointer-events: none; }
.orbit-left .orbit-info { left: 0; transform: none; }
.orbit-right .orbit-info { left: auto; right: 0; transform: none; }
.orbit-bottom .orbit-info { top: auto; bottom: calc(100% + 10px); }
@media (min-width: 640px) {
  .model-orbit { padding-top: 112px; }
  .orbit-stage { height: 576px; }
  .orbit-node { width: 54px; height: 54px; }
  .orbit-name { font-size: 14px; }
}
@media (min-width: 1024px) {
  .model-orbit { padding-top: 0; }
  .orbit-intro { display: flex; align-items: center; min-height: 736px; text-align: left; }
  .orbit-intro > div { max-width: min(35vw, 448px); }
  .orbit-intro h2 span { display: block; }
  .orbit-stage { --orbit-center: 68%; position: absolute; inset: 0; height: auto; }
}

/* Model examples and Agent conversation */
.scene { overflow: clip; }
.scene::before { background: var(--home-accent); opacity: .16; }
.terminal { padding-block: 144px; }
.terminal::after {
  background: linear-gradient(to bottom,
      var(--home-canvas) var(--home-section-edge), transparent var(--home-section-fade),
      transparent calc(100% - var(--home-section-fade)), var(--home-canvas) calc(100% - var(--home-section-edge))),
    linear-gradient(to right, var(--home-canvas), transparent);
}
.split { display: grid; grid-template-columns: 1fr 1.15fr; align-items: center; gap: 48px; }
.split > * { min-width: 0; }
.split h2 span { display: block; }
.agent-chat {
  --added: #13734c;
  --removed: #af3844;
  background: var(--panel);
  border: 1px solid var(--home-line);
  border-radius: 20px;
  box-shadow: var(--lift);
  font-size: 15px;
  line-height: 1.75;
  overflow-wrap: anywhere;
}
:global(.dark .agent-chat) { --added: #77d7a7; --removed: #ff959e; }
.agent-bar, .agent-identity, .agent-chat summary, .agent-follow { display: flex; align-items: center; gap: 9px; }
.agent-bar { min-height: 55px; padding: 10px 24px; font-size: 14px; border-bottom: 1px solid var(--home-line); }
.agent-bar strong, .agent-identity strong { font-weight: 600; }
.agent-identity span, .agent-log { color: var(--home-muted); font-size: 13px; }
.agent-chat summary:hover { color: var(--home-accent); }
.agent-thread { padding: 22px 24px 24px; }
.agent-prompt { margin: 0 0 18px auto; max-width: 90%; width: fit-content; padding: 10px 15px; border-radius: 16px 16px 4px; background: var(--tint); }
.agent-identity img { border-radius: 6px; }
.agent-chat summary { cursor: pointer; list-style: none; min-height: 40px; }
.agent-chat summary::-webkit-details-marker { display: none; }
.agent-chat summary :deep(svg) { flex: none; }
.agent-chat summary :deep(svg:last-child) { transition: transform .2s; }
.agent-chat details[open] summary :deep(svg:last-child) { transform: rotate(180deg); }
.agent-log { margin: 4px 0 6px; }
.agent-log pre, .agent-diff { border: 1px solid var(--home-line); border-radius: 12px; overflow: hidden; background: var(--home-canvas); font: 13px/1.7 var(--mono); }
.agent-log pre { white-space: pre-wrap; padding: 10px 14px; margin-bottom: 14px; }
.agent-diff { margin: 16px 0; }
.agent-diff summary { padding: 0 14px; }
.agent-diff summary code { margin-right: auto; }
.diff-remove { color: var(--removed); }
.diff-add { color: var(--added); }
.agent-diff > code { display: block; padding: 5px 14px 5px 30px; text-indent: -16px; background: color-mix(in srgb, currentColor 8%, transparent); }
.agent-follow { width: 100%; justify-content: space-between; margin-top: 20px; padding: 9px 9px 9px 16px; background: var(--home-canvas); border: 1px solid var(--home-line); border-radius: 16px; font-size: 14px; text-align: left; transition: border-color .2s; }
.agent-follow:hover { border-color: var(--home-accent); }
.agent-follow span { display: grid; place-items: center; width: 30px; height: 30px; flex: none; border-radius: 50%; background: var(--home-ink); color: var(--panel); }
.agent-thread [aria-live] .agent-prompt { margin-top: 20px; }
.agent-answer, .agent-intro-playing > :not([aria-live]) { animation: chat-enter .32s ease-out backwards; }
.agent-intro-playing > :nth-child(2) { animation-delay: .4s; }
.agent-intro-playing > :nth-child(3) { animation-delay: .7s; }
.agent-intro-playing > :nth-child(4) { animation-delay: 1.1s; }
.agent-intro-playing > :nth-child(5) { animation-delay: 1.65s; }
.agent-intro-playing > :nth-child(6) { animation-delay: 2.2s; }
.agent-intro-playing > :nth-child(7) { animation-delay: 2.45s; }
@keyframes chat-enter { from { opacity: 0; transform: translateY(6px); } }
.motion-paused .agent-thread > *, .motion-paused .agent-answer { animation: none; }

/* Model prices and closing */
.price-sheet { margin-top: clamp(24px, 3vw, 36px); }
.price-sheet table { width: 100%; table-layout: fixed; border-collapse: collapse; font-size: 15px; font-variant-numeric: tabular-nums; }
.price-sheet th, .price-sheet td { text-align: right; border-bottom: 1px solid var(--home-line); padding: 16px 12px; }
.price-sheet thead th { border-top: 1px solid var(--home-line); padding-block: 12px; color: var(--home-muted); font-size: 14px; font-weight: 500; }
.price-sheet th:first-child { width: 48%; padding-inline-start: 0; text-align: left; }
.price-sheet :is(th, td):last-child { padding-inline-end: 0; }
.price-sheet td { overflow-wrap: anywhere; font-weight: 600; }
.price-sheet .price-input { color: var(--home-accent); }
.price-sheet .price-cache { color: var(--home-muted); font-weight: 500; }
.price-model { display: flex; align-items: center; gap: 12px; font-weight: 600; overflow-wrap: anywhere; }
.price-model-icon { display: grid; place-items: center; flex: none; width: 30px; height: 30px; border-radius: 50%; background: var(--home-soft); }
.price-actions { margin-top: 32px; }
.price-actions .hero-btn { border-radius: 11px; padding-inline: 20px; }
.price-note { max-width: 42rem; margin-top: 24px; color: var(--home-muted); font-size: 14px; line-height: 1.65; }
.closing { text-align: center; padding-block: 32px 160px; }
.brand-home .closing h2 { max-width: 896px; margin-inline: auto; font-size: 60px; }
.closing-title > span { display: inline-block; max-width: 100%; }
.brand-home .closing-title > span:first-child { color: inherit; }
.closing .lead { margin-inline: auto; }
.closing .primary { margin-top: 36px; }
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
@keyframes home-enter { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: translateY(0); } }
@keyframes emblem-draw { from { stroke-dashoffset: 470; } to { stroke-dashoffset: 0; } }
@keyframes brand-breathe { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-2px); } }
@keyframes brand-sheen { 0%, 12% { background-position: 150% 0; opacity: 0; } 28% { opacity: 1; } 48%, 100% { background-position: -50% 0; opacity: 0; } }
@keyframes emblem-orbit { to { transform: rotate(360deg); } }
@keyframes emblem-signal { 0%, 70%, 100% { opacity: 0; transform: scale(.65); } 15% { opacity: .65; } 55% { opacity: 0; transform: scale(1.65); } }

@media (prefers-reduced-motion: no-preference) {
  .closing-title-entered > span { animation: closing-title-enter .7s cubic-bezier(.2, .75, .3, 1) backwards; }
  .closing-title-entered > .closing-title-accent { animation-delay: .16s; }
  @keyframes closing-title-enter {
    from { opacity: .25; transform: translateY(20px); filter: blur(5px); }
    to { opacity: 1; transform: translateY(0); filter: blur(0); }
  }
  @supports (animation-timeline: view()) {
    .brand-home:not(.motion-paused) :is(h2:not(.closing-title), .lead) {
      animation: emerge linear both;
      animation-timeline: view();
      animation-range: entry 12px entry 210px;
    }
    @keyframes emerge { from { opacity: 0; translate: 0 40px; } }
  }
}
.motion-paused *, .motion-paused *::before, .motion-paused *::after { animation-play-state: paused !important; }
.motion-paused .sample-card { transform: none; }
.motion-paused .hero-intro h1 span { animation: none; }
@media (max-width: 1023px) {
  .sample-frame { --tilt: 9deg; perspective: 1500px; }
  .nav-links { gap: 14px; }
  .home-nav { padding-inline: 10px; gap: 14px; }
  .sign-in { margin-inline: 6px; }
  .split { grid-template-columns: minmax(0, 1fr); }
  .split h2 span { display: inline; }
  .model-list ul { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 900px) {
  .mobile-menu { display: flex; }
  .nav-links, .sign-in { display: none; }
  .footer-main { gap: 25px; }
}
@media (max-width: 767px) {
  .home-nav { gap: 6px; }
  .home-nav-console { padding-inline: 10px; }
  .hero-intro h1 span { display: block; }
  .footer-main { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 32px; padding-block: 48px; }
  .footer-brand { grid-column: 1 / -1; }
  .footer-bottom { flex-direction: column; align-items: flex-start; gap: 0; padding-block: 16px; }
}
@media (max-width: 639px) {
  .wrap { padding-inline: 16px; }
  .block { padding-block: 80px; }
  .brand-home h2 { font-size: clamp(24px, 7.65vw, 30px); }
  .brand-home .closing h2 { font-size: 36px; }
  .closing { padding-bottom: 112px; }
  .home-header { padding-inline: 8px; }
  .home-nav { padding-inline: 5px; }
  .home-brand { gap: 6px; font-size: 16px; }
  .home-brand-mark { width: 26px; height: 26px; }
  .hero-emblem { width: 205px; height: 142px; }
  .hero-custom-logo { width: 120px; height: 120px; }
  .home-nav-actions { gap: 0; }
  .home-nav-actions :deep(.relative > button) { padding-inline: 4px; }
  .home-user-initial, .brand-home:not(.compact-home) .home-nav-console { display: none; }
  .hero-intro h1 { font-size: clamp(29px, 9.23vw, 36px); line-height: 1.4; }
  .hero-description { font-size: clamp(15px, 4.4vw, 18px); }
  .hero-actions { flex-direction: column; margin-top: 28px; }
  .hero-actions .hero-btn { width: 100%; }
  .sample-frame { margin-top: 36px; }
  .sample-card pre { font-size: 13px; line-height: 28px; }
  .sample-bar { gap: 2px; padding-inline: 9px; }
  .sample-bar button { font-size: 13px; padding-inline: clamp(4px, 2vw, 10px); }
  .sample-line { padding-inline: 18px; }
  .terminal { padding-block: 96px; }
  .tool-marquee { margin-block: 18px 16px; gap: 8px; }
  .tool-chip { height: 32px; padding-inline: 12px; font-size: 13px; }
  .agent-bar { padding-inline: 14px; gap: 6px; }
  .agent-thread { padding: 16px; }
  .agent-chat { font-size: 14px; }
  .agent-log, .agent-log pre, .agent-diff { font-size: 12px; }
  .price-sheet table, .price-sheet thead th { font-size: 13px; }
  .price-sheet th, .price-sheet td { padding: 13px 4px; }
  .price-sheet th:first-child { width: 46%; }
  .price-model { gap: 6px; }
  .price-model-icon { width: 24px; height: 24px; }
  .price-sheet .price-cache { display: none; }
  .price-actions .hero-btn { padding-inline: 15px; font-size: 14px; }
}
@media (max-width: 369px) {
  .sample-bar .copy-snippet span { position: absolute; clip-path: inset(50%); }
  .sample-bar .copy-snippet { min-width: 30px; }
  .home-icon-link { width: 30px; }
  .home-brand { font-size: 14px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; }
  .home-motion-toggle, .home-brand-symbol::after, .emblem-node-ring, .tool-set[aria-hidden=true] { display: none; }
  .tool-marquee { mask-image: none; }
  .tool-row { overflow-x: auto; }
  .tool-set { padding: 0; min-width: 0; }
  .sample-card { transform: none; }
}

/* Inline subsets of the reference page’s Latin typefaces, scoped to the home view.
Copyright 2024 The Geist Project Authors (https://github.com/vercel/geist-font)
Copyright 2020 The Archivo Project Authors (https://github.com/Omnibus-Type/Archivo)

This Font Software is licensed under the SIL Open Font License, Version 1.1.
This license is copied below, and is also available with a FAQ at:
https://scripts.sil.org/OFL


-----------------------------------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
-----------------------------------------------------------

PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide
development of collaborative font projects, to support the font creation
efforts of academic and linguistic communities, and to provide a free and
open framework in which fonts may be shared and improved in partnership
with others.

The OFL allows the licensed fonts to be used, studied, modified and
redistributed freely as long as they are not sold by themselves. The
fonts, including any derivative works, can be bundled, embedded,
redistributed and/or sold with any software provided that any reserved
names are not used by derivative works. The fonts and derivatives,
however, cannot be released under any other type of license. The
requirement for fonts to remain under this license does not apply
to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright
Holder(s) under this license and clearly marked as such. This may
include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the
copyright statement(s).

"Original Version" refers to the collection of Font Software components as
distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting,
or substituting -- in part or in whole -- any of the components of the
Original Version, by changing formats or by porting the Font Software to a
new environment.

"Author" refers to any designer, engineer, programmer, technical
writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining
a copy of the Font Software, to use, study, copy, merge, embed, modify,
redistribute, and sell modified and unmodified copies of the Font
Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components,
in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled,
redistributed and/or sold with any software, provided that each copy
contains the above copyright notice and this license. These can be
included either as stand-alone text files, human-readable headers or
in the appropriate machine-readable metadata fields within text or
binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font
Name(s) unless explicit written permission is granted by the corresponding
Copyright Holder. This restriction only applies to the primary font name as
presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font
Software shall not be used to promote, endorse or advertise any
Modified Version, except to acknowledge the contribution(s) of the
Copyright Holder(s) and the Author(s) or with their explicit written
permission.

5) The Font Software, modified or unmodified, in part or in whole,
must be distributed entirely under this license, and must not be
distributed under any other license. The requirement for fonts to
remain under this license does not apply to any document created
using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are
not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE
COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.
*/
@font-face { font-family: "Rain Archivo"; font-weight: 600; font-display: swap; src: url(data:font/woff2;base64,d09GMgABAAAAAB1IAA8AAAAARdgAABzpAAIAQgAAAAAAAAAAAAAAAAAAAAAAAAAAGigbnx4chRoGYD9TVEFUPgCBLhEICtcMw0gBNgIkA4N8C4IAAAQgBYN8ByAbDTqzERFsHACIOBuS/R+SG2NgjSh9ILUgw8Vs0ywCl3ljLIs6MAVW04R1lrJrXRyKiv1Y1Dp+mOkLP6k2Vr47QpJZeJ63q/7cV9XiSNVDaDmQs/0yop9BoVPGMs/3HeLfebOYRINSuiXHSyniMY5osH7wzzs8v82eioJ8WiRFSokWAwVRkGobMONuOp0VC2PT7Wrl3Vzp2sk2F1WurqIQnSvMTQ/urquMi/+l096X5GTmP2nc5dpriwXL6yCXB7RqpTZA1B1RxSNzC7meyvpVFHzgmAoPBzLDaeqAqzE7H7moLID/e/fTi82tbggg22GGz6NzSCWCD1c2y3TmdUQy6o1aM8XWla1/E1fuDOOZ3hvvzu7trX51pNWDwCA9Svd0x7+i0wNAZODQkQ9MhLmDhCB05CB05RxzGBJFjjOHoWM7TrzYlhdpi3jwYBkUvvvzp8qwyMShWTpb5xIFZPkhFHiazPSrfxoQ4AQAik6UEGUqKRs2iFOnhAC7RPnUylrnIO7rg+1V3HTA/y8C5OpkcxUrECB0ipViLzcinQ68uo26aN6mfafudbUb3e5eT3vV2z5CeAkzByevYBECUmTLVarRtBnrlIn5bVoCsT6HFCNerXLzkxUNQqMU9UFB9XPU/wzPW86x0kwIXrYZZkEYVTCPVHzCfm/qRD39yBt3fEm27aaAjk3YjK3Yhh3YiV3Yjb3YT/B2vusIqIVaOpzvi7tSpTgeWhN9XoMaO9GgH7l4mH0T0hZ0/g3V/N05eJ70Tl+dhnY+daoC91qn+Idzva2Yz5i+CEgjFh27j99Jis9fdUwbSQ+z7AviYKV085MeMo6OKxwCysr31fELKJCOGz+QgyqrB0GNIZS2JnW2dJv4g6rcNtAipVV887w5vZiYOQqH4LkBQV5AI7oDPsnoZ7OSLNLdIIOiCRhF+iuLUxzWlHpg4HpFQPvOzxkcvMpAAneT8GbRcx6wNiofuCSx/SJmiSFSSiftraj+vBj4P8ImqcHAzZcMug46NwFmEAGbTxEz7WrHEUxjbpq79AB9g7AoFas+6M+YCmAzq21ObaapMuKIbLnlaKShUZSy7YGmWx0zWBalZ8ZQMSRzy3pjmY9LdQGT6bnSIxd5d3VaA+ir9gnKscum2a4JUrAe80bJjvtV0Te+Rj+d7AUSTXEmw7us19c0rdVL+8pzh/bl0LSC1REtsUIkbZZ0nsVHO0qoKPFC8kL9J7PGnWj35ehe8wXzXnxrvqq8vhgGaL56u4hFgSi5dq4wM96zYN64Z+gxSnXA5/NvAbds8jXQ19htp5j15fiOxan6u1LJfk1vFQQZXoaszo6+jJxAd1T/XBUXYQEOThYekWxixAhhCAiVIkW4DJkiZMsVJV+xWKVKJajSLNGyZdlWrckhxBolkhXoojgAQBgvAAgBPk5+GheXZDYeAALAJDzNjbALEYK4BXNzzlPCGnYg+LdIKEOSRLFiJIgXLc5xYgsICAxP0IHSodkRmIpvlNb2MguJHIL8JlbZHQs3Hyu3ttiiSa56cOE25EklD1bdnflDxQ2Lx4STVkCYKLE8HFGkZANrugvC2IEhlme3m/XZP+Z2v+B776XW9+sM8Xu5HYZi/P9iBkLRmFlq+Zbp6Xc20721Hh2trJN/vGRthfLTtokpaq8X5iZov16bWqb3494M3+6sbHL+cXdzlUmggAaE7STYOTj9wpPaLDazzRrv5ZPoyVY9n+7yXZ9JFN/yU1BiqwRGbdfbzLCCXTRNvVKuDYI17Ne2a1wRlhFRUBJVeoWHUeEU0NOOrayefEysmAWjPk6AftpSgEmxas640zvOXROxOqsSoehuqVT2Zu88ybhOK8F3YuzqDFqPH2JuverK9XO83HS7mzpbi14AFs+jv8/4wDRrphbTW2fiFCxavFRlNAGJyqmQqpTiFd6eqFJNVTlVAJbpcVs26DmfP5ihPnItuJ6eo3zJtxvJFvbhTs9udxvvYTjt1QmCvlP3AgGoJfUiMGiEsNJAMAGZ1Nvx9rwI7J3NbwvIxfPEskRSFI2iKkoRVqIkwIjUrrvX7+cV/C9QjjK1xl224NDpfAFDrnJ1zpmw6Gi+gAv/R/F/4Fkg/CAblAKoBusuWzVlw75Da2bNmbTpgmXnTbvokh1btk04sGjGkj0rjs07smCXkPniAXAG4D/wBtwL4PsEAF4AoGiEIn9yVXKu9AGyVpHUJCBTNWUuCljm6lbNUtV8WYKm7LGR7KGLQKCJSCQHwqCQYhSMiIoSUHEkNDKWhEXqEUScCINECpUYUkxi14qBpKRh0TRYIePiAjIajnBBQq9EA4WKE2DikWKJJJCukALrnUjASFRxfC4OH4dCpbE4DIafRmUrx6UUE6R+GAx9HAmTwQhxN47ghEIEAuWoZgjMcBOAw+PgFzK2jfVjNLDISBj0DjVDjchCVH4RVLhxa3OzSMjNh+aIUCR64ulTMHzobgo4dm++iidPkFXQxIWw5fOnkcgw5zwTMoOkKgOj9U8A448tY7RqBVo/agTEHTkF/yHCNwwErkbuVvxzIpHqlxWostVGjuJNYmYyWkMBEYlhJomeJ/2UiKgUibp3oH0wKVJmmuaJqpkeESHikZKYU1ImsXk305yY1K4BdNN3UW46hhpuc6a6UHy8ZdX/m+gK/VHd0e4W+1WrmwwPYK0nVxVFBbdI0kGrqauyUlcJ0E4i8JPkA28rZRX7OWeB/8mNOdJQfaF2Dotu5U6vXgmZnSKe7RIVLW0d4A2k+a2KKwDEgr8MRLZ/VcrTQnyo+WNH3ECpyuQoOcSEr0CbCSWtXNrIRwswAlRZdgskcyxXCU0N1yldXeAMhy4LXitkrJlHVTjKPVLWvKXfFfylvMPpKVr6kY44NUW6qygZQglluiv/RAEiCKMSmTBERG8+9G8V3RNnEw+3b9Rmg0Mgw5WZSVr3coCugYg1Q1SQWOnNq1+1tXqxc4fN5NIRqT9p9wotV/VvkBptMeH1ZqQhm4k9bpbtsfrD62S0sboaYXU/oIx30zlvFtciNCR60A+aOv30OWguIB+rdT5X9KlLIgDId08Ew5FLVQcQc1JUptIaN+HsxlSFIoHAUoFjMxlAaGLfomDoPfVn/qhxqhvZ4UrUYRB6FbYCROGn601AeaRnz1MLxwrzMvlUtPuNCA4+5xqVaFqRyh1+SIbPhl6LGXU+rUNrpa+xyIHFzQ48TamOimaBpjcAOA09A8GkapMGD5sQJNyVfbmar9+Cg4xO9lIEtOvc5OHiGY3jSvRiDgdTZAA9M/Znum8rQz/ER/GlYrtK+YQKGGB7msBoN4eqGAGIScQ2JlcEeSetnlfdpZ4A3PDyEjQ3fPOTGZmwfCW5BZiytScIRTRckjyhlhhL7QiFBZstRBzGd7FzmdeuzjzIMz17l8pmNEW3qfcqbxOFsAMm96K1rcDavNowuCJThm09Vs6/Wt2toD2QUZ2HT54LNtcCWcDvQfm0ab/EcEvqkEkd1KOpZExMe+JcGROfobZoHdRpU2xii4B1CiRZUgczUOTltz48hxn1oOtQV6c025TOassNotM/WXv5f2qZsMTZ1VCZKpgUdrOCrZ7ywOggIpFcfl4FD7nzaS67G2XbMunqmBB6uzB3m4Q9jKqd767EXu1CgdysZ1FgGZRlsko4w4kBgmZSGQkUVKSzr/KpyzpA6M219z8A67d/rWM0oZ4m2YxV9a0wGhNc4uHFzGUWXKZ1onLa+xEOgSubzHV2OCgcX86nVBcmI+/pcixXWFa5lH/AHcRYRHfb20+KCsKKh+pkujPQv4yd6RdVng2okKd13o6ggI2c66TF1/8Ybth+f9Vk3dJVEQdkI624qvwyhDwpAn6581ygjwkXLoEp+2+ANp5qw/XE1w6uUOK+0PvQEpUCXSdEACzyrlF1nZkzU28/7ZFVJvuQwbAUFqbXdLKkwdLHxs0qPuNsTF2ZG4K7w5GqObavgjtYZczdwR0sIJvnDDYSNjgzHVGhf54jE6LzBT4f6bvsGBqVyvK5bKNCl4aKWP7SDqjQNZRU3tLRb8ZjgGi703Y1QDgSvHG+3aZ1NN6akLPWZ1AW0xRDC9TzcNkWL/h0VJ/Tjph5yG8jccqXXxneOJr6UwzRNsLqaP1LGskaFZQmUi1310uJiNqXV5uDmqJJNA12U7HgcPNNGADRQQNFvx3nxPur88cdSp0aG91Q7q3tJzQj5vtU2FLxUgDSRnBCGH5UMXk0alH3uZW0kh9Fgq8mHhSUNhbk5lgZH5NFrCzJMi6Petm+xJxU8DvCrAN4LZNXJP3r/EmzwFK7Hc5zphsgHtLpcD3v5v47l852bV05QEGtsnKfMWJ0GrelyGn35eXotrc3rDOExV9CbFdrdgE/PVZHG9RcNzzXb8kuT9ysowEseO3qvZuHUN5HKsUNmviIFFBd2u/3s29e3SO+w3JIpbvR/64q4y8Uzj8UzV9K6rYpuuv+f1ezMePSswUhvDIMXQZ8oQ9URSKlQyn5XhUNK7rNMSZpVbllIo1s7D/2rCAWn0T7a+hbShiOxG5n/ggWoMED7sLprtC1hTMN23T+gUBI+sDLSsvxy8X+LFa2xF8k12tymfel+/1F/Vt1wBeyd+5xFG9ubyvetMfZuXHNSzIrRU4zS5kyoutLXPYSyA11T1xbuW583bp7E8AX8k5Mb2pd0xoBDkKnz80f7SqfPuYe9ozG12WryvQhxjcOI5qnyqfsiHcomaak4kqROStA5/Hg7/RP9DXjXIx8QQ0B+EIL8Cr4Qm4Sq4jlPQmBdCgwoMxpyI2dIyvLUtL6so8tHC4xLBtM/+4ajHbDB/HUhPVv3WZPdB6o+ejj68decc1aLxxRCM/9FFG3XnV06LCPFWai4xDZv/5eM9Qy3T0VHb9e6UNExAF9vA/4QjtS3F2T8z3wcAzevi+0PS2PEJyDY1BkF7gC9S94K7a2d1RMV47+gSNeR0d7xdbe+tcovbQVDLuCJU8CK71U5baA2l4hZynkNvODBHyhs6bq9LQ6o0lVV5thivq05W0pVswoGmG+DezLu7q8GHjXvLdsa/sy0CtY1tu4oyJx16ZmcLe+gmEbzKZ42bzlrMpIqtLqtQ0HJ1A3l3333vddfwseCump1fS/wVrIOhhbrkwr0EcgwkPhSBhz1I5TUj5ufC8KS+k3EgowQUIBwyjlW5JT5a7ipE6y2dxOyU+SOVPQBxHk8I/FyhzMXwRSrxHfDtOfUqPSl1+9QQLi4mCvnH4lIg7MQ+3TJs9Y5eTCqNfvz8sP+L2jC5OV3rEtJiBlzl99qbflX7QPXv4PumqVzx5uErh/bf5s7aBmWQcjiuZw+Mnlg290AXVNR3zxVAWCxcKawbmr8w+apqTtVXGRjJqlkoYpgKfXhVk+XH8HsenOYpiB3vRB6DvE4e+AJkb62uIJeBT8Wb4heS0GsIyr3m+aGDeOvL92AvRBxeNclzs75ij562+kKUaaUM5HvFHDy/H2yAx1vl+OvpWl0+hVZh4nV/fqwkGboi6QPcQA30B8C3oYKcvMsDQnvILy02lVgMeiH8dH74yAR8p1pn6ev6CLk+3Ieh8fgRPXHM1kC3Iu5sM7HjrxsBaq8+YuCtPdhPXFETtXg5eg9HLhf3CUc+TJDIDzy3UYjqVJndlTVpbZ+5y6Z1A8NCemiOcqJKyPf/mFhRGfXwGKoLIxjaW3tNTSM6Ypy6qnutNEPtUs+5vORNnhOJ2cKmPoHil43f8yp1WiXFdqAw3EQfbn1Jm9ZWWZPc1qM/e/cj4czDwZQTnhmDIhfFDcdl6MYf3yy8eGpKKr5kOgHKqcUNt6ov9VbO0Z15RXrFIbO0v4C/Q/v86h3k7Mhs3KhVaHspl23wWnx/51N1p0AgMapko6S4Qqvs2VmEFY3/mkNoP3eRxvsHNwCmy5xtfHdQmF9tL5+wzh5uO1UoNAa3D0s/NZtR0n8sAG3mdtDVe/SlBrHM8nOBoZh3GYV5j/u3xFxuQ0R0CU8Wf1Z/gtv2OpSPLnFCSF8s/oqGqBz1tQpV7h0XbIgP7JDAzuf1GP5er9Ypnf5J1Npz4dC1K4A7GcRKDz98707vRjZ7DnW4R8hYVrr39cmxr/A4MzI0plOm0CoGvY9vTNq7cfLmrPjT8L2CdrD+MToMeOQF5E+UlTTGJ2ocSDaDlpjuFlFYgkfpNvJp12rZMey3Z9yklUdKyIxGJXnGvLF9YYfr+aB6Hy1Zm2ntJScazWlFcw1ktmeYdikaGT0WT5qQ8V8g/Ol/0h0J2+PYJyIrClgnRryqUS16S2cHSY3PxtQGq7ArJkmFi0Iu2L26d/g6vc/3PNzbFqqUtdmz29TPgfAuUcuc2Ssn7+hFxKm1g8NCchi+cqevxzUgC/29/NifltZo2eE/HpR8y/gRpKryY6BXeFMHj4jvDIcDLkYFILjbHkpy7U55322CN8kfQFG78Sn5ESxFsSxhMjkWE74PjdZ+gYJUWHwed8Zd5dgDezziqVQqNDUIsHMVCGg5mQk4rO7wwwpwZe7e3s/Y71Ik9de2XTLIiCquqqGzwzKtpYNeEmzGBHkCP5ENpiwEfvYUJFH5SHk2rhNZEx3oIP9ryPATevYUK273LPbBTDdZv2eozfHerugmbz/iSEfO/JLPv3O65hZg2fGO7u18Lpu8/Xr70AxHsxd/+6tbU5EnZ57v4/b/turpiP+qgEvHyNk/FpnZV7bGHkM8yhkh9awgl5cOGOm8/cvu/33PhGJ81/r4ADqFpSMLLzbzWlLKET2K4F2nnpliTiLCFwgaVYN8M2w117jTGJlfXVDckzNOrT8QCZuy6WGzn7gVYcdGU2xseKcrOG3AiPPsH8S+xQ59DUzNTNqda60tMze52S7O0pBrN+AzTVFspN+T4CkHep2OJnr/KLx1ysjV5f6z63GPmbezqU0+SgWWPpPdPKFVN+K5spJdOgaOXFJRfLP6qjVgvH9dIjK0GyUM535ui86a/+l5fm4JJHUkWSqXvxjK2RaKTVVjmeXGaoZZjSODZxksBl1Beq3jpPT9/SMQlKoLqx5JygmjBN4JskOVZzsoID07EKWpwMwrN4+o2aRE47jIqeoqQZC4YVxUW9spy8dP7XNjrsO3ueOdpYvEoJxtcvGRxzjxk2kzwHegTlaVXaYIat/vOZhenlWXm2QHN/83pQCVWvTrfWm6bD2F8L+V+b+Lzw20IWM337JIE5+PVkE3Li5FMjTmxfmpxd6zSbm1ZoQA3kaE90eQTDgXrBWldRu8BR1JuqqzZPJ5y38FTvkQIG5RYjlu1pT8mqNNjtDSOqQIfkzEcczuKcVDy9RLnsR2fATo9wg211SX/q6Npg3pbcamtz+lJWt1YFSqHqcYWpWJupc5+okFjlGmPRoKKgcEBhKtLIJbaWEzp3ptZcPKaoXmawJElkFoUhx6KQSbR3vVRrkojFRnFWlkEMBG4t8EGFvan6GtN0wv2ihIzzpCDQc84atELZf4057PWjqmJHW6Lbwx8O1PHXuYvaBLYlkjMfcTkfHpCIz3zI5Tw6ABYhjU3IydNmcXKtwkyNVcjOzdKy86xCtZn3MIWZ+j6P/34qM+UhMDifCzWqdkyPBBMo1U6QRGXnvUlISSPhjrNJd59gcSURiCjeSjs1OSmHxoqnFXtPB4Ws01c84AmUl6uVQUEIn8Km/vUzDvvjHqwyR4bp/hCN/uhkDP4kDoouxjBKzVS5wkB2MumIUxHwZg623EID39ivWaI1rdoa67fBlWCZrY8do5Xuy7Bm2MFbkLdYH1WCJX0dyyph0O0sCnqNLxp/BeO6vGTjD0zRWwkCdYERPIJUTi7fpbPyC5yJKptXqwqSKQzJJQWujCL5i5OgCegdRk4mha7msDU0shQsS2GXZRYW3PE4ZHWmIkl5ChwHBw+hNDulhRMv/ObCCJm9xEyRykyUJWzyyIN/hPGcFjsl1cQ2ksgmNttEJhlZU8wEIpHLZHKJxBTwALJ5slQBioAhOYKRl1HEf7ETMgM6e7qTw/MFvMK3jLTrbDuNksnmOKg0NVi0mGMeOXlkESnyyD607N+Hp8oojkKMd0G/ziNusLjTMv/2PDKoLO60RC5Bz64XdFcBrHtO7AE5R6wrJgfjCrT/DYaU3AIBcNXvOb7nWDkvYOUbYqJwpOFTzs2z3TO4/tPZo7Pgz24GY6Lq/pL1FPT+zv74xMXnhrFwdNR0FB7FHfjYlBAgpqfk438852cLT98Ov3uISN71kcxV7DEhhxttIktHakeayLw0IofykB5ksycluaJ0q4aBC+LPVTUNMAabmlYqrrfKr098mJVNvXlglXCutYpZK5jLIU1W8ZNAgWrHNeYmkMsfbnIj+HZrfknJ5319JV/kByr7szZyt9sd3G0ufgAs/6CgJGgSGlMQrJzUps+PdtMkcG1N9URrXuK/H7upl5RHXLMv9l3+Sw5PdEoeru5oJOIu/jdVNO9WNgFxEzZbjweC99puTNy8JnbtHQ532TFYoQJ/tcfMBFC4bfj7YOud1gBAvbtUtNxpuXmSOxP0CTBTY6sB/kn2+NSmKc74Gr/G5inueK0doKqoJiq3b4PkEMGiIpxR4STI6SwyEclP0BeYOJhsnX2MByuOIjioHgxhL6Y9BTgz+0zyzWIuPmh98Kj10WLr4iLwZLXiWrFv9zEgENU3sT7ppR/9cBjkRaEeDjlyQBtuMuBfWPZhmpHO535691cuz0Cz/NjxodlI48Knb7fMoZlBleTk8m68Sf3IPiR494/5+t/nzXm6XIHAo9Y4Mhm6bFakUd+uLLv4VxGBfhvBEEcKCaJI6/7svFYEefYLzkfMd2Q7xLDSuDf/lzEYwLy2/mnR0pMvdeftern+rLyp6ah4NGhfV2OMr0k26oU2Ale64T8nnCv7XxB/9t8rqWmKHD+nB2WlUsNauYyJQiw0FIGIFLlrOGZrBVthSHtAXUHhXecG3A01Q0fUnavOO+pe6951evZavA/uRHcX33CjPXAqlnrXZqJQdUHoBwYhjQamoPZXFS5/lt6WH4L9qLOp1M7CV+RN9etl3nwVZSuK2mbFJwt1qBOVpLjHTMbzrb1MTySbvcZL0uqcFGn8NWprn89krl2fCrzXt7RtATHu5S8PR4QA6YtVLw/BjgCqct40b2w6ajpq+MRVTAMToOATF2gQhrGV/62j/Qj45t84B/DDuacja5aN1F4CzJQE+28YfnKDqqC0Vn2d5U59XcnZBZPQqqBNgoX+vO+8TnE39VFD+vKg2LZP8mNS2L/iRX51rAbLsO7hNpGbr4V3me4OcI1q1i7jawFXfmV0gq48IzEhdXlM+tQ8LQel1cucSmXLp9RV0uj4+VleZJ5hA+CH8o40OZBRisbvS6r9QqH/6iyl9XNU7mNl15FOETmkIf9xjvi30rzV1xtystZIXlewj8/MYZE5PvGT1rY3CeSczGhazUon3IDzcI6SwliOs3HaLMkQaeapmVUWrUTj7k2v7urXVq2ac6usmhGbfYJLgdR+r1IIVJcEIa1qjNyy2OqQFRvkn9KKotTvwODUhPSm+BxuwalXPzXC1Y8ZBd2huoj6fkORZfHXh4Azc0wAxPH6HK6lkWEDngbbUhie3lJx+2BLTbHPs/XmLU0iC7WFmVG8iQSc1cy2FOzVzyOt3PM46tbPa7Bm3YFNC+bM22bIl/vmMwye8Ey0zqYpvXULdq0x9Nq0ZtGMKdtN9h3bwppNW2oqyLVtW7elXI4ccxbK6I5J2eX7bc2KHD1WrFowaceWLIMOrJuRo2zaacqjA2as7HB9dNm0/uCbs6PvvQmb8mXLlStPhR5durWpkK88Cw+D7he1YM0qo0xPCo8w7KgKC6Zt87bgm7AczCn9g6UYXqWpju1/pEwAAAA=) format("woff2"); }
@font-face { font-family: "Rain Geist"; font-weight: 100 900; font-display: swap; src: url(data:font/woff2;base64,d09GMgABAAAAAEgoABMAAAAAmDwAAEe2AAHmZgAAAAAAAAAAAAAAAAAAAAAAAAAAGoNfG94CHIQcP0hWQVKEYj9NVkFSPAZgP1NUQVQcAIFOL34RCArGNLYkMOYuATYCJAOESAuCJgAEIAWKGgcgG7iNJWybRs1uB/BOr/YYA+6o26GQ9M/WRVEWWd34/8/JyZDBLGCqvgpykZi7EUSwZ2BqrFS9TFuF9wmr9+1ck1T04maxKIXGjMB8Qx46nibh2cF2Ybt6ioYqQZVIhT7Vwb1Yz4k6aKU7JsX4asLxHPgFU+zl+QvOmZjaR5i18HDg+vsuySKx/pIrl5ZsejghH3RrMJVe/tHogQYui47Q5BQ7z38/Bu3c99fFEZUKcS2R8CgaGRJJfbpoN037h3Lzv4nYZIgZIQkSzEqpQGn9qXwzYdXOehK92Wn39t237VNvnf7Ab/P/XBTnwIlTtzl1WIiIiGRf8gL3IlwuKSplog5dl8v8e4t6GXt7ke7lXkTv1f5eFfQ/Jx6hDeER+s0XUxODyUozrafF5JS7/z+n9jeg1GEoUwaIMh+Al7iso8z5q79YIWwxU6I0k5oiKbJsS7L1hGiMoQD+/VD32RuNZJBs/rSb3RBRlcPy0h02jcb+AS4PuDoumUAltxCfloU3KYfnLJTBuYXSIFMD7eaCTC5f1X4BAhAJUdU9juVcrd33Sumk9Gr9a6U63ZNz7rrj2IqtyDLVKIoFJAFw0sI6Ts0Ikp/Dr19OoSxGYMRpmjqN/voPsvSlpC1Jf5S2KZu5edChwNvBfDaygLK0UK4eUotSfgJkbCHeGakySiHmQ1MmRTF5EeOtf5s6ezoHdnRh7phK4g/SfZmxAm6t1wehsrlKWkb4/9qvtP/uWaLeDjpgOUJOxZoB6rzqJfobAFKIQsVGJQ7IAoGMH6NshDf5+6kl9b80b0rpSumAtwJIQ6EZbr0n+Uv6K7vnLHlb8133taanb2Ulr670BlNKR2EwASgQ+oKyB+DBI5DE/39TzfZdKA2lXXvIdfhS9bf7m8FjF13sXbqqZgBy9QcgpQFFHg+gNINNH4oflGgPgwNl5zrE0i6alB9A7vEn5fCVIedcbmm7ipWLyl2fq9pF5ePKp3dRNm4aw7+Yrv97pJQJoRicoMkzwdBXf1evfs3PHoLHScoikxRvMoVk5OE1IiIhiCMemTJT5ia8t7uW+7e1v/dzi4a3fXYzGAwEA/sRCAYCgUAgEAw+SxAUYBujXo+ioWEoGEYSIsSFyFJCDNKi+bYNEAjJwKVgR6M9CQSJCKXI2n/agqCFwtxCEgO8HpigALAA2ALcxEL8HY/JtIcJjADeBpzyZ1CzgqKhonmgrvTGMPM/MdO8bDucD/Hb/8Q0w0IkaJbjZfNgHAWEuLX/6q1y614HXp8TTzrRJji7LcAbuEEANLBI0IHnLrvCBc568rEvAx6C+GQs+RU3FuzoSTXqlJqpzubxSUEFFRWVqgaHxCKr/pGbps6o05Q30dAUFEPx9MVgCxC4gEHBzrOIXMSoYSVOhl/BC/xBgQZOdrGw3tKqLSEDIVSgBm1eQIeRoCVB1gmySIq8dFxatLcmWqdplmxZMT2zRM9qo1UMAQxTZVJ44JCHhOrbluSHofqufGYIqu/vnRiBaoWAGmyX++7Ic2gxoGAmRy+88HQWAdmcYsBI9is2jnqSYYTNaz0LUeuWQkGvUGWppfldGk0lLjaEwwoMUaaDWegOK/VHD0CwcBRFpXo8KoshqD6gHH3jaRBCBwqdxdGDxXq04BZsE3U0IECI6FDEcypXfuncmyIoAnU0IECIaBfNjtNYphgrnwyJ9tULz6PNfo0VzP49XgplAkBdLbslY/JAGE+z5lm6qgBRuoopKkFmyEMw/q18wUqkbz/7amlPaxI26pur4/RqKyc33oBLl7zXUqPbC4yzUHSeOm+e999vdFODXqtR7BefVEqPSweu31ZYzlf++/vUV5/5AdLnBTXLxCu69WNiKVMzjRsv+/Iw2pQ/K+/TEiPcKKfg4tAILMLmfVeTczXtxzeFj5loH+F9Sp+Jrq7LDzBf6oQXpZVL5r7s5ye4haxL22oHCzCgN2h5qBsrXNZt4sRo37MWtku9JnzZ8E3e+yUpeaRHqYf2iFePlxPHmO8944G/FxZ/DaCawjV4uO7k1Tl53fQi/0QVh9Kx7yA+VHqfbv+iV0996LLvOvqEHp5xoMvUxXzG4+Ad9u+d/+PK8HN7i5vr/zm5Tv9W3V0rWzx6YHVFCG6xoS9hkAWPH1bup8daXsHCIpGIQI+rI/cmrKTCXmllftAT/56QK9XXgcvewMf92HB4YC3vbGT0x+krSgcyWM13WHjbj6/7ZeEEiBc3bn1ZwS/NHTuS7P1OFKnG9W/tPOd0bBELkgpR8dEGTmjfWm9+LD4TzgJXfd2pv/OicK6ENWr91vRfr7WXp3ihEEyBY4OROebBQ6Q9CRmO0N/spAygxwXAXVlAUzseD8C5pA8W/Dznve+dmqwX4oWo0xnQUxF61bPifSHHHWHZBBSOdPRW324prEY//L7YIUrbLOlakXXdeitt6hAkR9brodywprjuxmy5VAgOYdYfZGbUwnWgEefcl20TPZAJWpQyPEcywsRpE/WAXUAWocfV/bmM7sTJIypM0WgOE3k8rByvRQrlfkdNSWWChS6RaKsdGsm+jwTs418Hrr8mO+a/UvfAgAUnrZyWghdYVxYJlIjDtrioBcvc0KtgJIsUgLUidOBGwJwD+wNfn7Lenxe6wp94Pm8SrFOqcAhHwsfSpgeP7YKeRhUCS6pfvos6YC4xEFuVV4VwDTsjD1jPkrWwedzK0utt09W9kvat1/oOgPW5HZ1QuzA5kCi/dIkg6/QzBmWcEo7AU5VAoXnEM/wIYYeCNm6spmXsu0p3tfCAjpv12YrEQcbi6mXh+RjO/DYeWvwDpWNUMxXp2uTCwre0OsuDn91ZW9jnx2oc4YOsuh5l8xM7ShtVta83QI+rA3d1RA5DlMge6d7PP3JEdFZSj64eJ3BQjuHOveTcN265Q5oqBD07kspLoqRmaPRBEc4uQSl00WgUt9/8aRaNglZbp6OT7pRHQiEnwKnZircNqrFglRz0UJuRx6BKg8lTDdxufy6FhTkj0B9q9uUgYGXBSCnckJssSo+rA5cu8BKv/uRTz6PHT2PSa4LF5VVIr5qN1MA31XHbUyaRxkBt0onTfXCyl968PD+M7M9vKHEuQeR44k8yLROfH60WYXO2+275Qe7F2/XkPCjZwJLRebqCXXcB0FRxHfqj22SpiCphaGZSHwSMGelc7ba7O4ZCq/Rarvjr8gdDZx4/1gCsEwdIoDrSch0MD+u8N/dYkm2YGr1KlJC5LRk9tnUuuN6NN0lo+kkDG3+KzoLS4RTIjdE9Oz6vo1l7/nDats7j8Ojiwm5m5h+8OjzNKjghOYNOW0g3rRvPALAI3U/1uL3gygoRLQScp3GKoeWfLcmDCgq4r/ALBZrWgxXEQkFagc9IVNRk6kL+ZSvvDt6T6KgKDOhZi1SEg7QZUkH10FUShRytSy0HGOq/zuh3tCrsfFEbG4CPsNgAJPTfDFpUxVqc27lTOXRuEldaX1msH2eMPnx4niVpNKLwoRMbOh90+0cpePEFihujhs7EwipAEGh5AKU9q01K8V3Sq8+G4xHC+L/x6FsgTBJYiKsJj02zfkNQI0Y4jMlzWmght+VW8FhnHdxG2xAQmB8pEiEpwIhjwOE4AgMNjhBTQFVANh2CCEQmOoACTIcg4YCCAyagI5EAQgGmQLBYmmK2GjQUS6067QS4mvG14qhF1A4Tj6oWHD8fWI6tBViCMIcWsHlw2XCohmoaQ+BVbMAiDhDdVMCG6kDZDIZCM/wyVdDsBEwzTenoNoB3d4gYHEElNZXD41kcLdrwcTTFh7tVIy4AjdHctEZtJO58lgbNIFJhprWAmw2yh+3ADZ82w2RU0TRoXIFngF0HbLc4Hdb6AAOenVxtZTukErDN7qQgshfGYiDdB8IU58sUTXLyYsarAU+zAijvgzIeGGRIe2I4kLIZwLV+jSIHIMhi8xBIWyLO3MHNuisaCwkcuwW4x3xA43YU3RcTLDHbjBOhim7TGjVlYjwaRESFewbrKh+qQl8meJA6SSJs5WFt8hTX2EAA17gvbRsDDnKvbvOh2QigMqm0D0w3pUUYikEAbmW3SpUzYG7CHpRHDeDh4BNBPMOYpaGEWJr54/8t6MJzsN21/bQ2SZGhaWpxEYZh4ssm6STKYmh4BnZmBX4NHr5c2QAPWDOC346tvRJ7Fj8JQ9y0Cm52reODBD7wQQUdjNZ/u9F+il1byyMBUMQvsR1az9s89lXkKj9w//QXdkCy8gBH/jqs06vOrfmcMHmJXEvGexWpJLO2tkxyaXoVyTm49qp5EK77r2XX0WNFyRvWc5w37CgH9ttafpu7hIi+O3Dwk1MMRIddeMg9SQiWnOAiy79Sk+fOqWX56LJJ9Um30dRuSG4DNHr5ZIhgD9bP154Hqea5VmUe07YhzcZ23vzRAMp5YZt3vlppdqC7p/2iEyC58a8BjUL5cTmwD1HSQIKAqgbrWlc7MZJM5WXy98u87svXP9Bbwat+xRjRlWL5CR5wZ+V/ENX1fPXJx73sCR4aYQqrzYZvBwyEQSksyqlgVuHlf6FKRxdGjo6u48oZ3UwmxzTuGCYcy6QrNeWmm356gbsNQNxrCG1oFedwZea7Qo9aCQ9mUHTjNDh9DJRRSQUzKKGAcpjZrHC/uUIPGH08TGcajKlST3HpTFDxnvtPAy+o0NrlA/IIj2LJ8KBhN5i4Vtf7UORGLlXxYZkI7Odue4CIbftwBLEpAeSSptbTAhjmZrehnYa30hPwrhz3sfPQ915rqyfZ7yfNHTdH+y43k21+d/GMfMM5BHejLC2zbiQKfdttuTHg3j4ymgPBnfneFEjuH+jrBd39o6lhsDy4IJcHJxAAQQBYimCsCezxOI5GYwwuriM3m/IhmkOKgW9PqprEDZF3H2ha1wppii6wX5q0XpPFIHf032UPwzwaWik78guB50MJBTAKxEQwGrwOcy2lJS/85hkE8GoAt1tk9gDs1z2vkCBLwq8AS6BR+bVLjSYZZCG4Q0ktNDX6HkW1TMbs2iKrAJvqQ+ueVwjS1OJYTZ6dt8ZWoQV5K9GK7qcCYouTyTlsAsg2xmm/j6I1yf9tmZxNbjCWZXebchGf2Q/E67/T7awf7P1O+zdttDa/v/VMaix9f2aGMIll6nnq7Z0mfYw+RS/Tz2SByTCnmE8xV+dahRH2ZXY7l+C+Ury/hEpHhMrqfuGY8FMkojm0H72LnpIteVl+VH5BXVafVZ9TX1TH1T3qPdqEvr6xR3/HSJmftjTrcevrdtN52l12X/Os/5dceO3/1PXqS+/85PnZ+XPgF+xXxsLFS88uvfs78Zdq9fnVF9ZOrD239p1/1RgS3gcmDAT4777YCZgGg8MAH7zswbfc9LlbvrTzW5v/dxEE0ACF+Ong52C2PWLoREVqLbjE5mIqkGrWro5IvQ5lzHz4ZDg2mEfDRcJGwh0AGwmVQJCcVno8TYRUJCRqYOYwKCIrZnBaY521VkOxhQRZOXSqRQkwqkbyM/HSscPprFdrqEyHRS6LWfY1DJoZBDfYaLpdFJQgmhIqWIrRRV6XsN5MFlHTtHh0aIVCwPXEODPdwhDvd/+avQJse/juvontbyNMmhQxkVnRvg0MGgZk2bILHahHKgwcx26dG0liYNROozY2B3zLlZeiHnhM/dw97fsLX4EBeyI7CdhU42rKyRjDR1b4guOoh+7qn0DwLYC2LUp0V+g/9ZumTAGoQs0kqseAQUut9NYcrWFP7zCHiIZZTK9BQ5Z5a45Ke/IIoDegZ77hm0eL9/5v5gnhAJuAPbWxA9p/7HbDlhu1wXbrrLDQIiM2GpDXb8zbXzZpsy1y1lpqvmW2WWC3xdZbYisEMAYNRjMd9LkV0kN59Cc530uSCUXryhMzG/ikd3Kq2rJiZmqqbednemrD3+yaGTZIzNTs1M/1Ru/cNLa1OW5+ODpfj4UQWD8VgMcBWQC8CoY+DUY+BzIAgL8BKERWnuWyCT8b5TRiaz9DT2dmuSLmJXZUJUS8e30C3tHZrUXbMzNdArwXoIwHMq8SOzUQI+AsQfcfSsl8aD2WOc4/+aFIRiIVxESgJCFO102uxmqLEuJgGqmCR9liEBmPmCRKVt6SkCG0PamESL3uJUNJ4OMlnggDMeIh5EtOhPheTsIgvyJ9JxKxqkiaJmmSZJ7wSIU01vB8KsWyFEVM6DMzXYUC7dheq9RYNsqiBOiPkm4alrNUXdYEpixhEcKDP4weltOzi7mxCFIrjZsrR9G/PP5/K2fJXQ/jKPhDHv5tcj5o4nU2yjIbSxKUQBfxqlEZWl5WX/0L/jcxkCRSt/wYu3p7Zh0zY82c/EAtrLifIhXqNUWY0bDNQvWsqdXUgJy6D1fypeVv3FNS0LLYbBw206Z4AiaMOWprTBXeifBodNkoM6UjtLpng97lbzLBqmK8kmLa730lEtRzstnT09igugcXqzYL8VjveY2I9yvy5oKIB3oKw4zGG0mAn5NVFoIRAE7dG4LCjAtn6zSw7Aw09efHCgwp84G5vKY5ZvDPjyjNWUnQPwPBSc+L+tAI0qOfdRSH+QH/psM+YZgtm5HuFZ85mpnMm4fgz21lF8kYV8Pt0YOG3iThdRvIUxSBMVe2Bk90XuLpdiLMWN3Y4q8O31cVkIQptzH4SjE6g1yhGTnkHOb1BnRUEvS8mR3633laLDQGdCCYIyO6ecefvgCBdKy4uoeqYmR8EFhSOSMX8rpMO4Y/upJuMXl1xcmL0KvSobdtX01tn6sdf8yaXfhPFt+8El/JIsKFZZ0zd98Gszr8F3sOLTTXTo6R+f+QGR++tzLEzIUTebS/FbLSMjW80bhPfGe4RbRPpxvjCXDAkXnkEetTO8MBb348+MfI4+BBcpPPvJBFlgtdcT2xyvK+wDxHUKJwBWuw1BIhaT3MoWWj2rFWyuhRd+9QJ/XLL5GWzwffOpDqqbWZ8klxMW/0hJ5/6e7VNu/TKoZyNshB1LLqO0D4tTwBCq1zKhmk94/MoKzUMyIYkJyRCY9x8hs+kq/YwYglKAmvOHo3edrqMtf24Fcw3Icr90P85Q5TNl5P6cZmfu5zU1/L2ZolEA44+oer+jrf/Lr3Tlgn3tVPdMGMXBsch9UHPf3WQwngPMu1yQK+nNcdcHVVrk3Wi9gQbsHdj464bpskJI4h2fLptbgojPCvj7vP63eriWygWGc/3ft7P0dUZww4iE1uM6OOw6ltUar7lMgT2i3JKvsNdV/4YtvTS68+ICqeaN9MMSVkt/QBtiajNsAgb8aj00aqtiPneusRrTrQbDqakzLX7Wtjq46Vob6okYEkeAy8Dq3Z+sPnLJFRXGtsu9dwfx3YQyT6U39MH+sPKfBqoD6k++pYW9NnMnuLC0Y/q0uWgokQwZCyEBl6gP4hxHnO15KhPrQGX7hUPwwfijat1zk/jjzggFyI4Sy/zV2x/pIhGMGLjuUsVPnEVASWfqntY3el9tJLgu7dixFEkslvIvJ0+0UhqKsh/3Ab49V9ntCI90qpmM9KoDWHNwH81A7AvRB3cx5aV/5mae5h5D5koYcJqN59SUwmU+gLKhlzCUYhrazFq+cEV5djSpDmrwSZ0rp61vQsQSpKvb3S15dF9w1twawl7Vxt3YVu5J4RsHdXU5vooR2MrT+FucXAq5uRP/l7j1Nb/xeS3jf72CDQRy9xkzcTuPJ+zmvkrEdgR5Bx6nrRFrdTTkPhUj0Z55nJcRtyTmWO7Q7cp2uYFCpgVPUwFui7VpPeqL0aotnjtsndSDUqRSVSySn12NWj2a6btBdvdRzYSebpzlvV2a/HFzcMQox5dTTbi3rqqHlL2lrK6YohNlSH2Fm3EKXdQnRTtMv+GydOImH/yH8qp+Z5l7q2KA7xqZ9XroilhC02F1dKj/X34L0reieeDky5cK1KhRtcU+RxPKCRq3yKzuMwxOreGSbOjo8T53ZGutdsXzNrNEovdfeGItasVb06GlWvyqLWrkxPiT9KL/G4x5ebID71/pk7Hrj5plvvP7k1sHHFio2btrRRF1c2eITs/yLuj381Rl77Rdt7s/3mNf41NydggJXe3o2dGxpyn9/Rkw5O6K0DJeYIvcQaoWKdaUK41tvZsTrjJowxlbh72gv+2j4T/fTDj6JYgg/xKSpy58N3RqiArkbXdd8p4LAsGYNqFJwhOnQ6Qmars4u6cjzVqVyYNpK36TX05GZJebsH/uiMpb+/2Tl+844JWos/7fukb/E+5z7XPH5KuD7C0sToGDW1OpxKwxgrsyvsPTs+7j23K5LJjlGIoz5bujIBrB9VropGlav7rZjLI49dr3JviE/9t6g4P2PVJkelxI2V/Tf6fChq9h09b4Qmq8a95O+m7I6k+3xfP3Z+Zyrbn0dzne9P2k6bxaGRmZtnVz6dXR13p4pEy/2EZE0WT2kGDwlh/3KyXohPzXAPSTU9FpEAs7V1hs2Ylm6ueDk087J2wHCFnX/C7DbrDV4Ldj8QLP8SvX2Y7ojQ0x0uX7NaYptr5jR8SvHJys7KHjHfIdepogMSFz6qMWemmSL0KN/iapZbvAZpw1WiHisPz+rXCQipwRgdFcE3+Q/IMvKDPIRZ/sVG08LOK1TXTnSFqIc8NC1cVJ4FTyfe63u3LxEy+OTBeGo3sYtItnX3mA1vbd77AOvr1Je92Qfm3Tcv/WX31Uz2wQZVwS+Nf57OPurW2bC8EWrDy+aOkq90v9AbSfiQ6e9xW62El2JdakQNZqPy2sPholIsH49mh/KZ98qvsGZhojIGZ0rE291LEWyOS47xWuwC7s11kc0NzU6wMJVB0SCN8EyR/4oCMqU9gyqXBYM5sh8MRqDegVjc228W24SckEHHCVs7gM3EhlHtcpLULhu2YvoEX9s5GaKvd6kUrs7+eBztGlPt1qVrUkslOoDJtKVR+bJg0KIwok0eEoT/Jac8NCIaEXGJDlNHQ1hnaAiZhB12/0t+Mf8AsJnuYVSznCQ1ywatLtuAiX+HkblrCklf0CaziC5HiirtE9EfrM10j8eh1eMYrLdoUaeTxPC6T9i6o5exBgyqTqpjzXrbrSH6Pc/pnR61hmoNiGVov1kz7vao81mzRRWW1pC+HwzKcJ8Qm2HtTEBnEQe38oV2T8LvxxPgmyJbdx/9zVbNV+MSXlQbJPVehUtl8noxHfjKyXIo3I+1Vf/ewCF59necjrfzClI79vLH74iyt/zWl5uEB4Q3yJJkrAzKhFj/4/DSNty99Yq5kWej3Az02orb0AaB2itsiZiCJOpUOpXNqXkWkZ7UO8SEtjnFRjv0DI6Nh47X2ue16nE5N6oKXq0Wz7aU8/S4B+uyma5cXCgYBeFyDaMiSGqXF07C5RvJN/1w3EDsv4Aj8+/VxHV6Iu0VrbgU5Si4iFZ7DbLm4eL979iIvq4uvGxCSxsnZDY3hdA2oO0nix9eg1x/k9benCGu49+LzMe/ebHjGZqifRRmha5uA3zlWMGG/HTUYlDJfFKe54LABGVMV7J98ZQJ0Vd9bVecapnVNhFxzQi01vAd/dEee1jU7sVC9KqjGoE61lhtsr7lLQm18PmuMR+UO61mexFZyPmrwYMJL2MdGPzDJBKDiSBp8CqcaqPD59CR5b51UyxTxA5vPTYzfvjSUcc9gwdPR7Ps4oqL0VO2/GJ8zAYX7Nl8Y6DjCdYDSHLy8sbL6fsKHp2R3P3Gnjcgux/T155INsx7fFr8fxcP3B38Jnn1fjlISXzchp2ceYQwwFjUioj1bD5vPbciSoVyFGlcny15KhBP7dsSF6wmLQa9RSGNbyn+32rwUOk+TNfymZFvnQKdW7h4YW5AOf3SnZzmX3+suCkvwxGhM/s2LRt39UkVcb2iCSdRF7dbkuzjbSFBwFq4aqQwFKbTTWElKvRW/S5ydJm9KlJl9Iv1SrvKYbfLRyL06cSS5KCzT6gMai1+n6+0nJqe6cOtlu4FYth0ZABPfhB/O0yGj1DfIyQoWe5hsSGCRejLKB3qDpFuCdfpapGJiVZ6XLhjB2mso/+nTmsl1zFk0I44HMaR+XpoZ/nGnJrtmXDtYdPEoIXo7otXYpFpF09qw+n9tIMVp4d9HKl9QKsZduHGsTGdI2APhwlxswPltovc3DaHWMx1O/hw14j23bEX8egR8nc8nMlPyV9dDO0sz8IOS5fNG0u7Z1Y8hnksKlUoI7HZshJlSGVxeV6u8MyMpr02S9eCDk+AiJtQgx+LhAOYAY2b8LjFoVJLbVoratdK1Q4VMFnhEarCHC26+zdZJLEDjqNVlj6nzTag141iuHFsVOeIjHXK96QjNQeMI/16o13sauY7pGKux9EmEdv4zW6xhOtEW+DipBmPhfXstFWn0t1w+xvBL9gtfzXvfqte47XYzH7HOy1HmzmLeFUN5qrCo3DxRdv8mW+e9p1YeFJjDw4lEuSgw9HGgRuyawXtDrtV6GzT/0g2h0nshU93ffcJjFv+7QZJleAFnng9tFj4L+69X8f3H6qo1lZxJOj1sN1q0qB6iUhx34aPLlQ+poETGtmlk+zrc9p5zT218/xtc9Vza+fOnfNBfV1JxU8xs1Zj/LOjsfmPGmmD0meAhy3Re6T3/2L4UaFRRG/fO7ITbtGo7TLT9RCX3bShuZ7ZVMu5U1/z8ZuaE4zUw7kqg9atMnpscL/GRAS/l/r8xZx8q+4HM0csnlZ4M0TM+ur5kkHioqZQ0KscYC+0wW0aO6aRNx3U3/grp8Mk1xt+6eD8eqPwXJPctVZWc7fNm7eR23xgVjrGuTjvas3sr+d+X8+uuQp6Lb7lDsDjLIVSLh+VK9IT4DcJOlawswzPnKiehOfb9NLfLJyGg2C+WyA82nFUGjxS2hvB/0JjUS89w/uS+pJXmBk6jaEXyN/Kb55xCkhj3/q32TIrqsdw9zRHhE43GzNDapc5KVXGdPxbx29e8qw880zP0r4VYktmsWnxZLHYPGgZFKPXCLUtA3B13dPOrdQ+xbRdPDL5VGOf9/5+aMmVj8d9YweO52q2D9r+ItxEc+Bv/Dcc0tCLv3GF9+cmX/7gw8mX3CvfenPI+KZhCCI5t+GQDr251O6K34cfgD5PRLs9gbblHzUEGj5a3hbw7L0IFY7TLK3yuNvsfxf5xhR0x2WycAQHe/4gCcTcKlNNwW+Qd81+Lef9IGi4yhfpM2I4uHPX4tfsJ14+AaW5K9qOA0yXKi76wvTpcfr0sO+8AN0l1qh9k98cPmsbVSjkilG5XOfj0XBao9P7Mi9Bce7Cngbdw4w5Mf5Jgro+prPsb0T7/6i7WXjiGuCwCK3MVRrGT5HUyflZ4/mFS09akvPPh2I35HwdSwJWpfBs+2cPic21TVpfe2unApXlEiaTHBPuP1wUd7FeoTvKZy+qkqqHEl22NRstSf8mZW9Wtj3UZV27Dk0o+ivvemin5GO2p7Wpv57ffqXOI5SJbFDAyi5IxoRz7TqzNfczvc4bpzrlLg4X7VCjUUJ28oo4G5jG5Iw+QWYznufT9XpCis5Bbv+AbLd1SCxa1fzQ29q5nAUc3kVu5YEtEMvFfXGojSzFlta6fAt1tkG6LURPCR04RyW2VomaGl4JtvoriMpuEc8u0yjDWbHTk1OZUqvCdFer2cmRmd16Sf27eJ1zJjUrq2nDJTpDOCeCH5Uf4h/OupxtHFomR0ayTUNRmZyFlkH8Bfz5Fy2oI7ffyaCffPr5Qfi+boiYuvmlQPe3TTe9psrSmdX3ygm/I6Phvrh796mK6nOyGxa0rFzUMGjC3/N5yUjwdA6lokGKiqDWYIQKBqOovnWrQrG1lXd0eI+PPnw3cf5R+T74Rp5Nyu/o3uffB23pZDgJGx7/TlclzKsAuMABgCLY2YjvbKlIUF9Mg3okTLfG72oBDpIizN6JbCiAb0UWIU7FSDvsiAH8+3Boijd1NSWaupt6mnqV1COWaq0ucrkJiiBuoosE3fTQS5JHBCnBDYH+NTR4CVG2aNF6Re5Zg6/1ZwAmgd9bz9WIAHvAKeCVugxKj30Q9z0HHajzNTU71IJ7oeSfqB14vZabs1WlhNez/gDIhriCMjFENmVdzGxLm9nqOJYpCdswlvBWF/fUFZVBOcR2FxpZVIEwYaAVXneY1WJNjNq2pKoAGyY7DnyZhu3rcy8vKMoLRZ+JOA6y7ddm2PVfEuYYc48P/BYnYzmUC3kztSGVvPx1oJ5rJ1u+fdD2uBuQBHk++RC5ijyif2+Opt5E3WMSNk1PBv1MhjmHuZYhmSSzKfxxuCd2kn2cPRG5xhQ3wr3a3+YVeB0cgbvtP+xLA9pALctkx/l7+YX8k0PH0XXoWEpyJ0S+lRn5MeEI4RThAuEaoVPoEgaFhcKVkfyIMhLkewVYGBePFE8VLxS/lH8nr491FbeV/aHYMT5aumvmj0t/fH3CVvqVPeW3lD9f/uPq69XOyVl1c8VTFd+pv1b/sP5TvXMyP1mfsrT7K/87tTNlT4+MZfTJWTfNem7W73v3zf5mxpn9xpyn5vyq/5P+/Kw4d9RqW38d7J7LzVlztRfhscAlBQgWYHAAINHZvz/SFTz/4F6vBJuG5og4OHV7Gk+kfO3Af+zNfd3FMnCXQ/3Tm9B9fLEz3rrCFmyxphOyIXKpx1AkxQRL11N69zR6hahFm8AAoLU2RRsNmBKL1Cp3CbaMNfpG+DTWVLvT62ju0FBvzOn2YGYlhduxz9L0SV0ru8tOu6cxtgJcq7WqlbCWJIMU9azySkSrSbVoRqzpOzemuWIY42ZyL5KUsvR6h4TS/Nz6WUom8SJFT07Zs4JogOxIHTdVryElLcKFRYJTu3phI5NHRBKLV66fHem8Q/oT+d2DGsUv0C8mNp96ouSDhiVatZP1k117bCGxLuVRGeYv2HJBR8xFqMYJCSSsmhDXkVGsYCHQYpoIFhgOR7vomDA1H1Rngws5FIe/nf/qiv7cW4Czrm8w0Ygtr0/7CZHER8IAYSgY2Ui1A9ElPvfw3FY8qC+vaI3/Mv9xxitvxZ3hkrsBMk029GAhFZiuFZAmPLepgjP3Bw9+O6uj06f523czSy2oqq394+3/w9Fjvix8xIg92Glm9xoalRyw9LbGltDi5ELUZZMqc7ZT1SLly9HBuy9GjDIDx4gWEbCB3WXaMKg0UGouODFIeOyUp+xDYpzPnpDp35qdM1AsBxanwv5x2+uf1abbNw6Kjal9ajm5PTc3bau45uHGdDCmUJp8tIuCw/LOOsqLEchnbtm0dUkQxsdfYacSJAlAHHEqSwspf2N4+IVsTjf8OAoUNEwdC8OZH5mAtbKOVlZaj9y4b/7JpJ+epAWll0X+mFA44y6xQS0K4MA1jOtTQDhkXKQgmU5RkUa2qN0qDCatBGAmmuNlC2QSJQnqrSV0FQinOKnV0xsaQu9/IIv2kMu2z8wbFkucnU6Glfu/BFnKNAgPRBGtpNbRIoWO7YbtQNXgFwIlnbi2ljJaV6/7JfVlnRZ0XqPrKVj404vuIENGVFsJteoi1d7aWotYeszGBBB/H0c3bHFErBmkzwDyn+CoOWF29s0FkdyP/xU3s1ZyMhwn/2T/h1/96o/nTk+SMdvM2dVeB6lAm03FBTpMcrfz56r8FXs2lYKSBjuKuDqujs5du2fuiYc/qpTg49kqPphKBlozxWsgKilIeG0FKYodqcJRpI3om02qWR1UQtdhQd1QVgjBW618AOLMNU4Xc7wsYrQxwv3dSMOY+Bc1Io41f3jComH2k4//aFD/co6Q6gCtwegG4+T6VzOcUApK0OhtZ626MJxgIQyoP0e5U7PbgvCSEyMBq0d2ubRRL5s8NGCiHFN3h4WfftITe1cA56bpSTyVJICZd1iXklmOq+nqlZg3zhPhKQNSek0BsYJUirBfNmaxoS2a56Ps++awDqg8FZitoxC4yLa6AZe+YnirlS3Fs0XKgYXTB2fVAUd7CXzebDqb9h02NgXJfmF4nLV7Q3XyelWtEruEFKV/f//BwdUhOWhbyoSNIbwJtidoGmwsA92wxW6R998TqgEn6usseVKH2fO2+IJJTPRPIaRpaBJ8/mGigARucsbYsFIKNViaJxtPBifJmgZFqZSea2WC2wTgUKfKE22akp84O9jBMY0qhqdQs/4tilbLtyv845uMr9m7AvjWMNaohmJvOHQDK1vOUQpgb4d0qPmtX+B23O4YuPVUmWfup5VAlBKmxCSaG3QwVvG+cJR9RwIBjmys7WxetQ0cugUu6SBV2wcHE7qanAdUPmHpopln1U7c0vmRNPN0WBUOju2WQyFrS2dF1YhzSd8047slU6yh0y4VOYhTaG/v9H1zpjlRmExJiZma+qYw3iYB0zYdms1vG5oRr05qdG+J2KZKVhBfsWO/qbAPrvCkrzt1pnqJeNQQaYaAP80DGK0EN0YmcH+1hpugaemevKOboN2PPx4AyAaFbabrRilxWjhWCugetVfz7kEyreoGKRemspaagK+XBjJVaWa2jVZW2tjNxx8vWC87kgdhj8e8kT6USBqGaJTcGVYOJUHdK4ZVolS+Roa9/l4YWN8vXX1QzuBtmRXk9sD8xF3ktof950Bo6adX99MWH0rG5Oss7Kul/LseqmjdBhNMrSOSz7eb2zPco+D9BFNTgbsbp5xnwzN7m1DjgQXPg4QTayY2Vt9tY1nATtj4LJeml4GJzdLi1uA35V2ytulPg/zPnc9RFHBazFdtEMg3dJz/WjYLcT2acLNolgJvKocwISAWH49v3NXN3o3HYVhOln/m28dgK92zr1D3T/xvqF/gbtyTL0t76LRVCdhTXLCeTPVhcdAWFbr1lqMcG7ppqhGDBIlpK1z2FhwIIpJi6fc74WRdnE0orAkMWN5RCuNdZKcI5XMMFi5WD2YtgwkbFL6MII+tNLJlYEeG9sd+/sVMTYTFxuN+v1dZ7k8J+XJr5Lq1ZBA+/+WUww5OZREmeoYbvZcljVqQhzKbXFCrhqD3Ywcqw/o/+CYxQjQ8DwuV6nbDBKZLU5v5VDqNYdnKcJoiCi5Fxe6al9imzKSPMMqO7XF0s0s75FVSnW66kNJh+ky4OIRL6xQ+9Z5ARMzXxz/3uUgw6Ce8koS/apWXrfH8DNW1t4Hx1duV1QGbaEPPZhtaF0WpTtov4spUK7X4YRRjZpIXJow0GYRyS9IOzLLeeopR5EiPJU9pVggXiNYNWPy2q6Sd4WfqEgY42VmpViKJvjXpGDOsPDLD5r508qdfy+F4Ci9zs7oUPpmh1OCgMooJZTqXIjeLHJMSNrbUOlMOQ5tNu0Mjkco1jTLT9Mwuu5Y1j+YoODfOUURid/UdPwFUR+jAJl5c6IN3OlwIzKS6DdDBqQ4+te2Gnvr67cgxzb9ZhLQPjy+Z3VopOTbC2iKpMSKUGfweGVYtZLuXE2m00mcmdoDDSBwmi8lRTY1WGkSw/JhuJfVQqZuJ8LRTWTh11lpGm1BulDp+Vdf1lRTVYhSlcOwSlk9T1clHGi1jpQd3UPike1GuOOzfRylvv/ZLOd25HrBx95iNQ79tjz9JdUwWJPCuTXvZuGdwIAQM4b/gkbsBNjPH5cYEUOZRifdKIVhlHBhWRyDwNC7awalikjYoWzi1Wg6l5tK7CAzD0+/PDC2w3eg+Y63Ge7uVgZ1E7Dm0m9RS9dZkPN6bfn18aAFlwbym/235xj34VznzLwHhZtzMLgrqqS5/njGr1DZFg0IgugqnMqvo+iFW9Xzm2JYIC5cpDZFBI7WmYdkx1YmMvs61iRhwZdMaFS9GBApvNjUYmCq0yx1v4otO5PzQn0tY+HwLQsv3jNt1wkbUX2Ijl6QgnbHM3anCTKaWLTZz0wbW8kjPORXG94hiROhcmz23FSEon6oT/iGGx+yeuXLcUUatMVijZidNFuWhiZZhDrtcOtX2bp7XkFGzKU2rxjiZbgTVBuux324xWywODHpf1PPFgylI7lpxGkkKqTIyzAoGz9+cf9NJeTBgbK8UUA6chQPoHDxGjwNNrnFKgaLBMvqhwM3PPQ+gMK2nTeRg/lkng6cQRdyI62XVRF9XIQcQrxd5oWGRSD8aEDIbxtWZgJ16m98y9VHmo8vs/etMMBhXJr593K7xtY4X7xtnjNACy2gvpcHRSm2erJ+zfb1/cCyFbpP8bsgoBfWZ9R9bR9MfhrPupfMKw2zKQqET1+sskeRaejTZpM+l3X1DCzy1oDKR3TFttGlG7MM1VzSP0mepApUVjVKBLuRKhi2y0IQkUm+VpP5uFPWW7isEv4bfj2zdKvBKxVZxlFphkC2iOmCxYEaK3i770XlN7a13MY/HZUd1I0OtTqvZN9ARvSft7olyh45LmD9hmhoGXMvXnJcNTZSWgmeMbIiyxazwYOamZ0/m5Pne9exCXvYDBfRjZA3JkHRRkSXhnZQxV182dHzxCaPP/GTooyPNc7/1vknXGp0yTj5qdI0eB6l3+2Kdj9guKEpF+Mr2/XbhmYJn9GOkM+7V1moPhV6v2RnN80g0CdJbS7ES6BqoF0rHcQNmdvtj+PgxjzFjhI2tIZeYLOSaR/uPjj9WyR2M4L00U1BKcNN2qXZX2+unAVuxg51B6TPbFCXYAickm0eukiOoe1k1Y1PQQyf/Rv3Ibhr13zt8ezluwuUPuxpvdFrgnY6phDJGweqRndHUPv/FcDjgd2PeNMjl8gXC4SBFze0dJtpThYpjzidxaRgRWinSRNgVovrO3w6oVne2EFKzoojYhu3sjPrcnKoLKKQcS5tyJpiqGsa8F2afRKij5CV8UadhvKp9D5C11fKdu/F07Zy4C9T4ocTOeODbU5auO34Yej4w8Lu2rmvGF08YK4f9u+PZyQrKs9QpZI+KJhWLENbgWc4valVMavDKYS5t6HVAAuE2JaX7qQzDqjTNF7OpQ6ytVmR31ZyejMfptXIz7EtfoWLRRDgcC1NLhjyUioa8y/W/7FiiIOxNuAE3sgvDFqbY3k21Vs6ihOrqrsbz1O9v6uaRQzYddkgpWaXuu71hCVwmlax77qFDzxEIQ7dMJcJ1u2Y5wols3dunU9fRDdv3wtrCowXheY912ZoFV0qgW4zn8NjpkQO93b/9gY3C5piUoFU2uq+XdUFAmYOwhstFsR7UIrfj2oEgUGEWu0GT38xPMlosnvR1gQZ0KIzSvNP11cwSFYLAsMwCQ6i/FA+WGCJNq2I2SfnQXJrJevD1cRbCSjqSj+SuHjNyFryZGtgtYmRRot7UvpWrVd2z6AV+36IalcEZBwK/SbGZ3emq/Biq9RxlD8u1AbmCx/vvX/smEAKaVuM0zidr27S2PYDcUscVFT8gNtS3hMkhnpd7N+/CFs3/5pp8nV58/xOwRK85fwNk5DsQpln5dKg7kNLGqPuDVgJohquD+SLuSObLxwW9R5nFR59dmR/aLYhOXg52mE5a+HwRY3pfdiimbimj6Y3kkHYH0vc5CFiEBI4aHTLwH5aidzwyUqy8E4a1ieH8fMixhV3BIIXciqrvL5k1ICe5ZoJOPSQpYNTGFKMq5ofr1dRHlWnO2LrODeVc69nPfLvLh4K/1G23XXe8wXp+T6bhRz8oBp6E93f4A/LGOWguKvybuu2zbKFbtxeq3hwgXjgw94EbPwA3XobmgIkHK2Ar0OYohLcdbK033QImbpm/OTBNbMBDPLrjpvXEib3wN7xh91NoYqQzKWo/mrtMRoMvIsYKI91PioZHXY5wGuAbAh1J9yQMGJnREBcKcLKFT9oipL4UmXfCRlv2h85CUil1L9T2Zjo6UP+i6uyALrKBhukNW2rBmeY6Z562YekGuYANuz9xWc6lYsDHO1Dkg2PTC9pSfCxhLElkRnPdxydg+FL2javeYUEMo4AZzJSncl6EwgiK8PGI7FCZ2IAuY9+TtalYuY17YRvo8YVvsNtZuYqFV/5RXEyiV61UigCPtMbW1trUtAWXVgU6Y3yxPTZ4c/b3n4kab3Rktcc9iaVLzQmGLF9MV3NuVMHclY11vtjzolazbRq4PS8GbkXODTfgBnahVsjxfYTRMxXmUeU1v59MFFgRK5GfWVDweDiQbPC8HrC+hDUyKqqek5As1hC9jU6KPcPTjVGTmszbDjMjo3qVah2YqC08VvT9uZQ2rV9gpMLeohQDXw3pRJt7yaun9ixWVNi4CKLTAYvKwYglo8V8vrNFEm3XLuVpQIQrm+s38HiB92wnQy8KQr8vMYEDgkZaJ46QsGvd75g+DY84osqJRT+mz0ExDf/PQ/GXlf9+/oNQ8Jvp2CcnIL8Kp74HV9hJO3nMTHu4LN9Hai0zkbxcJN2XyRjWtoktIpNTnbBraJhThUukVA0MPq8aFQYmV2FjkvRKem7zMIsCqSyV0PO1mUdLvUY0lzGkuHWGh6V0dRd1/dc7/Rjp/3/zhGEqMIfJld8uSW7MrGxFtgrRgbSmH5bj6R9vr4osRpzVjDxRfuMWuvURLKa5j2U/joKObhw+wAYOkWFyglMeDvomfcWdnOLBuL9M+HAhrBIdDqVU7TRMjYmG7sE9T8uRYBOJcHirpbSzQUlsUqaDpQS+eBbFvjyxFLXSk+bvz3TP9l9NdfpsmqGRcYukpuCArxSjdyo9HfZyCcGgJUYv6abC2tM8xGeuSvl6aor1Hd4LEpFA51J3RU3e0kVJtZErdrYZfHg/UV1Ium28Eh7gLD2fB47X/OiBZvMVPnO8navpDR2lr0t4ZGJ4TygEjZZw65P124X/+mYHSicexsNmlewYa3IiCHSoENXWwJUNjlMCGaRyPH8kIr88ttpmHFd6esNb4t8AR4gEmjKMcoPY04nBKc0gBr0ICW+19IYRd4YTGwnX7aDxhpgYUi6+6kwH8yU1ScIDRU7Wt2dyspcke0ZkGpPYG0Jcuj+j3aYxxJb61tR2bkgrTrUPRKm20z55YrqT+EsqTalUePtQRalNGGxxcOscc13OfKzHXpBbE2p66FZBfA42Fo3OKbvMLhaSSfnNt0dT4Xa39iBU/8NJxXTMZ4VWCaxq4Hf4BDJ2NukgD05g7WT3MoURBVH4dCpVxjTZwMpIYOGYxeMEk0ruCxpy8glNFsvB0PNRhG4kW1v69NV0Sr6AZQ/ub+xKkOMyMIpVsWNz/dPI0ncILeZJklCkdg/7hzgphNoZaVH2nr2jJaTTNFM1/0CBMoKO4YQuvCSlsvQ8rqwkz+P4Svw8Lq10n8eZFf95XFxxdp+7h/kEXFCPYIv9m4as2IO9ebfvO6msGSEC68uidcbKEq9qwc6HbpvH2/aGmM/yCE4TJrD6Z4+rNtslib4TFsOYsB4Itok4OiwmALoMurOnCk155B1ZDOPjknFD1AgxTSAkjImwKjOWREm3DpqWMPJ7vj1OSXbMkSB9SRgKG6BDAFxP/3TKtHTreFx2UDvAnxvDMjhwZa9H5lIgODSV9cooWGiCikG0yvR7ZA+i6rCTRBQgRRCBww7UBHe4A44WqOntfJmPQJgKy8PZTX2p71CXZvgvcnOmPIwoxzRSjMUyTf+wmBFHwbAlSkF3U2PYYGkrgsUzrYmAGxNyXZcrxHl72wvlOEIaD1c+gyW290CcoipeSaCN0m+mMdMEOr1yYrXZkywnCnlBTJVlkjGiAmlrDE4Ubp2HLqz8RrqQrLLTWaZ99OCSNAicSGK86DGKaEFrYoJ5gRfxfh2tTWHMLMscVU0NyEdmcrkNGEiOlnepGOabzXweZC1fjCY8W0JEuE0khx8l5NU48qNQCDnNdLrgIA4O80SJNfNgyYLx7+/qlOphfEQnhy1pS7FKYtV7MUfBqmZEdVG/LuG2iEqXRVK0fG3c8zdsleHcYgy94LfmzaoMhsHzK75Moxbjphm3BW4qKDYaa81MMDwpYVI1Ouw4GCxJE2nAsichsUlbWY2jXlv8Q3QcD78aYYJCoQLQxyFXFphPXTk/6MawJsjRnUcWWA1nc8vDafJMdmMAuC81+w5gDOPc5LSJwOza3M1Y7iRj91CxlUbRCk1JYaciLoIFAiLWq0tUQZquEqpxxZs3Oy4S1JCOIq2x8xt53ybl5FPxcgMQm8ck/Y1StdkW1wRtS3LDLEx4EhaLel9sGMcWr5RiPbbK6nota7HHQX8LexrB0abljg+jM7vAlqzIdUxUhcpWqaZtlQQUIJEAZQzCpBwgVhi9znhAYnbny4yt0URYeSzhNAPtaeZMmOm0xFE9yDTq9Xy+2admKTmmUEnXBmmW1q1QAwU0cXPYUtjf5ERSDRi8igCLN2fdBhYqKoZgxj/ShHYi8RNy3eGg14OLDILIBM97RRclPEJdHYaB142HW5xoWK0Cx/Lab/E0HecFSmlUcCtu69A/2lKymT0zasowCbcThMJLdFcwSW9JuM2M25bX1Mj6sEQiIQ0KI45ie8oVjhlSwPzBanKTFTBxUHkY09XlUKh4WKUKbs9no0yCwN7QmFBkB9piyNPouVFPFvKMp4uISS8sNbJJZCNN9RFgStPsKdmBEeBG9cCr6BITG5ORdA9DfsdAug7DqaCuJ2BBAcBjyR4Ck9QrAxIenx23mv+B9WI8eVybawHBcc6QdOa0j/C/r9wFsuTNtjfBxS5rxlRzlM+PU1DrKzYNXYgx2i/YHYkOb6jGwTzwVO74V2f7aMhQ3nVaMGn2+SPigcHtJ1XIwazF+zKN2W6ETe9Z16EELXW8H181Wfh3FRBwK/5Pwgc8RqvccWB2PvtfMrgKRzr9TLOzFjUorcvR5EFd4kR7jqcpusjNeeZy04qzY7ZVpn2ZtTKu9Rzoix6kF/vrr1txwNTHJP1o9JVwWOInQzC5D4HNmClNoxRHiDFsWHg4v5Xo6xUdVS4o5iSVJGfbxmKLBOwoCnjoIzTmvXa7TEL1sJ1ohYrrRRW1xsJ7vbVpa5KooAKThjVGh29K/vxzQLXye0Rud9k9eFy7dhUKCis7rr+/mNRpsXpDv8mHHWyYJJEIYkznKxmeyCPP1/G0R7OKvtonLThTn06lSAOSstib1i+FfOlgjXfR7rvbG8t36/IxOvKeVycawtBSr70VrTbgonI1fCk7Ob7Yn+KCkvppLlx9EAP4qA3Pa/WUCc0A2dFOW1i7bXmpJ2c/nbEz9jROjwyMwxnsDM5443ALvqcmL37dBOup7IzDeXzTb+aitLxjYeE1nFeWl2c9gQXnEt6XhoxDxvVelQb74RLnfO7xyfTUYag96PGzp78GHrCH2bS0Dund3Ai0HxRjHYdfAbnCByPMi+bLuy7R6c/8CP0JFlk5km+wFDpXXjD3r+CfUmMysAL4UDKMCYf39hQxCjorEwyWL8WUv4ztdi3EyCsxjiGwKAFMmzy8+lufMH6YiqlTjkdAhxM7sLOYwQzTxww6Ze6xJZZjyUVJEsd65ZsKghzjFLjaiUaPqZoXYdpWp5eQ5dIYYYxh7D9LdOMzpnqKLXJqcRx22n3tqVRqjCDAXCC0qfADvjWt68JQwod1tLTEeq4r8/wR/PmOu5+wywKvIFhqjnY653DO3VcwTKt2ZZpKLP7VfiW7kxo5rZEzJ9kDJbe9SFUwzhhCcWop85TqqxnDUa+pqouLjsrBunosjpczDrqGab5os/iQLaplUqlMzTwT57zl88+PNmWIBF4Ztjev3nFn75Cu6+muO4/KHJnAazzRwZN/Ubfux9WJn0DvR++mixxr1K/2AYCkPGxXpn36v/td9KnV34CGdl5xydOO1XT7PyQSDpyt3Z+U2p9Nk3+69hb8QGgUZtIMH+269PHg00qx6C7CC5jUakDGgmglHQqUweHflNpPcsCgCfjO/oluGBWVGsjf39VYpy4bR/czEPffA/elFqfVwpo8rpECFi1MrgX2jbj7B9h90cUZH73IgJu5NupdbzRrahbtx8llQI8XDiKk4O7M63e5+P7X6Oee6+aH06sr1FiUSVBf1/v42hnu3J6hXmuCjr/T31bBb4orIgNTzsBaCBaSYypXKxXKuWxcAkzMNEjnmZF0sdRHUrLIp4r1AdSQS4K2yHFGbXSlRRnV0bJSLBqHdaoqBM2yJUg2QhJwje1NSdQ709ObbdQDFCzKCMOpcSsP0hX/jEYlT6xIaqHqZxelHB4uHjJU6+VVCkYN6/E4dURMRE4J33SHWVLx6BNhAaqk+1LuiNjVKU1N5dJe1Iu5Yh1TsfwYb962DXNLeF2oXm33ZcJUIs6FerHWGtykT3JSCnNrM92DVTFIaEO3w3telADWbsI0CYWUjJBnaagEMVAaccLTVkQhMul4gSTtey2kqp4AypkML5bL9nrkMA+V9vLfzGvlzMHT9D0Dv9bgpoz7tkCJ9BsFcntoJtlG8EWSZonR1p/2N2PxZYlARq0q4YTfYBNeBA8ssWmCOB2VbNOAdrKqefulZRezH9/zghdao1MSeK8nVU706aSeUbyYCJXCatmQWb+anwZ9DxItwGjV7MfYUjbYBAf1EbfCDpqWx7fCMTgIO2AjHK6tEbY2SCt/+ErmyyADMaekTWhd0dyPaDAJJtiJ06WJMdJg6akpSfZq4q0jpmh/7Y0yio+K1mgzgv2XRfGOhO0b2F+NglU6n/x+P5GXqmb3XOpLXiSAxj14wGPMMA5wYZQo8+xGRg1FMW6z7jm4XSg47KdHOyhEtqDZpm3Y4DnQxdThrSTRecbJbPxMNseQradhn8XcERmvtLZy0kqlfFGK+MkeXOzzXQHFGjoVpSOH5uRb2wj86und8fxEr5SIIVGfcFVZJWDKdrGu5EaM7JhnsInvCuF6Ic9pUUwqthb1ulLmHr98qYrE6TCXTXoG0qPRr24DJCM8vtLUsTj7fuHrHXOTxjnQRsmkOZOyhTFngHR49Rc44Do+vCN0OBjF13ej+Ep17vI+0Hf5DBh7BVr+P1GcwBaHBDqMJHu7j7AD1l0vP8KPwMs82n7s1KPY9Rb0FToACB2d4pbCgpUn5nq7jzlXPI5fCDAWnAP8eHoXF79JLZyaxccaP9XBG/OLRI3N/N892k1WcXAJunldrz1w5dTCO/yZZ9HG8OhjTuj6kd9WEbkNvb+2kFhEphUR+gUSQdbodBKqUNTvlgyDaoSOa33rvJbRnO5aNwoxWxizk5XKK5YW6QyOeod5gogjLo4yljqCghqjs4H9hSBKsvC4hiF5TIAEySnh/EblcDEDG4Z0avlbxaSLWmLh5BJoHVKFdDyIu/JJzYi58JrslmA1MxKbmswK+TfX3bnoustPbe0K3VQ/vfyq6xBXXX7JqREueVH699Woit4WOBJl57ToBL02kdyEGFcipdUV3npJjOwJ+GYjeQlWddJb43+1QofLAth8Woh61BJ13UwLM7CQmAwyfSITyLgoBZXOqoq9OloCGes4xDY5g+WANcnA8hXvTR2YwS2Hv6vEY9q2J9+5xU6jYzqiUgDl7ee+l+r8fDegl8H097f+Pe36tjrnDYAKaKIDRRo1H6srLGDeHFJxJi2vAPwPeyODwxSYLXvejYZZtH3zl3O6ledx5k8QCAD02fd+KPz9xfun7kqM0JoAwKe1c08A4PPY8Lq2e8uvxY2tHhgEBxDgDwS2ht68ikfx9TrDfrzCeHXMBtQF8XpUe90XklgGnjxU0LNjKe0FobXatJWxlku+8uSzajLp+AAnIhzK4impO3nrqMrG1XIrgVWmLipQWy0EFeCrxlKcSdyXrXTlj7aNz89wprRuCv+LoNROvjCDlqvRF0rvjgKtLHMU9zZTljGaKrObNE8ql46aa/Y9pXUzXYWwNrn3yfKDJFmNV0OFzvg9qg+78uhUS0CrOF7kQTanrhvSiif0MIxEPMkbBFkCm9eTw/vspr7Fac6fscsZBhfnYMAdBzxLcCCt4n3eIKmOIrmN3ocdmf0muYw8TVBEq20N1F6kXDttVjaADe2YOCorUe3uqg1TG+7hYZk2qb2G8VJMXy2gLGHUv+axqg3rSWISZkk3ydZI0E63AysQfm8gqVXwX0GiqyqEMUSzuDNCmZcYMB2AZwCuYKBfKzjBHxRC1X0KyfFlgroiwOiLqpVIGiO7X9As6nEIgBG1TalUXIeUWSrrBJt90T3KHPX1jFKFUV+DsOzrEKrmXEZq+ABSapW0YmWeqlapsJU1gVKntumUesUtrDSobD1Ko/I2oTRht40KB6Od+XPNZrfboEaNWSJvQJ9+E+pJiHJNph65ZBnHIVMV42XHJ//cHHSRKjtmC4LZXzp54yZ4jM6EscXCGh069Bkgq09qSUKpfsGcDgtl5N3NGKZzb067bGeOzMOtHEw/Tp8Fz/75XnliQmoiIloUP5SHttKkvUIC8SMxiuXFwPChei+NMl9H6u+sZx+3Uy8wZ1mxiHxDRr0xHDBYc2Qxc0ZavQWRpVnenoh0LcDFE1zCmBP1EvWwMYGUP3QxcVIOfGxOr4UuBgKqJg2T7EWxAiJwcM06cbVkGt+k2qPj1ZPlN6QQpsTK6GMQoSYy6X5FRmLCrY7N4sLMe8bjSBzkVHnLC8IbKzYQybUohQXMXKxZjBreEgc/mpTOgXOV2siIwpK4zVKGHLyEYgHjrTqBBAAAAA==) format("woff2"); }
@font-face { font-family: "Rain Mono"; font-weight: 100 900; font-display: swap; src: url(data:font/woff2;base64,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) format("woff2"); }
.terminal::before { mask-image: url(data:image/webp;base64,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); }

</style>
