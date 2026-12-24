import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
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

const copyToClipboardMock = vi.fn().mockResolvedValue(true)
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: { value: false },
    copyToClipboard: copyToClipboardMock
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
    getTurn: vi.fn(),
    cancelTurn: vi.fn(),
    deleteTurn: vi.fn(),
    listGallery: vi.fn(),
    listPresets: vi.fn(),
    createPreset: vi.fn(),
    updatePreset: vi.fn(),
    deletePreset: vi.fn(),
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
    vi.mocked(imageStudioAPI.listPresets).mockResolvedValue([
      {
        id: 21,
        user_id: 1,
        name: '女主设定图',
        asset_id: 'preset-a1',
        mime_type: 'image/png',
        size_bytes: 2048,
        local_key: '2026-12/preset-a1.png',
        url: '/api/v1/image-studio-assets?key=2026-12%2Fpreset-a1.png&exp=9999999999&sig=p1',
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:00:00Z'
      }
    ])
    vi.mocked(imageStudioAPI.createPreset).mockResolvedValue({
      id: 22,
      user_id: 1,
      name: '街角拉面店',
      asset_id: 'preset-a2',
      mime_type: 'image/png',
      size_bytes: 1024,
      local_key: '2026-12/a1.png',
      url: '/api/v1/image-studio-assets?key=2026-12%2Fa1.png&exp=9999999999&sig=abc',
      created_at: '2026-12-03T00:02:00Z',
      updated_at: '2026-12-03T00:02:00Z'
    })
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

  afterEach(() => {
    vi.useRealTimers()
  })

  it('loads catalog and active multi-turn session, polls async turn to completion, and supports cancel without aborting on unmount', async () => {
    vi.useFakeTimers()

    const runningTurn = {
      id: 102,
      session_id: 11,
      user_id: 1,
      prompt: '加上暖黄色灯笼',
      model: 'gemini-3-pro-image',
      route_mode: 'group' as const,
      aspect_ratio: '16:9',
      image_size: '2K',
      requested_count: 1,
      status: 'running' as const,
      latency_ms: 0,
      reference_assets: [],
      output_assets: [],
      created_at: '2026-12-03T00:01:00Z'
    }
    const completedTurn = {
      ...runningTurn,
      status: 'succeeded' as const,
      latency_ms: 3800,
      response_text: '已加上灯笼',
      output_assets: [
        {
          asset_id: 'a2',
          mime_type: 'image/png',
          size_bytes: 2048,
          local_key: '2026-12/a2.png',
          url: '/api/v1/image-studio-assets?key=2026-12%2Fa2.png&exp=9999999999&sig=def'
        }
      ]
    }
    const baseSession = {
      id: 11,
      user_id: 1,
      title: '街角拉面店',
      route_mode: 'group' as const,
      group_id: 1,
      model: 'gemini-3-pro-image',
      aspect_ratio: '16:9',
      image_size: '2K',
      image_count: 1,
      multi_turn: true,
      turn_count: 2,
      running_count: 1,
      created_at: '2026-12-03T00:00:00Z',
      updated_at: '2026-12-03T00:01:00Z'
    }

    vi.mocked(imageStudioAPI.generate).mockResolvedValue({
      session: baseSession,
      turn: runningTurn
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
    expect(wrapper.text()).toContain('女主设定图')

    const copyPromptBtn = wrapper.findAll('button').find((b) => b.text().includes('复制提示词'))
    expect(copyPromptBtn).toBeTruthy()
    await copyPromptBtn!.trigger('click')
    await flushPromises()
    expect(copyToClipboardMock).toHaveBeenCalledWith('画一家雨夜街角拉面店', '已复制')

    const presetBtn = wrapper.findAll('button').find((b) => b.attributes('title') === '女主设定图')
    expect(presetBtn).toBeTruthy()
    await presetBtn!.trigger('click')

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
      multi_turn: true,
      references: [{ asset_key: '2026-12/preset-a1.png' }]
    })

    const savePresetBtn = wrapper.findAll('button').find((b) => b.text().includes('存为预设'))
    expect(savePresetBtn).toBeTruthy()
    await savePresetBtn!.trigger('click')
    await flushPromises()
    expect(imageStudioAPI.createPreset).toHaveBeenCalledWith({
      name: '画一家雨夜街角拉面店',
      local_key: '2026-12/a1.png'
    })
    expect(wrapper.text()).toContain('任务已在服务端后台运行')

    vi.mocked(imageStudioAPI.getTurn).mockResolvedValueOnce(completedTurn)

    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()

    expect(imageStudioAPI.getTurn).toHaveBeenCalledWith(102)
    expect(wrapper.text()).toContain('已加上灯笼')

    const secondRunningTurn = { ...runningTurn, id: 103, prompt: '改成清晨光线' }
    vi.mocked(imageStudioAPI.generate).mockResolvedValueOnce({
      session: baseSession,
      turn: secondRunningTurn
    })
    vi.mocked(imageStudioAPI.cancelTurn).mockResolvedValueOnce({
      ...secondRunningTurn,
      status: 'failed',
      error_message: 'generation cancelled'
    })

    await wrapper.get('#studioPromptInput').setValue('改成清晨光线')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const cancelBtn = wrapper.findAll('button').find((b) => b.text().trim() === '取消')
    expect(cancelBtn).toBeTruthy()
    await cancelBtn!.trigger('click')
    await flushPromises()

    expect(imageStudioAPI.cancelTurn).toHaveBeenCalledWith(103)
    expect(wrapper.text()).toContain('generation cancelled')

    const thirdRunningTurn = { ...runningTurn, id: 104, prompt: '保持后台运行' }
    vi.mocked(imageStudioAPI.generate).mockResolvedValueOnce({
      session: baseSession,
      turn: thirdRunningTurn
    })
    await wrapper.get('#studioPromptInput').setValue('保持后台运行')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    wrapper.unmount()
    expect(imageStudioAPI.cancelTurn).toHaveBeenCalledTimes(1)
  })

  it('displays mapped upstream_model and sends input_fidelity for OpenAI models', async () => {
    window.localStorage.removeItem('sub2api:image-studio:input-fidelity')
    vi.mocked(imageStudioAPI.getCatalog).mockResolvedValueOnce({
      groups: [
        {
          id: 2,
          name: 'OpenAI Image Group',
          platform: 'openai',
          allow_image_generation: true,
          account_count: 1,
          models: ['gpt-image-2.6-sunburst']
        }
      ],
      accounts: [],
      storage: { s3_enabled: false, local_dir: './data/admin-image-studio' }
    })
    vi.mocked(imageStudioAPI.listSessions).mockResolvedValueOnce([
      {
        id: 31,
        user_id: 1,
        title: '角色测试',
        route_mode: 'group',
        group_id: 2,
        model: 'gpt-image-2.6-sunburst',
        aspect_ratio: '3:4',
        image_size: 'high',
        image_count: 1,
        multi_turn: true,
        turn_count: 1,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:00:00Z'
      }
    ])
    vi.mocked(imageStudioAPI.getSessionDetail).mockResolvedValueOnce({
      session: {
        id: 31,
        user_id: 1,
        title: '角色测试',
        route_mode: 'group',
        group_id: 2,
        model: 'gpt-image-2.6-sunburst',
        aspect_ratio: '3:4',
        image_size: 'high',
        image_count: 1,
        multi_turn: true,
        turn_count: 1,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:00:00Z'
      },
      turns: [
        {
          id: 301,
          session_id: 31,
          user_id: 1,
          prompt: '穿万圣节外套自拍',
          model: 'gpt-image-2.6-sunburst',
          upstream_model: 'gpt-image-2.6-upstream',
          route_mode: 'group',
          group_name: 'OpenAI Image Group',
          account_name: '星辰生图',
          aspect_ratio: '3:4',
          image_size: 'high',
          requested_count: 1,
          status: 'succeeded',
          latency_ms: 24500,
          reference_assets: [],
          output_assets: [],
          created_at: '2026-12-03T00:00:00Z'
        }
      ]
    })
    vi.mocked(imageStudioAPI.generate).mockResolvedValueOnce({
      session: {
        id: 31,
        user_id: 1,
        title: '角色测试',
        route_mode: 'group',
        group_id: 2,
        model: 'gpt-image-2.6-sunburst',
        aspect_ratio: '3:4',
        image_size: 'high',
        image_count: 1,
        multi_turn: true,
        turn_count: 2,
        running_count: 0,
        created_at: '2026-12-03T00:00:00Z',
        updated_at: '2026-12-03T00:01:00Z'
      },
      turn: {
        id: 302,
        session_id: 31,
        user_id: 1,
        prompt: '跪地叉腰',
        model: 'gpt-image-2.6-sunburst',
        route_mode: 'group',
        aspect_ratio: '3:4',
        image_size: 'high',
        requested_count: 1,
        status: 'succeeded',
        latency_ms: 12000,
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
      global: { plugins: [i18n], renderStubDefaultSlot: true }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('→ gpt-image-2.6-upstream')
    expect(wrapper.text()).toContain('参考图保真')

    const autoRatioBtn = wrapper.findAll('button').find((b) => b.text().trim() === '自动' && b.attributes('aria-pressed') !== undefined)
    expect(autoRatioBtn).toBeTruthy()
    await autoRatioBtn!.trigger('click')

    await wrapper.get('#studioPromptInput').setValue('跪地叉腰')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(vi.mocked(imageStudioAPI.generate).mock.calls[0][0]).toMatchObject({
      model: 'gpt-image-2.6-sunburst',
      aspect_ratio: 'auto',
      input_fidelity: 'high'
    })
    wrapper.unmount()
  })

  it('numbers references in selection order and submits the order shown', async () => {
    // The first file is the slowest to read, as a large photo would be.
    const delays: Record<string, number> = { 'big.png': 30, 'mid.png': 15, 'small.png': 0 }
    class SlowReader {
      result: string | null = null
      error = null
      onload: (() => void) | null = null
      onerror: (() => void) | null = null
      readAsDataURL(file: File) {
        setTimeout(() => {
          this.result = `data:image/png;base64,${file.name}`
          this.onload?.()
        }, delays[file.name])
      }
    }
    vi.stubGlobal('FileReader', SlowReader)
    vi.useFakeTimers()
    try {
      const i18n = createI18n({
        legacy: false,
        locale: 'zh',
        messages: { zh: { ...zhCommon, admin: zhAdmin } },
        missingWarn: false,
        fallbackWarn: false
      })
      const wrapper = shallowMount(ImageStudioView, {
        global: { plugins: [i18n], renderStubDefaultSlot: true }
      })
      await flushPromises()

      const files = Object.keys(delays).map((name) => new File(['x'], name, { type: 'image/png' }))
      const input = wrapper.get('form input[type="file"]')
      Object.defineProperty(input.element, 'files', { value: files, configurable: true })
      await input.trigger('change')
      await vi.advanceTimersByTimeAsync(50)
      await flushPromises()

      const labels = () => wrapper.findAll('[data-testid="ref-number"]').map((n) => n.element.parentElement!.textContent!.replace(/\s+/g, ' ').trim())
      expect(labels()).toEqual(['图一big.png', '图二mid.png', '图三small.png'])

      await wrapper.findAll('[data-testid="ref-move-earlier"]')[2].trigger('click')
      await wrapper.findAll('button').find((b) => b.attributes('title') === '女主设定图')!.trigger('click')
      expect(labels()).toEqual(['图一big.png', '图二small.png', '图三mid.png', '图四女主设定图'])

      vi.mocked(imageStudioAPI.generate).mockRejectedValueOnce(new Error('stop here'))
      await wrapper.get('#studioPromptInput').setValue('把图一的衣服换到图二')
      await wrapper.get('form').trigger('submit')
      await flushPromises()
      expect(vi.mocked(imageStudioAPI.generate).mock.calls[0][0].references).toEqual([
        { label: 'big.png', data_url: 'data:image/png;base64,big.png' },
        { label: 'small.png', data_url: 'data:image/png;base64,small.png' },
        { label: 'mid.png', data_url: 'data:image/png;base64,mid.png' },
        { asset_key: '2026-12/preset-a1.png' }
      ])
      wrapper.unmount()
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('uses thumbnail URLs on cards and original URL in lightbox', async () => {
    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { ...zhCommon, admin: zhAdmin } },
      missingWarn: false,
      fallbackWarn: false
    })
    const wrapper = shallowMount(ImageStudioView, {
      global: { plugins: [i18n], renderStubDefaultSlot: true }
    })
    await flushPromises()

    const cardImg = wrapper.findAll('img').find((img) => img.attributes('src')?.includes('a1.png'))
    expect(cardImg).toBeTruthy()
    expect(cardImg!.attributes('src')).toContain('thumb=md')

    await cardImg!.trigger('click')
    await flushPromises()
    const lightboxImg = wrapper.find('dialog.studio-lightbox img')
    expect(lightboxImg.exists()).toBe(true)
    expect(lightboxImg.attributes('src')).not.toContain('thumb=')
    expect(lightboxImg.attributes('src')).toContain('a1.png')
    wrapper.unmount()
  })
})
