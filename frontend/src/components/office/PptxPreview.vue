<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { MBanner, MLoadingIndicator, MSegmentedButton } from '../../m3'

const props = defineProps<{
  buffer: ArrayBuffer
}>()

const stageWrapRef = ref<HTMLElement | null>(null)
const containerRef = ref<HTMLElement | null>(null)
const loading = ref(true)
const renderError = ref('')
const mode = ref<'list' | 'slide'>('list')
const slideCount = ref(0)

const modeOptions = [
  { value: 'list', label: '连续滚动' },
  { value: 'slide', label: '逐页放映' },
]

let previewerInstance: { destroy?: () => void } | null = null
let resizeObserver: ResizeObserver | null = null
let lastWidth = 0

function destroyPreviewer() {
  try {
    previewerInstance?.destroy?.()
  } catch {
    // ignore cleanup errors
  }
  previewerInstance = null
  if (containerRef.value) {
    containerRef.value.innerHTML = ''
  }
}

async function renderPptx() {
  if (!containerRef.value || !stageWrapRef.value) return
  loading.value = true
  renderError.value = ''
  destroyPreviewer()

  try {
    const { init } = await import('pptx-preview')
    await nextTick()
    if (!containerRef.value || !stageWrapRef.value) return
    const measured = Math.max(320, Math.min(1024, stageWrapRef.value.clientWidth - 24))
    lastWidth = measured
    const height = Math.round((measured * 9) / 16)
    const previewer = init(containerRef.value, {
      width: measured,
      height,
      mode: mode.value,
    })
    previewerInstance = previewer
    await previewer.preview(props.buffer)
    slideCount.value = previewer.slideCount || 0
  } catch (e) {
    renderError.value = (e as Error).message || '解析 PPTX 演示文稿失败，请下载后查看'
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.buffer, mode.value],
  () => {
    void renderPptx()
  },
)

onMounted(() => {
  if (stageWrapRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (!stageWrapRef.value || loading.value) return
      const nextWidth = Math.max(320, Math.min(1024, stageWrapRef.value.clientWidth - 24))
      if (Math.abs(nextWidth - lastWidth) > 48) {
        void renderPptx()
      }
    })
    resizeObserver.observe(stageWrapRef.value)
  }
  void renderPptx()
})

onUnmounted(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  destroyPreviewer()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-hidden rounded-2xl border border-outline-variant bg-surface-container p-3 sm:p-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <MSegmentedButton
        :model-value="mode"
        :items="modeOptions"
        density="compact"
        aria-label="幻灯片预览模式"
        @update:model-value="mode = $event as 'list' | 'slide'"
      />
      <span v-if="slideCount > 0" class="typescale-label-sm tabular-nums text-on-surface-variant">
        共 {{ slideCount }} 页幻灯片
      </span>
    </div>

    <div v-if="loading" class="flex flex-1 flex-col items-center justify-center gap-3 py-12">
      <MLoadingIndicator contained :size="48" label="正在解析 PPTX 幻灯片..." />
      <p class="typescale-body-sm text-on-surface-variant">正在解析演示文稿页面...</p>
    </div>

    <div v-else-if="renderError" class="flex flex-1 items-center justify-center p-4">
      <MBanner tone="warning" title="PPTX 预览失败" class="w-full max-w-xl">
        {{ renderError }}
      </MBanner>
    </div>

    <div
      v-show="!loading && !renderError"
      ref="stageWrapRef"
      class="min-h-0 flex-1 overflow-auto rounded-xl bg-surface-container-low p-3"
    >
      <div ref="containerRef" class="pptx-stage mx-auto flex flex-col items-center" />
    </div>
  </div>
</template>

<style scoped>
.pptx-stage :deep(.pptx-preview-wrapper) {
  max-width: 100%;
  background: transparent;
}
</style>
