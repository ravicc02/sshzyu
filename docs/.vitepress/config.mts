import { defineConfig } from 'vitepress'

export default defineConfig({
  lang: 'zh-CN',
  title: '时雨API 文档',
  description: '时雨API 接入文档：统一大模型网关，GPT / Claude / Gemini / 国产模型。',
  base: '/docs/',
  cleanUrls: true,
  srcExclude: [
    'content.md',
    'image/content.md',
    'video/content.md',
    'ASYNC_IMAGE_TASKS.md',
    'COMPOSITE_GROUPS.md',
    'legal/**',
    'node_modules/**',
    'README.md'
  ],
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/docs/sshzyu-mark.svg' }],
    ['meta', { name: 'theme-color', content: '#0071e3' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'SSHZYU 文档' }],
    ['meta', { property: 'og:description', content: 'SSHZYU AI API 接入文档：API 文档、生图、视频与 Skills。' }]
  ],
  themeConfig: {
    logo: { light: '/sshzyu-mark.svg', dark: '/sshzyu-mark-dark.svg' },
    siteTitle: '时雨API 文档',
    nav: [
      { text: '开始使用', link: '/' },
      { text: 'API 指南', link: '/guide/auth' },
      { text: '图像与视频', link: '/image/' },
      { text: '模型接入', link: '/guide/connect/cc-switch' },
      { text: '密钥与账号', link: '/guide/keys' },
      { text: 'API 参考', link: '/ref/chat' },
      { text: '控制台', link: 'https://sshzyu.com/keys' }
    ],
    sidebar: [
      { text: '开始使用 · 3', collapsed: false, items: [
        { text: '快速开始', link: '/' },
        { text: '模型与价格', link: '/guide/pricing' },
        { text: '常见问题', link: '/guide/faq' } ] },
      { text: 'API 指南 · 2', collapsed: false, items: [
        { text: '认证', link: '/guide/auth' },
        { text: '错误与重试', link: '/guide/errors' } ] },
      { text: '图像与视频 · 3', collapsed: false, items: [
        { text: '生图接口', link: '/image/' },
        { text: '视频接口', link: '/video/' },
        { text: '媒体任务', link: '/guide/media' } ] },
      { text: '模型接入 · 8', collapsed: false, items: [
        { text: 'CC Switch', link: '/guide/connect/cc-switch' },
        { text: 'magpie', link: '/guide/connect/magpie' },
        { text: 'Claude Code / Desktop', link: '/guide/connect/claude-code' },
        { text: 'Codex', link: '/guide/connect/codex' },
        { text: 'DeepSeek Harness', link: '/guide/connect/deepseek-harness' },
        { text: 'pi', link: '/guide/connect/pi' },
        { text: '视觉与长文本', link: '/guide/vision' },
        { text: 'Skills 安装', link: '/skills/' } ] },
      { text: '密钥与账号 · 2', collapsed: false, items: [
        { text: '创建与管理密钥', link: '/guide/keys' },
        { text: '用量与计费', link: '/guide/billing' } ] },
      { text: 'API 参考 · 10', collapsed: false, items: [
        { text: 'Chat Completions', link: '/ref/chat' },
        { text: 'Responses', link: '/ref/responses' },
        { text: 'Messages', link: '/ref/messages' },
        { text: 'Gemini', link: '/ref/gemini' },
        { text: 'Embeddings', link: '/ref/embeddings' },
        { text: 'Images', link: '/ref/images' },
        { text: 'Videos', link: '/ref/videos' },
        { text: '语音 TTS / STT', link: '/ref/voice' },
        { text: 'Web Search', link: '/ref/search' },
        { text: 'Models 与用量', link: '/ref/models' } ] }
    ],
    outline: { level: [2, 3], label: '本页目录' },
    search: {
      provider: 'local',
      options: {
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            displayDetails: '显示详情',
            resetButtonTitle: '清除搜索',
            backButtonTitle: '返回',
            noResultsText: '没有找到相关结果',
            footer: {
              selectText: '选择',
              selectKeyAriaLabel: '回车',
              navigateText: '切换',
              navigateUpKeyAriaLabel: '上箭头',
              navigateDownKeyAriaLabel: '下箭头',
              closeText: '关闭',
              closeKeyAriaLabel: 'Esc'
            }
          }
        }
      }
    },
    docFooter: { prev: '上一篇', next: '下一篇' },
    darkModeSwitchLabel: '深色模式',
    lightModeSwitchTitle: '切换到浅色模式',
    darkModeSwitchTitle: '切换到深色模式',
    sidebarMenuLabel: '目录',
    returnToTopLabel: '回到顶部',
    lastUpdated: { text: '最后更新' },
    footer: {
      copyright: '时雨API · sshzyu.com'
    }
  },
  markdown: {
    lineNumbers: true
  }
})
