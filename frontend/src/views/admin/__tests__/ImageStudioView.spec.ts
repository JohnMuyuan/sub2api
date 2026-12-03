import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import zhAdmin from '@/i18n/locales/zh/admin'
import zhCommon from '@/i18n/locales/zh/common'
import ImageStudioView from '../ImageStudioView.vue'
import { imageStudioAPI } from '@/api/admin/imageStudio'

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: vi.fn(),
    showError: vi.fn()
  })
}))

vi.mock('@/api/admin/imageStudio', () => ({
  imageStudioAPI: {
    getCatalog: vi.fn(),
    listSessions: vi.fn(),
    getSessionDetail: vi.fn(),
    createSession: vi.fn(),
    updateSession: vi.fn(),
    deleteSession: vi.fn(),
    deleteTurn: vi.fn(),
    listGallery: vi.fn(),
    generate: vi.fn()
  }
}))

describe('ImageStudioView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(imageStudioAPI.getCatalog).mockResolvedValue({
      groups: [
        {
          id: 1,
          name: 'Gemini Group',
          platform: 'antigravity',
          allow_image_generation: true,
          account_count: 3,
          models: ['gemini-3-pro-image', 'gemini-2.5-flash-image']
        }
      ],
      accounts: [
        {
          id: 7,
          name: 'ag-01',
          platform: 'antigravity',
          type: 'oauth',
          group_ids: [1],
          models: ['gemini-3-pro-image']
        }
      ],
      storage: { s3_enabled: false, local_dir: './data/admin-image-studio' }
    })
    vi.mocked(imageStudioAPI.listSessions).mockResolvedValue([
      {
        id: 11,
        user_id: 1,
        title: '街角拉面店',
        route_mode: 'group',
        group_id: 1,
        model: 'gemini-3-pro-image',
        aspect_ratio: '16:9',
        image_size: '2K',
        image_count: 1,
        multi_turn: true,
        turn_count: 1,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:00:00Z'
      }
    ])
    vi.mocked(imageStudioAPI.getSessionDetail).mockResolvedValue({
      session: {
        id: 11,
        user_id: 1,
        title: '街角拉面店',
        route_mode: 'group',
        group_id: 1,
        model: 'gemini-3-pro-image',
        aspect_ratio: '16:9',
        image_size: '2K',
        image_count: 1,
        multi_turn: true,
        turn_count: 1,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:00:00Z'
      },
      turns: [
        {
          id: 101,
          session_id: 11,
          user_id: 1,
          prompt: '画一家雨夜街角拉面店',
          model: 'gemini-3-pro-image',
          route_mode: 'group',
          group_name: 'Gemini Group',
          account_name: 'ag-01',
          aspect_ratio: '16:9',
          image_size: '2K',
          requested_count: 1,
          status: 'succeeded',
          latency_ms: 4200,
          reference_assets: [],
          output_assets: [
            {
              asset_id: 'a1',
              mime_type: 'image/png',
              size_bytes: 1024,
              local_key: '2026-12/a1.png',
              url: '/api/v1/image-studio-assets?key=2026-12%2Fa1.png&exp=9999999999&sig=abc'
            }
          ],
          created_at: '2026-12-03T00:00:00Z'
        }
      ]
    })
  })

  it('loads catalog and active multi-turn session and submits follow-up generation', async () => {
    vi.mocked(imageStudioAPI.generate).mockResolvedValue({
      session: {
        id: 11,
        user_id: 1,
        title: '街角拉面店',
        route_mode: 'group',
        group_id: 1,
        model: 'gemini-3-pro-image',
        aspect_ratio: '16:9',
        image_size: '2K',
        image_count: 1,
        multi_turn: true,
        turn_count: 2,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:01:00Z'
      },
      turn: {
        id: 102,
        session_id: 11,
        user_id: 1,
        prompt: '加上暖黄色灯笼',
        model: 'gemini-3-pro-image',
        route_mode: 'group',
        aspect_ratio: '16:9',
        image_size: '2K',
        requested_count: 1,
        status: 'succeeded',
        latency_ms: 3800,
        reference_assets: [],
        output_assets: [],
        created_at: '2026-12-03T00:01:00Z'
      }
    })

    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { ...zhCommon, admin: zhAdmin } },
      missingWarn: false,
      fallbackWarn: false
    })

    const wrapper = shallowMount(ImageStudioView, {
      global: {
        plugins: [i18n],
        renderStubDefaultSlot: true
      }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('街角拉面店')
    expect(wrapper.text()).toContain('画一家雨夜街角拉面店')

    await wrapper.get('#studioPromptInput').setValue('加上暖黄色灯笼')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(imageStudioAPI.generate).toHaveBeenCalledTimes(1)
    expect(vi.mocked(imageStudioAPI.generate).mock.calls[0][0]).toMatchObject({
      session_id: 11,
      prompt: '加上暖黄色灯笼',
      route_mode: 'group',
      group_id: 1,
      model: 'gemini-3-pro-image',
      aspect_ratio: '16:9',
      image_size: '2K',
      multi_turn: true
    })
  })
})
