<template>
  <div class="grid gap-3 p-4 sm:grid-cols-2 lg:grid-cols-3">
    <article
      v-for="{ model, summary } in entries"
      :key="`${model.platform}:${model.name}`"
      class="flex flex-col justify-between gap-3 rounded-xl border border-gray-200/80 bg-gray-50/50 p-4 transition-colors hover:border-gray-300 dark:border-dark-700/70 dark:bg-dark-900/40 dark:hover:border-dark-600"
    >
      <div class="space-y-2">
        <div class="flex items-start justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <PlatformIcon
              :platform="model.platform as GroupPlatform"
              size="sm"
              class="shrink-0"
              :class="platformIconClass(model.platform)"
              aria-hidden="true"
            />
            <span class="min-w-0 break-all font-mono text-sm font-semibold text-gray-900 dark:text-white">
              {{ model.name }}
            </span>
          </div>
          <button
            type="button"
            class="inline-flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded-md text-gray-500 transition-colors hover:bg-gray-200/70 hover:text-primary-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-primary-300"
            :title="t('modelPlaza.table.copyModelId', { model: model.name })"
            :aria-label="t('modelPlaza.table.copyModelId', { model: model.name })"
            @click="copyToClipboard(model.name)"
          >
            <Icon name="copy" size="xs" aria-hidden="true" />
          </button>
        </div>

        <div class="flex flex-wrap items-center gap-1.5 text-[11px] font-medium">
          <span
            class="inline-flex items-center rounded-md px-1.5 py-0.5 font-mono"
            :class="platformBadgeLightClass(model.platform)"
          >
            {{ formatRateMultiplier(summary.effectiveRate) }}
          </span>
          <span
            v-if="summary.hasCustomRate"
            class="font-mono text-gray-400 line-through dark:text-dark-500"
          >
            {{ formatRateMultiplier(group.rate_multiplier) }}
          </span>
          <span
            v-if="group.platform && model.platform !== group.platform"
            class="rounded-md bg-gray-200/70 px-1.5 py-0.5 text-gray-700 dark:bg-dark-800 dark:text-dark-300"
          >
            {{ platformLabel(model.platform) }}
          </span>
          <span
            v-if="summary.billingMode !== BILLING_MODE_TOKEN"
            class="rounded-md bg-gray-200/70 px-1.5 py-0.5 text-gray-700 dark:bg-dark-800 dark:text-dark-300"
          >
            {{ billingLabel(summary.billingMode) }}
          </span>
          <span
            v-if="summary.hasTiers"
            class="rounded-md bg-gray-200/70 px-1.5 py-0.5 text-gray-600 dark:bg-dark-800 dark:text-dark-300"
          >
            {{ t('modelPlaza.card.tiered') }}
          </span>
          <span
            v-if="summary.hasTimePricing"
            class="rounded-md bg-amber-100/80 px-1.5 py-0.5 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300"
          >
            {{ t('modelPlaza.card.timePricing') }}
          </span>
        </div>
      </div>

      <div class="border-t border-gray-200/70 pt-3 text-xs tabular-nums dark:border-dark-700/60">
        <template v-if="!summary.hasPricing">
          <span class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.detail.noPricing') }}</span>
        </template>

        <template v-else-if="summary.billingMode !== BILLING_MODE_TOKEN">
          <div class="flex items-baseline justify-between gap-2">
            <span class="text-gray-500 dark:text-dark-400">{{ t('modelPlaza.card.effective') }}</span>
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ summary.paidPerUnit }}
              <span class="text-xs font-normal text-gray-500 dark:text-dark-400">{{ unitSuffix(summary.billingMode) }}</span>
            </span>
          </div>
        </template>

        <template v-else>
          <div class="grid grid-cols-2 gap-x-3 gap-y-1.5">
            <div>
              <div class="text-[11px] text-gray-500 dark:text-dark-400">
                {{ t('modelPlaza.table.input') }} {{ t('modelPlaza.table.unitPerMillion') }}
              </div>
              <div class="mt-0.5 text-sm font-semibold text-gray-900 dark:text-white">
                {{ summary.paidInput ?? '-' }}
              </div>
              <div v-if="summary.officialInput" class="text-[11px] text-gray-400 dark:text-dark-500">
                {{ t('modelPlaza.card.officialShort') }} {{ summary.officialInput }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-gray-500 dark:text-dark-400">
                {{ t('modelPlaza.table.output') }} {{ t('modelPlaza.table.unitPerMillion') }}
              </div>
              <div class="mt-0.5 text-sm font-semibold text-gray-900 dark:text-white">
                {{ summary.paidOutput ?? '-' }}
              </div>
              <div v-if="summary.officialOutput" class="text-[11px] text-gray-400 dark:text-dark-500">
                {{ t('modelPlaza.card.officialShort') }} {{ summary.officialOutput }}
              </div>
            </div>
          </div>
          <div
            v-if="summary.paidCacheRead"
            class="mt-2 flex items-center justify-between border-t border-dashed border-gray-200 pt-1.5 text-[11px] text-gray-500 dark:border-dark-700/70 dark:text-dark-400"
          >
            <span>{{ t('modelPlaza.table.basePriceFields.cache_read_price') }}</span>
            <span class="font-medium text-gray-700 dark:text-dark-200">
              {{ summary.paidCacheRead }} {{ t('modelPlaza.table.unitPerMillion') }}
            </span>
          </div>
        </template>
      </div>
    </article>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO, type BillingMode } from '@/constants/channel'
import type { GroupPlatform } from '@/types'
import { platformBadgeLightClass, platformIconClass, platformLabel } from '@/utils/platformColors'
import type { PlazaPriceDisplay } from '@/utils/plazaCurrency'
import { formatRateMultiplier, sortPlazaModels, summarizeModelPrice } from '@/utils/plazaPricingSummary'

const props = defineProps<{
  group: ModelPlazaGroup
  priceDisplay?: PlazaPriceDisplay
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

const entries = computed(() =>
  sortPlazaModels(props.group.models).map((model) => ({
    model,
    summary: summarizeModelPrice(model, props.group, props.priceDisplay)
  }))
)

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
</script>
