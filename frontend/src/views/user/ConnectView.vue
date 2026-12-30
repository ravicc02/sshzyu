<template>
  <AppLayout>
    <main class="mx-auto w-full max-w-[800px] px-4 py-8 sm:px-6">
      <!-- 头部 -->
      <header class="flex items-start gap-4">
        <div
          class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl text-lg font-bold text-white"
          :style="{ backgroundColor: accent }"
          aria-hidden="true"
        >
          {{ initial }}
        </div>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">{{ title }}</h1>
            <a
              v-if="homepage"
              :href="homepage"
              target="_blank"
              rel="noopener"
              class="text-sm text-gray-500 underline-offset-2 hover:underline dark:text-gray-400"
            >前往官网 ↗</a>
          </div>
          <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-gray-400">{{ intro }}</p>
        </div>
      </header>

      <!-- 页型 A：总览（CC Switch / magpie） -->
      <template v-if="overview">
        <div class="mt-6">
          <ImportCard
            :tool="overview.slug"
            :tool-name="overview.name"
            :download-url="overview.downloadUrl"
          />
        </div>

        <h2 class="mt-10 text-base font-semibold text-gray-900 dark:text-white">选择你的 Agent</h2>
        <div class="mt-4 grid gap-3 sm:grid-cols-2">
          <RouterLink
            v-for="agent in AGENT_GUIDES"
            :key="agent.slug"
            :to="`/connect/${agent.slug}`"
            class="card card-hover flex items-start gap-3 p-4"
          >
            <span
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl font-bold text-white"
              :style="{ backgroundColor: agent.accent }"
              aria-hidden="true"
            >{{ agent.name.charAt(0) }}</span>
            <span class="min-w-0">
              <span class="block font-medium text-gray-900 dark:text-white">{{ agent.name }}</span>
              <span class="mt-0.5 block text-sm text-gray-500 dark:text-gray-400">{{ agent.tagline }}</span>
              <span class="mt-2 block text-sm font-medium text-gray-900 dark:text-white">设置 {{ agent.name }} →</span>
            </span>
          </RouterLink>
        </div>
      </template>

      <!-- 页型 B：Agent 向导 -->
      <template v-else-if="guide">
        <!-- 第 1 步：安装 -->
        <section class="mt-8">
          <h2 class="flex items-center gap-2 text-base font-semibold text-gray-900 dark:text-white">
            <span class="flex h-6 w-6 items-center justify-center rounded-full bg-gray-900 text-xs font-bold text-white dark:bg-white dark:text-gray-900">1</span>
            安装 {{ guide.name }}
          </h2>
          <div v-if="guide.install.length > 1" class="mt-4 flex gap-2" role="tablist" aria-label="安装方式">
            <button
              v-for="(m, i) in guide.install"
              :key="m.label"
              role="tab"
              :aria-selected="installTab === i"
              class="rounded-full px-3.5 py-1.5 text-sm font-medium transition"
              :class="installTab === i
                ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900'
                : 'text-gray-600 ring-1 ring-gray-300 hover:bg-gray-50 dark:text-gray-300 dark:ring-gray-600 dark:hover:bg-gray-800'"
              @click="installTab = i"
            >{{ m.label }}</button>
          </div>
          <div class="mt-3">
            <CodeBlock
              v-if="guide.install[installTab].code"
              :title="`${guide.name} 安装命令`"
              :code="guide.install[installTab].code!"
            />
            <a
              v-else
              :href="guide.install[installTab].downloadUrl"
              target="_blank"
              rel="noopener"
              class="btn btn-primary inline-flex"
            >{{ guide.install[installTab].downloadLabel || '下载' }}</a>
          </div>
        </section>

        <!-- 第 2 步：配置密钥 -->
        <section class="mt-10">
          <h2 class="flex items-center gap-2 text-base font-semibold text-gray-900 dark:text-white">
            <span class="flex h-6 w-6 items-center justify-center rounded-full bg-gray-900 text-xs font-bold text-white dark:bg-white dark:text-gray-900">2</span>
            配置密钥
          </h2>
          <div class="card mt-4 p-5 sm:p-6">
            <KeyPicker @update:key="apiKey = $event" />
          </div>

          <div class="mt-4 flex gap-2" role="tablist" aria-label="配置方式">
            <button
              v-for="tab in configTabs"
              :key="tab.id"
              role="tab"
              :aria-selected="configTab === tab.id"
              class="rounded-full px-3.5 py-1.5 text-sm font-medium transition"
              :class="configTab === tab.id
                ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900'
                : 'text-gray-600 ring-1 ring-gray-300 hover:bg-gray-50 dark:text-gray-300 dark:ring-gray-600 dark:hover:bg-gray-800'"
              @click="configTab = tab.id"
            >{{ tab.label }}</button>
          </div>

          <div class="mt-3">
            <ImportCard
              v-if="configTab === 'cc-switch' || configTab === 'magpie'"
              :tool="configTab"
              :tool-name="configTab === 'cc-switch' ? 'CC Switch' : 'magpie'"
              :download-url="configTab === 'cc-switch'
                ? 'https://github.com/farion1231/cc-switch/releases/latest'
                : 'https://github.com/magpie-ai/magpie/releases/latest'"
              :cc-app="guide.ccApp"
              hide-picker
              :external-key="apiKey"
            />
            <template v-else>
              <CodeBlock :title="guide.manualTitle" :code="fillKey(guide.manualCode, apiKey)" />
              <p v-if="guide.manualNote" class="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">
                {{ fillKey(guide.manualNote, apiKey) }}
              </p>
            </template>
          </div>
        </section>
      </template>

      <footer class="mt-12 border-t border-gray-200 pt-5 text-sm text-gray-500 dark:border-gray-700 dark:text-gray-400">
        更完整的接入说明见
        <a href="/docs/" class="font-medium text-gray-900 underline-offset-2 hover:underline dark:text-white">时雨API 文档</a>。
      </footer>
    </main>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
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
const accent = computed(() => overview.value?.accent || guide.value?.accent || '#111827')
const initial = computed(() => title.value.charAt(0))

const installTab = ref(0)
const apiKey = ref<string | null>(null)
const configTabs = [
  { id: 'cc-switch', label: 'CC Switch 导入' },
  { id: 'magpie', label: 'magpie 导入' },
  { id: 'manual', label: '手动配置' }
] as const
const configTab = ref<(typeof configTabs)[number]['id']>('cc-switch')

watch(slug, () => {
  installTab.value = 0
  configTab.value = 'cc-switch'
  apiKey.value = null
})
</script>
