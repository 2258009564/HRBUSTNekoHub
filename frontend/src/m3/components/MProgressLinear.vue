<script setup lang="ts">
import { computed } from 'vue'

/**
 * M3 线性进度条。variant="wavy" 是 M3E 的波浪进度条：
 * 确定态用 clip-path 裁切波形（不缩放），不确定态让波形横向滚动。
 */
const props = withDefaults(
  defineProps<{
    value?: number
    indeterminate?: boolean
    variant?: 'linear' | 'wavy'
    height?: number
    ariaLabel?: string
  }>(),
  { value: 0, indeterminate: false, variant: 'linear', height: 16, ariaLabel: '进度' },
)

const clamped = computed(() => Math.min(100, Math.max(0, props.value)))

const wavePath = computed(() => {
  const points: string[] = []
  for (let x = 0; x <= 200; x += 2) {
    const y = 6 + 3 * Math.sin((x / 20) * Math.PI * 2)
    points.push(`${x} ${y.toFixed(2)}`)
  }
  return `M ${points.join(' L ')}`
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
    class="h-1 w-full overflow-hidden rounded-full bg-secondary-container"
  >
    <div v-if="indeterminate" class="m3-animate-indeterminate h-full w-full bg-primary" />
    <div
      v-else
      class="h-full bg-primary transition-[width] spring-effects-default"
      :style="{ width: `${clamped}%` }"
    />
  </div>

  <div
    v-else
    role="progressbar"
    :aria-label="ariaLabel"
    :aria-valuenow="indeterminate ? undefined : clamped"
    :aria-valuemin="0"
    :aria-valuemax="100"
    class="relative w-full overflow-hidden"
    :style="{ height: `${height}px` }"
  >
    <svg
      class="absolute inset-0 h-full w-full text-secondary-container"
      viewBox="0 0 200 12"
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <path :d="wavePath" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
    </svg>

    <svg
      v-if="!indeterminate"
      class="absolute inset-0 h-full w-full text-primary"
      viewBox="0 0 200 12"
      preserveAspectRatio="none"
      :style="{ clipPath: `inset(0 ${100 - clamped}% 0 0)` }"
      aria-hidden="true"
    >
      <path :d="wavePath" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
    </svg>

    <div v-else class="absolute inset-0 overflow-hidden" aria-hidden="true">
      <svg
        class="m3-animate-wave h-full w-[200%] text-primary"
        viewBox="0 0 200 12"
        preserveAspectRatio="none"
      >
        <path :d="wavePath" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
      </svg>
    </div>
  </div>
</template>
