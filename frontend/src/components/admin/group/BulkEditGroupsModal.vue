<template>
  <BaseDialog
    :show="show"
    :title="t('admin.groups.bulkEdit.title')"
    width="wide"
    @close="handleClose"
  >
    <form id="bulk-edit-groups-form" class="space-y-5" @submit.prevent="handleSubmit">
      <!-- Selected Groups Summary -->
      <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-700/70">
        <p class="text-sm font-medium text-gray-900 dark:text-white">
          {{ t('admin.groups.bulkEdit.summary', { count: selectedGroups.length }) }}
        </p>
        <div class="mt-2 flex flex-wrap gap-1.5">
          <span
            v-for="group in selectedGroups.slice(0, 12)"
            :key="group.id"
            class="inline-flex items-center gap-1 rounded-full bg-white px-2.5 py-0.5 text-xs font-medium text-gray-700 shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:text-gray-200 dark:ring-dark-600"
          >
            <PlatformIcon :platform="group.platform" size="xs" />
            <span>{{ group.name }}</span>
          </span>
          <span
            v-if="selectedGroups.length > 12"
            class="inline-flex items-center rounded-full bg-gray-200 px-2 py-0.5 text-xs text-gray-600 dark:bg-dark-600 dark:text-gray-300"
          >
            +{{ selectedGroups.length - 12 }}
          </span>
        </div>
        <p
          v-if="selectedPlatforms.length > 1"
          class="mt-2 rounded bg-amber-50 px-2.5 py-1.5 text-xs text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
        >
          {{ t('admin.groups.bulkEdit.mixedPlatformWarning', { platforms: selectedPlatforms.join(', ') }) }}
        </p>
      </div>

      <!-- Section 1: Bulk Model Allowlist -->
      <div class="rounded-lg border border-gray-200 p-4 dark:border-dark-600">
        <div class="mb-3 flex items-center justify-between gap-3">
          <label
            for="bulk-group-models-enabled"
            class="cursor-pointer text-sm font-medium text-gray-900 dark:text-white"
          >
            {{ t('admin.groups.bulkEdit.enableModels') }}
          </label>
          <input
            id="bulk-group-models-enabled"
            v-model="enableModels"
            type="checkbox"
            data-testid="bulk-groups-enable-models"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          />
        </div>

        <div
          :class="!enableModels && 'pointer-events-none opacity-50'"
          :aria-disabled="!enableModels"
          class="space-y-4"
        >
          <fieldset :disabled="!enableModels" class="space-y-2">
            <legend class="mb-1.5 text-xs font-medium text-gray-600 dark:text-gray-400">
              {{ t('admin.groups.bulkEdit.modelModeLegend') }}
            </legend>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <label
                v-for="opt in modelModeOptions"
                :key="opt.value"
                :class="[
                  'flex cursor-pointer items-start gap-2 rounded-lg border p-2.5 transition-colors',
                  modelMode === opt.value
                    ? 'border-primary-500 bg-primary-50/70 dark:border-primary-500 dark:bg-primary-900/20'
                    : 'border-gray-200 hover:bg-gray-50 dark:border-dark-600 dark:hover:bg-dark-700/40'
                ]"
              >
                <input
                  v-model="modelMode"
                  type="radio"
                  name="bulk-group-model-mode"
                  :value="opt.value"
                  :data-testid="`bulk-groups-model-mode-${opt.value}`"
                  class="mt-0.5 h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-500"
                />
                <span class="min-w-0">
                  <span class="block text-xs font-medium text-gray-900 dark:text-white">
                    {{ opt.label }}
                  </span>
                  <span class="mt-0.5 block text-[11px] text-gray-500 dark:text-gray-400">
                    {{ opt.hint }}
                  </span>
                </span>
              </label>
            </div>
          </fieldset>

          <GroupModelAllowlistEditor
            v-if="modelMode !== 'disable'"
            :enabled="true"
            v-model:models="bulkModels"
            :platforms="selectedPlatforms"
            :candidates="mergedCandidates"
            :loading="loadingCandidates"
            :show-header="false"
            :show-mode-toggle="false"
            :show-order-controls="modelMode === 'replace'"
          />
        </div>
      </div>

      <!-- Section 2: Bulk Add / Remove Accounts -->
      <div class="rounded-lg border border-gray-200 p-4 dark:border-dark-600">
        <div class="mb-3 flex items-center justify-between gap-3">
          <label
            for="bulk-group-accounts-enabled"
            class="cursor-pointer text-sm font-medium text-gray-900 dark:text-white"
          >
            {{ t('admin.groups.bulkEdit.enableAccounts') }}
          </label>
          <input
            id="bulk-group-accounts-enabled"
            v-model="enableAccounts"
            type="checkbox"
            data-testid="bulk-groups-enable-accounts"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          />
        </div>

        <fieldset
          :disabled="!enableAccounts"
          :class="!enableAccounts && 'pointer-events-none opacity-50'"
          class="grid grid-cols-1 gap-4 md:grid-cols-2"
        >
          <!-- Add Accounts Picker -->
          <div class="space-y-2 rounded-lg border border-gray-200 bg-gray-50/50 p-3 dark:border-dark-600 dark:bg-dark-800/40">
            <label for="bulk-add-account-search" class="block text-xs font-medium text-emerald-700 dark:text-emerald-400">
              {{ t('admin.groups.bulkEdit.addAccountsLabel') }} ({{ addAccountIds.length }})
            </label>
            <div v-if="addAccountIds.length > 0" class="flex flex-wrap gap-1">
              <span
                v-for="id in addAccountIds"
                :key="id"
                class="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800 dark:bg-emerald-900/30 dark:text-emerald-300"
              >
                {{ accountNames[id] || `#${id}` }}
                <button type="button" :aria-label="`${t('common.delete')} ${accountNames[id] || `#${id}`}`" @click="toggleAddAccountId(id)">
                  <Icon name="x" size="xs" />
                </button>
              </span>
            </div>
            <input
              id="bulk-add-account-search"
              v-model="addSearch"
              type="search"
              autocorrect="off"
              autocapitalize="none"
              spellcheck="false"
              data-testid="bulk-groups-add-account-search"
              class="input w-full py-1.5 text-xs"
              :placeholder="t('admin.groups.bulkEdit.searchAccountPlaceholder')"
              @input="triggerAddSearch"
              @focus="ensureAddLoaded"
            />
            <div class="max-h-40 divide-y divide-gray-100 overflow-y-auto rounded border border-gray-200 bg-white dark:divide-dark-700 dark:border-dark-600 dark:bg-dark-800">
              <div v-if="loadingAdd" class="px-2 py-3 text-center text-xs text-gray-500">
                {{ t('common.loading') }}
              </div>
              <div v-else-if="addResults.length === 0" class="px-2 py-3 text-center text-xs text-gray-500">
                {{ t('admin.groups.accountManager.noCandidates') }}
              </div>
              <label
                v-for="acc in addResults"
                :key="acc.id"
                class="flex cursor-pointer items-center gap-2 px-2.5 py-1.5 text-xs hover:bg-gray-50 dark:hover:bg-dark-700/50"
              >
                <input
                  type="checkbox"
                  :checked="addAccountIdSet.has(acc.id)"
                  class="h-3.5 w-3.5 rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
                  @change="toggleAddAccount(acc)"
                />
                <span class="min-w-0 flex-1 truncate text-gray-800 dark:text-gray-200">{{ acc.name }}</span>
                <span class="shrink-0 font-mono text-[10px] text-gray-500">#{{ acc.id }}</span>
                <span class="shrink-0 rounded bg-gray-100 px-1 py-0.5 text-[10px] text-gray-500 dark:bg-dark-600 dark:text-gray-400">
                  {{ acc.platform }}
                </span>
              </label>
            </div>
            <div v-if="addTotal > BULK_ACCOUNT_PAGE_SIZE" class="flex items-center justify-between text-[11px] text-gray-500 dark:text-gray-400">
              <span>{{ addPage }} / {{ addTotalPages }} ({{ addTotal }})</span>
              <div class="flex gap-1">
                <button
                  type="button"
                  class="rounded border border-gray-200 px-1.5 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
                  :aria-label="t('pagination.previous')"
                  :disabled="addPage <= 1 || loadingAdd"
                  @click="goAddPage(addPage - 1)"
                >
                  <Icon name="chevronLeft" size="xs" />
                </button>
                <button
                  type="button"
                  class="rounded border border-gray-200 px-1.5 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
                  :aria-label="t('pagination.next')"
                  :disabled="addPage >= addTotalPages || loadingAdd"
                  @click="goAddPage(addPage + 1)"
                >
                  <Icon name="chevronRight" size="xs" />
                </button>
              </div>
            </div>
          </div>

          <!-- Remove Accounts Picker -->
          <div class="space-y-2 rounded-lg border border-gray-200 bg-gray-50/50 p-3 dark:border-dark-600 dark:bg-dark-800/40">
            <label for="bulk-remove-account-search" class="block text-xs font-medium text-red-700 dark:text-red-400">
              {{ t('admin.groups.bulkEdit.removeAccountsLabel') }} ({{ removeAccountIds.length }})
            </label>
            <div v-if="removeAccountIds.length > 0" class="flex flex-wrap gap-1">
              <span
                v-for="id in removeAccountIds"
                :key="id"
                class="inline-flex items-center gap-1 rounded-full bg-red-100 px-2 py-0.5 text-xs font-medium text-red-800 dark:bg-red-900/30 dark:text-red-300"
              >
                {{ accountNames[id] || `#${id}` }}
                <button type="button" :aria-label="`${t('common.delete')} ${accountNames[id] || `#${id}`}`" @click="toggleRemoveAccountId(id)">
                  <Icon name="x" size="xs" />
                </button>
              </span>
            </div>
            <input
              id="bulk-remove-account-search"
              v-model="removeSearch"
              type="search"
              autocorrect="off"
              autocapitalize="none"
              spellcheck="false"
              data-testid="bulk-groups-remove-account-search"
              class="input w-full py-1.5 text-xs"
              :placeholder="t('admin.groups.bulkEdit.searchAccountPlaceholder')"
              @input="triggerRemoveSearch"
              @focus="ensureRemoveLoaded"
            />
            <div class="max-h-40 divide-y divide-gray-100 overflow-y-auto rounded border border-gray-200 bg-white dark:divide-dark-700 dark:border-dark-600 dark:bg-dark-800">
              <div v-if="loadingRemove" class="px-2 py-3 text-center text-xs text-gray-500">
                {{ t('common.loading') }}
              </div>
              <div v-else-if="removeResults.length === 0" class="px-2 py-3 text-center text-xs text-gray-500">
                {{ t('admin.groups.accountManager.noCandidates') }}
              </div>
              <label
                v-for="acc in removeResults"
                :key="acc.id"
                class="flex cursor-pointer items-center gap-2 px-2.5 py-1.5 text-xs hover:bg-gray-50 dark:hover:bg-dark-700/50"
              >
                <input
                  type="checkbox"
                  :checked="removeAccountIdSet.has(acc.id)"
                  class="h-3.5 w-3.5 rounded border-gray-300 text-red-600 focus:ring-red-500"
                  @change="toggleRemoveAccount(acc)"
                />
                <span class="min-w-0 flex-1 truncate text-gray-800 dark:text-gray-200">{{ acc.name }}</span>
                <span class="shrink-0 font-mono text-[10px] text-gray-500">#{{ acc.id }}</span>
                <span class="shrink-0 rounded bg-gray-100 px-1 py-0.5 text-[10px] text-gray-500 dark:bg-dark-600 dark:text-gray-400">
                  {{ acc.platform }}
                </span>
              </label>
            </div>
            <div v-if="removeTotal > BULK_ACCOUNT_PAGE_SIZE" class="flex items-center justify-between text-[11px] text-gray-500 dark:text-gray-400">
              <span>{{ removePage }} / {{ removeTotalPages }} ({{ removeTotal }})</span>
              <div class="flex gap-1">
                <button
                  type="button"
                  class="rounded border border-gray-200 px-1.5 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
                  :aria-label="t('pagination.previous')"
                  :disabled="removePage <= 1 || loadingRemove"
                  @click="goRemovePage(removePage - 1)"
                >
                  <Icon name="chevronLeft" size="xs" />
                </button>
                <button
                  type="button"
                  class="rounded border border-gray-200 px-1.5 py-0.5 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-700"
                  :aria-label="t('pagination.next')"
                  :disabled="removePage >= removeTotalPages || loadingRemove"
                  @click="goRemovePage(removePage + 1)"
                >
                  <Icon name="chevronRight" size="xs" />
                </button>
              </div>
            </div>
          </div>
        </fieldset>
      </div>

      <!-- Partial Failure Report -->
      <div
        v-if="failedResults.length > 0"
        role="alert"
        data-testid="bulk-groups-failed-results"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-red-700 dark:border-red-800 dark:bg-red-900/20 dark:text-red-300"
      >
        <p class="mb-1.5 font-medium">{{ t('admin.groups.bulkEdit.failedDetailsTitle') }}</p>
        <ul class="list-disc space-y-1 pl-4">
          <li v-for="item in failedResults" :key="item.group_id">
            <span class="font-medium">{{ item.group_name || `#${item.group_id}` }}</span>: {{ item.error }}
          </li>
        </ul>
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="submitting" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="bulk-edit-groups-form"
          class="btn btn-primary"
          data-testid="bulk-groups-submit"
          :disabled="submitting"
        >
          {{ submitting ? t('admin.groups.bulkEdit.applying') : t('admin.groups.bulkEdit.apply') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  BulkGroupModelAllowlistMode,
  BulkUpdateGroupResultItem,
  BulkUpdateGroupsRequest,
} from '@/api/admin/groups'
import type { AccountListItem, AdminGroup } from '@/types'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import GroupModelAllowlistEditor from '@/components/admin/group/GroupModelAllowlistEditor.vue'

const props = withDefaults(defineProps<{
  show: boolean
  selectedGroups: AdminGroup[]
  initialSection?: 'models' | 'accounts'
}>(), {
  initialSection: 'models',
})

const emit = defineEmits<{
  close: []
  success: [failedGroupIds?: number[]]
}>()

const BULK_ACCOUNT_PAGE_SIZE = 20

const { t } = useI18n()
const appStore = useAppStore()

const enableModels = ref(true)
const modelMode = ref<BulkGroupModelAllowlistMode>('replace')
const bulkModels = ref<string[]>([])
const mergedCandidates = ref<string[]>([])
const loadingCandidates = ref(false)

const enableAccounts = ref(false)
const addAccountIds = ref<number[]>([])
const removeAccountIds = ref<number[]>([])
const addAccountIdSet = computed(() => new Set(addAccountIds.value))
const removeAccountIdSet = computed(() => new Set(removeAccountIds.value))
const accountNames = ref<Record<number, string>>({})

const addSearch = ref('')
const addResults = ref<AccountListItem[]>([])
const addPage = ref(1)
const addTotal = ref(0)
const addTotalPages = computed(() => Math.max(1, Math.ceil(addTotal.value / BULK_ACCOUNT_PAGE_SIZE)))
const loadingAdd = ref(false)
const addLoadedOnce = ref(false)

const removeSearch = ref('')
const removeResults = ref<AccountListItem[]>([])
const removePage = ref(1)
const removeTotal = ref(0)
const removeTotalPages = computed(() => Math.max(1, Math.ceil(removeTotal.value / BULK_ACCOUNT_PAGE_SIZE)))
const loadingRemove = ref(false)
const removeLoadedOnce = ref(false)

const submitting = ref(false)
const failedResults = ref<BulkUpdateGroupResultItem[]>([])

let addTimer: ReturnType<typeof setTimeout> | null = null
let removeTimer: ReturnType<typeof setTimeout> | null = null
let candSeq = 0
let addSeq = 0
let removeSeq = 0

const selectedPlatforms = computed(() =>
  Array.from(new Set(props.selectedGroups.map((g) => g.platform).filter(Boolean))),
)

const commonConcretePlatform = computed(() => {
  if (selectedPlatforms.value.length === 1 && selectedPlatforms.value[0] !== 'composite') {
    return selectedPlatforms.value[0]
  }
  return undefined
})

const modelModeOptions = computed(() => [
  {
    value: 'replace' as const,
    label: t('admin.groups.bulkEdit.modeReplace'),
    hint: t('admin.groups.bulkEdit.modeReplaceHint'),
  },
  {
    value: 'add' as const,
    label: t('admin.groups.bulkEdit.modeAdd'),
    hint: t('admin.groups.bulkEdit.modeAddHint'),
  },
  {
    value: 'remove' as const,
    label: t('admin.groups.bulkEdit.modeRemove'),
    hint: t('admin.groups.bulkEdit.modeRemoveHint'),
  },
  {
    value: 'disable' as const,
    label: t('admin.groups.bulkEdit.modeDisable'),
    hint: t('admin.groups.bulkEdit.modeDisableHint'),
  },
])

const loadMergedCandidates = async () => {
  const current = ++candSeq
  const groups = props.selectedGroups
  if (groups.length === 0) {
    mergedCandidates.value = []
    return
  }
  loadingCandidates.value = true
  try {
    // 合并所选分组已保存的白名单条目与各平台默认/分组候选模型
    const seen = new Set<string>()
    const out: string[] = []
    const push = (raw: string) => {
      const m = raw.trim()
      if (!m) return
      const key = m.toLowerCase()
      if (seen.has(key)) return
      seen.add(key)
      out.push(m)
    }
    for (const g of groups) {
      for (const m of g.model_allowlist?.models ?? []) push(m)
    }
    const sampleGroups = groups.slice(0, 6)
    const lists = await Promise.all(
      sampleGroups.map((g) =>
        adminAPI.groups.getModelAllowlistCandidates(g.id, g.platform).catch(() => [] as string[]),
      ),
    )
    if (candSeq !== current) return
    for (const list of lists) {
      for (const m of list) push(m)
    }
    mergedCandidates.value = out
  } finally {
    if (candSeq === current) loadingCandidates.value = false
  }
}

const loadAddAccounts = async () => {
  const current = ++addSeq
  loadingAdd.value = true
  addLoadedOnce.value = true
  try {
    const res = await adminAPI.accounts.list(addPage.value, BULK_ACCOUNT_PAGE_SIZE, {
      platform: commonConcretePlatform.value,
      search: addSearch.value.trim() || undefined,
      lite: 'true',
    })
    if (addSeq !== current) return
    addResults.value = res?.items || []
    addTotal.value = res?.total || 0
  } catch {
    if (addSeq !== current) return
    addResults.value = []
    addTotal.value = 0
  } finally {
    if (addSeq === current) loadingAdd.value = false
  }
}

const loadRemoveAccounts = async () => {
  const current = ++removeSeq
  loadingRemove.value = true
  removeLoadedOnce.value = true
  try {
    const res = await adminAPI.accounts.list(removePage.value, BULK_ACCOUNT_PAGE_SIZE, {
      platform: commonConcretePlatform.value,
      search: removeSearch.value.trim() || undefined,
      lite: 'true',
    })
    if (removeSeq !== current) return
    removeResults.value = res?.items || []
    removeTotal.value = res?.total || 0
  } catch {
    if (removeSeq !== current) return
    removeResults.value = []
    removeTotal.value = 0
  } finally {
    if (removeSeq === current) loadingRemove.value = false
  }
}

const goAddPage = (page: number) => {
  addPage.value = page
  loadAddAccounts()
}

const goRemovePage = (page: number) => {
  removePage.value = page
  loadRemoveAccounts()
}

const ensureAddLoaded = () => {
  if (!addLoadedOnce.value) loadAddAccounts()
}

const ensureRemoveLoaded = () => {
  if (!removeLoadedOnce.value) loadRemoveAccounts()
}

const triggerAddSearch = () => {
  if (addTimer) clearTimeout(addTimer)
  addTimer = setTimeout(() => {
    addPage.value = 1
    loadAddAccounts()
  }, 250)
}

const triggerRemoveSearch = () => {
  if (removeTimer) clearTimeout(removeTimer)
  removeTimer = setTimeout(() => {
    removePage.value = 1
    loadRemoveAccounts()
  }, 250)
}

const toggleAddAccountId = (id: number) => {
  if (addAccountIdSet.value.has(id)) {
    addAccountIds.value = addAccountIds.value.filter((x) => x !== id)
  } else {
    addAccountIds.value = [...addAccountIds.value, id]
    if (removeAccountIdSet.value.has(id)) {
      removeAccountIds.value = removeAccountIds.value.filter((x) => x !== id)
    }
  }
}

const toggleAddAccount = (acc: AccountListItem) => {
  accountNames.value = { ...accountNames.value, [acc.id]: acc.name }
  toggleAddAccountId(acc.id)
}

const toggleRemoveAccountId = (id: number) => {
  if (removeAccountIdSet.value.has(id)) {
    removeAccountIds.value = removeAccountIds.value.filter((x) => x !== id)
  } else {
    removeAccountIds.value = [...removeAccountIds.value, id]
    if (addAccountIdSet.value.has(id)) {
      addAccountIds.value = addAccountIds.value.filter((x) => x !== id)
    }
  }
}

const toggleRemoveAccount = (acc: AccountListItem) => {
  accountNames.value = { ...accountNames.value, [acc.id]: acc.name }
  toggleRemoveAccountId(acc.id)
}

watch(
  () => props.show,
  (visible) => {
    if (!visible) {
      if (addTimer) clearTimeout(addTimer)
      if (removeTimer) clearTimeout(removeTimer)
      addSeq++
      removeSeq++
      candSeq++
      return
    }
    enableModels.value = props.initialSection === 'models'
    enableAccounts.value = props.initialSection === 'accounts'
    modelMode.value = 'replace'
    bulkModels.value = []
    addAccountIds.value = []
    removeAccountIds.value = []
    addSearch.value = ''
    removeSearch.value = ''
    addPage.value = 1
    addTotal.value = 0
    removePage.value = 1
    removeTotal.value = 0
    addLoadedOnce.value = false
    removeLoadedOnce.value = false
    failedResults.value = []
    loadMergedCandidates()
    if (enableAccounts.value) {
      loadAddAccounts()
      loadRemoveAccounts()
    }
  },
)

watch(enableAccounts, (enabled) => {
  if (enabled && props.show) {
    ensureAddLoaded()
    ensureRemoveLoaded()
  }
})

const handleClose = () => {
  if (submitting.value) return
  emit('close')
}

const handleSubmit = async () => {
  if (props.selectedGroups.length === 0) return
  if (!enableModels.value && !enableAccounts.value) {
    appStore.showError(t('admin.groups.bulkEdit.noActionSelected'))
    return
  }
  if (enableModels.value && modelMode.value !== 'disable' && bulkModels.value.length === 0) {
    appStore.showError(t('admin.groups.bulkEdit.modelsRequired'))
    return
  }
  if (enableAccounts.value && addAccountIds.value.length === 0 && removeAccountIds.value.length === 0) {
    appStore.showError(t('admin.groups.bulkEdit.accountsRequired'))
    return
  }

  const payload: BulkUpdateGroupsRequest = {
    group_ids: props.selectedGroups.map((g) => g.id),
  }
  if (enableModels.value) {
    payload.model_allowlist = {
      mode: modelMode.value,
      ...(modelMode.value !== 'disable' ? { models: [...bulkModels.value] } : {}),
    }
  }
  if (enableAccounts.value) {
    if (addAccountIds.value.length > 0) payload.add_account_ids = [...addAccountIds.value]
    if (removeAccountIds.value.length > 0) payload.remove_account_ids = [...removeAccountIds.value]
  }

  submitting.value = true
  failedResults.value = []
  try {
    const result = await adminAPI.groups.bulkUpdate(payload)
    if (result.failed > 0) {
      failedResults.value = result.results.filter((r) => !r.success)
      const remainingFailedIds =
        result.failed_ids?.length > 0
          ? result.failed_ids
          : failedResults.value.map((r) => r.group_id)
      appStore.showWarning(
        t('admin.groups.bulkEdit.partialResult', {
          success: result.success,
          failed: result.failed,
        }),
      )
      if (result.success > 0) {
        emit('success', remainingFailedIds)
      }
      return
    }
    appStore.showSuccess(t('admin.groups.bulkEdit.successAll', { count: result.success }))
    emit('success', [])
    emit('close')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.groups.failedToUpdate')))
  } finally {
    submitting.value = false
  }
}

onBeforeUnmount(() => {
  if (addTimer) clearTimeout(addTimer)
  if (removeTimer) clearTimeout(removeTimer)
  candSeq++
  addSeq++
  removeSeq++
})
</script>
