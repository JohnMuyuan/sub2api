<template>
  <BaseDialog
    :show="show"
    :title="group ? t('admin.groups.accountManager.modalTitle', { name: group.name }) : t('admin.groups.accountManager.title')"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="group" class="space-y-4">
      <div class="flex flex-wrap items-center gap-3 rounded-lg bg-gray-50 px-4 py-2.5 text-sm dark:bg-dark-700">
        <span class="inline-flex items-center gap-1.5 font-medium text-gray-800 dark:text-gray-200">
          <PlatformIcon :platform="group.platform" size="sm" />
          {{ t('admin.groups.platforms.' + group.platform, platformLabel(group.platform)) }}
        </span>
        <span class="text-gray-400">|</span>
        <span class="font-medium text-gray-900 dark:text-white">{{ group.name }}</span>
        <span class="font-mono text-xs text-gray-400">#{{ group.id }}</span>
      </div>

      <GroupAccountsManager
        mode="live"
        :group-id="group.id"
        :platform="group.platform"
        :require-oauth-only="Boolean(group.require_oauth_only)"
        :active="show"
        @changed="$emit('changed')"
      />
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="$emit('close')">
          {{ t('common.close') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AdminGroup } from '@/types'
import { platformLabel } from '@/utils/platformColors'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import GroupAccountsManager from '@/components/admin/group/GroupAccountsManager.vue'

defineProps<{
  show: boolean
  group: AdminGroup | null
}>()

defineEmits<{
  close: []
  changed: []
}>()

const { t } = useI18n()
</script>
