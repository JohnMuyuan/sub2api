import type { ModelPlazaGroup, PlazaModel, PlazaTimePricingPeriod } from '@/api/modelPlaza'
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
const PER_THOUSAND = 1_000

export type PlazaBillingCategory = BillingMode
export type PlazaTokenUnitScale = '1m' | '1k'

export interface ModelPriceSummary {
  billingMode: BillingMode
  effectiveRate: number
  hasCustomRate: boolean
  hasPricing: boolean
  paidInput: string | null
  paidOutput: string | null
  paidCacheRead: string | null
  paidCacheWrite: string | null
  paidPerUnit: string | null
  officialInput: string | null
  officialOutput: string | null
  hasTiers: boolean
  hasTimePricing: boolean
  timePeriods: PlazaTimePricingPeriod[]
  usesIndependentMediaRate: boolean
  /** Numeric effective output/unit price for sorting; null when unpriced. */
  sortPrice: number | null
}

export interface PlazaModelOffer {
  group: ModelPlazaGroup
  model: PlazaModel
  summary: ModelPriceSummary
}

export interface AggregatedPlazaModel {
  key: string
  name: string
  platform: string
  billingMode: BillingMode
  offers: PlazaModelOffer[]
  bestOffer: PlazaModelOffer
  lowestRate: number
  highestRate: number
  groupCount: number
  hasMultipleGroups: boolean
  hasCache: boolean
  hasTiers: boolean
  hasTimePricing: boolean
  hasPeakRate: boolean
  hasExclusive: boolean
  endpoints: string[]
  sortPrice: number | null
  officialOutputSort: number | null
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

export function formatRateRange(lowest: number, highest: number): string {
  if (Math.abs(highest - lowest) < 0.0001) {
    return formatRateMultiplier(lowest)
  }
  const lo = Number(lowest.toPrecision(6))
  const hi = Number(highest.toPrecision(6))
  return `${lo}–${hi}×`
}

export function inferModelEndpoints(platform: string, billingMode: BillingMode): string[] {
  if (billingMode === BILLING_MODE_IMAGE) return ['/v1/images/generations']
  if (billingMode === BILLING_MODE_VIDEO) return ['/v1/videos']
  switch (platform) {
    case 'anthropic':
      return ['/v1/messages']
    case 'openai':
      return ['/v1/responses', '/v1/chat/completions']
    case 'gemini':
      return ['/v1beta/models', '/v1/chat/completions']
    default:
      return ['/v1/chat/completions']
  }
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
  priceDisplay?: PlazaPriceDisplay,
  unitScale: PlazaTokenUnitScale = '1m'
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
  const hasTiers = intervals.length > 1
  const timePeriods = model.time_pricing?.periods ?? []
  const hasTimePricing = timePeriods.length > 0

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
      paidCacheWrite: null,
      paidPerUnit: rawUnit == null ? null : formatPlazaPrice(rawUnit * effectiveRate, 1, 'credit', priceDisplay),
      officialInput: null,
      officialOutput: null,
      hasTiers,
      hasTimePricing,
      timePeriods,
      usesIndependentMediaRate,
      sortPrice: rawUnit == null ? null : rawUnit * effectiveRate
    }
  }

  const scale = unitScale === '1k' ? PER_THOUSAND : PER_MILLION
  const firstTier = pricing && intervals.length > 0 ? resolveIntervalPrices(intervals[0], pricing) : null
  const rawInput = firstTier?.input_price ?? pricing?.input_price ?? null
  const rawOutput = firstTier?.output_price ?? pricing?.output_price ?? null
  const rawCacheRead = firstTier?.cache_read_price ?? pricing?.cache_read_price ?? null
  const rawCacheWrite = firstTier?.cache_write_price ?? pricing?.cache_write_price ?? null
  const officialCurrency = plazaOfficialCurrency(model, priceDisplay)
  const officialRawInput = model.official_pricing?.input_price ?? null
  const officialRawOutput = model.official_pricing?.output_price ?? null
  const rawSort = rawOutput ?? rawInput

  return {
    billingMode,
    effectiveRate,
    hasCustomRate,
    hasPricing: rawInput != null || rawOutput != null || rawCacheRead != null || rawCacheWrite != null,
    paidInput: rawInput == null ? null : formatPlazaPrice(rawInput * effectiveRate, scale, 'credit', priceDisplay),
    paidOutput: rawOutput == null ? null : formatPlazaPrice(rawOutput * effectiveRate, scale, 'credit', priceDisplay),
    paidCacheRead:
      rawCacheRead == null ? null : formatPlazaPrice(rawCacheRead * effectiveRate, scale, 'credit', priceDisplay),
    paidCacheWrite:
      rawCacheWrite == null ? null : formatPlazaPrice(rawCacheWrite * effectiveRate, scale, 'credit', priceDisplay),
    paidPerUnit: null,
    officialInput:
      officialRawInput == null
        ? null
        : formatPlazaPrice(officialRawInput, scale, 'usd', priceDisplay, officialCurrency),
    officialOutput:
      officialRawOutput == null
        ? null
        : formatPlazaPrice(officialRawOutput, scale, 'usd', priceDisplay, officialCurrency),
    hasTiers,
    hasTimePricing,
    timePeriods,
    usesIndependentMediaRate: false,
    sortPrice: rawSort == null ? null : rawSort * effectiveRate * PER_MILLION
  }
}

/** Merge identical platform:name models across groups so the marketplace renders one card per model. */
export function aggregatePlazaModels(
  groups: readonly ModelPlazaGroup[],
  priceDisplay?: PlazaPriceDisplay,
  unitScale: PlazaTokenUnitScale = '1m'
): AggregatedPlazaModel[] {
  const byKey = new Map<string, PlazaModelOffer[]>()

  for (const group of groups) {
    for (const model of group.models) {
      const key = `${model.platform}:${model.name}`
      const offer: PlazaModelOffer = {
        group,
        model,
        summary: summarizeModelPrice(model, group, priceDisplay, unitScale)
      }
      const list = byKey.get(key) ?? []
      list.push(offer)
      byKey.set(key, list)
    }
  }

  const aggregated: AggregatedPlazaModel[] = []
  for (const [key, offers] of byKey.entries()) {
    offers.sort(
      (a, b) =>
        a.summary.effectiveRate - b.summary.effectiveRate ||
        (a.summary.sortPrice ?? Infinity) - (b.summary.sortPrice ?? Infinity) ||
        a.group.name.localeCompare(b.group.name)
    )
    const best = offers[0]
    const rates = offers.map((o) => o.summary.effectiveRate)
    const lowestRate = Math.min(...rates)
    const highestRate = Math.max(...rates)
    const officialOutputs = offers
      .map((o) => o.model.official_pricing?.output_price)
      .filter((v): v is number => v != null)

    aggregated.push({
      key,
      name: best.model.name,
      platform: best.model.platform,
      billingMode: best.summary.billingMode,
      offers,
      bestOffer: best,
      lowestRate,
      highestRate,
      groupCount: offers.length,
      hasMultipleGroups: offers.length > 1,
      hasCache: offers.some((o) => o.summary.paidCacheRead != null || o.summary.paidCacheWrite != null),
      hasTiers: offers.some((o) => o.summary.hasTiers),
      hasTimePricing: offers.some((o) => o.summary.hasTimePricing),
      hasPeakRate: offers.some((o) => o.group.peak_rate_enabled),
      hasExclusive: offers.some((o) => o.group.is_exclusive),
      endpoints: inferModelEndpoints(best.model.platform, best.summary.billingMode),
      sortPrice: best.summary.sortPrice,
      officialOutputSort: officialOutputs.length > 0 ? Math.max(...officialOutputs) : null
    })
  }

  return aggregated.sort((a, b) => {
    const tokenA = a.billingMode === BILLING_MODE_TOKEN
    const tokenB = b.billingMode === BILLING_MODE_TOKEN
    if (tokenA !== tokenB) return tokenA ? -1 : 1
    if (a.officialOutputSort != null && b.officialOutputSort != null && a.officialOutputSort !== b.officialOutputSort) {
      return b.officialOutputSort - a.officialOutputSort
    }
    if (a.officialOutputSort != null && b.officialOutputSort == null) return -1
    if (a.officialOutputSort == null && b.officialOutputSort != null) return 1
    if (a.sortPrice != null && b.sortPrice != null && a.sortPrice !== b.sortPrice) {
      return b.sortPrice - a.sortPrice
    }
    return b.name.localeCompare(a.name)
  })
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
