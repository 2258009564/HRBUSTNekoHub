<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MLoadingIndicator } from '../m3'
import type { Material } from '../types'
import { canPreviewExt } from '../utils/format'

const APP_TITLE = '理工猫娘聚集地'

const props = defineProps<{
  material: Material
}>()

const loading = ref(false)
const contentLoading = ref(false)
const error = ref('')
const previewUrl = ref('')
const textContent = ref('')
const previousTitle = typeof document !== 'undefined' ? document.title : APP_TITLE

const ext = computed(() => (props.material.file_ext || '').toLowerCase().replace(/^\./, ''))
const isImage = computed(() => ['png', 'jpg', 'jpeg'].includes(ext.value))
const isPdf = computed(() => ext.value === 'pdf')
const isText = computed(() => ['md', 'txt'].includes(ext.value))

async function loadPreview() {
  error.value = ''
  previewUrl.value = ''
  textContent.value = ''
  contentLoading.value = false

  if (typeof document !== 'undefined') {
    document.title = `${props.material.file_name} · ${APP_TITLE}`
  }

  if (!canPreviewExt(ext.value)) {
    error.value = '该格式暂不支持浏览器在线预览，请直接下载查看'
    return
  }

  loading.value = true
  try {
    const res = await apiRequest<{ preview_url: string }>(
      `/api/materials/${props.material.id}/preview`,
      { method: 'POST', cache: 'no-store' },
    )
    previewUrl.value = res.preview_url

    if (isText.value) {
      const textRes = await fetch(res.preview_url)
      if (!textRes.ok) throw new Error('读取文本内容失败')
      textContent.value = await textRes.text()
    } else if (isImage.value || isPdf.value) {
      contentLoading.value = true
    }
  } catch (e) {
    error.value = (e as Error).message || '加载在线预览失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.material.id,
  () => {
    loadPreview()
  },
  { immediate: true },
)

onUnmounted(() => {
  if (typeof document !== 'undefined') {
    document.title = previousTitle
  }
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col px-4 py-3 sm:px-6">
    <div v-if="loading" class="flex flex-1 flex-col items-center justify-center gap-3 py-12">
      <MLoadingIndicator contained :size="48" label="正在生成限时安全预览链接..." />
      <p class="typescale-body-sm text-on-surface-variant">正在生成限时安全预览链接...</p>
    </div>

    <div v-else-if="error" class="flex flex-1 flex-col items-center justify-center py-8">
      <MBanner tone="warning" title="无法在线预览" class="w-full max-w-xl">
        {{ error }}
      </MBanner>
    </div>

    <div
      v-else-if="isImage && previewUrl"
      class="relative flex min-h-0 flex-1 items-center justify-center overflow-auto rounded-2xl bg-surface-container p-3"
    >
      <Transition name="preview-fade">
        <div
          v-if="contentLoading"
          class="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-3 bg-surface-container/80"
        >
          <MLoadingIndicator contained :size="48" label="正在加载图片..." />
          <p class="typescale-body-sm text-on-surface-variant">正在加载图片...</p>
        </div>
      </Transition>
      <img
        :src="previewUrl"
        :alt="material.file_name || material.title || '图片预览'"
        class="max-h-full max-w-full rounded-xl object-contain"
        @load="contentLoading = false"
        @error="contentLoading = false"
      />
    </div>

    <div
      v-else-if="isPdf && previewUrl"
      class="relative flex min-h-0 flex-1 overflow-hidden rounded-2xl border border-outline-variant bg-surface"
    >
      <Transition name="preview-fade">
        <div
          v-if="contentLoading"
          class="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-3 bg-surface/85"
        >
          <MLoadingIndicator contained :size="48" label="正在加载 PDF 文档..." />
          <p class="typescale-body-sm text-on-surface-variant">正在加载 PDF 文档...</p>
        </div>
      </Transition>
      <iframe
        :src="previewUrl"
        :title="material.file_name || 'PDF 在线预览'"
        class="h-full min-h-[75dvh] w-full flex-1 bg-surface"
        @load="contentLoading = false"
        @error="contentLoading = false"
      />
    </div>

    <pre
      v-else-if="isText"
      class="min-h-0 flex-1 overflow-auto whitespace-pre-wrap break-words rounded-2xl border border-outline-variant bg-surface-container-low p-4 font-mono typescale-body-sm text-on-surface"
    >{{ textContent || '（文件内容为空）' }}</pre>
  </div>
</template>

<style scoped>
.preview-fade-enter-active,
.preview-fade-leave-active {
  transition: opacity var(--md-sys-motion-spring-effects-default-duration, 230ms)
    var(--md-sys-motion-spring-effects-default, ease-out);
}
.preview-fade-enter-from,
.preview-fade-leave-to {
  opacity: 0;
}
</style>
