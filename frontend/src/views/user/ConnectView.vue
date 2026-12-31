<template>
  <AppLayout>
    <main class="mx-auto w-full max-w-[768px] px-4 pb-16 pt-9 sm:px-6">
      <!-- 页头 -->
      <header>
        <div class="flex items-center gap-3">
          <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-gray-100 dark:bg-[#262626]" aria-hidden="true">
            <BrandIcon :brand="slug" :size="24" />
          </span>
          <h1 class="text-[28px] font-bold leading-9 text-gray-900 dark:text-white sm:text-[30px]">{{ title }}</h1>
          <a
            v-if="homepage"
            :href="homepage"
            target="_blank"
            rel="noopener"
            class="ml-auto shrink-0 text-sm text-gray-500 underline-offset-2 hover:underline dark:text-gray-400"
          >前往官网 ↗</a>
        </div>
        <p class="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">{{ intro }}</p>

        <!-- Claude Code | Desktop 大胶囊切换 -->
        <div v-if="isClaude" class="mt-5 inline-flex h-10 items-center rounded-full bg-gray-100 p-1 dark:bg-[#262626]" role="tablist" aria-label="Claude 形态">
          <RouterLink
            v-for="c in claudeSwitch"
            :key="c.slug"
            :to="`/connect/${c.slug}`"
            role="tab"
            :aria-selected="slug === c.slug"
            class="flex h-8 items-center rounded-full px-4 text-sm font-medium transition"
            :class="slug === c.slug
              ? 'bg-white text-gray-900 shadow-sm dark:bg-[#171717] dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          >{{ c.label }}</RouterLink>
        </div>
      </header>

      <!-- 总览：CC Switch / magpie -->
      <template v-if="overview">
        <div class="mt-9">
          <ImportCard
            :tool="overview.slug"
            :tool-name="overview.name"
            :download-url="overview.downloadUrl"
            one-click
          />
        </div>

        <section class="mt-11">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">选择要接入的 Agent</h2>
          <p class="mt-1.5 text-sm leading-6 text-gray-500 dark:text-gray-400">点开任意一个，按步骤完成安装与接入。</p>
          <div class="mt-4 grid gap-3 sm:grid-cols-2">
            <RouterLink
              v-for="agent in AGENT_GUIDES"
              :key="agent.slug"
              :to="`/connect/${agent.slug}?tool=${overview.slug}`"
              class="flex h-[76px] items-center gap-3 rounded-2xl border border-gray-200 bg-white px-4 transition hover:border-gray-300 hover:shadow-sm dark:border-[#262626] dark:bg-[#171717] dark:hover:border-[#3a3a3a]"
            >
              <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-gray-100 dark:bg-[#262626]" aria-hidden="true">
                <BrandIcon :brand="agent.slug" :size="24" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block truncate text-[15px] font-medium text-gray-900 dark:text-white">{{ agent.name }}</span>
                <span class="mt-0.5 block truncate text-xs text-gray-500 dark:text-gray-400">{{ agent.tagline }}</span>
              </span>
              <span class="shrink-0 text-lg text-gray-400 dark:text-gray-500" aria-hidden="true">›</span>
            </RouterLink>
          </div>
        </section>
      </template>

      <!-- Agent 向导 -->
      <template v-else-if="guide">
        <!-- 1 安装 -->
        <section class="relative mt-11 pl-11">
          <span class="absolute left-0 top-0 flex h-6 w-6 items-center justify-center rounded-full bg-gray-900 text-xs font-bold text-white dark:bg-white dark:text-gray-900">1</span>
          <h2 class="text-base font-semibold leading-6 text-gray-900 dark:text-white">安装 {{ guide.name }}</h2>
          <div class="mt-3">
            <CodeBlock
              v-if="guide.install.some((m) => m.code)"
              :title="`${guide.name} 安装`"
              :tabs="guide.install.filter((m) => m.code).map((m) => ({ label: m.label, code: m.code! }))"
            />
            <div v-else class="flex flex-wrap gap-3">
              <a
                v-for="m in guide.install"
                :key="m.label"
                :href="m.downloadUrl"
                target="_blank"
                rel="noopener"
                class="inline-flex h-10 items-center rounded-full bg-gray-900 px-5 text-sm font-semibold text-white transition hover:bg-gray-700 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
              >{{ m.downloadLabel || m.label }}</a>
            </div>
          </div>
          <p v-if="guide.installNote" class="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">{{ guide.installNote }}</p>
        </section>

        <!-- 2 接入 -->
        <section class="relative mt-11 pl-11">
          <span class="absolute left-0 top-0 flex h-6 w-6 items-center justify-center rounded-full bg-gray-900 text-xs font-bold text-white dark:bg-white dark:text-gray-900">2</span>
          <h2 class="text-base font-semibold leading-6 text-gray-900 dark:text-white">将 {{ guide.name }} 接入时雨API</h2>
          <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">
            选择一把已创建的密钥导入，下方配置会自动填入。密钥在
            <RouterLink to="/keys" class="font-medium text-gray-900 underline-offset-2 hover:underline dark:text-white">API 密钥</RouterLink>
            中管理。
          </p>
          <div class="mt-4">
            <KeyPicker @update:key="apiKey = $event" />
          </div>

          <div
            v-if="guide.importTools.length > 1"
            class="mt-5 inline-flex h-10 items-center rounded-full bg-gray-100 p-1 dark:bg-[#262626]"
            role="tablist"
            aria-label="导入工具"
          >
            <button
              v-for="tool in guide.importTools"
              :key="tool"
              role="tab"
              :aria-selected="importTool === tool"
              class="flex h-8 items-center gap-1.5 rounded-full px-4 text-sm font-medium transition"
              :class="importTool === tool
                ? 'bg-white text-gray-900 shadow-sm dark:bg-[#171717] dark:text-white'
                : 'text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
              @click="importTool = tool"
            >
              <BrandIcon :brand="tool" :size="16" />
              {{ tool === 'cc-switch' ? 'CC Switch' : 'magpie' }}
            </button>
          </div>

          <div class="mt-4">
            <ImportCard
              :tool="importTool"
              :tool-name="importTool === 'cc-switch' ? 'CC Switch' : 'magpie'"
              :download-url="importTool === 'cc-switch'
                ? 'https://github.com/farion1231/cc-switch/releases/latest'
                : 'https://github.com/magpie-ai/magpie/releases/latest'"
              :cc-app="guide.ccApp"
              :agent-slug="guide.slug"
              hide-picker
              :external-key="apiKey"
            />
          </div>

          <!-- 或手动配置（第 2 章内子节） -->
          <h3 class="mt-9 text-[15px] font-semibold text-gray-900 dark:text-white">或手动配置</h3>
          <p class="mt-1.5 text-sm leading-6 text-gray-500 dark:text-gray-400">{{ guide.manualIntro }}</p>
          <div class="mt-3">
            <CodeBlock
              v-if="guide.manualTabs.length"
              :title="`${guide.name} 手动配置`"
              :tabs="guide.manualTabs.map((t) => ({ label: t.label, code: fillKey(t.code, apiKey) }))"
            />
            <div v-else class="overflow-hidden rounded-2xl border border-gray-200 bg-white dark:border-[#262626] dark:bg-[#171717]">
              <div
                v-for="(row, i) in guide.manualParams"
                :key="row.label"
                class="flex items-center gap-4 px-5 py-3.5"
                :class="i > 0 ? 'border-t border-gray-100 dark:border-[#262626]' : ''"
              >
                <span class="w-24 shrink-0 text-sm text-gray-500 dark:text-gray-400">{{ row.label }}</span>
                <span class="min-w-0 truncate font-mono text-[13px] text-gray-900 dark:text-white">{{ fillKey(row.value, apiKey) }}</span>
                <button
                  class="ml-auto shrink-0 rounded-full px-2.5 py-1 text-[13px] font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-[#262626] dark:hover:text-white"
                  @click="copyParam(row.value)"
                >{{ copiedParam === row.label ? '✓ 已复制' : '复制' }}</button>
              </div>
            </div>
          </div>
          <ul class="mt-3 space-y-1.5 text-sm leading-6 text-gray-500 dark:text-gray-400">
            <li v-for="note in guide.manualNotes" :key="note" class="flex gap-2">
              <span aria-hidden="true">•</span><span>{{ fillKey(note, apiKey) }}</span>
            </li>
          </ul>
        </section>

        <!-- 3 启动 -->
        <section class="relative mt-11 pl-11">
          <span class="absolute left-0 top-0 flex h-6 w-6 items-center justify-center rounded-full bg-gray-900 text-xs font-bold text-white dark:bg-white dark:text-gray-900">3</span>
          <h2 class="text-base font-semibold leading-6 text-gray-900 dark:text-white">启动 {{ guide.name }}</h2>
          <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">{{ guide.launchNote }}</p>
          <div v-if="guide.launchCode" class="mt-3">
            <CodeBlock :title="`${guide.name} 启动命令`" :tabs="[{ label: '终端', code: guide.launchCode }]" />
          </div>
          <p class="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">
            调用记录和用量在
            <RouterLink to="/usage" class="font-medium text-gray-900 underline-offset-2 hover:underline dark:text-white">查看日志</RouterLink>
            里核对。
          </p>
        </section>
      </template>

      <footer class="mt-14 border-t border-gray-200 pt-5 text-sm leading-6 text-gray-500 dark:border-[#262626] dark:text-gray-400">
        手机端或更多客户端的接入方式，见
        <a href="/docs/" class="font-medium text-gray-900 underline-offset-2 hover:underline dark:text-white">完整接入文档</a>。
      </footer>
    </main>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import BrandIcon from '@/components/common/BrandIcon.vue'
import CodeBlock from '@/components/connect/CodeBlock.vue'
import ImportCard from '@/components/connect/ImportCard.vue'
import KeyPicker from '@/components/connect/KeyPicker.vue'
import { AGENT_GUIDES, OVERVIEW_PAGES, fillKey } from '@/features/connect/agents'

const route = useRoute()
const slug = computed(() => String(route.params.slug || 'magpie'))
const overview = computed(() => OVERVIEW_PAGES.find((p) => p.slug === slug.value))
const guide = computed(() => AGENT_GUIDES.find((a) => a.slug === slug.value))

const title = computed(() => overview.value?.name || guide.value?.name || '接入指南')
const intro = computed(() => overview.value?.intro || guide.value?.intro || '')
const homepage = computed(() => overview.value?.homepage || guide.value?.homepage)
const isClaude = computed(() => slug.value === 'claude-code' || slug.value === 'claude-desktop')
const claudeSwitch = [
  { slug: 'claude-code', label: 'Claude Code' },
  { slug: 'claude-desktop', label: 'Claude Desktop' }
]

const apiKey = ref<string | null>(null)
const importTool = ref<'cc-switch' | 'magpie'>('cc-switch')
const copiedParam = ref('')
let paramTimer: ReturnType<typeof setTimeout> | undefined

async function copyParam(value: string) {
  const text = fillKey(value, apiKey.value)
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
  const row = guide.value?.manualParams?.find((r) => r.value === value)
  copiedParam.value = row?.label || ''
  clearTimeout(paramTimer)
  paramTimer = setTimeout(() => (copiedParam.value = ''), 2000)
}

watch(
  [slug, () => route.query.tool],
  () => {
    apiKey.value = null
    copiedParam.value = ''
    const q = String(route.query.tool || '')
    const tools = guide.value?.importTools || ['cc-switch', 'magpie']
    importTool.value = (q === 'cc-switch' || q === 'magpie') && tools.includes(q as 'cc-switch' | 'magpie')
      ? (q as 'cc-switch' | 'magpie')
      : tools[0]
  },
  { immediate: true }
)
</script>
