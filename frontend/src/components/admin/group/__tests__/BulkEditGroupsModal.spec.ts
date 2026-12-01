import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { AdminGroup } from '@/types'
import BulkEditGroupsModal from '../BulkEditGroupsModal.vue'

const { bulkUpdate, getModelAllowlistCandidates, listAccounts, showSuccess, showWarning, showError } = vi.hoisted(() => ({
  bulkUpdate: vi.fn(),
  getModelAllowlistCandidates: vi.fn(),
  listAccounts: vi.fn(),
  showSuccess: vi.fn(),
  showWarning: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    groups: {
      bulkUpdate,
      getModelAllowlistCandidates,
    },
    accounts: {
      list: listAccounts,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showWarning,
    showError,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const BaseDialogStub = {
  props: ['show'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
}

const makeGroup = (id: number, name: string, platform = 'openai'): AdminGroup => ({
  id,
  name,
  description: null,
  platform: platform as AdminGroup['platform'],
  rate_multiplier: 1,
  rpm_limit: 0,
  is_exclusive: false,
  status: 'active',
  subscription_type: 'standard',
  daily_limit_usd: null,
  weekly_limit_usd: null,
  monthly_limit_usd: null,
  allow_image_generation: false,
  image_rate_independent: false,
  image_rate_multiplier: 1,
  image_price_1k: null,
  image_price_2k: null,
  image_price_4k: null,
  claude_code_only: false,
  fallback_group_id: null,
  fallback_group_id_on_invalid_request: null,
  allow_messages_dispatch: false,
  default_mapped_model: '',
  require_oauth_only: false,
  require_privacy_set: false,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
  model_routing: null,
  model_routing_enabled: false,
  mcp_xml_inject: true,
  supported_model_scopes: [],
  sort_order: 0,
})

describe('BulkEditGroupsModal', () => {
  beforeEach(() => {
    bulkUpdate.mockReset()
    getModelAllowlistCandidates.mockReset()
    listAccounts.mockReset()
    showSuccess.mockReset()
    showWarning.mockReset()
    showError.mockReset()

    getModelAllowlistCandidates.mockResolvedValue(['gpt-5.4', 'gpt-6'])
    listAccounts.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
  })

  it('submits disable allowlist bulk update cleanly', async () => {
    bulkUpdate.mockResolvedValue({
      success: 2,
      failed: 0,
      success_ids: [1, 2],
      failed_ids: [],
      results: [
        { group_id: 1, group_name: 'G1', success: true },
        { group_id: 2, group_name: 'G2', success: true },
      ],
    })

    const wrapper = mount(BulkEditGroupsModal, {
      props: {
        show: false,
        selectedGroups: [makeGroup(1, 'G1'), makeGroup(2, 'G2')],
        initialSection: 'models',
      },
      global: {
        stubs: {
          BaseDialog: BaseDialogStub,
          PlatformIcon: true,
          Icon: true,
          ModelIcon: true,
        },
      },
    })
    await wrapper.setProps({ show: true })
    await flushPromises()

    await wrapper.get('[data-testid="bulk-groups-model-mode-disable"]').setValue(true)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(bulkUpdate).toHaveBeenCalledWith({
      group_ids: [1, 2],
      model_allowlist: { mode: 'disable' },
    })
    expect(showSuccess).toHaveBeenCalled()
    expect(wrapper.emitted('success')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('displays partial failure details without closing when some groups fail', async () => {
    bulkUpdate.mockResolvedValue({
      success: 1,
      failed: 1,
      success_ids: [1],
      failed_ids: [2],
      results: [
        { group_id: 1, group_name: 'G1', success: true },
        { group_id: 2, group_name: 'G2', success: false, error: 'platform mismatch' },
      ],
    })

    const wrapper = mount(BulkEditGroupsModal, {
      props: {
        show: false,
        selectedGroups: [makeGroup(1, 'G1'), makeGroup(2, 'G2', 'anthropic')],
        initialSection: 'models',
      },
      global: {
        stubs: {
          BaseDialog: BaseDialogStub,
          PlatformIcon: true,
          Icon: true,
          ModelIcon: true,
        },
      },
    })
    await wrapper.setProps({ show: true })
    await flushPromises()

    await wrapper.get('[data-testid="bulk-groups-model-mode-disable"]').setValue(true)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(showWarning).toHaveBeenCalled()
    expect(wrapper.get('[data-testid="bulk-groups-failed-results"]').text()).toContain('platform mismatch')
    expect(wrapper.emitted('close')).toBeFalsy()
  })
})
