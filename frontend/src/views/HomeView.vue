<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-4 py-4 sm:px-6 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            :alt="siteName"
            class="h-9 w-9 shrink-0 rounded-lg object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" aria-hidden="true" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" aria-hidden="true" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            type="button"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" aria-hidden="true" />
            <Icon v-else name="moon" size="md" aria-hidden="true" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          :alt="siteName"
          class="mx-auto mb-6 h-20 w-20 rounded-2xl object-contain"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-gray-600 dark:text-dark-300">
          {{ siteSubtitle }}
        </p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-gray-200 px-4 py-5 text-center text-sm text-gray-500 [overflow-wrap:anywhere] sm:px-6 dark:border-dark-800 dark:text-dark-400">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <!-- Default Official Home Page -->
  <div v-else class="flex min-h-screen flex-col bg-white text-gray-900 dark:bg-dark-950 dark:text-white">
    <PublicNavBar current-path="/home" />

    <main class="flex-1">
      <!-- Hero -->
      <section class="home-hero relative overflow-x-clip">
        <div class="home-hero-grid pointer-events-none absolute inset-0" aria-hidden="true" />
        <div class="relative mx-auto max-w-7xl px-4 pb-16 pt-12 sm:px-6 lg:px-8 lg:pb-24 lg:pt-20">
          <div class="grid items-center gap-10 lg:grid-cols-12 lg:gap-12">
            <!-- Left: Brand & Value Proposition -->
            <div class="min-w-0 space-y-6 lg:col-span-6">
              <div
                class="inline-flex items-center gap-2 rounded-full border border-primary-200/80 bg-primary-50/70 px-3 py-1 text-xs font-medium text-primary-800 dark:border-primary-800/70 dark:bg-primary-950/60 dark:text-primary-300"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-primary-600 dark:bg-primary-400" aria-hidden="true" />
                <span>{{ t('home.hero.kicker') }}</span>
              </div>

              <div class="space-y-3">
                <h1 class="[overflow-wrap:anywhere] text-4xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-5xl lg:text-[3.25rem] lg:leading-[1.08]">
                  {{ siteName }}
                </h1>
                <p class="text-lg font-medium text-gray-800 dark:text-dark-100 sm:text-xl">
                  {{ siteSubtitle }}
                </p>
                <p
                  v-if="showHeroLead"
                  class="max-w-xl text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base"
                >
                  {{ t('home.heroDescription') }}
                </p>
              </div>

              <!-- Primary & Secondary CTAs -->
              <div class="flex flex-wrap items-center gap-3">
                <router-link
                  :to="isAuthenticated ? dashboardPath : '/login'"
                  class="btn btn-primary h-11 px-6 text-sm font-semibold"
                >
                  {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
                  <Icon name="arrowRight" size="sm" :stroke-width="2" aria-hidden="true" />
                </router-link>
                <router-link
                  v-if="showModelPlazaEntry"
                  to="/model-plaza"
                  class="btn btn-secondary h-11 px-5 text-sm font-semibold"
                >
                  <Icon name="grid" size="sm" aria-hidden="true" />
                  {{ t('home.hero.browseModels') }}
                </router-link>
                <router-link
                  v-else
                  to="/key-usage"
                  class="btn btn-secondary h-11 px-5 text-sm font-semibold"
                >
                  <Icon name="key" size="sm" aria-hidden="true" />
                  {{ t('home.tools.keyCta') }}
                </router-link>
              </div>

              <!-- Copyable API Endpoint -->
              <div class="max-w-xl space-y-2.5 pt-1">
                <div
                  class="flex items-center justify-between gap-2 rounded-xl border border-gray-200 bg-gray-50/90 px-3.5 py-2.5 dark:border-dark-800 dark:bg-dark-900/80"
                >
                  <div class="flex min-w-0 items-center gap-2.5">
                    <span class="shrink-0 rounded bg-white px-2 py-0.5 text-[11px] font-medium text-gray-500 ring-1 ring-gray-200 dark:bg-dark-800 dark:text-dark-300 dark:ring-dark-700">
                      {{ t('home.hero.endpointLabel') }}
                    </span>
                    <code class="min-w-0 truncate font-mono text-xs font-medium text-gray-900 dark:text-gray-100 sm:text-sm">
                      {{ apiBaseUrl }}
                    </code>
                  </div>
                  <button
                    type="button"
                    class="inline-flex h-8 shrink-0 cursor-pointer items-center gap-1 rounded-lg px-2.5 text-xs font-medium text-gray-600 transition-colors hover:bg-white hover:text-gray-900 hover:ring-1 hover:ring-gray-200 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white dark:hover:ring-dark-700"
                    :aria-label="t('home.hero.copyEndpoint')"
                    @click="handleCopy('endpoint', apiBaseUrl)"
                  >
                    <Icon :name="copiedKey === 'endpoint' ? 'check' : 'copy'" size="xs" aria-hidden="true" />
                    <span class="hidden sm:inline">{{ copiedKey === 'endpoint' ? t('home.code.copied') : t('home.code.copy') }}</span>
                  </button>
                </div>

                <p v-if="!isAuthenticated" class="flex flex-wrap items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400">
                  <span>{{ t('home.hero.keyOnlyHint') }}</span>
                  <router-link
                    to="/key-usage"
                    class="inline-flex items-center gap-1 font-medium text-primary-700 underline-offset-4 hover:underline dark:text-primary-400"
                  >
                    {{ t('home.hero.keyOnlyLink') }}
                    <Icon name="arrowRight" size="xs" aria-hidden="true" />
                  </router-link>
                </p>
              </div>
            </div>

            <!-- Right: Interactive Multi-Client Code Card -->
            <div class="terminal-container min-w-0 lg:col-span-6">
              <div class="home-code-card overflow-hidden rounded-2xl border border-slate-800 shadow-2xl shadow-slate-950/20 dark:shadow-black/50">
                <!-- Chrome & Tablist -->
                <div class="flex items-center justify-between gap-2 border-b border-slate-800/90 bg-slate-900/90 px-3 pt-2">
                  <div
                    role="tablist"
                    :aria-label="t('home.code.tablistLabel')"
                    class="home-tablist scrollbar-hide flex min-w-0 flex-1 items-center gap-1 overflow-x-auto"
                    @keydown="handleCodeTabKeydown"
                  >
                    <button
                      v-for="tab in codeSnippets"
                      :id="`code-tab-${tab.id}`"
                      :key="tab.id"
                      :ref="(el) => setCodeTabRef(tab.id, el)"
                      type="button"
                      role="tab"
                      class="home-code-tab relative flex-none cursor-pointer whitespace-nowrap px-3 pb-2.5 pt-1.5 text-xs font-medium text-slate-400 transition-colors hover:text-slate-100"
                      :aria-selected="activeCodeTab === tab.id ? 'true' : 'false'"
                      :tabindex="activeCodeTab === tab.id ? 0 : -1"
                      @click="selectCodeTab(tab.id)"
                    >
                      {{ tab.label }}
                    </button>
                  </div>
                  <button
                    type="button"
                    class="mb-1.5 inline-flex h-7 shrink-0 cursor-pointer items-center gap-1 rounded-md border border-slate-700/80 bg-slate-800/80 px-2.5 text-[11px] font-medium text-slate-200 transition-colors hover:border-slate-600 hover:bg-slate-800 hover:text-white"
                    @click="handleCopy(`code-${activeSnippet.id}`, activeSnippet.code)"
                  >
                    <Icon :name="copiedKey === `code-${activeSnippet.id}` ? 'check' : 'copy'" size="xs" aria-hidden="true" />
                    <span>{{ copiedKey === `code-${activeSnippet.id}` ? t('home.code.copied') : t('home.code.copy') }}</span>
                  </button>
                </div>

                <!-- Stacked panels share one grid cell; padding lives on the inner wrapper for hidden="until-found" -->
                <div class="grid">
                  <div
                    v-for="tab in codeSnippets"
                    :key="tab.id"
                    role="tabpanel"
                    :aria-labelledby="`code-tab-${tab.id}`"
                    :tabindex="activeCodeTab === tab.id ? 0 : undefined"
                    :hidden="activeCodeTab === tab.id ? undefined : ('until-found' as any)"
                    class="col-start-1 row-start-1 min-w-0"
                    @beforematch="activeCodeTab = tab.id"
                  >
                    <div class="p-4 sm:p-5">
                      <pre class="overflow-x-auto font-mono text-[12.5px] leading-6 text-slate-100 sm:text-[13px]"><code>{{ tab.code }}</code></pre>
                    </div>
                  </div>
                </div>

                <!-- Footer status bar -->
                <div class="flex flex-wrap items-center justify-between gap-2 border-t border-slate-800/90 bg-slate-900/60 px-4 py-2.5 text-[11px] text-slate-400">
                  <span class="inline-flex items-center gap-1.5 text-emerald-400">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" aria-hidden="true" />
                    {{ t('home.code.statusReady') }}
                  </span>
                  <span class="truncate">{{ t('home.code.envNote') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Supported Platforms Strip -->
      <section
        class="border-y border-gray-200/80 bg-gray-50/70 py-5 dark:border-dark-800/80 dark:bg-dark-900/40"
        :aria-label="t('home.plazaPreview.providerStripLabel')"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="flex flex-wrap items-center justify-center gap-x-3 gap-y-2.5">
            <component
              :is="showModelPlazaEntry ? 'router-link' : 'div'"
              v-for="item in providerStrip"
              :key="item.platform"
              :to="showModelPlazaEntry ? plazaLinkForPlatform(item.platform, item.hasDirectGroup) : undefined"
              class="inline-flex items-center gap-2 rounded-full border border-gray-200/90 bg-white px-3.5 py-1.5 text-xs font-medium text-gray-700 transition-colors dark:border-dark-700/80 dark:bg-dark-900 dark:text-dark-200"
              :class="showModelPlazaEntry ? 'cursor-pointer hover:border-gray-300 hover:text-gray-950 dark:hover:border-dark-600 dark:hover:text-white' : ''"
            >
              <PlatformIcon
                :platform="item.platform as GroupPlatform"
                size="xs"
                :class="platformIconClass(item.platform)"
                aria-hidden="true"
              />
              <span>{{ platformLabel(item.platform) }}</span>
              <span
                v-if="item.modelCount !== null"
                class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] tabular-nums text-gray-500 dark:bg-dark-800 dark:text-dark-400"
              >
                {{ item.modelCount }}
              </span>
            </component>
          </div>
        </div>
      </section>

      <!-- Live Model Plaza Preview -->
      <section
        v-if="modelPlazaEnabled"
        id="models"
        class="mx-auto max-w-7xl px-4 py-16 sm:px-6 lg:px-8 lg:py-24"
        aria-labelledby="home-models-heading"
      >
        <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
              {{ t('home.plazaPreview.kicker') }}
            </p>
            <h2 id="home-models-heading" class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
              {{ t('home.plazaPreview.title') }}
            </h2>
            <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base">
              {{ t('home.plazaPreview.description') }}
            </p>
          </div>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="inline-flex shrink-0 items-center gap-1.5 self-start text-sm font-semibold text-primary-700 transition-colors hover:text-primary-800 dark:text-primary-400 dark:hover:text-primary-300 sm:self-auto"
          >
            {{ t('home.plazaPreview.viewFull') }}
            <Icon name="arrowRight" size="sm" aria-hidden="true" />
          </router-link>
        </div>

        <!-- Auth-gated placeholder -->
        <div
          v-if="!isAuthenticated && modelPlazaRequiresAuth"
          class="mt-8 flex flex-col items-start justify-between gap-4 rounded-2xl border border-gray-200 bg-gray-50/80 p-6 dark:border-dark-800 dark:bg-dark-900/60 sm:flex-row sm:items-center"
        >
          <div class="flex items-start gap-3.5">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white text-gray-700 ring-1 ring-gray-200 dark:bg-dark-800 dark:text-dark-200 dark:ring-dark-700">
              <Icon name="lock" size="sm" aria-hidden="true" />
            </div>
            <div class="space-y-1">
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.plazaPreview.lockedTitle') }}
              </h3>
              <p class="max-w-xl text-sm text-gray-600 dark:text-dark-300">
                {{ t('home.plazaPreview.lockedDesc') }}
              </p>
            </div>
          </div>
          <router-link
            :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
            class="btn btn-primary shrink-0 px-5"
          >
            {{ t('home.plazaPreview.lockedCta') }}
          </router-link>
        </div>

        <!-- Loading -->
        <div v-else-if="plazaLoading" class="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3" :aria-label="t('home.plazaPreview.loading')">
          <div
            v-for="n in 6"
            :key="n"
            class="h-36 rounded-2xl border border-gray-200/80 bg-gray-50/80 p-5 dark:border-dark-800 dark:bg-dark-900/50"
          >
            <div class="h-4 w-2/3 rounded bg-gray-200/80 dark:bg-dark-800" />
            <div class="mt-3 h-3 w-1/3 rounded bg-gray-200/60 dark:bg-dark-800/70" />
            <div class="mt-8 h-3 w-4/5 rounded bg-gray-200/60 dark:bg-dark-800/70" />
          </div>
        </div>

        <!-- Error or empty -->
        <div
          v-else-if="plazaError || allPreviewCandidates.length === 0"
          class="mt-8 rounded-2xl border border-dashed border-gray-300 bg-gray-50/50 px-6 py-10 text-center text-sm text-gray-600 dark:border-dark-700 dark:bg-dark-900/30 dark:text-dark-300"
        >
          {{ plazaError ? t('home.plazaPreview.loadFailed') : t('home.plazaPreview.empty') }}
        </div>

        <!-- Live preview grid -->
        <div v-else class="mt-8 space-y-5">
          <!-- Single-row platform filter tabs -->
          <div
            v-if="previewPlatforms.length > 1"
            role="tablist"
            :aria-label="t('home.plazaPreview.tablistLabel')"
            class="home-tablist scrollbar-hide flex items-center gap-1.5 overflow-x-auto border-b border-gray-200 pb-px dark:border-dark-800"
            @keydown="handlePreviewTabKeydown"
          >
            <button
              v-for="platform in ['all', ...previewPlatforms]"
              :id="`preview-tab-${platform}`"
              :key="platform"
              :ref="(el) => setPreviewTabRef(platform, el)"
              type="button"
              role="tab"
              class="home-preview-tab relative inline-flex flex-none cursor-pointer items-center gap-1.5 whitespace-nowrap px-3.5 py-2.5 text-sm font-medium text-gray-600 transition-colors hover:text-gray-900 dark:text-dark-300 dark:hover:text-white"
              :aria-selected="activePreviewPlatform === platform ? 'true' : 'false'"
              :tabindex="activePreviewPlatform === platform ? 0 : -1"
              @click="selectPreviewPlatform(platform)"
            >
              <PlatformIcon
                v-if="platform !== 'all'"
                :platform="platform as GroupPlatform"
                size="xs"
                :class="platformIconClass(platform)"
                aria-hidden="true"
              />
              <span>{{ platform === 'all' ? t('home.plazaPreview.allPlatforms') : platformLabel(platform) }}</span>
            </button>
          </div>

          <div
            role="tabpanel"
            :aria-labelledby="previewPlatforms.length > 1 ? `preview-tab-${activePreviewPlatform}` : 'home-models-heading'"
            class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
          >
            <article
              v-for="item in visiblePreviewItems"
              :key="`${item.model.platform}:${item.model.name}`"
              class="flex flex-col justify-between gap-4 rounded-2xl border border-gray-200/90 bg-white p-5 transition-colors hover:border-gray-300 dark:border-dark-800 dark:bg-dark-900/60 dark:hover:border-dark-700"
            >
              <div class="space-y-3">
                <div class="flex items-start justify-between gap-2">
                  <div class="flex min-w-0 items-center gap-2.5">
                    <span
                      class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-gray-100 dark:bg-dark-800"
                      aria-hidden="true"
                    >
                      <PlatformIcon
                        :platform="item.model.platform as GroupPlatform"
                        size="sm"
                        :class="platformIconClass(item.model.platform)"
                      />
                    </span>
                    <div class="min-w-0">
                      <h3 class="truncate font-mono text-sm font-semibold text-gray-950 dark:text-white" :title="item.model.name">
                        {{ item.model.name }}
                      </h3>
                      <p class="truncate text-xs text-gray-500 dark:text-dark-400">
                        {{ platformLabel(item.model.platform) }} · {{ item.group.name }}
                      </p>
                    </div>
                  </div>
                  <button
                    type="button"
                    class="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-primary-300"
                    :title="t('modelPlaza.table.copyModelId', { model: item.model.name })"
                    :aria-label="t('modelPlaza.table.copyModelId', { model: item.model.name })"
                    @click="handleCopy(`model-${item.model.platform}:${item.model.name}`, item.model.name)"
                  >
                    <Icon
                      :name="copiedKey === `model-${item.model.platform}:${item.model.name}` ? 'check' : 'copy'"
                      size="xs"
                      aria-hidden="true"
                    />
                  </button>
                </div>

                <div class="flex flex-wrap items-center gap-1.5 text-[11px] font-medium">
                  <span
                    class="inline-flex items-center rounded-md px-2 py-0.5 font-mono"
                    :class="platformBadgeLightClass(item.model.platform)"
                  >
                    {{ formatRateMultiplier(item.summary.effectiveRate) }}
                  </span>
                  <span
                    v-if="item.summary.hasTiers"
                    class="rounded-md bg-gray-100 px-2 py-0.5 text-gray-600 dark:bg-dark-800 dark:text-dark-300"
                  >
                    {{ t('home.plazaPreview.moreTiers') }}
                  </span>
                </div>
              </div>

              <div class="flex items-end justify-between gap-3 border-t border-gray-100 pt-3 text-xs tabular-nums dark:border-dark-800">
                <template v-if="!item.summary.hasPricing">
                  <span class="text-gray-400 dark:text-dark-500">{{ t('modelPlaza.detail.noPricing') }}</span>
                </template>
                <template v-else-if="item.summary.billingMode === BILLING_MODE_TOKEN">
                  <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1 text-gray-600 dark:text-dark-300">
                    <span>
                      {{ t('modelPlaza.table.input') }}
                      <strong class="font-semibold text-gray-900 dark:text-white">{{ item.summary.paidInput ?? '-' }}</strong>
                    </span>
                    <span>
                      {{ t('modelPlaza.table.output') }}
                      <strong class="font-semibold text-gray-900 dark:text-white">{{ item.summary.paidOutput ?? '-' }}</strong>
                    </span>
                    <span class="text-[11px] text-gray-400 dark:text-dark-500">{{ t('home.plazaPreview.perMillionShort') }}</span>
                  </div>
                </template>
                <template v-else>
                  <span class="font-semibold text-gray-900 dark:text-white">
                    {{ item.summary.paidPerUnit }}
                    <span class="font-normal text-gray-500 dark:text-dark-400">{{ unitSuffix(item.summary.billingMode) }}</span>
                  </span>
                </template>

                <router-link
                  :to="plazaLinkForPlatform(item.group.platform, item.group.platform !== 'composite')"
                  class="shrink-0 font-medium text-primary-700 hover:underline dark:text-primary-400"
                  :aria-label="`${item.model.name} - ${t('home.plazaPreview.viewFull')}`"
                >
                  <Icon name="arrowRight" size="xs" aria-hidden="true" />
                </router-link>
              </div>
            </article>
          </div>

          <div v-if="plazaOverview.modelCount > visiblePreviewItems.length" class="pt-2 text-center">
            <router-link to="/model-plaza" class="btn btn-secondary h-10 px-5 text-sm font-medium">
              {{ t('home.plazaPreview.viewAll', { count: plazaOverview.modelCount }) }}
              <Icon name="arrowRight" size="sm" aria-hidden="true" />
            </router-link>
          </div>
        </div>
      </section>

      <!-- Core Capabilities -->
      <section
        id="features"
        class="border-t border-gray-200/80 bg-gray-50/50 py-16 dark:border-dark-800/80 dark:bg-dark-900/30 lg:py-24"
        aria-labelledby="home-features-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
              {{ t('home.bento.kicker') }}
            </p>
            <h2 id="home-features-heading" class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
              {{ t('home.bento.title') }}
            </h2>
            <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base">
              {{ t('home.bento.description') }}
            </p>
          </div>

          <div class="mt-10 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            <article
              v-for="item in capabilityCards"
              :key="item.key"
              class="rounded-2xl border border-gray-200/90 bg-white p-6 transition-colors hover:border-gray-300 dark:border-dark-800 dark:bg-dark-900/70 dark:hover:border-dark-700"
            >
              <div class="mb-4 flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-800/60">
                <Icon :name="item.icon" size="md" aria-hidden="true" />
              </div>
              <h3 class="text-base font-semibold text-gray-950 dark:text-white">
                {{ t(`home.bento.items.${item.key}.title`) }}
              </h3>
              <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                {{ t(`home.bento.items.${item.key}.desc`) }}
              </p>
            </article>
          </div>

          <!-- Status Monitor & Self-Service Tools -->
          <div id="status" class="mt-12 space-y-4">
            <div class="space-y-1">
              <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
                {{ t('home.tools.kicker') }}
              </p>
              <h3 class="text-lg font-semibold text-gray-950 dark:text-white">
                {{ t('home.tools.title') }}
              </h3>
            </div>

            <div class="grid gap-4" :class="showStatusMonitorEntry ? 'md:grid-cols-2' : 'max-w-2xl'">
              <router-link
                v-if="showStatusMonitorEntry"
                to="/monitor"
                data-testid="home-status-monitor-link"
                class="group flex items-start justify-between gap-4 rounded-2xl border border-gray-200/90 bg-white p-5 transition-colors hover:border-primary-300 dark:border-dark-800 dark:bg-dark-900/70 dark:hover:border-primary-700/70"
              >
                <div class="flex min-w-0 items-start gap-3.5">
                  <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200/80 dark:bg-emerald-950/60 dark:text-emerald-300 dark:ring-emerald-800/60">
                    <Icon name="monitorPulse" size="md" aria-hidden="true" />
                  </div>
                  <div class="min-w-0 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-base font-semibold text-gray-950 dark:text-white">
                        {{ t('home.tools.statusTitle') }}
                      </span>
                      <span
                        v-if="!isAuthenticated"
                        class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[11px] font-medium text-gray-600 dark:bg-dark-800 dark:text-dark-300"
                      >
                        {{ t('home.tools.statusAuthBadge') }}
                      </span>
                    </div>
                    <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                      {{ isAuthenticated ? t('home.tools.statusDescAuth') : t('home.tools.statusDescAnon') }}
                    </p>
                    <span class="inline-flex items-center gap-1 pt-1 text-xs font-semibold text-primary-700 dark:text-primary-400">
                      {{ t('home.tools.statusCta') }}
                      <Icon name="arrowRight" size="xs" aria-hidden="true" />
                    </span>
                  </div>
                </div>
              </router-link>

              <router-link
                to="/key-usage"
                class="group flex items-start justify-between gap-4 rounded-2xl border border-gray-200/90 bg-white p-5 transition-colors hover:border-primary-300 dark:border-dark-800 dark:bg-dark-900/70 dark:hover:border-primary-700/70"
              >
                <div class="flex min-w-0 items-start gap-3.5">
                  <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gray-100 text-gray-700 ring-1 ring-gray-200/90 dark:bg-dark-800 dark:text-dark-200 dark:ring-dark-700">
                    <Icon name="key" size="md" aria-hidden="true" />
                  </div>
                  <div class="min-w-0 space-y-1">
                    <span class="block text-base font-semibold text-gray-950 dark:text-white">
                      {{ t('home.tools.keyTitle') }}
                    </span>
                    <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                      {{ t('home.tools.keyDesc') }}
                    </p>
                    <span class="inline-flex items-center gap-1 pt-1 text-xs font-semibold text-primary-700 dark:text-primary-400">
                      {{ t('home.tools.keyCta') }}
                      <Icon name="arrowRight" size="xs" aria-hidden="true" />
                    </span>
                  </div>
                </div>
              </router-link>
            </div>
          </div>
        </div>
      </section>

      <!-- Pricing & Multiplier Explanation -->
      <section
        id="pricing"
        class="border-t border-gray-200/80 py-16 dark:border-dark-800/80 lg:py-24"
        aria-labelledby="home-pricing-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="grid gap-8 lg:grid-cols-12 lg:items-start">
            <!-- Left: Formula & Live Group Multipliers -->
            <div class="space-y-6 lg:col-span-5">
              <div class="space-y-2">
                <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
                  {{ t('home.pricing.kicker') }}
                </p>
                <h2 id="home-pricing-heading" class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
                  {{ t('home.pricing.title') }}
                </h2>
                <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base">
                  {{ t('home.pricing.description') }}
                </p>
              </div>

              <!-- Billing Formula -->
              <div class="rounded-2xl border border-primary-200/80 bg-primary-50/40 p-5 dark:border-primary-800/60 dark:bg-primary-950/25">
                <div class="flex items-center justify-between gap-2 text-xs">
                  <span class="font-medium text-primary-800 dark:text-primary-300">
                    {{ t('home.pricing.formulaLabel') }}
                  </span>
                  <span class="rounded-full bg-white px-2.5 py-0.5 font-mono font-semibold text-primary-700 ring-1 ring-primary-200 dark:bg-dark-900 dark:text-primary-300 dark:ring-primary-800">
                    {{ t('home.pricing.defaultBadge') }}
                  </span>
                </div>
                <p class="mt-3 flex flex-wrap items-center gap-2 font-mono text-sm font-semibold text-gray-950 dark:text-white sm:text-base">
                  <span>{{ t('home.pricing.formulaResult') }}</span>
                  <span class="text-gray-400">=</span>
                  <span>{{ t('home.pricing.formulaBase') }}</span>
                  <span class="text-gray-400">×</span>
                  <span class="text-primary-700 dark:text-primary-300">{{ t('home.pricing.formulaRate') }}</span>
                </p>
              </div>

              <!-- Live Public Group Rates (when available) -->
              <div class="rounded-2xl border border-gray-200/90 bg-white p-5 dark:border-dark-800 dark:bg-dark-900/60">
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('home.pricing.groupsTitle') }}
                </h3>
                <ul v-if="publicRateGroups.length > 0" class="mt-3 divide-y divide-gray-100 dark:divide-dark-800">
                  <li
                    v-for="group in publicRateGroups"
                    :key="group.id"
                    class="flex items-center justify-between gap-3 py-2.5 text-sm first:pt-1 last:pb-0"
                  >
                    <div class="flex min-w-0 items-center gap-2">
                      <PlatformIcon
                        :platform="group.platform as GroupPlatform"
                        size="xs"
                        class="shrink-0"
                        :class="platformIconClass(group.platform)"
                        aria-hidden="true"
                      />
                      <span class="truncate font-medium text-gray-800 dark:text-dark-100">{{ group.name }}</span>
                      <span class="shrink-0 text-xs tabular-nums text-gray-400 dark:text-dark-500">
                        {{ t('home.plazaPreview.platformModels', { count: group.models.length }) }}
                      </span>
                    </div>
                    <span class="shrink-0 rounded-md bg-gray-100 px-2 py-0.5 font-mono text-xs font-semibold tabular-nums text-gray-800 dark:bg-dark-800 dark:text-dark-100">
                      {{ formatRateMultiplier(getEffectiveGroupRate(group)) }}
                    </span>
                  </li>
                </ul>
                <p v-else class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                  {{ t('home.pricing.groupsEmpty') }}
                </p>
              </div>
            </div>

            <!-- Right: 4 Default Pricing Rules + Optional Admin Markdown Notes -->
            <div class="space-y-4 lg:col-span-7">
              <div class="grid gap-4 sm:grid-cols-2">
                <article
                  v-for="card in pricingCards"
                  :key="card.key"
                  class="rounded-2xl border border-gray-200/90 bg-gray-50/50 p-5 dark:border-dark-800 dark:bg-dark-900/40"
                >
                  <div class="mb-3 flex h-9 w-9 items-center justify-center rounded-lg bg-white text-gray-700 ring-1 ring-gray-200/90 dark:bg-dark-800 dark:text-dark-200 dark:ring-dark-700">
                    <Icon :name="card.icon" size="sm" aria-hidden="true" />
                  </div>
                  <h3 class="text-sm font-semibold text-gray-950 dark:text-white">
                    {{ t(`home.pricing.cards.${card.key}.title`) }}
                  </h3>
                  <p class="mt-1.5 text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                    {{ t(`home.pricing.cards.${card.key}.desc`) }}
                  </p>
                </article>
              </div>

              <div
                v-if="plazaDescriptionHtml"
                class="rounded-2xl border border-gray-200/90 bg-white p-5 dark:border-dark-800 dark:bg-dark-900/60"
              >
                <h3 class="mb-2 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('home.pricing.notesTitle') }}
                </h3>
                <div class="home-markdown text-sm text-gray-700 dark:text-dark-200" v-html="plazaDescriptionHtml" />
              </div>

              <div v-if="showModelPlazaEntry" class="pt-1">
                <router-link to="/model-plaza" class="btn btn-secondary h-10 px-5 text-sm font-medium">
                  {{ t('home.pricing.viewPlaza') }}
                  <Icon name="arrowRight" size="sm" aria-hidden="true" />
                </router-link>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 3-Step Quick Start -->
      <section
        id="quickstart"
        class="border-t border-gray-200/80 bg-gray-50/50 py-16 dark:border-dark-800/80 dark:bg-dark-900/30 lg:py-24"
        aria-labelledby="home-steps-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
              {{ t('home.steps.kicker') }}
            </p>
            <h2 id="home-steps-heading" class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
              {{ t('home.steps.title') }}
            </h2>
            <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:text-base">
              {{ t('home.steps.description') }}
            </p>
          </div>

          <ol class="mt-10 grid gap-5 md:grid-cols-3">
            <li
              v-for="(step, idx) in quickSteps"
              :key="step.key"
              class="flex flex-col justify-between gap-4 rounded-2xl border border-gray-200/90 bg-white p-6 dark:border-dark-800 dark:bg-dark-900/70"
            >
              <div class="space-y-3">
                <span class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-gray-900 font-mono text-xs font-semibold text-white dark:bg-white dark:text-gray-900">
                  0{{ idx + 1 }}
                </span>
                <h3 class="text-base font-semibold text-gray-950 dark:text-white">
                  {{ t(`home.steps.items.${step.key}.title`) }}
                </h3>
                <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                  {{ t(`home.steps.items.${step.key}.desc`) }}
                </p>
              </div>
              <button
                v-if="step.key === 'configure'"
                type="button"
                class="inline-flex max-w-full cursor-pointer items-center justify-between gap-2 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-left font-mono text-xs text-gray-700 transition-colors hover:border-gray-300 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:border-dark-600"
                @click="handleCopy('step-endpoint', apiBaseUrl)"
              >
                <span class="truncate">{{ apiBaseUrl }}</span>
                <Icon :name="copiedKey === 'step-endpoint' ? 'check' : 'copy'" size="xs" class="shrink-0" aria-hidden="true" />
              </button>
            </li>
          </ol>
        </div>
      </section>

      <!-- FAQ (non-exclusive native details accordion, no headings inside summary) -->
      <section
        id="faq"
        class="border-t border-gray-200/80 py-16 dark:border-dark-800/80 lg:py-24"
        aria-labelledby="home-faq-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="grid gap-10 lg:grid-cols-12">
            <div class="space-y-2 lg:col-span-4">
              <p class="text-xs font-semibold uppercase tracking-widest text-primary-700 dark:text-primary-400">
                {{ t('home.faq.kicker') }}
              </p>
              <h2 id="home-faq-heading" class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
                {{ t('home.faq.title') }}
              </h2>
              <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-300">
                {{ t('home.faq.description') }}
              </p>
            </div>

            <div class="home-accordion divide-y divide-gray-200 rounded-2xl border border-gray-200/90 bg-white dark:divide-dark-800 dark:border-dark-800 dark:bg-dark-900/60 lg:col-span-8">
              <details
                v-for="item in faqItems"
                :key="item.q"
                class="home-faq-item"
                :open="item.defaultOpen || undefined"
              >
                <summary class="home-faq-summary cursor-pointer px-5 py-4 text-sm font-semibold text-gray-900 transition-colors hover:bg-gray-50/80 dark:text-white dark:hover:bg-dark-800/50 sm:px-6 sm:text-base">
                  <span class="home-faq-chevron" aria-hidden="true">
                    <Icon name="chevronDown" size="sm" />
                  </span>
                  <span>{{ t(item.q) }}</span>
                </summary>
                <div class="px-5 pb-4 pl-12 text-sm leading-relaxed text-gray-600 dark:text-dark-300 sm:px-6 sm:pb-5 sm:pl-[3.25rem]">
                  <p>{{ t(item.a) }}</p>
                </div>
              </details>
            </div>
          </div>
        </div>
      </section>

      <!-- Bottom CTA -->
      <section class="pb-16 lg:pb-24">
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="flex flex-col justify-between gap-6 rounded-3xl border border-gray-200 bg-gray-950 px-6 py-10 text-white dark:border-dark-700 dark:bg-dark-900 sm:px-10 lg:flex-row lg:items-center lg:py-12">
            <div class="max-w-xl space-y-2">
              <h2 class="text-2xl font-bold tracking-tight sm:text-3xl">
                {{ t('home.ctaBanner.title') }}
              </h2>
              <p class="text-sm leading-relaxed text-slate-300 sm:text-base">
                {{ ctaBannerDescription }}
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <router-link
                :to="ctaPrimaryTo"
                class="inline-flex h-11 items-center gap-2 rounded-xl bg-white px-5 text-sm font-semibold text-gray-950 transition-colors hover:bg-gray-100"
              >
                {{ ctaPrimaryLabel }}
                <Icon name="arrowRight" size="sm" aria-hidden="true" />
              </router-link>
              <router-link
                v-if="showModelPlazaEntry"
                to="/model-plaza"
                class="inline-flex h-11 items-center rounded-xl border border-white/20 px-5 text-sm font-semibold text-white transition-colors hover:bg-white/10"
              >
                {{ t('home.ctaBanner.secondaryPlaza') }}
              </router-link>
              <router-link
                to="/key-usage"
                class="inline-flex h-11 items-center rounded-xl border border-white/20 px-5 text-sm font-semibold text-white transition-colors hover:bg-white/10"
              >
                {{ t('home.ctaBanner.secondaryKey') }}
              </router-link>
            </div>
          </div>
        </div>
      </section>
    </main>

    <!-- Footer -->
    <footer class="border-t border-gray-200/80 bg-gray-50/60 py-10 dark:border-dark-800/80 dark:bg-dark-900/40">
      <div class="mx-auto flex max-w-7xl flex-col justify-between gap-6 px-4 sm:px-6 md:flex-row md:items-center lg:px-8">
        <div class="space-y-2">
          <div class="flex items-center gap-2.5">
            <span class="flex h-7 w-7 items-center justify-center overflow-hidden rounded-lg bg-white ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700">
              <img :src="siteLogo || '/logo.svg'" :alt="siteName" class="h-full w-full object-contain" />
            </span>
            <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ siteName }}</span>
          </div>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-gray-600 dark:text-dark-300">
          <router-link to="/home" class="transition-colors hover:text-gray-950 dark:hover:text-white">
            {{ t('home.nav.home') }}
          </router-link>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="transition-colors hover:text-gray-950 dark:hover:text-white"
          >
            {{ t('nav.modelPlaza') }}
          </router-link>
          <router-link
            v-if="showStatusMonitorEntry"
            to="/monitor"
            class="transition-colors hover:text-gray-950 dark:hover:text-white"
          >
            {{ t('home.nav.status') }}
          </router-link>
          <router-link to="/key-usage" class="transition-colors hover:text-gray-950 dark:hover:text-white">
            {{ t('home.nav.keyUsage') }}
          </router-link>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="transition-colors hover:text-gray-950 dark:hover:text-white"
          >
            {{ t('home.docs') }}
          </a>
          <span v-if="contactInfo" class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('home.footer.contact') }}:
            <a
              v-if="contactHref"
              :href="contactHref"
              target="_blank"
              rel="noopener noreferrer"
              class="text-gray-700 underline underline-offset-4 hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
            >
              {{ contactInfo }}
            </a>
            <span v-else class="text-gray-700 dark:text-dark-200">{{ contactInfo }}</span>
          </span>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import { computed, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import { getModelPlaza, type ModelPlazaGroup, type ModelPlazaResponse, type PlazaModel } from '@/api/modelPlaza'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import PublicNavBar from '@/components/public/PublicNavBar.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO, type BillingMode } from '@/constants/channel'
import { isHiddenUserRoute } from '@/constants/sidebarMenu'
import { useAppStore, useAuthStore } from '@/stores'
import type { GroupPlatform } from '@/types'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { platformBadgeLightClass, platformIconClass, platformLabel } from '@/utils/platformColors'
import { hasPlazaCurrencyRates, type PlazaPriceDisplay } from '@/utils/plazaCurrency'
import {
  buildPlazaOverviewStats,
  formatRateMultiplier,
  getEffectiveGroupRate,
  sortPlazaModels,
  summarizeModelPrice,
  type ModelPriceSummary
} from '@/utils/plazaPricingSummary'
import { sanitizeUrl } from '@/utils/url'

type CodeTabId = 'claude' | 'codex' | 'openai' | 'gemini' | 'curl'

interface PreviewItem {
  model: PlazaModel
  group: ModelPlazaGroup
  summary: ModelPriceSummary
}

const DEFAULT_STRIP_PLATFORMS = [
  'anthropic',
  'openai',
  'gemini',
  'deepseek',
  'grok',
  'qwen',
  'kimi',
  'zhipu',
  'minimax'
] as const

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const { isDark, toggle: toggleTheme } = useSiteColorMode()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true })
)
const siteSubtitle = computed(() => settings.value?.site_subtitle || t('home.heroSubtitle'))
const showHeroLead = computed(() => siteSubtitle.value.trim() !== t('home.heroDescription').trim())
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || appStore.docUrl || ''))
const contactInfo = computed(() => (settings.value?.contact_info || '').trim())
const contactHref = computed(() => (contactInfo.value ? sanitizeUrl(contactInfo.value) : ''))
const homeContent = computed(() => settings.value?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => settings.value?.compact_home_enabled === true)
const registrationEnabled = computed(() => settings.value?.registration_enabled === true)

const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const apiBaseUrl = computed(() => {
  const raw = (settings.value?.api_base_url || '').trim()
  if (raw) return raw.replace(/\/+$/, '')
  if (typeof window !== 'undefined' && window.location?.origin && window.location.origin !== 'null') {
    return window.location.origin.replace(/\/+$/, '')
  }
  return 'https://api.example.com'
})

const isAuthenticated = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
const currentYear = computed(() => new Date().getFullYear())

const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const modelPlazaRequiresAuth = computed(() => settings.value?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value)
)
const showStatusMonitorEntry = computed(
  () =>
    isFeatureFlagEnabled(FeatureFlags.channelMonitor) &&
    (isAdmin.value || !isHiddenUserRoute('/monitor', settings.value?.user_sidebar_hidden_items))
)

// Copy state with short inline feedback
const copiedKey = ref<string | null>(null)
let copyTimer: ReturnType<typeof setTimeout> | null = null

async function handleCopy(key: string, value: string) {
  const ok = await copyToClipboard(value)
  if (!ok) return
  copiedKey.value = key
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    if (copiedKey.value === key) copiedKey.value = null
  }, 1800)
}

// Interactive Hero code tabs
const activeCodeTab = ref<CodeTabId>('claude')
const codeTabRefs = new Map<CodeTabId, HTMLButtonElement>()

function setCodeTabRef(id: CodeTabId, el: Element | ComponentPublicInstance | null) {
  if (el instanceof HTMLButtonElement) codeTabRefs.set(id, el)
  else codeTabRefs.delete(id)
}

const codeSnippets = computed<Array<{ id: CodeTabId; label: string; code: string }>>(() => {
  const base = apiBaseUrl.value
  return [
    {
      id: 'claude',
      label: 'Claude Code',
      code: [
        `export ANTHROPIC_BASE_URL="${base}"`,
        `export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"`,
        '',
        'claude'
      ].join('\n')
    },
    {
      id: 'codex',
      label: 'Codex',
      code: [
        '# ~/.codex/config.toml',
        'model_provider = "gateway"',
        '',
        '[model_providers.gateway]',
        `base_url = "${base}/v1"`,
        'wire_api = "responses"'
      ].join('\n')
    },
    {
      id: 'openai',
      label: 'OpenAI SDK',
      code: [
        'from openai import OpenAI',
        '',
        'client = OpenAI(',
        `    base_url="${base}/v1",`,
        '    api_key="sk-your-api-key",',
        ')',
        'resp = client.chat.completions.create(',
        '    model="gpt-5",',
        '    messages=[{"role": "user", "content": "Hello"}],',
        ')'
      ].join('\n')
    },
    {
      id: 'gemini',
      label: 'Gemini CLI',
      code: [
        `export GOOGLE_GEMINI_BASE_URL="${base}"`,
        `export GEMINI_API_KEY="sk-your-api-key"`,
        '',
        'gemini'
      ].join('\n')
    },
    {
      id: 'curl',
      label: 'cURL',
      code: [
        `curl ${base}/v1/chat/completions \\`,
        '  -H "Authorization: Bearer sk-your-api-key" \\',
        '  -H "Content-Type: application/json" \\',
        '  -d \'{"model":"gpt-5","messages":[{"role":"user","content":"Hi"}]}\''
      ].join('\n')
    }
  ]
})

const activeSnippet = computed(
  () => codeSnippets.value.find((item) => item.id === activeCodeTab.value) ?? codeSnippets.value[0]
)

function selectCodeTab(id: CodeTabId, focus = false) {
  activeCodeTab.value = id
  const btn = codeTabRefs.get(id)
  if (focus) btn?.focus()
  btn?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
}

function handleCodeTabKeydown(event: KeyboardEvent) {
  const ids = codeSnippets.value.map((s) => s.id)
  const index = ids.indexOf(activeCodeTab.value)
  if (index === -1) return
  let nextIndex = -1
  if (event.key === 'ArrowRight') nextIndex = (index + 1) % ids.length
  else if (event.key === 'ArrowLeft') nextIndex = (index - 1 + ids.length) % ids.length
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = ids.length - 1
  if (nextIndex >= 0) {
    event.preventDefault()
    selectCodeTab(ids[nextIndex], true)
  }
}

// Live Model Plaza preview fetch
const plazaData = ref<ModelPlazaResponse | null>(null)
const plazaLoading = ref(false)
const plazaError = ref(false)
let plazaAbort: AbortController | null = null

const shouldFetchPlaza = computed(
  () => !hasHomeContent.value && !compactHomeEnabled.value && showModelPlazaEntry.value
)

async function loadPlazaPreview() {
  if (!shouldFetchPlaza.value) return
  plazaAbort?.abort()
  const controller = new AbortController()
  plazaAbort = controller
  plazaLoading.value = true
  plazaError.value = false
  try {
    plazaData.value = await getModelPlaza({ signal: controller.signal })
  } catch (err) {
    if ((err as { name?: string })?.name === 'CanceledError' || (err as { name?: string })?.name === 'AbortError') {
      return
    }
    plazaError.value = true
    plazaData.value = null
  } finally {
    if (plazaAbort === controller) {
      plazaLoading.value = false
    }
  }
}

const priceDisplay = computed<PlazaPriceDisplay | undefined>(() => {
  const usdToCny = plazaData.value?.usd_to_cny_rate
  const currency = plazaData.value?.currency
  if (!hasPlazaCurrencyRates(usdToCny, currency)) return undefined
  return { usdToCny: usdToCny!, settings: currency! }
})

const plazaOverview = computed(() => buildPlazaOverviewStats(plazaData.value?.groups ?? []))

const directGroupPlatforms = computed(
  () => new Set((plazaData.value?.groups ?? []).map((g) => g.platform).filter((p) => p && p !== 'composite'))
)

const providerStrip = computed(() => {
  if (plazaOverview.value.platforms.length > 0) {
    return plazaOverview.value.platforms.map((stat) => ({
      platform: stat.platform,
      modelCount: stat.modelCount > 0 ? stat.modelCount : null,
      hasDirectGroup: directGroupPlatforms.value.has(stat.platform)
    }))
  }
  return DEFAULT_STRIP_PLATFORMS.map((platform) => ({
    platform,
    modelCount: null as number | null,
    hasDirectGroup: true
  }))
})

function plazaLinkForPlatform(platform: string, hasDirectGroup: boolean) {
  if (!platform || platform === 'composite' || !hasDirectGroup) return '/model-plaza'
  return { path: '/model-plaza', query: { platform } }
}

const sortedPublicGroups = computed(() =>
  [...(plazaData.value?.groups ?? [])].sort(
    (a, b) => getEffectiveGroupRate(a) - getEffectiveGroupRate(b) || a.name.localeCompare(b.name)
  )
)

const publicRateGroups = computed(() =>
  sortedPublicGroups.value.filter((g) => !g.is_exclusive).slice(0, 6)
)

const allPreviewCandidates = computed<PreviewItem[]>(() => {
  const seen = new Set<string>()
  const result: PreviewItem[] = []
  for (const group of sortedPublicGroups.value) {
    for (const model of sortPlazaModels(group.models)) {
      const key = `${model.platform}:${model.name}`
      if (seen.has(key)) continue
      seen.add(key)
      result.push({
        model,
        group,
        summary: summarizeModelPrice(model, group, priceDisplay.value)
      })
    }
  }
  return result
})

const previewPlatforms = computed(() => {
  const counts = new Map<string, number>()
  for (const item of allPreviewCandidates.value) {
    if (!item.model.platform) continue
    counts.set(item.model.platform, (counts.get(item.model.platform) ?? 0) + 1)
  }
  return [...counts.entries()]
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, 8)
    .map(([platform]) => platform)
})

const activePreviewPlatform = ref<string>('all')
const previewTabRefs = new Map<string, HTMLButtonElement>()

function setPreviewTabRef(id: string, el: Element | ComponentPublicInstance | null) {
  if (el instanceof HTMLButtonElement) previewTabRefs.set(id, el)
  else previewTabRefs.delete(id)
}

watch(previewPlatforms, (list) => {
  if (activePreviewPlatform.value !== 'all' && !list.includes(activePreviewPlatform.value)) {
    activePreviewPlatform.value = 'all'
  }
})

function selectPreviewPlatform(platform: string, focus = false) {
  activePreviewPlatform.value = platform
  const btn = previewTabRefs.get(platform)
  if (focus) btn?.focus()
  btn?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
}

function handlePreviewTabKeydown(event: KeyboardEvent) {
  const ids = ['all', ...previewPlatforms.value]
  const index = ids.indexOf(activePreviewPlatform.value)
  if (index === -1) return
  let nextIndex = -1
  if (event.key === 'ArrowRight') nextIndex = (index + 1) % ids.length
  else if (event.key === 'ArrowLeft') nextIndex = (index - 1 + ids.length) % ids.length
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = ids.length - 1
  if (nextIndex >= 0) {
    event.preventDefault()
    selectPreviewPlatform(ids[nextIndex], true)
  }
}

const PREVIEW_LIMIT = 6

const visiblePreviewItems = computed<PreviewItem[]>(() => {
  const list = allPreviewCandidates.value
  if (activePreviewPlatform.value !== 'all') {
    return list.filter((item) => item.model.platform === activePreviewPlatform.value).slice(0, PREVIEW_LIMIT)
  }
  // Interleave across platforms so the overview card grid stays balanced.
  const buckets = new Map<string, PreviewItem[]>()
  for (const item of list) {
    const key = item.model.platform || 'other'
    const bucket = buckets.get(key) ?? []
    bucket.push(item)
    buckets.set(key, bucket)
  }
  const queues = [...buckets.values()]
  const picked: PreviewItem[] = []
  let round = 0
  while (picked.length < PREVIEW_LIMIT) {
    let added = false
    for (const queue of queues) {
      if (round < queue.length) {
        picked.push(queue[round])
        added = true
        if (picked.length >= PREVIEW_LIMIT) break
      }
    }
    if (!added) break
    round += 1
  }
  return picked
})

function unitSuffix(mode: BillingMode): string {
  if (mode === BILLING_MODE_IMAGE) return t('modelPlaza.table.perUnitImage')
  if (mode === BILLING_MODE_VIDEO) return t('modelPlaza.table.perUnitSecond')
  return t('modelPlaza.table.perUnitRequest')
}

const plazaDescriptionHtml = computed(() => {
  const md = plazaData.value?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

const capabilityCards = [
  { key: 'protocol', icon: 'swap' },
  { key: 'routing', icon: 'server' },
  { key: 'cache', icon: 'bolt' },
  { key: 'billing', icon: 'chartBar' },
  { key: 'clients', icon: 'terminal' },
  { key: 'dualAccess', icon: 'key' }
] as const

const pricingCards = [
  { key: 'base', icon: 'calculator' },
  { key: 'group', icon: 'dollar' },
  { key: 'cache', icon: 'bolt' },
  { key: 'dynamic', icon: 'clock' }
] as const

const quickSteps = [{ key: 'obtain' }, { key: 'configure' }, { key: 'monitor' }] as const

const faqItems = [
  { q: 'home.faq.items.q1', a: 'home.faq.items.a1', defaultOpen: true },
  { q: 'home.faq.items.q2', a: 'home.faq.items.a2', defaultOpen: false },
  { q: 'home.faq.items.q3', a: 'home.faq.items.a3', defaultOpen: false },
  { q: 'home.faq.items.q4', a: 'home.faq.items.a4', defaultOpen: false },
  { q: 'home.faq.items.q5', a: 'home.faq.items.a5', defaultOpen: false },
  { q: 'home.faq.items.q6', a: 'home.faq.items.a6', defaultOpen: false }
] as const

const ctaBannerDescription = computed(() => {
  if (isAuthenticated.value) return t('home.ctaBanner.descAuth')
  return registrationEnabled.value ? t('home.ctaBanner.descOpen') : t('home.ctaBanner.descInvite')
})

const ctaPrimaryTo = computed(() => {
  if (isAuthenticated.value) return dashboardPath.value
  return registrationEnabled.value ? '/register' : '/login'
})

const ctaPrimaryLabel = computed(() => {
  if (isAuthenticated.value) return t('home.ctaBanner.primaryAuth')
  return registrationEnabled.value ? t('home.ctaBanner.primaryOpen') : t('home.ctaBanner.primaryInvite')
})

watch(shouldFetchPlaza, (ready, prev) => {
  if (ready && !prev && !plazaData.value && !plazaLoading.value) {
    void loadPlazaPreview()
  }
})

onMounted(() => {
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
  if (shouldFetchPlaza.value) {
    void loadPlazaPreview()
  }
})

onBeforeUnmount(() => {
  plazaAbort?.abort()
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.home-hero-grid {
  background-image:
    radial-gradient(ellipse 70% 55% at 50% -10%, rgb(var(--c-primary-500, 20 184 166) / 0.1), transparent 70%),
    linear-gradient(to right, rgb(var(--c-neutral-400, 148 163 184) / 0.12) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(var(--c-neutral-400, 148 163 184) / 0.12) 1px, transparent 1px);
  background-size: 100% 100%, 48px 48px, 48px 48px;
  mask-image: linear-gradient(to bottom, black 55%, transparent 100%);
}

.dark .home-hero-grid {
  background-image:
    radial-gradient(ellipse 70% 55% at 50% -10%, rgb(var(--c-primary-400, 45 212 191) / 0.12), transparent 70%),
    linear-gradient(to right, rgb(var(--c-neutral-600, 71 85 105) / 0.18) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(var(--c-neutral-600, 71 85 105) / 0.18) 1px, transparent 1px);
}

/* Forced dark theme on the code card so scrollbars and selection stay dark even in light mode */
.home-code-card {
  color-scheme: only dark;
  background-color: #0b1120;
  color: #e2e8f0;
}

.home-tablist {
  scroll-snap-type: inline proximity;
}

.home-tablist > [role='tab'] {
  scroll-snap-align: start;
}

.home-code-tab[aria-selected='true'] {
  color: #ffffff;
}

.home-code-tab[aria-selected='true']::after {
  content: '';
  position: absolute;
  inset-inline: 0.25rem;
  inset-block-end: 0;
  border-block-end: 2px solid rgb(var(--c-primary-400, 45 212 191));
}

.home-preview-tab[aria-selected='true'] {
  color: rgb(var(--c-primary-700, 15 118 110));
}

.dark .home-preview-tab[aria-selected='true'] {
  color: rgb(var(--c-primary-300, 94 234 212));
}

.home-preview-tab[aria-selected='true']::after {
  content: '';
  position: absolute;
  inset-inline: 0.25rem;
  inset-block-end: 0;
  border-block-end: 2px solid currentColor;
}

/* Native details FAQ accordion */
.home-faq-summary {
  list-style: none;
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.home-faq-summary::-webkit-details-marker {
  display: none;
}

.home-faq-chevron {
  display: inline-flex;
  flex-shrink: 0;
  color: rgb(var(--c-neutral-500, 100 116 139));
  rotate: -90deg;
}

.home-faq-item[open] > .home-faq-summary .home-faq-chevron {
  rotate: 0deg;
  color: rgb(var(--c-primary-700, 15 118 110));
}

.dark .home-faq-item[open] > .home-faq-summary .home-faq-chevron {
  color: rgb(var(--c-primary-400, 45 212 191));
}

.home-faq-item::details-content {
  interpolate-size: allow-keywords;
  overflow: clip;
  contain: layout;
}

.home-faq-item:not([open])::details-content {
  block-size: 0;
}

@media (prefers-reduced-motion: no-preference) {
  .home-faq-chevron {
    transition: rotate 0.2s ease, color 0.15s ease;
  }

  .home-faq-item::details-content {
    transition: block-size, content-visibility, display;
    transition-duration: 0.24s;
    transition-timing-function: ease-out;
    transition-behavior: allow-discrete;
  }
}

.home-markdown :deep(p) {
  @apply mb-2 leading-relaxed last:mb-0;
}

.home-markdown :deep(ul) {
  @apply mb-2 list-disc space-y-1 pl-5 last:mb-0;
}

.home-markdown :deep(ol) {
  @apply mb-2 list-decimal space-y-1 pl-5 last:mb-0;
}

.home-markdown :deep(code) {
  @apply rounded bg-gray-100 px-1.5 py-0.5 font-mono text-xs dark:bg-dark-800;
}

.home-markdown :deep(a) {
  @apply text-primary-700 underline underline-offset-4 dark:text-primary-400;
}
</style>
