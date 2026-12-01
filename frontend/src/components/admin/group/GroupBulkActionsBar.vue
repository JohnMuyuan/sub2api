<template>
  <div
    data-testid="group-bulk-actions-bar"
    :class="[
      'mb-3 flex flex-wrap items-center justify-between gap-2 rounded-lg px-3 py-2.5 transition-colors',
      selectedIds.length > 0
        ? 'bg-primary-50 dark:bg-primary-900/20'
        : 'border border-gray-200 bg-gray-50/70 dark:border-dark-600 dark:bg-dark-800/50'
    ]"
  >
    <div class="flex flex-wrap items-center gap-2">
      <template v-if="selectedIds.length > 0">
        <span class="text-sm font-medium text-primary-900 dark:text-primary-100" data-testid="group-bulk-selected-count">
          {{ t('admin.groups.bulkActions.selected', { count: selectedIds.length }) }}
        </span>
        <button
          type="button"
          class="text-xs font-medium text-primary-700 hover:text-primary-800 dark:text-primary-300 dark:hover:text-primary-200"
          @click="$emit('select-page')"
        >
          {{ t('admin.groups.bulkActions.selectCurrentPage') }}
        </button>
        <span class="text-gray-300 dark:text-primary-800">•</span>
        <button
          type="button"
          class="text-xs font-medium text-primary-700 hover:text-primary-800 dark:text-primary-300 dark:hover:text-primary-200"
          @click="$emit('clear')"
        >
          {{ t('admin.groups.bulkActions.clear') }}
        </button>
      </template>
      <template v-else>
        <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.groups.bulkActions.idleTitle') }}
        </span>
        <span class="text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.groups.bulkActions.idleHint') }}
        </span>
      </template>
    </div>

    <div class="flex flex-wrap items-center justify-end gap-2">
      <template v-if="selectedIds.length > 0">
        <button
          type="button"
          data-testid="group-bulk-manage-models"
          class="btn btn-primary btn-sm"
          @click="$emit('bulk-models')"
        >
          <Icon name="cpu" size="sm" class="mr-1.5" />
          {{ t('admin.groups.bulkActions.manageModels') }}
        </button>
        <button
          type="button"
          data-testid="group-bulk-manage-accounts"
          class="btn btn-secondary btn-sm"
          @click="$emit('bulk-accounts')"
        >
          <Icon name="users" size="sm" class="mr-1.5" />
          {{ t('admin.groups.bulkActions.manageAccounts') }}
        </button>
      </template>
      <button
        v-else
        type="button"
        data-testid="group-bulk-select-page-idle"
        class="btn btn-secondary btn-sm"
        @click="$emit('select-page')"
      >
        {{ t('admin.groups.bulkActions.selectCurrentPage') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{
  selectedIds: number[]
}>()

defineEmits<{
  'select-page': []
  clear: []
  'bulk-models': []
  'bulk-accounts': []
}>()

const { t } = useI18n()
</script>
