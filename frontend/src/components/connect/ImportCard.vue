<template>
  <section class="rounded-2xl border border-gray-200 bg-white p-5 dark:border-[#262626] dark:bg-[#171717] sm:p-6">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div class="min-w-0 max-w-[480px]">
        <h3 class="text-[15px] font-semibold text-gray-900 dark:text-white">{{ heading }}</h3>
        <p class="mt-1.5 text-sm leading-6 text-gray-500 dark:text-gray-400">
          把时雨API 作为一个服务商导入 {{ toolName }}，各 Agent 共用所选密钥、走原生接口。
        </p>
      </div>
      <button
        class="h-10 shrink-0 rounded-full bg-gray-900 px-5 text-sm font-semibold text-white transition hover:bg-gray-700 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
        @click="importWithKey"
      >导入到 {{ toolName }}</button>
    </div>
    <div v-if="!hidePicker" class="mt-4">
      <KeyPicker @update:key="ownKey = $event" />
    </div>
    <p v-if="hint" class="mt-3 text-sm text-amber-600 dark:text-amber-400">{{ hint }}</p>
    <p class="mt-4 text-[13px] leading-5 text-gray-500 dark:text-gray-400">
      浏览器询问时，请选择「打开」。还没有 {{ toolName }}？
      <a :href="downloadUrl" target="_blank" rel="noopener" class="font-medium text-gray-900 underline-offset-2 hover:underline dark:text-white">点此下载</a>
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import KeyPicker from './KeyPicker.vue'
import { buildCcSwitchDeeplink, buildMagpieDeeplink } from '@/features/connect/agents'

const props = defineProps<{
  tool: 'cc-switch' | 'magpie'
  toolName: string
  downloadUrl: string
  ccApp?: string
  agentSlug?: string
  /** 总览页用「一键导入到 X」，Agent 页用「使用 X 导入」 */
  oneClick?: boolean
  hidePicker?: boolean
  externalKey?: string | null
}>()

const heading = computed(() => props.oneClick ? `一键导入到 ${props.toolName}` : `使用 ${props.toolName} 导入`)
const ownKey = ref<string | null>(null)
const apiKey = computed(() => props.externalKey ?? ownKey.value)
const hint = ref('')

function importWithKey() {
  if (!apiKey.value) {
    hint.value = '先在上方选择一把密钥，没有就去创建，再点导入。'
    return
  }
  hint.value = ''
  const deeplink = props.tool === 'magpie'
    ? buildMagpieDeeplink(apiKey.value, props.agentSlug)
    : buildCcSwitchDeeplink(props.ccApp, apiKey.value)
  // 用真实锚点点击唤起协议（与密钥页 window.open(_self) 等价），location.href 在部分浏览器会被吞
  const a = document.createElement('a')
  a.href = deeplink
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => {
    if (document.hasFocus()) {
      hint.value = `没有唤起 ${props.toolName}，确认已安装并允许浏览器打开外部应用后重试。`
    }
  }, 1200)
}
</script>
