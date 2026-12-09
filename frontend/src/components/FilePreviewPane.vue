<script setup lang="ts">
import { computed, defineAsyncComponent, onUnmounted, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MLoadingIndicator } from '../m3'
import type { Material } from '../types'
import { downloadMaterialDirect } from '../utils/download'
import { canPreviewExt, formatBytes } from '../utils/format'
import DocxPreview from './office/DocxPreview.vue'
import LegacyOfficePreview from './office/LegacyOfficePreview.vue'
import PptxPreview from './office/PptxPreview.vue'
import SpreadsheetPreview from './office/SpreadsheetPreview.vue'

const PdfPreview = defineAsyncComponent(() => import('./pdf/PdfPreview.vue'))

const APP_TITLE = '理工猫娘聚集地'
const PREVIEW_SIZE_WARN_BYTES = 30 * 1024 * 1024

const props = defineProps<{
  material: Material
}>()

const loading = ref(false)
const contentLoading = ref(false)
const downloading = ref(false)
const error = ref('')
const previewUrl = ref('')
const textContent = ref('')
const officeBuffer = ref<ArrayBuffer | null>(null)
const largeFileConfirmed = ref(false)
const previousTitle = typeof document !== 'undefined' ? document.title : APP_TITLE
let loadSeq = 0

const ext = computed(() => (props.material.file_ext || '').toLowerCase().replace(/^\./, ''))
const isImage = computed(() => ['png', 'jpg', 'jpeg'].includes(ext.value))
const isPdf = computed(() => ext.value === 'pdf')
const isText = computed(() => ['md', 'txt'].includes(ext.value))
const isDocx = computed(() => ext.value === 'docx')
const isSpreadsheet = computed(() => ext.value === 'xlsx' || ext.value === 'xls')
const isPptx = computed(() => ext.value === 'pptx')
const isLegacyOffice = computed(() => ext.value === 'doc' || ext.value === 'ppt')
const isOffice = computed(
  () => isDocx.value || isSpreadsheet.value || isPptx.value || isLegacyOffice.value,
)
const needsLargeFileConfirm = computed(
  () =>
    (isOffice.value || isPdf.value) &&
    !largeFileConfirmed.value &&
    props.material.file_size > PREVIEW_SIZE_WARN_BYTES,
)

async function handleDownloadFallback() {
  if (downloading.value) return
  downloading.value = true
  try {
    await downloadMaterialDirect(props.material.id)
  } finally {
    downloading.value = false
  }
}

async function loadPreview(forceLarge = false) {
  const seq = ++loadSeq
  if (forceLarge) {
    largeFileConfirmed.value = true
  }
  error.value = ''
  previewUrl.value = ''
  textContent.value = ''
  officeBuffer.value = null
  contentLoading.value = false

  if (typeof document !== 'undefined') {
    document.title = `${props.material.file_name} · ${APP_TITLE}`
  }

  if (!canPreviewExt(ext.value)) {
    error.value = '该格式暂不支持浏览器在线预览，请直接下载查看'
    return
  }

  if (needsLargeFileConfirm.value) {
    return
  }

  loading.value = true
  try {
    const res = await apiRequest<{ preview_url: string }>(
      `/api/materials/${props.material.id}/preview`,
      { method: 'POST', cache: 'no-store' },
    )
    if (seq !== loadSeq) return
    previewUrl.value = res.preview_url

    if (isText.value) {
      const textRes = await fetch(res.preview_url)
      if (seq !== loadSeq) return
      if (!textRes.ok) throw new Error('读取文本内容失败')
      const content = await textRes.text()
      if (seq !== loadSeq) return
      textContent.value = content
    } else if (isOffice.value) {
      const binRes = await fetch(res.preview_url)
      if (seq !== loadSeq) return
      if (!binRes.ok) throw new Error('获取文档内容失败，请尝试直接下载查看')
      const buf = await binRes.arrayBuffer()
      if (seq !== loadSeq) return
      officeBuffer.value = buf
    } else if (isImage.value) {
      contentLoading.value = true
    }
  } catch (e) {
    if (seq !== loadSeq) return
    error.value = (e as Error).message || '加载在线预览失败'
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

watch(
  () => props.material.id,
  () => {
    largeFileConfirmed.value = false
    void loadPreview()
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
  <div class="flex min-h-0 flex-1 flex-col gap-3 px-4 py-3 sm:px-6">
    <MBanner
      v-if="material.is_outdated"
      tone="warning"
      icon="history"
      title="该资料已标记为「过时」"
    >
      该文件仍保留完整在线预览与下载功能，供参考对比使用。
      <template v-if="material.outdated_reason">
        过时说明：{{ material.outdated_reason }}
      </template>
    </MBanner>

    <div
      v-if="needsLargeFileConfirm"
      class="flex min-h-0 flex-1 flex-col items-center justify-center overflow-y-auto py-8"
    >
      <MBanner tone="warning" title="文件较大，建议确认后再在线预览" class="w-full max-w-xl">
        <p>
          当前 {{ ext.toUpperCase() }} 文件大小为 {{ formatBytes(material.file_size) }}，纯前端解析可能占用较多浏览器内存或耗时较长。
        </p>
        <template #actions>
          <MButton variant="filled" size="s" icon="download" :loading="downloading" @click="handleDownloadFallback">
            直接下载原文件
          </MButton>
          <MButton variant="tonal" size="s" icon="visibility" @click="loadPreview(true)">
            仍在浏览器预览
          </MButton>
        </template>
      </MBanner>
    </div>

    <div v-else-if="loading" class="flex flex-1 flex-col items-center justify-center gap-3 py-12">
      <MLoadingIndicator contained :size="48" label="正在获取预览内容..." />
      <p class="typescale-body-sm text-on-surface-variant">
        {{ isOffice ? '正在加载文档并在浏览器端解析...' : '正在生成限时安全预览链接...' }}
      </p>
    </div>

    <div v-else-if="error" class="flex min-h-0 flex-1 flex-col items-center justify-center overflow-y-auto py-8">
      <MBanner tone="warning" title="无法在线预览" class="w-full max-w-xl">
        {{ error }}
        <template #actions>
          <MButton variant="tonal" size="s" icon="refresh" @click="loadPreview(largeFileConfirmed)">
            重试预览
          </MButton>
          <MButton variant="filled" size="s" icon="download" :loading="downloading" @click="handleDownloadFallback">
            直接下载原文件
          </MButton>
        </template>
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

    <PdfPreview
      v-else-if="isPdf && previewUrl"
      :preview-url="previewUrl"
      :file-name="material.file_name"
      :file-size="material.file_size"
      :downloading="downloading"
      @download="handleDownloadFallback"
      @retry="loadPreview(largeFileConfirmed)"
    />

    <pre
      v-else-if="isText"
      class="min-h-0 flex-1 overflow-auto whitespace-pre-wrap break-words rounded-2xl border border-outline-variant bg-surface-container-low p-4 font-mono typescale-body-sm text-on-surface"
    >{{ textContent || '（文件内容为空）' }}</pre>

    <DocxPreview v-else-if="isDocx && officeBuffer" :buffer="officeBuffer" />

    <SpreadsheetPreview v-else-if="isSpreadsheet && officeBuffer" :buffer="officeBuffer" />

    <PptxPreview v-else-if="isPptx && officeBuffer" :buffer="officeBuffer" />

    <LegacyOfficePreview
      v-else-if="isLegacyOffice && officeBuffer"
      :buffer="officeBuffer"
      :ext="ext === 'doc' ? 'doc' : 'ppt'"
      :downloading="downloading"
      @download="handleDownloadFallback"
    />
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
