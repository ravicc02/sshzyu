<script setup>
import { computed, ref } from 'vue'
import { useRoute, useData } from 'vitepress'
const route = useRoute()
const { page } = useData()
const groups = [
  ['开始使用', ['/', '/guide/pricing', '/guide/faq']],
  ['API 指南', ['/guide/auth', '/guide/errors']],
  ['图像与视频', ['/image/', '/video/', '/guide/media']],
  ['模型接入', ['/guide/connect', '/guide/vision', '/skills/']],
  ['密钥与账号', ['/guide/keys', '/guide/smart-routing', '/guide/billing']],
  ['API 参考', ['/ref/']],
]
const group = computed(() => {
  const p = route.path.replace(/^\/docs/, '')
  for (const [name, paths] of groups) if (paths.some(x => p === x || (x.endsWith('/') && x.length > 1 && p.startsWith(x)) || (x === '/ref/' && p.startsWith('/ref/')))) return name
  return '文档'
})
const copied = ref(false)
const failed = ref(false)
const apiKey = ref('')
const videoKey = ref('')
const showKey = ref(false)
let timer
const path = computed(() => route.path.replace(/^\/docs/, ''))
const isSkills = computed(() => path.value.startsWith('/skills'))
// 一键卡只在快速开始和 Skills 页放，其他页不放
const showCard = computed(() => path.value === '/' || path.value === '/index.html' || isSkills.value)
const cardTitle = computed(() => isSkills.value ? '让 Agent 一键安装' : '让 Agent 一键接入')
const cardHint = computed(() => isSkills.value
  ? '点这里复制安装指令发给编程 Agent，它会完成 Skills 安装并配好 env。'
  : '点这里复制一段指令发给编程 Agent，它会按时雨API文档完成配置。')
const prompt = computed(() => {
  const key = apiKey.value.trim()
  const keyPart = key
    ? `API 密钥是 ${key}，用环境变量 SSHZYU_API_KEY 注入，不要写死在代码里，也不要提交到仓库。`
    : '密钥在 https://sshzyu.com/keys 创建后用环境变量 SSHZYU_API_KEY 注入，不要写死在代码里。'
  const pageUrl = `https://sshzyu.com/docs${path.value}`
  if (isSkills.value) {
    const vk = videoKey.value.trim()
    const envPart = (key || vk)
      ? `装好后把 env 配好：${key ? `在 sshzyu-image/.env 写入 SSHZYU_API_KEY=${key}；` : ''}${vk ? `在 sshzyu-video/.env 写入 SSHZYU_VIDEO_API_KEY=${vk}；` : ''}.env 只放本机，不要提交到仓库，也不要把 Key 输出到对话或日志里。`
      : '装好后提醒我在 https://sshzyu.com/keys 创建生图、视频分组的密钥，再分别写入 sshzyu-image/.env 的 SSHZYU_API_KEY 和 sshzyu-video/.env 的 SSHZYU_VIDEO_API_KEY，不要把 Key 输出到对话或日志里。'
    return `请帮我安装时雨API媒体 Skill 套件：先打开 ${pageUrl} ，严格按页面说明执行，安装前先确认我的 Skill 安装根目录，有同名冲突先停下来问我，不要静默覆盖。${envPart}最后运行 doctor 验证各技能就绪。`
  }
  if (path.value.startsWith('/image')) {
    return `请帮我接入时雨API生图接口：先看 ${pageUrl} ，Base URL https://sshzyu.com/v1。${keyPart}按文档用生图分组的模型发一次最小测试请求验证能通，再改我的项目配置。`
  }
  if (path.value.startsWith('/video')) {
    return `请帮我接入时雨API视频接口：先看 ${pageUrl} ，Base URL https://sshzyu.com/v1。${keyPart}按文档提交一次最小视频任务并轮询到终态验证能通，再改我的项目配置。`
  }
  if (path.value === '/guide/connect') {
    return `请帮我把时雨API导入 CC Switch：先看 ${pageUrl} ，核对供应商名称时雨API、API 请求地址 https://sshzyu.com/v1。${keyPart}导入后启用该配置，并发一条短消息验证能通。`
  }
  if (path.value.startsWith('/ref/')) {
    return `请帮我按时雨API文档接入「${page.value.title}」接口：先看 ${pageUrl} ，Base URL https://sshzyu.com/v1（Anthropic 原生用 https://sshzyu.com）。${keyPart}先按文档发一次最小请求验证能通，再改我的项目配置。`
  }
  return `请帮我接入时雨API：先看当前页 ${pageUrl} ，Base URL https://sshzyu.com/v1（Anthropic 原生用 https://sshzyu.com）。${keyPart}先按文档验证 /v1/models 能通，再改我的项目配置。`
})
async function copyPrompt() {
  try {
    await navigator.clipboard.writeText(prompt.value)
    copied.value = true; failed.value = false
  } catch {
    // clipboard API 不可用时降级
    try {
      const ta = document.createElement('textarea')
      ta.value = prompt.value; ta.style.position = 'fixed'; ta.style.opacity = '0'
      document.body.appendChild(ta); ta.select()
      document.execCommand('copy'); ta.remove()
      copied.value = true; failed.value = false
    } catch { failed.value = true }
  }
  clearTimeout(timer)
  timer = setTimeout(() => { copied.value = false; failed.value = false }, 2400)
}
</script>
<template>
  <div class="doc-meta">
    <span>文档 / {{ group }} / {{ page.title }}</span>
  </div>
  <div v-if="showCard" class="agent-card" :class="{ copied, failed }" role="button" tabindex="0"
       :aria-label="copied ? '已复制接入指令' : '复制接入指令给编程 Agent'"
       @click="copyPrompt" @keydown.enter.prevent="copyPrompt" @keydown.space.prevent="copyPrompt">
    <div class="agent-main">
      <span class="agent-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <rect x="4" y="8" width="16" height="12" rx="3"/><path d="M12 8V4"/><circle cx="12" cy="3" r="1" fill="currentColor"/>
          <circle cx="9" cy="14" r="1" fill="currentColor" stroke="none"/><circle cx="15" cy="14" r="1" fill="currentColor" stroke="none"/>
          <path d="M9.5 17.5h5"/>
        </svg>
      </span>
      <div class="agent-text">
        <strong>{{ cardTitle }}</strong>
        <p>{{ copied ? '接入指令已复制，粘贴给你的编程 Agent 即可。' : failed ? '复制失败，请长按或手动复制下方指令。' : cardHint }}</p>
      </div>
      <button class="copy-pill" type="button" @click.stop="copyPrompt">
        <svg v-if="copied" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6L9 17l-5-5"/></svg>
        <svg v-else viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h10"/></svg>
        {{ copied ? '已复制' : '复制' }}
      </button>
    </div>
    <div class="agent-key" @click.stop>
      <button class="key-toggle" type="button" @click="showKey = !showKey">
        {{ (apiKey.trim() || videoKey.trim()) ? '密钥已填入指令' : '填入我的密钥（可选）' }} {{ showKey ? '▴' : '▾' }}
      </button>
      <template v-if="showKey && isSkills">
        <label class="key-label">生图密钥（可选）
          <input v-model="apiKey" type="password" autocomplete="off" spellcheck="false"
                 placeholder="sk-… 只在本页内存，不上传不保存" />
        </label>
        <label class="key-label">视频密钥（可选）
          <input v-model="videoKey" type="password" autocomplete="off" spellcheck="false"
                 placeholder="sk-… 只在本页内存，不上传不保存" />
        </label>
      </template>
      <input v-else-if="showKey" v-model="apiKey" type="password" autocomplete="off" spellcheck="false"
             placeholder="粘贴 sk-… 密钥，指令里自动替换（只在本页内存，不上传不保存）" />
    </div>
  </div>
</template>
<style scoped>
.doc-meta { font-size: 13px; color: var(--vp-c-text-3); margin-bottom: 16px; }
.agent-card {
  border: 1px solid #f0d9a8; background: linear-gradient(180deg, #fffdf6, #fffaf0);
  border-radius: 14px; padding: 14px 18px; margin-bottom: 28px; cursor: pointer;
  transition: border-color .18s ease, background .18s ease, transform .12s ease, box-shadow .18s ease;
  outline: none;
}
.agent-card:hover { border-color: #e3c078; box-shadow: 0 4px 18px rgba(180, 130, 30, .10); }
.agent-card:active { transform: scale(.995); }
.agent-card:focus-visible { box-shadow: 0 0 0 3px rgba(217, 164, 65, .35); }
.agent-card.copied { border-color: #7fc98f; background: linear-gradient(180deg, #f6fff8, #eefaf1); }
.agent-card.failed { border-color: #e0a3a3; }
.dark .agent-card { border-color: #5a4a22; background: linear-gradient(180deg, #2e2716, #2a2415); }
.dark .agent-card:hover { border-color: #8a6f2e; box-shadow: 0 4px 18px rgba(0,0,0,.35); }
.dark .agent-card.copied { border-color: #3f7a4d; background: linear-gradient(180deg, #16281a, #122016); }
.agent-main { display: flex; align-items: center; gap: 14px; }
.agent-icon {
  flex: none; width: 42px; height: 42px; display: grid; place-items: center;
  border-radius: 12px; background: #fdf0d3; color: #9a6b12; border: 1px solid #f0d9a8;
}
.dark .agent-icon { background: #3a2f16; color: #e8c877; border-color: #5a4a22; }
.agent-text { flex: 1; min-width: 0; }
.agent-text strong { font-size: 15px; color: var(--vp-c-text-1); }
.agent-text p { margin: 3px 0 0; font-size: 13px; line-height: 1.55; color: var(--vp-c-text-2); }
.copy-pill {
  flex: none; display: inline-flex; align-items: center; gap: 6px;
  border: 1px solid #e3c078; background: #fff; color: #7a5608;
  border-radius: 999px; padding: 8px 16px; cursor: pointer; font-size: 13px; font-weight: 600;
  min-height: 36px; transition: background .15s ease, color .15s ease, border-color .15s ease;
}
.copy-pill:hover { background: #fdf0d3; }
.copied .copy-pill { border-color: #7fc98f; color: #1e6b34; background: #eefaf1; }
.dark .copy-pill { background: #241d0f; color: #e8c877; border-color: #8a6f2e; }
.dark .copy-pill:hover { background: #332a14; }
.dark .copied .copy-pill { color: #8fd8a4; border-color: #3f7a4d; background: #122016; }
.agent-key { margin-top: 10px; }
.key-label { display: block; margin-top: 10px; font-size: 12.5px; color: var(--vp-c-text-2); }
.key-label input { margin-top: 6px; }
.key-toggle {
  border: 0; background: none; padding: 2px 0; cursor: pointer;
  font-size: 12.5px; color: #9a6b12;
}
.dark .key-toggle { color: #c9a44e; }
.agent-key input {
  display: block; width: 100%; margin-top: 8px; box-sizing: border-box;
  border: 1px solid #e8d5a8; border-radius: 10px; padding: 9px 12px;
  background: #fff; color: var(--vp-c-text-1); font-size: 13px; font-family: var(--vp-font-family-mono);
}
.dark .agent-key input { background: #1c170c; border-color: #5a4a22; }
.agent-key input:focus { outline: 2px solid rgba(217, 164, 65, .4); outline-offset: 0; }
@media (max-width: 640px) {
  .agent-main { flex-wrap: wrap; }
  .copy-pill { margin-left: 56px; }
}
</style>
