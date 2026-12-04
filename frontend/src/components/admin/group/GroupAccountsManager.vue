<template>
  <section
    class="rounded-lg border border-gray-200 bg-gray-50/40 p-4 dark:border-dark-600 dark:bg-dark-800/30"
    data-testid="group-accounts-manager"
  >
    <!-- Header -->
    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <h4 class="text-sm font-medium text-gray-900 dark:text-gray-100">
          {{ t('admin.groups.accountManager.title') }}
        </h4>
        <span
          v-if="isLive"
          class="inline-flex items-center rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
          data-testid="group-accounts-bound-count"
        >
          {{ t('admin.groups.accountManager.boundCount', { count: boundTotal }) }}
        </span>
        <span
          v-if="isLive"
          class="rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300"
        >
          {{ t('admin.groups.accountManager.liveBadge') }}
        </span>
      </div>
      <button
        v-if="isLive"
        type="button"
        class="inline-flex items-center gap-1 rounded px-2 py-1 text-xs text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-200"
        :disabled="loadingBound || loadingCandidates"
        @click="refreshAll"
      >
        <Icon name="refresh" size="xs" :class="loadingBound || loadingCandidates ? 'animate-spin' : ''" />
        {{ t('common.refresh') }}
      </button>
    </div>

    <p v-if="!isLive" class="mb-3 text-xs text-gray-500 dark:text-gray-400">
      {{ t('admin.groups.accountManager.stagedHint') }}
    </p>

    <p
      v-if="requireOAuthOnly"
      class="mb-3 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
    >
      {{ t('admin.groups.accountManager.oauthOnlyNotice') }}
    </p>

    <!-- Staged Mode Selected Chips (for Create Group Modal) -->
    <div v-if="!isLive && stagedAccounts.length > 0" class="mb-3 flex flex-wrap gap-1.5" data-testid="staged-account-chips">
      <span
        v-for="acc in stagedAccounts"
        :key="acc.id"
        class="inline-flex items-center gap-1 rounded-full bg-primary-100 px-2.5 py-1 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
      >
        <span>{{ acc.name }}</span>
        <span class="font-mono text-[11px] opacity-70">#{{ acc.id }}</span>
        <button
          type="button"
          class="ml-0.5 rounded-full hover:text-red-600 dark:hover:text-red-400"
          :aria-label="`${t('common.delete')} ${acc.name}`"
          @click="removeStagedAccount(acc.id)"
        >
          <Icon name="x" size="xs" />
        </button>
      </span>
    </div>

    <!-- Quick Add Accounts Panel -->
    <div class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-600 dark:bg-dark-800">
      <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
        <label :for="candidateSearchId" class="text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.groups.accountManager.addTitle') }}
        </label>
        <label
          v-if="platform !== 'composite' && !requireOAuthOnly"
          class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400"
        >
          <input
            v-model="includeGateway"
            type="checkbox"
            class="h-3.5 w-3.5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            @change="handleCandidateFilterChange"
          />
          <span>{{ t('admin.groups.accountManager.includeGateway') }}</span>
        </label>
      </div>

      <div class="relative mb-2">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-400"
        />
        <input
          :id="candidateSearchId"
          v-model="candidateSearch"
          type="search"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
          data-testid="group-accounts-candidate-search"
          class="input w-full py-1.5 pl-8 text-sm"
          :placeholder="t('admin.groups.accountManager.searchCandidatePlaceholder')"
          @input="triggerCandidateSearch"
          @focus="ensureCandidatesLoaded"
        />
      </div>

      <!-- Batch Add Bar -->
      <div
        v-if="selectableCandidates.length > 0"
        class="mb-2 flex flex-wrap items-center justify-between gap-2 rounded bg-gray-50 px-2.5 py-1.5 text-xs dark:bg-dark-700/60"
      >
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
            @click="selectAllSelectableCandidates"
          >
            {{ t('admin.groups.accountManager.selectPage') }}
          </button>
          <template v-if="pendingAddIds.length > 0">
            <span class="text-gray-300 dark:text-dark-500">•</span>
            <span class="text-gray-600 dark:text-gray-300">
              {{ t('admin.groups.accountManager.selectedPending', { count: pendingAddIds.length }) }}
            </span>
            <button
              type="button"
              class="text-gray-500 hover:text-gray-700 dark:text-gray-400"
              @click="pendingAddIds = []"
            >
              {{ t('admin.groups.accountManager.clearSelection') }}
            </button>
          </template>
        </div>
        <button
          v-if="pendingAddIds.length > 0"
          type="button"
          data-testid="group-accounts-add-selected"
          class="btn btn-primary btn-sm px-2.5 py-1 text-xs"
          :disabled="mutating"
          @click="handleAddAccounts(pendingAddIds)"
        >
          <Icon name="plus" size="xs" class="mr-1" />
          {{ t('admin.groups.accountManager.addSelected', { count: pendingAddIds.length }) }}
        </button>
      </div>

      <!-- Candidate Account List -->
      <div class="max-h-52 divide-y divide-gray-100 overflow-y-auto rounded border border-gray-100 dark:divide-dark-700 dark:border-dark-700">
        <div v-if="loadingCandidates" class="px-3 py-4 text-center text-xs text-gray-500">
          {{ t('common.loading') }}
        </div>
        <div v-else-if="candidateError" class="flex flex-col items-center gap-2 px-3 py-4 text-center text-xs text-red-600 dark:text-red-400">
          <span>{{ candidateError }}</span>
          <button type="button" class="btn btn-secondary btn-xs" @click="loadCandidateAccounts">
            {{ t('common.refresh') }}
          </button>
        </div>
        <div v-else-if="candidateAccounts.length === 0" class="px-3 py-4 text-center text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.groups.accountManager.noCandidates') }}
        </div>
        <div
          v-for="acc in candidateAccounts"
          :key="acc.id"
          data-testid="group-accounts-candidate-row"
          class="flex items-center justify-between gap-2 px-2.5 py-1.5 text-xs hover:bg-gray-50 dark:hover:bg-dark-700/40"
        >
          <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2">
            <input
              type="checkbox"
              :checked="pendingAddIdSet.has(acc.id)"
              :disabled="!canAddAccount(acc) || mutating"
              class="h-3.5 w-3.5 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-40"
              @change="togglePendingAdd(acc.id)"
            />
            <span class="truncate font-medium text-gray-800 dark:text-gray-200" :title="acc.name">
              {{ acc.name }}
            </span>
            <span class="shrink-0 font-mono text-[11px] text-gray-400">#{{ acc.id }}</span>
            <span
              v-if="platform === 'composite' || acc.platform === 'gateway'"
              class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:bg-dark-600 dark:text-gray-300"
            >
              {{ acc.platform }}
            </span>
            <span class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] text-gray-500 dark:bg-dark-600 dark:text-gray-400">
              {{ acc.type }}
            </span>
            <span
              :class="[
                'shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-medium',
                acc.status === 'active'
                  ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
                  : 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'
              ]"
            >
              {{ acc.status }}
            </span>
          </label>
          <span
            v-if="isAlreadyBound(acc)"
            class="shrink-0 rounded bg-gray-100 px-2 py-0.5 text-[11px] text-gray-500 dark:bg-dark-700 dark:text-gray-400"
          >
            {{ t('admin.groups.accountManager.alreadyInGroup') }}
          </span>
          <span
            v-else-if="isBlockedByOAuthOnly(acc)"
            class="shrink-0 rounded bg-amber-100 px-2 py-0.5 text-[11px] text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
          >
            {{ t('admin.groups.accountManager.ineligibleOAuthOnly') }}
          </span>
          <button
            v-else
            type="button"
            data-testid="group-accounts-add-one"
            class="shrink-0 rounded border border-primary-200 bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-700 transition-colors hover:bg-primary-100 disabled:opacity-50 dark:border-primary-800 dark:bg-primary-900/30 dark:text-primary-300"
            :disabled="mutating"
            @click="handleAddAccounts([acc.id], acc)"
          >
            + {{ t('admin.groups.accountManager.addOne') }}
          </button>
        </div>
      </div>

      <!-- Candidate Pagination -->
      <div
        v-if="candidateTotal > candidatePageSize"
        class="mt-2 flex items-center justify-between text-xs text-gray-500 dark:text-gray-400"
      >
        <span>{{ candidatePage }} / {{ candidateTotalPages }} ({{ candidateTotal }})</span>
        <div class="flex gap-1">
          <button
            type="button"
            class="rounded border border-gray-200 px-2 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
            :aria-label="t('pagination.previous')"
            :disabled="candidatePage <= 1 || loadingCandidates"
            @click="goCandidatePage(candidatePage - 1)"
          >
            <Icon name="chevronLeft" size="xs" />
          </button>
          <button
            type="button"
            class="rounded border border-gray-200 px-2 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
            :aria-label="t('pagination.next')"
            :disabled="candidatePage >= candidateTotalPages || loadingCandidates"
            @click="goCandidatePage(candidatePage + 1)"
          >
            <Icon name="chevronRight" size="xs" />
          </button>
        </div>
      </div>
    </div>

    <!-- Bound Accounts List (Live Mode Only) -->
    <div v-if="isLive" class="mt-3 rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-600 dark:bg-dark-800">
      <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
        <label :for="boundSearchId" class="text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.groups.accountManager.boundTitle') }} ({{ boundTotal }})
        </label>
        <div class="flex items-center gap-2">
          <button
            v-if="boundAccounts.length > 0"
            type="button"
            class="text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
            @click="toggleSelectAllBoundPage"
          >
            {{ t('admin.groups.accountManager.selectPage') }}
          </button>
          <button
            v-if="pendingRemoveIds.length > 0"
            type="button"
            data-testid="group-accounts-remove-selected"
            class="rounded border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-medium text-red-600 transition-colors hover:bg-red-100 disabled:opacity-50 dark:border-red-800 dark:bg-red-900/20 dark:text-red-400"
            :disabled="mutating"
            @click="handleRemoveAccounts(pendingRemoveIds)"
          >
            <Icon name="trash" size="xs" class="mr-1 inline" />
            {{ t('admin.groups.accountManager.removeSelected', { count: pendingRemoveIds.length }) }}
          </button>
        </div>
      </div>

      <div class="relative mb-2">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-400"
        />
        <input
          :id="boundSearchId"
          v-model="boundSearch"
          type="search"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
          data-testid="group-accounts-bound-search"
          class="input w-full py-1.5 pl-8 text-sm"
          :placeholder="t('admin.groups.accountManager.searchBoundPlaceholder')"
          @input="triggerBoundSearch"
        />
      </div>

      <div class="max-h-56 divide-y divide-gray-100 overflow-y-auto rounded border border-gray-100 dark:divide-dark-700 dark:border-dark-700">
        <div v-if="loadingBound" class="px-3 py-4 text-center text-xs text-gray-500">
          {{ t('common.loading') }}
        </div>
        <div v-else-if="boundError" class="flex flex-col items-center gap-2 px-3 py-4 text-center text-xs text-red-600 dark:text-red-400">
          <span>{{ boundError }}</span>
          <button type="button" class="btn btn-secondary btn-xs" @click="loadBoundAccounts">
            {{ t('common.refresh') }}
          </button>
        </div>
        <div v-else-if="boundAccounts.length === 0" class="px-3 py-4 text-center text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.groups.accountManager.noBoundAccounts') }}
        </div>
        <div
          v-for="acc in boundAccounts"
          :key="acc.id"
          data-testid="group-accounts-bound-row"
          class="flex items-center justify-between gap-2 px-2.5 py-1.5 text-xs hover:bg-gray-50 dark:hover:bg-dark-700/40"
        >
          <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2">
            <input
              type="checkbox"
              :checked="pendingRemoveIdSet.has(acc.id)"
              :disabled="mutating"
              class="h-3.5 w-3.5 shrink-0 rounded border-gray-300 text-red-600 focus:ring-red-500"
              @change="togglePendingRemove(acc.id)"
            />
            <span class="truncate font-medium text-gray-800 dark:text-gray-200" :title="acc.name">
              {{ acc.name }}
            </span>
            <span class="shrink-0 font-mono text-[11px] text-gray-400">#{{ acc.id }}</span>
            <span
              v-if="platform === 'composite' || acc.platform === 'gateway'"
              class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:bg-dark-600 dark:text-gray-300"
            >
              {{ acc.platform }}
            </span>
            <span class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] text-gray-500 dark:bg-dark-600 dark:text-gray-400">
              {{ acc.type }}
            </span>
            <span
              :class="[
                'shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-medium',
                acc.status === 'active'
                  ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
                  : 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'
              ]"
            >
              {{ acc.status }}
            </span>
          </label>
          <button
            type="button"
            data-testid="group-accounts-remove-one"
            class="shrink-0 rounded px-2 py-0.5 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 disabled:opacity-50 dark:text-red-400 dark:hover:bg-red-900/20"
            :disabled="mutating"
            @click="handleRemoveAccounts([acc.id])"
          >
            {{ t('admin.groups.accountManager.removeOne') }}
          </button>
        </div>
      </div>

      <!-- Bound Pagination -->
      <div
        v-if="boundTotal > boundPageSize"
        class="mt-2 flex items-center justify-between text-xs text-gray-500 dark:text-gray-400"
      >
        <span>{{ boundPage }} / {{ boundTotalPages }} ({{ boundTotal }})</span>
        <div class="flex gap-1">
          <button
            type="button"
            class="rounded border border-gray-200 px-2 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
            :aria-label="t('pagination.previous')"
            :disabled="boundPage <= 1 || loadingBound"
            @click="goBoundPage(boundPage - 1)"
          >
            <Icon name="chevronLeft" size="xs" />
          </button>
          <button
            type="button"
            class="rounded border border-gray-200 px-2 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
            :aria-label="t('pagination.next')"
            :disabled="boundPage >= boundTotalPages || loadingBound"
            @click="goBoundPage(boundPage + 1)"
          >
            <Icon name="chevronRight" size="xs" />
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script lang="ts">
let groupAccountsManagerSeq = 0
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type { AccountListItem, GroupPlatform } from '@/types'
import { extractApiErrorMessage } from '@/utils/apiError'
import Icon from '@/components/icons/Icon.vue'

interface StagedAccountSummary {
  id: number
  name: string
}

const props = withDefaults(defineProps<{
  mode: 'live' | 'staged'
  groupId?: number
  platform: GroupPlatform | string
  requireOAuthOnly?: boolean
  active?: boolean
  modelValue?: number[]
}>(), {
  requireOAuthOnly: false,
  active: true,
  modelValue: () => [],
})

const emit = defineEmits<{
  'update:modelValue': [ids: number[]]
  changed: [payload: { accountCount: number; activeAccountCount: number }]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const seq = ++groupAccountsManagerSeq
const candidateSearchId = `group-accounts-cand-search-${seq}`
const boundSearchId = `group-accounts-bound-search-${seq}`

const isLive = computed(() => props.mode === 'live' && (props.groupId ?? 0) > 0)

// Bound accounts (live mode)
const boundAccounts = ref<AccountListItem[]>([])
const boundTotal = ref(0)
const boundPage = ref(1)
const boundPageSize = 15
const boundSearch = ref('')
const loadingBound = ref(false)
const boundError = ref('')
const pendingRemoveIds = ref<number[]>([])

// Candidate accounts (both modes)
const candidateAccounts = ref<AccountListItem[]>([])
const candidateTotal = ref(0)
const candidatePage = ref(1)
const candidatePageSize = 15
const candidateSearch = ref('')
const includeGateway = ref(false)
const loadingCandidates = ref(false)
const candidateError = ref('')
const candidatesLoadedOnce = ref(false)
const pendingAddIds = ref<number[]>([])

const pendingAddIdSet = computed(() => new Set(pendingAddIds.value))
const pendingRemoveIdSet = computed(() => new Set(pendingRemoveIds.value))
const boundAccountIdSet = computed(() => new Set(boundAccounts.value.map((b) => b.id)))
const stagedIdSet = computed(() => new Set(props.modelValue))

// Staged mode selected metadata
const stagedAccountNames = ref<Record<number, string>>({})
const mutating = ref(false)

let boundTimer: ReturnType<typeof setTimeout> | null = null
let candidateTimer: ReturnType<typeof setTimeout> | null = null
let boundSeq = 0
let candidateSeq = 0

const boundTotalPages = computed(() => Math.max(1, Math.ceil(boundTotal.value / boundPageSize)))
const candidateTotalPages = computed(() => Math.max(1, Math.ceil(candidateTotal.value / candidatePageSize)))

const stagedAccounts = computed<StagedAccountSummary[]>(() =>
  props.modelValue.map((id) => ({
    id,
    name: stagedAccountNames.value[id] || `#${id}`,
  })),
)

const isAlreadyBound = (acc: AccountListItem): boolean => {
  if (isLive.value && props.groupId) {
    if (boundAccountIdSet.value.has(acc.id)) return true
    return Array.isArray(acc.group_ids) && acc.group_ids.includes(props.groupId)
  }
  return stagedIdSet.value.has(acc.id)
}

const isBlockedByOAuthOnly = (acc: AccountListItem): boolean => {
  if (!props.requireOAuthOnly) return false
  return acc.type === 'apikey' || acc.type === 'gateway' || acc.platform === 'gateway'
}

const canAddAccount = (acc: AccountListItem): boolean =>
  !isAlreadyBound(acc) && !isBlockedByOAuthOnly(acc)

const selectableCandidates = computed(() =>
  candidateAccounts.value.filter((acc) => canAddAccount(acc)),
)

const loadBoundAccounts = async () => {
  if (!isLive.value || !props.groupId || !props.active) return
  const current = ++boundSeq
  loadingBound.value = true
  boundError.value = ''
  try {
    const res = await adminAPI.accounts.list(boundPage.value, boundPageSize, {
      group: String(props.groupId),
      search: boundSearch.value.trim() || undefined,
      lite: 'true',
    })
    if (boundSeq !== current) return
    boundAccounts.value = res?.items || []
    boundTotal.value = res?.total || 0
    const visibleIds = new Set(boundAccounts.value.map((a) => a.id))
    pendingRemoveIds.value = pendingRemoveIds.value.filter((id) => visibleIds.has(id))
  } catch (error) {
    if (boundSeq !== current) return
    console.error('Failed to load group accounts:', error)
    boundError.value = extractApiErrorMessage(error, t('errors.networkError'))
    boundAccounts.value = []
    boundTotal.value = 0
  } finally {
    if (boundSeq === current) {
      loadingBound.value = false
    }
  }
}

const loadCandidateAccounts = async () => {
  if (!props.active) return
  const current = ++candidateSeq
  loadingCandidates.value = true
  candidateError.value = ''
  candidatesLoadedOnce.value = true
  try {
    const platformParam =
      props.platform === 'composite'
        ? undefined
        : includeGateway.value
          ? `${props.platform},gateway`
          : props.platform
    const res = await adminAPI.accounts.list(candidatePage.value, candidatePageSize, {
      platform: platformParam,
      search: candidateSearch.value.trim() || undefined,
      lite: 'true',
    })
    if (candidateSeq !== current) return
    const items = res?.items || []
    candidateAccounts.value = items
    candidateTotal.value = res?.total || 0
    const selectableIds = new Set(items.filter(canAddAccount).map((a) => a.id))
    pendingAddIds.value = pendingAddIds.value.filter((id) => selectableIds.has(id))
  } catch (error) {
    if (candidateSeq !== current) return
    console.error('Failed to load candidate accounts:', error)
    candidateError.value = extractApiErrorMessage(error, t('errors.networkError'))
    candidateAccounts.value = []
    candidateTotal.value = 0
  } finally {
    if (candidateSeq === current) {
      loadingCandidates.value = false
    }
  }
}

const ensureCandidatesLoaded = () => {
  if (!candidatesLoadedOnce.value) {
    loadCandidateAccounts()
  }
}

const triggerBoundSearch = () => {
  if (boundTimer) clearTimeout(boundTimer)
  boundTimer = setTimeout(() => {
    boundPage.value = 1
    loadBoundAccounts()
  }, 250)
}

const triggerCandidateSearch = () => {
  if (candidateTimer) clearTimeout(candidateTimer)
  candidateTimer = setTimeout(() => {
    candidatePage.value = 1
    loadCandidateAccounts()
  }, 250)
}

const handleCandidateFilterChange = () => {
  candidatePage.value = 1
  loadCandidateAccounts()
}

const goBoundPage = (page: number) => {
  boundPage.value = page
  loadBoundAccounts()
}

const goCandidatePage = (page: number) => {
  candidatePage.value = page
  loadCandidateAccounts()
}

const refreshAll = () => {
  loadBoundAccounts()
  loadCandidateAccounts()
}

const togglePendingAdd = (id: number) => {
  if (pendingAddIds.value.includes(id)) {
    pendingAddIds.value = pendingAddIds.value.filter((x) => x !== id)
  } else {
    pendingAddIds.value = [...pendingAddIds.value, id]
  }
}

const selectAllSelectableCandidates = () => {
  const pageIds = selectableCandidates.value.map((a) => a.id)
  const allSelected = pageIds.length > 0 && pageIds.every((id) => pendingAddIdSet.value.has(id))
  pendingAddIds.value = allSelected ? [] : pageIds
}

const togglePendingRemove = (id: number) => {
  if (pendingRemoveIds.value.includes(id)) {
    pendingRemoveIds.value = pendingRemoveIds.value.filter((x) => x !== id)
  } else {
    pendingRemoveIds.value = [...pendingRemoveIds.value, id]
  }
}

const toggleSelectAllBoundPage = () => {
  const pageIds = boundAccounts.value.map((a) => a.id)
  const allSelected = pageIds.length > 0 && pageIds.every((id) => pendingRemoveIds.value.includes(id))
  pendingRemoveIds.value = allSelected ? [] : pageIds
}

const removeStagedAccount = (id: number) => {
  emit('update:modelValue', props.modelValue.filter((x) => x !== id))
}

const handleAddAccounts = async (ids: number[], singleAccount?: AccountListItem) => {
  const uniqueIds = Array.from(new Set(ids.filter((id) => id > 0)))
  if (uniqueIds.length === 0) return

  if (!isLive.value) {
    const nextNames = { ...stagedAccountNames.value }
    if (singleAccount) {
      nextNames[singleAccount.id] = singleAccount.name
    } else {
      for (const acc of candidateAccounts.value) {
        if (uniqueIds.includes(acc.id)) nextNames[acc.id] = acc.name
      }
    }
    stagedAccountNames.value = nextNames
    const merged = Array.from(new Set([...props.modelValue, ...uniqueIds]))
    emit('update:modelValue', merged)
    pendingAddIds.value = pendingAddIds.value.filter((id) => !uniqueIds.includes(id))
    return
  }

  if (!props.groupId) return
  mutating.value = true
  try {
    const result = await adminAPI.groups.addAccounts(props.groupId, uniqueIds)
    appStore.showSuccess(t('admin.groups.accountManager.addedSuccess', { count: result.affected_count }))
    pendingAddIds.value = pendingAddIds.value.filter((id) => !uniqueIds.includes(id))
    emit('changed', {
      accountCount: result.account_count,
      activeAccountCount: result.active_account_count,
    })
    await Promise.all([loadBoundAccounts(), loadCandidateAccounts()])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.groups.accountManager.addFailed')))
  } finally {
    mutating.value = false
  }
}

const handleRemoveAccounts = async (ids: number[]) => {
  const uniqueIds = Array.from(new Set(ids.filter((id) => id > 0)))
  if (uniqueIds.length === 0 || !isLive.value || !props.groupId) return

  mutating.value = true
  try {
    const result =
      uniqueIds.length === 1
        ? await adminAPI.groups.removeAccount(props.groupId, uniqueIds[0])
        : await adminAPI.groups.removeAccounts(props.groupId, uniqueIds)
    appStore.showSuccess(t('admin.groups.accountManager.removedSuccess', { count: result.affected_count || uniqueIds.length }))
    pendingRemoveIds.value = pendingRemoveIds.value.filter((id) => !uniqueIds.includes(id))
    emit('changed', {
      accountCount: result.account_count,
      activeAccountCount: result.active_account_count,
    })
    if (boundAccounts.value.length <= uniqueIds.length && boundPage.value > 1) {
      boundPage.value -= 1
    }
    await Promise.all([loadBoundAccounts(), loadCandidateAccounts()])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.groups.accountManager.removeFailed')))
  } finally {
    mutating.value = false
  }
}

watch(
  () => [props.active, props.groupId, props.platform, props.requireOAuthOnly] as const,
  ([active, _groupId, _platform, oauthOnly], prev) => {
    if (oauthOnly && includeGateway.value) {
      includeGateway.value = false
    }
    if (!active) return
    const platformChanged = prev && prev[2] !== _platform
    const groupChanged = prev && prev[1] !== _groupId
    if (platformChanged || groupChanged || !prev) {
      boundPage.value = 1
      candidatePage.value = 1
      boundSearch.value = ''
      candidateSearch.value = ''
      pendingAddIds.value = []
      pendingRemoveIds.value = []
      candidatesLoadedOnce.value = false
    }
    if (isLive.value) {
      loadBoundAccounts()
      loadCandidateAccounts()
    } else if (platformChanged || !prev) {
      loadCandidateAccounts()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (boundTimer) clearTimeout(boundTimer)
  if (candidateTimer) clearTimeout(candidateTimer)
  boundSeq++
  candidateSeq++
})
</script>
