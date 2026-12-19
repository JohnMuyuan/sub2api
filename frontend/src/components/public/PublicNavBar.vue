<template>
  <header
    ref="headerRef"
    class="pub-header sticky top-0 z-30"
    :class="{
      'is-wide': isWide,
      'is-measuring': isMeasuring,
      'is-scrolled': isScrolled || !transparentTop
    }"
  >
    <div ref="innerRef" class="pub-header-inner mx-auto flex h-16 max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-8">
      <!-- Brand -->
      <RouterLink
        to="/home"
        class="pub-brand mr-auto flex min-w-0 items-center gap-2.5 rounded-lg py-1 transition-opacity hover:opacity-85"
      >
        <span
          class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-white ring-1 ring-gray-200/90 dark:bg-dark-900 dark:ring-dark-700"
        >
          <img :src="siteLogo || '/logo.svg'" :alt="siteName" class="h-full w-full object-contain" />
        </span>
        <span class="truncate text-sm font-semibold tracking-tight text-gray-900 dark:text-white sm:text-base">
          {{ siteName }}
        </span>
      </RouterLink>

      <!-- Single semantic navigation tree across wide and collapsed layouts -->
      <nav class="pub-nav" :aria-label="t('home.nav.primaryLabel')">
        <button
          ref="menuButtonRef"
          type="button"
          class="pub-menu-button inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-lg border border-gray-200 bg-white px-2.5 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:bg-dark-800 dark:hover:text-white"
          :popovertarget="supportsPopover ? menuId : undefined"
          :popovertargetaction="supportsPopover ? 'toggle' : undefined"
          :aria-controls="menuId"
          :aria-expanded="menuOpen ? 'true' : 'false'"
          :aria-label="t('home.nav.menu')"
          @click="handleFallbackToggle"
        >
          <Icon name="menu" size="sm" aria-hidden="true" />
          <span class="hidden sm:inline">{{ t('home.nav.menu') }}</span>
        </button>

        <ul
          :id="menuId"
          ref="menuRef"
          class="pub-menu rounded-xl border border-gray-200 bg-white p-1.5 shadow-lg dark:border-dark-700 dark:bg-dark-900"
          :data-open="!supportsPopover && !isWide && menuOpen ? 'true' : undefined"
          @toggle="handlePopoverToggle"
        >
          <li>
            <RouterLink
              to="/home"
              class="pub-nav-link"
              :aria-current="activePath === '/home' ? 'page' : undefined"
              @click="closeMenu"
            >
              {{ t('home.nav.home') }}
            </RouterLink>
          </li>
          <li v-if="showModelPlazaEntry">
            <RouterLink
              to="/model-plaza"
              class="pub-nav-link"
              :aria-current="activePath === '/model-plaza' ? 'page' : undefined"
              @click="closeMenu"
            >
              {{ t('nav.modelPlaza') }}
            </RouterLink>
          </li>
          <li v-if="showPublicTransitEntry">
            <RouterLink
              to="/public/transit"
              class="pub-nav-link"
              :aria-current="activePath === '/public/transit' ? 'page' : undefined"
              @click="closeMenu"
            >
              {{ t('publicTransit.nav') }}
            </RouterLink>
          </li>
          <li v-if="showStatusMonitorEntry">
            <RouterLink
              to="/monitor"
              class="pub-nav-link"
              :aria-current="activePath === '/monitor' ? 'page' : undefined"
              @click="closeMenu"
            >
              <span class="pub-status-dot" aria-hidden="true" />
              {{ t('home.nav.status') }}
            </RouterLink>
          </li>
          <li>
            <RouterLink
              to="/key-usage"
              class="pub-nav-link"
              :aria-current="activePath === '/key-usage' ? 'page' : undefined"
              @click="closeMenu"
            >
              {{ t('home.nav.keyUsage') }}
            </RouterLink>
          </li>
          <li v-if="docUrl">
            <a
              :href="docUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="pub-nav-link"
              @click="closeMenu"
            >
              {{ t('home.docs') }}
              <Icon name="externalLink" size="xs" class="opacity-60" aria-hidden="true" />
            </a>
          </li>
        </ul>
      </nav>

      <!-- Utility & Auth Actions -->
      <div class="pub-actions flex shrink-0 items-center gap-1.5 sm:gap-2">
        <LocaleSwitcher />

        <button
          type="button"
          class="inline-flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
          :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
          :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
          @click="handleToggleTheme"
        >
          <Icon v-if="isDark" name="sun" size="sm" aria-hidden="true" />
          <Icon v-else name="moon" size="sm" aria-hidden="true" />
        </button>

        <RouterLink
          v-if="isAuthenticated"
          :to="dashboardPath"
          class="inline-flex h-9 items-center gap-2 rounded-lg bg-gray-900 px-3 text-sm font-medium text-white transition-colors hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-100"
        >
          <span
            v-if="userInitial"
            class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 text-[11px] font-semibold text-white"
            aria-hidden="true"
          >
            {{ userInitial }}
          </span>
          <span>{{ t('home.dashboard') }}</span>
        </RouterLink>

        <template v-else>
          <RouterLink
            v-if="registrationEnabled"
            to="/register"
            class="hidden h-9 items-center rounded-lg border border-gray-200 px-3 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50 hover:text-gray-900 dark:border-dark-700 dark:text-dark-200 dark:hover:bg-dark-800 dark:hover:text-white sm:inline-flex"
          >
            {{ t('home.nav.register') }}
          </RouterLink>
          <RouterLink
            :to="loginTarget"
            class="inline-flex h-9 items-center rounded-lg bg-primary-700 px-3.5 text-sm font-medium text-white transition-colors hover:bg-primary-800 dark:bg-primary-600 dark:hover:bg-primary-500"
          >
            {{ t('home.login') }}
          </RouterLink>
        </template>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { routeLocationKey } from 'vue-router'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { useSiteColorMode, useSiteTheme } from '@/composables/useSiteTheme'
import { isHiddenUserRoute } from '@/constants/sidebarMenu'
import { useAppStore, useAuthStore } from '@/stores'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { sanitizeUrl } from '@/utils/url'

const props = defineProps<{
  currentPath?: string
  loginRedirect?: string
  transparentTop?: boolean
}>()

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const route = inject(routeLocationKey, null)
const { isDark, setPreference } = useSiteColorMode()
const { theme: siteTheme } = useSiteTheme()

const menuId = `pub-nav-${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`
const supportsPopover =
  typeof HTMLElement !== 'undefined' && Object.prototype.hasOwnProperty.call(HTMLElement.prototype, 'popover')

const headerRef = ref<HTMLElement | null>(null)
const innerRef = ref<HTMLElement | null>(null)
const menuRef = ref<HTMLUListElement | null>(null)
const menuButtonRef = ref<HTMLButtonElement | null>(null)

const isWide = ref(false)
const isMeasuring = ref(false)
const isScrolled = ref(false)
const menuOpen = ref(false)
let lastCollapsedWidth = 0
let resizeObserver: ResizeObserver | null = null
let rafId: number | null = null

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true })
)
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || appStore.docUrl || ''))
const registrationEnabled = computed(() => settings.value?.registration_enabled === true)

const isAuthenticated = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
const userInitial = computed(() => {
  const email = authStore.user?.email
  return email ? email.charAt(0).toUpperCase() : ''
})

const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const modelPlazaRequiresAuth = computed(() => settings.value?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value)
)

const showPublicTransitEntry = computed(
  () => settings.value?.public_transit_page_enabled === true
)

const showStatusMonitorEntry = computed(
  () =>
    isFeatureFlagEnabled(FeatureFlags.channelMonitor) &&
    (isAdmin.value || !isHiddenUserRoute('/monitor', settings.value?.user_sidebar_hidden_items))
)

const activePath = computed(() => props.currentPath ?? route?.path ?? '')
const loginTarget = computed(() =>
  props.loginRedirect ? { path: '/login', query: { redirect: props.loginRedirect } } : '/login'
)

function handleToggleTheme() {
  const target = isDark.value ? 'light' : 'dark'
  const systemDark =
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-color-scheme: dark)').matches
  const systemMode = systemDark ? 'dark' : 'light'
  // Revert to system default instead of invisibly pinning the matching literal mode.
  if (siteTheme.value.theme_default_mode === 'system' && target === systemMode) {
    setPreference(null)
  } else {
    setPreference(target)
  }
}

function handlePopoverToggle(event: Event) {
  const toggleEvent = event as Event & { newState?: string }
  if (toggleEvent.newState === 'open' || toggleEvent.newState === 'closed') {
    menuOpen.value = toggleEvent.newState === 'open'
  }
}

function handleFallbackToggle() {
  if (supportsPopover || isWide.value) return
  menuOpen.value = !menuOpen.value
}

function closeMenu() {
  const menu = menuRef.value
  if (supportsPopover && menu) {
    try {
      if (menu.matches(':popover-open')) {
        const popoverMenu = menu as HTMLElement & { hidePopover?: () => void }
        popoverMenu.hidePopover?.()
      }
    } catch {
      // Ignore environments without :popover-open selector support.
    }
  }
  menuOpen.value = false
}

function handleFallbackOutside(event: PointerEvent) {
  if (supportsPopover || !menuOpen.value || isWide.value) return
  const target = event.target as Node | null
  if (target && !menuRef.value?.contains(target) && !menuButtonRef.value?.contains(target)) {
    menuOpen.value = false
  }
}

function handleFallbackEscape(event: KeyboardEvent) {
  if (supportsPopover || !menuOpen.value || isWide.value) return
  if (event.key === 'Escape') {
    menuOpen.value = false
    menuButtonRef.value?.focus()
  }
}

function syncLayout(force = false) {
  const header = headerRef.value
  const inner = innerRef.value
  const menu = menuRef.value
  if (!header || !inner || !menu) return

  const currentWidth = header.clientWidth
  if (!force && !isWide.value && currentWidth > 0 && currentWidth <= lastCollapsedWidth) {
    return
  }

  let wasOpen = menuOpen.value
  if (supportsPopover) {
    try {
      wasOpen = menu.matches(':popover-open')
    } catch {
      wasOpen = menuOpen.value
    }
  }

  isMeasuring.value = true
  header.classList.add('is-measuring', 'is-wide')
  if (supportsPopover) {
    menu.removeAttribute('popover')
  }

  const fits = inner.scrollWidth <= inner.clientWidth + 1
  if (fits) {
    isWide.value = true
    menuOpen.value = false
    lastCollapsedWidth = 0
  } else {
    header.classList.remove('is-wide')
    isWide.value = false
    lastCollapsedWidth = currentWidth
    if (supportsPopover) {
      menu.setAttribute('popover', 'auto')
      if (wasOpen) {
        try {
          const popoverMenu = menu as HTMLElement & { showPopover?: () => void }
          popoverMenu.showPopover?.()
        } catch {
          menuOpen.value = false
        }
      }
    } else {
      menuOpen.value = wasOpen
    }
  }

  if (rafId !== null && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(rafId)
  }
  if (typeof requestAnimationFrame === 'function') {
    rafId = requestAnimationFrame(() => {
      header.classList.remove('is-measuring')
      isMeasuring.value = false
      rafId = null
    })
  } else {
    header.classList.remove('is-measuring')
    isMeasuring.value = false
  }
}

watch(
  () => [showModelPlazaEntry.value, showStatusMonitorEntry.value, docUrl.value, registrationEnabled.value, isAuthenticated.value],
  async () => {
    await nextTick()
    syncLayout(true)
  }
)

watch(
  () => route?.fullPath,
  () => closeMenu()
)

function handleScroll() {
  isScrolled.value = typeof window !== 'undefined' && window.scrollY > 12
}

onMounted(async () => {
  handleScroll()
  if (typeof window !== 'undefined') {
    window.addEventListener('scroll', handleScroll, { passive: true })
  }
  await nextTick()
  syncLayout(true)
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => syncLayout(false))
    if (headerRef.value) resizeObserver.observe(headerRef.value)
    if (menuRef.value) resizeObserver.observe(menuRef.value)
  }
  if (!supportsPopover) {
    document.addEventListener('pointerdown', handleFallbackOutside)
    document.addEventListener('keydown', handleFallbackEscape)
  }
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('scroll', handleScroll)
  }
  resizeObserver?.disconnect()
  if (rafId !== null && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(rafId)
  }
  if (!supportsPopover) {
    document.removeEventListener('pointerdown', handleFallbackOutside)
    document.removeEventListener('keydown', handleFallbackEscape)
  }
})
</script>

<style scoped>
.pub-header {
  border-block-end: 1px solid transparent;
  background-color: transparent;
  transition:
    background-color 180ms ease-out,
    border-color 180ms ease-out,
    box-shadow 180ms ease-out;
}

.pub-header.is-scrolled {
  border-block-end-color: rgb(var(--c-neutral-200, 226 232 240) / 0.75);
  background-color: rgb(255 255 255 / 0.72);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  box-shadow: 0 1px 12px rgb(15 23 42 / 0.04);
}

.dark .pub-header.is-scrolled {
  border-block-end-color: rgb(255 255 255 / 0.07);
  background-color: rgb(5 8 17 / 0.74);
  box-shadow: 0 1px 16px rgb(0 0 0 / 0.35);
}

@media (prefers-reduced-transparency: reduce) {
  .pub-header.is-scrolled {
    background-color: #ffffff;
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }

  .dark .pub-header.is-scrolled {
    background-color: #050811;
  }
}

.pub-header-inner > * {
  flex-shrink: 0;
  white-space: nowrap;
}

.pub-header-inner > .pub-brand {
  flex-shrink: 1;
  min-inline-size: 0;
}

.pub-header.is-measuring * {
  transition: none !important;
}

.pub-menu-button {
  anchor-name: --pub-menu-button;
}

.pub-menu {
  position: fixed;
  inset: auto;
  inset-block-start: 4.5rem;
  inset-block-start: anchor(--pub-menu-button bottom);
  inset-inline-end: 1rem;
  inline-size: min(82dvw, 18rem);
  max-inline-size: calc(100dvw - 2rem);
  block-size: fit-content;
  max-block-size: calc(100dvh - 5.5rem);
  margin: 0;
  margin-block-start: 0.5rem;
  overflow: auto;
  list-style: none;
  z-index: 50;
}

@supports not selector(:popover-open) {
  .pub-header:not(.is-wide) .pub-menu:not([data-open='true']) {
    display: none;
  }
}

.pub-header:not(.is-wide) .pub-menu:not([popover]):not([data-open='true']) {
  display: none;
}

@media (prefers-reduced-motion: no-preference) {
  .pub-header:not(.is-wide) .pub-menu[popover] {
    opacity: 0;
    translate: 0 -0.25rem;
    transition:
      opacity 0.16s ease-out,
      translate 0.16s ease-out,
      display 0.16s ease-out,
      overlay 0.16s ease-out;
    transition-behavior: allow-discrete;
  }

  .pub-header:not(.is-wide) .pub-menu[popover]:popover-open {
    opacity: 1;
    translate: 0 0;
  }
}

.pub-header.is-wide .pub-menu-button {
  display: none;
}

.pub-header.is-wide .pub-menu {
  position: static;
  display: flex;
  align-items: center;
  gap: 0.25rem;
  inline-size: auto;
  max-inline-size: none;
  block-size: auto;
  max-block-size: none;
  overflow: visible;
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  box-shadow: none;
}

.pub-header.is-wide .pub-menu::backdrop {
  display: none;
}

.pub-nav-link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.375rem;
  border-radius: 0.5rem;
  padding-inline: 0.75rem;
  padding-block: 0.5rem;
  font-size: 0.875rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-600, 71 85 105));
  transition:
    color 150ms ease,
    background-color 150ms ease,
    scale 120ms cubic-bezier(0.23, 1, 0.32, 1);
}

.pub-nav-link:active,
.pub-actions :is(a, button):active {
  scale: 0.97;
}

.dark .pub-nav-link {
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.pub-nav-link:hover {
  color: rgb(var(--c-neutral-900, 15 23 42));
  background-color: rgb(var(--c-neutral-100, 241 245 249));
}

.dark .pub-nav-link:hover {
  color: #ffffff;
  background-color: rgb(var(--c-neutral-800, 30 41 59));
}

.pub-nav-link[aria-current='page'] {
  color: rgb(var(--c-primary-700, 15 118 110));
  background-color: rgb(var(--c-primary-50, 240 253 250));
}

.dark .pub-nav-link[aria-current='page'] {
  color: rgb(var(--c-primary-300, 94 234 212));
  background-color: rgb(var(--c-primary-900, 19 78 74) / 0.35);
}

/* Non-color current-page indicator preserved in forced-colors mode */
.pub-header.is-wide .pub-nav-link[aria-current='page']::after {
  content: '';
  position: absolute;
  inset-inline: 0.625rem;
  inset-block-end: 0.125rem;
  border-block-end: 2px solid currentColor;
}

.pub-header:not(.is-wide) .pub-nav-link[aria-current='page'] {
  border-inline-start: 2px solid currentColor;
}

.pub-status-dot {
  inline-size: 0.375rem;
  block-size: 0.375rem;
  border-radius: 9999px;
  background-color: #10b981;
  flex-shrink: 0;
}

@media (forced-colors: active) {
  .pub-menu {
    border: 1px solid CanvasText;
  }
  .pub-status-dot {
    background-color: Highlight;
  }
}
</style>
