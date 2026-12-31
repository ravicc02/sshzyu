<script setup>
// docs 版 /connect/xx：内容与样式原样搬自控制台 ConnectView + ImportCard + CodeBlock，
// 数据由 frontend/src/features/connect/agents.ts 构建生成（connect-data.js），勿手改文案。
import { computed, ref } from 'vue'
import { AGENT_GUIDES, OVERVIEW_PAGES, fillKey, buildCcSwitchDeeplink, buildMagpieDeeplink } from './connect-data.js'
import { BRANDS } from './connect-brands.js'

const props = defineProps({ slug: { type: String, required: true } })
const overview = computed(() => OVERVIEW_PAGES.find(p => p.slug === props.slug))
const guide = computed(() => AGENT_GUIDES.find(a => a.slug === props.slug))
const title = computed(() => overview.value?.name || guide.value?.name || '')
const intro = computed(() => overview.value?.intro || guide.value?.intro || '')
const homepage = computed(() => overview.value?.homepage || guide.value?.homepage)
const isClaude = computed(() => props.slug === 'claude-code' || props.slug === 'claude-desktop')
const claudeSwitch = [{ slug: 'claude-code', label: 'Claude Code' }, { slug: 'claude-desktop', label: 'Claude Desktop' }]
const importTool = ref(guide.value?.importTools?.[0] || 'cc-switch')
const hint = ref('')
const copied = ref('')
const activeTabs = ref({})
const IMAGES = { 'cc-switch': '/docs/brands/cc-switch.png', magpie: '/docs/brands/magpie.png' }
const NEAR_BLACK = new Set(['#000000', '#16191E', '#003425'])
function brand(slug) { return BRANDS[slug] }
function fill(slug) { const b = BRANDS[slug]; return !b || b.color === 'currentColor' || NEAR_BLACK.has(b.color) ? 'currentColor' : b.color }
function docLink(slug) {
  const docs = ['cc-switch', 'magpie', 'claude-code', 'claude-desktop', 'codex', 'deepseek-harness', 'pi']
  return docs.includes(slug) ? `/docs/guide/connect/${slug}` : `https://sshzyu.com/connect/${slug}`
}
function doImport(tool, ccApp, agentSlug) {
  const deeplink = tool === 'magpie' ? buildMagpieDeeplink(undefined, agentSlug) : buildCcSwitchDeeplink(ccApp, undefined)
  const a = document.createElement('a'); a.href = deeplink
  document.body.appendChild(a); a.click(); a.remove()
  hint.value = ''
  setTimeout(() => { if (document.hasFocus()) hint.value = `没有唤起 ${tool === 'magpie' ? 'magpie' : 'CC Switch'}，确认已安装并允许浏览器打开外部应用后重试。` }, 1200)
}
async function copyText(key, text) {
  try { await navigator.clipboard.writeText(text) } catch {
    const ta = document.createElement('textarea'); ta.value = text; ta.style.position = 'fixed'; ta.style.opacity = '0'
    document.body.appendChild(ta); ta.select(); document.execCommand('copy'); ta.remove()
  }
  copied.value = key; setTimeout(() => { if (copied.value === key) copied.value = '' }, 2000)
}
</script>
<template>
  <main class="cp">
    <header>
      <div class="cp-head">
        <span class="cp-icon">
          <img v-if="IMAGES[slug]" :src="IMAGES[slug]" width="24" height="24" alt="">
          <svg v-else-if="brand(slug)" :viewBox="brand(slug).viewBox" width="24" height="24" :fill="fill(slug)"><path v-for="(d, i) in brand(slug).paths" :key="i" :d="d" /></svg>
        </span>
        <h1>{{ title }}</h1>
        <a v-if="homepage" :href="homepage" target="_blank" rel="noopener" class="cp-home">前往官网 ↗</a>
      </div>
      <p class="cp-intro">{{ intro }}</p>
      <div v-if="isClaude" class="cp-pilltabs">
        <a v-for="c in claudeSwitch" :key="c.slug" :href="docLink(c.slug)" :class="{ on: slug === c.slug }">{{ c.label }}</a>
      </div>
    </header>

    <template v-if="overview">
      <section class="cp-card cp-import">
        <div class="cp-import-row">
          <div class="cp-import-text">
            <h3>一键导入到 {{ overview.name }}</h3>
            <p>把时雨API 作为一个服务商导入 {{ overview.name }}，各 Agent 共用所选密钥、走原生接口。</p>
          </div>
          <button class="cp-btn" @click="doImport(overview.slug)">导入到 {{ overview.name }}</button>
        </div>
        <p v-if="hint" class="cp-hint">{{ hint }}</p>
        <p class="cp-small">浏览器询问时，请选择「打开」。导入后在 {{ overview.name }} 里填入你的密钥，密钥在 <a href="https://sshzyu.com/keys">API 密钥</a> 中创建。还没有 {{ overview.name }}？<a :href="overview.downloadUrl" target="_blank" rel="noopener">点此下载</a></p>
      </section>
      <section class="cp-section">
        <h2 class="cp-h2">选择要接入的 Agent</h2>
        <p class="cp-sub">点开任意一个，按步骤完成安装与接入。</p>
        <div class="cp-grid">
          <a v-for="agent in AGENT_GUIDES" :key="agent.slug" :href="docLink(agent.slug)" class="cp-agent">
            <span class="cp-icon">
              <img v-if="IMAGES[agent.slug]" :src="IMAGES[agent.slug]" width="24" height="24" alt="">
              <svg v-else-if="brand(agent.slug)" :viewBox="brand(agent.slug).viewBox" width="24" height="24" :fill="fill(agent.slug)"><path v-for="(d, i) in brand(agent.slug).paths" :key="i" :d="d" /></svg>
            </span>
            <span class="cp-agent-text"><strong>{{ agent.name }}</strong><small>{{ agent.tagline }}</small></span>
            <span class="cp-chev">›</span>
          </a>
        </div>
      </section>
    </template>

    <template v-else-if="guide">
      <section class="cp-step">
        <span class="cp-num">1</span>
        <h2 class="cp-h2">安装 {{ guide.name }}</h2>
        <div class="cp-block">
          <div v-if="guide.install.some(m => m.code)" class="cp-code">
            <div class="cp-code-bar">
              <div v-if="guide.install.filter(m => m.code).length > 1" class="cp-code-tabs">
                <button v-for="(m, i) in guide.install.filter(m => m.code)" :key="m.label" :class="{ on: (activeTabs.install || 0) === i }" @click="activeTabs.install = i">{{ m.label }}</button>
              </div>
              <span v-else class="cp-code-title">{{ guide.install.find(m => m.code)?.label }}</span>
              <button class="cp-copy" @click="copyText('install', guide.install.filter(m => m.code)[activeTabs.install || 0].code)">{{ copied === 'install' ? '✓ 已复制' : '复制' }}</button>
            </div>
            <pre><code>{{ guide.install.filter(m => m.code)[activeTabs.install || 0].code }}</code></pre>
          </div>
          <div v-else class="cp-downloads">
            <a v-for="m in guide.install" :key="m.label" :href="m.downloadUrl" target="_blank" rel="noopener" class="cp-btn">{{ m.downloadLabel || m.label }}</a>
          </div>
        </div>
        <p v-if="guide.installNote" class="cp-sub cp-mt">{{ guide.installNote }}</p>
      </section>

      <section class="cp-step">
        <span class="cp-num">2</span>
        <h2 class="cp-h2">将 {{ guide.name }} 接入时雨API</h2>
        <p class="cp-sub cp-mt2">选择一把已创建的密钥导入，下方配置会自动填入。密钥在 <a href="https://sshzyu.com/keys">API 密钥</a> 中管理。</p>
        <div v-if="guide.importTools.length > 1" class="cp-pilltabs cp-mt4">
          <button v-for="tool in guide.importTools" :key="tool" :class="{ on: importTool === tool }" @click="importTool = tool">
            <img v-if="IMAGES[tool]" :src="IMAGES[tool]" width="16" height="16" alt="">{{ tool === 'cc-switch' ? 'CC Switch' : 'magpie' }}
          </button>
        </div>
        <section class="cp-card cp-import cp-mt4">
          <div class="cp-import-row">
            <div class="cp-import-text">
              <h3>使用 {{ importTool === 'cc-switch' ? 'CC Switch' : 'magpie' }} 导入</h3>
              <p>把时雨API 作为一个服务商导入 {{ importTool === 'cc-switch' ? 'CC Switch' : 'magpie' }}，各 Agent 共用所选密钥、走原生接口。</p>
            </div>
            <button class="cp-btn" @click="doImport(importTool, guide.ccApp, guide.slug)">导入到 {{ importTool === 'cc-switch' ? 'CC Switch' : 'magpie' }}</button>
          </div>
          <p v-if="hint" class="cp-hint">{{ hint }}</p>
          <p class="cp-small">浏览器询问时，请选择「打开」。导入后填入你的密钥。还没有 {{ importTool === 'cc-switch' ? 'CC Switch' : 'magpie' }}？<a :href="importTool === 'cc-switch' ? 'https://github.com/farion1231/cc-switch/releases/latest' : 'https://github.com/magpie-ai/magpie/releases/latest'" target="_blank" rel="noopener">点此下载</a></p>
        </section>

        <h3 class="cp-h3">或手动配置</h3>
        <p class="cp-sub cp-mt15">{{ guide.manualIntro }}</p>
        <div class="cp-block">
          <div v-if="guide.manualTabs.length" class="cp-code">
            <div class="cp-code-bar">
              <div v-if="guide.manualTabs.length > 1" class="cp-code-tabs">
                <button v-for="(t, i) in guide.manualTabs" :key="t.label" :class="{ on: (activeTabs.manual || 0) === i }" @click="activeTabs.manual = i">{{ t.label }}</button>
              </div>
              <span v-else class="cp-code-title">{{ guide.manualTabs[0].label }}</span>
              <button class="cp-copy" @click="copyText('manual', fillKey(guide.manualTabs[activeTabs.manual || 0].code, null))">{{ copied === 'manual' ? '✓ 已复制' : '复制' }}</button>
            </div>
            <pre><code>{{ fillKey(guide.manualTabs[activeTabs.manual || 0].code, null) }}</code></pre>
          </div>
          <div v-else class="cp-params">
            <div v-for="(row, i) in guide.manualParams" :key="row.label" class="cp-param" :class="{ line: i > 0 }">
              <span class="cp-param-label">{{ row.label }}</span>
              <span class="cp-param-value">{{ fillKey(row.value, null) }}</span>
              <button class="cp-copy" @click="copyText(row.label, fillKey(row.value, null))">{{ copied === row.label ? '✓ 已复制' : '复制' }}</button>
            </div>
          </div>
        </div>
        <ul class="cp-notes">
          <li v-for="note in guide.manualNotes" :key="note"><span>•</span><span>{{ fillKey(note, null) }}</span></li>
        </ul>
      </section>

      <section class="cp-step">
        <span class="cp-num">3</span>
        <h2 class="cp-h2">启动 {{ guide.name }}</h2>
        <p class="cp-sub cp-mt2">{{ guide.launchNote }}</p>
        <div v-if="guide.launchCode" class="cp-block">
          <div class="cp-code">
            <div class="cp-code-bar"><span class="cp-code-title">终端</span>
              <button class="cp-copy" @click="copyText('launch', guide.launchCode)">{{ copied === 'launch' ? '✓ 已复制' : '复制' }}</button>
            </div>
            <pre><code>{{ guide.launchCode }}</code></pre>
          </div>
        </div>
        <p class="cp-sub cp-mt">调用记录和用量在 <a href="https://sshzyu.com/usage">查看日志</a> 里核对。</p>
      </section>
    </template>
  </main>
</template>
<style scoped>
.cp { max-width: 768px; margin: 0 auto; padding: 8px 0 32px; color: var(--vp-c-text-1); }
.cp-head { display: flex; align-items: center; gap: 12px; }
.cp-icon { flex: none; width: 40px; height: 40px; display: grid; place-items: center; border-radius: 999px; background: #f3f4f6; color: var(--vp-c-text-1); }
.dark .cp-icon { background: #262626; }
.cp h1 { font-size: 30px; font-weight: 700; line-height: 36px; margin: 0; border: 0; padding: 0; }
.cp-home { margin-left: auto; flex: none; font-size: 14px; color: var(--vp-c-text-2); text-decoration: none; }
.cp-home:hover { text-decoration: underline; }
.cp-intro { margin-top: 12px; font-size: 14px; line-height: 24px; color: var(--vp-c-text-2); }
.cp-pilltabs { margin-top: 20px; display: inline-flex; height: 40px; align-items: center; border-radius: 999px; background: #f3f4f6; padding: 4px; gap: 2px; }
.dark .cp-pilltabs { background: #262626; }
.cp-pilltabs a, .cp-pilltabs button { display: flex; height: 32px; align-items: center; gap: 6px; border-radius: 999px; padding: 0 16px; font-size: 14px; font-weight: 500; color: var(--vp-c-text-2); text-decoration: none; border: 0; background: none; cursor: pointer; }
.cp-pilltabs .on { background: #fff; color: var(--vp-c-text-1); box-shadow: 0 1px 2px rgb(0 0 0 / .06); }
.dark .cp-pilltabs .on { background: #171717; }
.cp-card { border: 1px solid var(--vp-c-divider); border-radius: 16px; background: var(--vp-c-bg); }
.dark .cp-card { background: #171717; border-color: #262626; }
.cp-import { margin-top: 36px; padding: 24px; }
.cp-import.cp-mt4 { margin-top: 16px; }
.cp-import-row { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: 16px; }
.cp-import-text { min-width: 0; max-width: 480px; }
.cp-import-text h3 { font-size: 15px; font-weight: 600; margin: 0; }
.cp-import-text p { margin-top: 6px; font-size: 14px; line-height: 24px; color: var(--vp-c-text-2); }
.cp-btn { display: inline-flex; height: 40px; align-items: center; border-radius: 999px; background: #111827; color: #fff; padding: 0 20px; font-size: 14px; font-weight: 600; border: 0; cursor: pointer; text-decoration: none; flex: none; }
.cp-btn:hover { background: #374151; }
.dark .cp-btn { background: #fff; color: #111827; }
.dark .cp-btn:hover { background: #e5e7eb; }
.cp-hint { margin-top: 12px; font-size: 14px; color: #d97706; }
.cp-small { margin-top: 16px; font-size: 13px; line-height: 20px; color: var(--vp-c-text-2); }
.cp a { color: inherit; font-weight: 500; }
.cp-section { margin-top: 44px; }
.cp-h2 { font-size: 16px; font-weight: 600; margin: 0; border: 0; padding: 0; }
.cp-h3 { font-size: 15px; font-weight: 600; margin: 36px 0 0; }
.cp-sub { font-size: 14px; line-height: 24px; color: var(--vp-c-text-2); }
.cp-section .cp-sub { margin-top: 6px; }
.cp-mt { margin-top: 12px; } .cp-mt2 { margin-top: 8px; } .cp-mt15 { margin-top: 6px; } .cp-mt4 { margin-top: 16px; }
.cp-grid { margin-top: 16px; display: grid; gap: 12px; grid-template-columns: 1fr; }
@media (min-width: 640px) { .cp-grid { grid-template-columns: 1fr 1fr; } }
.cp-agent { display: flex; height: 76px; align-items: center; gap: 12px; border: 1px solid var(--vp-c-divider); border-radius: 16px; background: var(--vp-c-bg); padding: 0 16px; text-decoration: none; transition: border-color .15s, box-shadow .15s; }
.dark .cp-agent { background: #171717; border-color: #262626; }
.cp-agent:hover { border-color: #d1d5db; box-shadow: 0 1px 2px rgb(0 0 0 / .05); }
.cp-agent-text { min-width: 0; flex: 1; }
.cp-agent-text strong { display: block; font-size: 15px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.cp-agent-text small { display: block; margin-top: 2px; font-size: 12px; color: var(--vp-c-text-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.cp-chev { flex: none; font-size: 18px; color: var(--vp-c-text-3); }
.cp-step { position: relative; margin-top: 44px; padding-left: 44px; }
.cp-num { position: absolute; left: 0; top: 0; width: 24px; height: 24px; display: grid; place-items: center; border-radius: 999px; background: #111827; color: #fff; font-size: 12px; font-weight: 700; }
.dark .cp-num { background: #fff; color: #111827; }
.cp-block { margin-top: 12px; }
.cp-code { overflow: hidden; border: 1px solid var(--vp-c-divider); border-radius: 16px; background: var(--vp-c-bg); }
.dark .cp-code { background: #171717; border-color: #262626; }
.cp-code-bar { display: flex; height: 44px; align-items: center; justify-content: space-between; gap: 12px; border-bottom: 1px solid var(--vp-c-divider); padding: 0 12px; }
.dark .cp-code-bar { border-color: #262626; }
.cp-code-tabs { display: flex; gap: 4px; overflow-x: auto; }
.cp-code-tabs button { height: 26px; flex: none; border-radius: 999px; padding: 0 12px; font-size: 13px; font-weight: 500; color: var(--vp-c-text-2); border: 0; background: none; cursor: pointer; }
.cp-code-tabs button.on { background: #fff; color: var(--vp-c-text-1); box-shadow: inset 0 0 0 1px #d1d5db; }
.dark .cp-code-tabs button.on { background: #262626; box-shadow: inset 0 0 0 1px #3a3a3a; }
.cp-code-title { font-size: 13px; font-weight: 500; color: var(--vp-c-text-2); padding: 0 4px; }
.cp-copy { flex: none; border-radius: 999px; padding: 4px 10px; font-size: 13px; font-weight: 500; color: var(--vp-c-text-2); border: 0; background: none; cursor: pointer; }
.cp-copy:hover { background: #f3f4f6; }
.dark .cp-copy:hover { background: #262626; }
.cp-code pre { margin: 0; overflow-x: auto; padding: 16px 20px; background: none; }
.cp-code code { font-family: var(--vp-font-family-mono); font-size: 13px; line-height: 1.7; color: var(--vp-c-text-1); background: none; padding: 0; }
.cp-downloads { display: flex; flex-wrap: wrap; gap: 12px; }
.cp-params { overflow: hidden; border: 1px solid var(--vp-c-divider); border-radius: 16px; background: var(--vp-c-bg); }
.dark .cp-params { background: #171717; border-color: #262626; }
.cp-param { display: flex; align-items: center; gap: 16px; padding: 14px 20px; }
.cp-param.line { border-top: 1px solid var(--vp-c-divider); }
.dark .cp-param.line { border-color: #262626; }
.cp-param-label { width: 96px; flex: none; font-size: 14px; color: var(--vp-c-text-2); }
.cp-param-value { min-width: 0; font-family: var(--vp-font-family-mono); font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.cp-param .cp-copy { margin-left: auto; }
.cp-notes { margin-top: 12px; list-style: none; padding: 0; }
.cp-notes li { display: flex; gap: 8px; font-size: 14px; line-height: 24px; color: var(--vp-c-text-2); margin-top: 6px; }
</style>
