import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlazaGroupSection from '../PlazaGroupSection.vue'
import PlazaModelPricingTable from '../PlazaModelPricingTable.vue'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: null })
}))

function ladderModel(tiers: number): PlazaModel {
  const intervals = Array.from({ length: tiers }, (_, i) => ({
    min_tokens: i * 272000,
    max_tokens: i === tiers - 1 ? null : (i + 1) * 272000,
    tier_label: '',
    input_price: 5e-6,
    output_price: 3e-5,
    cache_write_price: null,
    cache_read_price: null,
    per_request_price: null
  }))
  return {
    name: 'gpt-5.6-sol',
    platform: 'openai',
    pricing: {
      billing_mode: 'token',
      input_price: 5e-6,
      output_price: 3e-5,
      cache_write_price: null,
      cache_read_price: null,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: []
    },
    official_pricing: {
      input_price: 5e-6,
      output_price: 3e-5,
      cache_write_price: null,
      cache_read_price: null,
      intervals
    }
  }
}

function group(overrides: Partial<ModelPlazaGroup> = {}): ModelPlazaGroup {
  return {
    id: 1,
    name: 'g',
    description: '',
    platform: 'openai',
    subscription_type: 'standard',
    rate_multiplier: 1,
    peak_rate_enabled: false,
    peak_start: '',
    peak_end: '',
    peak_rate_multiplier: 1,
    is_exclusive: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    long_context_pricing_enabled: true,
    models: [ladderModel(2)],
    ...overrides
  }
}

function mountSection(g: ModelPlazaGroup) {
  return mount(PlazaGroupSection, {
    props: { group: g },
    global: {
      stubs: {
        GroupBadge: true,
        Icon: true,
        PlazaModelPricingTable: true
      }
    }
  })
}

const NOTE = 'modelPlaza.detail.longContextDisabledNote'

describe('PlazaGroupSection 模型卡片', () => {
  it('默认展示分组的完整模型清单，并在点击后展开价格表', async () => {
    const wrapper = mountSection(group({ rate_multiplier: 0.5 }))

    expect(wrapper.text()).toContain('gpt-5.6-sol')
    expect(wrapper.text()).toContain('$5.00')
    expect(wrapper.text()).toContain('$2.50')
    expect(wrapper.findComponent(PlazaModelPricingTable).exists()).toBe(false)

    await wrapper.get('button').trigger('click')
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('true')
    expect(wrapper.findComponent(PlazaModelPricingTable).exists()).toBe(true)
  })

  it('uses the channel rate instead of a model override or group default', () => {
    const model = ladderModel(1)
    model.name = 'kimi-k3.1-pro'
    model.platform = 'kimi'
    model.rate_multiplier = 0.2
    const wrapper = mountSection(group({ platform: 'composite', rate_multiplier: 0.4, channel_rate_multipliers: { kimi: 0.8 }, models: [model] }))

    expect(wrapper.text()).toContain('¥4.00')
    expect(wrapper.text()).toContain('¥24.00')
    expect(wrapper.text()).not.toContain('¥1.00')
  })

  it('ignores model rate overrides for non-composite groups', () => {
    const model = ladderModel(1)
    model.rate_multiplier = 0.8
    const wrapper = mountSection(group({ platform: 'openai', rate_multiplier: 0.5, models: [model] }))

    expect(wrapper.text()).toContain('$2.50')
    expect(wrapper.text()).not.toContain('$4.00')
  })

  it('groups composite models by provider with their channel rates', () => {
    const deepseek = ladderModel(1)
    deepseek.name = 'deepseek-v4.1-flash'
    deepseek.platform = 'deepseek'
    deepseek.rate_multiplier = 0.4
    const kimi = ladderModel(1)
    kimi.name = 'kimi-k3.1-pro'
    kimi.platform = 'kimi'
    kimi.rate_multiplier = 0.8
    const wrapper = mountSection(group({ platform: 'composite', channel_rate_multipliers: { deepseek: 0.4, kimi: 0.8 }, models: [deepseek, kimi] }))

    const text = wrapper.text()
    expect(text).toContain('DeepSeek')
    expect(text).toContain('Kimi')
    expect(text).toContain('modelPlaza.card.providerRate')
    expect(text.indexOf('DeepSeek')).toBeLessThan(text.indexOf('Kimi'))
  })

  it('uses the API route target to show an explicit mapping arrow', () => {
    const model = ladderModel(1)
    model.name = 'gpt-6-luna'
    model.route_target = 'gpt-6-sol'
    const wrapper = mountSection(group({ models: [model] }))

    expect(wrapper.text()).toContain('gpt-6-luna')
    expect(wrapper.text()).toContain('gpt-6-sol')
    expect(wrapper.get('[aria-label="modelPlaza.card.routesTo"]').exists()).toBe(true)
  })
})

describe('PlazaGroupSection 路由示意隐藏', () => {
  it.each([
    ['gpt-6-luna', 'gpt-6.2-sol'],
    ['gpt-6.1-terra', 'gpt-6.2-sol'],
  ])('hides the %s -> %s route hint without hiding the model', (name, target) => {
    const model = ladderModel(1)
    model.name = name
    model.route_target = target
    const wrapper = mountSection(group({ models: [model] }))

    expect(wrapper.text()).toContain(name)
    expect(wrapper.text()).not.toContain(target)
    expect(wrapper.find('[aria-label="modelPlaza.card.routesTo"]').exists()).toBe(false)
  })

  it('still shows other explicit route hints', () => {
    const model = ladderModel(1)
    model.name = 'gpt-6.1-sol'
    model.route_target = 'gpt-6.2-sol'
    const wrapper = mountSection(group({ models: [model] }))

    expect(wrapper.text()).toContain('gpt-6.2-sol')
    expect(wrapper.find('[aria-label="modelPlaza.card.routesTo"]').exists()).toBe(true)
  })
})

describe('PlazaGroupSection 长上下文说明', () => {
  it('分组关闭阶梯且组内有官方阶梯模型时展开后显示说明', async () => {
    const wrapper = mountSection(group({ long_context_pricing_enabled: false }))
    await wrapper.get('button').trigger('click')
    expect(wrapper.text()).toContain(NOTE)
  })

  it('分组开启阶梯时不显示', () => {
    const wrapper = mountSection(group({ long_context_pricing_enabled: true }))
    expect(wrapper.text()).not.toContain(NOTE)
  })

  it('分组关闭但没有官方阶梯模型时不显示', async () => {
    const wrapper = mountSection(
      group({ long_context_pricing_enabled: false, models: [ladderModel(1)] })
    )
    await wrapper.get('button').trigger('click')
    expect(wrapper.text()).not.toContain(NOTE)
  })

  it('旧后端缺少开关字段时不显示', () => {
    const g = group()
    delete (g as Partial<ModelPlazaGroup>).long_context_pricing_enabled
    const wrapper = mountSection(g)
    expect(wrapper.text()).not.toContain(NOTE)
  })
})

describe('PlazaGroupSection 高峰配置传递', () => {
  it('分组启用高峰时把窗口描述与倍率传给价格表', async () => {
    const wrapper = mountSection(
      group({
        subscription_type: 'subscription',
        peak_rate_enabled: true,
        peak_start: '14:00',
        peak_end: '18:00',
        peak_rate_multiplier: 1.5
      })
    )
    await wrapper.get('button').trigger('click')
    const table = wrapper.findComponent(PlazaModelPricingTable)
    // appStore mock 无 server_utc_offset,窗口描述不带时区标注
    expect(table.props('peakWindow')).toBe('14:00-18:00 ×1.5')
    expect(table.props('peakRateMultiplier')).toBe(1.5)
  })

  it('分组未启用高峰时窗口描述为空串', async () => {
    const wrapper = mountSection(group())
    await wrapper.get('button').trigger('click')
    expect(wrapper.findComponent(PlazaModelPricingTable).props('peakWindow')).toBe('')
  })
})
