<script setup lang="ts">
import { computed } from 'vue'
import MLoadingIndicator from './MLoadingIndicator.vue'

/**
 * M3 / M3E 圆形进度指示器：
 * - 不确定态：直接渲染 M3E 7 形状弹簧形变加载指示器（默认 48dp 规格）
 * - 确定态：支持标准圆形与 M3E CircularWavy（4px 描边与 4px 轨道间隙）
 */
const props = withDefaults(
  defineProps<{
    value?: number
    indeterminate?: boolean
    variant?: 'circular' | 'wavy'
    size?: number
    thickness?: number
    ariaLabel?: string
  }>(),
  { value: 0, indeterminate: false, variant: 'circular', size: 48, thickness: 4, ariaLabel: '进度' },
)

const clamped = computed(() => Math.min(100, Math.max(0, props.value)))
const fraction = computed(() => clamped.value / 100)
const radius = computed(() => Math.max(4, (props.size - props.thickness - (props.variant === 'wavy' ? 4 : 0)) / 2))
const circumference = computed(() => 2 * Math.PI * radius.value)

// M3 轨道间隙（TrackActiveSpace = 4dp），弧长转化为圆周占比
const gapArc = computed(() => Math.min(circumference.value * 0.25, props.thickness + 4))
const activeArc = computed(() => {
  if (fraction.value <= 0) return 0
  if (fraction.value >= 1) return circumference.value
  return Math.max(0.01, circumference.value * fraction.value)
})

const trackDashArray = computed(() => {
  if (fraction.value <= 0.01) return `${circumference.value} 0`
  if (fraction.value >= 0.99) return `0 ${circumference.value}`
  const trackLen = Math.max(0, circumference.value - activeArc.value - 2 * gapArc.value)
  return `${trackLen} ${circumference.value}`
})

const trackDashOffset = computed(() => -(activeArc.value + gapArc.value))

const wavyCirclePath = computed(() => {
  if (props.variant !== 'wavy') return ''
  const cx = props.size / 2
  const cy = props.size / 2
  const baseR = radius.value
  const amp = fraction.value <= 0.02 || fraction.value >= 0.995 ? 0 : 1.6
  const waves = Math.max(6, Math.round(circumference.value / 15))
  const endAngle = -Math.PI / 2 + Math.PI * 2 * fraction.value
  const steps = Math.max(12, Math.round(120 * fraction.value))
  const pts: string[] = []
  for (let i = 0; i <= steps; i += 1) {
    const t = i / steps
    const angle = -Math.PI / 2 + t * (endAngle + Math.PI / 2)
    const r = baseR + amp * Math.sin(angle * waves)
    pts.push(`${(cx + r * Math.cos(angle)).toFixed(2)} ${(cy + r * Math.sin(angle)).toFixed(2)}`)
  }
  return pts.length > 1 ? `M ${pts.join(' L ')}` : ''
})
</script>

<template>
  <MLoadingIndicator v-if="indeterminate" :size="size" :label="ariaLabel" />

  <svg
    v-else-if="variant === 'wavy'"
    :width="size"
    :height="size"
    :viewBox="`0 0 ${size} ${size}`"
    role="progressbar"
    :aria-label="ariaLabel"
    :aria-valuenow="clamped"
    :aria-valuemin="0"
    :aria-valuemax="100"
  >
    <circle
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      class="text-secondary-container"
      stroke="currentColor"
      :stroke-width="thickness"
      stroke-linecap="round"
      :stroke-dasharray="trackDashArray"
      :stroke-dashoffset="trackDashOffset"
      :transform="`rotate(-90 ${size / 2} ${size / 2})`"
    />
    <path
      v-if="wavyCirclePath"
      :d="wavyCirclePath"
      fill="none"
      class="text-primary"
      stroke="currentColor"
      :stroke-width="thickness"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
  </svg>

  <svg
    v-else
    :width="size"
    :height="size"
    :viewBox="`0 0 ${size} ${size}`"
    role="progressbar"
    :aria-label="ariaLabel"
    :aria-valuenow="clamped"
    :aria-valuemin="0"
    :aria-valuemax="100"
    class="-rotate-90"
  >
    <circle
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      class="text-secondary-container"
      stroke="currentColor"
      :stroke-width="thickness"
      stroke-linecap="round"
      :stroke-dasharray="trackDashArray"
      :stroke-dashoffset="trackDashOffset"
    />
    <circle
      v-if="fraction > 0"
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      class="text-primary transition-[stroke-dasharray] spring-effects-default"
      stroke="currentColor"
      :stroke-width="thickness"
      stroke-linecap="round"
      :stroke-dasharray="`${activeArc} ${circumference}`"
      stroke-dashoffset="0"
    />
  </svg>
</template>
