<script setup lang="ts">
import { computed } from 'vue'
import { SHAPES, type MShapeName } from '../shapes'

/** M3E 装饰形状：纯装饰，对读屏隐藏。 */
const props = withDefaults(
  defineProps<{
    shape?: MShapeName
    size?: number | string
    color?: string
  }>(),
  { shape: 'circle', size: 96, color: 'bg-primary-container' },
)

const style = computed(() => ({
  width: typeof props.size === 'number' ? `${props.size}px` : props.size,
  height: typeof props.size === 'number' ? `${props.size}px` : props.size,
  clipPath: SHAPES[props.shape],
}))
</script>

<template>
  <div aria-hidden="true" :class="['shrink-0', color]" :style="style" />
</template>
