<template>
  <div class="space-y-6">
    <!-- V2 Catalog Mode Header -->
    <template v-if="isCatalog">
      <header class="catalog-header text-center" :class="{ 'pt-4 sm:pt-7': !embedded }">
        <h1 v-if="!embedded" class="text-3xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-5xl">
          {{ t('modelPlaza.title') }}
        </h1>
        <p v-if="!loading && !error" class="text-sm text-gray-600 dark:text-dark-300" :class="{ 'mt-3': !embedded }">
          {{ t('modelPlaza.catalog.overview', { models: catalog.length, groups: populatedGroupCount }) }}
        </p>
        <label v-if="!loading && !error" class="relative mx-auto mt-5 block max-w-2xl">
          <Icon name="search" class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-gray-400" />
          <input
            ref="searchInputRef"
            v-model="searchQuery"
            type="search"
            :placeholder="t('modelPlaza.catalog.search')"
            :aria-label="t('modelPlaza.catalog.search')"
            class="w-full rounded-2xl border border-gray-200 bg-white py-3.5 pl-12 pr-4 shadow-sm transition focus:border-primary-500 focus:outline-none focus:ring-4 focus:ring-primary-500/10 dark:border-dark-600 dark:bg-dark-800 dark:text-white"
            @keydown.escape="searchQuery = ''"
          />
        </label>
      </header>

      <details
        v-if="!loading && !error && response"
        class="mx-auto max-w-3xl text-center text-xs text-gray-500 dark:text-dark-300"
        data-testid="plaza-currency"
      >
        <summary class="mb-2 cursor-pointer hover:text-primary-600">
          {{ t('modelPlaza.catalog.pricing', { currency: priceDisplay?.settings.customer_currency ?? t('modelPlaza.currency.credits') }) }}
        </summary>
        <div v-if="priceDisplay" class="flex flex-wrap items-center justify-between gap-3">
          <span class="text-sm font-medium text-gray-700 dark:text-dark-200">{{ t('modelPlaza.catalog.sitePrice') + ' · ' + priceDisplay.settings.customer_currency }}</span>
          <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('modelPlaza.currency.reference', { rate: exchangeRateLabel }) }}</span>
        </div>
        <p class="text-xs leading-5 text-gray-500 dark:text-dark-400" :class="{ 'mt-2': priceDisplay }">
          {{ currencyExplanation }}
        </p>
      </details>
    </template>

    <!-- V1 Card-First Hero Header & Search Dock -->
    <template v-else>
      <section
        v-if="!embedded"
        class="plaza-hero relative overflow-hidden rounded-3xl border border-gray-200/80 bg-white px-5 py-8 shadow-sm dark:border-white/[0.08] dark:bg-dark-900/75 sm:px-8 sm:py-10"
      >
        <div class="plaza-hero-glow pointer-events-none absolute inset-0" aria-hidden="true" />
        <div class="relative mx-auto flex max-w-3xl flex-col items-center text-center">
          <div class="inline-flex items-center gap-2 rounded-full border border-primary-200/80 bg-primary-50/80 px-3 py-1 text-xs font-medium text-primary-800 dark:border-primary-800/70 dark:bg-primary-950/60 dark:text-primary-300">
            <span class="h-1.5 w-1.5 rounded-full bg-primary-600 dark:bg-primary-400" aria-hidden="true" />
            <span>{{ t('modelPlaza.stats.kicker') }}</span>
          </div>

          <h1 class="plaza-heading mt-4 text-3xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-4xl lg:text-[2.75rem] lg:leading-[1.08]">
            {{ t('modelPlaza.title') }}
          </h1>
          <p class="plaza-lead mt-3 max-w-xl text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base">
            {{ t('modelPlaza.description') }}
          </p>

          <!-- Wide Search Bar -->
          <div class="relative mt-6 w-full max-w-2xl">
            <Icon
              name="search"
              size="md"
              class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
              aria-hidden="true"
            />
            <input
              ref="searchInputRef"
              v-model="searchQuery"
              type="search"
              :placeholder="t('modelPlaza.filters.searchCommandPlaceholder')"
              :aria-label="t('modelPlaza.filters.searchPlaceholder')"
              class="h-12 w-full rounded-2xl border border-gray-200/90 bg-white/95 pl-12 pr-20 text-sm text-gray-900 shadow-lg shadow-slate-950/[0.04] transition-colors placeholder:text-gray-400 hover:border-gray-300 focus:border-primary-500 focus:outline-none dark:border-white/[0.1] dark:bg-dark-950/90 dark:text-white dark:shadow-black/30 dark:placeholder:text-dark-500 dark:hover:border-white/20 dark:focus:border-primary-400"
              @keydown.escape="searchQuery = ''"
            />
            <div class="absolute right-3 top-1/2 flex -translate-y-1/2 items-center gap-1.5">
              <button
                v-if="searchQuery"
                type="button"
                class="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-white"
                :aria-label="t('common.close')"
                @click="searchQuery = ''"
              >
                <Icon name="x" size="xs" aria-hidden="true" />
              </button>
              <kbd
                v-else
                class="hidden rounded-md border border-gray-200 bg-gray-50 px-1.5 py-0.5 font-mono text-[11px] font-medium text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400 sm:inline-block"
              >
                /
              </kbd>
            </div>
          </div>

          <!-- Compact Live Stats -->
          <dl
            v-if="!loading && !error && response"
            class="mt-5 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-xs tabular-nums text-gray-600 dark:text-dark-300"
          >
            <div class="flex items-center gap-1.5">
              <dt class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.stats.platforms') }}</dt>
              <dd class="font-mono text-sm font-semibold text-gray-950 dark:text-white">{{ overview.platformCount }}</dd>
            </div>
            <span class="h-3 w-px bg-gray-200 dark:bg-dark-700" aria-hidden="true" />
            <div class="flex items-center gap-1.5">
              <dt class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.stats.models') }}</dt>
              <dd class="font-mono text-sm font-semibold text-gray-950 dark:text-white">{{ overview.modelCount }}</dd>
            </div>
            <span class="h-3 w-px bg-gray-200 dark:bg-dark-700" aria-hidden="true" />
            <div class="flex items-center gap-1.5">
              <dt class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.stats.groups') }}</dt>
              <dd class="font-mono text-sm font-semibold text-gray-950 dark:text-white">{{ overview.groupCount }}</dd>
            </div>
          </dl>
        </div>
      </section>

      <!-- Embedded compact search bar -->
      <div v-else class="relative max-w-md">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-500"
          aria-hidden="true"
        />
        <input
          ref="searchInputRef"
          v-model="searchQuery"
          type="search"
          :placeholder="t('modelPlaza.filters.searchCommandPlaceholder')"
          :aria-label="t('modelPlaza.filters.searchPlaceholder')"
          class="input h-10 rounded-xl pl-10 pr-9 text-sm"
          @keydown.escape="searchQuery = ''"
        />
      </div>

      <!-- Compact Currency & Auth Strip -->
      <div
        v-if="!loading && !error && response"
        class="flex flex-col gap-2 rounded-2xl border border-gray-200/75 bg-white/80 px-4 py-3 text-xs dark:border-white/[0.07] dark:bg-dark-900/50"
        data-testid="plaza-currency"
      >
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span v-if="priceDisplay" class="font-medium text-gray-700 dark:text-dark-200">
              {{ t('modelPlaza.currency.customerLabel', { currency: priceDisplay.settings.customer_currency }) }}
            </span>
            <span v-if="priceDisplay" class="font-mono text-[11px] text-gray-500 dark:text-dark-400">
              {{ t('modelPlaza.currency.reference', { rate: exchangeRateLabel }) }}
            </span>
            <span v-else class="text-gray-500 dark:text-dark-400">
              {{ t('modelPlaza.currency.unavailable') }}
            </span>
          </div>

          <p v-if="!isAuthenticated" class="inline-flex items-center gap-1 text-gray-500 dark:text-dark-400">
            <Icon name="infoCircle" size="xs" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
            {{ t('modelPlaza.anonymousHint') }}
          </p>
        </div>

        <details v-if="priceDisplay" class="group text-gray-500 dark:text-dark-400">
          <summary class="inline-flex cursor-pointer list-none items-center gap-1 text-[11px] font-medium text-gray-500 hover:text-gray-800 dark:text-dark-400 dark:hover:text-dark-200">
            <span>{{ t('modelPlaza.currency.detailsToggle') }}</span>
            <Icon name="chevronDown" size="xs" class="transition-transform group-open:rotate-180" aria-hidden="true" />
          </summary>
          <p class="mt-1.5 leading-5">
            {{ t('modelPlaza.currency.explanation', { value: priceDisplay.settings.wallet_unit_value, currency: priceDisplay.settings.wallet_currency }) }}
          </p>
        </details>
      </div>
    </template>

    <!-- Admin Global Markdown Description -->
    <div
      v-if="descriptionHtml"
      class="plaza-description rounded-2xl border border-gray-200/80 bg-white px-5 py-4 text-sm dark:border-white/[0.08] dark:bg-dark-900/60"
      v-html="descriptionHtml"
    />

    <!-- V2 Unauthenticated Hint -->
    <p
      v-if="isCatalog && !isAuthenticated"
      class="flex items-center justify-center gap-1.5 text-xs text-gray-400 dark:text-dark-500"
    >
      <Icon name="infoCircle" size="xs" class="h-3.5 w-3.5" />
      {{ t('modelPlaza.anonymousHint') }}
    </p>

    <!-- Loading Skeleton Grid -->
    <div v-if="loading" class="grid gap-6 lg:grid-cols-[232px_minmax(0,1fr)]">
      <div class="hidden space-y-2 lg:block">
        <div v-for="n in 6" :key="n" class="h-9 rounded-xl bg-gray-200/60 dark:bg-dark-800/70" />
      </div>
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <div
          v-for="n in 6"
          :key="n"
          class="h-48 rounded-2xl border border-gray-200/80 bg-white p-5 dark:border-white/[0.07] dark:bg-dark-900/50"
        >
          <div class="flex items-center gap-3">
            <div class="h-10 w-10 rounded-xl bg-gray-200/70 dark:bg-dark-800" />
            <div class="flex-1 space-y-2">
              <div class="h-3.5 w-3/4 rounded bg-gray-200/70 dark:bg-dark-800" />
              <div class="h-2.5 w-1/3 rounded bg-gray-200/50 dark:bg-dark-800/70" />
            </div>
          </div>
          <div class="mt-8 h-16 rounded-xl bg-gray-100/90 dark:bg-dark-950/60" />
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div
      v-else-if="error"
      class="rounded-2xl border border-red-200 bg-red-50 px-5 py-10 text-center text-sm text-red-600 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
    >
      {{ t('modelPlaza.loadFailed') }}
    </div>

    <!-- V2 Model Comparison Catalog -->
    <PlazaCatalog
      v-else-if="isCatalog"
      v-model:search="searchQuery"
      :entries="catalog"
      :price-display="priceDisplay"
      :performance-enabled="response?.performance_enabled"
    />

    <!-- Main Marketplace Layout (V1 Card-First) -->
    <div v-else data-classic class="grid items-start gap-6 lg:grid-cols-[232px_minmax(0,1fr)]">
      <!-- Left Sticky Sidebar (Desktop) -->
      <aside class="hidden space-y-5 lg:sticky lg:top-24 lg:block" :aria-label="t('modelPlaza.filters.sidebarLabel')">
        <!-- Vendors -->
        <div class="space-y-1.5">
          <div class="flex items-center justify-between px-2">
            <h2 class="text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
              {{ t('modelPlaza.filters.platformLabel') }}
            </h2>
            <button
              v-if="hasActiveFilters"
              type="button"
              class="cursor-pointer text-[11px] font-medium text-primary-700 hover:underline dark:text-primary-400"
              @click="resetFilters"
            >
              {{ t('modelPlaza.filters.reset') }}
            </button>
          </div>
          <div class="space-y-0.5">
            <button
              type="button"
              class="plaza-side-item"
              :class="{ 'is-active': selectedPlatform === 'all' }"
              @click="selectPlatform('all')"
            >
              <span class="flex min-w-0 items-center gap-2">
                <Icon name="grid" size="xs" class="shrink-0 opacity-75" aria-hidden="true" />
                <span class="truncate">{{ t('modelPlaza.filters.allPlatforms') }}</span>
              </span>
              <span class="plaza-side-count">{{ allAggregatedModels.length }}</span>
            </button>
            <button
              v-for="stat in overview.platforms"
              :key="stat.platform"
              type="button"
              class="plaza-side-item"
              :class="{ 'is-active': selectedPlatform === stat.platform }"
              @click="selectPlatform(stat.platform)"
            >
              <span class="flex min-w-0 items-center gap-2">
                <PlatformIcon
                  :platform="stat.platform as GroupPlatform"
                  size="xs"
                  class="shrink-0"
                  :class="platformIconClass(stat.platform)"
                  aria-hidden="true"
                />
                <span class="truncate">{{ platformLabel(stat.platform) }}</span>
              </span>
              <span class="plaza-side-count">{{ stat.modelCount }}</span>
            </button>
          </div>
        </div>

        <!-- Groups -->
        <div v-if="groupOptions.length > 0" class="space-y-1.5 border-t border-gray-200/70 pt-4 dark:border-white/[0.06]">
          <h2 class="px-2 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('modelPlaza.filters.groupLabel') }}
          </h2>
          <div class="max-h-56 space-y-0.5 overflow-y-auto pr-0.5">
            <button
              type="button"
              class="plaza-side-item"
              :class="{ 'is-active': selectedGroupId === 'all' }"
              @click="selectedGroupId = 'all'"
            >
              <span class="truncate">{{ t('modelPlaza.filters.allGroups') }}</span>
              <span class="plaza-side-count">{{ groupOptions.length }}</span>
            </button>
            <button
              v-for="g in visibleGroupOptions"
              :key="g.id"
              type="button"
              class="plaza-side-item"
              :class="{ 'is-active': selectedGroupId === g.id }"
              @click="selectedGroupId = g.id"
            >
              <span class="flex min-w-0 items-center gap-2">
                <span
                  class="h-2 w-2 shrink-0 rounded-full"
                  :style="{ backgroundColor: platformAccentColor(g.platform) }"
                  aria-hidden="true"
                />
                <span class="truncate">{{ g.name }}</span>
              </span>
              <span class="plaza-side-count">{{ formatRateMultiplier(g.rate) }}</span>
            </button>
          </div>
        </div>

        <!-- Rates -->
        <div v-if="rates.length > 1" class="space-y-2 border-t border-gray-200/70 pt-4 dark:border-white/[0.06]">
          <h2 class="px-2 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('modelPlaza.filters.rateLabel') }}
          </h2>
          <div class="flex flex-wrap gap-1.5 px-1">
            <button
              type="button"
              class="plaza-pill-btn"
              :class="{ 'is-active': selectedRate === 'all' }"
              @click="selectedRate = 'all'"
            >
              {{ t('modelPlaza.filters.all') }}
            </button>
            <button
              v-for="r in rates"
              :key="r"
              type="button"
              class="plaza-pill-btn font-mono"
              :class="{ 'is-active': selectedRate === r }"
              @click="selectedRate = r"
            >
              {{ formatRateMultiplier(r) }}
            </button>
          </div>
        </div>

        <!-- Billing Mode (only when >1 mode exists) -->
        <div v-if="availableBillingModes.length > 1" class="space-y-2 border-t border-gray-200/70 pt-4 dark:border-white/[0.06]">
          <h2 class="px-2 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('modelPlaza.filters.billingLabel') }}
          </h2>
          <div class="flex flex-wrap gap-1.5 px-1">
            <button
              type="button"
              class="plaza-pill-btn"
              :class="{ 'is-active': selectedBillingMode === 'all' }"
              @click="selectedBillingMode = 'all'"
            >
              {{ t('modelPlaza.filters.all') }}
            </button>
            <button
              v-for="mode in availableBillingModes"
              :key="mode"
              type="button"
              class="plaza-pill-btn"
              :class="{ 'is-active': selectedBillingMode === mode }"
              @click="selectedBillingMode = mode"
            >
              {{ billingModeLabel(mode) }}
            </button>
          </div>
        </div>
      </aside>

      <!-- Right Main Area -->
      <div class="min-w-0 space-y-4">
        <!-- Mobile / Tablet Filter Strip -->
        <div class="space-y-2.5 lg:hidden">
          <div class="plaza-mobile-scroller scrollbar-hide flex items-center gap-1.5 overflow-x-auto pb-1">
            <button
              type="button"
              class="plaza-pill-btn shrink-0"
              :class="{ 'is-active': selectedPlatform === 'all' }"
              @click="selectPlatform('all')"
            >
              {{ t('modelPlaza.filters.allPlatforms') }}
            </button>
            <button
              v-for="stat in overview.platforms"
              :key="stat.platform"
              type="button"
              class="plaza-pill-btn shrink-0 gap-1.5"
              :class="{ 'is-active': selectedPlatform === stat.platform }"
              @click="selectPlatform(stat.platform)"
            >
              <PlatformIcon :platform="stat.platform as GroupPlatform" size="xs" aria-hidden="true" />
              <span>{{ platformLabel(stat.platform) }}</span>
            </button>
          </div>

          <details
            v-if="groupOptions.length > 1 || rates.length > 1 || availableBillingModes.length > 1"
            class="rounded-2xl border border-gray-200/80 bg-white px-3.5 py-2.5 dark:border-white/[0.08] dark:bg-dark-900/60"
          >
            <summary class="flex cursor-pointer list-none items-center justify-between text-xs font-medium text-gray-700 dark:text-dark-200">
              <span class="inline-flex items-center gap-1.5">
                <Icon name="filter" size="xs" aria-hidden="true" />
                {{ t('modelPlaza.filters.moreFilters') }}
              </span>
              <Icon name="chevronDown" size="xs" aria-hidden="true" />
            </summary>
            <div class="mt-3 space-y-3 border-t border-gray-100 pt-3 dark:border-dark-800">
              <div v-if="groupOptions.length > 1" class="flex flex-wrap gap-1.5">
                <button
                  type="button"
                  class="plaza-pill-btn"
                  :class="{ 'is-active': selectedGroupId === 'all' }"
                  @click="selectedGroupId = 'all'"
                >
                  {{ t('modelPlaza.filters.allGroups') }}
                </button>
                <button
                  v-for="g in visibleGroupOptions"
                  :key="g.id"
                  type="button"
                  class="plaza-pill-btn"
                  :class="{ 'is-active': selectedGroupId === g.id }"
                  @click="selectedGroupId = g.id"
                >
                  {{ g.name }} · {{ formatRateMultiplier(g.rate) }}
                </button>
              </div>
              <div v-if="rates.length > 1" class="flex flex-wrap gap-1.5">
                <button
                  type="button"
                  class="plaza-pill-btn"
                  :class="{ 'is-active': selectedRate === 'all' }"
                  @click="selectedRate = 'all'"
                >
                  {{ t('modelPlaza.filters.all') }}
                </button>
                <button
                  v-for="r in rates"
                  :key="r"
                  type="button"
                  class="plaza-pill-btn font-mono"
                  :class="{ 'is-active': selectedRate === r }"
                  @click="selectedRate = r"
                >
                  {{ formatRateMultiplier(r) }}
                </button>
              </div>
              <div v-if="availableBillingModes.length > 1" class="flex flex-wrap gap-1.5">
                <button
                  type="button"
                  class="plaza-pill-btn"
                  :class="{ 'is-active': selectedBillingMode === 'all' }"
                  @click="selectedBillingMode = 'all'"
                >
                  {{ t('modelPlaza.filters.all') }}
                </button>
                <button
                  v-for="mode in availableBillingModes"
                  :key="mode"
                  type="button"
                  class="plaza-pill-btn"
                  :class="{ 'is-active': selectedBillingMode === mode }"
                  @click="selectedBillingMode = mode"
                >
                  {{ billingModeLabel(mode) }}
                </button>
              </div>
            </div>
          </details>
        </div>

        <!-- Toolbar: count + unit scale + sort + view toggle -->
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <p class="text-xs font-medium tabular-nums text-gray-600 dark:text-dark-300">
              {{
                viewMode === 'cards'
                  ? t('modelPlaza.stats.showingModels', { models: sortedCards.length })
                  : t('modelPlaza.stats.showing', { models: filteredTableModelCount, groups: filteredGroups.length })
              }}
            </p>
            <button
              v-if="hasActiveFilters"
              type="button"
              class="cursor-pointer rounded-full bg-gray-100 px-2.5 py-0.5 text-[11px] font-medium text-gray-600 transition-colors hover:bg-gray-200 hover:text-gray-900 dark:bg-dark-800 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white lg:hidden"
              @click="resetFilters"
            >
              {{ t('modelPlaza.filters.reset') }}
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <!-- Token unit scale (card view) -->
            <div
              v-if="viewMode === 'cards' && hasAnyTokenModel"
              class="inline-flex items-center rounded-xl border border-gray-200/90 bg-white p-0.5 text-xs dark:border-white/[0.09] dark:bg-dark-900"
              role="group"
              :aria-label="t('modelPlaza.view.unitLabel')"
            >
              <button
                type="button"
                class="cursor-pointer rounded-lg px-2 py-1 font-mono font-medium transition-colors"
                :class="unitScale === '1m' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
                :aria-pressed="unitScale === '1m'"
                @click="unitScale = '1m'"
              >
                /1M
              </button>
              <button
                type="button"
                class="cursor-pointer rounded-lg px-2 py-1 font-mono font-medium transition-colors"
                :class="unitScale === '1k' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
                :aria-pressed="unitScale === '1k'"
                @click="unitScale = '1k'"
              >
                /1K
              </button>
            </div>

            <!-- Sort select (card view) -->
            <select
              v-if="viewMode === 'cards'"
              v-model="sortBy"
              :aria-label="t('modelPlaza.sort.label')"
              class="h-8 cursor-pointer rounded-xl border border-gray-200/90 bg-white px-2.5 text-xs font-medium text-gray-700 transition-colors hover:border-gray-300 focus:border-primary-500 focus:outline-none dark:border-white/[0.09] dark:bg-dark-900 dark:text-dark-200"
            >
              <option value="featured">{{ t('modelPlaza.sort.featured') }}</option>
              <option value="price_asc">{{ t('modelPlaza.sort.priceAsc') }}</option>
              <option value="price_desc">{{ t('modelPlaza.sort.priceDesc') }}</option>
              <option value="name">{{ t('modelPlaza.sort.name') }}</option>
            </select>

            <!-- View toggle: Cards (default) | Table -->
            <div
              class="inline-flex items-center rounded-xl border border-gray-200/90 bg-white p-0.5 text-xs dark:border-white/[0.09] dark:bg-dark-900"
              role="group"
              :aria-label="t('modelPlaza.view.label')"
            >
              <button
                type="button"
                data-testid="plaza-view-cards"
                class="inline-flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1 font-medium transition-colors"
                :class="viewMode === 'cards' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                :aria-pressed="viewMode === 'cards'"
                @click="viewMode = 'cards'"
              >
                <Icon name="grid" size="xs" aria-hidden="true" />
                <span>{{ t('modelPlaza.view.cards') }}</span>
              </button>
              <button
                type="button"
                data-testid="plaza-view-table"
                class="inline-flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1 font-medium transition-colors"
                :class="viewMode === 'table' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                :aria-pressed="viewMode === 'table'"
                @click="viewMode = 'table'"
              >
                <Icon name="menu" size="xs" aria-hidden="true" />
                <span>{{ t('modelPlaza.view.table') }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Card Grid (Default) -->
        <template v-if="viewMode === 'cards'">
          <div v-if="sortedCards.length > 0" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            <PlazaModelCard
              v-for="entry in sortedCards"
              :key="entry.key"
              :entry="entry"
              :unit-scale="unitScale"
              @select="selectedModel = $event"
            />
          </div>
          <div
            v-else
            class="rounded-2xl border border-dashed border-gray-300 bg-white/50 px-6 py-16 text-center dark:border-dark-700 dark:bg-dark-900/30"
          >
            <p class="text-sm font-medium text-gray-600 dark:text-dark-300">
              {{ hasActiveFilters ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}
            </p>
            <button
              v-if="hasActiveFilters"
              type="button"
              class="btn btn-secondary mt-4 px-4 py-2 text-xs"
              @click="resetFilters"
            >
              {{ t('modelPlaza.filters.reset') }}
            </button>
          </div>
        </template>

        <!-- Full Pricing Table (Grouped) -->
        <template v-else>
          <div v-if="filteredGroups.length > 0" class="space-y-5">
            <PlazaGroupSection
              v-for="g in filteredGroups"
              :key="g.id"
              :group="g"
              :price-display="priceDisplay"
              view-mode="table"
            />
          </div>
          <div
            v-else
            class="rounded-2xl border border-dashed border-gray-300 bg-white/50 px-6 py-16 text-center text-sm text-gray-500 dark:border-dark-700 dark:bg-dark-900/30 dark:text-dark-400"
          >
            {{ hasActiveFilters ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}
          </div>
        </template>
      </div>
    </div>

    <!-- Model Detail Drawer (V1) -->
    <PlazaModelDetailDrawer
      v-if="!isCatalog"
      :model="selectedModel"
      :unit-scale="unitScale"
      @close="selectedModel = null"
    />
  </div>
</template>

<script setup lang="ts">
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ModelPlazaResponse } from '@/api/modelPlaza'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  BILLING_MODE_IMAGE,
  BILLING_MODE_PER_REQUEST,
  BILLING_MODE_TOKEN,
  BILLING_MODE_VIDEO,
  type BillingMode
} from '@/constants/channel'
import { useAuthStore } from '@/stores/auth'
import type { GroupPlatform } from '@/types'
import { platformAccentColor, platformIconClass, platformLabel } from '@/utils/platformColors'
import { hasPlazaCurrencyRates, type PlazaPriceDisplay } from '@/utils/plazaCurrency'
import {
  aggregatePlazaModels,
  billingCategoryOrder,
  buildPlazaOverviewStats,
  formatRateMultiplier,
  getEffectiveGroupRate,
  getModelBillingMode,
  type AggregatedPlazaModel,
  type PlazaTokenUnitScale
} from '@/utils/plazaPricingSummary'
import type { ModelPlazaMode } from '@/types'
import { buildCatalog } from './plazaCatalog'
import PlazaGroupSection from './PlazaGroupSection.vue'
import PlazaModelCard from './PlazaModelCard.vue'
import PlazaModelDetailDrawer from './PlazaModelDetailDrawer.vue'

const PlazaCatalog = defineAsyncComponent(() => import('./PlazaCatalog.vue'))

type SortOption = 'featured' | 'price_asc' | 'price_desc' | 'name'

const props = defineProps<{
  mode?: ModelPlazaMode
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  embedded?: boolean
  initialPlatform?: string
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const searchInputRef = ref<HTMLInputElement | null>(null)
const selectedPlatform = ref<string>(props.initialPlatform?.trim() || 'all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const selectedBillingMode = ref<BillingMode | 'all'>('all')
const searchQuery = ref('')
const viewMode = ref<'cards' | 'table'>('cards')
const unitScale = ref<PlazaTokenUnitScale>('1m')
const sortBy = ref<SortOption>('featured')
const selectedModel = ref<AggregatedPlazaModel | null>(null)

watch(
  () => props.initialPlatform,
  (next) => {
    selectedPlatform.value = next?.trim() || 'all'
    selectedGroupId.value = 'all'
  }
)

const priceDisplay = computed<PlazaPriceDisplay | undefined>(() => {
  const usdToCny = props.response?.usd_to_cny_rate
  const settings = props.response?.currency
  if (!hasPlazaCurrencyRates(usdToCny, settings)) return undefined
  return { usdToCny: usdToCny!, settings: settings! }
})
const isCatalog = computed(() => props.mode === 'v2')
const populatedGroupCount = computed(() => props.response?.groups.filter(g => g.models.length).length ?? 0)
const catalog = computed(() => buildCatalog(props.response?.groups ?? []))

const currencyExplanation = computed(() => {
  const settings = priceDisplay.value?.settings
  if (!settings) return t(isCatalog.value ? 'modelPlaza.catalog.unavailable' : 'modelPlaza.currency.unavailable')
  return t(isCatalog.value ? 'modelPlaza.catalog.explanation' : 'modelPlaza.currency.explanation', {
    value: settings.wallet_unit_value, currency: settings.wallet_currency
  })
})

const exchangeRateLabel = computed(() =>
  priceDisplay.value?.usdToCny.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 6 })
)

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

// Models the operator marked hidden never reach the filters, stats, or lists.
const rawGroups = computed(() =>
  (props.response?.groups ?? []).flatMap((group) => {
    if (!group.models.some((model) => model.profile?.status === 'hidden')) return [group]
    const models = group.models.filter((model) => model.profile?.status !== 'hidden')
    return models.length ? [{ ...group, models }] : []
  })
)
const overview = computed(() => buildPlazaOverviewStats(rawGroups.value))

watch(
  () => overview.value.platforms.map((p) => p.platform),
  (list) => {
    if (selectedPlatform.value !== 'all' && list.length > 0 && !list.includes(selectedPlatform.value)) {
      selectedPlatform.value = 'all'
    }
  }
)

const groupOptions = computed(() =>
  rawGroups.value
    .map((g) => ({
      id: g.id,
      name: g.name,
      platform: g.platform,
      rate: getEffectiveGroupRate(g),
      modelPlatforms: new Set(g.models.map((m) => m.platform))
    }))
    .sort((a, b) => a.rate - b.rate || a.name.localeCompare(b.name))
)

const visibleGroupOptions = computed(() => {
  if (selectedPlatform.value === 'all') return groupOptions.value
  return groupOptions.value.filter(
    (g) => g.platform === selectedPlatform.value || g.modelPlatforms.has(selectedPlatform.value)
  )
})

const rates = computed(() => [...new Set(rawGroups.value.map(getEffectiveGroupRate))].sort((a, b) => a - b))

watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const availableBillingModes = computed<BillingMode[]>(() => {
  const modes = new Set<BillingMode>()
  for (const g of rawGroups.value) {
    for (const m of g.models) {
      modes.add(getModelBillingMode(m))
    }
  }
  return [...modes].sort((a, b) => billingCategoryOrder(a) - billingCategoryOrder(b))
})

watch(availableBillingModes, (list) => {
  if (selectedBillingMode.value !== 'all' && !list.includes(selectedBillingMode.value)) {
    selectedBillingMode.value = 'all'
  }
})

const hasAnyTokenModel = computed(
  () => availableBillingModes.value.length === 0 || availableBillingModes.value.includes(BILLING_MODE_TOKEN)
)

const allAggregatedModels = computed(() =>
  aggregatePlazaModels(rawGroups.value, priceDisplay.value, unitScale.value)
)

const filteredGroups = computed(() => {
  let groups = rawGroups.value
  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }
  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => getEffectiveGroupRate(g) === selectedRate.value)
  }
  if (selectedPlatform.value !== 'all') {
    const targetPlatform = selectedPlatform.value
    groups = groups
      .filter((g) => g.platform === targetPlatform || g.models.some((m) => m.platform === targetPlatform))
      .map((g) => ({
        ...g,
        models: g.platform === targetPlatform ? g.models : g.models.filter((m) => m.platform === targetPlatform)
      }))
  }
  if (selectedBillingMode.value !== 'all') {
    const targetMode = selectedBillingMode.value
    groups = groups
      .map((g) => ({ ...g, models: g.models.filter((m) => getModelBillingMode(m) === targetMode) }))
      .filter((g) => g.models.length > 0)
  }
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    groups = groups
      .map((g) => {
        const groupMatch = g.name.toLowerCase().includes(q) || platformLabel(g.platform).toLowerCase().includes(q)
        return {
          ...g,
          models: groupMatch
            ? g.models
            : g.models.filter(
                (m) =>
                  m.name.toLowerCase().includes(q) ||
                  platformLabel(m.platform).toLowerCase().includes(q) ||
                  m.platform.toLowerCase().includes(q) ||
                  [m.profile?.display_name, m.provider, ...(m.profile?.tags ?? []), ...(m.profile?.endpoints ?? [])]
                    .some((value) => value?.toLowerCase().includes(q))
              )
        }
      })
      .filter((g) => g.models.length > 0)
  }
  return [...groups].sort(
    (a, b) => getEffectiveGroupRate(a) - getEffectiveGroupRate(b) || a.name.localeCompare(b.name)
  )
})

const filteredTableModelCount = computed(() =>
  filteredGroups.value.reduce((total, g) => total + g.models.length, 0)
)

const filteredCards = computed(() =>
  aggregatePlazaModels(filteredGroups.value, priceDisplay.value, unitScale.value)
)

const sortedCards = computed(() => {
  const list = [...filteredCards.value]
  if (sortBy.value === 'name') {
    return list.sort((a, b) => a.name.localeCompare(b.name))
  }
  if (sortBy.value === 'price_asc') {
    return list.sort((a, b) => (a.sortPrice ?? Infinity) - (b.sortPrice ?? Infinity) || a.name.localeCompare(b.name))
  }
  if (sortBy.value === 'price_desc') {
    return list.sort((a, b) => (b.sortPrice ?? -1) - (a.sortPrice ?? -1) || a.name.localeCompare(b.name))
  }
  return list
})

const hasActiveFilters = computed(
  () =>
    selectedPlatform.value !== 'all' ||
    selectedGroupId.value !== 'all' ||
    selectedRate.value !== 'all' ||
    selectedBillingMode.value !== 'all' ||
    searchQuery.value.trim() !== ''
)

function selectPlatform(platform: string) {
  selectedPlatform.value = platform
  if (selectedGroupId.value !== 'all') {
    const stillVisible = visibleGroupOptions.value.some((g) => g.id === selectedGroupId.value)
    if (!stillVisible) selectedGroupId.value = 'all'
  }
}

function resetFilters() {
  selectedPlatform.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  selectedBillingMode.value = 'all'
  searchQuery.value = ''
}

function billingModeLabel(mode: BillingMode): string {
  if (mode === BILLING_MODE_TOKEN) return t('modelPlaza.filters.billingToken')
  if (mode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perImage')
  if (mode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perSecond')
  if (mode === BILLING_MODE_PER_REQUEST) return t('modelPlaza.table.perRequest')
  return mode
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key !== '/' || event.metaKey || event.ctrlKey || event.altKey) return
  const target = event.target as HTMLElement | null
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)) {
    return
  }
  if (searchInputRef.value) {
    event.preventDefault()
    searchInputRef.value.focus()
  }
}

watch(
  () => [props.response, unitScale.value],
  () => {
    if (!selectedModel.value) return
    const refreshed = allAggregatedModels.value.find((m) => m.key === selectedModel.value?.key) ?? null
    selectedModel.value = refreshed
  }
)

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<style scoped>
.plaza-hero-glow {
  background-image:
    radial-gradient(ellipse 65% 80% at 50% -20%, rgb(var(--c-primary-500, 20 184 166) / 0.14), transparent 72%),
    radial-gradient(circle at 1px 1px, rgb(var(--c-neutral-400, 148 163 184) / 0.16) 1px, transparent 0);
  background-size: 100% 100%, 24px 24px;
  mask-image: linear-gradient(to bottom, black 55%, transparent 100%);
}

.dark .plaza-hero-glow {
  background-image:
    radial-gradient(ellipse 65% 80% at 50% -20%, rgb(var(--c-primary-400, 45 212 191) / 0.16), transparent 72%),
    radial-gradient(circle at 1px 1px, rgb(var(--c-neutral-500, 100 116 139) / 0.22) 1px, transparent 0);
}

.plaza-heading {
  text-wrap: balance;
  letter-spacing: -0.028em;
}

.plaza-lead {
  text-wrap: pretty;
}

.plaza-side-item {
  display: flex;
  inline-size: 100%;
  cursor: pointer;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  border-radius: 0.625rem;
  padding: 0.5rem 0.625rem;
  font-size: 0.8125rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-600, 71 85 105));
  transition:
    background-color 140ms ease,
    color 140ms ease;
}

.dark .plaza-side-item {
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.plaza-side-item:hover {
  background-color: rgb(var(--c-neutral-100, 241 245 249));
  color: rgb(var(--c-neutral-950, 2 6 23));
}

.dark .plaza-side-item:hover {
  background-color: rgb(255 255 255 / 0.06);
  color: #ffffff;
}

.plaza-side-item.is-active {
  background-color: rgb(var(--c-primary-50, 240 253 250));
  color: rgb(var(--c-primary-800, 17 94 89));
  box-shadow: inset 0 0 0 1px rgb(var(--c-primary-200, 153 246 228) / 0.8);
}

.dark .plaza-side-item.is-active {
  background-color: rgb(var(--c-primary-900, 19 78 74) / 0.4);
  color: rgb(var(--c-primary-200, 153 246 228));
  box-shadow: inset 0 0 0 1px rgb(var(--c-primary-500, 20 184 166) / 0.35);
}

.plaza-side-count {
  flex-shrink: 0;
  border-radius: 9999px;
  background-color: rgb(var(--c-neutral-100, 241 245 249));
  padding-inline: 0.4rem;
  padding-block: 0.0625rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  color: rgb(var(--c-neutral-500, 100 116 139));
}

.dark .plaza-side-count {
  background-color: rgb(255 255 255 / 0.07);
  color: rgb(var(--c-neutral-400, 148 163 184));
}

.plaza-side-item.is-active .plaza-side-count {
  background-color: rgb(var(--c-primary-600, 13 148 136) / 0.14);
  color: rgb(var(--c-primary-800, 17 94 89));
}

.dark .plaza-side-item.is-active .plaza-side-count {
  background-color: rgb(var(--c-primary-400, 45 212 191) / 0.18);
  color: rgb(var(--c-primary-200, 153 246 228));
}

.plaza-pill-btn {
  display: inline-flex;
  cursor: pointer;
  align-items: center;
  border-radius: 9999px;
  border: 1px solid rgb(var(--c-neutral-200, 226 232 240));
  background-color: #ffffff;
  padding: 0.3rem 0.7rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: rgb(var(--c-neutral-600, 71 85 105));
  transition:
    background-color 140ms ease,
    border-color 140ms ease,
    color 140ms ease,
    scale 120ms cubic-bezier(0.23, 1, 0.32, 1);
}

.dark .plaza-pill-btn {
  border-color: rgb(255 255 255 / 0.1);
  background-color: rgb(var(--c-neutral-900, 15 23 42) / 0.75);
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.plaza-pill-btn:hover {
  border-color: rgb(var(--c-neutral-300, 203 213 225));
  color: rgb(var(--c-neutral-950, 2 6 23));
}

.dark .plaza-pill-btn:hover {
  border-color: rgb(255 255 255 / 0.2);
  color: #ffffff;
}

.plaza-pill-btn:active {
  scale: 0.97;
}

.plaza-pill-btn.is-active {
  border-color: rgb(var(--c-neutral-900, 15 23 42));
  background-color: rgb(var(--c-neutral-900, 15 23 42));
  color: #ffffff;
}

.dark .plaza-pill-btn.is-active {
  border-color: #ffffff;
  background-color: #ffffff;
  color: rgb(var(--c-neutral-950, 2 6 23));
}

.plaza-mobile-scroller {
  scroll-snap-type: x proximity;
}

.plaza-mobile-scroller > * {
  scroll-snap-align: start;
}

.catalog-header {
  position: relative;
  isolation: isolate;
}

.catalog-header::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset: -1.5rem 0 -6rem;
  mask-image: radial-gradient(ellipse closest-side, black 60%, transparent);
  pointer-events: none;
  background: radial-gradient(ellipse at 34% 32%, rgb(96 165 250 / 15%), transparent 48%),
              radial-gradient(ellipse at 67% 30%, rgb(45 212 191 / 15%), transparent 44%);
}

.plaza-description {
  line-height: 1.7;
  overflow-wrap: anywhere;
}

.plaza-description :deep(h1),
.plaza-description :deep(h2),
.plaza-description :deep(h3) {
  @apply mb-2 mt-3 font-semibold text-gray-900 first:mt-0 dark:text-white;
}

.plaza-description :deep(p) {
  @apply mb-2 text-gray-700 last:mb-0 dark:text-dark-200;
}

.plaza-description :deep(a) {
  @apply text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-300;
}

.plaza-description :deep(ul) {
  @apply mb-2 list-disc pl-5;
}

.plaza-description :deep(ol) {
  @apply mb-2 list-decimal pl-5;
}

.plaza-description :deep(li) {
  @apply mb-0.5 text-gray-700 dark:text-dark-200;
}

.plaza-description :deep(code) {
  @apply rounded bg-gray-100 px-1.5 py-0.5 font-mono text-xs dark:bg-dark-800;
}

.plaza-description :deep(blockquote) {
  @apply my-2 border-l-4 border-gray-300 pl-3 text-gray-600 dark:border-dark-600 dark:text-dark-300;
}
</style>
