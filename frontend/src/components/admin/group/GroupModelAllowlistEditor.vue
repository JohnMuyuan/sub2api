<template>
  <div class="space-y-3" data-testid="group-model-allowlist-editor">
    <!-- Header & Mode Toggle (matching single-account model control UX) -->
    <div v-if="showHeader" class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0 flex-1">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ title || t('admin.groups.modelAllowlist.title') }}
        </label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ hint || t('admin.groups.modelAllowlist.hint') }}
        </p>
      </div>
    </div>

    <div v-if="showModeToggle" class="flex gap-2" role="group" :aria-label="t('admin.groups.modelAllowlist.title')">
      <button
        type="button"
        data-testid="group-allowlist-mode-all"
        :aria-pressed="!enabled"
        :class="modeButtonClass(!enabled)"
        @click="setEnabled(false)"
      >
        <Icon name="checkCircle" size="sm" class="mr-1.5 inline" />
        {{ t('admin.groups.modelAllowlist.modeAll') }}
      </button>
      <button
        type="button"
        data-testid="group-allowlist-mode-selected"
        :aria-pressed="enabled"
        :class="modeButtonClass(enabled)"
        @click="setEnabled(true)"
      >
        <Icon name="filter" size="sm" class="mr-1.5 inline" />
        {{ t('admin.groups.modelAllowlist.modeSelected') }}
      </button>
    </div>

    <p
      v-if="showModeToggle && !enabled"
      class="rounded-lg bg-gray-50 px-3 py-2 text-xs text-gray-600 dark:bg-dark-700/60 dark:text-gray-400"
      data-testid="group-allowlist-all-hint"
    >
      {{ t('admin.groups.modelAllowlist.allModelsHint') }}
    </p>

    <div v-if="!showModeToggle || enabled" class="space-y-3">
      <p
        v-if="unavailable"
        role="alert"
        data-testid="group-allowlist-unavailable"
        class="flex flex-wrap items-center gap-2 text-xs text-amber-700 dark:text-amber-400"
      >
        {{ t('admin.groups.modelAllowlist.unavailable') }}
        <button type="button" class="font-medium underline" :disabled="loading" @click="emit('retry')">
          {{ t('admin.groups.modelAllowlist.retry') }}
        </button>
      </p>
      <!-- Multi-select Dropdown Box (matching ModelWhitelistSelector) -->
      <div
        ref="dropdownContainerRef"
        class="relative"
        @keydown.escape="handleDropdownEscape"
      >
        <div
          class="rounded-lg border border-gray-300 bg-white px-3 py-2 transition-colors focus-within:border-primary-500 dark:border-dark-500 dark:bg-dark-700"
        >
          <div
            v-if="models.length > 0"
            class="grid grid-cols-1 gap-1.5 sm:grid-cols-2"
            data-testid="group-allowlist-selected-chips"
          >
            <span
              v-for="(model, index) in models"
              :key="model"
              data-testid="group-allowlist-chip"
              class="inline-flex min-w-0 items-center justify-between gap-1 rounded bg-gray-100 px-2 py-1 text-xs text-gray-700 dark:bg-dark-600 dark:text-gray-200"
            >
              <span class="flex min-w-0 flex-1 items-center gap-1.5">
                <ModelIcon :model="model" size="14px" class="shrink-0" />
                <span class="truncate" :title="model">{{ model }}</span>
                <span
                  v-if="model.includes('*')"
                  class="shrink-0 rounded bg-primary-50 px-1 py-0.5 text-[10px] font-medium text-primary-600 dark:bg-primary-900/30 dark:text-primary-400"
                >
                  {{ t('admin.groups.modelAllowlist.wildcardTag') }}
                </span>
              </span>
              <span class="flex shrink-0 items-center gap-0.5">
                <button
                  v-if="showOrderControls && models.length > 1"
                  type="button"
                  :disabled="index === 0"
                  :aria-label="`${model} ↑`"
                  class="rounded p-0.5 text-gray-500 hover:bg-gray-200 hover:text-gray-700 disabled:opacity-30 dark:text-gray-400 dark:hover:bg-dark-500 dark:hover:text-gray-200"
                  @click.stop="moveModel(index, index - 1)"
                >
                  <Icon name="arrowUp" size="xs" />
                </button>
                <button
                  v-if="showOrderControls && models.length > 1"
                  type="button"
                  :disabled="index === models.length - 1"
                  :aria-label="`${model} ↓`"
                  class="rounded p-0.5 text-gray-500 hover:bg-gray-200 hover:text-gray-700 disabled:opacity-30 dark:text-gray-400 dark:hover:bg-dark-500 dark:hover:text-gray-200"
                  @click.stop="moveModel(index, index + 1)"
                >
                  <Icon name="arrowDown" size="xs" />
                </button>
                <button
                  type="button"
                  :aria-label="`${t('common.delete')} ${model}`"
                  data-testid="group-allowlist-remove-chip"
                  class="rounded-full p-0.5 text-gray-500 hover:bg-gray-200 hover:text-red-600 dark:text-gray-400 dark:hover:bg-dark-500 dark:hover:text-red-400"
                  @click.stop="removeModel(model)"
                >
                  <Icon name="x" size="xs" class="h-3.5 w-3.5" :stroke-width="2" />
                </button>
              </span>
            </span>
          </div>

          <button
            type="button"
            data-testid="group-allowlist-dropdown-trigger"
            :aria-expanded="showDropdown"
            :aria-controls="dropdownId"
            :class="[
              'flex w-full items-center justify-between text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded',
              models.length > 0 ? 'mt-2 border-t border-gray-200 pt-2 dark:border-dark-600' : 'py-0.5'
            ]"
            @click="toggleDropdown"
          >
            <span class="text-xs text-gray-500 dark:text-gray-400">
              <template v-if="loading">
                {{ t('admin.groups.modelAllowlist.loading') }}
              </template>
              <template v-else>
                {{ t('admin.groups.modelAllowlist.selectedCount', { count: models.length }) }}
              </template>
            </span>
            <Icon
              name="chevronDown"
              size="sm"
              :class="['text-gray-400 transition-transform', showDropdown ? 'rotate-180' : '']"
            />
          </button>
        </div>

        <!-- Searchable Dropdown List -->
        <div
          v-if="showDropdown"
          :id="dropdownId"
          data-testid="group-allowlist-dropdown"
          class="absolute left-0 right-0 top-full z-50 mt-1 overflow-hidden rounded-lg border border-gray-200 bg-white shadow-lg dark:border-dark-600 dark:bg-dark-700"
        >
          <div class="border-b border-gray-200 bg-white p-2 dark:border-dark-600 dark:bg-dark-700">
            <label :for="searchInputId" class="sr-only">
              {{ t('admin.groups.modelAllowlist.searchPlaceholder') }}
            </label>
            <input
              :id="searchInputId"
              ref="searchInputRef"
              v-model="searchQuery"
              type="search"
              autocorrect="off"
              autocapitalize="none"
              spellcheck="false"
              data-testid="group-allowlist-search"
              class="input w-full text-sm"
              :placeholder="t('admin.groups.modelAllowlist.searchPlaceholder')"
              @click.stop
              @keydown.escape.stop.prevent="closeDropdown"
            />
          </div>
          <div class="max-h-56 overflow-y-auto">
            <div v-if="loading && filteredOptions.length === 0" class="px-3 py-4 text-center text-sm text-gray-500">
              {{ t('admin.groups.modelAllowlist.loading') }}
            </div>
            <div
              v-for="modelId in filteredOptions"
              :key="modelId"
              data-testid="group-allowlist-option"
              class="group flex items-center hover:bg-gray-100 dark:hover:bg-dark-600"
            >
              <button
                type="button"
                data-testid="group-allowlist-option-toggle"
                class="flex min-w-0 flex-1 items-center gap-2 px-3 py-2 text-left text-sm"
                @click="toggleModel(modelId)"
              >
                <span
                  :class="[
                    'flex h-4 w-4 shrink-0 items-center justify-center rounded border',
                    isSelected(modelId)
                      ? 'border-primary-500 bg-primary-500 text-white'
                      : 'border-gray-300 dark:border-dark-500'
                  ]"
                >
                  <Icon v-if="isSelected(modelId)" name="check" size="xs" :stroke-width="3" />
                </span>
                <ModelIcon :model="modelId" size="18px" class="shrink-0" />
                <span class="truncate text-gray-900 dark:text-white">{{ modelId }}</span>
                <span
                  v-if="modelId.includes('*')"
                  class="shrink-0 rounded bg-primary-50 px-1.5 py-0.5 text-[10px] font-medium text-primary-600 dark:bg-primary-900/30 dark:text-primary-400"
                >
                  {{ t('admin.groups.modelAllowlist.wildcardTag') }}
                </span>
              </button>
              <button
                type="button"
                data-testid="group-allowlist-copy-id"
                class="mr-2 rounded p-1.5 text-gray-400 opacity-70 transition-colors hover:bg-gray-200 hover:text-primary-600 focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 group-hover:opacity-100 dark:text-gray-500 dark:hover:bg-dark-500 dark:hover:text-primary-400"
                :title="`${t('common.copy')} ${modelId}`"
                :aria-label="`${t('common.copy')} ${modelId}`"
                @click.stop="copyModelId(modelId)"
              >
                <Icon name="copy" size="sm" />
              </button>
            </div>
            <div v-if="!loading && filteredOptions.length === 0" class="px-3 py-4 text-center text-sm text-gray-500">
              {{ t('admin.groups.modelAllowlist.noMatchingModels') }}
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions (matching ModelWhitelistSelector + group actions) -->
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          data-testid="group-allowlist-fill-related"
          class="rounded-lg border border-blue-200 px-3 py-1.5 text-xs font-medium text-blue-600 transition-colors hover:bg-blue-50 dark:border-blue-800 dark:text-blue-400 dark:hover:bg-blue-900/30"
          @click="fillRelated"
        >
          {{ t('admin.groups.modelAllowlist.fillRelated') }}
        </button>
        <button
          v-if="availableOptions.length > 0"
          type="button"
          data-testid="group-allowlist-select-all"
          class="rounded-lg border border-primary-200 px-3 py-1.5 text-xs font-medium text-primary-600 transition-colors hover:bg-primary-50 dark:border-primary-800 dark:text-primary-400 dark:hover:bg-primary-900/30"
          @click="selectAll"
        >
          {{ t('admin.groups.modelAllowlist.selectAll') }}
        </button>
        <button
          v-if="availableOptions.length > 0"
          type="button"
          data-testid="group-allowlist-invert"
          class="rounded-lg border border-gray-200 px-3 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-gray-50 dark:border-dark-500 dark:text-gray-300 dark:hover:bg-dark-700"
          @click="invertSelection"
        >
          {{ t('admin.groups.modelAllowlist.invertSelection') }}
        </button>
        <button
          type="button"
          data-testid="group-allowlist-clear-all"
          :disabled="models.length === 0"
          class="rounded-lg border border-red-200 px-3 py-1.5 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-40 dark:border-red-800 dark:text-red-400 dark:hover:bg-red-900/30"
          @click="clearAll"
        >
          {{ t('admin.groups.modelAllowlist.clearAll') }}
        </button>
      </div>

      <!-- Custom Model / Wildcard Input -->
      <div>
        <label :for="customInputId" class="mb-1.5 block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.groups.modelAllowlist.customLabel') }}
        </label>
        <div class="flex gap-2">
          <input
            :id="customInputId"
            v-model="customInput"
            type="text"
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            data-testid="group-allowlist-custom-input"
            class="input flex-1 text-sm"
            :placeholder="t('admin.groups.modelAllowlist.customPlaceholder')"
            :aria-invalid="Boolean(customErrorKey)"
            @input="customErrorKey = null"
            @keydown="handleCustomKeydown"
            @compositionstart="isComposing = true"
            @compositionend="isComposing = false"
          />
          <button
            type="button"
            data-testid="group-allowlist-custom-add"
            class="rounded-lg bg-primary-50 px-4 py-2 text-sm font-medium text-primary-600 transition-colors hover:bg-primary-100 dark:bg-primary-900/30 dark:text-primary-400 dark:hover:bg-primary-900/50"
            @click="addCustomEntries"
          >
            {{ t('admin.groups.modelAllowlist.addCustom') }}
          </button>
        </div>
        <p v-if="customErrorKey" role="alert" class="mt-1 text-xs text-red-500">
          {{ t(customErrorKey) }}
        </p>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
let groupAllowlistEditorSeq = 0
</script>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelIcon from '@/components/common/ModelIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { allModels, getModelsByPlatform } from '@/composables/useModelWhitelist'
import { useClipboard } from '@/composables/useClipboard'

const props = withDefaults(defineProps<{
  enabled: boolean
  models: string[]
  candidates?: string[]
  platform?: string
  platforms?: string[]
  loading?: boolean
  unavailable?: boolean
  showHeader?: boolean
  showModeToggle?: boolean
  showOrderControls?: boolean
  title?: string
  hint?: string
}>(), {
  candidates: () => [],
  loading: false,
  unavailable: false,
  showHeader: true,
  showModeToggle: true,
  showOrderControls: true,
})

const emit = defineEmits<{
  'update:enabled': [value: boolean]
  'update:models': [value: string[]]
  retry: []
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

const instanceSeq = ++groupAllowlistEditorSeq
const dropdownId = `group-allowlist-dropdown-${instanceSeq}`
const searchInputId = `group-allowlist-search-${instanceSeq}`
const customInputId = `group-allowlist-custom-${instanceSeq}`

const dropdownContainerRef = ref<HTMLElement | null>(null)
const searchInputRef = ref<HTMLInputElement | null>(null)
const showDropdown = ref(false)
const searchQuery = ref('')
const customInput = ref('')
const customErrorKey = ref<string | null>(null)
const isComposing = ref(false)
const pendingAutoFill = ref(false)

const normalizedPlatforms = computed(() => {
  const raw =
    props.platforms && props.platforms.length > 0
      ? props.platforms
      : props.platform
        ? [props.platform]
        : []
  return Array.from(new Set(raw.map((p) => p.trim()).filter(Boolean)))
})

const platformCatalogModels = computed(() => {
  if (normalizedPlatforms.value.length === 0 || normalizedPlatforms.value.includes('composite')) {
    return allModels.map((m) => m.value)
  }
  const seen = new Set<string>()
  const out: string[] = []
  for (const platform of normalizedPlatforms.value) {
    for (const model of getModelsByPlatform(platform)) {
      const key = model.toLowerCase()
      if (!seen.has(key)) {
        seen.add(key)
        out.push(model)
      }
    }
  }
  return out
})

const availableOptions = computed(() => {
  const seen = new Set<string>()
  const out: string[] = []
  const add = (raw: string) => {
    const trimmed = raw.trim()
    if (!trimmed) return
    const key = trimmed.toLowerCase()
    if (seen.has(key)) return
    seen.add(key)
    out.push(trimmed)
  }
  for (const model of props.candidates) add(model)
  for (const model of platformCatalogModels.value) add(model)
  for (const model of props.models) add(model)
  return out
})

const filteredOptions = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return availableOptions.value
  return availableOptions.value.filter((model) => model.toLowerCase().includes(query))
})

const selectedLowerSet = computed(() => new Set(props.models.map((m) => m.trim().toLowerCase())))

const isSelected = (model: string) => selectedLowerSet.value.has(model.trim().toLowerCase())

const buildInitialCandidates = (): string[] => {
  const seen = new Set<string>()
  const initial: string[] = []
  for (const raw of props.candidates) {
    const trimmed = raw.trim()
    if (!trimmed) continue
    const key = trimmed.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    initial.push(trimmed)
  }
  return initial
}

const setEnabled = (value: boolean) => {
  if (value === props.enabled) return
  emit('update:enabled', value)
  if (!value) {
    pendingAutoFill.value = false
    return
  }
  // 首次开启且当前列表为空时，自动填充分组候选模型，降低上手成本。
  if (props.models.length === 0) {
    if (props.candidates.length > 0) {
      pendingAutoFill.value = false
      const initial = buildInitialCandidates()
      if (initial.length > 0) emit('update:models', initial)
    } else if (props.loading) {
      pendingAutoFill.value = true
    }
  }
}

watch(
  () => [props.loading, props.candidates] as const,
  ([isLoading]) => {
    if (!isLoading && pendingAutoFill.value && props.enabled && props.models.length === 0) {
      pendingAutoFill.value = false
      const initial = buildInitialCandidates()
      if (initial.length > 0) emit('update:models', initial)
    }
  },
)

const handleDropdownEscape = (event: KeyboardEvent) => {
  if (!showDropdown.value) return
  event.stopPropagation()
  event.preventDefault()
  closeDropdown()
}

const modeButtonClass = (active: boolean) => [
  'flex-1 rounded-lg px-3 py-2 text-sm font-medium transition-all',
  active
    ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400'
    : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-600 dark:text-gray-400 dark:hover:bg-dark-500',
]

const closeDropdown = () => {
  showDropdown.value = false
  searchQuery.value = ''
}

const toggleDropdown = async () => {
  showDropdown.value = !showDropdown.value
  if (showDropdown.value) {
    await nextTick()
    searchInputRef.value?.focus()
  } else {
    searchQuery.value = ''
  }
}

const handleDocumentClick = (event: MouseEvent) => {
  const target = event.target as Node | null
  if (showDropdown.value && dropdownContainerRef.value && target && !dropdownContainerRef.value.contains(target)) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
})

onUnmounted(() => {
  document.removeEventListener('click', handleDocumentClick)
})

const removeModel = (model: string) => {
  const targetKey = model.trim().toLowerCase()
  emit(
    'update:models',
    props.models.filter((item) => item.trim().toLowerCase() !== targetKey),
  )
}

const toggleModel = (model: string) => {
  if (isSelected(model)) {
    removeModel(model)
  } else {
    emit('update:models', [...props.models, model])
  }
}

const moveModel = (fromIndex: number, toIndex: number) => {
  if (
    fromIndex === toIndex ||
    fromIndex < 0 ||
    toIndex < 0 ||
    fromIndex >= props.models.length ||
    toIndex >= props.models.length
  ) {
    return
  }
  const next = [...props.models]
  const [item] = next.splice(fromIndex, 1)
  next.splice(toIndex, 0, item)
  emit('update:models', next)
}

const copyModelId = async (model: string) => {
  await copyToClipboard(model)
}

const fillRelated = () => {
  const seen = new Set(props.models.map((m) => m.trim().toLowerCase()))
  const next = [...props.models]
  const source = props.candidates.length > 0 ? props.candidates : platformCatalogModels.value
  for (const raw of source) {
    const trimmed = raw.trim()
    if (!trimmed) continue
    const key = trimmed.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    next.push(trimmed)
  }
  emit('update:models', next)
}

const selectAll = () => {
  const seen = new Set(props.models.map((m) => m.trim().toLowerCase()))
  const next = [...props.models]
  for (const model of availableOptions.value) {
    const key = model.toLowerCase()
    if (!seen.has(key)) {
      seen.add(key)
      next.push(model)
    }
  }
  emit('update:models', next)
}

const invertSelection = () => {
  const current = selectedLowerSet.value
  const next = availableOptions.value.filter((model) => !current.has(model.toLowerCase()))
  emit('update:models', next)
}

const clearAll = () => {
  emit('update:models', [])
}

const addCustomEntries = () => {
  const raw = customInput.value.trim()
  if (!raw) {
    customErrorKey.value = 'admin.groups.modelAllowlist.errors.empty'
    return
  }
  const entries = raw
    .split(/[\s,，]+/)
    .map((item) => item.trim())
    .filter(Boolean)
  if (entries.length === 0) {
    customErrorKey.value = 'admin.groups.modelAllowlist.errors.empty'
    return
  }

  const seen = new Set(props.models.map((m) => m.trim().toLowerCase()))
  const next = [...props.models]
  let added = 0
  for (const entry of entries) {
    const key = entry.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    next.push(entry)
    added++
  }

  if (added === 0) {
    customErrorKey.value = 'admin.groups.modelAllowlist.errors.duplicate'
    return
  }

  emit('update:models', next)
  customInput.value = ''
  customErrorKey.value = null
}

const handleCustomKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Enter') return
  if (event.isComposing || event.keyCode === 229 || isComposing.value) return
  event.preventDefault()
  addCustomEntries()
}
</script>
