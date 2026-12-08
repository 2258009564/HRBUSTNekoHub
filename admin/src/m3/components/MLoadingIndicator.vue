<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  buildMorphedSvgPath,
  DETERMINATE_SHAPES,
  INDETERMINATE_SHAPES,
  M3E_FULL_ROTATION_MS,
  M3E_MORPH_INTERVAL_MS,
  M3E_QUARTER_ROTATION_DEG,
  solveMorphSpring,
} from '../loadingShapes'

/**
 * M3E LoadingIndicator / ContainedLoadingIndicator：
 * 严格遵循 Material Design 3 Expressive 规范：
 * - 不确定态：7 形状循环（SoftBurst -> Cookie9Sided -> Pentagon -> Pill -> Sunny -> Cookie4Sided -> Oval）
 *   每 650ms 经由欠阻尼弹簧（k=200, ζ=0.6）弹性形变并叠加 90° 步进旋转 + 4666ms 连续旋转。
 * - 确定态：传入 0~100 的 value，从 Circle 平滑形变至 SoftBurst。
 * - contained 变体：48dp 圆形 primaryContainer 底托，内部图形按 38/48 比例居中使用 onPrimaryContainer。
 * - 尊重 prefers-reduced-motion：收敛为平稳低速旋转，消除前庭刺激。
 */
const props = withDefaults(
  defineProps<{
    size?: number
    value?: number
    contained?: boolean
    color?: 'primary' | 'current'
    label?: string
  }>(),
  { size: 48, contained: false, color: 'primary', label: '加载中' },
)

const isDeterminate = computed(() => props.value !== undefined && Number.isFinite(props.value))
const clampedProgress = computed(() =>
  isDeterminate.value ? Math.min(1, Math.max(0, (props.value ?? 0) / 100)) : 0,
)

const rootRef = ref<HTMLElement | null>(null)
const pathD = ref(
  buildMorphedSvgPath(INDETERMINATE_SHAPES[0]!, INDETERMINATE_SHAPES[0]!, 0, 39.583),
)
const rotationDeg = ref(0)

const isReducedMotion = ref(false)
const isVisible = ref(true)
let rafId: number | null = null
let startTime = 0
let observer: IntersectionObserver | null = null
let motionQuery: MediaQueryList | null = null

const containerClass = computed(() => {
  if (props.contained) {
    return 'rounded-full bg-primary-container text-on-primary-container'
  }
  return props.color === 'current' ? 'text-current' : 'text-primary'
})

function updateDeterminateFrame() {
  const p = clampedProgress.value
  const from = DETERMINATE_SHAPES[0]!
  const to = DETERMINATE_SHAPES[1]!
  pathD.value = buildMorphedSvgPath(from, to, p, 39.583)
  rotationDeg.value = isReducedMotion.value ? 0 : p * 180
}

function updateIndeterminateFrame(now: number) {
  if (!startTime) startTime = now
  const elapsed = Math.max(0, now - startTime)

  if (isReducedMotion.value) {
    // 减弱动效模式：停用 650ms 弹性跳变与 90° 跃迁，改为柔和低速旋转 Cookie9Sided
    const steady = INDETERMINATE_SHAPES[1]!
    pathD.value = buildMorphedSvgPath(steady, steady, 0, 39.583)
    rotationDeg.value = ((elapsed % 6000) / 6000) * 360
    return
  }

  const totalSteps = Math.floor(elapsed / M3E_MORPH_INTERVAL_MS)
  const stepElapsedMs = elapsed - totalSteps * M3E_MORPH_INTERVAL_MS
  const springProgress = solveMorphSpring(stepElapsedMs / 1000)

  const count = INDETERMINATE_SHAPES.length
  const from = INDETERMINATE_SHAPES[totalSteps % count]!
  const to = INDETERMINATE_SHAPES[(totalSteps + 1) % count]!
  pathD.value = buildMorphedSvgPath(from, to, springProgress, 39.583)

  const linearDeg = ((elapsed % M3E_FULL_ROTATION_MS) / M3E_FULL_ROTATION_MS) * 360
  const quarterDeg = ((totalSteps + springProgress) * M3E_QUARTER_ROTATION_DEG) % 360
  rotationDeg.value = (linearDeg + quarterDeg) % 360
}

function stopLoop() {
  if (rafId !== null) {
    cancelAnimationFrame(rafId)
    rafId = null
  }
}

function tick(now: number) {
  if (isDeterminate.value || !isVisible.value || document.hidden) {
    stopLoop()
    return
  }
  updateIndeterminateFrame(now)
  rafId = requestAnimationFrame(tick)
}

function startLoopIfNeeded() {
  if (isDeterminate.value) {
    stopLoop()
    updateDeterminateFrame()
    return
  }
  if (!isVisible.value || document.hidden) {
    stopLoop()
    return
  }
  if (rafId === null) {
    rafId = requestAnimationFrame(tick)
  }
}

function onVisibilityChange() {
  if (document.hidden) stopLoop()
  else startLoopIfNeeded()
}

function onMotionChange(e: MediaQueryListEvent) {
  isReducedMotion.value = e.matches
  if (isDeterminate.value) updateDeterminateFrame()
}

watch([clampedProgress, isDeterminate], () => {
  startLoopIfNeeded()
})

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    isReducedMotion.value = motionQuery.matches
    motionQuery.addEventListener?.('change', onMotionChange)
  }

  if (typeof IntersectionObserver !== 'undefined' && rootRef.value) {
    observer = new IntersectionObserver(
      (entries) => {
        isVisible.value = entries[0]?.isIntersecting ?? true
        startLoopIfNeeded()
      },
      { threshold: 0.01 },
    )
    observer.observe(rootRef.value)
  }

  document.addEventListener('visibilitychange', onVisibilityChange)
  startLoopIfNeeded()
})

onUnmounted(() => {
  stopLoop()
  observer?.disconnect()
  observer = null
  motionQuery?.removeEventListener?.('change', onMotionChange)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <span
    ref="rootRef"
    :class="['inline-flex shrink-0 items-center justify-center select-none', containerClass]"
    :style="{ width: `${size}px`, height: `${size}px` }"
    role="progressbar"
    :aria-label="label"
    :aria-valuenow="isDeterminate ? Math.round(clampedProgress * 100) : undefined"
    :aria-valuemin="isDeterminate ? 0 : undefined"
    :aria-valuemax="isDeterminate ? 100 : undefined"
  >
    <svg
      :width="size"
      :height="size"
      viewBox="-50 -50 100 100"
      aria-hidden="true"
      class="block overflow-visible"
    >
      <g :transform="`rotate(${rotationDeg.toFixed(2)})`">
        <path :d="pathD" fill="currentColor" />
      </g>
    </svg>
  </span>
</template>
