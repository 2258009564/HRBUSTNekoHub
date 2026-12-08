<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MDialog, MProgressCircular, MTag } from '../m3'
import type { Material } from '../types'
import { canPreviewExt, formatBytes } from '../utils/format'

const props = defineProps<{
  open: boolean
  material: Material | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  download: [material: Material]
}>()

const loading = ref(false)
const error = ref('')
const previewUrl = ref('')
const textContent = ref('')

const ext = computed(() => (props.material?.file_ext || '').toLowerCase().replace(/^\./, ''))
const isImage = computed(() => ['png', 'jpg', 'jpeg'].includes(ext.value))
const isPdf = computed(() => ext.value === 'pdf')
const isText = computed(() => ['md', 'txt'].includes(ext.value))

async function loadPreview() {
  if (!props.open || !props.material) return
  error.value = ''
  previewUrl.value = ''
  textContent.value = ''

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
    }
  } catch (e) {
    error.value = (e as Error).message || '加载在线预览失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.open, props.material?.id],
  () => {
    if (props.open && props.material) loadPreview()
  },
)
</script>

<template>
  <MDialog
    :open="open"
    size="lg"
    :title="material ? `在线预览 · ${material.title}` : '在线预览'"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="material" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-surface-container-low px-3 py-2">
        <div class="flex min-w-0 flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant">
          <MTag :label="ext.toUpperCase()" tone="primary" class="shrink-0" />
          <span class="min-w-0 break-all font-medium text-on-surface">{{ material.file_name }}</span>
          <span class="shrink-0">· {{ formatBytes(material.file_size) }}</span>
        </div>
        <MButton
          variant="tonal"
          size="xs"
          icon="download"
          @click="emit('download', material)"
        >
          下载原文件
        </MButton>
      </div>

      <div v-if="loading" class="flex h-72 flex-col items-center justify-center gap-3">
        <MProgressCircular indeterminate />
        <p class="typescale-body-sm text-on-surface-variant">正在生成限时安全预览链接...</p>
      </div>

      <MBanner v-else-if="error" tone="warning" title="无法在线预览">
        {{ error }}
      </MBanner>

      <div v-else-if="isImage && previewUrl" class="flex max-h-[65dvh] justify-center overflow-auto rounded-xl bg-surface-container p-2">
        <img :src="previewUrl" :alt="material.title" class="max-h-[62dvh] max-w-full rounded-lg object-contain" />
      </div>

      <div v-else-if="isPdf && previewUrl" class="overflow-hidden rounded-xl border border-outline-variant">
        <iframe
          :src="previewUrl"
          title="PDF 在线预览"
          class="h-[65dvh] w-full bg-surface"
        />
      </div>

      <pre
        v-else-if="isText"
        class="max-h-[65dvh] overflow-auto whitespace-pre-wrap break-words rounded-xl border border-outline-variant bg-surface-container-low p-4 font-mono typescale-body-sm text-on-surface"
      >{{ textContent || '（文件内容为空）' }}</pre>
    </div>

    <template #actions>
      <MButton variant="text" @click="emit('update:open', false)">关闭</MButton>
    </template>
  </MDialog>
</template>
