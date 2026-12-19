<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <ModelPlazaContent :mode="mode" :response="data" :loading="loading" :error="loadFailed" embedded />
  </AppLayout>

  <!-- 独立形态:共享顶部导航条 + 页脚 -->
  <div v-else class="flex min-h-screen flex-col bg-[#f8fafc] text-gray-900 dark:bg-[#050811] dark:text-white">
    <PlazaNavBar />
    <main
      class="mx-auto w-full flex-1 px-4 py-6 sm:px-6 lg:px-8 lg:py-8"
      :class="mode === 'v2' ? 'max-w-[1600px]' : 'max-w-7xl'"
    >
      <ModelPlazaContent :mode="mode" :response="data" :loading="loading" :error="loadFailed" :initial-platform="initialPlatform" />
    </main>
    <footer class="border-t border-gray-200/80 px-4 py-6 text-sm text-gray-500 dark:border-dark-800 dark:text-dark-400 sm:px-6 lg:px-8">
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <div class="flex flex-wrap items-center gap-4">
          <RouterLink to="/home" class="transition-colors hover:text-gray-900 dark:hover:text-white">
            {{ t('home.nav.home') }}
          </RouterLink>
          <RouterLink to="/key-usage" class="transition-colors hover:text-gray-900 dark:hover:text-white">
            {{ t('home.nav.keyUsage') }}
          </RouterLink>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

// embedded=1 但未登录(如转发的链接)自动降级为独立形态。
const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)
const initialPlatform = computed(() => {
  const raw = route.query.platform
  return typeof raw === 'string' && raw.trim() ? raw.trim() : 'all'
})
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const currentYear = computed(() => new Date().getFullYear())

const data = ref<ModelPlazaResponse | null>(null)
const mode = computed(() => (data.value?.mode ?? appStore.cachedPublicSettings?.model_plaza_mode) === 'v2' ? 'v2' : 'v1')
const loading = ref(true)
const loadFailed = ref(false)

onMounted(async () => {
  // 独立形态导航条需要站点名/Logo;有 __APP_CONFIG__ 注入时同步命中缓存。
  void appStore.fetchPublicSettings()
  try {
    data.value = await getModelPlaza()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
})
</script>
