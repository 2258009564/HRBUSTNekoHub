<script setup lang="ts">
import { computed } from 'vue'
import { resolveIconPaths } from '../icons'

/**
 * 内联 SVG 图标组件（24x24 viewBox）。
 * 不依赖字体加载，避免未就绪或网络受限时暴露图标字段名。
 */
const props = withDefaults(
  defineProps<{
    name: string
    filled?: boolean
    weight?: number
    grade?: number
    opsz?: number
    size?: number | string
    /** 提供后作为无障碍名称（role="img"），否则对读屏隐藏 */
    label?: string
  }>(),
  { filled: false, weight: 400, grade: 0, opsz: 24, size: 24 },
)

const dimension = computed(() =>
  typeof props.size === 'number' ? `${props.size}px` : props.size,
)

const paths = computed(() => resolveIconPaths(props.name, props.filled))
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="currentColor"
    :width="dimension"
    :height="dimension"
    :style="{ width: dimension, height: dimension }"
    class="inline-block shrink-0 select-none"
    :role="label ? 'img' : undefined"
    :aria-label="label"
    :aria-hidden="label ? undefined : true"
    focusable="false"
  >
    <path v-for="(d, index) in paths" :key="index" :d="d" />
  </svg>
</template>
