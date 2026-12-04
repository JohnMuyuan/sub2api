<template>
  <AppLayout>
    <div class="relative flex h-[calc(100dvh-5.5rem)] min-h-[460px] flex-col overflow-hidden rounded-xl border border-gray-200 bg-white shadow-card dark:border-dark-700 dark:bg-dark-800 sm:rounded-2xl lg:h-[calc(100dvh-6.5rem)] lg:min-h-[580px] lg:flex-row">
      <!-- Mobile Drawer Backdrop -->
      <div
        v-if="!isDesktopLayout && mobileDrawer !== null"
        class="fixed inset-0 z-40 bg-black/50 backdrop-blur-[1px] lg:hidden"
        aria-hidden="true"
        @click="closeMobileDrawer"
      ></div>

      <!-- Left Pane: Sessions & Gallery Switcher (Drawer on < lg, Sidebar on lg+) -->
      <aside
        id="studioSessionsDrawer"
        :role="!isDesktopLayout && mobileDrawer === 'sessions' ? 'dialog' : undefined"
        :aria-modal="!isDesktopLayout && mobileDrawer === 'sessions' ? 'true' : undefined"
        :aria-label="!isDesktopLayout ? t('admin.imageStudio.mobile.sessionsTitle') : undefined"
        class="studio-drawer-sheet flex-col border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900 lg:static lg:z-auto lg:flex lg:h-auto lg:w-72 lg:shrink-0 lg:border-r lg:bg-white lg:shadow-none dark:lg:bg-dark-900/60"
        :class="
          !isDesktopLayout && mobileDrawer === 'sessions'
            ? 'fixed inset-y-0 left-0 z-50 flex h-[100svh] w-[min(20rem,84dvw)] border-r shadow-2xl'
            : 'hidden'
        "
      >
        <div class="flex items-center justify-between border-b border-gray-200 px-3.5 py-2.5 dark:border-dark-700 lg:hidden">
          <span class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.imageStudio.mobile.sessionsTitle') }}
          </span>
          <button
            ref="sessionsDrawerCloseRef"
            type="button"
            class="studio-touch-target inline-flex items-center justify-center rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-800 dark:text-dark-300 dark:hover:bg-dark-700"
            :aria-label="t('admin.imageStudio.mobile.closeDrawer')"
            @click="closeMobileDrawer"
          >
            <Icon name="x" size="sm" />
          </button>
        </div>

        <div class="space-y-2.5 border-b border-gray-200 p-3.5 dark:border-dark-700">
          <button type="button" class="btn btn-primary w-full" @click="handleCreateNewSession">
            <Icon name="plus" size="sm" />
            <span>{{ t('admin.imageStudio.newSession') }}</span>
          </button>

          <div class="tabs grid grid-cols-2">
            <button
              type="button"
              class="tab flex items-center justify-center gap-1.5 py-1.5 text-xs"
              :class="{ 'tab-active': activeView === 'chat' }"
              @click="switchView('chat')"
            >
              <Icon name="chat" size="sm" />
              <span>{{ t('admin.imageStudio.tabs.chat') }}</span>
            </button>
            <button
              type="button"
              class="tab flex items-center justify-center gap-1.5 py-1.5 text-xs"
              :class="{ 'tab-active': activeView === 'gallery' }"
              @click="switchView('gallery')"
            >
              <Icon name="grid" size="sm" />
              <span>{{ t('admin.imageStudio.tabs.gallery') }}</span>
            </button>
          </div>

          <div class="relative">
            <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400" />
            <input
              v-model="searchQuery"
              type="search"
              class="input py-1.5 pl-9 pr-3 text-base sm:text-xs"
              :placeholder="t('admin.imageStudio.searchPlaceholder')"
              @input="handleSearchInput"
            />
          </div>
        </div>

        <div class="flex-1 space-y-1 overflow-y-auto p-2.5">
          <button
            v-for="sess in sessions"
            :key="sess.id"
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl border p-2 text-left transition-colors"
            :class="
              activeView === 'chat' && activeSession?.id === sess.id
                ? 'border-primary-200 bg-primary-50/80 dark:border-primary-800/60 dark:bg-primary-900/20'
                : 'border-transparent hover:bg-gray-50 dark:hover:bg-dark-800'
            "
            @click="selectSession(sess.id)"
          >
            <div class="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-gray-200 bg-gray-100 dark:border-dark-700 dark:bg-dark-800">
              <img v-if="sess.cover_url" :src="thumbUrlFor(sess.cover_url, 'sm')" alt="" class="h-full w-full object-cover" loading="lazy" decoding="async" />
              <Icon v-else name="sparkles" size="sm" class="text-gray-400 dark:text-dark-400" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-1.5">
                <div class="truncate text-xs font-semibold text-gray-900 dark:text-white">
                  {{ sess.title || t('admin.imageStudio.untitledSession') }}
                </div>
                <span
                  v-if="(sess.running_count ?? 0) > 0"
                  class="inline-flex shrink-0 items-center gap-1 rounded-full bg-primary-100 px-1.5 py-0.5 text-[10px] font-medium text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                >
                  <span class="spinner h-2.5 w-2.5"></span>
                  <span>{{ t('admin.imageStudio.runningBadge') }}</span>
                </span>
              </div>
              <div class="mt-0.5 flex items-center gap-1.5 truncate text-[11px] text-gray-500 dark:text-dark-400">
                <span>{{ t('admin.imageStudio.turnCount', { count: sess.turn_count }) }}</span>
                <template v-if="sess.last_model || sess.model">
                  <span>·</span>
                  <span class="truncate">{{ sess.last_model || sess.model }}</span>
                </template>
              </div>
            </div>
          </button>
        </div>

        <div class="flex items-center justify-between border-t border-gray-200 px-3.5 py-2.5 text-[11px] text-gray-500 dark:border-dark-700 dark:text-dark-400">
          <span class="flex items-center gap-1.5 truncate">
            <span class="h-2 w-2 shrink-0 rounded-full bg-emerald-500"></span>
            <span class="truncate">
              {{ catalog.storage.s3_enabled ? t('admin.imageStudio.storageReadyS3') : t('admin.imageStudio.storageReadyLocal') }}
            </span>
          </span>
        </div>
      </aside>

      <!-- Center Pane: Multi-turn Stage or Gallery -->
      <section
        :inert="!isDesktopLayout && mobileDrawer !== null"
        class="flex min-h-0 min-w-0 flex-1 flex-col bg-gray-50/70 dark:bg-dark-950/60"
      >
        <!-- Stage Header -->
        <div class="flex min-h-12 shrink-0 items-center justify-between gap-2 border-b border-gray-200 bg-white px-2.5 py-1.5 dark:border-dark-700 dark:bg-dark-800 sm:px-4">
          <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
            <button
              ref="sessionsDrawerTriggerRef"
              type="button"
              data-testid="studio-mobile-sessions-btn"
              class="btn btn-secondary btn-sm shrink-0 px-2 py-1 text-xs lg:hidden"
              aria-controls="studioSessionsDrawer"
              :aria-expanded="!isDesktopLayout && mobileDrawer === 'sessions'"
              @click="openMobileDrawer('sessions')"
            >
              <Icon name="chat" size="xs" />
              <span>{{ t('admin.imageStudio.mobile.sessionsBtn') }}</span>
            </button>
            <h2 class="truncate text-sm font-semibold text-gray-900 dark:text-white">
              {{
                activeView === 'gallery'
                  ? t('admin.imageStudio.tabs.gallery')
                  : activeSession?.title || t('admin.imageStudio.newSession')
              }}
            </h2>
            <span v-if="activeView === 'chat' && activeSession" class="badge badge-gray hidden sm:inline-flex">
              {{ t('admin.imageStudio.turnCount', { count: activeTurns.length }) }}
            </span>
            <span v-else-if="activeView === 'gallery'" class="badge badge-gray">
              {{ t('admin.imageStudio.imageCountBadge', { count: galleryTotal }) }}
            </span>
            <span class="badge badge-success hidden xl:inline-flex">
              {{ t('admin.imageStudio.persistedBadge') }}
            </span>
          </div>

          <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
            <button
              v-if="activeView === 'chat' && pendingRefs.length > 0"
              type="button"
              class="btn btn-secondary btn-sm hidden sm:inline-flex"
              @click="clearPendingRefs"
            >
              {{ t('admin.imageStudio.clearRefs') }}
            </button>
            <button
              v-if="activeView === 'chat' && activeSession"
              type="button"
              class="btn btn-ghost btn-sm px-2 text-red-600 hover:text-red-700 dark:text-red-400"
              :aria-label="t('admin.imageStudio.deleteSession')"
              @click="handleDeleteActiveSession"
            >
              <Icon name="trash" size="sm" />
              <span class="hidden sm:inline">{{ t('admin.imageStudio.deleteSession') }}</span>
            </button>
            <button
              ref="paramsDrawerTriggerRef"
              type="button"
              data-testid="studio-mobile-params-btn"
              class="btn btn-secondary btn-sm shrink-0 px-2 py-1 text-xs lg:hidden"
              aria-controls="studioParamsDrawer"
              :aria-expanded="!isDesktopLayout && mobileDrawer === 'params'"
              @click="openMobileDrawer('params')"
            >
              <Icon name="cog" size="xs" />
              <span>{{ t('admin.imageStudio.mobile.paramsBtn') }}</span>
            </button>
          </div>
        </div>

        <!-- Mobile Active Parameters Summary Bar -->
        <button
          v-if="activeView === 'chat'"
          type="button"
          class="flex w-full shrink-0 items-center justify-between gap-2 border-b border-gray-200/80 bg-gray-50/90 px-3 py-1.5 text-left text-[11px] text-gray-600 transition-colors hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-900/70 dark:text-dark-300 lg:hidden"
          @click="openMobileDrawer('params')"
        >
          <span class="truncate font-medium text-gray-800 dark:text-gray-200">{{ effectiveModel || t('admin.imageStudio.routing.model') }}</span>
          <span class="shrink-0 font-mono text-gray-500 dark:text-dark-400">
            {{ aspectRatioLabel }} · {{ imageSize }} · {{ imageCount }}x
          </span>
        </button>

        <!-- Gallery View -->
        <div v-if="activeView === 'gallery'" class="flex-1 overflow-y-auto p-4 sm:p-5">
          <div v-if="loadingGallery" class="flex items-center justify-center py-16">
            <span class="spinner text-primary-600"></span>
          </div>
          <div v-else-if="galleryItems.length === 0" class="empty-state py-16">
            <Icon name="grid" size="xl" class="mb-3 text-gray-300 dark:text-dark-600" />
            <div class="empty-state-title">{{ t('admin.imageStudio.emptyGalleryTitle') }}</div>
            <div class="empty-state-description">{{ t('admin.imageStudio.emptyGalleryDesc') }}</div>
          </div>
          <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
            <article
              v-for="item in galleryItems"
              :key="item.asset.asset_id"
              class="card flex flex-col overflow-hidden"
            >
              <div class="group relative aspect-[4/3] overflow-hidden border-b border-gray-100 bg-gray-100 dark:border-dark-700 dark:bg-dark-900">
                <img
                  :src="thumbUrlFor(item.asset.url, 'md')"
                  :alt="item.prompt"
                  loading="lazy"
                  decoding="async"
                  class="h-full w-full cursor-zoom-in object-cover transition-transform duration-200 group-hover:scale-[1.02]"
                  @click="openLightboxFromGallery(item)"
                />
              </div>
              <div class="flex flex-1 flex-col gap-2 p-3">
                <p class="line-clamp-2 text-xs text-gray-700 dark:text-gray-200">{{ item.prompt }}</p>
                <div class="flex flex-wrap gap-1.5">
                  <span class="badge badge-primary">{{ item.model }}</span>
                  <span class="badge badge-gray">{{ item.aspect_ratio }} · {{ item.image_size }}</span>
                </div>
                <div class="mt-auto flex items-center justify-between gap-2 pt-1 text-[11px] text-gray-500 dark:text-dark-400">
                  <span class="truncate">{{ item.account_name || item.group_name }}</span>
                  <button
                    type="button"
                    class="btn btn-secondary btn-sm px-2.5 py-1 text-xs"
                    @click="jumpToEditFromGallery(item)"
                  >
                    {{ t('admin.imageStudio.continueEdit') }}
                  </button>
                </div>
              </div>
            </article>
          </div>
        </div>

        <!-- Multi-turn Chat Canvas -->
        <template v-else>
          <div ref="stageScrollRef" class="flex-1 space-y-4 overflow-y-auto p-3 sm:space-y-5 sm:p-6">
            <div v-if="loadingSession" class="flex items-center justify-center py-16">
              <span class="spinner text-primary-600"></span>
            </div>

            <div v-else-if="activeTurns.length === 0 && !submitting" class="empty-state py-16">
              <Icon name="sparkles" size="xl" class="mb-3 text-primary-500/70" />
              <div class="empty-state-title">{{ t('admin.imageStudio.emptySessionTitle') }}</div>
              <div class="empty-state-description">{{ t('admin.imageStudio.emptySessionDesc') }}</div>
            </div>

            <div
              v-for="(turn, idx) in activeTurns"
              :key="turn.id"
              class="mx-auto max-w-4xl space-y-3"
            >
              <!-- User Prompt Bubble -->
              <div class="flex justify-end">
                <div class="max-w-[94%] rounded-2xl rounded-br-sm border border-gray-200 bg-white px-3.5 py-2.5 shadow-sm dark:border-dark-700 dark:bg-dark-800 sm:max-w-[85%] sm:px-4 sm:py-3">
                  <div v-if="turn.reference_assets?.length" class="mb-2 flex flex-wrap gap-1.5">
                    <span
                      v-for="refAsset in turn.reference_assets"
                      :key="refAsset.asset_id || refAsset.local_key"
                      class="inline-flex items-center gap-1.5 rounded-lg border border-primary-200 bg-primary-50 px-2 py-1 text-xs font-medium text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/20 dark:text-primary-300"
                    >
                      <img v-if="refAsset.url" :src="thumbUrlFor(refAsset.url, 'sm')" alt="" class="h-5 w-5 rounded object-cover" loading="lazy" decoding="async" />
                      <span>{{ t('admin.imageStudio.referenceBadge', { label: refAsset.label || '#' }) }}</span>
                    </span>
                  </div>
                  <p class="whitespace-pre-wrap text-sm leading-relaxed text-gray-900 dark:text-gray-100">{{ turn.prompt }}</p>
                  <div class="mt-1.5 flex flex-wrap items-center justify-between gap-2 text-[11px] text-gray-400 dark:text-dark-400">
                    <div class="flex flex-wrap items-center gap-2">
                      <span>{{ t('admin.imageStudio.turnIndex', { index: idx + 1 }) }}</span>
                      <span>·</span>
                      <span>{{ turn.aspect_ratio }} · {{ turn.image_size }}</span>
                    </div>
                    <button
                      type="button"
                      class="inline-flex min-h-6 min-w-6 items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] font-medium transition-colors"
                      :class="
                        copiedPromptKey === `turn-${turn.id}`
                          ? 'text-emerald-600 dark:text-emerald-400'
                          : 'text-gray-400 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-700 dark:hover:text-gray-200'
                      "
                      :data-copied="copiedPromptKey === `turn-${turn.id}` ? '' : undefined"
                      @click="handleCopyPrompt(`turn-${turn.id}`, turn.prompt)"
                    >
                      <Icon
                        :name="copiedPromptKey === `turn-${turn.id}` ? 'check' : 'copy'"
                        size="xs"
                        aria-hidden="true"
                      />
                      <span>{{ copiedPromptKey === `turn-${turn.id}` ? t('common.copied') : t('admin.imageStudio.copyPrompt') }}</span>
                    </button>
                  </div>
                </div>
              </div>

              <!-- Model Output Card -->
              <div class="card p-4">
                <div class="mb-2.5 flex flex-wrap items-center justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-xs font-semibold text-gray-900 dark:text-white">{{ turn.model }}</span>
                    <span
                      v-if="turn.upstream_model && turn.upstream_model !== turn.model"
                      class="badge badge-gray font-mono text-[11px]"
                      :title="t('admin.imageStudio.upstreamModelTitle', { model: turn.upstream_model })"
                    >
                      → {{ turn.upstream_model }}
                    </span>
                    <span v-if="turn.group_name || turn.account_name" class="badge badge-gray">
                      {{ turn.group_name ? `${turn.group_name}${turn.account_name ? ` / ${turn.account_name}` : ''}` : turn.account_name }}
                    </span>
                  </div>
                  <div class="flex items-center gap-2">
                    <span class="inline-flex items-center gap-1 font-mono text-xs text-gray-500 dark:text-dark-400">
                      <Icon name="clock" size="xs" />
                      <span>{{ turn.status === 'running' ? formatRunningElapsed(turn) : formatSeconds(turn.latency_ms) }}</span>
                    </span>
                    <button
                      v-if="turn.status === 'running'"
                      type="button"
                      class="btn btn-secondary btn-sm px-2 py-0.5 text-[11px]"
                      :disabled="isCancellingTurn(turn.id)"
                      @click="handleCancelTurn(turn.id)"
                    >
                      {{ isCancellingTurn(turn.id) ? t('admin.imageStudio.cancellingBtn') : t('admin.imageStudio.cancelBtn') }}
                    </button>
                    <button
                      v-else
                      type="button"
                      class="rounded p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-red-500 dark:hover:bg-dark-700"
                      :title="t('admin.imageStudio.deleteTurn')"
                      @click="handleDeleteTurn(turn.id)"
                    >
                      <Icon name="trash" size="xs" />
                    </button>
                  </div>
                </div>

                <div
                  v-if="turn.status === 'running'"
                  class="flex items-center justify-between gap-3 rounded-xl border border-primary-200 bg-primary-50/70 px-3.5 py-3 text-xs text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/20 dark:text-primary-300"
                >
                  <div class="flex items-start gap-2.5">
                    <span class="spinner mt-0.5 h-4 w-4 shrink-0"></span>
                    <div class="space-y-0.5">
                      <div class="font-medium">{{ t('admin.imageStudio.generatingStatus', { model: turn.model }) }}</div>
                      <div class="text-[11px] text-primary-600/80 dark:text-primary-300/75">
                        {{ t('admin.imageStudio.backgroundHint') }}
                      </div>
                    </div>
                  </div>
                </div>

                <div
                  v-else-if="turn.status === 'failed'"
                  class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/30 dark:text-red-300"
                >
                  <Icon name="exclamationCircle" size="sm" class="mt-0.5 shrink-0" />
                  <span class="break-all">{{ turn.error_message }}</span>
                </div>

                <template v-else>
                  <p v-if="turn.response_text" class="mb-3 whitespace-pre-wrap text-xs leading-relaxed text-gray-600 dark:text-gray-300">
                    {{ turn.response_text }}
                  </p>

                  <div
                    class="grid gap-3"
                    :class="turn.output_assets.length === 1 ? 'max-w-lg grid-cols-1' : 'grid-cols-1 sm:grid-cols-2'"
                  >
                    <div
                      v-for="asset in turn.output_assets"
                      :key="asset.asset_id"
                      class="group relative overflow-hidden rounded-xl border border-gray-200 bg-gray-100 dark:border-dark-700 dark:bg-dark-900"
                    >
                      <img
                        :src="thumbUrlFor(asset.url, 'md')"
                        :alt="turn.prompt"
                        loading="lazy"
                        decoding="async"
                        class="block h-auto w-full cursor-zoom-in transition-transform duration-200 group-hover:scale-[1.01]"
                        @click="openLightboxFromTurn(turn, asset)"
                      />
                      <div class="studio-image-actions absolute inset-x-2 bottom-2 flex flex-wrap items-center justify-between gap-1.5 rounded-lg bg-gray-900/80 p-1.5 opacity-0 backdrop-blur-sm transition-opacity duration-150 group-hover:opacity-100 focus-within:opacity-100">
                        <div class="flex items-center gap-1">
                          <button
                            type="button"
                            class="inline-flex items-center gap-1 rounded-md bg-primary-600 px-2.5 py-1 text-xs font-medium text-white transition-colors hover:bg-primary-500"
                            @click="addAssetToPendingRefs(asset)"
                          >
                            <Icon name="edit" size="xs" />
                            <span>{{ t('admin.imageStudio.useAsRef') }}</span>
                          </button>
                          <button
                            type="button"
                            class="inline-flex items-center gap-1 rounded-md bg-white/15 px-2 py-1 text-xs font-medium text-white transition-colors hover:bg-white/25"
                            @click="saveAssetAsPreset(asset, turn.prompt)"
                          >
                            <Icon name="plus" size="xs" />
                            <span>{{ t('admin.imageStudio.presets.saveAsPreset') }}</span>
                          </button>
                        </div>
                        <div class="flex items-center gap-1">
                          <button
                            type="button"
                            class="inline-flex items-center gap-1 rounded-md bg-white/15 px-2 py-1 text-xs font-medium text-white transition-colors hover:bg-white/25"
                            @click="openLightboxFromTurn(turn, asset)"
                          >
                            <Icon name="eye" size="xs" />
                            <span>{{ t('admin.imageStudio.viewLarge') }}</span>
                          </button>
                          <a
                            :href="downloadUrlFor(asset.url)"
                            download
                            class="inline-flex items-center gap-1 rounded-md bg-white/15 px-2 py-1 text-xs font-medium text-white transition-colors hover:bg-white/25"
                          >
                            <Icon name="download" size="xs" />
                            <span>{{ t('admin.imageStudio.download') }}</span>
                          </a>
                        </div>
                      </div>
                    </div>
                  </div>
                </template>
              </div>
            </div>
          </div>

          <!-- Bottom Prompt Composer -->
          <div class="studio-composer-bar shrink-0 border-t border-gray-200 bg-white p-2.5 sm:px-5 sm:py-3.5 dark:border-dark-700 dark:bg-dark-800">
            <form
              ref="composerFormRef"
              class="mx-auto max-w-4xl rounded-xl border border-gray-200 bg-gray-50/60 p-2.5 transition-colors focus-within:border-primary-500 focus-within:bg-white dark:border-dark-600 dark:bg-dark-900/60 dark:focus-within:border-primary-500 dark:focus-within:bg-dark-800"
              :class="{ 'border-primary-500 bg-primary-50/40 dark:bg-primary-900/10': isDraggingOver }"
              @submit.prevent="handleGenerate"
              @dragover.prevent="isDraggingOver = true"
              @dragleave="isDraggingOver = false"
              @drop.prevent="handleDropFiles"
            >
              <!-- Reference Images Tray -->
              <div
                v-if="pendingRefs.length > 0"
                class="mb-2 flex flex-wrap items-center gap-2 border-b border-dashed border-gray-200 pb-2 dark:border-dark-700"
              >
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.imageStudio.pendingRefsLabel') }}</span>
                <span
                  v-for="(refItem, rIdx) in pendingRefs"
                  :key="rIdx"
                  class="inline-flex items-center gap-1.5 rounded-lg border border-primary-200 bg-primary-50 py-1 pl-1.5 pr-2 text-xs font-medium text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/20 dark:text-primary-300"
                >
                  <img :src="thumbUrlFor(refItem.previewUrl, 'sm')" alt="" class="h-6 w-6 rounded object-cover" decoding="async" />
                  <span class="max-w-[120px] truncate">{{ refItem.label }}</span>
                  <button
                    v-if="!isPendingRefPreset(refItem)"
                    type="button"
                    class="rounded p-0.5 hover:bg-primary-100 dark:hover:bg-primary-900/40"
                    :title="t('admin.imageStudio.presets.saveAsPreset')"
                    :aria-label="t('admin.imageStudio.presets.saveAsPreset')"
                    @click="savePendingRefAsPreset(rIdx)"
                  >
                    <Icon name="plus" size="xs" />
                  </button>
                  <button
                    type="button"
                    class="ml-0.5 rounded p-0.5 hover:bg-primary-100 dark:hover:bg-primary-900/40"
                    :aria-label="t('admin.imageStudio.removeRef')"
                    @click="removePendingRef(rIdx)"
                  >
                    <Icon name="x" size="xs" />
                  </button>
                </span>
              </div>

              <label for="studioPromptInput" class="sr-only">{{ t('admin.imageStudio.promptPlaceholder') }}</label>
              <textarea
                id="studioPromptInput"
                ref="promptInputRef"
                v-model="promptText"
                class="studio-prompt-textarea w-full resize-none border-0 bg-transparent px-1 py-1 text-base text-gray-900 placeholder:text-gray-400 focus:outline-none dark:text-gray-100 dark:placeholder:text-dark-400 sm:text-sm"
                :placeholder="t('admin.imageStudio.promptPlaceholder')"
                @compositionend="handleCompositionEnd"
                @keydown="handlePromptKeydown"
                @paste="handlePaste"
              ></textarea>

              <div class="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-gray-200/80 pt-2 dark:border-dark-700">
                <div class="flex flex-wrap items-center gap-1.5 sm:gap-2">
                  <input
                    ref="fileInputRef"
                    type="file"
                    accept="image/*"
                    multiple
                    class="hidden"
                    @change="handleFileSelect"
                  />
                  <button type="button" class="btn btn-secondary btn-sm" @click="fileInputRef?.click()">
                    <Icon name="upload" size="xs" />
                    <span>{{ t('admin.imageStudio.uploadRef') }}</span>
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm"
                    :class="selectedPresetCount > 0 ? 'border border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/20 dark:text-primary-300' : 'btn-secondary'"
                    @click="openPresetDialog"
                  >
                    <Icon name="grid" size="xs" />
                    <span>{{ t('admin.imageStudio.presets.openPicker') }}</span>
                    <span
                      v-if="presets.length > 0"
                      class="rounded-full bg-gray-200/80 px-1.5 text-[10px] font-semibold text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                    >
                      {{ presets.length }}
                    </span>
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm"
                    :class="multiTurn ? 'bg-primary-50 text-primary-700 border border-primary-200 dark:bg-primary-900/20 dark:text-primary-300 dark:border-primary-800/60' : 'btn-secondary'"
                    @click="toggleMultiTurn"
                  >
                    <Icon name="link" size="xs" />
                    <span>{{ multiTurn ? t('admin.imageStudio.multiTurnOn') : t('admin.imageStudio.multiTurnOff') }}</span>
                  </button>
                  <span class="hidden text-[11px] text-gray-400 xl:inline dark:text-dark-400">
                    {{ t('admin.imageStudio.submitShortcutHint') }}
                  </span>
                </div>

                <div class="ml-auto flex items-center gap-2">
                  <button
                    type="submit"
                    class="btn btn-primary btn-sm px-4 py-2"
                    :disabled="submitting"
                  >
                    <span>{{ submitting ? t('admin.imageStudio.submittingBtn') : t('admin.imageStudio.generateBtn') }}</span>
                  </button>
                </div>
              </div>
            </form>
          </div>
        </template>
      </section>

      <!-- Right Pane: Routing & Model Parameters (Drawer on < lg, Sidebar on lg+) -->
      <aside
        id="studioParamsDrawer"
        :role="!isDesktopLayout && mobileDrawer === 'params' ? 'dialog' : undefined"
        :aria-modal="!isDesktopLayout && mobileDrawer === 'params' ? 'true' : undefined"
        :aria-label="!isDesktopLayout ? t('admin.imageStudio.mobile.paramsTitle') : undefined"
        class="studio-drawer-sheet flex-col gap-4 overflow-y-auto border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-900 lg:static lg:z-auto lg:flex lg:h-auto lg:w-80 lg:shrink-0 lg:border-l lg:bg-white lg:shadow-none dark:lg:bg-dark-900/60"
        :class="
          !isDesktopLayout && mobileDrawer === 'params'
            ? 'fixed inset-y-0 right-0 z-50 flex h-[100svh] w-[min(22rem,88dvw)] border-l shadow-2xl'
            : 'hidden'
        "
      >
        <div class="flex items-center justify-between border-b border-gray-200 pb-2.5 dark:border-dark-700 lg:hidden">
          <span class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.imageStudio.mobile.paramsTitle') }}
          </span>
          <button
            ref="paramsDrawerCloseRef"
            type="button"
            class="studio-touch-target inline-flex items-center justify-center rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-800 dark:text-dark-300 dark:hover:bg-dark-700"
            :aria-label="t('admin.imageStudio.mobile.closeDrawer')"
            @click="closeMobileDrawer"
          >
            <Icon name="x" size="sm" />
          </button>
        </div>

        <div>
          <div class="mb-1.5 text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.title') }}
          </div>
          <div class="tabs grid grid-cols-2">
            <button
              type="button"
              class="tab py-1.5 text-xs"
              :class="{ 'tab-active': routeMode === 'group' }"
              @click="setRouteMode('group')"
            >
              {{ t('admin.imageStudio.routing.byGroup') }}
            </button>
            <button
              type="button"
              class="tab py-1.5 text-xs"
              :class="{ 'tab-active': routeMode === 'account' }"
              @click="setRouteMode('account')"
            >
              {{ t('admin.imageStudio.routing.byAccount') }}
            </button>
          </div>
        </div>

        <div v-if="routeMode === 'group'">
          <label for="studioGroupSelect" class="mb-1.5 block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.selectGroup') }}
          </label>
          <select id="studioGroupSelect" v-model="selectedGroupId" class="input py-2 text-base sm:text-xs" @change="syncModelForTarget">
            <option v-for="g in catalog.groups" :key="g.id" :value="g.id">
              {{ g.name }} ({{ g.platform }} · {{ t('admin.imageStudio.routing.accountCount', { count: g.account_count }) }})
            </option>
          </select>
          <p v-if="catalog.groups.length === 0" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
            {{ t('admin.imageStudio.noTargetHint') }}
          </p>
        </div>

        <div v-else>
          <label for="studioAccountSelect" class="mb-1.5 block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.selectAccount') }}
          </label>
          <select id="studioAccountSelect" v-model="selectedAccountId" class="input py-2 text-base sm:text-xs" @change="syncModelForTarget">
            <option v-for="a in catalog.accounts" :key="a.id" :value="a.id">
              {{ a.name }} ({{ a.platform }} / {{ a.type }})
            </option>
          </select>
          <p v-if="catalog.accounts.length === 0" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
            {{ t('admin.imageStudio.noTargetHint') }}
          </p>
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label for="studioModelSelect" class="text-xs font-semibold text-gray-700 dark:text-gray-300">
              {{ t('admin.imageStudio.routing.model') }}
            </label>
            <span v-if="currentPlatformLabel" class="badge badge-gray">{{ currentPlatformLabel }}</span>
          </div>
          <select id="studioModelSelect" v-model="selectedModel" class="input py-2 text-base sm:text-xs">
            <option v-for="m in availableModels" :key="m" :value="m">{{ m }}</option>
          </select>
          <input
            v-model="customModel"
            type="text"
            class="input py-2 text-base sm:text-xs"
            :placeholder="t('admin.imageStudio.routing.customModelPlaceholder')"
          />
        </div>

        <div>
          <div class="mb-1.5 flex items-center justify-between text-xs font-semibold text-gray-700 dark:text-gray-300">
            <span>{{ t('admin.imageStudio.routing.aspectRatio') }}</span>
            <span class="font-normal text-gray-500 dark:text-dark-400">{{ aspectRatioLabel }}</span>
          </div>
          <div class="grid grid-cols-3 gap-1.5">
            <button
              v-for="r in aspectRatioOptions"
              :key="r.value"
              type="button"
              class="flex flex-col items-center justify-center gap-1 rounded-xl border py-2 text-xs font-medium transition-colors"
              :class="
                aspectRatio === r.value
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
                  : 'border-gray-200 bg-gray-50 text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              :aria-pressed="aspectRatio === r.value"
              @click="aspectRatio = r.value"
            >
              <span
                class="rounded-[2px] border border-current opacity-80"
                :class="r.value === 'auto' ? 'border-dashed' : ''"
                :style="{ width: `${r.w}px`, height: `${r.h}px` }"
              ></span>
              <span>{{ r.value === 'auto' ? t('admin.imageStudio.qualityOptions.auto') : r.value }}</span>
            </button>
          </div>
        </div>

        <div>
          <div class="mb-1.5 text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.quality') }}
          </div>
          <div class="grid grid-cols-3 gap-1.5">
            <button
              v-for="q in qualityChoices"
              :key="q.value"
              type="button"
              class="rounded-xl border py-2 text-xs font-medium transition-colors"
              :class="
                imageSize === q.value
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
                  : 'border-gray-200 bg-gray-50 text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              @click="imageSize = q.value"
            >
              {{ q.label }}
            </button>
          </div>
        </div>

        <div v-if="isOpenAIModelSelected">
          <div class="mb-1.5 text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.inputFidelity') }}
          </div>
          <div class="grid grid-cols-3 gap-1.5" role="group" :aria-label="t('admin.imageStudio.routing.inputFidelity')">
            <button
              v-for="f in fidelityChoices"
              :key="f.value"
              type="button"
              class="rounded-xl border py-2 text-xs font-medium transition-colors"
              :class="
                inputFidelity === f.value
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
                  : 'border-gray-200 bg-gray-50 text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              :aria-pressed="inputFidelity === f.value"
              @click="setInputFidelity(f.value)"
            >
              {{ f.label }}
            </button>
          </div>
          <p class="mt-1 text-[11px] leading-relaxed text-gray-400 dark:text-dark-400">
            {{ t('admin.imageStudio.routing.inputFidelityHint') }}
          </p>
        </div>

        <div>
          <div class="mb-1.5 text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.routing.count') }}
          </div>
          <div class="grid grid-cols-3 gap-1.5">
            <button
              v-for="n in [1, 2, 4]"
              :key="n"
              type="button"
              class="rounded-xl border py-2 text-xs font-medium transition-colors"
              :class="
                imageCount === n
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
                  : 'border-gray-200 bg-gray-50 text-gray-600 hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              @click="imageCount = n"
            >
              {{ t('admin.imageStudio.routing.countOption', { n }) }}
            </button>
          </div>
        </div>

        <details
          :open="presets.length > 0"
          class="rounded-xl border border-gray-200 bg-gray-50/70 p-3 dark:border-dark-700 dark:bg-dark-800/50"
        >
          <summary class="flex cursor-pointer list-none items-center justify-between gap-2 text-xs font-semibold text-gray-700 dark:text-gray-200">
            <span class="flex items-center gap-1.5">
              <span>{{ t('admin.imageStudio.presets.title') }}</span>
              <span v-if="presets.length > 0" class="badge badge-gray text-[10px]">
                {{ t('admin.imageStudio.presets.countBadge', { count: presets.length }) }}
              </span>
            </span>
            <button
              type="button"
              class="text-[11px] font-medium text-primary-600 hover:text-primary-500 dark:text-primary-400"
              @click.prevent.stop="openPresetDialog"
            >
              {{ t('admin.imageStudio.presets.manage') }}
            </button>
          </summary>

          <div class="mt-2.5">
            <div v-if="presets.length === 0" class="space-y-2 text-[11px] leading-relaxed text-gray-500 dark:text-dark-400">
              <p>{{ t('admin.imageStudio.presets.emptyHint') }}</p>
              <button type="button" class="btn btn-secondary btn-sm w-full" @click="openPresetDialog">
                <Icon name="upload" size="xs" />
                <span>{{ t('admin.imageStudio.presets.uploadBtn') }}</span>
              </button>
            </div>

            <div v-else class="grid grid-cols-3 gap-1.5">
              <button
                v-for="preset in presets"
                :key="preset.id"
                type="button"
                class="group relative overflow-hidden rounded-lg border bg-white text-left transition-all dark:bg-dark-900"
                :class="
                  isPresetSelected(preset)
                    ? 'border-primary-500 ring-2 ring-primary-500/25'
                    : 'border-gray-200 hover:border-gray-300 dark:border-dark-700 dark:hover:border-dark-500'
                "
                :title="preset.name"
                @click="togglePresetRef(preset)"
              >
                <div class="aspect-square overflow-hidden bg-gray-100 dark:bg-dark-800">
                  <img :src="thumbUrlFor(preset.url, 'sm')" :alt="preset.name" loading="lazy" decoding="async" class="h-full w-full object-cover" />
                </div>
                <span
                  v-if="isPresetSelected(preset)"
                  class="absolute right-1 top-1 flex h-4 w-4 items-center justify-center rounded-full bg-primary-600 text-white shadow-sm"
                >
                  <Icon name="check" size="xs" />
                </span>
                <div class="truncate px-1.5 py-1 text-[10px] font-medium text-gray-700 dark:text-gray-200">
                  {{ preset.name }}
                </div>
              </button>
            </div>
          </div>
        </details>

        <div class="mt-auto rounded-xl border border-gray-200 bg-gray-50 p-3 text-xs leading-relaxed text-gray-600 dark:border-dark-700 dark:bg-dark-800/70 dark:text-dark-300">
          <div class="mb-1 font-semibold text-gray-900 dark:text-white">{{ t('admin.imageStudio.routing.persistenceTitle') }}</div>
          <p>{{ t('admin.imageStudio.routing.persistenceDesc') }}</p>
        </div>
      </aside>
    </div>

    <!-- Lightbox Native Dialog -->
    <dialog
      ref="lightboxDialogRef"
      v-bind="{ closedby: 'any' }"
      :aria-label="t('admin.imageStudio.lightbox.title')"
      class="studio-lightbox m-auto w-[min(980px,94vw)] max-h-[90dvh] overflow-y-auto rounded-2xl border border-gray-200 bg-white p-0 text-gray-900 shadow-2xl backdrop:bg-black/60 backdrop:backdrop-blur-xs dark:border-dark-700 dark:bg-dark-800 dark:text-gray-100 md:overflow-hidden"
      @click="handleLightboxBackdropClick"
    >
      <div v-if="lightboxData" class="grid grid-cols-1 md:max-h-[90dvh] md:grid-cols-[minmax(0,1fr)_288px]">
        <div class="flex min-h-[200px] items-center justify-center bg-gray-950 p-3 sm:p-4 md:min-h-[340px]">
          <img :src="lightboxData.asset.url" :alt="lightboxData.prompt" class="max-h-[48dvh] max-w-full rounded-lg object-contain md:max-h-[78dvh]" />
        </div>
        <div class="flex flex-col gap-3 overflow-y-auto border-t border-gray-200 p-4 dark:border-dark-700 md:border-l md:border-t-0">
          <div class="flex items-center justify-between gap-2">
            <h3 class="text-sm font-semibold">{{ t('admin.imageStudio.lightbox.title') }}</h3>
            <button type="button" class="btn btn-secondary btn-sm px-2.5 py-1" @click="closeLightbox">
              <Icon name="x" size="xs" />
              <span>{{ t('admin.imageStudio.lightbox.close') }}</span>
            </button>
          </div>

          <div class="space-y-1.5">
            <p class="whitespace-pre-wrap text-xs leading-relaxed text-gray-600 dark:text-gray-300">{{ lightboxData.prompt }}</p>
            <button
              type="button"
              class="inline-flex min-h-6 min-w-6 items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] font-medium transition-colors"
              :class="
                copiedPromptKey === 'lightbox'
                  ? 'text-emerald-600 dark:text-emerald-400'
                  : 'text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-700 dark:hover:text-gray-200'
              "
              :data-copied="copiedPromptKey === 'lightbox' ? '' : undefined"
              @click="handleCopyPrompt('lightbox', lightboxData.prompt)"
            >
              <Icon
                :name="copiedPromptKey === 'lightbox' ? 'check' : 'copy'"
                size="xs"
                aria-hidden="true"
              />
              <span>{{ copiedPromptKey === 'lightbox' ? t('common.copied') : t('admin.imageStudio.copyPrompt') }}</span>
            </button>
          </div>

          <dl class="space-y-2 border-t border-gray-100 pt-2 text-xs dark:border-dark-700">
            <div class="flex justify-between gap-2">
              <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.imageStudio.lightbox.model') }}</dt>
              <dd class="truncate font-medium">{{ lightboxData.model }}</dd>
            </div>
            <div v-if="lightboxData.routeLabel" class="flex justify-between gap-2">
              <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.imageStudio.lightbox.route') }}</dt>
              <dd class="truncate font-medium">{{ lightboxData.routeLabel }}</dd>
            </div>
            <div class="flex justify-between gap-2">
              <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.imageStudio.lightbox.spec') }}</dt>
              <dd class="font-medium">{{ lightboxData.spec }}</dd>
            </div>
            <div class="flex justify-between gap-2">
              <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.imageStudio.lightbox.latency') }}</dt>
              <dd class="font-mono font-medium">{{ formatSeconds(lightboxData.latencyMs) }}</dd>
            </div>
          </dl>

          <div v-if="lightboxData.asset.revised_prompt" class="rounded-lg bg-gray-50 p-2.5 text-xs text-gray-600 dark:bg-dark-900/60 dark:text-gray-300">
            <div class="mb-1 font-medium text-gray-800 dark:text-gray-200">{{ t('admin.imageStudio.lightbox.revisedPrompt') }}</div>
            <p class="line-clamp-4">{{ lightboxData.asset.revised_prompt }}</p>
          </div>

          <div class="mt-auto flex flex-col gap-2 pt-2">
            <button type="button" class="btn btn-primary btn-sm w-full" @click="editFromLightbox">
              <Icon name="edit" size="xs" />
              <span>{{ t('admin.imageStudio.lightbox.editFromThis') }}</span>
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm w-full"
              @click="saveAssetAsPreset(lightboxData.asset, lightboxData.prompt)"
            >
              <Icon name="plus" size="xs" />
              <span>{{ t('admin.imageStudio.presets.saveAsPreset') }}</span>
            </button>
            <a :href="downloadUrlFor(lightboxData.asset.url)" download class="btn btn-secondary btn-sm w-full">
              <Icon name="download" size="xs" />
              <span>{{ t('admin.imageStudio.download') }}</span>
            </a>
          </div>
        </div>
      </div>
    </dialog>

    <!-- Preset Reference Library Native Dialog -->
    <dialog
      ref="presetDialogRef"
      v-bind="{ closedby: 'any' }"
      aria-labelledby="presetDialogTitle"
      class="studio-modal m-auto w-[min(760px,94vw)] max-h-[86dvh] overflow-hidden rounded-2xl border border-gray-200 bg-white p-0 text-gray-900 shadow-2xl backdrop:bg-black/60 backdrop:backdrop-blur-xs dark:border-dark-700 dark:bg-dark-800 dark:text-gray-100"
      @pointerdown="handlePresetDialogPointerDown"
      @pointerup="handlePresetDialogPointerUp"
    >
      <div class="flex max-h-[86dvh] flex-col">
        <div class="flex items-center justify-between gap-3 border-b border-gray-200 px-5 py-3.5 dark:border-dark-700">
          <div class="flex items-center gap-2">
            <h1 id="presetDialogTitle" class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.imageStudio.presets.title') }}
            </h1>
            <span class="badge badge-gray">{{ t('admin.imageStudio.presets.countBadge', { count: presets.length }) }}</span>
          </div>
          <button type="button" class="btn btn-secondary btn-sm px-2.5 py-1" @click="closePresetDialog">
            <Icon name="x" size="xs" />
            <span>{{ t('admin.imageStudio.presets.close') }}</span>
          </button>
        </div>

        <div class="space-y-4 overflow-y-auto p-5">
          <div
            class="rounded-xl border border-dashed p-3.5 transition-colors"
            :class="
              isPresetDragging
                ? 'border-primary-500 bg-primary-50/50 dark:bg-primary-900/20'
                : 'border-gray-300 bg-gray-50/70 dark:border-dark-600 dark:bg-dark-900/50'
            "
            @dragover.prevent="isPresetDragging = true"
            @dragleave="isPresetDragging = false"
            @drop.prevent="handlePresetDrop"
          >
            <input
              ref="presetFileInputRef"
              type="file"
              accept="image/*"
              multiple
              class="hidden"
              @change="handlePresetFileSelect"
            />
            <div class="flex flex-col gap-2.5 sm:flex-row sm:items-center">
              <input
                v-model="presetNameInput"
                type="text"
                maxlength="80"
                class="input flex-1 py-2 text-xs"
                :placeholder="t('admin.imageStudio.presets.namePlaceholder')"
              />
              <button
                type="button"
                autofocus
                class="btn btn-primary btn-sm shrink-0 px-3.5 py-2"
                :disabled="uploadingPreset"
                @click="presetFileInputRef?.click()"
              >
                <Icon name="upload" size="xs" />
                <span>{{ uploadingPreset ? t('admin.imageStudio.presets.uploadingBtn') : t('admin.imageStudio.presets.uploadBtn') }}</span>
              </button>
            </div>
            <p class="mt-2 text-[11px] text-gray-500 dark:text-dark-400">
              {{ t('admin.imageStudio.presets.dropHint') }}
            </p>
          </div>

          <div v-if="presets.length === 0" class="empty-state py-10">
            <Icon name="grid" size="lg" class="mb-2 text-gray-300 dark:text-dark-600" />
            <div class="empty-state-description">{{ t('admin.imageStudio.presets.emptyHint') }}</div>
          </div>

          <div v-else class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
            <article
              v-for="preset in presets"
              :key="preset.id"
              class="flex flex-col overflow-hidden rounded-xl border bg-white transition-colors dark:bg-dark-900"
              :class="
                isPresetSelected(preset)
                  ? 'border-primary-500 ring-2 ring-primary-500/20'
                  : 'border-gray-200 dark:border-dark-700'
              "
            >
              <button
                type="button"
                class="group relative aspect-square overflow-hidden bg-gray-100 dark:bg-dark-800"
                @click="togglePresetRef(preset)"
              >
                <img :src="thumbUrlFor(preset.url, 'sm')" :alt="preset.name" loading="lazy" decoding="async" class="h-full w-full object-cover transition-transform duration-150 group-hover:scale-[1.02]" />
                <span
                  class="studio-preset-badge absolute right-1.5 top-1.5 inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] font-medium shadow-sm"
                  :class="
                    isPresetSelected(preset)
                      ? 'bg-primary-600 text-white'
                      : 'bg-gray-900/70 text-white opacity-0 transition-opacity group-hover:opacity-100'
                  "
                >
                  <Icon v-if="isPresetSelected(preset)" name="check" size="xs" />
                  <span>{{ isPresetSelected(preset) ? t('admin.imageStudio.presets.selected') : t('admin.imageStudio.presets.select') }}</span>
                </span>
              </button>

              <div class="flex flex-col gap-1.5 p-2">
                <form
                  v-if="editingPresetId === preset.id"
                  class="flex items-center gap-1"
                  @submit.prevent="commitRenamePreset(preset)"
                >
                  <input
                    v-model="editingPresetName"
                    type="text"
                    maxlength="80"
                    class="input min-w-0 flex-1 px-2 py-1 text-xs"
                    @keydown.esc.stop.prevent="cancelRenamePreset"
                  />
                  <button type="submit" class="btn btn-primary btn-sm px-2 py-1 text-[11px]">
                    {{ t('admin.imageStudio.presets.saveName') }}
                  </button>
                </form>

                <div v-else class="flex items-center justify-between gap-1">
                  <span class="truncate text-xs font-medium text-gray-800 dark:text-gray-200" :title="preset.name">
                    {{ preset.name }}
                  </span>
                  <div class="flex shrink-0 items-center gap-0.5">
                    <button
                      type="button"
                      class="rounded p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-gray-200"
                      :title="t('admin.imageStudio.presets.rename')"
                      :aria-label="t('admin.imageStudio.presets.rename')"
                      @click="startRenamePreset(preset)"
                    >
                      <Icon name="edit" size="xs" />
                    </button>
                    <button
                      type="button"
                      class="rounded p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-red-500 dark:hover:bg-dark-800"
                      :title="t('admin.imageStudio.presets.delete')"
                      :aria-label="t('admin.imageStudio.presets.delete')"
                      @click="handleDeletePreset(preset)"
                    >
                      <Icon name="trash" size="xs" />
                    </button>
                  </div>
                </div>
              </div>
            </article>
          </div>
        </div>
      </div>
    </dialog>

    <span class="sr-only" role="status">{{ copyLiveStatus }}</span>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import {
  imageStudioAPI,
  type ImageStudioAsset,
  type ImageStudioCatalog,
  type ImageStudioGalleryItem,
  type ImageStudioPreset,
  type ImageStudioSession,
  type ImageStudioTurn
} from '@/api/admin/imageStudio'

interface PendingRefItem {
  label: string
  previewUrl: string
  localKey?: string
  dataUrl?: string
}

interface LightboxState {
  sessionId: number
  asset: ImageStudioAsset
  prompt: string
  model: string
  routeLabel: string
  spec: string
  latencyMs: number
}

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const catalog = ref<ImageStudioCatalog>({
  groups: [],
  accounts: [],
  storage: { s3_enabled: false, local_dir: '' }
})

const activeView = ref<'chat' | 'gallery'>('chat')
const sessions = ref<ImageStudioSession[]>([])
const activeSession = ref<ImageStudioSession | null>(null)
const activeTurns = ref<ImageStudioTurn[]>([])
const galleryItems = ref<ImageStudioGalleryItem[]>([])
const galleryTotal = ref(0)
const presets = ref<ImageStudioPreset[]>([])
const uploadingPreset = ref(false)
const presetNameInput = ref('')
const isPresetDragging = ref(false)
const editingPresetId = ref<number | null>(null)
const editingPresetName = ref('')
const copiedPromptKey = ref<string | null>(null)
const copyLiveStatus = ref('')
let copyResetTimer: ReturnType<typeof setTimeout> | null = null
let lastCopyAnnouncement = ''

const searchQuery = ref('')
const loadingSession = ref(false)
const loadingGallery = ref(false)
const submitting = ref(false)
const cancellingTurnIds = ref<number[]>([])
const isDraggingOver = ref(false)

const INPUT_FIDELITY_STORAGE_KEY = 'sub2api:image-studio:input-fidelity'
type StudioInputFidelity = 'auto' | 'low' | 'high'

function readStoredInputFidelity(): StudioInputFidelity {
  try {
    const raw = window.localStorage.getItem(INPUT_FIDELITY_STORAGE_KEY)
    if (raw === 'auto' || raw === 'low' || raw === 'high') {
      return raw
    }
  } catch {
    // Ignore storage access errors.
  }
  return 'high'
}

const routeMode = ref<'group' | 'account'>('group')
const selectedGroupId = ref<number | null>(null)
const selectedAccountId = ref<number | null>(null)
const selectedModel = ref('')
const customModel = ref('')
const aspectRatio = ref('1:1')
const imageSize = ref('1K')
const inputFidelity = ref<StudioInputFidelity>(readStoredInputFidelity())
const imageCount = ref(1)
const multiTurn = ref(true)

const promptText = ref('')
const pendingRefs = ref<PendingRefItem[]>([])

const stageScrollRef = ref<HTMLElement | null>(null)
const composerFormRef = ref<HTMLFormElement | null>(null)
const promptInputRef = ref<HTMLTextAreaElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const presetFileInputRef = ref<HTMLInputElement | null>(null)
const lightboxDialogRef = ref<HTMLDialogElement | null>(null)
const presetDialogRef = ref<HTMLDialogElement | null>(null)
const lightboxData = ref<LightboxState | null>(null)
let presetPressedOutside = false

const isDesktopLayout = ref(typeof window !== 'undefined' && typeof window.matchMedia === 'function' ? window.matchMedia('(min-width: 1024px)').matches : true)
const mobileDrawer = ref<'sessions' | 'params' | null>(null)
const sessionsDrawerTriggerRef = ref<HTMLButtonElement | null>(null)
const paramsDrawerTriggerRef = ref<HTMLButtonElement | null>(null)
const sessionsDrawerCloseRef = ref<HTMLButtonElement | null>(null)
const paramsDrawerCloseRef = ref<HTMLButtonElement | null>(null)
let desktopMediaQuery: MediaQueryList | null = null

function openMobileDrawer(drawer: 'sessions' | 'params') {
  if (isDesktopLayout.value) return
  mobileDrawer.value = drawer
  void nextTick(() => {
    const closeBtn = drawer === 'sessions' ? sessionsDrawerCloseRef.value : paramsDrawerCloseRef.value
    closeBtn?.focus({ preventScroll: true })
  })
}

function closeMobileDrawer() {
  const prev = mobileDrawer.value
  if (!prev) return
  mobileDrawer.value = null
  void nextTick(() => {
    const trigger = prev === 'sessions' ? sessionsDrawerTriggerRef.value : paramsDrawerTriggerRef.value
    trigger?.focus({ preventScroll: true })
  })
}

function handleDesktopMediaChange(event: MediaQueryListEvent) {
  isDesktopLayout.value = event.matches
  if (event.matches && mobileDrawer.value !== null) {
    mobileDrawer.value = null
  }
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && !isDesktopLayout.value && mobileDrawer.value !== null) {
    event.preventDefault()
    closeMobileDrawer()
  }
}

const POLL_INTERVAL_MS = 2000
const clockNow = ref(Date.now())
const localTurnStartedAt = new Map<number, number>()
const locallyCancelledIds = new Set<number>()
let elapsedTimer: ReturnType<typeof setInterval> | null = null
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollInFlight = false
let isUnmounted = false
let sessionLoadSeq = 0
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
let lastCompositionEndAt: number | null = null

const hasRunningInActiveSession = computed(() => activeTurns.value.some((item) => item.status === 'running'))
const hasAnyRunningSession = computed(
  () => hasRunningInActiveSession.value || sessions.value.some((sess) => (sess.running_count ?? 0) > 0)
)
const selectedPresetCount = computed(() =>
  presets.value.filter((preset) => pendingRefs.value.some((r) => r.localKey === preset.local_key)).length
)

const aspectRatioOptions = [
  { value: 'auto', w: 14, h: 14 },
  { value: '1:1', w: 13, h: 13 },
  { value: '16:9', w: 18, h: 10 },
  { value: '9:16', w: 10, h: 18 },
  { value: '4:3', w: 16, h: 12 },
  { value: '3:4', w: 12, h: 16 },
  { value: '3:2', w: 17, h: 11 },
  { value: '2:3', w: 11, h: 17 },
  { value: '21:9', w: 20, h: 9 }
]

const aspectRatioLabel = computed(() =>
  aspectRatio.value === 'auto' ? t('admin.imageStudio.qualityOptions.auto') : aspectRatio.value
)

const currentGroup = computed(() => catalog.value.groups.find((g) => g.id === selectedGroupId.value) ?? null)
const currentAccount = computed(() => catalog.value.accounts.find((a) => a.id === selectedAccountId.value) ?? null)

const currentPlatformLabel = computed(() => {
  if (routeMode.value === 'group') {
    return currentGroup.value?.platform || ''
  }
  return currentAccount.value?.platform || ''
})

const availableModels = computed<string[]>(() => {
  const list = routeMode.value === 'group' ? currentGroup.value?.models : currentAccount.value?.models
  return list?.length ? list : ['gemini-3-pro-image', 'gpt-image-1.5', 'grok-imagine-image-quality']
})

const effectiveModel = computed(() => customModel.value.trim() || selectedModel.value.trim())

const isOpenAIModelSelected = computed(() => effectiveModel.value.toLowerCase().startsWith('gpt-image'))

const qualityChoices = computed(() => {
  if (isOpenAIModelSelected.value) {
    return [
      { value: 'auto', label: t('admin.imageStudio.qualityOptions.auto') },
      { value: 'high', label: t('admin.imageStudio.qualityOptions.high') },
      { value: 'medium', label: t('admin.imageStudio.qualityOptions.medium') }
    ]
  }
  return [
    { value: '1K', label: t('admin.imageStudio.qualityOptions.tier1K') },
    { value: '2K', label: t('admin.imageStudio.qualityOptions.tier2K') },
    { value: '4K', label: t('admin.imageStudio.qualityOptions.tier4K') }
  ]
})

const fidelityChoices = computed<Array<{ value: StudioInputFidelity; label: string }>>(() => [
  { value: 'auto', label: t('admin.imageStudio.fidelityOptions.auto') },
  { value: 'low', label: t('admin.imageStudio.fidelityOptions.low') },
  { value: 'high', label: t('admin.imageStudio.fidelityOptions.high') }
])

function setInputFidelity(value: StudioInputFidelity) {
  inputFidelity.value = value
  try {
    window.localStorage.setItem(INPUT_FIDELITY_STORAGE_KEY, value)
  } catch {
    // Ignore storage access errors.
  }
}

function syncModelForTarget() {
  const models = availableModels.value
  if (models.length > 0 && !models.includes(selectedModel.value)) {
    selectedModel.value = models[0]
  }
  if (!qualityChoices.value.some((q) => q.value === imageSize.value)) {
    imageSize.value = qualityChoices.value[0].value
  }
}

function setRouteMode(mode: 'group' | 'account') {
  routeMode.value = mode
  if (mode === 'group' && selectedGroupId.value == null && catalog.value.groups.length > 0) {
    selectedGroupId.value = catalog.value.groups[0].id
  }
  if (mode === 'account' && selectedAccountId.value == null && catalog.value.accounts.length > 0) {
    selectedAccountId.value = catalog.value.accounts[0].id
  }
  syncModelForTarget()
}

async function loadInitialData() {
  try {
    const [cat, sessionList, presetList] = await Promise.all([
      imageStudioAPI.getCatalog(),
      imageStudioAPI.listSessions(),
      imageStudioAPI.listPresets().catch(() => [])
    ])
    catalog.value = cat
    presets.value = presetList || []
    if (cat.groups.length > 0) {
      routeMode.value = 'group'
      selectedGroupId.value = cat.groups[0].id
    } else if (cat.accounts.length > 0) {
      routeMode.value = 'account'
      selectedAccountId.value = cat.accounts[0].id
    }
    if (cat.accounts.length > 0 && selectedAccountId.value == null) {
      selectedAccountId.value = cat.accounts[0].id
    }
    syncModelForTarget()

    sessions.value = sessionList || []
    if (sessions.value.length > 0) {
      await selectSession(sessions.value[0].id)
    }
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}

async function selectSession(id: number) {
  const seq = ++sessionLoadSeq
  activeView.value = 'chat'
  if (mobileDrawer.value === 'sessions') {
    mobileDrawer.value = null
  }
  loadingSession.value = true
  try {
    const detail = await imageStudioAPI.getSessionDetail(id)
    if (isUnmounted || seq !== sessionLoadSeq) return
    activeSession.value = detail.session
    activeTurns.value = detail.turns || []
    applySessionSettings(detail.session)
    await scrollStageToBottom()
    syncPolling()
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  } finally {
    if (seq === sessionLoadSeq) {
      loadingSession.value = false
    }
  }
}

function applySessionSettings(sess: ImageStudioSession) {
  if (sess.route_mode === 'account' && sess.account_id) {
    routeMode.value = 'account'
    selectedAccountId.value = sess.account_id
  } else if (sess.group_id) {
    routeMode.value = 'group'
    selectedGroupId.value = sess.group_id
  }
  if (sess.aspect_ratio) aspectRatio.value = sess.aspect_ratio
  if (sess.image_size) imageSize.value = sess.image_size
  if (sess.image_count > 0) imageCount.value = sess.image_count
  multiTurn.value = sess.multi_turn
  if (sess.model) {
    if (availableModels.value.includes(sess.model)) {
      selectedModel.value = sess.model
      customModel.value = ''
    } else {
      customModel.value = sess.model
    }
  } else {
    syncModelForTarget()
  }
}

async function handleCreateNewSession() {
  sessionLoadSeq++
  activeView.value = 'chat'
  if (mobileDrawer.value === 'sessions') {
    mobileDrawer.value = null
  }
  activeSession.value = null
  activeTurns.value = []
  pendingRefs.value = []
  await nextTick()
  promptInputRef.value?.focus()
}

async function switchView(view: 'chat' | 'gallery') {
  activeView.value = view
  if (mobileDrawer.value === 'sessions') {
    mobileDrawer.value = null
  }
  if (view === 'gallery') {
    await loadGallery()
  }
}

async function loadGallery() {
  loadingGallery.value = true
  try {
    const res = await imageStudioAPI.listGallery(1, 60, searchQuery.value.trim())
    galleryItems.value = res.items || []
    galleryTotal.value = res.total || 0
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  } finally {
    loadingGallery.value = false
  }
}

function handleSearchInput() {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(async () => {
    try {
      sessions.value = await imageStudioAPI.listSessions(searchQuery.value.trim())
      if (activeView.value === 'gallery') {
        await loadGallery()
      }
    } catch {
      // ignore transient search errors
    }
  }, 220)
}

function toggleMultiTurn() {
  multiTurn.value = !multiTurn.value
  if (activeSession.value) {
    void imageStudioAPI.updateSession(activeSession.value.id, { multi_turn: multiTurn.value })
  }
}

async function handleGenerate() {
  if (submitting.value) return
  const prompt = promptText.value.trim()
  if (!prompt) {
    appStore.showError(t('admin.imageStudio.messages.promptRequired'))
    promptInputRef.value?.focus()
    return
  }
  if (!effectiveModel.value) {
    appStore.showError(t('admin.imageStudio.messages.modelRequired'))
    return
  }
  if (routeMode.value === 'group' && !selectedGroupId.value) {
    appStore.showError(t('admin.imageStudio.messages.targetRequired'))
    return
  }
  if (routeMode.value === 'account' && !selectedAccountId.value) {
    appStore.showError(t('admin.imageStudio.messages.targetRequired'))
    return
  }

  const refKeys = pendingRefs.value.filter((r) => r.localKey).map((r) => r.localKey as string)
  const refUploads = pendingRefs.value
    .filter((r) => r.dataUrl)
    .map((r) => ({ label: r.label, data_url: r.dataUrl as string }))

  submitting.value = true
  try {
    const res = await imageStudioAPI.generate({
      session_id: activeSession.value?.id,
      prompt,
      route_mode: routeMode.value,
      group_id: routeMode.value === 'group' ? selectedGroupId.value : null,
      account_id: routeMode.value === 'account' ? selectedAccountId.value : null,
      model: effectiveModel.value,
      aspect_ratio: aspectRatio.value,
      image_size: imageSize.value,
      input_fidelity: isOpenAIModelSelected.value ? inputFidelity.value : undefined,
      count: imageCount.value,
      multi_turn: multiTurn.value,
      reference_asset_keys: refKeys,
      reference_uploads: refUploads
    })

    sessionLoadSeq++
    promptText.value = ''
    pendingRefs.value = []
    if (res.turn.status === 'running') {
      localTurnStartedAt.set(res.turn.id, Date.now())
      clockNow.value = Date.now()
    }
    activeSession.value = res.session
    const existingIdx = activeTurns.value.findIndex((item) => item.id === res.turn.id)
    if (existingIdx >= 0) {
      activeTurns.value.splice(existingIdx, 1, res.turn)
    } else {
      activeTurns.value.push(res.turn)
    }
    sessions.value = await imageStudioAPI.listSessions(searchQuery.value.trim())
    if (res.turn.status === 'succeeded') {
      appStore.showSuccess(t('admin.imageStudio.messages.generated'))
    } else if (res.turn.status === 'failed') {
      appStore.showError(res.turn.error_message || t('common.unknownError'))
    }
    await scrollStageToBottom()
    syncPolling()
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  } finally {
    submitting.value = false
  }
}

function isCancellingTurn(turnId: number) {
  return cancellingTurnIds.value.includes(turnId)
}

async function handleCancelTurn(turnId: number) {
  if (isCancellingTurn(turnId)) return
  cancellingTurnIds.value = [...cancellingTurnIds.value, turnId]
  locallyCancelledIds.add(turnId)
  try {
    const updated = await imageStudioAPI.cancelTurn(turnId)
    localTurnStartedAt.delete(turnId)
    const idx = activeTurns.value.findIndex((item) => item.id === turnId)
    if (idx >= 0) {
      activeTurns.value.splice(idx, 1, updated)
    }
    sessions.value = await imageStudioAPI.listSessions(searchQuery.value.trim())
    if (updated.status === 'succeeded') {
      appStore.showSuccess(t('admin.imageStudio.messages.generated'))
    } else {
      appStore.showSuccess(t('admin.imageStudio.messages.cancelled'))
    }
    syncPolling()
  } catch (err: any) {
    locallyCancelledIds.delete(turnId)
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  } finally {
    cancellingTurnIds.value = cancellingTurnIds.value.filter((id) => id !== turnId)
  }
}

function syncPolling() {
  if (isUnmounted || !hasAnyRunningSession.value) {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    if (elapsedTimer) {
      clearInterval(elapsedTimer)
      elapsedTimer = null
    }
    return
  }
  if (!elapsedTimer) {
    clockNow.value = Date.now()
    elapsedTimer = setInterval(() => {
      clockNow.value = Date.now()
    }, 500)
  }
  if (!pollTimer && !pollInFlight) {
    pollTimer = setTimeout(() => {
      pollTimer = null
      void pollRunningState()
    }, POLL_INTERVAL_MS)
  }
}

async function pollRunningState() {
  if (isUnmounted || pollInFlight || !hasAnyRunningSession.value) return
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  pollInFlight = true
  try {
    const currentSessionId = activeSession.value?.id
    const seq = sessionLoadSeq
    const prevRunningIds = new Set(
      activeTurns.value.filter((item) => item.status === 'running').map((item) => item.id)
    )
    const prevTotalRunning = sessions.value.reduce((sum, s) => sum + (s.running_count ?? 0), 0)

    if (currentSessionId && prevRunningIds.size > 0) {
      const detail = await imageStudioAPI.getSessionDetail(currentSessionId)
      if (!isUnmounted && seq === sessionLoadSeq && activeSession.value?.id === currentSessionId) {
        const nextTurns = detail.turns || []
        let finishedCount = 0
        let succeededCount = 0
        const failedMessages: string[] = []
        for (const item of nextTurns) {
          if (!prevRunningIds.has(item.id) || item.status === 'running') continue
          finishedCount++
          localTurnStartedAt.delete(item.id)
          if (item.status === 'succeeded') {
            succeededCount++
          } else if (item.status === 'failed') {
            if (locallyCancelledIds.has(item.id)) {
              locallyCancelledIds.delete(item.id)
            } else {
              failedMessages.push(item.error_message || t('common.unknownError'))
            }
          }
        }
        activeSession.value = detail.session
        activeTurns.value = nextTurns

        if (succeededCount > 0) {
          appStore.showSuccess(t('admin.imageStudio.messages.generated'))
          if (activeView.value === 'chat') {
            await scrollStageToBottom()
          }
        }
        if (failedMessages.length > 0) {
          appStore.showError(failedMessages[0])
        }

        const otherRunning = sessions.value.some(
          (s) => s.id !== currentSessionId && (s.running_count ?? 0) > 0
        )
        if (finishedCount > 0 || otherRunning) {
          sessions.value = await imageStudioAPI.listSessions(searchQuery.value.trim())
          if (succeededCount > 0 && activeView.value === 'gallery') {
            await loadGallery()
          }
        }
      }
    } else {
      const nextSessions = await imageStudioAPI.listSessions(searchQuery.value.trim())
      if (!isUnmounted) {
        sessions.value = nextSessions || []
        const nextTotalRunning = sessions.value.reduce((sum, s) => sum + (s.running_count ?? 0), 0)
        if (nextTotalRunning < prevTotalRunning && activeView.value === 'gallery') {
          await loadGallery()
        }
      }
    }
  } catch {
    // keep polling across transient network errors
  } finally {
    pollInFlight = false
    syncPolling()
  }
}

function handleVisibilityChange() {
  if (!document.hidden && hasAnyRunningSession.value) {
    void pollRunningState()
  }
}

watch(hasAnyRunningSession, () => {
  syncPolling()
})

async function handleDeleteActiveSession() {
  if (!activeSession.value) return
  if (!window.confirm(t('admin.imageStudio.confirmDeleteSession'))) return
  try {
    sessionLoadSeq++
    const deletedId = activeSession.value.id
    await imageStudioAPI.deleteSession(deletedId)
    sessions.value = sessions.value.filter((s) => s.id !== deletedId)
    activeSession.value = null
    activeTurns.value = []
    if (sessions.value.length > 0) {
      await selectSession(sessions.value[0].id)
    }
    appStore.showSuccess(t('admin.imageStudio.messages.sessionDeleted'))
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}

async function handleDeleteTurn(turnId: number) {
  try {
    await imageStudioAPI.deleteTurn(turnId)
    activeTurns.value = activeTurns.value.filter((item) => item.id !== turnId)
    sessions.value = await imageStudioAPI.listSessions(searchQuery.value.trim())
    appStore.showSuccess(t('admin.imageStudio.messages.turnDeleted'))
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}

function addAssetToPendingRefs(asset: ImageStudioAsset) {
  if (!pendingRefs.value.some((r) => r.localKey === asset.local_key)) {
    pendingRefs.value.push({
      label: asset.label || 'Ref',
      previewUrl: asset.url,
      localKey: asset.local_key
    })
  }
  promptInputRef.value?.focus()
  appStore.showSuccess(t('admin.imageStudio.messages.refAdded'))
}

function removePendingRef(idx: number) {
  pendingRefs.value.splice(idx, 1)
}

function clearPendingRefs() {
  pendingRefs.value = []
}

async function handleCopyPrompt(key: string, prompt: string) {
  const text = prompt.trim()
  if (!text) return
  if (copyResetTimer) {
    clearTimeout(copyResetTimer)
    copyResetTimer = null
  }
  const ok = await copyToClipboard(text, t('common.copied'))
  let announcement = ok ? t('common.copied') : t('common.copyFailed')
  if (announcement === lastCopyAnnouncement) {
    announcement += '\u00A0'
  }
  lastCopyAnnouncement = announcement
  copyLiveStatus.value = announcement
  copiedPromptKey.value = ok ? key : null
  copyResetTimer = setTimeout(() => {
    copiedPromptKey.value = null
    copyLiveStatus.value = ''
    copyResetTimer = null
  }, 2000)
}

function isPresetSelected(preset: ImageStudioPreset) {
  return pendingRefs.value.some((r) => r.localKey === preset.local_key)
}

function isPendingRefPreset(item: PendingRefItem) {
  return Boolean(item.localKey && presets.value.some((p) => p.local_key === item.localKey))
}

function togglePresetRef(preset: ImageStudioPreset) {
  const existingIdx = pendingRefs.value.findIndex((r) => r.localKey === preset.local_key)
  if (existingIdx >= 0) {
    pendingRefs.value.splice(existingIdx, 1)
    return
  }
  pendingRefs.value.push({
    label: preset.name,
    previewUrl: preset.url,
    localKey: preset.local_key
  })
}

function upsertPreset(preset: ImageStudioPreset) {
  const idx = presets.value.findIndex((item) => item.id === preset.id)
  if (idx >= 0) {
    presets.value.splice(idx, 1)
  }
  presets.value.unshift(preset)
}

function openPresetDialog() {
  presetDialogRef.value?.showModal()
}

function closePresetDialog() {
  cancelRenamePreset()
  presetDialogRef.value?.close()
}

function isOutsideDialogRect(event: MouseEvent | PointerEvent, dialog: HTMLDialogElement) {
  const rect = dialog.getBoundingClientRect()
  return (
    event.clientX < rect.left ||
    event.clientX > rect.right ||
    event.clientY < rect.top ||
    event.clientY > rect.bottom
  )
}

function handlePresetDialogPointerDown(event: PointerEvent) {
  const dialog = presetDialogRef.value
  if (!dialog || 'closedBy' in HTMLDialogElement.prototype) return
  presetPressedOutside = isOutsideDialogRect(event, dialog)
}

function handlePresetDialogPointerUp(event: PointerEvent) {
  const dialog = presetDialogRef.value
  if (!dialog || 'closedBy' in HTMLDialogElement.prototype) return
  if (presetPressedOutside && isOutsideDialogRect(event, dialog)) {
    closePresetDialog()
  }
  presetPressedOutside = false
}

function readFileAsDataURL(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(reader.error || new Error('failed to read file'))
    reader.readAsDataURL(file)
  })
}

function stripFileExtension(filename: string) {
  return filename.replace(/\.[^/.]+$/, '').trim()
}

async function uploadPresetFiles(files: FileList | File[]) {
  const imageFiles = Array.from(files).filter((file) => file.type.startsWith('image/'))
  if (imageFiles.length === 0 || uploadingPreset.value) return
  uploadingPreset.value = true
  try {
    const customName = presetNameInput.value.trim()
    for (const file of imageFiles) {
      const dataUrl = await readFileAsDataURL(file)
      if (!dataUrl) continue
      const name = (imageFiles.length === 1 && customName) || stripFileExtension(file.name) || file.name
      const created = await imageStudioAPI.createPreset({ name, data_url: dataUrl })
      upsertPreset(created)
    }
    presetNameInput.value = ''
    appStore.showSuccess(t('admin.imageStudio.messages.presetSaved'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  } finally {
    uploadingPreset.value = false
  }
}

function handlePresetFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) {
    void uploadPresetFiles(input.files)
  }
  input.value = ''
}

function handlePresetDrop(event: DragEvent) {
  isPresetDragging.value = false
  if (event.dataTransfer?.files?.length) {
    void uploadPresetFiles(event.dataTransfer.files)
  }
}

async function saveAssetAsPreset(asset: ImageStudioAsset, fallbackName = '') {
  if (!asset.local_key) return
  try {
    const rawName = (fallbackName || asset.label || '').trim().slice(0, 40)
    const created = await imageStudioAPI.createPreset({
      name: rawName,
      local_key: asset.local_key
    })
    upsertPreset(created)
    appStore.showSuccess(t('admin.imageStudio.messages.presetSaved'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  }
}

async function savePendingRefAsPreset(idx: number) {
  const item = pendingRefs.value[idx]
  if (!item) return
  try {
    const created = item.localKey
      ? await imageStudioAPI.createPreset({ name: stripFileExtension(item.label) || item.label, local_key: item.localKey })
      : await imageStudioAPI.createPreset({ name: stripFileExtension(item.label) || item.label, data_url: item.dataUrl })
    upsertPreset(created)
    pendingRefs.value.splice(idx, 1, {
      label: created.name,
      previewUrl: created.url,
      localKey: created.local_key
    })
    appStore.showSuccess(t('admin.imageStudio.messages.presetSaved'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  }
}

function startRenamePreset(preset: ImageStudioPreset) {
  editingPresetId.value = preset.id
  editingPresetName.value = preset.name
}

function cancelRenamePreset() {
  editingPresetId.value = null
  editingPresetName.value = ''
}

async function commitRenamePreset(preset: ImageStudioPreset) {
  const name = editingPresetName.value.trim()
  if (!name) return
  try {
    const updated = await imageStudioAPI.updatePreset(preset.id, name)
    const idx = presets.value.findIndex((item) => item.id === preset.id)
    if (idx >= 0) {
      presets.value.splice(idx, 1, updated)
    }
    pendingRefs.value.forEach((refItem) => {
      if (refItem.localKey === updated.local_key) {
        refItem.label = updated.name
      }
    })
    cancelRenamePreset()
    appStore.showSuccess(t('admin.imageStudio.messages.presetRenamed'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  }
}

async function handleDeletePreset(preset: ImageStudioPreset) {
  if (!window.confirm(t('admin.imageStudio.presets.confirmDelete', { name: preset.name }))) return
  try {
    await imageStudioAPI.deletePreset(preset.id)
    presets.value = presets.value.filter((item) => item.id !== preset.id)
    pendingRefs.value = pendingRefs.value.filter((refItem) => refItem.localKey !== preset.local_key)
    if (editingPresetId.value === preset.id) {
      cancelRenamePreset()
    }
    appStore.showSuccess(t('admin.imageStudio.messages.presetDeleted'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  }
}

function ingestImageFiles(files: FileList | File[]) {
  Array.from(files).forEach((file) => {
    if (!file.type.startsWith('image/')) return
    const reader = new FileReader()
    reader.onload = () => {
      const dataUrl = String(reader.result || '')
      if (!dataUrl) return
      pendingRefs.value.push({
        label: file.name || 'Image',
        previewUrl: dataUrl,
        dataUrl
      })
    }
    reader.readAsDataURL(file)
  })
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files?.length) {
    ingestImageFiles(input.files)
  }
  input.value = ''
}

function handleDropFiles(event: DragEvent) {
  isDraggingOver.value = false
  if (event.dataTransfer?.files?.length) {
    ingestImageFiles(event.dataTransfer.files)
  }
}

function handlePaste(event: ClipboardEvent) {
  const items = event.clipboardData?.items
  if (!items) return
  const files: File[] = []
  for (const item of items) {
    if (item.type.startsWith('image/')) {
      const f = item.getAsFile()
      if (f) files.push(f)
    }
  }
  if (files.length > 0) {
    ingestImageFiles(files)
  }
}

function handleCompositionEnd(event: CompositionEvent) {
  lastCompositionEndAt = event.timeStamp
}

function handlePromptKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    if (event.isComposing || event.keyCode === 229) {
      return
    }
    if (lastCompositionEndAt !== null && Math.abs(event.timeStamp - lastCompositionEndAt) < 50) {
      return
    }
    composerFormRef.value?.requestSubmit()
  }
}

function formatModelDisplay(model: string, upstreamModel?: string) {
  return upstreamModel && upstreamModel !== model ? `${model} → ${upstreamModel}` : model
}

function openLightboxFromTurn(turn: ImageStudioTurn, asset: ImageStudioAsset) {
  lightboxData.value = {
    sessionId: turn.session_id,
    asset,
    prompt: turn.prompt,
    model: formatModelDisplay(turn.model, turn.upstream_model),
    routeLabel: turn.group_name
      ? `${turn.group_name}${turn.account_name ? ` / ${turn.account_name}` : ''}`
      : turn.account_name || '',
    spec: `${turn.aspect_ratio} · ${turn.image_size}`,
    latencyMs: turn.latency_ms
  }
  lightboxDialogRef.value?.showModal?.()
}

function openLightboxFromGallery(item: ImageStudioGalleryItem) {
  lightboxData.value = {
    sessionId: item.session_id,
    asset: item.asset,
    prompt: item.prompt,
    model: formatModelDisplay(item.model, item.upstream_model),
    routeLabel: item.group_name
      ? `${item.group_name}${item.account_name ? ` / ${item.account_name}` : ''}`
      : item.account_name || '',
    spec: `${item.aspect_ratio} · ${item.image_size}`,
    latencyMs: item.latency_ms
  }
  lightboxDialogRef.value?.showModal?.()
}

function closeLightbox() {
  lightboxDialogRef.value?.close?.()
}

function handleLightboxBackdropClick(event: MouseEvent) {
  const dialog = lightboxDialogRef.value
  if (!dialog || 'closedBy' in HTMLDialogElement.prototype) return
  if (event.target !== dialog) return
  const rect = dialog.getBoundingClientRect()
  const inside =
    rect.top <= event.clientY &&
    event.clientY <= rect.top + rect.height &&
    rect.left <= event.clientX &&
    event.clientX <= rect.left + rect.width
  if (!inside) {
    dialog.close()
  }
}

async function editFromLightbox() {
  const data = lightboxData.value
  if (!data) return
  closeLightbox()
  if (activeSession.value?.id !== data.sessionId) {
    await selectSession(data.sessionId)
  }
  addAssetToPendingRefs(data.asset)
}

async function jumpToEditFromGallery(item: ImageStudioGalleryItem) {
  await selectSession(item.session_id)
  addAssetToPendingRefs(item.asset)
}

function thumbUrlFor(url: string, size: 'sm' | 'md' = 'md') {
  if (!url || !url.includes('/api/v1/image-studio-assets')) return url
  return url.includes('?') ? `${url}&thumb=${size}` : `${url}?thumb=${size}`
}

function downloadUrlFor(url: string) {
  if (!url) return ''
  return url.includes('?') ? `${url}&download=1` : `${url}?download=1`
}

function formatSeconds(ms: number) {
  if (!ms || ms < 0) return '0.0s'
  const totalSeconds = ms / 1000
  if (totalSeconds >= 60) {
    const mins = Math.floor(totalSeconds / 60)
    const secs = Math.floor(totalSeconds % 60)
    return `${mins}m ${String(secs).padStart(2, '0')}s`
  }
  return `${totalSeconds.toFixed(1)}s`
}

function formatRunningElapsed(turn: ImageStudioTurn) {
  const localStart = localTurnStartedAt.get(turn.id)
  const parsed = localStart ?? Date.parse(turn.created_at)
  if (!Number.isFinite(parsed)) return '0.0s'
  return formatSeconds(Math.max(0, clockNow.value - parsed))
}

async function scrollStageToBottom() {
  await nextTick()
  if (stageScrollRef.value) {
    stageScrollRef.value.scrollTop = stageScrollRef.value.scrollHeight
  }
}

onMounted(() => {
  isUnmounted = false
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    desktopMediaQuery = window.matchMedia('(min-width: 1024px)')
    isDesktopLayout.value = desktopMediaQuery.matches
    desktopMediaQuery.addEventListener?.('change', handleDesktopMediaChange)
  }
  document.addEventListener('keydown', handleGlobalKeydown)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  void loadInitialData()
})

onUnmounted(() => {
  isUnmounted = true
  desktopMediaQuery?.removeEventListener?.('change', handleDesktopMediaChange)
  document.removeEventListener('keydown', handleGlobalKeydown)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  if (pollTimer) clearTimeout(pollTimer)
  if (elapsedTimer) clearInterval(elapsedTimer)
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  if (copyResetTimer) clearTimeout(copyResetTimer)
})
</script>

<style scoped>
.studio-prompt-textarea {
  field-sizing: content;
  height: auto;
  width: 100%;
  min-block-size: 2.5lh;
  max-block-size: 8lh;
}

.studio-composer-bar {
  padding-bottom: max(0.75rem, env(safe-area-inset-bottom, 0px));
}

.studio-drawer-sheet {
  overscroll-behavior: contain;
}

.studio-touch-target {
  min-block-size: 24px;
  min-inline-size: 24px;
}

@media (pointer: coarse) {
  .studio-touch-target {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
}

@media (hover: none), (pointer: coarse) {
  .studio-image-actions {
    position: static;
    opacity: 1;
    border-radius: 0;
    background: rgb(17 24 39 / 0.92);
  }

  .studio-preset-badge {
    opacity: 1;
  }
}

dialog:modal {
  overscroll-behavior: contain;
}

dialog::backdrop {
  overflow: hidden;
  overscroll-behavior: contain;
}
</style>
