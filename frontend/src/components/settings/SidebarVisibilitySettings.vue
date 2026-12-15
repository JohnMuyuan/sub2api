<template>
  <section class="card" data-testid="sidebar-visibility-settings">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="settings-section-sidebar-visibility" tabindex="-1" class="text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('admin.settings.features.sidebarVisibility.title') }}
          </h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.settings.features.sidebarVisibility.description') }}
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-primary" data-testid="sidebar-preset-personal" @click="applyPersonalPreset">
            {{ t('admin.settings.features.sidebarVisibility.personalPreset') }}
          </button>
          <button type="button" class="btn btn-secondary" data-testid="sidebar-show-all" @click="showAll">
            {{ t('admin.settings.features.sidebarVisibility.showAll') }}
          </button>
        </div>
      </div>
    </div>

    <div class="space-y-6 p-6">
      <div class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.settings.features.sidebarVisibility.adminTitle') }}
          </h3>
          <span class="text-xs text-gray-500 dark:text-gray-400" aria-live="polite">
            {{ t('admin.settings.features.sidebarVisibility.count', { visible: adminVisibleCount, total: ADMIN_SIDEBAR_MENU_ITEMS.length }) }}
          </span>
        </div>
        <div class="grid gap-x-8 gap-y-4 md:grid-cols-2 lg:grid-cols-3">
          <div v-for="item in ADMIN_SIDEBAR_MENU_ITEMS" :key="item.path" class="flex items-center justify-between gap-3">
            <label :for="toggleId('admin', item.path)" class="truncate text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t(item.label) }}
            </label>
            <Toggle
              :id="toggleId('admin', item.path)"
              :aria-label="t(item.label)"
              :model-value="!adminHidden.includes(item.path)"
              @update:model-value="toggleAdmin(item.path, $event)"
            />
          </div>
        </div>
      </div>

      <div class="border-t border-gray-100 pt-6 space-y-4 dark:border-dark-700">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.settings.features.sidebarVisibility.userTitle') }}
          </h3>
          <span class="text-xs text-gray-500 dark:text-gray-400" aria-live="polite">
            {{ t('admin.settings.features.sidebarVisibility.count', { visible: userVisibleCount, total: USER_SIDEBAR_MENU_ITEMS.length }) }}
          </span>
        </div>
        <div class="grid gap-x-8 gap-y-4 md:grid-cols-2 lg:grid-cols-3">
          <div v-for="item in USER_SIDEBAR_MENU_ITEMS" :key="item.path" class="flex items-center justify-between gap-3">
            <label :for="toggleId('user', item.path)" class="truncate text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t(item.label) }}
            </label>
            <Toggle
              :id="toggleId('user', item.path)"
              :aria-label="t(item.label)"
              :model-value="!userHidden.includes(item.path)"
              @update:model-value="toggleUser(item.path, $event)"
            />
          </div>
        </div>
      </div>

      <p class="text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.settings.features.sidebarVisibility.hint') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import {
  ADMIN_SIDEBAR_MENU_ITEMS,
  USER_SIDEBAR_MENU_ITEMS,
  PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS,
  PERSONAL_PRESET_HIDDEN_USER_ITEMS,
} from '@/constants/sidebarMenu'

const props = withDefaults(
  defineProps<{
    adminHidden?: string[]
    userHidden?: string[]
  }>(),
  {
    adminHidden: () => [],
    userHidden: () => [],
  }
)

const emit = defineEmits<{
  'update:adminHidden': [value: string[]]
  'update:userHidden': [value: string[]]
}>()

const { t } = useI18n()

const adminVisibleCount = computed(
  () => ADMIN_SIDEBAR_MENU_ITEMS.filter((item) => !props.adminHidden.includes(item.path)).length
)
const userVisibleCount = computed(
  () => USER_SIDEBAR_MENU_ITEMS.filter((item) => !props.userHidden.includes(item.path)).length
)

const toggleId = (scope: string, path: string) =>
  `sidebar-vis-${scope}-${path.replace(/[^a-zA-Z0-9]+/g, '-').replace(/^-|-$/g, '')}`

function toggleAdmin(path: string, visible: boolean) {
  emit(
    'update:adminHidden',
    visible ? props.adminHidden.filter((p) => p !== path) : [...new Set([...props.adminHidden, path])]
  )
}

function toggleUser(path: string, visible: boolean) {
  emit(
    'update:userHidden',
    visible ? props.userHidden.filter((p) => p !== path) : [...new Set([...props.userHidden, path])]
  )
}

function applyPersonalPreset() {
  emit('update:adminHidden', [...PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS])
  emit('update:userHidden', [...PERSONAL_PRESET_HIDDEN_USER_ITEMS])
}

function showAll() {
  emit('update:adminHidden', [])
  emit('update:userHidden', [])
}
</script>
