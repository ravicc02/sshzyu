<template>
  <section class="card p-5 sm:p-6">
    <h2 class="text-base font-semibold text-gray-900 dark:text-white">使用 {{ toolName }} 导入</h2>
    <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-gray-400">
      把时雨API 作为一个服务商导入 {{ toolName }}，各 Agent 共用所选密钥、走原生接口。浏览器弹窗时选择「打开」。
    </p>

    <div v-if="!hidePicker" class="mt-4">
      <KeyPicker ref="picker" @update:key="ownKey = $event" />
    </div>

    <div class="mt-5 flex flex-wrap items-center gap-3">
      <button
        class="rounded-full bg-gray-900 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-gray-700 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
        @click="importWithKey"
      >
        解锁密钥并导入
      </button>
      <a
        :href="deeplinkWithoutKey"
        class="rounded-full px-5 py-2.5 text-sm font-medium text-gray-700 ring-1 ring-gray-300 transition hover:bg-gray-50 dark:text-gray-200 dark:ring-gray-600 dark:hover:bg-gray-800"
      >
        先导入（稍后贴 Key）
      </a>
    </div>
    <p v-if="hint" class="mt-3 text-sm text-amber-600 dark:text-amber-400">{{ hint }}</p>
    <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
      还没有 {{ toolName }}？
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
  hidePicker?: boolean
  externalKey?: string | null
}>()

const picker = ref<InstanceType<typeof KeyPicker> | null>(null)
const ownKey = ref<string | null>(null)
const apiKey = computed(() => props.externalKey ?? ownKey.value)
const hint = ref('')

const deeplinkWithoutKey = computed(() =>
  props.tool === 'magpie' ? buildMagpieDeeplink() : buildCcSwitchDeeplink(props.ccApp)
)

function importWithKey() {
  if (!apiKey.value) {
    picker.value?.unlock()
    // unlock 同步 emit，apiKey 已更新；仍为空说明无密钥
    if (!apiKey.value) {
      hint.value = props.hidePicker ? '先在上方解锁密钥，再点导入。' : '先在上方创建或选择一把密钥，再点导入。'
      return
    }
  }
  hint.value = ''
  const url =
    props.tool === 'magpie'
      ? buildMagpieDeeplink(apiKey.value)
      : buildCcSwitchDeeplink(props.ccApp, apiKey.value)
  window.location.href = url
}

defineExpose({ apiKey })
</script>
