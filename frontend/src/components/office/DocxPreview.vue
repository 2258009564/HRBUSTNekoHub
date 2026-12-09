<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { MBanner, MLoadingIndicator } from '../../m3'

const props = defineProps<{
  buffer: ArrayBuffer
}>()

const containerRef = ref<HTMLElement | null>(null)
const rendering = ref(true)
const renderError = ref('')

async function renderDocx() {
  if (!containerRef.value) return
  rendering.value = true
  renderError.value = ''
  containerRef.value.innerHTML = ''
  try {
    const { renderAsync } = await import('docx-preview')
    await nextTick()
    if (!containerRef.value) return
    await renderAsync(props.buffer, containerRef.value, undefined, {
      className: 'nekohub-docx',
      inWrapper: true,
      ignoreWidth: false,
      ignoreHeight: false,
      breakPages: true,
      useBase64URL: true,
    })
  } catch (e) {
    renderError.value = (e as Error).message || '解析 Word 文档失败，请下载后查看'
  } finally {
    rendering.value = false
  }
}

watch(
  () => props.buffer,
  () => {
    void renderDocx()
  },
)

onMounted(() => {
  void renderDocx()
})
</script>

<template>
  <div class="relative flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border border-outline-variant bg-surface-container">
    <div
      v-if="rendering"
      class="flex flex-1 flex-col items-center justify-center gap-3 py-12"
    >
      <MLoadingIndicator contained :size="48" label="正在渲染 Word 文档..." />
      <p class="typescale-body-sm text-on-surface-variant">正在解析并排版 Word 文档...</p>
    </div>

    <div v-else-if="renderError" class="flex flex-1 items-center justify-center p-6">
      <MBanner tone="warning" title="Word 预览失败" class="w-full max-w-xl">
        {{ renderError }}
      </MBanner>
    </div>

    <div
      v-show="!rendering && !renderError"
      class="docx-scroll min-h-0 flex-1 overflow-auto p-3 sm:p-5"
    >
      <div ref="containerRef" class="docx-stage mx-auto" />
    </div>
  </div>
</template>

<style scoped>
.docx-stage :deep(.nekohub-docx-wrapper) {
  background: transparent;
  padding: 0;
}

.docx-stage :deep(section.nekohub-docx) {
  max-width: 100%;
  margin-bottom: 16px;
  border-radius: 12px;
  background: #ffffff;
  color: #1f2937;
  box-shadow: 0 2px 10px rgb(0 0 0 / 0.08);
  overflow-x: auto;
}

.docx-stage :deep(table) {
  max-width: 100%;
}

.docx-stage :deep(img) {
  max-width: 100%;
  height: auto;
}
</style>
