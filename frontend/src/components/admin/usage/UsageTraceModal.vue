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

      <!-- Media Assets (Reference & Generated Images) -->
      <div v-if="detail.media_assets?.length" class="space-y-2.5">
        <div class="text-xs font-semibold text-gray-700 dark:text-gray-200">
          {{ t('admin.usage.traceModal.mediaTitle') }} ({{ detail.media_assets.length }})
        </div>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          <a
            v-for="(asset, idx) in detail.media_assets"
            :key="`${asset.role}-${asset.local_key || asset.url || idx}`"
            :href="asset.url || undefined"
            target="_blank"
            rel="noopener noreferrer"
            class="group flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white transition-colors hover:border-primary-400 dark:border-dark-700 dark:bg-dark-900"
          >
            <div class="relative aspect-square overflow-hidden bg-gray-100 dark:bg-dark-800">
              <img
                v-if="asset.url"
                :src="thumbUrlFor(asset.url)"
                :alt="asset.label || asset.role"
                loading="lazy"
                decoding="async"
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
            </div>
            <div class="flex items-center justify-between gap-1 px-2 py-1.5 text-[11px] text-gray-500 dark:text-gray-400">
              <span class="truncate">{{ asset.label || asset.mime_type }}</span>
              <span v-if="asset.size_bytes" class="shrink-0 font-mono text-[10px]">{{ formatBytes(asset.size_bytes) }}</span>
            </div>
          </a>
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
import { adminUsageAPI, type UsageTraceDetail } from '@/api/admin/usage'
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
