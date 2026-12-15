<template>
  <BaseDialog
    :show="model !== null"
    :title="model?.name ?? ''"
    width="normal"
    placement="right"
    :close-on-click-outside="true"
    @close="emit('close')"
  >
    <div v-if="model" class="space-y-6">
      <!-- Identity banner -->
      <div
        class="flex items-start justify-between gap-3 rounded-2xl border border-gray-200/80 bg-gray-50/80 p-4 dark:border-dark-700/80 dark:bg-dark-900/70"
        :style="{ '--drawer-accent': platformAccentColor(model.platform) }"
      >
        <div class="flex min-w-0 items-center gap-3">
          <span
            class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl"
            style="
              color: var(--drawer-accent);
              background-color: color-mix(in srgb, var(--drawer-accent) 14%, transparent);
              box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--drawer-accent) 26%, transparent);
            "
            aria-hidden="true"
          >
            <PlatformIcon :platform="model.platform as GroupPlatform" size="md" />
          </span>
          <div class="min-w-0">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
              {{ platformLabel(model.platform) }}
            </p>
            <p class="mt-0.5 break-all font-mono text-sm font-semibold text-gray-950 dark:text-white">
              {{ model.name }}
            </p>
            <div class="mt-2 flex flex-wrap gap-1.5">
              <span
                v-for="ep in model.endpoints"
                :key="ep"
                class="rounded-md bg-white px-2 py-0.5 font-mono text-[11px] text-gray-600 ring-1 ring-gray-200 dark:bg-dark-800 dark:text-dark-300 dark:ring-dark-700"
              >
                {{ ep }}
              </span>
            </div>
          </div>
        </div>
        <button
          type="button"
          class="btn btn-secondary shrink-0 px-3 py-1.5 text-xs"
          @click="handleCopy('id', model.name)"
        >
          <Icon :name="copiedKey === 'id' ? 'check' : 'copy'" size="xs" aria-hidden="true" />
          {{ copiedKey === 'id' ? t('home.code.copied') : t('home.code.copy') }}
        </button>
      </div>

      <!-- Per-group pricing breakdown -->
      <section class="space-y-3" aria-labelledby="drawer-pricing-heading">
        <div class="flex items-center justify-between gap-2">
          <h4 id="drawer-pricing-heading" class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('modelPlaza.drawer.groupsTitle', { count: model.offers.length }) }}
          </h4>
          <span v-if="model.billingMode === BILLING_MODE_TOKEN" class="text-xs text-gray-500 dark:text-dark-400">
            {{ unitLabel }}
          </span>
        </div>

        <div class="space-y-3">
          <div
            v-for="offer in model.offers"
            :key="offer.group.id"
            class="rounded-2xl border border-gray-200/90 bg-white p-4 dark:border-dark-700/80 dark:bg-dark-900/50"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                <span class="truncate text-sm font-semibold text-gray-900 dark:text-white">
                  {{ offer.group.name }}
                </span>
                <span
                  v-if="offer.group.is_exclusive"
                  class="rounded-md bg-purple-50 px-1.5 py-0.5 text-[11px] font-medium text-purple-700 dark:bg-purple-900/30 dark:text-purple-300"
                >
                  {{ t('modelPlaza.badges.exclusive') }}
                </span>
                <span
                  v-if="offer.group.subscription_type === 'subscription'"
                  class="rounded-md bg-violet-50 px-1.5 py-0.5 text-[11px] font-medium text-violet-700 dark:bg-violet-900/30 dark:text-violet-300"
                >
                  {{ t('modelPlaza.badges.subscription') }}
                </span>
              </div>
              <div class="flex items-center gap-1.5 font-mono text-xs font-semibold tabular-nums">
                <span
                  v-if="offer.summary.hasCustomRate"
                  class="text-gray-400 line-through dark:text-dark-500"
                >
                  {{ formatRateMultiplier(offer.group.rate_multiplier) }}
                </span>
                <span class="rounded-full bg-primary-50 px-2 py-0.5 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-800/60">
                  {{ formatRateMultiplier(offer.summary.effectiveRate) }}
                </span>
              </div>
            </div>

            <p v-if="offer.group.description" class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
              {{ offer.group.description }}
            </p>

            <div class="mt-3 rounded-xl bg-gray-50/90 p-3 text-xs tabular-nums dark:bg-dark-950/60">
              <template v-if="!offer.summary.hasPricing">
                <span class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.detail.noPricing') }}</span>
              </template>
              <template v-else-if="offer.summary.billingMode !== BILLING_MODE_TOKEN">
                <div class="flex items-baseline justify-between gap-2">
                  <span class="text-gray-500 dark:text-dark-400">{{ billingLabel(offer.summary.billingMode) }}</span>
                  <span class="text-base font-bold text-gray-950 dark:text-white">
                    {{ offer.summary.paidPerUnit }}
                    <span class="text-xs font-normal text-gray-500 dark:text-dark-400">
                      {{ unitSuffix(offer.summary.billingMode) }}
                    </span>
                  </span>
                </div>
              </template>
              <template v-else>
                <dl class="grid grid-cols-2 gap-3">
                  <div>
                    <dt class="text-[11px] text-gray-500 dark:text-dark-400">{{ t('modelPlaza.table.input') }}</dt>
                    <dd class="mt-0.5 text-sm font-semibold text-gray-950 dark:text-white">
                      {{ offer.summary.paidInput ?? '-' }}
                    </dd>
                    <dd v-if="offer.summary.officialInput" class="text-[11px] text-gray-400 dark:text-dark-500">
                      {{ t('modelPlaza.card.officialShort') }} {{ offer.summary.officialInput }}
                    </dd>
                  </div>
                  <div>
                    <dt class="text-[11px] text-gray-500 dark:text-dark-400">{{ t('modelPlaza.table.output') }}</dt>
                    <dd class="mt-0.5 text-sm font-semibold text-gray-950 dark:text-white">
                      {{ offer.summary.paidOutput ?? '-' }}
                    </dd>
                    <dd v-if="offer.summary.officialOutput" class="text-[11px] text-gray-400 dark:text-dark-500">
                      {{ t('modelPlaza.card.officialShort') }} {{ offer.summary.officialOutput }}
                    </dd>
                  </div>
                  <div v-if="offer.summary.paidCacheRead">
                    <dt class="text-[11px] text-gray-500 dark:text-dark-400">
                      {{ t('modelPlaza.table.basePriceFields.cache_read_price') }}
                    </dt>
                    <dd class="mt-0.5 text-sm font-medium text-gray-800 dark:text-dark-100">
                      {{ offer.summary.paidCacheRead }}
                    </dd>
                  </div>
                  <div v-if="offer.summary.paidCacheWrite">
                    <dt class="text-[11px] text-gray-500 dark:text-dark-400">
                      {{ t('modelPlaza.table.basePriceFields.cache_write_price') }}
                    </dt>
                    <dd class="mt-0.5 text-sm font-medium text-gray-800 dark:text-dark-100">
                      {{ offer.summary.paidCacheWrite }}
                    </dd>
                  </div>
                </dl>
              </template>
            </div>

            <div v-if="peakLabel(offer.group) || offer.summary.hasTiers" class="mt-2.5 space-y-1 text-[11px]">
              <p v-if="peakLabel(offer.group)" class="flex items-center gap-1 text-amber-700 dark:text-amber-300">
                <Icon name="clock" size="xs" aria-hidden="true" />
                {{ peakLabel(offer.group) }}
              </p>
              <p v-if="offer.summary.hasTiers" class="text-gray-500 dark:text-dark-400">
                {{ t('modelPlaza.drawer.tiersHint') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Ready-to-copy snippet -->
      <section class="space-y-2.5" aria-labelledby="drawer-snippet-heading">
        <div class="flex items-center justify-between gap-2">
          <h4 id="drawer-snippet-heading" class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('modelPlaza.drawer.quickSnippet') }}
          </h4>
          <button
            type="button"
            class="inline-flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-medium text-primary-700 transition-colors hover:bg-primary-50 dark:text-primary-300 dark:hover:bg-primary-950/60"
            @click="handleCopy('snippet', quickSnippet)"
          >
            <Icon :name="copiedKey === 'snippet' ? 'check' : 'copy'" size="xs" aria-hidden="true" />
            {{ copiedKey === 'snippet' ? t('home.code.copied') : t('home.code.copy') }}
          </button>
        </div>
        <div class="drawer-code-box overflow-hidden rounded-xl border border-slate-800 p-3.5">
          <pre class="overflow-x-auto font-mono text-xs leading-6 text-slate-100"><code>{{ quickSnippet }}</code></pre>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <RouterLink
          v-if="isAuthenticated"
          to="/keys"
          class="btn btn-primary px-4 py-2 text-xs font-semibold"
          @click="emit('close')"
        >
          {{ t('modelPlaza.drawer.manageKeys') }}
          <Icon name="arrowRight" size="xs" aria-hidden="true" />
        </RouterLink>
        <RouterLink
          v-else
          :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
          class="btn btn-primary px-4 py-2 text-xs font-semibold"
          @click="emit('close')"
        >
          {{ t('modelPlaza.drawer.signInForRates') }}
          <Icon name="arrowRight" size="xs" aria-hidden="true" />
        </RouterLink>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO, type BillingMode } from '@/constants/channel'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import type { GroupPlatform } from '@/types'
import { formatPeakRateWindow, hasPeakRate, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformAccentColor, platformLabel } from '@/utils/platformColors'
import {
  formatRateMultiplier,
  type AggregatedPlazaModel,
  type PlazaTokenUnitScale
} from '@/utils/plazaPricingSummary'

const props = withDefaults(
  defineProps<{
    model: AggregatedPlazaModel | null
    unitScale?: PlazaTokenUnitScale
  }>(),
  {
    unitScale: '1m'
  }
)

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const copiedKey = ref<string | null>(null)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const unitLabel = computed(() =>
  props.unitScale === '1k' ? t('modelPlaza.card.unitPerThousand') : t('modelPlaza.table.unitPerMillion')
)

const apiBaseUrl = computed(() => {
  const raw = (appStore.cachedPublicSettings?.api_base_url || '').trim()
  if (raw) return raw.replace(/\/+$/, '')
  if (typeof window !== 'undefined' && window.location?.origin && window.location.origin !== 'null') {
    return window.location.origin.replace(/\/+$/, '')
  }
  return 'https://api.example.com'
})

const quickSnippet = computed(() => {
  const m = props.model
  if (!m) return ''
  const base = apiBaseUrl.value
  const safeName = JSON.stringify(m.name)
  if (m.platform === 'anthropic') {
    return [
      `curl ${base}/v1/messages \\`,
      '  -H "x-api-key: sk-your-api-key" \\',
      '  -H "anthropic-version: 2023-06-01" \\',
      '  -H "content-type: application/json" \\',
      `  -d '{"model":${safeName},"max_tokens":256,"messages":[{"role":"user","content":"Hello"}]}'`
    ].join('\n')
  }
  return [
    `curl ${base}/v1/chat/completions \\`,
    '  -H "Authorization: Bearer sk-your-api-key" \\',
    '  -H "Content-Type: application/json" \\',
    `  -d '{"model":${safeName},"messages":[{"role":"user","content":"Hello"}]}'`
  ].join('\n')
})

function billingLabel(mode: BillingMode): string {
  if (mode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perImage')
  if (mode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perSecond')
  return t('modelPlaza.table.perRequest')
}

function unitSuffix(mode: BillingMode): string {
  if (mode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perUnitImage')
  if (mode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perUnitSecond')
  return t('modelPlaza.table.perUnitRequest')
}

function peakLabel(group: ModelPlazaGroup): string {
  if (!hasPeakRate(group)) return ''
  const windowText = formatPeakRateWindow(group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
  return t('modelPlaza.detail.peakNote', { window: windowText, multiplier: group.peak_rate_multiplier })
}

async function handleCopy(key: string, value: string) {
  const ok = await copyToClipboard(value)
  if (!ok) return
  copiedKey.value = key
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    if (copiedKey.value === key) copiedKey.value = null
  }, 1600)
}

onBeforeUnmount(() => {
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.drawer-code-box {
  color-scheme: only dark;
  background-color: #0b1120;
  color: #e2e8f0;
}
</style>
