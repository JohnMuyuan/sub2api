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
})
