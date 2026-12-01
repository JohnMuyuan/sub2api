import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import GroupModelAllowlistEditor from '../GroupModelAllowlistEditor.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key) }),
  }
})

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn() }),
}))

const mountEditor = (props: Record<string, unknown>) =>
  mount(GroupModelAllowlistEditor, {
    props: {
      enabled: true,
      models: [],
      platform: 'openai',
      candidates: ['gpt-5.4', 'gpt-5.4-mini'],
      ...props,
    },
    global: {
      stubs: {
        ModelIcon: true,
        Icon: true,
      },
    },
  })

describe('GroupModelAllowlistEditor', () => {
  it('switches between allow-all and selected-models mode and auto-fills candidates on first enable', async () => {
    const wrapper = mountEditor({ enabled: false, models: [] })

    expect(wrapper.find('[data-testid="group-allowlist-all-hint"]').exists()).toBe(true)
    await wrapper.get('[data-testid="group-allowlist-mode-selected"]').trigger('click')

    expect(wrapper.emitted('update:enabled')?.[0]).toEqual([true])
    expect(wrapper.emitted('update:models')?.[0]).toEqual([['gpt-5.4', 'gpt-5.4-mini']])
  })

  it('supports searching dropdown, toggling options, quick actions, and wildcard custom entries', async () => {
    const wrapper = mountEditor({ enabled: true, models: ['gpt-5.4'] })

    await wrapper.get('[data-testid="group-allowlist-dropdown-trigger"]').trigger('click')
    await wrapper.get('[data-testid="group-allowlist-search"]').setValue('mini')

    const options = wrapper.findAll('[data-testid="group-allowlist-option"]')
    expect(options.length).toBe(1)
    expect(options[0].text()).toContain('gpt-5.4-mini')

    await wrapper.get('[data-testid="group-allowlist-option-toggle"]').trigger('click')
    expect(wrapper.emitted('update:models')?.[0]).toEqual([['gpt-5.4', 'gpt-5.4-mini']])

    await wrapper.get('[data-testid="group-allowlist-custom-input"]').setValue('gpt-*-codex, claude-*')
    await wrapper.get('[data-testid="group-allowlist-custom-add"]').trigger('click')
    expect(wrapper.emitted('update:models')?.[1]).toEqual([['gpt-5.4', 'gpt-*-codex', 'claude-*']])

    await wrapper.get('[data-testid="group-allowlist-clear-all"]').trigger('click')
    expect(wrapper.emitted('update:models')?.[2]).toEqual([[]])
  })

  it('removes a model chip when clicking its remove button', async () => {
    const wrapper = mountEditor({ enabled: true, models: ['gpt-5.4', 'gpt-5.4-mini'] })

    const removeButtons = wrapper.findAll('[data-testid="group-allowlist-remove-chip"]')
    await removeButtons[0].trigger('click')

    expect(wrapper.emitted('update:models')?.[0]).toEqual([['gpt-5.4-mini']])
  })
})
