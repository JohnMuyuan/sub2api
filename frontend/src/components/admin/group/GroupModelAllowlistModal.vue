<template>
  <BaseDialog
    :show="show"
    :title="group ? t('admin.groups.modelAllowlist.modalTitle', { name: group.name }) : t('admin.groups.modelAllowlist.title')"
    width="wide"
    @close="handleClose"
  >
    <form v-if="group" id="group-model-allowlist-modal-form" class="space-y-4" @submit.prevent="handleSave">
      <div class="flex flex-wrap items-center gap-3 rounded-lg bg-gray-50 px-4 py-2.5 text-sm dark:bg-dark-700">
        <span class="inline-flex items-center gap-1.5 font-medium text-gray-800 dark:text-gray-200">
          <PlatformIcon :platform="group.platform" size="sm" />
          {{ t('admin.groups.platforms.' + group.platform, platformLabel(group.platform)) }}
        </span>
        <span class="text-gray-400">|</span>
        <span class="font-medium text-gray-900 dark:text-white">{{ group.name }}</span>
        <span class="font-mono text-xs text-gray-400">#{{ group.id }}</span>
      </div>

      <GroupModelAllowlistEditor
        v-model:enabled="enabled"
        v-model:models="models"
        :candidates="candidates"
        :platform="group.platform"
        :loading="loadingCandidates"
      />
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="group-model-allowlist-modal-form"
          class="btn btn-primary"
          data-testid="group-allowlist-modal-save"
          :disabled="saving"
        >
          {{ saving ? t('common.saving') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type { AdminGroup } from '@/types'
import { platformLabel } from '@/utils/platformColors'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import GroupModelAllowlistEditor from '@/components/admin/group/GroupModelAllowlistEditor.vue'

const props = defineProps<{
  show: boolean
  group: AdminGroup | null
}>()

const emit = defineEmits<{
  close: []
  success: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const enabled = ref(false)
const models = ref<string[]>([])
const candidates = ref<string[]>([])
const loadingCandidates = ref(false)
const saving = ref(false)
let loadSeq = 0

watch(
  () => [props.show, props.group?.id] as const,
  async ([visible, groupId]) => {
    const currentSeq = ++loadSeq
    if (!visible || !props.group || !groupId) {
      candidates.value = []
      return
    }
    enabled.value = props.group.model_allowlist?.enabled ?? false
    models.value = [...(props.group.model_allowlist?.models ?? [])]
    loadingCandidates.value = true
    try {
      const list = await adminAPI.groups.getModelAllowlistCandidates(groupId, props.group.platform)
      if (loadSeq !== currentSeq) return
      candidates.value = list
    } catch (error) {
      if (loadSeq !== currentSeq) return
      console.error('Failed to load group model allowlist candidates:', error)
      candidates.value = []
    } finally {
      if (loadSeq === currentSeq) {
        loadingCandidates.value = false
      }
    }
  },
  { immediate: true },
)

const handleClose = () => {
  if (saving.value) return
  emit('close')
}

const handleSave = async () => {
  if (!props.group) return
  if (enabled.value && models.value.length === 0) {
    appStore.showError(t('admin.groups.modelAllowlist.emptySelectionError'))
    return
  }
  saving.value = true
  try {
    await adminAPI.groups.update(props.group.id, {
      model_allowlist: {
        enabled: enabled.value,
        models: [...models.value],
      },
    })
    appStore.showSuccess(t('admin.groups.modelAllowlist.saved'))
    emit('success')
    emit('close')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.groups.failedToUpdate')))
  } finally {
    saving.value = false
  }
}
</script>
