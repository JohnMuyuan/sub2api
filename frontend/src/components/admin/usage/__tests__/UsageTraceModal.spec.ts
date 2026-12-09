import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import zhAdmin from '@/i18n/locales/zh/admin'
import zhCommon from '@/i18n/locales/zh/common'
import UsageTraceModal from '../UsageTraceModal.vue'
import { adminUsageAPI } from '@/api/admin/usage'

const copyMock = vi.fn().mockResolvedValue(true)
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: { value: false },
    copyToClipboard: copyMock
  })
}))

vi.mock('@/api/admin/usage', () => ({
  adminUsageAPI: {
    getTrace: vi.fn()
  }
}))

describe('UsageTraceModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(adminUsageAPI.getTrace).mockResolvedValue({
      summary: {
        id: 501,
        request_id: 'image-studio:17',
        user_id: 1,
        api_key_id: 10,
        account_id: 99,
        model: 'gpt-image-2.6-sunburst',
        requested_model: 'gpt-image-2.6-sunburst',
        upstream_model: 'gpt-image-2.6-sunburst',
        inbound_endpoint: '/api/v1/admin/image-studio/generate',
        upstream_url: 'https://ai.centos.hk/v1/images/edits',
        http_method: 'POST',
        upstream_status: 200,
        input_tokens: 0,
        output_tokens: 0,
        image_count: 1,
        image_size: '2K',
        duration_ms: 24500,
        total_cost: 0.1,
        actual_cost: 0,
        stream: false,
        created_at: '2026-12-04T00:00:00Z'
      },
      has_trace: true,
      prompt: '保持黑紫万圣节外套敞开',
      response_text: 'Adjusted jacket open',
      inbound_payload: { model: 'gpt-image-2.6-sunburst', input_fidelity: 'high' },
      upstream_request: { model: 'gpt-image-2.6-sunburst', input_fidelity: 'high' },
      upstream_response: { data: [{ b64_json: '[base64 image/png omitted, 1.20 MB]' }] },
      media_assets: [
        {
          role: 'output',
          label: '#1',
          mime_type: 'image/png',
          size_bytes: 1258291,
          local_key: '2026-12/out1.png',
          url: '/api/v1/image-studio-assets?key=2026-12%2Fout1.png&exp=9999999999&sig=abc'
        }
      ]
    })
  })

  it('renders trace summary, thumbnails linking to full images, JSON tabs, and copies debug bundle', async () => {
    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { ...zhCommon, admin: zhAdmin } },
      missingWarn: false,
      fallbackWarn: false
    })

    const wrapper = mount(UsageTraceModal, {
      props: { show: true, usageId: 501 },
      global: {
        plugins: [i18n],
        stubs: {
          BaseDialog: { template: '<div><slot /></div>' },
          Icon: true
        }
      }
    })
    await flushPromises()

    expect(adminUsageAPI.getTrace).toHaveBeenCalledWith(501, expect.objectContaining({ signal: expect.any(AbortSignal) }))
    expect(wrapper.text()).toContain('保持黑紫万圣节外套敞开')
    expect(wrapper.text()).toContain('Adjusted jacket open')
    expect(wrapper.text()).toContain('HTTP 200')

    const thumb = wrapper.get('img')
    expect(thumb.attributes('src')).toContain('thumb=md')
    const link = wrapper.get('a')
    expect(link.attributes('href')).not.toContain('thumb=')

    const copyBundleBtn = wrapper.findAll('button').find((b) => b.text().includes('一键复制排查 JSON'))
    expect(copyBundleBtn).toBeTruthy()
    await copyBundleBtn!.trigger('click')
    await flushPromises()
    expect(copyMock).toHaveBeenCalledTimes(1)
    expect(copyMock.mock.calls[0][0]).toContain('"input_fidelity": "high"')
  })

  it('renders inline video player, download/copy/open actions, and proxy fallback for /v1/videos traces', async () => {
    vi.mocked(adminUsageAPI.getTrace).mockResolvedValueOnce({
      summary: {
        id: 602,
        request_id: 'video:video_proxy_602',
        user_id: 1,
        api_key_id: 10,
        account_id: 99,
        model: 'sora-2',
        requested_model: 'sora-2',
        upstream_model: 'sora-2',
        inbound_endpoint: '/v1/videos',
        upstream_url: 'https://video-relay.example.com/v1/videos/task-602',
        http_method: 'GET',
        upstream_status: 200,
        input_tokens: 0,
        output_tokens: 0,
        image_count: 0,
        video_count: 1,
        video_resolution: '720p',
        video_duration_seconds: 8,
        duration_ms: 48200,
        total_cost: 0.4,
        actual_cost: 0.4,
        stream: false,
        created_at: '2026-12-09T00:00:00Z'
      },
      has_trace: true,
      prompt: '海边日落无人机航拍镜头',
      response_text: '',
      inbound_payload: {},
      upstream_request: {},
      upstream_response: {
        id: 'task-602',
        status: 'completed',
        video_url: 'https://cdn.example.com/renders/sunset.mp4?sig=abc'
      },
      media_assets: [
        {
          role: 'output',
          label: 'sunset.mp4',
          mime_type: 'video/mp4',
          size_bytes: 0,
          remote_url: 'https://cdn.example.com/renders/sunset.mp4?sig=abc',
          url: 'https://cdn.example.com/renders/sunset.mp4?sig=abc',
          proxy_url: '/api/v1/usage-trace-media?usage_id=602&idx=0&exp=9999999999&sig=ok',
          download_url: '/api/v1/usage-trace-media?usage_id=602&idx=0&exp=9999999999&sig=ok&download=1'
        }
      ]
    })

    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { ...zhCommon, admin: zhAdmin } },
      missingWarn: false,
      fallbackWarn: false
    })

    const wrapper = mount(UsageTraceModal, {
      props: { show: true, usageId: 602 },
      global: {
        plugins: [i18n],
        stubs: {
          BaseDialog: { template: '<div><slot /></div>' },
          Icon: true
        }
      }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('1 个视频 (720p · 8s)')
    expect(wrapper.text()).toContain('海边日落无人机航拍镜头')

    const video = wrapper.get('video')
    expect(video.attributes('src')).toBe('https://cdn.example.com/renders/sunset.mp4?sig=abc')
    expect(video.attributes('width')).toBe('640')
    expect(video.attributes('height')).toBe('360')
    expect(video.attributes('loading')).toBe('lazy')
    expect(video.attributes('preload')).toBe('metadata')
    expect(video.attributes('referrerpolicy')).toBe('no-referrer')

    const downloadLink = wrapper.findAll('a').find((a) => a.text().includes('下载'))
    expect(downloadLink?.attributes('href')).toContain('/api/v1/usage-trace-media?')
    expect(downloadLink?.attributes('href')).toContain('download=1')

    const openLink = wrapper.findAll('a').find((a) => a.text().includes('新窗口打开'))
    expect(openLink?.attributes('href')).toBe('https://cdn.example.com/renders/sunset.mp4?sig=abc')

    const copyLinkBtn = wrapper.findAll('button').find((b) => b.text().includes('复制链接'))
    expect(copyLinkBtn).toBeTruthy()
    await copyLinkBtn!.trigger('click')
    await flushPromises()
    expect(copyMock).toHaveBeenCalledWith('https://cdn.example.com/renders/sunset.mp4?sig=abc', expect.any(String))

    // First playback error falls back to server-signed proxy_url.
    await video.trigger('error')
    await flushPromises()
    expect(wrapper.get('video').attributes('src')).toBe('/api/v1/usage-trace-media?usage_id=602&idx=0&exp=9999999999&sig=ok')

    // Second playback error shows failure fallback with retry button.
    await wrapper.get('video').trigger('error')
    await flushPromises()
    expect(wrapper.find('video').exists()).toBe(false)
    expect(wrapper.text()).toContain('视频预览加载失败')
    const retryBtn = wrapper.findAll('button').find((b) => b.text().includes('重试加载'))
    expect(retryBtn).toBeTruthy()
    await retryBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.get('video').attributes('src')).toBe('https://cdn.example.com/renders/sunset.mp4?sig=abc')
  })
})
