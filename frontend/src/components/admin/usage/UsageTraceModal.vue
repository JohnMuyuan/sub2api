<template>
  <BaseDialog
    :show="show"
    :title="t('admin.usage.traceModal.title')"
    width="full"
    :close-on-click-outside="true"
    @close="$emit('close')"
  >
    <div v-if="loading" class="flex items-center justify-center py-16">
      <div class="flex flex-col items-center gap-3">
        <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
        <div class="text-sm font-medium text-gray-500 dark:text-gray-400">
          {{ t('admin.usage.traceModal.loading') }}
        </div>
      </div>
    </div>

    <div v-else-if="errorMessage" class="flex flex-col items-center gap-3 p-6 text-center text-sm text-red-600 dark:text-red-400">
      <div>{{ errorMessage }}</div>
      <button
        v-if="props.usageId && props.usageId > 0"
        type="button"
        class="btn btn-secondary btn-sm"
        @click="loadTrace(props.usageId)"
      >
        {{ t('admin.usage.traceModal.retry') }}
      </button>
    </div>

    <div v-else-if="detail" class="space-y-5">
      <!-- Top Action Bar -->
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
          <span class="font-mono font-medium text-gray-900 dark:text-white">
            #{{ detail.summary.id }}
          </span>
          <span v-if="detail.summary.request_id" class="break-all font-mono">
            {{ detail.summary.request_id }}
          </span>
          <button
            v-if="detail.summary.upstream_request_id"
            type="button"
            class="inline-flex items-center gap-1 rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-700 transition-colors hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
            :title="t('admin.usage.traceModal.upstreamRequestId')"
            @click="copyTextValue('upstreamId', detail.summary.upstream_request_id)"
          >
            <span class="max-w-[200px] truncate">{{ detail.summary.upstream_request_id }}</span>
            <Icon :name="copiedKey === 'upstreamId' ? 'check' : 'copy'" size="xs" />
          </button>
          <span>·</span>
          <span>{{ formatDateTime(detail.summary.created_at) }}</span>
        </div>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          @click="copyFullBundle"
        >
          <Icon :name="copiedKey === 'bundle' ? 'check' : 'copy'" size="xs" />
          <span>{{ copiedKey === 'bundle' ? t('common.copied') : t('admin.usage.traceModal.copyBundle') }}</span>
        </button>
      </div>

      <!-- Summary Grid -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-xl bg-gray-50 p-3.5 dark:bg-dark-900">
          <div class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
            {{ t('admin.usage.traceModal.model') }}
          </div>
          <div class="mt-1 break-all font-mono text-xs font-medium text-gray-900 dark:text-white">
            <span>{{ detail.summary.requested_model || detail.summary.model || '—' }}</span>
            <template v-if="detail.summary.upstream_model && detail.summary.upstream_model !== (detail.summary.requested_model || detail.summary.model)">
              <span class="mx-1 text-gray-500 dark:text-gray-400">→</span>
              <span class="text-primary-600 dark:text-primary-400">{{ detail.summary.upstream_model }}</span>
            </template>
          </div>
        </div>

        <div class="rounded-xl bg-gray-50 p-3.5 dark:bg-dark-900">
          <div class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
            {{ t('admin.usage.traceModal.statusAndLatency') }}
          </div>
          <div class="mt-1 flex flex-wrap items-center gap-2 font-mono text-xs font-medium text-gray-900 dark:text-white">
            <span
              v-if="detail.summary.upstream_status"
              class="rounded px-1.5 py-0.5 text-[11px]"
              :class="detail.summary.upstream_status >= 400
                ? 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                : 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'"
            >
              HTTP {{ detail.summary.upstream_status }}
            </span>
            <span>{{ detail.summary.duration_ms ? `${(detail.summary.duration_ms / 1000).toFixed(2)}s` : '—' }}</span>
            <span v-if="detail.summary.image_count > 0" class="text-primary-600 dark:text-primary-400">
              {{ t('admin.usage.traceModal.imageCount', { count: detail.summary.image_count }) }}{{ detail.summary.image_size ? ` (${detail.summary.image_size})` : '' }}
            </span>
            <span v-if="videoSummaryLabel" class="text-purple-600 dark:text-purple-400">
              {{ videoSummaryLabel }}
            </span>
          </div>
        </div>

        <div class="rounded-xl bg-gray-50 p-3.5 dark:bg-dark-900">
          <div class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
            {{ t('admin.usage.traceModal.endpoint') }}
          </div>
          <div class="mt-1 break-all font-mono text-xs font-medium text-gray-900 dark:text-white">
            {{ detail.summary.http_method ? `${detail.summary.http_method} ` : '' }}{{ detail.summary.inbound_endpoint || '—' }}
          </div>
        </div>

        <div class="rounded-xl bg-gray-50 p-3.5 dark:bg-dark-900">
          <div class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
            {{ t('admin.usage.traceModal.upstreamUrl') }}
          </div>
          <div class="mt-1 break-all font-mono text-xs font-medium text-gray-900 dark:text-white">
            {{ detail.summary.upstream_url || detail.summary.upstream_endpoint || '—' }}
          </div>
        </div>
      </div>

      <!-- Missing Trace Hint -->
      <div
        v-if="!detail.has_trace"
        class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800 dark:border-amber-800/50 dark:bg-amber-900/20 dark:text-amber-200"
      >
        {{ t('admin.usage.traceModal.noTraceHint') }}
      </div>

      <!-- Prompt & Response Text -->
      <div v-if="detail.prompt || detail.response_text" class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div v-if="detail.prompt" class="rounded-xl border border-gray-200 bg-white p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
          <div class="mb-2 flex items-center justify-between gap-2">
            <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
              {{ t('admin.usage.traceModal.promptTitle') }}
            </span>
            <button
              type="button"
              class="inline-flex min-h-6 min-w-6 items-center gap-1 rounded px-1.5 py-0.5 text-[11px] text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-800 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-100"
              @click="copyTextValue('prompt', detail.prompt)"
            >
              <Icon :name="copiedKey === 'prompt' ? 'check' : 'copy'" size="xs" />
              <span>{{ copiedKey === 'prompt' ? t('common.copied') : t('admin.usage.traceModal.copyText') }}</span>
            </button>
          </div>
          <pre class="max-h-48 overflow-auto overscroll-contain whitespace-pre-wrap break-words font-sans text-xs leading-relaxed text-gray-800 dark:text-gray-200">{{ detail.prompt }}</pre>
        </div>

        <div v-if="detail.response_text" class="rounded-xl border border-gray-200 bg-white p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
          <div class="mb-2 flex items-center justify-between gap-2">
            <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
              {{ t('admin.usage.traceModal.responseTextTitle') }}
            </span>
            <button
              type="button"
              class="inline-flex min-h-6 min-w-6 items-center gap-1 rounded px-1.5 py-0.5 text-[11px] text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-800 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-100"
              @click="copyTextValue('response', detail.response_text)"
            >
              <Icon :name="copiedKey === 'response' ? 'check' : 'copy'" size="xs" />
              <span>{{ copiedKey === 'response' ? t('common.copied') : t('admin.usage.traceModal.copyText') }}</span>
            </button>
          </div>
          <pre class="max-h-48 overflow-auto overscroll-contain whitespace-pre-wrap break-words font-sans text-xs leading-relaxed text-gray-800 dark:text-gray-200">{{ detail.response_text }}</pre>
        </div>
      </div>

      <!-- Media Assets (Reference & Generated Images / Videos) -->
      <div v-if="detail.media_assets?.length" class="space-y-3">
        <div class="text-xs font-semibold text-gray-700 dark:text-gray-200">
          {{ t('admin.usage.traceModal.mediaTitle') }} ({{ detail.media_assets.length }})
        </div>

        <!-- Video Assets -->
        <div v-if="videoAssets.length" class="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <div
            v-for="{ asset, idx } in videoAssets"
            :key="`video-${asset.role}-${asset.local_key || asset.remote_url || asset.url || idx}`"
            class="flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900"
          >
            <div class="flex items-center justify-between gap-2 border-b border-gray-100 px-3 py-2 text-[11px] dark:border-dark-800">
              <div class="flex min-w-0 items-center gap-2">
                <span
                  class="shrink-0 rounded-md px-1.5 py-0.5 text-[10px] font-semibold"
                  :class="asset.role === 'reference'
                    ? 'bg-amber-600/90 text-white'
                    : 'bg-purple-600/90 text-white'"
                >
                  {{ asset.role === 'reference' ? t('admin.usage.traceModal.roleReference') : t('admin.usage.traceModal.roleVideoOutput') }}
                </span>
                <span class="truncate font-medium text-gray-700 dark:text-gray-200">
                  {{ asset.label || asset.mime_type || 'video/mp4' }}
                </span>
              </div>
              <span v-if="asset.size_bytes" class="shrink-0 font-mono text-[10px] text-gray-500 dark:text-gray-400">
                {{ formatBytes(asset.size_bytes) }}
              </span>
            </div>

            <div class="relative flex aspect-video items-center justify-center bg-black">
              <video
                v-if="activeVideoSrc(asset, idx) && !videoFailedIndices[idx]"
                :key="`${idx}-${videoRetrySeed[idx] || 0}-${activeVideoSrc(asset, idx)}`"
                :src="activeVideoSrc(asset, idx)"
                controls
                playsinline
                loading="lazy"
                preload="metadata"
                width="640"
                height="360"
                referrerpolicy="no-referrer"
                class="h-full max-h-[420px] w-full object-contain"
                @error="handleVideoError(asset, idx)"
                @loadeddata="handleVideoLoaded(idx)"
              />
              <div
                v-else
                class="flex flex-col items-center justify-center gap-2.5 px-4 py-6 text-center text-xs text-gray-300"
              >
                <p class="max-w-sm leading-relaxed">{{ t('admin.usage.traceModal.videoLoadFailed') }}</p>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg bg-white/10 px-2.5 py-1 text-xs font-medium text-white transition-colors hover:bg-white/20"
                  @click="retryVideo(idx)"
                >
                  <Icon name="refresh" size="xs" />
                  <span>{{ t('admin.usage.traceModal.retryVideo') }}</span>
                </button>
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 bg-gray-50/70 px-3 py-2 text-[11px] dark:border-dark-800 dark:bg-dark-900/80">
              <div class="flex flex-wrap items-center gap-1.5">
                <a
                  v-if="downloadUrlFor(asset)"
                  :href="downloadUrlFor(asset)"
                  :download="downloadFilenameFor(asset, idx)"
                  class="inline-flex items-center gap-1 rounded-md bg-primary-600 px-2.5 py-1 font-medium text-white transition-colors hover:bg-primary-700"
                >
                  <Icon name="download" size="xs" />
                  <span>{{ t('admin.usage.traceModal.downloadMedia') }}</span>
                </a>
                <button
                  v-if="copyUrlFor(asset)"
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-gray-200 bg-white px-2 py-1 font-medium text-gray-700 transition-colors hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
                  @click="copyTextValue(`media-${idx}`, copyUrlFor(asset))"
                >
                  <Icon :name="copiedKey === `media-${idx}` ? 'check' : 'copy'" size="xs" />
                  <span>{{ copiedKey === `media-${idx}` ? t('common.copied') : t('admin.usage.traceModal.copyMediaUrl') }}</span>
                </button>
                <a
                  v-if="asset.url"
                  :href="asset.url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1 rounded-md border border-gray-200 bg-white px-2 py-1 font-medium text-gray-700 transition-colors hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
                >
                  <Icon name="externalLink" size="xs" />
                  <span>{{ t('admin.usage.traceModal.openInNewTab') }}</span>
                </a>
              </div>
            </div>
          </div>
        </div>

        <!-- Image Assets -->
        <div v-if="imageAssets.length" class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          <div
            v-for="{ asset, idx } in imageAssets"
            :key="`img-${asset.role}-${asset.local_key || asset.remote_url || asset.url || idx}`"
            class="group flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white transition-colors hover:border-primary-400 dark:border-dark-700 dark:bg-dark-900"
          >
            <a
              :href="asset.url || undefined"
              target="_blank"
              rel="noopener noreferrer"
              class="relative aspect-square block overflow-hidden bg-gray-100 dark:bg-dark-800"
            >
              <img
                v-if="asset.url"
                :src="thumbUrlFor(asset.url)"
                :alt="asset.label || asset.role"
                loading="lazy"
                decoding="async"
                referrerpolicy="no-referrer"
                class="h-full w-full object-cover transition-transform duration-150 group-hover:scale-[1.02]"
              />
              <span
                class="absolute left-1.5 top-1.5 rounded-md px-1.5 py-0.5 text-[10px] font-semibold shadow-sm"
                :class="asset.role === 'reference'
                  ? 'bg-amber-600/90 text-white'
                  : 'bg-primary-600/90 text-white'"
              >
                {{ asset.role === 'reference' ? t('admin.usage.traceModal.roleReference') : t('admin.usage.traceModal.roleOutput') }}
              </span>
            </a>
            <div class="flex items-center justify-between gap-1 px-2 py-1.5 text-[11px] text-gray-500 dark:text-gray-400">
              <span class="truncate">{{ asset.label || asset.mime_type }}</span>
              <div class="flex shrink-0 items-center gap-1">
                <span v-if="asset.size_bytes" class="font-mono text-[10px]">{{ formatBytes(asset.size_bytes) }}</span>
                <a
                  v-if="downloadUrlFor(asset)"
                  :href="downloadUrlFor(asset)"
                  :download="downloadFilenameFor(asset, idx)"
                  :title="t('admin.usage.traceModal.downloadMedia')"
                  :aria-label="t('admin.usage.traceModal.downloadMedia')"
                  class="inline-flex rounded p-0.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-white"
                >
                  <Icon name="download" size="xs" />
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- JSON Inspector Tabs -->
      <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-900/80">
          <div class="flex flex-wrap items-center gap-1">
            <button
              v-for="tab in jsonTabs"
              :key="tab.key"
              type="button"
              class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition-colors"
              :class="activeJsonTab === tab.key
                ? 'bg-primary-600 text-white'
                : 'text-gray-600 hover:bg-gray-200/70 dark:text-gray-300 dark:hover:bg-dark-700'"
              @click="selectJsonTab(tab.key)"
            >
              <span>{{ tab.label }}</span>
              <span
                v-if="tab.hasData"
                class="h-1.5 w-1.5 rounded-full"
                :class="activeJsonTab === tab.key ? 'bg-white/90' : 'bg-emerald-500'"
                aria-hidden="true"
              ></span>
            </button>
          </div>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="btn btn-sm px-2 py-1 text-xs"
              :class="wrapJson ? 'border border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/30 dark:text-primary-300' : 'btn-secondary'"
              :aria-pressed="wrapJson"
              @click="wrapJson = !wrapJson"
            >
              {{ t('admin.usage.traceModal.wrapLines') }}
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs"
              @click="copyActiveJson"
            >
              <Icon :name="copiedKey === 'tab' ? 'check' : 'copy'" size="xs" />
              <span>{{ copiedKey === 'tab' ? t('common.copied') : t('admin.usage.traceModal.copyTab') }}</span>
            </button>
          </div>
        </div>
        <div
          v-if="isActiveJsonTruncated"
          class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-800 bg-gray-900 px-4 py-2 text-[11px] text-amber-300"
        >
          <span>{{ t('admin.usage.traceModal.jsonTruncatedHint', { limit: JSON_PREVIEW_CHAR_LIMIT.toLocaleString() }) }}</span>
          <button
            type="button"
            class="rounded bg-amber-500/20 px-2 py-0.5 font-medium text-amber-200 transition-colors hover:bg-amber-500/30"
            @click="showFullJson = true"
          >
            {{ t('admin.usage.traceModal.showFullJson', { size: formatBytes(activeJsonText.length) }) }}
          </button>
        </div>
        <pre
          class="max-h-[420px] overflow-auto overscroll-contain bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"
          :class="wrapJson ? 'whitespace-pre-wrap break-all' : 'whitespace-pre'"
        >{{ displayedJsonText }}</pre>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { adminUsageAPI, type UsageTraceDetail, type UsageTraceMediaAsset } from '@/api/admin/usage'
import { formatDateTime } from '@/utils/format'

const JSON_PREVIEW_CHAR_LIMIT = 100_000

const props = defineProps<{
  show: boolean
  usageId: number | null
}>()

defineEmits<{
  close: []
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

type JsonTabKey = 'inbound' | 'upstreamReq' | 'upstreamResp' | 'all'

const loading = ref(false)
const errorMessage = ref('')
const detail = shallowRef<UsageTraceDetail | null>(null)
const activeJsonTab = ref<JsonTabKey>('inbound')
const wrapJson = ref(false)
const showFullJson = ref(false)
const copiedKey = ref<string | null>(null)
const videoUseProxy = ref<Record<number, boolean>>({})
const videoFailedIndices = ref<Record<number, boolean>>({})
const videoRetrySeed = ref<Record<number, number>>({})
let copiedTimer: ReturnType<typeof setTimeout> | null = null
let activeAbortController: AbortController | null = null
let loadSeq = 0
const formattedJsonCache = new Map<JsonTabKey, string>()

function hasNonEmptyPayload(value: unknown): boolean {
  if (value == null) return false
  if (Array.isArray(value)) return value.length > 0
  if (typeof value === 'object') return Object.keys(value as Record<string, unknown>).length > 0
  if (typeof value === 'string') return value.trim().length > 0
  return true
}

const jsonTabs = computed<Array<{ key: JsonTabKey; label: string; hasData: boolean }>>(() => [
  { key: 'inbound', label: t('admin.usage.traceModal.tabs.inbound'), hasData: hasNonEmptyPayload(detail.value?.inbound_payload) },
  { key: 'upstreamReq', label: t('admin.usage.traceModal.tabs.upstreamReq'), hasData: hasNonEmptyPayload(detail.value?.upstream_request) },
  { key: 'upstreamResp', label: t('admin.usage.traceModal.tabs.upstreamResp'), hasData: hasNonEmptyPayload(detail.value?.upstream_response) },
  { key: 'all', label: t('admin.usage.traceModal.tabs.all'), hasData: Boolean(detail.value) }
])

function buildFullBundleObject(d: UsageTraceDetail) {
  return {
    summary: d.summary,
    prompt: d.prompt || undefined,
    response_text: d.response_text || undefined,
    inbound_payload: d.inbound_payload,
    upstream_request: d.upstream_request,
    upstream_response: d.upstream_response,
    media_assets: d.media_assets
  }
}

function getFormattedJson(tab: JsonTabKey): string {
  const current = detail.value
  if (!current) return '{}'
  const cached = formattedJsonCache.get(tab)
  if (cached !== undefined) return cached
  let target: unknown
  switch (tab) {
    case 'inbound':
      target = current.inbound_payload ?? {}
      break
    case 'upstreamReq':
      target = current.upstream_request ?? {}
      break
    case 'upstreamResp':
      target = current.upstream_response ?? {}
      break
    default:
      target = buildFullBundleObject(current)
  }
  let text: string
  try {
    text = JSON.stringify(target, null, 2) ?? '{}'
  } catch {
    text = String(target)
  }
  formattedJsonCache.set(tab, text)
  return text
}

const activeJsonText = computed(() => {
  if (!detail.value) return '{}'
  return getFormattedJson(activeJsonTab.value)
})

const isActiveJsonTruncated = computed(
  () => !showFullJson.value && activeJsonText.value.length > JSON_PREVIEW_CHAR_LIMIT
)

const displayedJsonText = computed(() =>
  isActiveJsonTruncated.value
    ? `${activeJsonText.value.slice(0, JSON_PREVIEW_CHAR_LIMIT)}\n...`
    : activeJsonText.value
)

function selectJsonTab(tab: JsonTabKey) {
  activeJsonTab.value = tab
  showFullJson.value = false
}

function markCopied(key: string) {
  copiedKey.value = key
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copiedKey.value = null
    copiedTimer = null
  }, 1800)
}

async function copyTextValue(key: string, text: string) {
  const ok = await copyToClipboard(text, t('common.copied'))
  if (ok) markCopied(key)
}

async function copyActiveJson() {
  await copyTextValue('tab', activeJsonText.value)
}

async function copyFullBundle() {
  await copyTextValue('bundle', getFormattedJson('all'))
}

function isVideoAsset(asset: UsageTraceMediaAsset): boolean {
  const mime = (asset.mime_type || '').toLowerCase().trim()
  if (mime.startsWith('video/')) return true
  const candidate = (asset.remote_url || asset.url || '').split(/[?#]/)[0].toLowerCase()
  return /\.(mp4|webm|mov|m4v|ogv)$/.test(candidate)
}

const indexedMediaAssets = computed(() =>
  (detail.value?.media_assets ?? []).map((asset, idx) => ({ asset, idx }))
)

const videoAssets = computed(() => indexedMediaAssets.value.filter(({ asset }) => isVideoAsset(asset)))
const imageAssets = computed(() => indexedMediaAssets.value.filter(({ asset }) => !isVideoAsset(asset)))

const videoSummaryLabel = computed(() => {
  const s = detail.value?.summary
  if (!s) return ''
  const count = s.video_count && s.video_count > 0 ? s.video_count : videoAssets.value.length
  if (count <= 0) return ''
  const metaParts: string[] = []
  if (s.video_resolution) metaParts.push(s.video_resolution)
  if (s.video_duration_seconds && s.video_duration_seconds > 0) metaParts.push(`${s.video_duration_seconds}s`)
  const base = t('admin.usage.traceModal.videoCount', { count })
  return metaParts.length > 0 ? `${base} (${metaParts.join(' · ')})` : base
})

function preferProxyForMixedContent(rawUrl?: string): boolean {
  if (!rawUrl || typeof window === 'undefined') return false
  return window.location.protocol === 'https:' && rawUrl.toLowerCase().startsWith('http://')
}

function activeVideoSrc(asset: UsageTraceMediaAsset, idx: number): string {
  if ((videoUseProxy.value[idx] || preferProxyForMixedContent(asset.url)) && asset.proxy_url) {
    return asset.proxy_url
  }
  return asset.url || asset.proxy_url || ''
}

function handleVideoError(asset: UsageTraceMediaAsset, idx: number) {
  const current = activeVideoSrc(asset, idx)
  if (!videoUseProxy.value[idx] && asset.proxy_url && current !== asset.proxy_url) {
    videoUseProxy.value = { ...videoUseProxy.value, [idx]: true }
    return
  }
  videoFailedIndices.value = { ...videoFailedIndices.value, [idx]: true }
}

function handleVideoLoaded(idx: number) {
  if (videoFailedIndices.value[idx]) {
    const next = { ...videoFailedIndices.value }
    delete next[idx]
    videoFailedIndices.value = next
  }
}

function retryVideo(idx: number) {
  const nextFailed = { ...videoFailedIndices.value }
  delete nextFailed[idx]
  videoFailedIndices.value = nextFailed
  const nextProxy = { ...videoUseProxy.value }
  delete nextProxy[idx]
  videoUseProxy.value = nextProxy
  videoRetrySeed.value = { ...videoRetrySeed.value, [idx]: (videoRetrySeed.value[idx] || 0) + 1 }
}

function downloadUrlFor(asset: UsageTraceMediaAsset): string {
  if (asset.download_url) return asset.download_url
  if (asset.url && asset.url.startsWith('/api/v1/image-studio-assets')) {
    return asset.url.includes('?') ? `${asset.url}&download=1` : `${asset.url}?download=1`
  }
  return asset.url || ''
}

function copyUrlFor(asset: UsageTraceMediaAsset): string {
  return asset.remote_url || asset.url || ''
}

function downloadFilenameFor(asset: UsageTraceMediaAsset, idx: number): string {
  const label = (asset.label || '').trim()
  if (label && !label.startsWith('#') && !/[\\/\r\n"]/.test(label)) {
    return label
  }
  const idPart = detail.value?.summary.id || 'trace'
  if (isVideoAsset(asset)) {
    const mime = (asset.mime_type || '').toLowerCase()
    const ext = mime === 'video/webm' ? '.webm' : mime === 'video/quicktime' ? '.mov' : '.mp4'
    return `video-${idPart}-${idx + 1}${ext}`
  }
  const mime = (asset.mime_type || '').toLowerCase()
  const ext = mime === 'image/jpeg' ? '.jpg' : mime === 'image/webp' ? '.webp' : mime === 'image/gif' ? '.gif' : '.png'
  return `image-${idPart}-${idx + 1}${ext}`
}

function thumbUrlFor(url: string) {
  if (!url || !url.startsWith('/api/v1/image-studio-assets')) return url
  return url.includes('?') ? `${url}&thumb=md` : `${url}?thumb=md`
}

function formatBytes(n: number) {
  if (n >= 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(2)} MB`
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${n} B`
}

function resetState() {
  loadSeq++
  activeAbortController?.abort()
  activeAbortController = null
  loading.value = false
  errorMessage.value = ''
  detail.value = null
  showFullJson.value = false
  copiedKey.value = null
  videoUseProxy.value = {}
  videoFailedIndices.value = {}
  videoRetrySeed.value = {}
  formattedJsonCache.clear()
}

function isCanceledError(err: any): boolean {
  return err?.name === 'AbortError' || err?.name === 'CanceledError' || err?.code === 'ERR_CANCELED'
}

async function loadTrace(id: number) {
  const seq = ++loadSeq
  activeAbortController?.abort()
  const controller = new AbortController()
  activeAbortController = controller
  loading.value = true
  errorMessage.value = ''
  detail.value = null
  activeJsonTab.value = 'inbound'
  showFullJson.value = false
  videoUseProxy.value = {}
  videoFailedIndices.value = {}
  videoRetrySeed.value = {}
  formattedJsonCache.clear()
  try {
    const res = await adminUsageAPI.getTrace(id, { signal: controller.signal })
    if (seq !== loadSeq || controller.signal.aborted) return
    detail.value = res
  } catch (err: any) {
    if (seq !== loadSeq || controller.signal.aborted || isCanceledError(err)) return
    errorMessage.value = err?.response?.data?.message || err?.message || t('admin.usage.traceModal.loadFailed')
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

watch(
  () => [props.show, props.usageId] as const,
  ([show, id]) => {
    if (show && id && id > 0) {
      void loadTrace(id)
    } else if (!show) {
      resetState()
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  activeAbortController?.abort()
  activeAbortController = null
  if (copiedTimer) {
    clearTimeout(copiedTimer)
    copiedTimer = null
  }
  formattedJsonCache.clear()
})
</script>
