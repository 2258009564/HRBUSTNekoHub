<script setup lang="ts">
import { computed } from 'vue'
import MIcon from './MIcon.vue'

/**
 * M3E loading indicator：在圆与圆角方之间变形并旋转。
 * contained 变体带一个圆形底容器，用于按钮内与浮层上。
 */
const props = withDefaults(
  defineProps<{
    size?: number
    contained?: boolean
    label?: string
  }>(),
  { size: 24, contained: false, label: '加载中' },
)

const inner = computed(() => Math.round(props.size * (props.contained ? 0.5 : 0.75)))
</script>

<template>
  <span
    class="inline-flex shrink-0 items-center justify-center"
    :style="{ width: `${size}px`, height: `${size}px` }"
    role="status"
    :aria-label="label"
  >
    <span
      class="m3-animate-loading-morph block bg-current"
      :style="{ width: `${inner}px`, height: `${inner}px` }"
    />
  </span>
</template>
