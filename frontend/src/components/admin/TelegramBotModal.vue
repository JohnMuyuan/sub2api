<template>
  <BaseDialog
    :show="show"
    :title="t('admin.imageStudio.telegram.title')"
    width="wide"
    @close="emit('close')"
  >
    <div v-if="loading" class="flex items-center justify-center py-12">
      <span class="spinner text-primary-600"></span>
    </div>

    <form v-else class="space-y-4 text-sm" @submit.prevent="handleSave">
      <!-- Live status & toggle -->
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-gray-200 bg-gray-50 px-4 py-3 dark:border-dark-700 dark:bg-dark-900/60">
        <div class="space-y-0.5">
          <div class="flex items-center gap-2 font-medium text-gray-900 dark:text-white">
            <span>{{ t('admin.imageStudio.telegram.enableLabel') }}</span>
            <span
              class="badge text-[11px]"
              :class="status.running ? 'badge-success' : 'badge-gray'"
            >
              {{ status.running ? t('admin.imageStudio.telegram.statusRunning', { user: status.bot_username ? '@' + status.bot_username : '' }) : t('admin.imageStudio.telegram.statusStopped') }}
            </span>
          </div>
          <p v-if="status.last_error" class="text-xs text-red-600 dark:text-red-400 break-all">
            {{ status.last_error }}
          </p>
          <p v-else class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.imageStudio.telegram.enableHint') }}
          </p>
        </div>
        <Toggle v-model="form.enabled" :aria-label="t('admin.imageStudio.telegram.enableLabel')" />
      </div>

      <!-- Bot token & proxy -->
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.botToken') }}
          </label>
          <input
            v-model="form.bot_token"
            type="password"
            autocomplete="new-password"
            class="input py-2 text-xs"
            :placeholder="status.has_bot_token ? t('admin.imageStudio.telegram.tokenConfiguredPlaceholder', { masked: status.bot_token_masked }) : '123456:ABC-DEF...'"
          />
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.proxyUrl') }}
          </label>
          <input
            v-model="form.proxy_url"
            type="text"
            class="input py-2 text-xs"
            placeholder="http://127.0.0.1:7890 / socks5://..."
          />
        </div>
      </div>

      <div class="space-y-1">
        <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
          {{ t('admin.imageStudio.telegram.publicBaseUrl') }}
        </label>
        <input
          v-model="form.public_base_url"
          type="url"
          class="input py-2 text-xs"
          placeholder="https://ai.example.com"
        />
        <p class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.imageStudio.telegram.publicBaseUrlHint') }}
        </p>
      </div>

      <!-- Access control IDs -->
      <div class="grid gap-4 sm:grid-cols-3">
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.adminIds') }}
          </label>
          <textarea
            v-model="adminIdsText"
            rows="2"
            class="input py-1.5 font-mono text-xs"
            placeholder="123456789"
          ></textarea>
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.allowedUserIds') }}
          </label>
          <textarea
            v-model="allowedUserIdsText"
            rows="2"
            class="input py-1.5 font-mono text-xs"
            placeholder="111111, 222222"
          ></textarea>
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.allowedChatIds') }}
          </label>
          <textarea
            v-model="allowedChatIdsText"
            rows="2"
            class="input py-1.5 font-mono text-xs"
            placeholder="-1001234567890"
          ></textarea>
        </div>
      </div>
      <p class="text-[11px] text-gray-500 dark:text-dark-400">
        {{ t('admin.imageStudio.telegram.idsHint') }}
      </p>

      <!-- Non-admin allowed groups -->
      <div class="space-y-1.5">
        <div class="text-xs font-semibold text-gray-700 dark:text-gray-300">
          {{ t('admin.imageStudio.telegram.allowedGroups') }}
        </div>
        <div class="flex flex-wrap gap-2 rounded-xl border border-gray-200 p-2.5 dark:border-dark-700">
          <label
            v-for="g in catalog.groups"
            :key="g.id"
            class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs transition-colors"
            :class="form.allowed_group_ids.includes(g.id) ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'border-gray-200 text-gray-700 dark:border-dark-700 dark:text-gray-300'"
          >
            <input
              type="checkbox"
              class="sr-only"
              :checked="form.allowed_group_ids.includes(g.id)"
              @change="toggleAllowedGroup(g.id)"
            />
            <span>{{ g.name }} ({{ g.platform }})</span>
          </label>
          <span v-if="catalog.groups.length === 0" class="text-xs text-gray-500 dark:text-dark-400">-</span>
        </div>
        <p class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.imageStudio.telegram.allowedGroupsHint') }}
        </p>
      </div>

      <!-- Optional allowed models -->
      <div class="space-y-1">
        <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
          {{ t('admin.imageStudio.telegram.allowedModels') }}
        </label>
        <input
          v-model="allowedModelsText"
          type="text"
          class="input py-2 font-mono text-xs"
          :placeholder="t('admin.imageStudio.telegram.allowedModelsPlaceholder')"
        />
      </div>

      <!-- Defaults -->
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.defaultGroup') }}
          </label>
          <select v-model.number="form.default_group_id" class="input py-2 text-xs">
            <option :value="0">{{ t('admin.imageStudio.telegram.autoSelect') }}</option>
            <option v-for="g in catalog.groups" :key="g.id" :value="g.id">{{ g.name }} ({{ g.platform }})</option>
          </select>
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.defaultModel') }}
          </label>
          <input v-model="form.default_model" type="text" class="input py-2 text-xs" placeholder="gemini-3-pro-image" />
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.defaultVideoGroup') }}
          </label>
          <select v-model.number="form.default_video_group_id" class="input py-2 text-xs">
            <option :value="0">{{ t('admin.imageStudio.telegram.autoSelect') }}</option>
            <option v-for="g in videoGroups" :key="g.id" :value="g.id">{{ g.name }} ({{ g.platform }})</option>
          </select>
        </div>
        <div class="space-y-1">
          <label class="block text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('admin.imageStudio.telegram.defaultVideoModel') }}
          </label>
          <input v-model="form.default_video_model" type="text" class="input py-2 text-xs" placeholder="sora-2 / grok-imagine-video" />
        </div>
      </div>

      <div class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 px-3.5 py-2.5 dark:border-dark-700">
        <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.imageStudio.telegram.allowUserPresets') }}
        </span>
        <Toggle v-model="form.allow_user_presets" :aria-label="t('admin.imageStudio.telegram.allowUserPresets')" />
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="testing" @click="handleTest">
          {{ testing ? t('admin.imageStudio.telegram.testing') : t('admin.imageStudio.telegram.testBtn') }}
        </button>
        <div class="flex items-center gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="emit('close')">
            {{ t('admin.imageStudio.presets.close') }}
          </button>
          <button type="submit" class="btn btn-primary btn-sm" :disabled="saving">
            {{ saving ? t('admin.imageStudio.telegram.saving') : t('admin.imageStudio.telegram.saveBtn') }}
          </button>
        </div>
      </div>
    </form>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import { useAppStore } from '@/stores/app'
import { imageStudioAPI, type ImageStudioCatalog, type TelegramMediaBotConfig } from '@/api/admin/imageStudio'

const props = defineProps<{
  show: boolean
  catalog: ImageStudioCatalog
}>()

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)

const status = ref<TelegramMediaBotConfig>({
  enabled: false,
  has_bot_token: false,
  bot_token_masked: '',
  proxy_url: '',
  public_base_url: '',
  admin_user_ids: [],
  allowed_user_ids: [],
  allowed_chat_ids: [],
  allowed_group_ids: [],
  allowed_models: [],
  default_group_id: null,
  default_model: '',
  default_video_group_id: null,
  default_video_model: '',
  allow_user_presets: true,
  running: false,
  bot_username: '',
  bot_first_name: '',
  last_error: ''
})

const form = reactive({
  enabled: false,
  bot_token: '',
  proxy_url: '',
  public_base_url: '',
  allowed_group_ids: [] as number[],
  default_group_id: 0,
  default_model: '',
  default_video_group_id: 0,
  default_video_model: '',
  allow_user_presets: true
})

const adminIdsText = ref('')
const allowedUserIdsText = ref('')
const allowedChatIdsText = ref('')
const allowedModelsText = ref('')

const videoGroups = computed(() =>
  props.catalog.groups.filter((g) => g.supports_video || (g.video_models?.length ?? 0) > 0)
)

function parseIdList(raw: string): number[] {
  return raw
    .split(/[\s,，;；]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => Number(s))
    .filter((n) => Number.isSafeInteger(n) && n !== 0)
}

function parseModelList(raw: string): string[] {
  return raw
    .split(/[\s,，;；]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

function toggleAllowedGroup(id: number) {
  if (form.allowed_group_ids.includes(id)) {
    form.allowed_group_ids = form.allowed_group_ids.filter((x) => x !== id)
  } else {
    form.allowed_group_ids = [...form.allowed_group_ids, id]
  }
}

function applyConfig(cfg: TelegramMediaBotConfig) {
  status.value = cfg
  form.enabled = cfg.enabled
  form.bot_token = ''
  form.proxy_url = cfg.proxy_url || ''
  form.public_base_url = cfg.public_base_url || (typeof window !== 'undefined' ? window.location.origin : '')
  form.allowed_group_ids = [...(cfg.allowed_group_ids || [])]
  form.default_group_id = cfg.default_group_id || 0
  form.default_model = cfg.default_model || ''
  form.default_video_group_id = cfg.default_video_group_id || 0
  form.default_video_model = cfg.default_video_model || ''
  form.allow_user_presets = cfg.allow_user_presets !== false
  adminIdsText.value = (cfg.admin_user_ids || []).join(', ')
  allowedUserIdsText.value = (cfg.allowed_user_ids || []).join(', ')
  allowedChatIdsText.value = (cfg.allowed_chat_ids || []).join(', ')
  allowedModelsText.value = (cfg.allowed_models || []).join(', ')
}

watch(
  () => props.show,
  async (open) => {
    if (!open) return
    loading.value = true
    try {
      const cfg = await imageStudioAPI.getTelegramConfig()
      applyConfig(cfg)
    } catch (err: any) {
      appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
    } finally {
      loading.value = false
    }
  }
)

async function handleTest() {
  testing.value = true
  try {
    const res = await imageStudioAPI.testTelegramConnection({
      bot_token: form.bot_token.trim() || undefined,
      proxy_url: form.proxy_url.trim()
    })
    if (res.ok) {
      appStore.showSuccess(t('admin.imageStudio.telegram.testOk', { user: res.username ? '@' + res.username : res.first_name || '' }))
    } else {
      appStore.showError(res.error || t('common.unknownError'))
    }
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  } finally {
    testing.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const updated = await imageStudioAPI.updateTelegramConfig({
      enabled: form.enabled,
      ...(form.bot_token.trim() ? { bot_token: form.bot_token.trim() } : {}),
      proxy_url: form.proxy_url.trim(),
      public_base_url: form.public_base_url.trim(),
      admin_user_ids: parseIdList(adminIdsText.value),
      allowed_user_ids: parseIdList(allowedUserIdsText.value),
      allowed_chat_ids: parseIdList(allowedChatIdsText.value),
      allowed_group_ids: form.allowed_group_ids,
      allowed_models: parseModelList(allowedModelsText.value),
      default_group_id: form.default_group_id || 0,
      default_model: form.default_model.trim(),
      default_video_group_id: form.default_video_group_id || 0,
      default_video_model: form.default_video_model.trim(),
      allow_user_presets: form.allow_user_presets
    })
    applyConfig(updated)
    appStore.showSuccess(t('admin.imageStudio.telegram.saved'))
  } catch (err: any) {
    appStore.showError(err?.response?.data?.message || err?.message || t('common.unknownError'))
  } finally {
    saving.value = false
  }
}
</script>
