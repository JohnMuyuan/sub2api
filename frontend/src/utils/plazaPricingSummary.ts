import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import {
  BILLING_MODE_IMAGE,
  BILLING_MODE_PER_REQUEST,
  BILLING_MODE_TOKEN,
  BILLING_MODE_VIDEO,
  type BillingMode
} from '@/constants/channel'
import { formatPlazaPrice, plazaOfficialCurrency, type PlazaPriceDisplay } from '@/utils/plazaCurrency'
import { resolveIntervalPrices } from '@/utils/pricing'

const PER_MILLION = 1_000_000

export type PlazaBillingCategory = BillingMode

export interface ModelPriceSummary {
  billingMode: BillingMode
  effectiveRate: number
  hasCustomRate: boolean
  hasPricing: boolean
  paidInput: string | null
  paidOutput: string | null
  paidCacheRead: string | null
  paidPerUnit: string | null
  officialInput: string | null
  officialOutput: string | null
  hasTiers: boolean
  hasTimePricing: boolean
  usesIndependentMediaRate: boolean
}

export interface PlazaPlatformStat {
  platform: string
  modelCount: number
  groupCount: number
}

export interface PlazaOverviewStats {
  platformCount: number
  groupCount: number
  modelCount: number
  platforms: PlazaPlatformStat[]
}

export function getModelBillingMode(model: PlazaModel): BillingMode {
  const mode = model.pricing?.billing_mode
  if (mode === BILLING_MODE_IMAGE || mode === BILLING_MODE_VIDEO || mode === BILLING_MODE_PER_REQUEST) {
    return mode
  }
  return BILLING_MODE_TOKEN
}

export function getEffectiveGroupRate(group: Pick<ModelPlazaGroup, 'rate_multiplier' | 'user_rate_multiplier'>): number {
  return group.user_rate_multiplier ?? group.rate_multiplier
}

export function formatRateMultiplier(rate: number): string {
  const normalized = Number(rate.toPrecision(6))
  return `${normalized}×`
}

export function sortPlazaModels(models: readonly PlazaModel[]): PlazaModel[] {
  return [...models].sort((a, b) => {
    const tokenA = getModelBillingMode(a) === BILLING_MODE_TOKEN
    const tokenB = getModelBillingMode(b) === BILLING_MODE_TOKEN
    if (tokenA !== tokenB) return tokenA ? -1 : 1
    const priceA = a.official_pricing?.output_price ?? null
    const priceB = b.official_pricing?.output_price ?? null
    if (priceA != null && priceB != null && priceA !== priceB) return priceB - priceA
    if (priceA != null && priceB == null) return -1
    if (priceA == null && priceB != null) return 1
    return b.name.localeCompare(a.name)
  })
}

export function summarizeModelPrice(
  model: PlazaModel,
  group: Pick<
    ModelPlazaGroup,
    | 'rate_multiplier'
    | 'user_rate_multiplier'
    | 'image_rate_independent'
    | 'image_rate_multiplier'
    | 'video_rate_independent'
    | 'video_rate_multiplier'
  >,
  priceDisplay?: PlazaPriceDisplay
): ModelPriceSummary {
  const billingMode = getModelBillingMode(model)
  const baseRate = getEffectiveGroupRate(group)
  const usesIndependentMediaRate =
    (billingMode === BILLING_MODE_IMAGE && group.image_rate_independent === true) ||
    (billingMode === BILLING_MODE_VIDEO && group.video_rate_independent === true)

  const effectiveRate =
    billingMode === BILLING_MODE_VIDEO && group.video_rate_independent === true
      ? Math.max(0, group.video_rate_multiplier ?? 1)
      : billingMode === BILLING_MODE_IMAGE && group.image_rate_independent === true
        ? (group.image_rate_multiplier ?? 1)
        : baseRate

  const hasCustomRate =
    !usesIndependentMediaRate &&
    group.user_rate_multiplier != null &&
    group.user_rate_multiplier !== group.rate_multiplier

  const pricing = model.pricing
  const intervals = [...(pricing?.intervals ?? [])].sort((a, b) => a.min_tokens - b.min_tokens)
  const hasTiers = intervals.length > 0
  const hasTimePricing = (model.time_pricing?.periods?.length ?? 0) > 0

  if (billingMode !== BILLING_MODE_TOKEN) {
    const firstIntervalPrice = intervals.find((iv) => iv.per_request_price != null)?.per_request_price ?? null
    const rawUnit = pricing?.per_request_price ?? firstIntervalPrice
    return {
      billingMode,
      effectiveRate,
      hasCustomRate,
      hasPricing: rawUnit != null,
      paidInput: null,
      paidOutput: null,
      paidCacheRead: null,
      paidPerUnit: rawUnit == null ? null : formatPlazaPrice(rawUnit * effectiveRate, 1, 'credit', priceDisplay),
      officialInput: null,
      officialOutput: null,
      hasTiers,
      hasTimePricing,
      usesIndependentMediaRate
    }
  }

  const firstTier = pricing && intervals.length > 0 ? resolveIntervalPrices(intervals[0], pricing) : null
  const rawInput = firstTier?.input_price ?? pricing?.input_price ?? null
  const rawOutput = firstTier?.output_price ?? pricing?.output_price ?? null
  const rawCacheRead = firstTier?.cache_read_price ?? pricing?.cache_read_price ?? null
  const officialCurrency = plazaOfficialCurrency(model, priceDisplay)
  const officialRawInput = model.official_pricing?.input_price ?? null
  const officialRawOutput = model.official_pricing?.output_price ?? null

  return {
    billingMode,
    effectiveRate,
    hasCustomRate,
    hasPricing: rawInput != null || rawOutput != null || rawCacheRead != null,
    paidInput: rawInput == null ? null : formatPlazaPrice(rawInput * effectiveRate, PER_MILLION, 'credit', priceDisplay),
    paidOutput: rawOutput == null ? null : formatPlazaPrice(rawOutput * effectiveRate, PER_MILLION, 'credit', priceDisplay),
    paidCacheRead:
      rawCacheRead == null ? null : formatPlazaPrice(rawCacheRead * effectiveRate, PER_MILLION, 'credit', priceDisplay),
    paidPerUnit: null,
    officialInput:
      officialRawInput == null
        ? null
        : formatPlazaPrice(officialRawInput, PER_MILLION, 'usd', priceDisplay, officialCurrency),
    officialOutput:
      officialRawOutput == null
        ? null
        : formatPlazaPrice(officialRawOutput, PER_MILLION, 'usd', priceDisplay, officialCurrency),
    hasTiers,
    hasTimePricing,
    usesIndependentMediaRate: false
  }
}

export function buildPlazaOverviewStats(groups: readonly ModelPlazaGroup[]): PlazaOverviewStats {
  const uniqueModels = new Set<string>()
  const byPlatform = new Map<string, { models: Set<string>; groupCount: number }>()

  for (const group of groups) {
    if (group.platform && group.platform !== 'composite') {
      const entry = byPlatform.get(group.platform) ?? { models: new Set<string>(), groupCount: 0 }
      entry.groupCount += 1
      for (const model of group.models) {
        entry.models.add(model.name)
      }
      byPlatform.set(group.platform, entry)
    }

    for (const model of group.models) {
      uniqueModels.add(`${model.platform}:${model.name}`)
      if (model.platform && group.platform === 'composite') {
        const entry = byPlatform.get(model.platform) ?? { models: new Set<string>(), groupCount: 0 }
        entry.models.add(model.name)
        byPlatform.set(model.platform, entry)
      }
    }
  }

  const platforms: PlazaPlatformStat[] = [...byPlatform.entries()]
    .map(([platform, info]) => ({
      platform,
      modelCount: info.models.size,
      groupCount: info.groupCount
    }))
    .sort((a, b) => b.modelCount - a.modelCount || a.platform.localeCompare(b.platform))

  return {
    platformCount: platforms.length,
    groupCount: groups.length,
    modelCount: uniqueModels.size,
    platforms
  }
}

export function billingCategoryOrder(mode: BillingMode): number {
  switch (mode) {
    case BILLING_MODE_TOKEN:
      return 0
    case BILLING_MODE_PER_REQUEST:
      return 1
    case BILLING_MODE_IMAGE:
      return 2
    case BILLING_MODE_VIDEO:
      return 3
    default:
      return 4
  }
}
