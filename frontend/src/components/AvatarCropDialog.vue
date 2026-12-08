<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { MButton, MDialog, MIconButton, MSlider } from '../m3'
import type { AvatarCropRect } from '../utils/imageCompress'

const props = withDefaults(
  defineProps<{
    open: boolean
    file: File | null
    uploading?: boolean
  }>(),
  { uploading: false },
)

const emit = defineEmits<{
  'update:open': [value: boolean]
  confirm: [crop: AvatarCropRect]
}>()

const stageRef = ref<HTMLElement | null>(null)
const stageSize = ref(280)
const previewUrl = ref('')
const natW = ref(0)
const natH = ref(0)
const imageReady = ref(false)
const imageError = ref('')

const zoomPercent = ref(100)
const sx = ref(0)
const sy = ref(0)
const dragging = ref(false)
const liveStatus = ref('')

let activeObjectUrl = ''
let dragStartX = 0
let dragStartY = 0
let dragStartSx = 0
let dragStartSy = 0
let resizeObserver: ResizeObserver | null = null

const baseCropSize = computed(() => Math.max(1, Math.min(natW.value, natH.value)))
const zoom = computed(() => Math.min(4, Math.max(1, zoomPercent.value / 100)))
const cropSize = computed(() => baseCropSize.value / zoom.value)
const displayScale = computed(() => stageSize.value / cropSize.value)

const imgStyle = computed(() => {
  if (!imageReady.value || natW.value <= 0 || natH.value <= 0) return undefined
  const scale = displayScale.value
  return {
    width: `${natW.value * scale}px`,
    height: `${natH.value * scale}px`,
    transform: `translate3d(${-sx.value * scale}px, ${-sy.value * scale}px, 0)`,
  }
})

function clampOffsets(rawSx: number, rawSy: number, size: number) {
  const maxX = Math.max(0, natW.value - size)
  const maxY = Math.max(0, natH.value - size)
  return {
    x: Math.max(0, Math.min(maxX, rawSx)),
    y: Math.max(0, Math.min(maxY, rawSy)),
  }
}

function resetCrop() {
  zoomPercent.value = 100
  if (natW.value <= 0 || natH.value <= 0) {
    sx.value = 0
    sy.value = 0
    return
  }
  const base = Math.min(natW.value, natH.value)
  sx.value = (natW.value - base) / 2
  sy.value = (natH.value - base) / 2
  liveStatus.value = '已重置为居中 1:1 裁剪'
}

function setZoomPercent(nextRaw: number) {
  const next = Math.min(400, Math.max(100, Math.round(nextRaw)))
  if (!imageReady.value) {
    zoomPercent.value = next
    return
  }
  const oldSize = cropSize.value
  const cx = sx.value + oldSize / 2
  const cy = sy.value + oldSize / 2
  zoomPercent.value = next
  const newSize = baseCropSize.value / (next / 100)
  const clamped = clampOffsets(cx - newSize / 2, cy - newSize / 2, newSize)
  sx.value = clamped.x
  sy.value = clamped.y
}

function nudgeCrop(dxUnits: number, dyUnits: number) {
  if (!imageReady.value) return
  const step = Math.max(4, cropSize.value * 0.05)
  const clamped = clampOffsets(sx.value + dxUnits * step, sy.value + dyUnits * step, cropSize.value)
  sx.value = clamped.x
  sy.value = clamped.y
}

function cleanupPreview() {
  if (activeObjectUrl) {
    URL.revokeObjectURL(activeObjectUrl)
    activeObjectUrl = ''
  }
  previewUrl.value = ''
  imageReady.value = false
  imageError.value = ''
  natW.value = 0
  natH.value = 0
  dragging.value = false
}

function measureStage() {
  if (!stageRef.value) return
  const rect = stageRef.value.getBoundingClientRect()
  if (rect.width > 0) {
    stageSize.value = rect.width
  }
}

function setupResizeObserver() {
  resizeObserver?.disconnect()
  resizeObserver = null
  if (!stageRef.value || typeof ResizeObserver === 'undefined') return
  resizeObserver = new ResizeObserver(() => measureStage())
  resizeObserver.observe(stageRef.value)
}

watch(
  () => [props.open, props.file] as const,
  async ([open, file]) => {
    cleanupPreview()
    if (!open || !file) {
      resizeObserver?.disconnect()
      resizeObserver = null
      return
    }
    const url = URL.createObjectURL(file)
    activeObjectUrl = url
    previewUrl.value = url
    await nextTick()
    measureStage()
    setupResizeObserver()
  },
  { immediate: true },
)

function onImageLoad(event: Event) {
  const img = event.target as HTMLImageElement
  natW.value = img.naturalWidth
  natH.value = img.naturalHeight
  if (natW.value <= 0 || natH.value <= 0) {
    imageError.value = '无法读取图片尺寸，请更换图片'
    return
  }
  imageReady.value = true
  resetCrop()
}

function onImageError() {
  imageError.value = '无法解析所选图片，请更换图片重试'
  imageReady.value = false
}

function onPointerDown(event: PointerEvent) {
  if (!imageReady.value || props.uploading) return
  if (event.pointerType === 'mouse' && event.button !== 0) return
  const el = event.currentTarget as HTMLElement | null
  el?.setPointerCapture?.(event.pointerId)
  dragStartX = event.clientX
  dragStartY = event.clientY
  dragStartSx = sx.value
  dragStartSy = sy.value
  dragging.value = true
}

function onPointerMove(event: PointerEvent) {
  if (!dragging.value || !imageReady.value) return
  const el = event.currentTarget as HTMLElement | null
  if (el && el.hasPointerCapture && !el.hasPointerCapture(event.pointerId)) return
  const dx = event.clientX - dragStartX
  const dy = event.clientY - dragStartY
  const scale = displayScale.value || 1
  const clamped = clampOffsets(dragStartSx - dx / scale, dragStartSy - dy / scale, cropSize.value)
  sx.value = clamped.x
  sy.value = clamped.y
}

function onLostPointerCapture() {
  dragging.value = false
}

function onWheel(event: WheelEvent) {
  if (!imageReady.value || props.uploading) return
  const delta = event.deltaY < 0 ? 12 : -12
  setZoomPercent(zoomPercent.value + delta)
}

function onStageKeyDown(event: KeyboardEvent) {
  if (!imageReady.value || props.uploading) return
  switch (event.key) {
    case 'ArrowLeft':
      event.preventDefault()
      nudgeCrop(-1, 0)
      break
    case 'ArrowRight':
      event.preventDefault()
      nudgeCrop(1, 0)
      break
    case 'ArrowUp':
      event.preventDefault()
      nudgeCrop(0, -1)
      break
    case 'ArrowDown':
      event.preventDefault()
      nudgeCrop(0, 1)
      break
    case '+':
    case '=':
      event.preventDefault()
      setZoomPercent(zoomPercent.value + 10)
      break
    case '-':
    case '_':
      event.preventDefault()
      setZoomPercent(zoomPercent.value - 10)
      break
    case 'Home':
    case '0':
      event.preventDefault()
      resetCrop()
      break
  }
}

function confirmCrop() {
  if (!imageReady.value || props.uploading) return
  emit('confirm', {
    sx: sx.value,
    sy: sy.value,
    size: cropSize.value,
  })
}

onUnmounted(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  cleanupPreview()
})
</script>

<template>
  <MDialog
    :open="open"
    title="截取 1:1 头像"
    size="sm"
    :dismissible="!uploading"
    :show-close="!uploading"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-4">
      <div
        ref="stageRef"
        tabindex="0"
        role="application"
        aria-label="1:1 头像裁剪框。可拖动调整位置，滚轮缩放，或使用方向键移动、加减键缩放"
        :class="[
          'crop-checkerboard relative mx-auto aspect-square w-full max-w-[300px] overflow-hidden rounded-2xl border border-outline-variant focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary [-webkit-user-select:none] select-none touch-none',
          dragging ? 'cursor-grabbing' : 'cursor-grab',
        ]"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @lostpointercapture="onLostPointerCapture"
        @pointercancel="onLostPointerCapture"
        @wheel.prevent="onWheel"
        @keydown="onStageKeyDown"
      >
        <img
          v-if="previewUrl && !imageError"
          :src="previewUrl"
          alt="待裁剪头像预览"
          draggable="false"
          class="pointer-events-none block max-h-none max-w-none select-none"
          :style="imgStyle"
          @load="onImageLoad"
          @error="onImageError"
        />

        <!-- 1:1 裁剪引导与圆形头像安全范围提示 -->
        <div
          v-if="imageReady"
          aria-hidden="true"
          class="pointer-events-none absolute inset-0"
        >
          <div class="absolute inset-0 rounded-full border border-dashed border-white/80 shadow-[0_0_0_999px_rgb(0_0_0/0.22)]" />
          <div class="absolute inset-x-0 top-1/3 h-px bg-white/25" />
          <div class="absolute inset-x-0 top-2/3 h-px bg-white/25" />
          <div class="absolute inset-y-0 left-1/3 w-px bg-white/25" />
          <div class="absolute inset-y-0 left-2/3 w-px bg-white/25" />
        </div>

        <div
          v-if="imageError"
          class="flex h-full w-full items-center justify-center p-4 text-center typescale-body-sm text-error"
        >
          {{ imageError }}
        </div>
      </div>

      <div class="space-y-2">
        <div class="flex items-end gap-2">
          <MIconButton
            icon="remove"
            size="xs"
            aria-label="缩小"
            :disabled="uploading || !imageReady || zoomPercent <= 100"
            @click="setZoomPercent(zoomPercent - 10)"
          />
          <MSlider
            class="flex-1"
            :model-value="zoomPercent"
            :min="100"
            :max="400"
            :step="2"
            label="缩放"
            :display-value="`${zoomPercent}%`"
            :value-text="`缩放 ${zoomPercent}%`"
            :disabled="uploading || !imageReady"
            @update:model-value="setZoomPercent($event)"
          />
          <MIconButton
            icon="add"
            size="xs"
            aria-label="放大"
            :disabled="uploading || !imageReady || zoomPercent >= 400"
            @click="setZoomPercent(zoomPercent + 10)"
          />
        </div>

        <div class="flex items-center justify-between gap-2">
          <p class="typescale-label-sm text-on-surface-variant">
            拖动或方向键调整区域，虚线圆内为头像显示范围
          </p>
          <MButton
            variant="text"
            size="xs"
            icon="refresh"
            :disabled="uploading || !imageReady"
            @click="resetCrop"
          >
            重置
          </MButton>
        </div>
      </div>

      <div class="sr-only" aria-live="polite">{{ liveStatus }}</div>
    </div>

    <template #actions>
      <MButton variant="text" :disabled="uploading" @click="emit('update:open', false)">
        取消
      </MButton>
      <MButton
        variant="filled"
        :loading="uploading"
        :disabled="!imageReady"
        @click="confirmCrop"
      >
        裁剪并上传
      </MButton>
    </template>
  </MDialog>
</template>

<style scoped>
.crop-checkerboard {
  background-color: var(--md-sys-color-surface-container-low);
  background-image:
    linear-gradient(45deg, rgb(128 128 128 / 0.14) 25%, transparent 25%),
    linear-gradient(-45deg, rgb(128 128 128 / 0.14) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgb(128 128 128 / 0.14) 75%),
    linear-gradient(-45deg, transparent 75%, rgb(128 128 128 / 0.14) 75%);
  background-size: 16px 16px;
  background-position:
    0 0,
    0 8px,
    8px -8px,
    -8px 0;
}
</style>
