<script setup>
import { computed, ref } from 'vue'
import { useRoute, useData } from 'vitepress'
const route = useRoute()
const { page } = useData()
const groups = [
  ['开始使用', ['/', '/guide/pricing', '/guide/faq']],
  ['API 指南', ['/guide/auth', '/guide/errors']],
  ['图像与视频', ['/image/', '/video/', '/guide/media']],
  ['模型接入', ['/api/clients/', '/guide/agents', '/guide/vision', '/skills/']],
  ['密钥与账号', ['/guide/keys', '/guide/smart-routing', '/guide/billing']],
  ['API 参考', ['/ref/']],
]
const group = computed(() => {
  const p = route.path.replace(/^\/docs/, '')
  for (const [name, paths] of groups) if (paths.some(x => p === x || (x.endsWith('/') && x.length > 1 && p.startsWith(x)) || (x === '/ref/' && p.startsWith('/ref/')))) return name
  return '文档'
})
const copied = ref(false)
const prompt = '请帮我接入时雨API：Base URL https://sshzyu.com/v1（Anthropic 原生用 https://sshzyu.com），密钥在 https://sshzyu.com/keys 创建后用环境变量 SSHZYU_API_KEY 注入，不要写死在代码里。文档 https://sshzyu.com/docs/'
async function copyPrompt() {
  try { await navigator.clipboard.writeText(prompt); copied.value = true; setTimeout(() => copied.value = false, 2000) } catch {}
}
</script>
<template>
  <div class="doc-meta">
    <span>文档 / {{ group }} / {{ page.title }}</span>
  </div>
  <div class="agent-card">
    <div>
      <strong>让 Agent 一键接入</strong>
      <p>复制这段提示词发给你的编程 Agent，它会按时雨API文档完成配置。</p>
    </div>
    <button @click="copyPrompt">{{ copied ? '已复制' : '复制提示词' }}</button>
  </div>
</template>
<style scoped>
.doc-meta { font-size: 13px; color: var(--vp-c-text-3); margin-bottom: 16px; }
.agent-card { display: flex; justify-content: space-between; gap: 16px; align-items: center; border: 1px solid #f0d9a8; background: #fffaf0; border-radius: 12px; padding: 14px 18px; margin-bottom: 28px; }
.dark .agent-card { border-color: #5a4a22; background: #2a2415; }
.agent-card p { margin: 4px 0 0; font-size: 13px; color: var(--vp-c-text-2); }
.agent-card button { flex: none; border: 1px solid var(--vp-c-divider); background: var(--vp-c-bg); color: var(--vp-c-text-1); border-radius: 999px; padding: 8px 16px; cursor: pointer; font-size: 13px; min-height: 36px; }
@media (max-width: 640px) { .agent-card { flex-direction: column; align-items: flex-start; } }
</style>
