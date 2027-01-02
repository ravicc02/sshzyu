<template>
  <section
    class="overflow-hidden rounded-2xl border bg-white shadow-card transition-shadow hover:shadow-lg dark:bg-dark-800/50"
    :class="[platformBorderStrongClass(group.platform)]"
  >
    <header class="group/header relative px-5 pb-5 pt-5 sm:px-6">
        <div class="absolute inset-x-0 top-0 h-1" :class="platformAccentBarClass(group.platform)"></div>
        <div class="flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <GroupBadge
                :name="group.name"
                :platform="group.platform as GroupPlatform"
                :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
                :rate-multiplier="group.rate_multiplier"
                :user-rate-multiplier="group.user_rate_multiplier ?? null"
                :peak-rate-enabled="group.peak_rate_enabled"
                :peak-start="group.peak_start"
                :peak-end="group.peak_end"
                :peak-rate-multiplier="group.peak_rate_multiplier"
                :show-rate="!retail"
                :always-show-rate="!retail"
              />
              <span
                v-if="group.is_exclusive"
                class="inline-flex items-center gap-1 rounded-md bg-purple-50 px-2 py-0.5 text-xs font-medium text-purple-600 dark:bg-purple-900/20 dark:text-purple-400"
              >
                <Icon name="shield" size="xs" class="h-3 w-3" />
                {{ t('modelPlaza.badges.exclusive') }}
              </span>
              <span
                v-if="group.subscription_type === 'subscription'"
                class="inline-flex items-center rounded-md bg-violet-50 px-2 py-0.5 text-xs font-medium text-violet-600 dark:bg-violet-900/20 dark:text-violet-400"
              >
                {{ t('modelPlaza.badges.subscription') }}
              </span>
            </div>
            <p v-if="group.description" class="mt-3 max-w-3xl text-sm leading-6 text-gray-500 dark:text-dark-400">
              {{ group.description }}
            </p>
            <div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-gray-500 dark:text-dark-400">
              <span class="inline-flex items-center gap-1.5 font-semibold text-gray-700 dark:text-dark-200">
                <Icon name="cube" size="xs" class="h-3.5 w-3.5" />
                {{ t('modelPlaza.card.modelCount', { count: group.models.length }) }}
              </span>
              <span v-if="!retail && discountLabel" class="inline-flex items-center gap-1 font-semibold text-emerald-600 dark:text-emerald-400">
                <Icon name="trendingUp" size="xs" class="h-3.5 w-3.5 rotate-180" />
                {{ discountLabel }}
              </span>
              <span v-if="peakNote" class="inline-flex items-center gap-1 text-amber-600 dark:text-amber-400">
                <Icon name="clock" size="xs" class="h-3.5 w-3.5" />
                {{ peakNote }}
              </span>
            </div>
          </div>
          <button
            type="button"
            class="inline-flex shrink-0 items-center gap-2 self-start rounded-lg bg-gray-50 px-3 py-2 text-xs font-semibold text-gray-600 transition-colors hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:bg-dark-900/60 dark:text-dark-300 dark:hover:bg-dark-900"
            :aria-expanded="expanded"
            @click="expanded = !expanded"
          >
            {{ expanded ? t('modelPlaza.card.hidePricing') : t('modelPlaza.card.showPricing') }}
            <Icon :name="expanded ? 'chevronUp' : 'chevronDown'" size="sm" class="h-4 w-4" />
          </button>
        </div>

        <!-- 始终先展示模型清单；按需展开逐项定价。 -->
        <div class="mt-5 space-y-4">
          <section
            v-for="(bucket, bucketIndex) in modelBuckets"
            :key="bucket.key"
            :class="bucket.isProvider && bucketIndex > 0 ? 'border-t border-gray-100 pt-4 dark:border-dark-700/60' : ''"
          >
            <div v-if="bucket.isProvider" class="mb-3 flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <span class="flex items-center gap-2 text-sm font-semibold text-gray-800 dark:text-gray-100">
                <PlatformIcon :platform="bucket.platform as GroupPlatform" size="sm" />
                {{ platformLabel(bucket.platform) }}
              </span>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ t('modelPlaza.card.providerModelCount', { count: bucket.models.length }) }}
              </span>
              <span
                v-if="!retail && bucket.rate != null"
                class="rounded-md bg-primary-50 px-2 py-0.5 font-mono text-xs font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
              >
                {{ t('modelPlaza.card.providerRate', { rate: bucket.rate }) }}
              </span>
            </div>
            <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
              <span
                v-for="model in bucket.models"
                :key="`${model.platform}:${model.name}`"
                class="min-w-0 rounded-xl border border-gray-200 bg-gray-50/70 p-3 transition-colors group-hover/header:border-gray-300 group-hover/header:bg-white dark:border-dark-700 dark:bg-dark-900/50 dark:group-hover/header:border-dark-600 dark:group-hover/header:bg-dark-900"
              >
                <span class="flex min-w-0 items-center justify-between gap-2 font-mono text-xs font-medium text-gray-700 dark:text-dark-200">
                  <span class="flex min-w-0 items-center gap-1.5">
                    <PlatformIcon :platform="model.platform as GroupPlatform" size="xs" />
                    <span class="break-all">{{ model.name }}</span>
                  </span>
                  <span
                    v-if="showRouteTarget(model)"
                    class="inline-flex min-w-0 shrink-0 items-center gap-1 rounded-md bg-primary-50 px-1.5 py-0.5 text-[10px] font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                    :aria-label="t('modelPlaza.card.routesTo', { target: model.route_target })"
                  >
                    <Icon name="arrowRight" size="xs" class="h-3 w-3 shrink-0" />
                    <span class="break-all">{{ model.route_target }}</span>
                  </span>
                </span>
                <span v-if="model.sale_items?.length" class="mt-2 block pl-5 text-xs leading-5 text-gray-700 dark:text-dark-200">
                  {{ retailText(model.sale_items[0]) }}
                  <span v-if="model.sale_items.length > 1" class="ml-1 text-gray-500 dark:text-dark-400">共 {{ model.sale_items.length }} 档</span>
                </span>
                <span v-else-if="previewPrice(model)" class="mt-2 grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-2 gap-y-1 pl-5">
                  <span class="text-[10px] text-gray-400 dark:text-dark-500">{{ t('modelPlaza.card.basePrice') }}</span>
                  <span class="break-words font-mono text-[11px] text-gray-400 dark:text-dark-500" :class="previewRate(model) === 1 ? '' : 'line-through'">{{ previewPrice(model)!.standard }}</span>
                  <span class="text-[10px] font-semibold text-gray-500 dark:text-dark-400">{{ t('modelPlaza.card.paidPrice') }}</span>
                  <span class="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-1">
                    <strong class="break-words font-mono text-sm font-bold" :class="previewRate(model) < 1 ? 'text-emerald-600 dark:text-emerald-400' : previewRate(model) > 1 ? 'text-amber-700 dark:text-amber-300' : 'text-gray-700 dark:text-dark-200'">{{ previewPrice(model)!.paid }}</strong>
                    <span v-if="previewRate(model) !== 1" class="rounded-md px-1.5 py-0.5 text-[10px] font-semibold" :class="previewRate(model) < 1 ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' : 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'">{{ discountFor(model) }}</span>
                  </span>
                </span>
              </span>
            </div>
          </section>
        </div>
    </header>

    <Transition name="plaza-details">
      <div v-if="expanded" class="border-t border-gray-100 dark:border-dark-700/60">
        <div v-if="retail" class="divide-y divide-gray-100 px-5 py-2 text-sm dark:divide-dark-700">
          <div v-for="model in group.models" :key="model.platform+':'+model.name" class="space-y-1 py-3">
            <strong class="break-all">{{ model.name }}</strong>
            <p v-for="item in model.sale_items" :key="item.unit+':'+item.spec" class="break-words tabular-nums text-gray-600 dark:text-dark-300">{{ retailText(item) }}</p>
          </div>
        </div>
        <div v-else class="flex flex-wrap items-center justify-between gap-2 bg-gray-50/70 px-5 py-3 text-xs text-gray-500 dark:bg-dark-900/30 dark:text-dark-400 sm:px-6">
          <span class="font-medium">{{ t('modelPlaza.card.pricingHint') }}</span>
          <span>
            {{ hasChannelRateOverrides
              ? t('modelPlaza.card.defaultRate', { rate: effectiveRate })
              : t('modelPlaza.card.standardRate', { rate: effectiveRate }) }}
          </span>
        </div>
        <div v-if="!retail" class="px-0 pb-1 pt-1">
          <PlazaModelPricingTable
            v-if="group.models.length > 0"
            :models="group.models"
            :platform="group.platform"
            :rate-multiplier="group.rate_multiplier"
            :user-rate-multiplier="group.user_rate_multiplier ?? null"
            :channel-rate-multipliers="group.channel_rate_multipliers ?? {}"
            :image-rate-independent="group.image_rate_independent"
            :image-rate-multiplier="group.image_rate_multiplier"
            :video-rate-independent="group.video_rate_independent === true"
            :video-rate-multiplier="group.video_rate_multiplier ?? 1"
            :peak-window="peakWindow"
            :peak-rate-multiplier="group.peak_rate_multiplier"
          />
          <p v-else class="px-5 py-4 text-center text-sm text-gray-400 dark:text-dark-500">
            {{ t('modelPlaza.detail.noModels') }}
          </p>
        </div>
        <p
          v-if="longContextNote"
          class="flex items-center gap-1 px-5 pb-4 text-xs text-gray-500 dark:text-dark-400 sm:px-6"
        >
          <Icon name="infoCircle" size="xs" class="h-3 w-3" />
          {{ longContextNote }}
        </p>
      </div>
    </Transition>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup, StorefrontPrice } from '@/api/modelPlaza'
import type { GroupPlatform, SubscriptionType } from '@/types'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { formatScaled, type PriceCurrency } from '@/utils/pricing'
import {
  BILLING_MODE_IMAGE,
  BILLING_MODE_TOKEN,
  BILLING_MODE_VIDEO,
  VIDEO_TOKEN_NO_REFERENCE_LABEL,
  VIDEO_TOKEN_WITH_REFERENCE_LABEL,
  isVideoTokenReferenceLabel,
  type BillingMode,
} from '@/constants/channel'
import { platformAccentBarClass, platformBorderStrongClass, platformLabel } from '@/utils/platformColors'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  group: ModelPlazaGroup
}>()

const { t } = useI18n()
const appStore = useAppStore()
const expanded = ref(false)
const retail = computed(() => props.group.models.some(m => m.sale_items?.length))
const tokenLabels: Record<string, string> = { input: '输入', output: '输出', cacheRead: '缓存读取', cacheWrite: '缓存写入', imageInput:'图片输入', imageOutput:'图片输出' }
function retailText(item: StorefrontPrice) {
  const spec = item.spec === VIDEO_TOKEN_WITH_REFERENCE_LABEL ? '带参考视频' : item.spec === VIDEO_TOKEN_NO_REFERENCE_LABEL ? '无参考视频' : item.spec
  const prefix = spec ? spec + ' · ' : ''
  if (item.unit === 'token') {
    const parts = Object.entries(item.token_prices ?? {}).map(([key, value]) => (tokenLabels[key] ?? key) + ' $' + value)
    return prefix + '每百万 Token · ' + parts.join(' · ')
  }
  return prefix + '$' + item.price + ' / ' + ({image:'张',request:'次',second:'秒'})[item.unit]
}

/**
 * 右侧“指向目标模型”示意：gpt-6-luna / gpt-6.1-terra 指向 gpt-6.2-sol
 * 的示意不展示（仅隐藏展示，不改任何模型映射）；其余显式映射照常展示。
 */
const HIDDEN_ROUTE_TARGETS: Record<string, string> = {
  'gpt-6-luna': 'gpt-6.2-sol',
  'gpt-6.1-terra': 'gpt-6.2-sol',
}

function showRouteTarget(model: ModelPlazaGroup['models'][number]): boolean {
  if (!model.route_target || model.route_target === model.name) return false
  return HIDDEN_ROUTE_TARGETS[model.name] !== model.route_target
}

const isCompositeGroup = computed(() => props.group.platform === 'composite')
const effectiveRate = computed(() => props.group.user_rate_multiplier ?? props.group.rate_multiplier)
const hasChannelRateOverrides = computed(() =>
  isCompositeGroup.value && Object.keys(props.group.channel_rate_multipliers ?? {}).length > 0
)

interface ModelBucket {
  key: string
  platform: string
  models: ModelPlazaGroup['models']
  rate: number | null
  isProvider: boolean
}

const modelBuckets = computed<ModelBucket[]>(() => {
  if (!isCompositeGroup.value) {
    return [{ key: 'all', platform: props.group.platform, models: props.group.models, rate: null, isProvider: false }]
  }
  const byProvider = new Map<string, ModelPlazaGroup['models']>()
  for (const model of props.group.models) {
    const bucket = byProvider.get(model.platform)
    if (bucket) bucket.push(model)
    else byProvider.set(model.platform, [model])
  }
  return [...byProvider.entries()].map(([platform, models]) => {
    const rate = props.group.channel_rate_multipliers?.[platform] ?? effectiveRate.value
    return {
      key: platform,
      platform,
      models,
      rate,
      isProvider: true,
    }
  })
})

interface PreviewPrice {
  standard: string
  paid: string
}

function previewRate(model: ModelPlazaGroup['models'][number]): number {
  const rate = modelRate(model)
  return Math.round(rate * 1000) / 1000
}

function previewPrice(model: ModelPlazaGroup['models'][number]): PreviewPrice | null {
  const pricing = model.pricing
  if (!pricing) return null
  const rate = previewRate(model)
  const scale = billingMode(model) === BILLING_MODE_TOKEN ? 1_000_000 : 1
  const unit = t(billingMode(model) === BILLING_MODE_TOKEN ? 'modelPlaza.table.unitPerMillionShort' : modelUnitKey(model))

  if (pricing.billing_mode === BILLING_MODE_TOKEN) {
    const videoTokenIntervals = videoTokenReferenceIntervals(model)
    if (videoTokenIntervals.length > 0) {
      const describe = (scalePrice: boolean) => videoTokenIntervals
        .map((interval) => {
          const label = interval.tier_label === VIDEO_TOKEN_WITH_REFERENCE_LABEL
            ? t('modelPlaza.table.videoWithReference')
            : t('modelPlaza.table.videoNoReference')
          const raw = interval.output_price ?? 0
          return `${label} ${formatPrice(scalePrice ? raw * rate : raw, scale, model)}`
        })
        .join(' · ')
      return {
        standard: `${describe(false)} ${unit}`,
        paid: `${describe(true)} ${unit}`,
      }
    }
    if (pricing.input_price == null && pricing.output_price == null) return null
    const values = [
      [t('modelPlaza.table.inputShort'), pricing.input_price],
      [t('modelPlaza.table.outputShort'), pricing.output_price]
    ] as const
    return {
      standard: values.filter(([, price]) => price != null).map(([label, price]) => `${label} ${formatPrice(price ?? 0, scale, model)}`).join(' · ') + ` ${unit}`,
      paid: values.filter(([, price]) => price != null).map(([label, price]) => `${label} ${formatPrice((price ?? 0) * rate, scale, model)}`).join(' · ') + ` ${unit}`
    }
  }

  if (pricing.billing_mode === BILLING_MODE_VIDEO) {
    const intervals = (pricing.intervals ?? []).filter(
      interval => interval.per_request_price != null
    )
    if (intervals.length > 0) {
      const order = ['480p', '720p', '768p', '1080p', '2k', '4k']
      const rank = (label?: string) => {
        const index = order.indexOf((label ?? '').trim().toLowerCase())
        return index === -1 ? order.length : index
      }
      intervals.sort((a, b) => rank(a.tier_label) - rank(b.tier_label))
      return {
        standard: `${intervals
          .map(interval => `${interval.tier_label || '—'} ${formatPrice(interval.per_request_price ?? 0, 1, model)}`)
          .join(' · ')} ${unit}`,
        paid: `${intervals
          .map(interval => `${interval.tier_label || '—'} ${formatPrice((interval.per_request_price ?? 0) * rate, 1, model)}`)
          .join(' · ')} ${unit}`
      }
    }
    if (pricing.per_request_price == null) return null
    return {
      standard: `${formatPrice(pricing.per_request_price, 1, model)} ${unit}`,
      paid: `${formatPrice(pricing.per_request_price * rate, 1, model)} ${unit}`
    }
  }
  const raw = pricing.intervals?.find((interval) => interval.per_request_price != null)?.per_request_price ?? pricing.per_request_price
  if (raw == null) return null
  return {
    standard: `${formatPrice(raw, scale, model)} ${unit}`,
    paid: `${formatPrice(raw * rate, scale, model)} ${unit}`
  }
}

function modelUnitKey(model: ModelPlazaGroup['models'][number]): string {
  const mode = billingMode(model)
  if (mode === BILLING_MODE_IMAGE) return 'modelPlaza.table.perUnitImage'
  if (mode === BILLING_MODE_VIDEO) return 'modelPlaza.table.perUnitSecond'
  return 'modelPlaza.table.perUnitRequest'
}

function hasIndependentRate(model: ModelPlazaGroup['models'][number]): boolean {
  const mode = billingMode(model)
  return (mode === BILLING_MODE_IMAGE && props.group.image_rate_independent) ||
    ((mode === BILLING_MODE_VIDEO || isVideoTokenPricing(model)) && props.group.video_rate_independent === true)
}

function discountFor(model: ModelPlazaGroup['models'][number]): string {
  if (hasIndependentRate(model)) return t('modelPlaza.card.independentRate')
  const rate = previewRate(model)
  const percent = Math.round(Math.abs(1 - rate) * 100)
  return rate < 1
    ? t('modelPlaza.card.discount', { percent })
    : t('modelPlaza.card.surcharge', { percent })
}

const CN_PROVIDER_PLATFORMS = new Set(['deepseek', 'zhipu', 'kimi', 'minimax'])

function currencyFor(model: ModelPlazaGroup['models'][number]): PriceCurrency {
  return CN_PROVIDER_PLATFORMS.has(model.platform.toLowerCase()) ? 'cny' : 'usd'
}

function formatPrice(value: number, scale: number, model: ModelPlazaGroup['models'][number]): string {
  return formatScaled(value, scale, 2, currencyFor(model))
}

const discountLabel = computed(() => {
  const rates = props.group.models
    .filter((model) => previewPrice(model) != null)
    .map((model) => previewRate(model))
  if (rates.length === 0 || new Set(rates).size !== 1) return ''
  const rate = rates[0]
  if (!Number.isFinite(rate) || rate === 1) return ''
  const percent = Math.round(Math.abs(1 - rate) * 100)
  return rate < 1
    ? t('modelPlaza.card.discount', { percent })
    : t('modelPlaza.card.surcharge', { percent })
})

function billingMode(model: ModelPlazaGroup['models'][number]): BillingMode {
  return (model.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode
}

function modelRate(model: ModelPlazaGroup['models'][number]): number {
  if (model.sale_items?.length) return 1
  const mode = billingMode(model)
  if (mode === BILLING_MODE_IMAGE && props.group.image_rate_independent) return props.group.image_rate_multiplier ?? 1
  if ((mode === BILLING_MODE_VIDEO || isVideoTokenPricing(model)) && props.group.video_rate_independent) {
    return props.group.video_rate_multiplier ?? 1
  }
  return (isCompositeGroup.value ? props.group.channel_rate_multipliers?.[model.platform] : undefined) ?? effectiveRate.value
}

function videoTokenReferenceIntervals(model: ModelPlazaGroup['models'][number]) {
  return (model.pricing?.intervals ?? [])
    .filter(interval =>
      isVideoTokenReferenceLabel(interval.tier_label) && interval.output_price != null
    )
    .sort((a, b) => {
      if (a.tier_label === b.tier_label) return 0
      return a.tier_label === VIDEO_TOKEN_NO_REFERENCE_LABEL ? -1 : 1
    })
}

function isVideoTokenPricing(model: ModelPlazaGroup['models'][number]): boolean {
  return billingMode(model) === BILLING_MODE_TOKEN && videoTokenReferenceIntervals(model).length > 0
}

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder ? t('modelPlaza.detail.longContextDisabledNote') : ''
})
</script>

<style scoped>
.plaza-details-enter-active,
.plaza-details-leave-active {
  overflow: hidden;
  transition: opacity 180ms ease, transform 180ms ease;
}

.plaza-details-enter-from,
.plaza-details-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

@media (prefers-reduced-motion: reduce) {
  .plaza-details-enter-active,
  .plaza-details-leave-active {
    transition: none;
  }
}
</style>
