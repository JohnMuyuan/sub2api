import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'

import HomeView from '../HomeView.vue'

const { appStore, authStore, getModelPlazaMock } = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteName: 'Fallback site',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
    showSuccess: vi.fn(),
    showError: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null as { email?: string } | null,
    checkAuth: vi.fn(),
  },
  getModelPlazaMock: vi.fn(),
}))

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: (...args: unknown[]) => getModelPlazaMock(...args),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authStore,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = {
    site_name: 'Test site',
    site_subtitle: 'Test subtitle',
    ...settings,
  }

  return mount(HomeView, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
        LocaleSwitcher: { template: '<div data-testid="locale-switcher" />' },
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

function compactDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper.get('[data-testid="compact-home"]').findComponent(RouterLinkStub).props('to')
}

function modelPlazaDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper
    .findAllComponents(RouterLinkStub)
    .find((link) => link.props('to') === '/model-plaza')
    ?.props('to')
}

describe('HomeView compact mode', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    getModelPlazaMock.mockReset()
    getModelPlazaMock.mockResolvedValue({ description: '', groups: [] })
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it('renders custom HTML ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
    })

    expect(wrapper.get('#custom-home').text()).toBe('Custom home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('renders custom URL content ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('treats whitespace-only custom content as empty and selects compact mode', () => {
    const wrapper = mountHome({ compact_home_enabled: true, home_content: ' \n\t ' })

    expect(wrapper.get('[data-testid="compact-home"]').text()).toContain('Test site')
  })

  it.each([undefined, false])('selects the default home when compact mode is %s', (enabled) => {
    const settings = enabled === undefined ? {} : { compact_home_enabled: enabled }
    const wrapper = mountHome(settings)

    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
    expect(wrapper.find('.terminal-container').exists()).toBe(true)
  })

  it('links unauthenticated visitors to login', () => {
    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/login')
  })

  it('links authenticated users to their dashboard', () => {
    authStore.isAuthenticated = true

    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/dashboard')
  })

  it('links administrators to the admin dashboard', () => {
    authStore.isAuthenticated = true
    authStore.isAdmin = true

    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/admin/dashboard')
    expect(authStore.checkAuth).toHaveBeenCalledOnce()
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })

  it('shows the model plaza link to anonymous visitors when public access is enabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link from anonymous visitors when sign-in is required', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })

  it('shows the model plaza link to authenticated visitors when sign-in is required', () => {
    authStore.isAuthenticated = true

    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('shows the model plaza link in the default home header', () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link when the feature is disabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: false,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })
})

describe('HomeView default landing page', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    getModelPlazaMock.mockReset()
    getModelPlazaMock.mockResolvedValue({ description: '', groups: [] })
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it('renders API base URL, interactive code tabs, pricing, FAQ, and omits upstream GitHub link', async () => {
    const wrapper = mountHome({
      site_name: 'Ai.YP.MK',
      api_base_url: 'https://ai.yp.mk/',
      registration_enabled: false,
      model_plaza_enabled: false,
    })

    expect(wrapper.text()).toContain('https://ai.yp.mk')
    expect(wrapper.html()).not.toContain('github.com/Wei-Shaw/sub2api')
    expect(wrapper.find('#pricing').exists()).toBe(true)
    expect(wrapper.findAll('#faq details').length).toBe(6)
    expect(wrapper.find('#faq summary h3').exists()).toBe(false)
    expect(wrapper.find('.home-marquee-toggle').attributes('aria-pressed')).toBeUndefined()
    expect(wrapper.text()).toContain('home.ctaBanner.primaryInvite')

    const codeTabs = wrapper.findAll('.home-code-tab')
    expect(codeTabs.map((tab) => tab.text())).toEqual(['Claude Code', 'Codex', 'OpenAI SDK', 'Gemini CLI', 'cURL'])
    await codeTabs[2].trigger('click')
    expect(codeTabs[2].attributes('aria-selected')).toBe('true')
    expect(wrapper.find('.home-code-card').text()).toContain('https://ai.yp.mk/v1')
    wrapper.unmount()
  })

  it('fetches and displays live public model plaza preview and group multipliers', async () => {
    getModelPlazaMock.mockResolvedValue({
      description: 'Custom **note**',
      groups: [
        {
          id: 1,
          name: 'Claude Public',
          description: '',
          platform: 'anthropic',
          subscription_type: 'standard',
          rate_multiplier: 0.8,
          peak_rate_enabled: false,
          peak_start: '',
          peak_end: '',
          peak_rate_multiplier: 1,
          is_exclusive: false,
          image_rate_independent: false,
          image_rate_multiplier: 1,
          video_rate_independent: false,
          video_rate_multiplier: 1,
          long_context_pricing_enabled: false,
          models: [
            {
              name: 'claude-sonnet-4-6',
              platform: 'anthropic',
              pricing: {
                billing_mode: 'token',
                input_price: 3e-6,
                output_price: 1.5e-5,
                cache_write_price: null,
                cache_read_price: null,
                image_input_price: null,
                image_output_price: null,
                per_request_price: null,
                intervals: [],
              },
              official_pricing: null,
            },
          ],
        },
      ],
    })

    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })
    await flushPromises()

    expect(getModelPlazaMock).toHaveBeenCalledOnce()
    expect(wrapper.findAll('[data-testid="plaza-model-card"]')).toHaveLength(1)
    expect(wrapper.find('#models').text()).toContain('claude-sonnet-4-6')
    expect(wrapper.find('#pricing').text()).toContain('Claude Public')
    expect(wrapper.find('#pricing').text()).toContain('0.8×')
    expect(wrapper.find('#pricing').html()).toContain('<strong>note</strong>')
    wrapper.unmount()
  })

  it('shows locked placeholder without fetching when model plaza requires auth', async () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })
    await flushPromises()

    expect(getModelPlazaMock).not.toHaveBeenCalled()
    expect(wrapper.find('#models').text()).toContain('home.plazaPreview.lockedTitle')
    wrapper.unmount()
  })

  it('respects channel monitor feature flag and user sidebar hidden routes for status monitor entry', () => {
    const enabled = mountHome({ channel_monitor_enabled: true })
    expect(enabled.find('[data-testid="home-status-monitor-link"]').exists()).toBe(true)
    enabled.unmount()

    const hiddenForUser = mountHome({
      channel_monitor_enabled: true,
      user_sidebar_hidden_items: ['/monitor'],
    })
    expect(hiddenForUser.find('[data-testid="home-status-monitor-link"]').exists()).toBe(false)
    hiddenForUser.unmount()

    authStore.isAdmin = true
    const visibleForAdmin = mountHome({
      channel_monitor_enabled: true,
      user_sidebar_hidden_items: ['/monitor'],
    })
    expect(visibleForAdmin.find('[data-testid="home-status-monitor-link"]').exists()).toBe(true)
    visibleForAdmin.unmount()
  })
})
