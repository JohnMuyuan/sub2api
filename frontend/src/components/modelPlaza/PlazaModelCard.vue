<template>
  <article
    class="plaza-model-card"
    :style="{ '--card-accent': platformAccentColor(entry.platform) }"
    data-testid="plaza-model-card"
    :data-model-name="entry.name"
  >
    <!-- Header region -->
    <header class="pmc-header">
      <div class="pmc-identity">
        <span class="pmc-icon-tile" aria-hidden="true">
          <PlatformIcon :platform="entry.platform as GroupPlatform" size="md" />
        </span>
        <div class="min-w-0 flex-1">
          <h3 class="pmc-title-wrap">
            <button
              type="button"
              class="card-trigger pmc-title"
              :title="entry.name"
              @click="emit('select', entry)"
            >
              {{ entry.name }}
            </button>
          </h3>
          <div class="pmc-subrow">
            <span class="truncate text-xs text-gray-500 dark:text-dark-400">
              {{ platformLabel(entry.platform) }}
            </span>
            <span class="pmc-rate-badge" :class="rateBadgeClass">
              {{ formatRateRange(entry.lowestRate, entry.highestRate) }}
            </span>
            <span
              v-if="entry.bestOffer.summary.hasCustomRate"
              class="font-mono text-[11px] text-gray-400 line-through dark:text-dark-500"
            >
              {{ formatRateMultiplier(entry.bestOffer.group.rate_multiplier) }}
            </span>
          </div>
        </div>
      </div>

      <button
        type="button"
        class="pmc-copy-btn"
        :title="t('modelPlaza.table.copyModelId', { model: entry.name })"
        :aria-label="t('modelPlaza.table.copyModelId', { model: entry.name })"
        @click="handleCopy"
      >
        <Icon :name="copied ? 'check' : 'copy'" size="xs" aria-hidden="true" />
      </button>
    </header>

    <!-- Content region: capability chips + hero pricing inset -->
    <div class="pmc-body">
      <div class="pmc-tags">
        <span class="pmc-tag pmc-tag-mono">{{ entry.endpoints[0] }}</span>
        <span v-if="entry.hasCache" class="pmc-tag">{{ t('modelPlaza.card.cacheSupported') }}</span>
        <span v-if="entry.hasTiers" class="pmc-tag">{{ t('modelPlaza.card.tiered') }}</span>
        <span v-if="entry.hasTimePricing" class="pmc-tag pmc-tag-amber">{{ t('modelPlaza.card.timePricing') }}</span>
        <span v-if="entry.hasExclusive" class="pmc-tag pmc-tag-violet">{{ t('modelPlaza.badges.exclusive') }}</span>
      </div>

      <div class="pmc-price-box tabular-nums">
        <template v-if="!summary.hasPricing">
          <div class="flex items-center justify-between text-xs text-gray-400 dark:text-dark-500">
            <span>{{ t('modelPlaza.card.effective') }}</span>
            <span>{{ t('modelPlaza.detail.noPricing') }}</span>
          </div>
        </template>

        <template v-else-if="entry.billingMode !== BILLING_MODE_TOKEN">
          <div class="flex items-baseline justify-between gap-2">
            <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
              {{ billingLabel }}
            </span>
            <div class="text-right">
              <span class="text-lg font-bold tracking-tight text-gray-950 dark:text-white">
                {{ summary.paidPerUnit }}
              </span>
              <span class="ml-1 text-xs font-normal text-gray-500 dark:text-dark-400">
                {{ unitSuffix }}
              </span>
            </div>
          </div>
        </template>

        <template v-else>
          <div class="pmc-price-grid">
            <div class="pmc-price-cell">
              <span class="pmc-price-label">{{ t('modelPlaza.table.input') }}</span>
              <div class="pmc-price-value">
                <span class="text-[17px] font-bold tracking-tight text-gray-950 dark:text-white">
                  {{ summary.paidInput ?? '-' }}
                </span>
                <span class="text-[11px] font-normal text-gray-400 dark:text-dark-500">
                  {{ tokenUnitLabel }}
                </span>
              </div>
              <span
                v-if="showOfficialDiff(summary.paidInput, summary.officialInput)"
                class="text-[11px] text-gray-400 dark:text-dark-500"
              >
                {{ t('modelPlaza.card.officialShort') }} {{ summary.officialInput }}
              </span>
            </div>

            <div class="pmc-price-cell pmc-price-cell-divider">
              <span class="pmc-price-label">{{ t('modelPlaza.table.output') }}</span>
              <div class="pmc-price-value">
                <span class="text-[17px] font-bold tracking-tight text-gray-950 dark:text-white">
                  {{ summary.paidOutput ?? '-' }}
                </span>
                <span class="text-[11px] font-normal text-gray-400 dark:text-dark-500">
                  {{ tokenUnitLabel }}
                </span>
              </div>
              <span
                v-if="showOfficialDiff(summary.paidOutput, summary.officialOutput)"
                class="text-[11px] text-gray-400 dark:text-dark-500"
              >
                {{ t('modelPlaza.card.officialShort') }} {{ summary.officialOutput }}
              </span>
            </div>
          </div>

          <div v-if="summary.paidCacheRead" class="pmc-cache-row">
            <span>{{ t('modelPlaza.table.basePriceFields.cache_read_price') }}</span>
            <span class="font-mono text-[11px] font-medium text-gray-700 dark:text-dark-200">
              {{ summary.paidCacheRead }} {{ tokenUnitLabel }}
            </span>
          </div>
        </template>
      </div>
    </div>

    <!-- Footer region: assigned group chips + detail cue -->
    <footer class="pmc-footer">
      <div class="flex min-w-0 flex-wrap items-center gap-1.5">
        <span
          v-for="offer in visibleGroups"
          :key="offer.group.id"
          class="pmc-group-chip"
          :title="offer.group.name"
        >
          {{ offer.group.name }}
        </span>
        <span v-if="extraGroupCount > 0" class="pmc-group-chip pmc-group-more">
          +{{ extraGroupCount }}
        </span>
      </div>
      <span class="pmc-detail-cue" aria-hidden="true">
        {{ t('modelPlaza.card.details') }}
        <Icon name="arrowRight" size="xs" class="pmc-detail-arrow" />
      </span>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO } from '@/constants/channel'
import type { GroupPlatform } from '@/types'
import { platformAccentColor, platformLabel } from '@/utils/platformColors'
import {
  formatRateMultiplier,
  formatRateRange,
  type AggregatedPlazaModel,
  type PlazaTokenUnitScale
} from '@/utils/plazaPricingSummary'

const props = withDefaults(
  defineProps<{
    entry: AggregatedPlazaModel
    unitScale?: PlazaTokenUnitScale
  }>(),
  {
    unitScale: '1m'
  }
)

const emit = defineEmits<{
  select: [entry: AggregatedPlazaModel]
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const summary = computed(() => props.entry.bestOffer.summary)
const tokenUnitLabel = computed(() =>
  props.unitScale === '1k' ? t('modelPlaza.card.unitPerThousand') : t('modelPlaza.card.unitPerMillionShort')
)
const visibleGroups = computed(() => props.entry.offers.slice(0, 2))
const extraGroupCount = computed(() => Math.max(0, props.entry.offers.length - 2))

const rateBadgeClass = computed(() => {
  if (props.entry.lowestRate < 1) return 'pmc-rate-discount'
  if (props.entry.lowestRate > 1) return 'pmc-rate-premium'
  return 'pmc-rate-base'
})

const billingLabel = computed(() => {
  if (props.entry.billingMode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perImage')
  if (props.entry.billingMode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perSecond')
  return t('modelPlaza.table.perRequest')
})

const unitSuffix = computed(() => {
  if (props.entry.billingMode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perUnitImage')
  if (props.entry.billingMode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perUnitSecond')
  return t('modelPlaza.table.perUnitRequest')
})

function showOfficialDiff(paid: string | null, official: string | null): boolean {
  return !!official && official !== paid
}

async function handleCopy() {
  const ok = await copyToClipboard(props.entry.name)
  if (!ok) return
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
  }, 1600)
}

onBeforeUnmount(() => {
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.plaza-model-card {
  position: relative;
  display: grid;
  grid-template-rows: auto 1fr auto;
  gap: 0.875rem;
  container-type: inline-size;
  overflow: hidden;
  border-radius: 1.125rem;
  border: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.9);
  background-color: #ffffff;
  padding: 1.125rem;
  box-shadow:
    0 1px 2px rgb(15 23 42 / 0.04),
    0 6px 18px -12px rgb(15 23 42 / 0.12),
    inset 0 1px 0 rgb(255 255 255 / 0.9);
  transition:
    border-color 180ms cubic-bezier(0.23, 1, 0.32, 1),
    box-shadow 220ms cubic-bezier(0.23, 1, 0.32, 1),
    transform 220ms cubic-bezier(0.23, 1, 0.32, 1);
}

.dark .plaza-model-card {
  border-color: rgb(255 255 255 / 0.08);
  background-color: rgb(var(--c-neutral-900, 15 23 42) / 0.82);
  box-shadow:
    0 1px 2px rgb(0 0 0 / 0.35),
    0 12px 28px -18px rgb(0 0 0 / 0.7),
    inset 0 1px 0 rgb(255 255 255 / 0.06);
}

/* Soft platform-tinted top sheen revealed on hover/focus */
.plaza-model-card::before {
  content: '';
  position: absolute;
  inset-inline: 0;
  inset-block-start: 0;
  block-size: 5rem;
  pointer-events: none;
  opacity: 0.55;
  background: radial-gradient(
    90% 100% at 12% 0%,
    color-mix(in srgb, var(--card-accent) 12%, transparent),
    transparent 72%
  );
  transition: opacity 200ms ease-out;
}

.dark .plaza-model-card::before {
  opacity: 0.75;
  background: radial-gradient(
    90% 100% at 12% 0%,
    color-mix(in srgb, var(--card-accent) 18%, transparent),
    transparent 74%
  );
}

/* Stretched primary card trigger: keeps copy button independently operable */
.card-trigger {
  cursor: pointer;
  background: transparent;
  border: 0;
  padding: 0;
  text-align: start;
  inline-size: 100%;
}

.card-trigger::after {
  content: '';
  position: absolute;
  inset: 0;
}

.card-trigger:focus-visible {
  outline: none;
}

.plaza-model-card :is(a, button:not(.card-trigger)) {
  position: relative;
  z-index: 1;
}

.plaza-model-card:has(.card-trigger:focus-visible) {
  outline: 2px solid rgb(var(--c-primary-600, 13 148 136));
  outline-offset: 2px;
  border-color: color-mix(in srgb, var(--card-accent) 55%, transparent);
}

.dark .plaza-model-card:has(.card-trigger:focus-visible) {
  outline-color: rgb(var(--c-primary-400, 45 212 191));
}

@media (hover: hover) and (pointer: fine) {
  .plaza-model-card:has(.card-trigger:hover) {
    border-color: color-mix(in srgb, var(--card-accent) 42%, rgb(var(--c-neutral-300, 203 213 225)));
    box-shadow:
      0 2px 6px rgb(15 23 42 / 0.05),
      0 18px 34px -18px color-mix(in srgb, var(--card-accent) 28%, rgb(15 23 42 / 0.25)),
      inset 0 1px 0 rgb(255 255 255 / 0.95);
  }

  .dark .plaza-model-card:has(.card-trigger:hover) {
    border-color: color-mix(in srgb, var(--card-accent) 52%, rgb(255 255 255 / 0.14));
    box-shadow:
      0 2px 8px rgb(0 0 0 / 0.45),
      0 20px 38px -18px color-mix(in srgb, var(--card-accent) 32%, rgb(0 0 0 / 0.85)),
      inset 0 1px 0 rgb(255 255 255 / 0.1);
  }

  .plaza-model-card:has(.card-trigger:hover)::before {
    opacity: 1;
  }

  @media (prefers-reduced-motion: no-preference) {
    .plaza-model-card:has(.card-trigger:hover) {
      transform: translateY(-2px);
    }

    .plaza-model-card:has(.card-trigger:active) {
      transform: translateY(0) scale(0.992);
    }
  }
}

.pmc-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.625rem;
}

.pmc-identity {
  display: flex;
  min-inline-size: 0;
  flex: 1;
  align-items: center;
  gap: 0.75rem;
}

.pmc-icon-tile {
  display: flex;
  inline-size: 2.5rem;
  block-size: 2.5rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 0.75rem;
  color: var(--card-accent);
  background-color: color-mix(in srgb, var(--card-accent) 11%, white);
  box-shadow:
    inset 0 0 0 1px color-mix(in srgb, var(--card-accent) 22%, transparent),
    0 1px 2px rgb(15 23 42 / 0.04);
}

.dark .pmc-icon-tile {
  color: color-mix(in srgb, var(--card-accent) 78%, white);
  background-color: color-mix(in srgb, var(--card-accent) 16%, rgb(15 23 42));
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--card-accent) 32%, transparent);
}

.pmc-title-wrap {
  margin: 0;
  min-inline-size: 0;
}

.pmc-title {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.9rem;
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: -0.015em;
  color: rgb(var(--c-neutral-950, 2 6 23));
}

.dark .pmc-title {
  color: #f8fafc;
}

.pmc-subrow {
  margin-block-start: 0.2rem;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
}

.pmc-rate-badge {
  display: inline-flex;
  align-items: center;
  border-radius: 9999px;
  padding-inline: 0.45rem;
  padding-block: 0.0625rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.6875rem;
  font-weight: 600;
  line-height: 1.35;
}

.pmc-rate-discount {
  background-color: rgb(16 185 129 / 0.12);
  color: #047857;
  box-shadow: inset 0 0 0 1px rgb(16 185 129 / 0.25);
}

.dark .pmc-rate-discount {
  background-color: rgb(16 185 129 / 0.16);
  color: #6ee7b7;
  box-shadow: inset 0 0 0 1px rgb(16 185 129 / 0.3);
}

.pmc-rate-base {
  background-color: rgb(var(--c-neutral-100, 241 245 249));
  color: rgb(var(--c-neutral-700, 51 65 85));
}

.dark .pmc-rate-base {
  background-color: rgb(255 255 255 / 0.08);
  color: rgb(var(--c-neutral-200, 226 232 240));
}

.pmc-rate-premium {
  background-color: rgb(245 158 11 / 0.12);
  color: #b45309;
  box-shadow: inset 0 0 0 1px rgb(245 158 11 / 0.25);
}

.dark .pmc-rate-premium {
  background-color: rgb(245 158 11 / 0.16);
  color: #fcd34d;
  box-shadow: inset 0 0 0 1px rgb(245 158 11 / 0.3);
}

.pmc-copy-btn {
  display: inline-flex;
  inline-size: 2rem;
  block-size: 2rem;
  flex-shrink: 0;
  cursor: pointer;
  align-items: center;
  justify-content: center;
  border-radius: 0.5rem;
  border: 1px solid transparent;
  color: rgb(var(--c-neutral-500, 100 116 139));
  transition:
    color 140ms ease,
    background-color 140ms ease,
    border-color 140ms ease,
    scale 120ms cubic-bezier(0.23, 1, 0.32, 1);
}

.pmc-copy-btn:hover {
  border-color: rgb(var(--c-neutral-200, 226 232 240));
  background-color: rgb(var(--c-neutral-50, 248 250 252));
  color: rgb(var(--c-primary-700, 15 118 110));
}

.dark .pmc-copy-btn:hover {
  border-color: rgb(255 255 255 / 0.12);
  background-color: rgb(255 255 255 / 0.06);
  color: rgb(var(--c-primary-300, 94 234 212));
}

.pmc-copy-btn:active {
  scale: 0.94;
}

.pmc-body {
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  gap: 0.75rem;
}

.pmc-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
}

.pmc-tag {
  display: inline-flex;
  align-items: center;
  border-radius: 0.375rem;
  border: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.85);
  background-color: rgb(var(--c-neutral-50, 248 250 252));
  padding-inline: 0.45rem;
  padding-block: 0.125rem;
  font-size: 0.6875rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-600, 71 85 105));
}

.dark .pmc-tag {
  border-color: rgb(255 255 255 / 0.08);
  background-color: rgb(255 255 255 / 0.04);
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.pmc-tag-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.65rem;
}

.pmc-tag-amber {
  border-color: rgb(245 158 11 / 0.25);
  background-color: rgb(245 158 11 / 0.08);
  color: #b45309;
}

.dark .pmc-tag-amber {
  color: #fcd34d;
}

.pmc-tag-violet {
  border-color: rgb(139 92 246 / 0.25);
  background-color: rgb(139 92 246 / 0.08);
  color: #6d28d9;
}

.dark .pmc-tag-violet {
  color: #c4b5fd;
}

.pmc-price-box {
  border-radius: 0.875rem;
  border: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.7);
  background-color: rgb(var(--c-neutral-50, 248 250 252) / 0.88);
  padding: 0.75rem 0.875rem;
}

.dark .pmc-price-box {
  border-color: rgb(255 255 255 / 0.06);
  background-color: rgb(2 6 23 / 0.55);
}

.pmc-price-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}

.pmc-price-cell {
  display: flex;
  min-inline-size: 0;
  flex-direction: column;
  gap: 0.125rem;
}

.pmc-price-cell-divider {
  border-inline-start: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.85);
  padding-inline-start: 0.75rem;
}

.dark .pmc-price-cell-divider {
  border-inline-start-color: rgb(255 255 255 / 0.08);
}

.pmc-price-label {
  font-size: 0.6875rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-500, 100 116 139));
}

.dark .pmc-price-label {
  color: rgb(var(--c-neutral-400, 148 163 184));
}

.pmc-price-value {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.25rem;
  line-height: 1.2;
}

.pmc-cache-row {
  margin-block-start: 0.625rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  border-block-start: 1px dashed rgb(var(--c-neutral-200, 226 232 240));
  padding-block-start: 0.5rem;
  font-size: 0.6875rem;
  color: rgb(var(--c-neutral-500, 100 116 139));
}

.dark .pmc-cache-row {
  border-block-start-color: rgb(255 255 255 / 0.08);
  color: rgb(var(--c-neutral-400, 148 163 184));
}

.pmc-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  border-block-start: 1px solid rgb(var(--c-neutral-100, 241 245 249));
  padding-block-start: 0.625rem;
}

.dark .pmc-footer {
  border-block-start-color: rgb(255 255 255 / 0.06);
}

.pmc-group-chip {
  max-inline-size: 8.5rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  border-radius: 0.375rem;
  background-color: rgb(var(--c-neutral-100, 241 245 249) / 0.9);
  padding-inline: 0.45rem;
  padding-block: 0.15rem;
  font-size: 0.6875rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-600, 71 85 105));
}

.dark .pmc-group-chip {
  background-color: rgb(255 255 255 / 0.06);
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.pmc-group-more {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.pmc-detail-cue {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.75rem;
  font-weight: 600;
  color: rgb(var(--c-primary-700, 15 118 110));
  opacity: 0.65;
  transition: opacity 160ms ease;
}

.dark .pmc-detail-cue {
  color: rgb(var(--c-primary-400, 45 212 191));
}

.pmc-detail-arrow {
  transition: transform 160ms cubic-bezier(0.23, 1, 0.32, 1);
}

.plaza-model-card:hover .pmc-detail-cue,
.plaza-model-card:focus-within .pmc-detail-cue {
  opacity: 1;
}

@media (prefers-reduced-motion: no-preference) {
  .plaza-model-card:hover .pmc-detail-arrow,
  .plaza-model-card:focus-within .pmc-detail-arrow {
    transform: translateX(2px);
  }
}

@media (hover: none) {
  .pmc-detail-cue {
    opacity: 1;
  }
}

@container (width < 250px) {
  .pmc-price-grid {
    grid-template-columns: 1fr;
    gap: 0.5rem;
  }

  .pmc-price-cell-divider {
    border-inline-start: 0;
    border-block-start: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.85);
    padding-inline-start: 0;
    padding-block-start: 0.5rem;
  }

  .dark .pmc-price-cell-divider {
    border-block-start-color: rgb(255 255 255 / 0.08);
  }
}
</style>
