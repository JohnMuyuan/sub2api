import { defaultPlazaCurrencySettings } from '@/utils/plazaCurrency'
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import PlazaGroupSection from '../PlazaGroupSection.vue'
import PlazaModelCard from '../PlazaModelCard.vue'
import PlazaModelDetailDrawer from '../PlazaModelDetailDrawer.vue'
import type { ModelPlazaResponse } from '@/api/modelPlaza'
import zh from '@/i18n/locales/zh/dashboard'
import en from '@/i18n/locales/en/dashboard'
import zhCommon from '@/i18n/locales/zh/common'
import enCommon from '@/i18n/locales/en/common'
import zhLanding from '@/i18n/locales/zh/landing'
import enLanding from '@/i18n/locales/en/landing'

vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAuthenticated: false }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: {}, showSuccess: vi.fn(), showError: vi.fn() }) }))

const sampleModel = {
  name: 'deepseek-chat',
  platform: 'deepseek',
  pricing: {
    billing_mode: 'token' as const,
    input_price: 2.8e-7,
    output_price: 4.2e-7,
    cache_write_price: null,
    cache_read_price: 2.8e-8,
    image_input_price: null,
    image_output_price: null,
    per_request_price: null,
    intervals: []
  },
  official_pricing: null
}

const response: ModelPlazaResponse = {
  description: '', usd_to_cny_rate: 7, currency: defaultPlazaCurrencySettings(),
  groups: [
    {
      id: 1, name: 'Demo', description: '', platform: 'deepseek', subscription_type: 'standard', rate_multiplier: 0.5,
      peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1, is_exclusive: false,
      image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false, video_rate_multiplier: 1,
      long_context_pricing_enabled: false, models: [sampleModel]
    },
    {
      id: 2, name: 'Backup', description: '', platform: 'deepseek', subscription_type: 'standard', rate_multiplier: 1,
      peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1, is_exclusive: false,
      image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false, video_rate_multiplier: 1,
      long_context_pricing_enabled: false, models: [sampleModel]
    }
  ]
}

function render(data = response, locale = 'zh') {
  return mount(ModelPlazaContent, {
    props: { response: data, loading: false },
    global: {
      plugins: [createI18n({
        legacy: false,
        locale,
        messages: {
          zh: { ...zh, ...zhCommon, ...zhLanding },
          en: { ...en, ...enCommon, ...enLanding }
        }
      })],
      stubs: {
        PlazaGroupSection: true,
        PlazaModelDetailDrawer: true,
        PlatformIcon: true,
        Icon: true
      }
    }
  })
}

describe('ModelPlazaContent currency selection and card-first layout', () => {
  it.each(['zh', 'en'])('defaults to aggregated cards, applies site settings to table groups, and exposes the basis in %s', async locale => {
    const wrapper = render(response, locale)
    expect(wrapper.find('[data-testid="plaza-view-cards"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="plaza-currency"]').text()).toContain('1 USD = 7.00 CNY')
    expect(wrapper.findAllComponents(PlazaModelCard)).toHaveLength(1)
    expect(wrapper.findComponent(PlazaGroupSection).exists()).toBe(false)

    await wrapper.find('[data-testid="plaza-view-table"]').trigger('click')
    expect(wrapper.findComponent(PlazaGroupSection).props('priceDisplay')).toEqual({ usdToCny: 7, settings: response.currency })

    const settings = { ...defaultPlazaCurrencySettings(), customer_currency: 'CNY' as const, wallet_currency: 'CNY' as const }
    await wrapper.setProps({ response: { ...response, usd_to_cny_rate: 7.2, currency: settings } })
    expect(wrapper.findComponent(PlazaGroupSection).props('priceDisplay')).toEqual({ usdToCny: 7.2, settings })
    expect(wrapper.text()).toContain('CNY')
    wrapper.unmount()
  })

  it('opens the model detail drawer when clicking a model card', async () => {
    const wrapper = render(response, 'zh')
    const card = wrapper.findComponent(PlazaModelCard)
    expect(card.props('entry').offers).toHaveLength(2)
    expect(card.props('entry').lowestRate).toBe(0.5)
    expect(card.props('entry').highestRate).toBe(1)

    await card.find('.card-trigger').trigger('click')
    expect(wrapper.findComponent(PlazaModelDetailDrawer).props('model')?.name).toBe('deepseek-chat')
    wrapper.unmount()
  })

  it('keeps an old backend in explicitly labelled native units', async () => {
    const wrapper = render({ ...response, usd_to_cny_rate: undefined, currency: undefined })
    expect(wrapper.find('[data-currency]').exists()).toBe(false)
    expect(wrapper.text()).toContain('客户价显示站内额度')
    await wrapper.find('[data-testid="plaza-view-table"]').trigger('click')
    expect(wrapper.findComponent(PlazaGroupSection).props('priceDisplay')).toBeUndefined()
    wrapper.unmount()
  })
})
