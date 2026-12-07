<script setup lang="ts">
import { computed } from 'vue'
import MLoadingIndicator from './MLoadingIndicator.vue'

const props = withDefaults(
  defineProps<{
    value?: number
    indeterminate?: boolean
    size?: number
    thickness?: number
    ariaLabel?: string
  }>(),
  { value: 0, indeterminate: false, size: 48, thickness: 4, ariaLabel: '进度' },
)

const clamped = computed(() => Math.min(100, Math.max(0, props.value)))
const radius = computed(() => (props.size - props.thickness) / 2)
const circumference = computed(() => 2 * Math.PI * radius.value)
const offset = computed(() => circumference.value * (1 - clamped.value / 100))
</script>

<template>
  <MLoadingIndicator v-if="indeterminate" :size="size" :label="ariaLabel" />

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
    />
    <circle
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      class="text-primary transition-[stroke-dashoffset] spring-effects-default"
      stroke="currentColor"
      :stroke-width="thickness"
      stroke-linecap="round"
      :stroke-dasharray="circumference"
      :stroke-dashoffset="offset"
    />
  </svg>
</template>
