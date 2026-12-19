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
          <router-link
            v-if="showPublicTransitEntry"
            to="/public/transit"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('publicTransit.nav')"
          >
            <Icon name="globe" size="md" />
            <span class="hidden sm:inline">{{ t('publicTransit.nav') }}</span>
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
  <div v-else class="flex min-h-screen flex-col bg-[#f8fafc] text-slate-900 dark:bg-[#050811] dark:text-white">
    <PublicNavBar current-path="/home" transparent-top />

    <main class="flex-1">
      <!-- Monumental Centered Hero & Dual-Pane Gateway Showcase -->
      <section class="home-hero relative -mt-16 overflow-x-clip pt-16">
        <div class="home-hero-backdrop pointer-events-none absolute inset-0" aria-hidden="true" />
        <div class="relative mx-auto max-w-7xl px-4 pb-16 pt-12 sm:px-6 sm:pt-16 lg:px-8 lg:pb-24 lg:pt-20">
          <!-- Centered Editorial Header -->
          <div class="mx-auto flex max-w-4xl flex-col items-center text-center">
            <div
              class="inline-flex max-w-full items-center gap-2 rounded-full border border-slate-200/90 bg-white/85 px-3.5 py-1.5 text-xs font-medium text-slate-700 shadow-sm backdrop-blur-md dark:border-white/[0.1] dark:bg-white/[0.04] dark:text-slate-200"
            >
              <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-primary-500 dark:bg-primary-400" aria-hidden="true" />
              <span class="truncate font-semibold text-slate-900 dark:text-white">{{ siteName }}</span>
              <span class="h-3 w-px shrink-0 bg-slate-200 dark:bg-white/15" aria-hidden="true" />
              <span class="truncate text-slate-500 dark:text-slate-400">{{ t('home.hero.kicker') }}</span>
            </div>

            <h1
              class="home-balance mt-6 text-4xl font-bold tracking-[-0.035em] text-slate-950 dark:text-white sm:text-5xl lg:text-[4rem] lg:leading-[1.06]"
            >
              {{ t('home.hero.headlinePrefix')
              }}<span class="home-hero-accent">{{ t('home.hero.headlineAccent') }}</span>
            </h1>

            <p class="home-pretty mt-5 max-w-2xl text-base font-medium text-slate-700 dark:text-slate-200 sm:text-lg">
              {{ siteSubtitle }}
            </p>
            <p
              v-if="showHeroLead"
              class="home-pretty mt-2 max-w-2xl text-sm leading-relaxed text-slate-500 dark:text-slate-400 sm:text-[15px]"
            >
              {{ t('home.heroDescription') }}
            </p>

            <!-- Primary & Secondary CTAs -->
            <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                class="home-press group inline-flex h-11 items-center gap-2 rounded-xl bg-slate-950 px-6 text-sm font-semibold text-white shadow-lg shadow-slate-950/15 transition-colors hover:bg-slate-800 dark:bg-white dark:text-slate-950 dark:shadow-black/40 dark:hover:bg-slate-100"
              >
                <span>{{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}</span>
                <Icon
                  name="arrowRight"
                  size="sm"
                  :stroke-width="2"
                  class="home-arrow-nudge"
                  aria-hidden="true"
                />
              </router-link>
              <router-link
                v-if="showModelPlazaEntry"
                to="/model-plaza"
                class="home-press inline-flex h-11 items-center gap-2 rounded-xl border border-slate-200/90 bg-white/90 px-5 text-sm font-semibold text-slate-800 shadow-sm backdrop-blur-sm transition-colors hover:border-slate-300 hover:bg-white dark:border-white/[0.12] dark:bg-white/[0.04] dark:text-white dark:hover:border-white/25 dark:hover:bg-white/[0.08]"
              >
                <Icon name="grid" size="sm" aria-hidden="true" />
                <span>{{ t('home.hero.browseModels') }}</span>
              </router-link>
              <router-link
                v-else
                to="/key-usage"
                class="home-press inline-flex h-11 items-center gap-2 rounded-xl border border-slate-200/90 bg-white/90 px-5 text-sm font-semibold text-slate-800 shadow-sm backdrop-blur-sm transition-colors hover:border-slate-300 hover:bg-white dark:border-white/[0.12] dark:bg-white/[0.04] dark:text-white dark:hover:border-white/25 dark:hover:bg-white/[0.08]"
              >
                <Icon name="key" size="sm" aria-hidden="true" />
                <span>{{ t('home.tools.keyCta') }}</span>
              </router-link>
            </div>

            <!-- Copyable API Endpoint Pill -->
            <div class="mt-6 flex w-full max-w-lg flex-col items-center gap-2">
              <div
                class="flex w-full items-center justify-between gap-2 rounded-full border border-slate-200/90 bg-white/90 py-1.5 pl-2.5 pr-1.5 shadow-sm backdrop-blur-md dark:border-white/[0.09] dark:bg-[#0b1120]/85"
              >
                <div class="flex min-w-0 items-center gap-2.5">
                  <span
                    class="shrink-0 rounded-full bg-primary-50 px-2.5 py-0.5 text-[11px] font-semibold text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/70 dark:text-primary-300 dark:ring-primary-500/30"
                  >
                    {{ t('home.hero.endpointLabel') }}
                  </span>
                  <code class="min-w-0 truncate font-mono text-xs font-medium text-slate-800 dark:text-slate-100 sm:text-[13px]">
                    {{ apiBaseUrl }}
                  </code>
                </div>
                <button
                  type="button"
                  class="home-press inline-flex h-8 shrink-0 cursor-pointer items-center gap-1 rounded-full bg-slate-100 px-3 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-200 hover:text-slate-950 dark:bg-white/[0.07] dark:text-slate-200 dark:hover:bg-white/[0.14] dark:hover:text-white"
                  :aria-label="t('home.hero.copyEndpoint')"
                  @click="handleCopy('endpoint', apiBaseUrl)"
                >
                  <Icon :name="copiedKey === 'endpoint' ? 'check' : 'copy'" size="xs" aria-hidden="true" />
                  <span class="hidden sm:inline">{{ copiedKey === 'endpoint' ? t('home.code.copied') : t('home.code.copy') }}</span>
                </button>
              </div>

              <p
                v-if="!isAuthenticated"
                class="flex flex-wrap items-center justify-center gap-1.5 text-xs text-slate-500 dark:text-slate-400"
              >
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

          <!-- Wide Jewel-Box Dual-Pane Interactive Gateway Showcase -->
          <div class="terminal-container mx-auto mt-12 max-w-6xl lg:mt-16">
            <div class="home-showcase-bezel rounded-[24px] p-1.5">
              <div class="home-code-card overflow-hidden rounded-[18px] border border-white/[0.08]">
                <!-- Window Chrome -->
                <div class="flex flex-wrap items-center justify-between gap-2 border-b border-white/[0.07] bg-white/[0.02] px-4 py-2.5">
                  <div class="flex items-center gap-3">
                    <span class="flex items-center gap-1.5" aria-hidden="true">
                      <span class="h-2.5 w-2.5 rounded-full bg-white/15" />
                      <span class="h-2.5 w-2.5 rounded-full bg-white/15" />
                      <span class="h-2.5 w-2.5 rounded-full bg-white/15" />
                    </span>
                    <span class="hidden h-3.5 w-px bg-white/10 sm:inline-block" aria-hidden="true" />
                    <span class="inline-flex items-center gap-1.5 rounded-md bg-white/[0.04] px-2 py-0.5 font-mono text-[11px] text-slate-300 ring-1 ring-white/[0.07]">
                      <span class="font-semibold text-primary-400">{{ activeSnippet.method }}</span>
                      <span class="text-slate-400">{{ siteHost }}</span>
                      <span class="text-white">{{ activeSnippet.endpoint }}</span>
                    </span>
                  </div>
                  <span class="inline-flex items-center gap-1.5 text-[11px] font-medium text-emerald-400">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" aria-hidden="true" />
                    {{ t('home.code.statusReady') }}
                  </span>
                </div>

                <!-- Dual-Pane Body -->
                <div class="grid lg:grid-cols-12">
                  <!-- Left Pane: Interactive Routing Schematic -->
                  <div class="home-routing-pane flex flex-col justify-between gap-5 border-b border-white/[0.07] p-5 lg:col-span-5 lg:border-b-0 lg:border-r">
                    <div class="flex items-center justify-between gap-2">
                      <span class="text-xs font-semibold tracking-wide text-slate-200">
                        {{ t('home.showcase.routingLabel') }}
                      </span>
                      <span class="rounded-full bg-primary-500/[0.12] px-2.5 py-0.5 font-mono text-[10px] font-medium text-primary-300 ring-1 ring-primary-400/25">
                        {{ t('home.showcase.activeBadge') }}
                      </span>
                    </div>

                    <!-- 3-Column Topology: Clients -> Hub -> Providers -->
                    <div class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-2 sm:gap-3">
                      <!-- Clients Column -->
                      <div class="space-y-1.5">
                        <p class="mb-2 text-[10px] font-semibold uppercase tracking-widest text-slate-500">
                          {{ t('home.showcase.clientsLabel') }}
                        </p>
                        <button
                          v-for="tab in codeSnippets"
                          :key="`node-${tab.id}`"
                          type="button"
                          class="home-route-node flex w-full cursor-pointer items-center justify-between gap-1.5 rounded-lg border px-2.5 py-1.5 text-left text-[11px] font-medium transition-colors"
                          :class="
                            activeCodeTab === tab.id
                              ? 'border-primary-400/50 bg-primary-500/[0.14] text-white shadow-sm shadow-primary-500/10'
                              : 'border-white/[0.06] bg-white/[0.02] text-slate-400 hover:border-white/15 hover:text-slate-200'
                          "
                          @click="selectCodeTab(tab.id)"
                        >
                          <span class="truncate">{{ tab.label }}</span>
                          <span
                            class="h-1.5 w-1.5 shrink-0 rounded-full transition-colors"
                            :class="activeCodeTab === tab.id ? 'bg-primary-400' : 'bg-white/15'"
                            aria-hidden="true"
                          />
                        </button>
                      </div>

                      <!-- Center Gateway Hub -->
                      <div class="flex flex-col items-center gap-2 px-0.5" aria-hidden="true">
                        <div class="flex items-center">
                          <span class="home-route-rail w-3 sm:w-5" />
                          <div class="relative flex h-12 w-12 items-center justify-center rounded-2xl border border-primary-400/35 bg-[#0d1628] shadow-lg shadow-primary-500/15 sm:h-14 sm:w-14">
                            <img :src="siteLogo || '/logo.svg'" alt="" class="h-7 w-7 rounded-lg object-contain sm:h-8 sm:w-8" />
                          </div>
                          <span class="home-route-rail w-3 sm:w-5" />
                        </div>
                        <span class="max-w-[5.5rem] truncate rounded-md bg-white/[0.04] px-1.5 py-0.5 font-mono text-[9.5px] text-slate-400 ring-1 ring-white/[0.06]">
                          {{ siteHost }}
                        </span>
                      </div>

                      <!-- Providers Column -->
                      <div class="space-y-1.5">
                        <p class="mb-2 text-right text-[10px] font-semibold uppercase tracking-widest text-slate-500">
                          {{ t('home.showcase.providersLabel') }}
                        </p>
                        <div
                          v-for="provider in showcaseProviders"
                          :key="`prov-${provider}`"
                          class="home-provider-node flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-[11px] font-medium transition-colors"
                          :class="activeSnippet.provider === provider ? 'is-active text-white' : 'border-white/[0.06] bg-white/[0.02] text-slate-400'"
                          :style="{ '--node-accent': platformAccentColor(provider) }"
                        >
                          <span
                            class="h-1.5 w-1.5 shrink-0 rounded-full"
                            :style="activeSnippet.provider === provider ? { backgroundColor: platformAccentColor(provider) } : undefined"
                            :class="activeSnippet.provider === provider ? '' : 'bg-white/15'"
                            aria-hidden="true"
                          />
                          <PlatformIcon :platform="provider" size="xs" class="shrink-0 opacity-90" aria-hidden="true" />
                          <span class="truncate">{{ platformLabel(provider) }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Route Summary Footnote -->
                    <div class="flex items-center justify-between gap-2 rounded-xl border border-white/[0.06] bg-white/[0.025] px-3 py-2 font-mono text-[11px] text-slate-400">
                      <span class="truncate text-slate-200">{{ activeSnippet.label }}</span>
                      <Icon name="arrowRight" size="xs" class="shrink-0 text-primary-400" aria-hidden="true" />
                      <span class="truncate text-primary-300">{{ activeSnippet.endpoint }}</span>
                      <Icon name="arrowRight" size="xs" class="shrink-0 text-slate-500" aria-hidden="true" />
                      <span class="truncate text-slate-200">{{ platformLabel(activeSnippet.provider) }}</span>
                    </div>
                  </div>

                  <!-- Right Pane: 5-Tab Syntax-Highlighted Code Studio -->
                  <div class="flex min-w-0 flex-col lg:col-span-7">
                    <div class="flex items-center justify-between gap-2 border-b border-white/[0.07] bg-white/[0.015] px-3 pt-2">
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
                        class="home-press mb-1.5 inline-flex h-7 shrink-0 cursor-pointer items-center gap-1 rounded-md border border-white/[0.1] bg-white/[0.05] px-2.5 text-[11px] font-medium text-slate-200 transition-colors hover:border-white/20 hover:bg-white/[0.1] hover:text-white"
                        @click="handleCopy(`code-${activeSnippet.id}`, activeSnippet.code)"
                      >
                        <Icon :name="copiedKey === `code-${activeSnippet.id}` ? 'check' : 'copy'" size="xs" aria-hidden="true" />
                        <span>{{ copiedKey === `code-${activeSnippet.id}` ? t('home.code.copied') : t('home.code.copy') }}</span>
                      </button>
                    </div>

                    <!-- Stacked panels share one grid cell; padding lives on the inner wrapper for hidden="until-found" -->
                    <div class="grid flex-1">
                      <div
                        v-for="tab in codeSnippets"
                        :key="tab.id"
                        role="tabpanel"
                        :aria-labelledby="`code-tab-${tab.id}`"
                        :tabindex="activeCodeTab === tab.id ? 0 : undefined"
                        :hidden="activeCodeTab === tab.id ? undefined : ('until-found' as unknown as boolean)"
                        class="col-start-1 row-start-1 min-w-0"
                        @beforematch="activeCodeTab = tab.id"
                      >
                        <div class="p-4 sm:p-5">
                          <pre class="overflow-x-auto font-mono text-[12.5px] leading-6 text-slate-100 sm:text-[13px]"><code><span
                            v-for="(line, lineIdx) in tab.lines"
                            :key="lineIdx"
                            class="flex min-w-max"
                          ><span class="mr-4 inline-block w-5 shrink-0 select-none text-right text-[11px] tabular-nums text-slate-600" aria-hidden="true">{{ lineIdx + 1 }}</span><span class="flex-1"><template v-if="line.length === 0">&nbsp;</template><span v-for="(tok, tokIdx) in line" :key="tokIdx" :class="tok.kind ? `tok-${tok.kind}` : undefined">{{ tok.text }}</span></span></span></code></pre>
                        </div>
                      </div>
                    </div>

                    <div class="flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.07] bg-white/[0.015] px-4 py-2 text-[11px] text-slate-400">
                      <span class="font-mono text-slate-500">{{ activeSnippet.fileLabel }}</span>
                      <span class="truncate">{{ t('home.code.envNote') }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Quiet 4-Metric Strip (strictly live or static configuration values) -->
          <dl
            class="mx-auto mt-10 grid max-w-5xl grid-cols-2 overflow-hidden rounded-2xl border border-slate-200/80 bg-white/80 shadow-sm backdrop-blur-sm dark:border-white/[0.07] dark:bg-[#0b1120]/70 md:grid-cols-4"
          >
            <div
              v-for="(metric, idx) in heroMetrics"
              :key="metric.key"
              class="flex flex-col items-center justify-center px-4 py-4 text-center"
              :class="[
                idx % 2 === 1 ? 'border-l border-slate-200/75 dark:border-white/[0.06]' : '',
                idx >= 2 ? 'border-t border-slate-200/75 dark:border-white/[0.06] md:border-l md:border-t-0' : ''
              ]"
            >
              <dd class="font-mono text-xl font-bold tracking-tight tabular-nums text-slate-950 dark:text-white sm:text-2xl">
                {{ metric.value }}
              </dd>
              <dt class="mt-1 text-xs font-medium text-slate-500 dark:text-slate-400">
                {{ metric.label }}
              </dt>
            </div>
          </dl>
        </div>
      </section>

      <!-- Edge-Faded Provider Marquee -->
      <section
        class="border-y border-slate-200/80 bg-white/75 py-4 dark:border-white/[0.07] dark:bg-white/[0.015]"
        :aria-label="t('home.plazaPreview.providerStripLabel')"
      >
        <div class="mx-auto flex max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-8">
          <div class="home-marquee-viewport min-w-0 flex-1 overflow-hidden py-2" :class="{ 'is-paused': stripPaused }">
            <div class="home-marquee-track">
              <div class="home-marquee-group">
                <component
                  :is="showModelPlazaEntry ? 'router-link' : 'div'"
                  v-for="item in providerStrip"
                  :key="item.platform"
                  :to="showModelPlazaEntry ? plazaLinkForPlatform(item.platform, item.hasDirectGroup) : undefined"
                  class="inline-flex shrink-0 items-center gap-2 rounded-full border border-slate-200/90 bg-white px-3.5 py-1.5 text-xs font-medium text-slate-700 shadow-sm transition-colors dark:border-white/[0.08] dark:bg-[#0b1120] dark:text-slate-200"
                  :class="showModelPlazaEntry ? 'cursor-pointer hover:border-slate-300 hover:text-slate-950 dark:hover:border-white/20 dark:hover:text-white' : ''"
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
                    class="rounded-full bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] tabular-nums text-slate-500 dark:bg-white/[0.07] dark:text-slate-400"
                  >
                    {{ item.modelCount }}
                  </span>
                </component>
              </div>
              <div class="home-marquee-group home-marquee-clone" aria-hidden="true">
                <span
                  v-for="item in providerStrip"
                  :key="`clone-${item.platform}`"
                  class="inline-flex shrink-0 items-center gap-2 rounded-full border border-slate-200/90 bg-white px-3.5 py-1.5 text-xs font-medium text-slate-700 shadow-sm dark:border-white/[0.08] dark:bg-[#0b1120] dark:text-slate-200"
                >
                  <PlatformIcon
                    :platform="item.platform as GroupPlatform"
                    size="xs"
                    :class="platformIconClass(item.platform)"
                  />
                  <span>{{ platformLabel(item.platform) }}</span>
                  <span
                    v-if="item.modelCount !== null"
                    class="rounded-full bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] tabular-nums text-slate-500 dark:bg-white/[0.07] dark:text-slate-400"
                  >
                    {{ item.modelCount }}
                  </span>
                </span>
              </div>
            </div>
          </div>

          <button
            type="button"
            class="home-marquee-toggle home-press h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-full border border-slate-200/90 bg-white text-slate-600 shadow-sm transition-colors hover:border-slate-300 hover:text-slate-950 dark:border-white/[0.1] dark:bg-[#0b1120] dark:text-slate-300 dark:hover:border-white/20 dark:hover:text-white"
            :aria-label="stripPaused ? t('home.showcase.playStrip') : t('home.showcase.pauseStrip')"
            :title="stripPaused ? t('home.showcase.playStrip') : t('home.showcase.pauseStrip')"
            @click="stripPaused = !stripPaused"
          >
            <Icon v-if="stripPaused" name="play" size="xs" aria-hidden="true" />
            <svg v-else viewBox="0 0 16 16" class="h-3.5 w-3.5" fill="currentColor" aria-hidden="true">
              <rect x="4" y="3" width="2.75" height="10" rx="0.75" />
              <rect x="9.25" y="3" width="2.75" height="10" rx="0.75" />
            </svg>
          </button>
        </div>
      </section>

      <!-- Live Model Plaza Preview (reuses flagship PlazaModelCard + Detail Drawer) -->
      <section
        v-if="modelPlazaEnabled"
        id="models"
        class="mx-auto max-w-7xl px-4 py-16 sm:px-6 lg:px-8 lg:py-24"
        aria-labelledby="home-models-heading"
      >
        <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
              {{ t('home.plazaPreview.kicker') }}
            </p>
            <h2
              id="home-models-heading"
              class="home-balance text-2xl font-bold tracking-[-0.025em] text-slate-950 dark:text-white sm:text-3xl lg:text-[2.125rem]"
            >
              {{ t('home.plazaPreview.title') }}
            </h2>
            <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300 sm:text-base">
              {{ t('home.plazaPreview.description') }}
            </p>
          </div>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="home-press group inline-flex h-10 shrink-0 items-center gap-1.5 self-start rounded-xl border border-slate-200/90 bg-white px-4 text-sm font-semibold text-slate-800 shadow-sm transition-colors hover:border-slate-300 hover:text-slate-950 dark:border-white/[0.1] dark:bg-[#0b1120] dark:text-white dark:hover:border-white/20 sm:self-auto"
          >
            <span>{{ t('home.plazaPreview.viewFull') }}</span>
            <Icon name="arrowRight" size="sm" class="home-arrow-nudge" aria-hidden="true" />
          </router-link>
        </div>

        <!-- Auth-gated placeholder -->
        <div
          v-if="!isAuthenticated && modelPlazaRequiresAuth"
          class="home-surface mt-8 flex flex-col items-start justify-between gap-4 rounded-2xl p-6 sm:flex-row sm:items-center"
        >
          <div class="flex items-start gap-3.5">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-700 ring-1 ring-slate-200 dark:bg-white/[0.06] dark:text-slate-200 dark:ring-white/[0.08]">
              <Icon name="lock" size="sm" aria-hidden="true" />
            </div>
            <div class="space-y-1">
              <h3 class="text-base font-semibold text-slate-900 dark:text-white">
                {{ t('home.plazaPreview.lockedTitle') }}
              </h3>
              <p class="home-pretty max-w-xl text-sm text-slate-600 dark:text-slate-300">
                {{ t('home.plazaPreview.lockedDesc') }}
              </p>
            </div>
          </div>
          <router-link
            :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
            class="btn btn-primary home-press shrink-0 px-5"
          >
            {{ t('home.plazaPreview.lockedCta') }}
          </router-link>
        </div>

        <!-- Loading -->
        <div
          v-else-if="plazaLoading"
          class="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
          :aria-label="t('home.plazaPreview.loading')"
        >
          <div
            v-for="n in 6"
            :key="n"
            class="home-surface h-48 rounded-2xl p-5"
          >
            <div class="flex items-center gap-3">
              <div class="h-10 w-10 rounded-xl bg-slate-200/70 dark:bg-white/[0.06]" />
              <div class="flex-1 space-y-2">
                <div class="h-3.5 w-2/3 rounded bg-slate-200/80 dark:bg-white/[0.07]" />
                <div class="h-2.5 w-1/3 rounded bg-slate-200/60 dark:bg-white/[0.05]" />
              </div>
            </div>
            <div class="mt-8 h-16 rounded-xl bg-slate-100/90 dark:bg-white/[0.03]" />
          </div>
        </div>

        <!-- Error or empty -->
        <div
          v-else-if="plazaError || allPreviewModels.length === 0"
          class="mt-8 rounded-2xl border border-dashed border-slate-300 bg-white/50 px-6 py-12 text-center text-sm text-slate-600 dark:border-white/[0.12] dark:bg-white/[0.02] dark:text-slate-300"
        >
          {{ plazaError ? t('home.plazaPreview.loadFailed') : t('home.plazaPreview.empty') }}
        </div>

        <!-- Live preview grid -->
        <div v-else class="mt-8 space-y-5">
          <div
            v-if="previewPlatforms.length > 1"
            role="tablist"
            :aria-label="t('home.plazaPreview.tablistLabel')"
            class="home-tablist scrollbar-hide flex items-center gap-1.5 overflow-x-auto pb-1"
            @keydown="handlePreviewTabKeydown"
          >
            <button
              v-for="platform in ['all', ...previewPlatforms]"
              :id="`preview-tab-${platform}`"
              :key="platform"
              :ref="(el) => setPreviewTabRef(platform, el)"
              type="button"
              role="tab"
              class="home-preview-tab home-press inline-flex flex-none cursor-pointer items-center gap-1.5 whitespace-nowrap rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors"
              :aria-selected="activePreviewPlatform === platform ? 'true' : 'false'"
              :tabindex="activePreviewPlatform === platform ? 0 : -1"
              @click="selectPreviewPlatform(platform)"
            >
              <PlatformIcon
                v-if="platform !== 'all'"
                :platform="platform as GroupPlatform"
                size="xs"
                :class="activePreviewPlatform === platform ? '' : platformIconClass(platform)"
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
            <PlazaModelCard
              v-for="entry in visiblePreviewModels"
              :key="entry.key"
              :entry="entry"
              @select="selectedPreviewModel = $event"
            />
          </div>

          <div v-if="plazaOverview.modelCount > visiblePreviewModels.length" class="pt-2 text-center">
            <router-link
              to="/model-plaza"
              class="home-press group inline-flex h-10 items-center gap-2 rounded-xl border border-slate-200/90 bg-white px-5 text-sm font-medium text-slate-800 shadow-sm transition-colors hover:border-slate-300 hover:text-slate-950 dark:border-white/[0.1] dark:bg-[#0b1120] dark:text-white dark:hover:border-white/20"
            >
              <span>{{ t('home.plazaPreview.viewAll', { count: plazaOverview.modelCount }) }}</span>
              <Icon name="arrowRight" size="sm" class="home-arrow-nudge" aria-hidden="true" />
            </router-link>
          </div>
        </div>
      </section>

      <!-- Asymmetric 12-Col Architectural Bento Grid -->
      <section
        id="features"
        class="border-t border-slate-200/80 bg-white/60 py-16 dark:border-white/[0.06] dark:bg-white/[0.01] lg:py-24"
        aria-labelledby="home-features-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
              {{ t('home.bento.kicker') }}
            </p>
            <h2
              id="home-features-heading"
              class="home-balance text-2xl font-bold tracking-[-0.025em] text-slate-950 dark:text-white sm:text-3xl lg:text-[2.125rem]"
            >
              {{ t('home.bento.title') }}
            </h2>
            <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300 sm:text-base">
              {{ t('home.bento.description') }}
            </p>
          </div>

          <div class="mt-10 grid gap-4 md:grid-cols-6 lg:grid-cols-12">
            <!-- 1. Multi-protocol (wide 7-col) -->
            <article class="home-surface flex flex-col justify-between gap-6 rounded-2xl p-6 md:col-span-6 lg:col-span-7">
              <div class="space-y-2">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="swap" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.protocol.title') }}
                </h3>
                <p class="home-pretty max-w-xl text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.protocol.desc') }}
                </p>
              </div>
              <div class="grid gap-2 sm:grid-cols-3" aria-hidden="true">
                <div
                  v-for="row in protocolRows"
                  :key="row.endpoint"
                  class="rounded-xl border border-slate-200/80 bg-slate-50/80 px-3 py-2.5 dark:border-white/[0.06] dark:bg-white/[0.025]"
                >
                  <div class="flex items-center gap-1.5 text-xs font-semibold text-slate-800 dark:text-slate-100">
                    <PlatformIcon :platform="row.platform" size="xs" :class="platformIconClass(row.platform)" />
                    <span>{{ row.name }}</span>
                  </div>
                  <p class="mt-1 truncate font-mono text-[11px] text-slate-500 dark:text-slate-400">
                    {{ row.endpoint }}
                  </p>
                </div>
              </div>
            </article>

            <!-- 2. Account pooling & failover (5-col) -->
            <article class="home-surface flex flex-col justify-between gap-6 rounded-2xl p-6 md:col-span-6 lg:col-span-5">
              <div class="space-y-2">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="server" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.routing.title') }}
                </h3>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.routing.desc') }}
                </p>
              </div>
              <div class="space-y-2" aria-hidden="true">
                <div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/80 px-3 py-2 font-mono text-[11px] dark:border-white/[0.06] dark:bg-white/[0.025]">
                  <span class="inline-flex items-center gap-2 text-slate-700 dark:text-slate-200">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    pool-node-01
                  </span>
                  <span class="h-1.5 w-20 overflow-hidden rounded-full bg-slate-200 dark:bg-white/10">
                    <span class="block h-full w-4/5 rounded-full bg-emerald-500/80" />
                  </span>
                </div>
                <div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/80 px-3 py-2 font-mono text-[11px] dark:border-white/[0.06] dark:bg-white/[0.025]">
                  <span class="inline-flex items-center gap-2 text-slate-700 dark:text-slate-200">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    pool-node-02
                  </span>
                  <span class="h-1.5 w-20 overflow-hidden rounded-full bg-slate-200 dark:bg-white/10">
                    <span class="block h-full w-3/5 rounded-full bg-primary-500/80" />
                  </span>
                </div>
                <div class="flex items-center justify-between rounded-xl border border-dashed border-slate-300/90 bg-transparent px-3 py-2 font-mono text-[11px] dark:border-white/[0.1]">
                  <span class="inline-flex items-center gap-2 text-slate-500 dark:text-slate-400">
                    <span class="h-1.5 w-1.5 rounded-full bg-slate-400 dark:bg-slate-500" />
                    failover-standby
                  </span>
                  <span class="h-1.5 w-20 overflow-hidden rounded-full bg-slate-200/70 dark:bg-white/[0.06]">
                    <span class="block h-full w-1/4 rounded-full bg-slate-400/70" />
                  </span>
                </div>
              </div>
            </article>

            <!-- 3. Sticky sessions & cache (4-col) -->
            <article class="home-surface flex flex-col justify-between gap-5 rounded-2xl p-6 md:col-span-3 lg:col-span-4">
              <div class="space-y-2">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="bolt" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.cache.title') }}
                </h3>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.cache.desc') }}
                </p>
              </div>
              <div class="space-y-1.5 rounded-xl border border-slate-200/80 bg-slate-50/80 p-3 dark:border-white/[0.06] dark:bg-white/[0.025]" aria-hidden="true">
                <div class="flex h-2 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-white/10">
                  <span class="h-full w-3/4 bg-primary-500" />
                  <span class="h-full w-1/4 bg-slate-400/70 dark:bg-slate-500" />
                </div>
                <div class="flex items-center justify-between font-mono text-[10px] text-slate-500 dark:text-slate-400">
                  <span>cache_read</span>
                  <span>fresh_input</span>
                </div>
              </div>
            </article>

            <!-- 4. Transparent billing (4-col) -->
            <article class="home-surface flex flex-col justify-between gap-5 rounded-2xl p-6 md:col-span-3 lg:col-span-4">
              <div class="space-y-2">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="chartBar" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.billing.title') }}
                </h3>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.billing.desc') }}
                </p>
              </div>
              <div class="divide-y divide-slate-200/70 rounded-xl border border-slate-200/80 bg-slate-50/80 px-3 font-mono text-[11px] tabular-nums dark:divide-white/[0.06] dark:border-white/[0.06] dark:bg-white/[0.025]" aria-hidden="true">
                <div class="flex items-center justify-between py-1.5 text-slate-600 dark:text-slate-300">
                  <span>tokens</span>
                  <span>in / out / cache</span>
                </div>
                <div class="flex items-center justify-between py-1.5 text-slate-600 dark:text-slate-300">
                  <span>multiplier</span>
                  <span class="text-primary-700 dark:text-primary-300">1×</span>
                </div>
              </div>
            </article>

            <!-- 5. Popular clients (4-col) -->
            <article class="home-surface flex flex-col justify-between gap-5 rounded-2xl p-6 md:col-span-6 lg:col-span-4">
              <div class="space-y-2">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="terminal" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.clients.title') }}
                </h3>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.clients.desc') }}
                </p>
              </div>
              <div class="flex flex-wrap gap-1.5" aria-hidden="true">
                <span
                  v-for="client in compatibleClients"
                  :key="client"
                  class="rounded-lg border border-slate-200/85 bg-slate-50 px-2.5 py-1 text-[11px] font-medium text-slate-700 dark:border-white/[0.08] dark:bg-white/[0.03] dark:text-slate-200"
                >
                  {{ client }}
                </span>
              </div>
            </article>

            <!-- 6. Dual access: Account + Standalone API Key (full 12-col horizontal split) -->
            <article class="home-surface grid items-center gap-6 rounded-2xl p-6 md:col-span-6 lg:col-span-12 lg:grid-cols-12">
              <div class="space-y-2 lg:col-span-5">
                <div class="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50 text-primary-700 ring-1 ring-primary-200/70 dark:bg-primary-950/60 dark:text-primary-300 dark:ring-primary-500/25">
                  <Icon name="key" size="md" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold tracking-tight text-slate-950 dark:text-white">
                  {{ t('home.bento.items.dualAccess.title') }}
                </h3>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ t('home.bento.items.dualAccess.desc') }}
                </p>
              </div>
              <div class="grid gap-3 sm:grid-cols-2 lg:col-span-7">
                <div class="rounded-xl border border-slate-200/85 bg-slate-50/80 p-4 dark:border-white/[0.07] dark:bg-white/[0.025]">
                  <p class="text-xs font-semibold text-slate-900 dark:text-white">
                    {{ t('home.bento.dualAccount') }}
                  </p>
                  <p class="mt-1 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                    /login · /keys · /dashboard
                  </p>
                </div>
                <div class="rounded-xl border border-slate-200/85 bg-slate-50/80 p-4 dark:border-white/[0.07] dark:bg-white/[0.025]">
                  <p class="text-xs font-semibold text-slate-900 dark:text-white">
                    {{ t('home.bento.dualKey') }}
                  </p>
                  <p class="mt-1 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                    sk-•••••••• · /key-usage
                  </p>
                </div>
              </div>
            </article>
          </div>

          <!-- Twin Spotlight Cards: Status Monitor & Key Usage -->
          <div id="status" class="mt-12 space-y-4">
            <div class="space-y-1">
              <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
                {{ t('home.tools.kicker') }}
              </p>
              <h3 class="text-lg font-semibold tracking-tight text-slate-950 dark:text-white">
                {{ t('home.tools.title') }}
              </h3>
            </div>

            <div class="grid gap-4" :class="showStatusMonitorEntry ? 'md:grid-cols-2' : 'max-w-2xl'">
              <router-link
                v-if="showStatusMonitorEntry"
                to="/monitor"
                data-testid="home-status-monitor-link"
                class="home-surface home-press group flex flex-col justify-between gap-5 rounded-2xl p-6 transition-colors hover:border-primary-300 dark:hover:border-primary-500/40"
              >
                <div class="flex items-start gap-3.5">
                  <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200/80 dark:bg-emerald-500/[0.12] dark:text-emerald-300 dark:ring-emerald-500/25">
                    <Icon name="monitorPulse" size="md" aria-hidden="true" />
                  </div>
                  <div class="min-w-0 space-y-1.5">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-base font-semibold text-slate-950 dark:text-white">
                        {{ t('home.tools.statusTitle') }}
                      </span>
                      <span
                        v-if="!isAuthenticated"
                        class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-white/[0.08] dark:text-slate-300"
                      >
                        {{ t('home.tools.statusAuthBadge') }}
                      </span>
                    </div>
                    <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                      {{ isAuthenticated ? t('home.tools.statusDescAuth') : t('home.tools.statusDescAnon') }}
                    </p>
                  </div>
                </div>
                <div class="flex items-center justify-between gap-4 border-t border-slate-100 pt-4 dark:border-white/[0.06]">
                  <span class="flex items-end gap-1" aria-hidden="true">
                    <span
                      v-for="bar in 14"
                      :key="bar"
                      class="h-4 w-1.5 rounded-full bg-emerald-500/70 dark:bg-emerald-400/65"
                    />
                  </span>
                  <span class="inline-flex shrink-0 items-center gap-1 text-xs font-semibold text-primary-700 dark:text-primary-400">
                    {{ t('home.tools.statusCta') }}
                    <Icon name="arrowRight" size="xs" class="home-arrow-nudge" aria-hidden="true" />
                  </span>
                </div>
              </router-link>

              <router-link
                to="/key-usage"
                class="home-surface home-press group flex flex-col justify-between gap-5 rounded-2xl p-6 transition-colors hover:border-primary-300 dark:hover:border-primary-500/40"
              >
                <div class="flex items-start gap-3.5">
                  <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-700 ring-1 ring-slate-200/90 dark:bg-white/[0.06] dark:text-slate-200 dark:ring-white/[0.1]">
                    <Icon name="key" size="md" aria-hidden="true" />
                  </div>
                  <div class="min-w-0 space-y-1.5">
                    <span class="block text-base font-semibold text-slate-950 dark:text-white">
                      {{ t('home.tools.keyTitle') }}
                    </span>
                    <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                      {{ t('home.tools.keyDesc') }}
                    </p>
                  </div>
                </div>
                <div class="flex items-center justify-between gap-4 border-t border-slate-100 pt-4 dark:border-white/[0.06]">
                  <span
                    class="rounded-lg border border-slate-200/80 bg-slate-50 px-2.5 py-1 font-mono text-[11px] text-slate-500 dark:border-white/[0.07] dark:bg-white/[0.03] dark:text-slate-400"
                    aria-hidden="true"
                  >
                    sk-••••••••••••
                  </span>
                  <span class="inline-flex shrink-0 items-center gap-1 text-xs font-semibold text-primary-700 dark:text-primary-400">
                    {{ t('home.tools.keyCta') }}
                    <Icon name="arrowRight" size="xs" class="home-arrow-nudge" aria-hidden="true" />
                  </span>
                </div>
              </router-link>
            </div>
          </div>
        </div>
      </section>

      <!-- Pricing & Multiplier Explanation -->
      <section
        id="pricing"
        class="border-t border-slate-200/80 py-16 dark:border-white/[0.06] lg:py-24"
        aria-labelledby="home-pricing-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="grid gap-8 lg:grid-cols-12 lg:items-start">
            <!-- Left: Formula & Live Group Multipliers -->
            <div class="space-y-6 lg:col-span-5">
              <div class="space-y-2">
                <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
                  {{ t('home.pricing.kicker') }}
                </p>
                <h2
                  id="home-pricing-heading"
                  class="home-balance text-2xl font-bold tracking-[-0.025em] text-slate-950 dark:text-white sm:text-3xl lg:text-[2.125rem]"
                >
                  {{ t('home.pricing.title') }}
                </h2>
                <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300 sm:text-base">
                  {{ t('home.pricing.description') }}
                </p>
              </div>

              <!-- Billing Formula -->
              <div class="rounded-2xl border border-primary-200/80 bg-primary-50/55 p-5 shadow-sm dark:border-primary-500/25 dark:bg-primary-950/30">
                <div class="flex items-center justify-between gap-2 text-xs">
                  <span class="font-medium text-primary-800 dark:text-primary-300">
                    {{ t('home.pricing.formulaLabel') }}
                  </span>
                  <span class="rounded-full bg-white px-2.5 py-0.5 font-mono font-semibold text-primary-700 ring-1 ring-primary-200 dark:bg-[#0b1120] dark:text-primary-300 dark:ring-primary-500/35">
                    {{ t('home.pricing.defaultBadge') }}
                  </span>
                </div>
                <p class="mt-3.5 flex flex-wrap items-center gap-2 font-mono text-sm font-semibold text-slate-950 dark:text-white sm:text-base">
                  <span>{{ t('home.pricing.formulaResult') }}</span>
                  <span class="text-slate-400">=</span>
                  <span>{{ t('home.pricing.formulaBase') }}</span>
                  <span class="text-slate-400">×</span>
                  <span class="text-primary-700 dark:text-primary-300">{{ t('home.pricing.formulaRate') }}</span>
                </p>
              </div>

              <!-- Live Public Group Rates -->
              <div class="home-surface rounded-2xl p-5">
                <h3 class="text-sm font-semibold text-slate-900 dark:text-white">
                  {{ t('home.pricing.groupsTitle') }}
                </h3>
                <ul v-if="publicRateGroups.length > 0" class="mt-3 divide-y divide-slate-100 dark:divide-white/[0.06]">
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
                      <span class="truncate font-medium text-slate-800 dark:text-slate-100">{{ group.name }}</span>
                      <span class="shrink-0 text-xs tabular-nums text-slate-400 dark:text-slate-500">
                        {{ t('home.plazaPreview.platformModels', { count: group.models.length }) }}
                      </span>
                    </div>
                    <span class="shrink-0 rounded-full bg-slate-100 px-2.5 py-0.5 font-mono text-xs font-semibold tabular-nums text-slate-800 dark:bg-white/[0.08] dark:text-slate-100">
                      {{ formatRateMultiplier(getEffectiveGroupRate(group)) }}
                    </span>
                  </li>
                </ul>
                <p v-else class="mt-2 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                  {{ t('home.pricing.groupsEmpty') }}
                </p>
              </div>
            </div>

            <!-- Right: Seamless 2x2 Hairline-Divided Rules + Optional Admin Markdown -->
            <div class="space-y-4 lg:col-span-7">
              <div class="overflow-hidden rounded-2xl border border-slate-200/85 bg-slate-200/80 shadow-sm dark:border-white/[0.08] dark:bg-white/[0.07]">
                <div class="grid gap-px sm:grid-cols-2">
                  <article
                    v-for="card in pricingCards"
                    :key="card.key"
                    class="bg-white p-6 dark:bg-[#0b1120]"
                  >
                    <div class="mb-3.5 inline-flex h-9 w-9 items-center justify-center rounded-lg bg-slate-50 text-slate-700 ring-1 ring-slate-200/90 dark:bg-white/[0.05] dark:text-slate-200 dark:ring-white/[0.08]">
                      <Icon :name="card.icon" size="sm" aria-hidden="true" />
                    </div>
                    <h3 class="text-sm font-semibold text-slate-950 dark:text-white">
                      {{ t(`home.pricing.cards.${card.key}.title`) }}
                    </h3>
                    <p class="home-pretty mt-1.5 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                      {{ t(`home.pricing.cards.${card.key}.desc`) }}
                    </p>
                  </article>
                </div>
              </div>

              <div v-if="plazaDescriptionHtml" class="home-surface rounded-2xl p-5">
                <h3 class="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                  {{ t('home.pricing.notesTitle') }}
                </h3>
                <div class="home-markdown text-sm text-slate-700 dark:text-slate-200" v-html="plazaDescriptionHtml" />
              </div>

              <div v-if="showModelPlazaEntry" class="pt-1">
                <router-link
                  to="/model-plaza"
                  class="home-press group inline-flex h-10 items-center gap-2 rounded-xl border border-slate-200/90 bg-white px-5 text-sm font-medium text-slate-800 shadow-sm transition-colors hover:border-slate-300 hover:text-slate-950 dark:border-white/[0.1] dark:bg-[#0b1120] dark:text-white dark:hover:border-white/20"
                >
                  <span>{{ t('home.pricing.viewPlaza') }}</span>
                  <Icon name="arrowRight" size="sm" class="home-arrow-nudge" aria-hidden="true" />
                </router-link>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Connected 3-Step Quick Start -->
      <section
        id="quickstart"
        class="border-t border-slate-200/80 bg-white/60 py-16 dark:border-white/[0.06] dark:bg-white/[0.01] lg:py-24"
        aria-labelledby="home-steps-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="max-w-2xl space-y-2">
            <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
              {{ t('home.steps.kicker') }}
            </p>
            <h2
              id="home-steps-heading"
              class="home-balance text-2xl font-bold tracking-[-0.025em] text-slate-950 dark:text-white sm:text-3xl lg:text-[2.125rem]"
            >
              {{ t('home.steps.title') }}
            </h2>
            <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300 sm:text-base">
              {{ t('home.steps.description') }}
            </p>
          </div>

          <div class="relative mt-10">
            <div
              class="pointer-events-none absolute left-[16%] right-[16%] top-10 hidden h-px bg-gradient-to-r from-transparent via-slate-300 to-transparent dark:via-white/15 md:block"
              aria-hidden="true"
            />
            <ol class="grid gap-5 md:grid-cols-3">
              <li
                v-for="(step, idx) in quickSteps"
                :key="step.key"
                class="home-surface relative flex flex-col justify-between gap-4 rounded-2xl p-6"
              >
                <div class="space-y-3">
                  <span class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-slate-950 font-mono text-xs font-semibold text-white ring-4 ring-[#f8fafc] dark:bg-white dark:text-slate-950 dark:ring-[#050811]">
                    0{{ idx + 1 }}
                  </span>
                  <h3 class="text-base font-semibold text-slate-950 dark:text-white">
                    {{ t(`home.steps.items.${step.key}.title`) }}
                  </h3>
                  <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                    {{ t(`home.steps.items.${step.key}.desc`) }}
                  </p>
                </div>
                <button
                  v-if="step.key === 'configure'"
                  type="button"
                  class="home-press inline-flex max-w-full cursor-pointer items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-left font-mono text-xs text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-100 dark:border-white/[0.08] dark:bg-white/[0.04] dark:text-slate-200 dark:hover:border-white/20"
                  @click="handleCopy('step-endpoint', apiBaseUrl)"
                >
                  <span class="truncate">{{ apiBaseUrl }}</span>
                  <Icon :name="copiedKey === 'step-endpoint' ? 'check' : 'copy'" size="xs" class="shrink-0" aria-hidden="true" />
                </button>
              </li>
            </ol>
          </div>
        </div>
      </section>

      <!-- Sticky-Split FAQ (non-exclusive native details accordion, no headings inside summary) -->
      <section
        id="faq"
        class="border-t border-slate-200/80 py-16 dark:border-white/[0.06] lg:py-24"
        aria-labelledby="home-faq-heading"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="grid gap-10 lg:grid-cols-12">
            <div class="space-y-2 self-start lg:sticky lg:top-24 lg:col-span-4">
              <p class="text-xs font-semibold uppercase tracking-[0.14em] text-primary-700 dark:text-primary-400">
                {{ t('home.faq.kicker') }}
              </p>
              <h2
                id="home-faq-heading"
                class="home-balance text-2xl font-bold tracking-[-0.025em] text-slate-950 dark:text-white sm:text-3xl"
              >
                {{ t('home.faq.title') }}
              </h2>
              <p class="home-pretty text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                {{ t('home.faq.description') }}
              </p>
            </div>

            <div class="home-surface divide-y divide-slate-200/80 overflow-hidden rounded-2xl dark:divide-white/[0.07] lg:col-span-8">
              <details
                v-for="item in faqItems"
                :key="item.q"
                class="home-faq-item"
                :open="item.defaultOpen || undefined"
              >
                <summary class="home-faq-summary cursor-pointer px-5 py-4 text-sm font-semibold text-slate-900 transition-colors hover:bg-slate-50/80 dark:text-white dark:hover:bg-white/[0.03] sm:px-6 sm:text-[15px]">
                  <span class="home-faq-chevron" aria-hidden="true">
                    <Icon name="chevronDown" size="sm" />
                  </span>
                  <span>{{ t(item.q) }}</span>
                </summary>
                <div class="px-5 pb-4 pl-12 text-sm leading-relaxed text-slate-600 dark:text-slate-300 sm:px-6 sm:pb-5 sm:pl-[3.25rem]">
                  <p class="home-pretty">{{ t(item.a) }}</p>
                </div>
              </details>
            </div>
          </div>
        </div>
      </section>

      <!-- Spotlight Obsidian CTA Banner -->
      <section class="pb-16 lg:pb-24">
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="home-cta-obsidian relative overflow-hidden rounded-3xl border border-white/[0.1] px-6 py-12 shadow-2xl shadow-slate-950/20 dark:shadow-black/60 sm:px-10 lg:px-14 lg:py-16">
            <div class="home-cta-glow pointer-events-none absolute inset-0" aria-hidden="true" />
            <div class="relative flex flex-col items-start justify-between gap-8 lg:flex-row lg:items-center">
              <div class="max-w-xl space-y-2.5">
                <h2 class="home-balance text-2xl font-bold tracking-[-0.025em] text-white sm:text-3xl lg:text-4xl">
                  {{ t('home.ctaBanner.title') }}
                </h2>
                <p class="home-pretty text-sm leading-relaxed text-slate-300 sm:text-base">
                  {{ ctaBannerDescription }}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-3">
                <router-link
                  :to="ctaPrimaryTo"
                  class="home-press group inline-flex h-11 items-center gap-2 rounded-xl bg-white px-5 text-sm font-semibold text-slate-950 transition-colors hover:bg-slate-100"
                >
                  <span>{{ ctaPrimaryLabel }}</span>
                  <Icon name="arrowRight" size="sm" class="home-arrow-nudge" aria-hidden="true" />
                </router-link>
                <router-link
                  v-if="showModelPlazaEntry"
                  to="/model-plaza"
                  class="home-press inline-flex h-11 items-center rounded-xl border border-white/20 bg-white/[0.04] px-5 text-sm font-semibold text-white transition-colors hover:bg-white/[0.1]"
                >
                  {{ t('home.ctaBanner.secondaryPlaza') }}
                </router-link>
                <router-link
                  to="/key-usage"
                  class="home-press inline-flex h-11 items-center rounded-xl border border-white/20 bg-white/[0.04] px-5 text-sm font-semibold text-white transition-colors hover:bg-white/[0.1]"
                >
                  {{ t('home.ctaBanner.secondaryKey') }}
                </router-link>
              </div>
            </div>
          </div>
        </div>
      </section>
    </main>

    <!-- Balanced 3-Column Footer -->
    <footer class="border-t border-slate-200/80 bg-white/70 py-12 dark:border-white/[0.06] dark:bg-[#050811]">
      <div class="mx-auto grid max-w-7xl gap-8 px-4 sm:px-6 md:grid-cols-12 lg:px-8">
        <div class="space-y-3 md:col-span-6">
          <div class="flex items-center gap-2.5">
            <span class="flex h-8 w-8 items-center justify-center overflow-hidden rounded-lg bg-white ring-1 ring-slate-200 dark:bg-[#0b1120] dark:ring-white/[0.1]">
              <img :src="siteLogo || '/logo.svg'" :alt="siteName" class="h-full w-full object-contain" />
            </span>
            <span class="text-sm font-semibold tracking-tight text-slate-950 dark:text-white">{{ siteName }}</span>
          </div>
          <p class="max-w-sm text-xs leading-relaxed text-slate-500 dark:text-slate-400">
            {{ t('home.footer.tagline') }}
          </p>
          <p class="text-xs text-slate-400 dark:text-slate-500">
            &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
          </p>
        </div>

        <div class="space-y-2.5 md:col-span-3">
          <p class="text-xs font-semibold uppercase tracking-wider text-slate-900 dark:text-white">
            {{ t('home.footer.productHeading') }}
          </p>
          <ul class="space-y-2 text-sm text-slate-600 dark:text-slate-300">
            <li>
              <router-link to="/home" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('home.nav.home') }}
              </router-link>
            </li>
            <li v-if="showModelPlazaEntry">
              <router-link to="/model-plaza" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('nav.modelPlaza') }}
              </router-link>
            </li>
            <li>
              <a href="#pricing" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('home.pricing.kicker') }}
              </a>
            </li>
            <li>
              <a href="#faq" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('home.faq.kicker') }}
              </a>
            </li>
          </ul>
        </div>

        <div class="space-y-2.5 md:col-span-3">
          <p class="text-xs font-semibold uppercase tracking-wider text-slate-900 dark:text-white">
            {{ t('home.footer.accessHeading') }}
          </p>
          <ul class="space-y-2 text-sm text-slate-600 dark:text-slate-300">
            <li v-if="showStatusMonitorEntry">
              <router-link to="/monitor" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('home.nav.status') }}
              </router-link>
            </li>
            <li>
              <router-link to="/key-usage" class="transition-colors hover:text-slate-950 dark:hover:text-white">
                {{ t('home.nav.keyUsage') }}
              </router-link>
            </li>
            <li v-if="docUrl">
              <a
                :href="docUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="transition-colors hover:text-slate-950 dark:hover:text-white"
              >
                {{ t('home.docs') }}
              </a>
            </li>
            <li v-if="contactInfo" class="pt-0.5 text-xs text-slate-500 dark:text-slate-400">
              {{ t('home.footer.contact') }}:
              <a
                v-if="contactHref"
                :href="contactHref"
                target="_blank"
                rel="noopener noreferrer"
                class="text-slate-700 underline underline-offset-4 hover:text-slate-950 dark:text-slate-200 dark:hover:text-white"
              >
                {{ contactInfo }}
              </a>
              <span v-else class="text-slate-700 dark:text-slate-200">{{ contactInfo }}</span>
            </li>
          </ul>
        </div>
      </div>
    </footer>

    <!-- Model Detail Drawer (triggered from preview cards) -->
    <PlazaModelDetailDrawer
      :model="selectedPreviewModel"
      @close="selectedPreviewModel = null"
    />
  </div>
</template>

<script setup lang="ts">
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import { computed, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import PlazaModelCard from '@/components/modelPlaza/PlazaModelCard.vue'
import PlazaModelDetailDrawer from '@/components/modelPlaza/PlazaModelDetailDrawer.vue'
import PublicNavBar from '@/components/public/PublicNavBar.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import { isHiddenUserRoute } from '@/constants/sidebarMenu'
import { useAppStore, useAuthStore } from '@/stores'
import type { GroupPlatform } from '@/types'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { platformAccentColor, platformIconClass, platformLabel } from '@/utils/platformColors'
import { hasPlazaCurrencyRates, type PlazaPriceDisplay } from '@/utils/plazaCurrency'
import {
  aggregatePlazaModels,
  buildPlazaOverviewStats,
  formatRateMultiplier,
  getEffectiveGroupRate,
  type AggregatedPlazaModel
} from '@/utils/plazaPricingSummary'
import { sanitizeUrl } from '@/utils/url'

type CodeTabId = 'claude' | 'codex' | 'openai' | 'gemini' | 'curl'
type TokenKind = 'kw' | 'str' | 'var' | 'cmt' | 'fn'

interface CodeToken {
  text: string
  kind?: TokenKind
}

interface CodeSnippet {
  id: CodeTabId
  label: string
  provider: GroupPlatform
  method: string
  endpoint: string
  fileLabel: string
  code: string
  lines: CodeToken[][]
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

const showcaseProviders: readonly GroupPlatform[] = ['anthropic', 'openai', 'gemini', 'deepseek', 'grok']

const protocolRows: ReadonlyArray<{ platform: GroupPlatform; name: string; endpoint: string }> = [
  { platform: 'openai', name: 'OpenAI', endpoint: '/v1/responses' },
  { platform: 'anthropic', name: 'Anthropic', endpoint: '/v1/messages' },
  { platform: 'gemini', name: 'Gemini', endpoint: '/v1beta/models' }
]

const compatibleClients = ['Claude Code', 'Codex', 'Gemini CLI', 'Cursor', 'Cline', 'Cherry Studio'] as const

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const { isDark, toggle: toggleTheme } = useSiteColorMode()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', {
    allowRelative: true,
    allowDataUrl: true
  })
)
const siteSubtitle = computed(() => settings.value?.site_subtitle || t('home.heroSubtitle'))
const showHeroLead = computed(() => siteSubtitle.value.trim() !== t('home.heroDescription').trim())
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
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

const siteHost = computed(() => {
  try {
    return new URL(apiBaseUrl.value).host
  } catch {
    return siteName.value
  }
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
const showPublicTransitEntry = computed(
  () => settings.value?.public_transit_page_enabled === true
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

// Provider marquee pause control
const stripPaused = ref(false)

// Interactive Hero code tabs with declarative syntax tokens
const activeCodeTab = ref<CodeTabId>('claude')
const codeTabRefs = new Map<CodeTabId, HTMLButtonElement>()

function setCodeTabRef(id: CodeTabId, el: Element | ComponentPublicInstance | null) {
  if (el instanceof HTMLButtonElement) codeTabRefs.set(id, el)
  else codeTabRefs.delete(id)
}

const codeSnippets = computed<CodeSnippet[]>(() => {
  const base = apiBaseUrl.value
  return [
    {
      id: 'claude',
      label: 'Claude Code',
      provider: 'anthropic',
      method: 'POST',
      endpoint: '/v1/messages',
      fileLabel: 'shell',
      code: [
        `export ANTHROPIC_BASE_URL="${base}"`,
        'export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"',
        '',
        'claude'
      ].join('\n'),
      lines: [
        [{ text: 'export ', kind: 'kw' }, { text: 'ANTHROPIC_BASE_URL', kind: 'var' }, { text: '=' }, { text: `"${base}"`, kind: 'str' }],
        [{ text: 'export ', kind: 'kw' }, { text: 'ANTHROPIC_AUTH_TOKEN', kind: 'var' }, { text: '=' }, { text: '"sk-your-api-key"', kind: 'str' }],
        [],
        [{ text: 'claude', kind: 'fn' }]
      ]
    },
    {
      id: 'codex',
      label: 'Codex',
      provider: 'openai',
      method: 'POST',
      endpoint: '/v1/responses',
      fileLabel: '~/.codex/config.toml',
      code: [
        '# ~/.codex/config.toml',
        'model_provider = "gateway"',
        '',
        '[model_providers.gateway]',
        `base_url = "${base}/v1"`,
        'wire_api = "responses"'
      ].join('\n'),
      lines: [
        [{ text: '# ~/.codex/config.toml', kind: 'cmt' }],
        [{ text: 'model_provider', kind: 'var' }, { text: ' = ' }, { text: '"gateway"', kind: 'str' }],
        [],
        [{ text: '[model_providers.gateway]', kind: 'kw' }],
        [{ text: 'base_url', kind: 'var' }, { text: ' = ' }, { text: `"${base}/v1"`, kind: 'str' }],
        [{ text: 'wire_api', kind: 'var' }, { text: ' = ' }, { text: '"responses"', kind: 'str' }]
      ]
    },
    {
      id: 'openai',
      label: 'OpenAI SDK',
      provider: 'openai',
      method: 'POST',
      endpoint: '/v1/chat/completions',
      fileLabel: 'quickstart.py',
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
      ].join('\n'),
      lines: [
        [{ text: 'from ', kind: 'kw' }, { text: 'openai' }, { text: ' import ', kind: 'kw' }, { text: 'OpenAI', kind: 'fn' }],
        [],
        [{ text: 'client' }, { text: ' = ' }, { text: 'OpenAI', kind: 'fn' }, { text: '(' }],
        [{ text: '    ' }, { text: 'base_url', kind: 'var' }, { text: '=' }, { text: `"${base}/v1"`, kind: 'str' }, { text: ',' }],
        [{ text: '    ' }, { text: 'api_key', kind: 'var' }, { text: '=' }, { text: '"sk-your-api-key"', kind: 'str' }, { text: ',' }],
        [{ text: ')' }],
        [{ text: 'resp = client.chat.completions.' }, { text: 'create', kind: 'fn' }, { text: '(' }],
        [{ text: '    ' }, { text: 'model', kind: 'var' }, { text: '=' }, { text: '"gpt-5"', kind: 'str' }, { text: ',' }],
        [{ text: '    ' }, { text: 'messages', kind: 'var' }, { text: '=[{' }, { text: '"role"', kind: 'str' }, { text: ': ' }, { text: '"user"', kind: 'str' }, { text: ', ' }, { text: '"content"', kind: 'str' }, { text: ': ' }, { text: '"Hello"', kind: 'str' }, { text: '}],' }],
        [{ text: ')' }]
      ]
    },
    {
      id: 'gemini',
      label: 'Gemini CLI',
      provider: 'gemini',
      method: 'POST',
      endpoint: '/v1beta/models',
      fileLabel: 'shell',
      code: [
        `export GOOGLE_GEMINI_BASE_URL="${base}"`,
        'export GEMINI_API_KEY="sk-your-api-key"',
        '',
        'gemini'
      ].join('\n'),
      lines: [
        [{ text: 'export ', kind: 'kw' }, { text: 'GOOGLE_GEMINI_BASE_URL', kind: 'var' }, { text: '=' }, { text: `"${base}"`, kind: 'str' }],
        [{ text: 'export ', kind: 'kw' }, { text: 'GEMINI_API_KEY', kind: 'var' }, { text: '=' }, { text: '"sk-your-api-key"', kind: 'str' }],
        [],
        [{ text: 'gemini', kind: 'fn' }]
      ]
    },
    {
      id: 'curl',
      label: 'cURL',
      provider: 'openai',
      method: 'POST',
      endpoint: '/v1/chat/completions',
      fileLabel: 'shell',
      code: [
        `curl ${base}/v1/chat/completions \\`,
        '  -H "Authorization: Bearer sk-your-api-key" \\',
        '  -H "Content-Type: application/json" \\',
        '  -d \'{"model":"gpt-5","messages":[{"role":"user","content":"Hi"}]}\''
      ].join('\n'),
      lines: [
        [{ text: 'curl ', kind: 'fn' }, { text: `${base}/v1/chat/completions`, kind: 'str' }, { text: ' \\' }],
        [{ text: '  ' }, { text: '-H ', kind: 'kw' }, { text: '"Authorization: Bearer sk-your-api-key"', kind: 'str' }, { text: ' \\' }],
        [{ text: '  ' }, { text: '-H ', kind: 'kw' }, { text: '"Content-Type: application/json"', kind: 'str' }, { text: ' \\' }],
        [{ text: '  ' }, { text: '-d ', kind: 'kw' }, { text: '\'{"model":"gpt-5","messages":[{"role":"user","content":"Hi"}]}\'', kind: 'str' }]
      ]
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
const selectedPreviewModel = ref<AggregatedPlazaModel | null>(null)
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

const heroMetrics = computed(() => {
  const hasLiveModels = plazaOverview.value.modelCount > 0
  return [
    {
      key: 'platforms',
      value: String(plazaOverview.value.platformCount > 0 ? plazaOverview.value.platformCount : DEFAULT_STRIP_PLATFORMS.length),
      label: t('home.metrics.platforms')
    },
    {
      key: 'models',
      value: hasLiveModels ? String(plazaOverview.value.modelCount) : t('home.metrics.liveSync'),
      label: t('home.metrics.models')
    },
    {
      key: 'protocols',
      value: '3',
      label: t('home.metrics.protocols')
    },
    {
      key: 'baseline',
      value: '1×',
      label: t('home.metrics.baseline')
    }
  ]
})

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

const allPreviewModels = computed<AggregatedPlazaModel[]>(() =>
  aggregatePlazaModels(sortedPublicGroups.value, priceDisplay.value, '1m')
)

const previewPlatforms = computed(() => {
  const counts = new Map<string, number>()
  for (const item of allPreviewModels.value) {
    if (!item.platform) continue
    counts.set(item.platform, (counts.get(item.platform) ?? 0) + 1)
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

const visiblePreviewModels = computed<AggregatedPlazaModel[]>(() => {
  const list = allPreviewModels.value
  if (activePreviewPlatform.value !== 'all') {
    return list.filter((item) => item.platform === activePreviewPlatform.value).slice(0, PREVIEW_LIMIT)
  }
  // Interleave across platforms so the overview card grid stays balanced.
  const buckets = new Map<string, AggregatedPlazaModel[]>()
  for (const item of list) {
    const key = item.platform || 'other'
    const bucket = buckets.get(key) ?? []
    bucket.push(item)
    buckets.set(key, bucket)
  }
  const queues = [...buckets.values()]
  const picked: AggregatedPlazaModel[] = []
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

const plazaDescriptionHtml = computed(() => {
  const md = plazaData.value?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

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
.home-balance {
  text-wrap: balance;
}

.home-pretty {
  text-wrap: pretty;
}

.home-hero-backdrop {
  background-image:
    radial-gradient(ellipse 68% 48% at 50% 0%, rgb(var(--c-primary-500, 20 184 166) / 0.14), transparent 72%),
    radial-gradient(ellipse 42% 36% at 80% 18%, rgb(var(--c-primary-400, 45 212 191) / 0.08), transparent 70%),
    radial-gradient(circle at 1px 1px, rgb(var(--c-neutral-400, 148 163 184) / 0.18) 1px, transparent 0);
  background-size: 100% 100%, 100% 100%, 24px 24px;
  mask-image: linear-gradient(to bottom, black 52%, transparent 98%);
}

.dark .home-hero-backdrop {
  background-image:
    radial-gradient(ellipse 68% 48% at 50% 0%, rgb(var(--c-primary-400, 45 212 191) / 0.18), transparent 72%),
    radial-gradient(ellipse 42% 36% at 20% 22%, rgb(var(--c-primary-500, 20 184 166) / 0.09), transparent 70%),
    radial-gradient(circle at 1px 1px, rgb(var(--c-neutral-500, 100 116 139) / 0.22) 1px, transparent 0);
}

.home-hero-accent {
  background-image: linear-gradient(
    135deg,
    rgb(var(--c-primary-700, 15 118 110)),
    rgb(var(--c-primary-500, 20 184 166))
  );
  background-clip: text;
  -webkit-background-clip: text;
  color: transparent;
}

.dark .home-hero-accent {
  background-image: linear-gradient(
    135deg,
    rgb(var(--c-primary-200, 153 246 228)),
    rgb(var(--c-primary-400, 45 212 191))
  );
}

.home-surface {
  border: 1px solid rgb(var(--c-neutral-200, 226 232 240) / 0.9);
  background-color: #ffffff;
  box-shadow:
    0 1px 2px rgb(15 23 42 / 0.03),
    0 10px 28px -18px rgb(15 23 42 / 0.08);
}

.dark .home-surface {
  border-color: rgb(255 255 255 / 0.08);
  background-color: rgb(11 17 32 / 0.85);
  box-shadow:
    inset 0 1px 0 rgb(255 255 255 / 0.04),
    0 14px 32px -20px rgb(0 0 0 / 0.55);
}

.home-press {
  transition: scale 140ms cubic-bezier(0.23, 1, 0.32, 1), background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.home-press:active {
  scale: 0.97;
}

.home-arrow-nudge {
  transition: translate 160ms cubic-bezier(0.23, 1, 0.32, 1);
}

@media (hover: hover) {
  .group:hover .home-arrow-nudge {
    translate: 2px 0;
  }
}

/* Jewel-box dual-pane showcase bezel & forced dark surface */
.home-showcase-bezel {
  background: linear-gradient(180deg, rgb(var(--c-neutral-200, 226 232 240) / 0.9), rgb(var(--c-neutral-200, 226 232 240) / 0.35));
  box-shadow:
    0 2px 4px rgb(15 23 42 / 0.05),
    0 28px 64px -24px rgb(15 23 42 / 0.24);
}

.dark .home-showcase-bezel {
  background: linear-gradient(180deg, rgb(255 255 255 / 0.14), rgb(255 255 255 / 0.03));
  box-shadow:
    0 0 0 1px rgb(255 255 255 / 0.04),
    0 32px 72px -20px rgb(0 0 0 / 0.7);
}

.home-code-card {
  color-scheme: only dark;
  background-color: #070c17;
  color: #e2e8f0;
}

.home-routing-pane {
  background-image: radial-gradient(circle at 50% 48%, rgb(var(--c-primary-500, 20 184 166) / 0.09), transparent 64%);
}

.home-route-rail {
  display: block;
  block-size: 1px;
  border-top: 1px dashed rgb(var(--c-primary-400, 45 212 191) / 0.5);
}

.home-provider-node.is-active {
  border-color: color-mix(in srgb, var(--node-accent) 52%, transparent);
  background-color: color-mix(in srgb, var(--node-accent) 14%, transparent);
}

.tok-kw {
  color: #7dd3fc;
}

.tok-str {
  color: #6ee7b7;
}

.tok-var {
  color: rgb(var(--c-primary-300, 94 234 212));
}

.tok-fn {
  color: #fde68a;
}

.tok-cmt {
  color: #64748b;
  font-style: italic;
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

.home-preview-tab {
  border-color: rgb(var(--c-neutral-200, 226 232 240));
  background-color: #ffffff;
  color: rgb(var(--c-neutral-600, 71 85 105));
}

.dark .home-preview-tab {
  border-color: rgb(255 255 255 / 0.09);
  background-color: rgb(11 17 32 / 0.85);
  color: rgb(var(--c-neutral-300, 203 213 225));
}

.home-preview-tab:hover {
  border-color: rgb(var(--c-neutral-300, 203 213 225));
  color: rgb(var(--c-neutral-950, 2 6 23));
}

.dark .home-preview-tab:hover {
  border-color: rgb(255 255 255 / 0.2);
  color: #ffffff;
}

.home-preview-tab[aria-selected='true'] {
  border-color: rgb(var(--c-neutral-950, 2 6 23));
  background-color: rgb(var(--c-neutral-950, 2 6 23));
  color: #ffffff;
}

.dark .home-preview-tab[aria-selected='true'] {
  border-color: #ffffff;
  background-color: #ffffff;
  color: rgb(var(--c-neutral-950, 2 6 23));
}

/* Provider marquee: static centered wrap by default; infinite scroll only with no-preference */
.home-marquee-track {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.625rem;
}

.home-marquee-group {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.625rem;
}

.home-marquee-clone,
.home-marquee-toggle {
  display: none;
}

@media (prefers-reduced-motion: no-preference) {
  .home-marquee-viewport {
    mask-image: linear-gradient(to right, transparent, black 6%, black 94%, transparent);
  }

  .home-marquee-track {
    flex-wrap: nowrap;
    justify-content: flex-start;
    width: max-content;
    gap: 0;
    animation: home-marquee 38s linear infinite;
  }

  .home-marquee-group {
    flex-wrap: nowrap;
    justify-content: flex-start;
    padding-inline-end: 0.625rem;
  }

  .home-marquee-clone {
    display: flex;
  }

  .home-marquee-toggle {
    display: inline-flex;
  }

  .home-marquee-viewport.is-paused .home-marquee-track,
  .home-marquee-viewport:hover .home-marquee-track,
  .home-marquee-viewport:focus-within .home-marquee-track {
    animation-play-state: paused;
  }
}

@keyframes home-marquee {
  from {
    translate: 0 0;
  }
  to {
    translate: -50% 0;
  }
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

/* Forced-dark obsidian CTA banner */
.home-cta-obsidian {
  color-scheme: only dark;
  background-color: #070c17;
  color: #f8fafc;
}

.home-cta-glow {
  background-image:
    radial-gradient(ellipse 60% 80% at 50% -20%, rgb(var(--c-primary-400, 45 212 191) / 0.24), transparent 72%),
    radial-gradient(circle at 1px 1px, rgb(255 255 255 / 0.08) 1px, transparent 0);
  background-size: 100% 100%, 24px 24px;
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
  @apply rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs dark:bg-white/10;
}

.home-markdown :deep(a) {
  @apply text-primary-700 underline underline-offset-4 dark:text-primary-400;
}
</style>
