import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import GroupAccountsManager from '../GroupAccountsManager.vue'

const { listAccounts, addAccounts, removeAccounts, removeAccount, showSuccess, showError } = vi.hoisted(() => ({
  listAccounts: vi.fn(),
  addAccounts: vi.fn(),
  removeAccounts: vi.fn(),
  removeAccount: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listAccounts,
    },
    groups: {
      addAccounts,
      removeAccounts,
      removeAccount,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
  }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('GroupAccountsManager', () => {
  beforeEach(() => {
    listAccounts.mockReset()
    addAccounts.mockReset()
    removeAccounts.mockReset()
    removeAccount.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
  })

  it('adds and removes accounts directly in live mode and blocks apikey accounts when requireOAuthOnly is true', async () => {
    listAccounts.mockImplementation((_page, _size, filters) => {
      if (filters?.group === '5') {
        return Promise.resolve({
          items: [{ id: 10, name: 'Bound OA', platform: 'openai', type: 'oauth', status: 'active', group_ids: [5] }],
          total: 1,
          page: 1,
          page_size: 15,
          pages: 1,
        })
      }
      return Promise.resolve({
        items: [
          { id: 10, name: 'Bound OA', platform: 'openai', type: 'oauth', status: 'active', group_ids: [5] },
          { id: 11, name: 'Candidate OAuth', platform: 'openai', type: 'oauth', status: 'active', group_ids: [] },
          { id: 12, name: 'Candidate Key', platform: 'openai', type: 'apikey', status: 'active', group_ids: [] },
        ],
        total: 3,
        page: 1,
        page_size: 15,
        pages: 1,
      })
    })
    addAccounts.mockResolvedValue({ group_id: 5, affected_count: 1, account_count: 2, active_account_count: 2 })
    removeAccount.mockResolvedValue({ group_id: 5, affected_count: 1, account_count: 1, active_account_count: 1 })

    const wrapper = mount(GroupAccountsManager, {
      props: {
        mode: 'live',
        groupId: 5,
        platform: 'openai',
        requireOAuthOnly: true,
        active: true,
      },
      global: { stubs: { Icon: true } },
    })
    await flushPromises()

    // Only candidate #11 (oauth) should have an enabled Add button; #10 is already bound, #12 is blocked by OAuth-only.
    const addButtons = wrapper.findAll('[data-testid="group-accounts-add-one"]')
    expect(addButtons.length).toBe(1)

    await addButtons[0].trigger('click')
    await flushPromises()
    expect(addAccounts).toHaveBeenCalledWith(5, [11])
    expect(wrapper.emitted('changed')?.[0]).toEqual([{ accountCount: 2, activeAccountCount: 2 }])

    // Remove bound account #10
    await wrapper.get('[data-testid="group-accounts-remove-one"]').trigger('click')
    await flushPromises()
    expect(removeAccount).toHaveBeenCalledWith(5, 10)
  })

  it('stages selected account ids in create (staged) mode', async () => {
    listAccounts.mockResolvedValue({
      items: [{ id: 21, name: 'New OA', platform: 'openai', type: 'oauth', status: 'active', group_ids: [] }],
      total: 1,
      page: 1,
      page_size: 15,
      pages: 1,
    })

    const wrapper = mount(GroupAccountsManager, {
      props: {
        mode: 'staged',
        platform: 'openai',
        modelValue: [],
        active: true,
      },
      global: { stubs: { Icon: true } },
    })
    await wrapper.get('[data-testid="group-accounts-candidate-search"]').trigger('focus')
    await flushPromises()

    await wrapper.get('[data-testid="group-accounts-add-one"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([[21]])
  })
})
