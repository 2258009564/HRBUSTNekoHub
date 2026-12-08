<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'

/**
 * M3 / M3E 线性进度条：
 * - variant="linear"：标准 4dp 轨道 + 双段交错不确定态动画
 * - variant="wavy"：严格遵循 M3E LinearWavyProgressIndicator 规范：
 *   4dp 圆角波浪激活段（振幅 3dp，波长 40dp/20dp） + 4dp 间隙 + 平直 4dp 轨道 + 末端 4dp 停止圆点
 */
const props = withDefaults(
  defineProps<{
    value?: number
    indeterminate?: boolean
    variant?: 'linear' | 'wavy'
    height?: number
    ariaLabel?: string
  }>(),
  { value: 0, indeterminate: false, variant: 'linear', height: 12, ariaLabel: '进度' },
)

const clamped = computed(() => Math.min(100, Math.max(0, props.value)))
const fraction = computed(() => clamped.value / 100)

const wavyHostRef = ref<HTMLElement | null>(null)
const containerWidth = ref(320)
const phase = ref(0)
const reducedMotion = ref(false)

let resizeObserver: ResizeObserver | null = null
let rafId: number | null = null
let lastTs = 0
let motionMedia: MediaQueryList | null = null

const strokeWidth = 4
const pad = 2
const cy = computed(() => props.height / 2)

// 确定态在接近 0% 或 100% 时平滑收拢波幅（对齐 WavyProgressIndicatorDefaults.indicatorAmplitude）
const amplitude = computed(() => {
  if (reducedMotion.value) return 0
  if (props.indeterminate) return 3
  const f = fraction.value
  if (f <= 0.02 || f >= 0.995) return 0
  const edgeFade = Math.min(1, f / 0.1, (1 - f) / 0.08)
  return 3 * edgeFade
})

const activeEndX = computed(() => {
  const usable = Math.max(0, containerWidth.value - pad * 2)
  return pad + usable * fraction.value
})

const trackStartX = computed(() => {
  if (props.indeterminate) return pad
  if (fraction.value <= 0) return pad
  return Math.min(containerWidth.value - pad, activeEndX.value + 6)
})

const showActive = computed(() => props.indeterminate || fraction.value > 0.005)
const showTrack = computed(() => !props.indeterminate && trackStartX.value < containerWidth.value - pad - 1)
const showStopDot = computed(() => !props.indeterminate && fraction.value < 0.995)

const activeWavePath = computed(() => {
  const w = containerWidth.value
  const yCenter = cy.value
  const amp = amplitude.value

  if (props.indeterminate) {
    // 波长 20px，连续平移波浪
    const wavelength = 20
    const startX = pad
    const endX = Math.max(pad, w - pad)
    const pts: string[] = []
    for (let x = startX; x <= endX; x += 2) {
      const y = yCenter + amp * Math.sin(((x - phase.value) / wavelength) * Math.PI * 2)
      pts.push(`${x.toFixed(1)} ${y.toFixed(2)}`)
    }
    const yEnd = yCenter + amp * Math.sin(((endX - phase.value) / wavelength) * Math.PI * 2)
    pts.push(`${endX.toFixed(1)} ${yEnd.toFixed(2)}`)
    return `M ${pts.join(' L ')}`
  }

  const startX = pad
  const endX = Math.max(startX, activeEndX.value)
  if (endX - startX < 1) {
    return `M ${startX} ${yCenter} L ${startX} ${yCenter}`
  }
  if (amp <= 0.05) {
    return `M ${startX} ${yCenter} L ${endX.toFixed(1)} ${yCenter}`
  }
  const wavelength = 40
  const pts: string[] = []
  for (let x = startX; x <= endX; x += 2) {
    const y = yCenter + amp * Math.sin(((x - phase.value) / wavelength) * Math.PI * 2)
    pts.push(`${x.toFixed(1)} ${y.toFixed(2)}`)
  }
  const yEnd = yCenter + amp * Math.sin(((endX - phase.value) / wavelength) * Math.PI * 2)
  pts.push(`${endX.toFixed(1)} ${yEnd.toFixed(2)}`)
  return `M ${pts.join(' L ')}`
})

function stopWaveRaf() {
  if (rafId !== null) {
    cancelAnimationFrame(rafId)
    rafId = null
    lastTs = 0
  }
}

function stepWave(ts: number) {
  const shouldAnimate =
    props.variant === 'wavy' &&
    !reducedMotion.value &&
    !document.hidden &&
    (props.indeterminate || (fraction.value > 0.01 && fraction.value < 0.995))
  if (!shouldAnimate) {
    stopWaveRaf()
    return
  }
  if (lastTs) {
    const dt = (ts - lastTs) / 1000
    const speed = props.indeterminate ? 24 : 20 // px/s
    phase.value = (phase.value + dt * speed) % 400
  }
  lastTs = ts
  rafId = requestAnimationFrame(stepWave)
}

function syncWaveLoop() {
  if (
    props.variant === 'wavy' &&
    !reducedMotion.value &&
    !document.hidden &&
    (props.indeterminate || (fraction.value > 0.01 && fraction.value < 0.995))
  ) {
    if (rafId === null) rafId = requestAnimationFrame(stepWave)
  } else {
    stopWaveRaf()
  }
}

function onMotionChange(e: MediaQueryListEvent) {
  reducedMotion.value = e.matches
  syncWaveLoop()
}

function onVisibilityChange() {
  if (document.hidden) stopWaveRaf()
  else syncWaveLoop()
}

watch([() => props.variant, () => props.indeterminate, fraction], () => {
  syncWaveLoop()
})

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    motionMedia = window.matchMedia('(prefers-reduced-motion: reduce)')
    reducedMotion.value = motionMedia.matches
    motionMedia.addEventListener?.('change', onMotionChange)
  }
  if (wavyHostRef.value && typeof ResizeObserver !== 'undefined') {
    containerWidth.value = wavyHostRef.value.clientWidth || 320
    resizeObserver = new ResizeObserver((entries) => {
      const w = entries[0]?.contentRect.width
      if (w && w > 0) containerWidth.value = w
    })
    resizeObserver.observe(wavyHostRef.value)
  }
  document.addEventListener('visibilitychange', onVisibilityChange)
  syncWaveLoop()
})

onUnmounted(() => {
  stopWaveRaf()
  resizeObserver?.disconnect()
  resizeObserver = null
  motionMedia?.removeEventListener?.('change', onMotionChange)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <div
    v-if="variant === 'linear'"
    role="progressbar"
    :aria-label="ariaLabel"
    :aria-valuenow="indeterminate ? undefined : clamped"
    :aria-valuemin="0"
    :aria-valuemax="100"
    class="relative h-1 w-full overflow-hidden rounded-full bg-secondary-container"
  >
    <template v-if="indeterminate">
      <div class="m3-animate-linear-primary absolute inset-y-0 left-0 w-full rounded-full bg-primary" />
      <div class="m3-animate-linear-secondary absolute inset-y-0 left-0 w-full rounded-full bg-primary" />
    </template>
    <div
      v-else
      class="h-full rounded-full bg-primary transition-[width] spring-effects-default"
      :style="{ width: `${clamped}%` }"
    />
  </div>

  <div
    v-else
    ref="wavyHostRef"
    role="progressbar"
    :aria-label="ariaLabel"
    :aria-valuenow="indeterminate ? undefined : clamped"
    :aria-valuemin="0"
    :aria-valuemax="100"
    class="relative w-full"
    :style="{ height: `${height}px` }"
  >
    <svg
      class="block h-full w-full overflow-visible"
      :viewBox="`0 0 ${containerWidth} ${height}`"
      aria-hidden="true"
    >
      <!-- 不确定态底层静态轨道 -->
      <line
        v-if="indeterminate"
        :x1="pad"
        :y1="cy"
        :x2="Math.max(pad, containerWidth - pad)"
        :y2="cy"
        class="text-secondary-container"
        stroke="currentColor"
        :stroke-width="strokeWidth"
        stroke-linecap="round"
        opacity="0.55"
      />

      <!-- 确定态：4px 间隙之后的平直轨道 -->
      <line
        v-if="showTrack"
        :x1="trackStartX"
        :y1="cy"
        :x2="Math.max(trackStartX, containerWidth - pad)"
        :y2="cy"
        class="text-secondary-container"
        stroke="currentColor"
        :stroke-width="strokeWidth"
        stroke-linecap="round"
      />

      <!-- 末端 Stop Indicator 圆点（4dp） -->
      <circle
        v-if="showStopDot"
        :cx="Math.max(pad, containerWidth - pad)"
        :cy="cy"
        r="2"
        class="text-primary"
        fill="currentColor"
      />

      <!-- 波浪激活段（4dp 圆角描边） -->
      <path
        v-if="showActive"
        :d="activeWavePath"
        fill="none"
        class="text-primary"
        stroke="currentColor"
        :stroke-width="strokeWidth"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </div>
</template>
