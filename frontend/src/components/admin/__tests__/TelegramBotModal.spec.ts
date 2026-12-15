import { createI18n } from 'vue-i18n'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import TelegramBotModal from '../TelegramBotModal.vue'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'

const { getTelegramConfigMock, showErrorMock, showSuccessMock } = vi.hoisted(() => ({
  getTelegramConfigMock: vi.fn(),
  showErrorMock: vi.fn(),
  showSuccessMock: vi.fn(),
}))

vi.mock('@/api/admin/imageStudio', () => ({
  imageStudioAPI: {
    getTelegramConfig: (...args: unknown[]) => getTelegramConfigMock(...args),
    updateTelegramConfig: vi.fn(),
    testTelegramConnection: vi.fn(),
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: showErrorMock,
    showSuccess: showSuccessMock,
  }),
}))

const defaultConfig = {
  enabled: false,
  has_bot_token: false,
  bot_token_masked: '',
  proxy_url: '',
  public_base_url: '',
  admin_user_ids: [],
  allowed_user_ids: [],
  allowed_chat_ids: [],
  allowed_group_ids: [],
  allowed_models: [],
  default_group_id: null,
  default_model: '',
  default_video_group_id: null,
  default_video_model: '',
  allow_user_presets: true,
  running: false,
  bot_username: '',
  bot_first_name: '',
  last_error: '',
}

describe('TelegramBotModal', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    getTelegramConfigMock.mockReset()
    getTelegramConfigMock.mockResolvedValue({ ...defaultConfig })
    showErrorMock.mockReset()
    showSuccessMock.mockReset()
  })

  it.each(['zh', 'en'] as const)('opens, loads config, stays visible, and can reopen in %s', async (locale) => {
    const errors: unknown[] = []
    const i18n = createI18n({
      legacy: false,
      locale,
      fallbackLocale: 'en',
      messages: { zh, en },
      warnHtmlMessage: false,
    })

    const Host = defineComponent({
      components: { TelegramBotModal },
      setup() {
        const show = ref(false)
        const catalog = ref({
          groups: [{ id: 1, name: 'Demo', platform: 'openai', supports_video: true, video_models: ['sora-2'] }],
          accounts: [],
          storage: { s3_enabled: false, local_dir: '' },
        })
        return { show, catalog }
      },
      template: `<TelegramBotModal :show="show" :catalog="catalog" @close="show = false" />`,
    })

    const wrapper = mount(Host, {
      attachTo: document.body,
      global: {
        plugins: [i18n],
        config: {
          errorHandler(err) {
            errors.push(err)
          },
        },
      },
    })

    const vm = wrapper.vm as unknown as { show: boolean }
    vm.show = true
    await nextTick()
    await flushPromises()
    await nextTick()

    expect(errors).toEqual([])
    const dialog = document.body.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
    expect(dialog?.querySelector('form')).not.toBeNull()
    expect(dialog?.textContent).toContain('@BotFather')
    expect(vm.show).toBe(true)

    // Close and reopen cleanly
    const closeBtn = dialog?.querySelector('button.modal-close') as HTMLButtonElement | null
    closeBtn?.click()
    await nextTick()
    expect(vm.show).toBe(false)

    getTelegramConfigMock.mockResolvedValueOnce({
      ...defaultConfig,
      enabled: true,
      has_bot_token: true,
      bot_token_masked: '1234...89',
      running: true,
      bot_username: 'demo_media_bot',
    })
    vm.show = true
    await nextTick()
    await flushPromises()
    await nextTick()
    expect(errors).toEqual([])
    expect(document.body.querySelector('[role="dialog"] form')).not.toBeNull()
    expect(document.body.querySelector('[role="dialog"]')?.textContent).toContain('@demo_media_bot')

    wrapper.unmount()
  })
})
